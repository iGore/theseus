package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	j "theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestResultSelectionPairAndHelp(t *testing.T) {
	set := records.NewSet()
	err := errors.New("pending")
	r := Result{Records: set, Pending: err}
	if r.Records != set || r.Pending != err {
		t.Fatal("result does not preserve pair identity")
	}
	options := j.NewObject()
	options.Set("help", j.Bool(true))
	var stderr bytes.Buffer
	help := Dispatch(options, &stderr)
	if help.Status != 0 || !help.Terminal {
		t.Fatalf("help: %+v", help)
	}
}

func TestPolicyDiagnostic(t *testing.T) {
	for _, tc := range []struct {
		f, a     string
		terminal bool
		contains string
	}{{"MIT", "ISC", true, "can not be used"}, {"MIT,ISC", "", false, "--failOn argument takes semicolons"}, {"", "MIT;ISC", false, ""}, {"", "", false, ""}} {
		o := j.NewObject()
		o.Set("failOn", j.String(tc.f))
		o.Set("onlyAllow", j.String(tc.a))
		m, x := PolicyDiagnostic(o)
		if x != tc.terminal || !strings.Contains(m, tc.contains) || (tc.contains == "" && m != "") {
			t.Fatal(m, x)
		}
	}
}
func TestDispatch(t *testing.T) {
	for _, tc := range []struct {
		keys     []string
		want     string
		code     int
		terminal bool
	}{{[]string{"help", "version", "conflict"}, HelpText(), 0, true}, {[]string{"version", "conflict"}, "25.0.1\n", 1, true}, {[]string{"conflict"}, "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n", 1, true}, {[]string{"warning"}, "Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n", 0, false}} {
		o := j.NewObject()
		for _, k := range tc.keys {
			switch k {
			case "conflict":
				o.Set("failOn", j.String("MIT"))
				o.Set("onlyAllow", j.String("ISC"))
			case "warning":
				o.Set("failOn", j.String("MIT,ISC"))
			default:
				o.Set(k, j.Bool(true))
			}
		}
		var b bytes.Buffer
		r := Dispatch(o, &b)
		if b.String() != tc.want || r.Status != tc.code || r.Terminal != tc.terminal {
			t.Fatal(b.String(), r)
		}
	}
}
