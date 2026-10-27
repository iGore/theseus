package diagnostic

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"theseus.local/licensechecker/model"
	"time"
)

func TestDebugSelectorsAndRouting(t *testing.T) {
	for _, tt := range []struct {
		selector string
		log, err bool
	}{
		{"", false, false}, {"license-checker:log", true, false}, {"license-checker:error", false, true},
		{"license-checker:log,license-checker:error", true, true}, {"license-checker:log license-checker:error", true, true},
		{"license-checker*", true, true}, {"license-checker*,-license-checker:log", false, true},
		{"-license-checker*,license-checker*", false, false},
	} {
		t.Run(tt.selector, func(t *testing.T) {
			var out, errout bytes.Buffer
			l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": tt.selector, "DEBUG_HIDE_DATE": "yes"}, Stdout: &out, Stderr: &errout}, nil))
			if err := l.DebugLog("scanning %s", model.String("/project")); err != nil {
				t.Fatal(err)
			}
			if err := l.DebugError(errors.New("resolver detail")); err != nil {
				t.Fatal(err)
			}
			if (out.Len() > 0) != tt.log || (errout.Len() > 0) != tt.err {
				t.Fatalf("routing %q %q", out.String(), errout.String())
			}
			if tt.log && out.String() != "license-checker:log scanning /project\n" {
				t.Fatalf("payload %q", out.String())
			}
			if tt.err && !strings.Contains(errout.String(), "license-checker:error Error: resolver detail\n") {
				t.Fatalf("detail %q", errout.String())
			}
		})
	}
}

type explosiveError struct{}

func (explosiveError) Error() string { panic("disabled debug inspected its input") }
func TestDisabledFastPath(t *testing.T) {
	l := New(ConfigFrom(model.Environment{}, nil))
	if err := l.DebugError(explosiveError{}); err != nil {
		t.Fatal(err)
	}
	if err := l.DebugLog("%O", model.ObjectValue(nil)); err != nil {
		t.Fatal(err)
	}
}

func TestDebugControls(t *testing.T) {
	o := model.NewObject()
	nested := model.NewObject()
	nested.Set("secret", model.String("value"))
	o.Set("nested", model.ObjectValue(nested))
	for _, tty := range []bool{false, true} {
		for _, colors := range []string{"yes", "no"} {
			var out bytes.Buffer
			now := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
			l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*", "DEBUG_COLORS": colors, "DEBUG_DEPTH": "0", "DEBUG_SHOW_HIDDEN": "yes", "DEBUG_MAX_ARRAY_LENGTH": "1", "DEBUG_CUSTOM_OPTION": "enabled"}, Stdout: &out, StdoutTTY: tty, Clock: func() time.Time { return now }}, nil))
			if err := l.DebugLog("%O %O", model.ObjectValue(o), model.ArrayValue(model.NewArray(model.Number(1), model.Number(2)))); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), "[Object]") || strings.Contains(out.String(), "secret") || !strings.Contains(out.String(), "[length]") || !strings.Contains(out.String(), "more items") {
				t.Fatalf("controls %q", out.String())
			}
			if strings.Contains(out.String(), "\x1b[") != (colors == "yes") {
				t.Fatal("color override")
			}
			if colors == "no" && !strings.Contains(out.String(), "2026-10-26T12:00:00.000Z") {
				t.Fatal("missing date")
			}
			now = now.Add(2 * time.Second)
			out.Reset()
			if err := l.DebugLog("tick"); err != nil {
				t.Fatal(err)
			}
			if colors == "yes" && !strings.Contains(out.String(), "+2s") {
				t.Fatalf("elapsed %q", out.String())
			}
			if !model.Truthy(l.InspectionOptions()["customOption"]) {
				t.Fatal("generic option lost")
			}
		}
	}
}

func TestTTYDefaultsAndBothStreams(t *testing.T) {
	for _, tty := range []bool{false, true} {
		var out, errout bytes.Buffer
		l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*"}, Stdout: &out, Stderr: &errout, StdoutTTY: tty, StderrTTY: tty}, nil))
		if err := l.DebugLog("log"); err != nil {
			t.Fatal(err)
		}
		if err := l.DebugError(errors.New("error")); err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{out.String(), errout.String()} {
			if strings.Contains(s, "\x1b[") != tty || !strings.HasSuffix(s, "\n") {
				t.Fatalf("TTY %v: %q", tty, s)
			}
		}
	}
}

func TestFormatsAndDebugErrorControls(t *testing.T) {
	var out, errout bytes.Buffer
	l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*", "DEBUG_HIDE_DATE": "true", "DEBUG_SHOW_HIDDEN": "true"}, Stdout: &out, Stderr: &errout}, nil))
	o := model.NewObject()
	o.Set("a", model.Number(1))
	if err := l.DebugLog("%s %d %% %j %o", model.ArrayValue(model.NewArray(model.String("ISC"), model.String("BSD"))), model.Number(3), model.ObjectValue(o), model.ObjectValue(o)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ISC,BSD 3 % {\"a\":1}") {
		t.Fatalf("format %q", out.String())
	}
	if err := l.DebugError(detailedError{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errout.String(), "hiddenDetail") || !strings.Contains(errout.String(), "ENOENT") {
		t.Fatalf("error controls %q", errout.String())
	}
	out.Reset()
	if err := l.Emit(Event{Kind: MissingExport, Package: model.String("p@1")}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(errout.String(), "no license file found for: p@1\n") || out.Len() != 0 {
		t.Fatal("ordinary diagnostic routing")
	}
}

func TestJSONCircularValues(t *testing.T) {
	var out bytes.Buffer
	l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*", "DEBUG_HIDE_DATE": "true"}, Stdout: &out}, nil))
	e := model.ErrorValue("failure")
	e.Error().Properties.Set("self", e)
	if err := l.DebugLog("%j", e); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "[Circular]") {
		t.Fatal(out.String())
	}
}

func TestLogOverrideRetainsStderrTTYProbe(t *testing.T) {
	var out bytes.Buffer
	l := New(ConfigFrom(model.Environment{Env: map[string]string{"DEBUG": "*"}, Stdout: &out, StdoutTTY: false, StderrTTY: true}, nil))
	if err := l.DebugLog("scan"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatal("log override changed debug TTY probe")
	}
}
