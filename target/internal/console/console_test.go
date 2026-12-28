package console

import (
	"bytes"
	"testing"
	j "theseus/license-checker/internal/jsvalue"
)

func TestError(t *testing.T) {
	var out, err bytes.Buffer
	c := Console{Stdout: &out, Stderr: &err}
	c.Error(j.String("arg"), j.String("--help"))
	c.Error(j.String("val=%j"), j.Array([]j.Value{j.Bool(true)}))
	if err.String() != "arg --help\nval=[true]\n" || out.Len() != 0 {
		t.Fatal(err.String(), out.String())
	}
}
