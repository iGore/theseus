package policy

import (
	"bytes"
	"testing"
	"theseus/license-checker/internal/diag"
)

func TestNew(t *testing.T) {
	var out, err bytes.Buffer
	c := diag.NewConsole(&out, &err, diag.Profile{})
	p := New(c)
	if p == nil || p.console != c || out.Len() != 0 || err.Len() != 0 {
		t.Fatal(p, out.String(), err.String())
	}
}
