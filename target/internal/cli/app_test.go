package cli

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"

	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

type lifecycle struct {
	calls                                                       []string
	options                                                     *model.Object
	parseErr, preErr, scanErr, renderErr, deliveryErr, callback error
	effective                                                   model.Value
	t                                                           *testing.T
}

func (s *lifecycle) Parse(argv []string) (model.ParseOptions, error) {
	s.calls = append(s.calls, "parse")
	if argv != nil {
		s.t.Fatal("not current argv")
	}
	return model.ParseOptions{Values: s.options}, s.parseErr
}
func (s *lifecycle) Preflight(o *model.Object) error {
	s.calls = append(s.calls, "preflight")
	if o != s.options {
		s.t.Fatal("bag replaced")
	}
	return s.preErr
}
func (s *lifecycle) Scan(_ context.Context, o model.ScanOptions) (model.ScanResult, error) {
	s.calls = append(s.calls, "scan")
	if o.Values != s.options {
		s.t.Fatal("bag replaced")
	}
	s.options.Set("customFormat", s.effective)
	return model.ScanResult{Records: model.NewObject(), CallbackErr: s.callback, CustomFormat: s.effective}, s.scanErr
}
func (s *lifecycle) Format(_ *model.Object, o render.RenderOptions) (string, error) {
	s.calls = append(s.calls, "render")
	if !model.StrictEqual(o.CustomFormat, s.effective) {
		s.t.Fatal("stale format")
	}
	return "report", s.renderErr
}
func (s *lifecycle) Deliver(_ context.Context, text string, _ *model.Object, _ deliver.DeliveryOptions) error {
	s.calls = append(s.calls, "deliver")
	if text != "report" {
		s.t.Fatal(text)
	}
	return s.deliveryErr
}
func (s *lifecycle) Emit(e diagnostic.Event) error {
	s.calls = append(s.calls, "callback")
	if e.Kind != diagnostic.CallbackError || e.Err != s.callback {
		s.t.Fatal(e)
	}
	return nil
}
func (s *lifecycle) InspectError(error) error { s.calls = append(s.calls, "fatal"); return nil }

func TestRunLifecycle(t *testing.T) {
	boom := errors.New("boom")
	for _, tt := range []struct {
		name   string
		setup  func(*lifecycle)
		calls  []string
		status int
	}{
		{"success", func(*lifecycle) {}, []string{"parse", "preflight", "scan", "render", "deliver"}, 0},
		{"callback-with-data", func(s *lifecycle) { s.callback = boom }, []string{"parse", "preflight", "scan", "callback", "render", "deliver"}, 0},
		{"parse-before-help", func(s *lifecycle) { s.parseErr = boom; s.options.Set("help", model.Bool(true)) }, []string{"parse", "fatal"}, 1},
		{"preflight", func(s *lifecycle) { s.preErr = boom }, []string{"parse", "preflight", "fatal"}, 1},
		{"emitted-policy", func(s *lifecycle) { s.scanErr = &model.PolicyExit{Code: 1, Emitted: true} }, []string{"parse", "preflight", "scan"}, 1},
		{"terminal", func(s *lifecycle) { s.scanErr = boom }, []string{"parse", "preflight", "scan", "fatal"}, 1},
		{"render-failure", func(s *lifecycle) { s.renderErr = boom }, []string{"parse", "preflight", "scan", "render", "fatal"}, 1},
		{"delivery-failure", func(s *lifecycle) { s.deliveryErr = boom }, []string{"parse", "preflight", "scan", "render", "deliver", "fatal"}, 1},
		{"help-priority", func(s *lifecycle) {
			s.options.Set("help", model.Bool(true))
			s.options.Set("version", model.Bool(true))
			s.preErr = boom
		}, []string{"parse"}, 0},
		{"version", func(s *lifecycle) {
			s.options.Set("help", model.Bool(false))
			s.options.Set("version", model.Bool(true))
		}, []string{"parse"}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := &lifecycle{t: t, options: model.NewObject(), effective: model.ErrorValue("loaded error data")}
			s.options.Set("unknown-extra", model.Null())
			tt.setup(s)
			var out, stderr bytes.Buffer
			a := New(s, s, s, s, s, s, model.Environment{Stdout: &out, Stderr: &stderr})
			if status := a.Run(context.Background()); status != tt.status || !reflect.DeepEqual(s.calls, tt.calls) {
				t.Fatalf("status=%d calls=%v", status, s.calls)
			}
			if _, ok := s.options.Lookup("unknown-extra"); !ok {
				t.Fatal("presence lost")
			}
			if tt.name == "help-priority" && stderr.String() != helpText {
				t.Fatal("help stream")
			}
			if tt.name == "version" && stderr.String() != "25.0.1\n" {
				t.Fatal("version stream")
			}
			if out.Len() != 0 {
				t.Fatal("unexpected stdout")
			}
		})
	}
}

func TestProductionConstructionDoesNotRun(t *testing.T) {
	var out, stderr bytes.Buffer
	env := model.Environment{CWD: "/nonexistent", Argv: []string{"node", "tool", "--help"}, Env: map[string]string{"FORCE_COLOR": "0"}, Stdout: &out, Stderr: &stderr}
	a := NewProduction(env)
	env.Argv[2] = "--version"
	env.Env["FORCE_COLOR"] = "1"
	if out.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("construction IO")
	}
	if a.Run(context.Background()) != 0 || stderr.String() != helpText {
		t.Fatal("environment not snapshotted")
	}
}

// The parser's views are the only CLI adapters: preserve false/omitted/unknown
// values and never run defaults a second time (direct=0 would become Infinity).
func TestAll25FlagCarriers(t *testing.T) {
	flags := []string{"production", "development", "json", "csv", "csvComponentPrefix", "markdown", "out", "unknown", "onlyunknown", "version", "color", "start", "help", "relativeLicensePath", "exclude", "customPath", "customFormat", "files", "summary", "failOn", "onlyAllow", "direct", "packages", "excludePackages", "excludePrivatePackages"}
	if len(flags) != 25 {
		t.Fatal("schema accounting")
	}
	for _, flag := range flags {
		t.Run(flag, func(t *testing.T) {
			o := model.NewObject()
			v := model.String("sentinel")
			o.Set(flag, v)
			o.Set("extra", model.Null())
			in := args.Inputs(model.ParseOptions{Values: o})
			_, extra := in.Scan.Values.Lookup("extra")
			if in.Scan.Values != o || in.Options.Values != o || !model.StrictEqual(in.Scan.Values.Get(flag), v) || !extra {
				t.Fatal("full original bag lost")
			}
			var view model.Value
			switch flag {
			case "help":
				view = in.Help
			case "version":
				view = in.Version
			case "json":
				view = in.Render.JSON
			case "csv":
				view = in.Render.CSV
			case "markdown":
				view = in.Render.Markdown
			case "summary":
				view = in.Render.Summary
			case "csvComponentPrefix":
				view = in.Render.CSVComponentPrefix
			case "color":
				view = in.Render.Color
			case "customFormat":
				view = in.Render.CustomFormat
			case "out":
				view = in.Delivery.Out
				if !model.StrictEqual(in.Render.Out, v) {
					t.Fatal("render out lost")
				}
			case "files":
				view = in.Delivery.Files
			default:
				view = in.Scan.Values.Get(flag)
			}
			if !model.StrictEqual(view, v) {
				t.Fatal("consumer carrier lost")
			}
		})
	}
	var warnings bytes.Buffer
	p := args.New(args.Context{CWD: t.TempDir(), Argv: []string{"node", "tool", "--direct", "--json", "--color", "--blatzk=7", "positional", "--", "--help"}, Warnings: &warnings})
	s := &lifecycle{t: t, effective: model.Undefined()}
	// Use actual parser with controlled downstream stages to observe defaults.
	parsed, err := p.Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	s.options = parsed.Values
	if got := parsed.Values.Get("direct"); got.Kind() != model.NumberKind || got.Number() != 0 {
		t.Fatal("direct default")
	}
	_, extra := parsed.Values.Lookup("blatzk")
	if model.Truthy(parsed.Values.Get("color")) || !extra || model.Truthy(parsed.Values.Get("help")) {
		t.Fatal("structured/unknown/terminator")
	}
}
