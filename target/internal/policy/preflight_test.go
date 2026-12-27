package policy

import (
	"bytes"
	"testing"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
)

func TestPreflight(t *testing.T) {
	for _, c := range []struct {
		fail, allow, want string
		reject            bool
	}{{"MIT,ISC", "", CommaWarning("failOn"), false}, {"MIT", "ISC", ConflictDiagnostic(), true}, {"", "MIT", "", false}, {"", "MIT,ISC", CommaWarning("onlyAllow"), false}} {
		var out, err bytes.Buffer
		p := New(diag.NewConsole(&out, &err, diag.Profile{}))
		r := p.Preflight(jsvalue.NewValue(c.fail), jsvalue.NewValue(c.allow))
		if err.String() != c.want || out.Len() != 0 || (r != nil) != c.reject || r != nil && (r.Status != 1 || r.Diagnostic != ConflictDiagnostic()) {
			t.Fatal(err.String(), r)
		}
	}
}
