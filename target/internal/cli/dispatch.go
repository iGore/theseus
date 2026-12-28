package cli

import (
	"io"
	"strings"
	"theseus/license-checker/internal/evidence"
	j "theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func PolicyDiagnostic(o Options) (string, bool) {
	f, _ := o.Get("failOn")
	a, _ := o.Get("onlyAllow")
	if j.Truthy(f) && j.Truthy(a) {
		return "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n", true
	}
	for _, x := range []struct {
		name  string
		value j.Value
	}{{"failOn", f}, {"onlyAllow", a}} {
		if j.Truthy(x.value) && strings.Contains(j.ToString(x.value), ",") {
			return "Warning: As of v17 the --" + x.name + " argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n", false
		}
	}
	return "", false
}

type Result struct {
	Status   int
	Terminal bool
	Options  Options
	Layout   j.Value
	Collect  func(evidence.Input, *j.Object) error
	Records  *records.Set
	Pending  error
}

func Dispatch(options Options, stderr io.Writer) Result {
	v, _ := options.Get("help")
	if j.Truthy(v) {
		io.WriteString(stderr, HelpText())
		return Result{Status: 0, Terminal: true}
	}
	v, _ = options.Get("version")
	if j.Truthy(v) {
		io.WriteString(stderr, "25.0.1\n")
		return Result{Status: 1, Terminal: true}
	}
	message, terminal := PolicyDiagnostic(options)
	io.WriteString(stderr, message)
	if terminal {
		return Result{Status: 1, Terminal: true}
	}
	return Result{Options: options}
}
