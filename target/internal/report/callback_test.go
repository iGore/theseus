package report

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

type writes struct{ parts []string }

func (w *writes) Write(p []byte) (int, error) {
	w.parts = append(w.parts, string(p))
	return len(p), nil
}
func TestCallback(t *testing.T) {
	var out bytes.Buffer
	errout := &writes{}
	c := Callback{Renderer: Renderer{}, Sink: Sink{Stdout: &out, Stderr: errout}, Options: Options{JSON: true}}
	if e := c.Deliver(errors.New("No packages found in this path.."), records.NewSet()); e != nil {
		t.Fatal(e)
	}
	if out.String() != "{}\n\n" || len(errout.parts) != 2 || errout.parts[0] != "Found error\n" || errout.parts[1] != "Error: No packages found in this path..\n" {
		t.Fatalf("out %q errors %q", out.String(), errout.parts)
	}
	dir := t.TempDir()
	rows := records.NewSet()
	o := jsvalue.NewObject()
	o.Set("hasOwnProperty", jsvalue.String("value"))
	rows.Set("foo", o)
	copies := filepath.Join(dir, "copies")
	file := filepath.Join(dir, "report")
	c.Options = Options{Files: copies, Out: file}
	e := c.Deliver(nil, rows)
	if e == nil || e.Error() != "TypeError: obj.hasOwnProperty is not a function" {
		t.Fatal(e)
	}
	for _, p := range []string{copies, file} {
		if _, e := os.Stat(p); !os.IsNotExist(e) {
			t.Fatalf("created %s", p)
		}
	}
}
