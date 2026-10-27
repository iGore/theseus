package licensechecker

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"theseus.local/licensechecker/model"
)

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return 0, nil }
func TestCallableRendering(t *testing.T) {
	r := model.NewObject()
	r.Set("foo", model.ObjectValue(model.NewObject()))
	s, e := AsCSV(r, model.Undefined(), model.Undefined())
	if e != nil || s != "\"module name\",\"license\",\"repository\"\n\"foo\",\"\",\"\"" {
		t.Fatalf("%q %v", s, e)
	}
	s, e = AsMarkdown(r, model.Undefined())
	if e != nil || s != "[foo](undefined) - undefined" {
		t.Fatalf("%q %v", s, e)
	}
	var b bytes.Buffer
	if e = Print(&b, r); e != nil || b.String() != "└─ foo\n\n" {
		t.Fatalf("%q %v", b.String(), e)
	}
	if !errors.Is(Print(shortWriter{}, r), io.ErrShortWrite) {
		t.Fatal("short write ignored")
	}
	c := New(Environment{})
	if !errors.Is(c.Print(shortWriter{}, r), io.ErrShortWrite) {
		t.Fatal("receiver short write ignored")
	}
	if len(r.Keys()) != 1 {
		t.Fatal("helper mutated keys")
	}
}
