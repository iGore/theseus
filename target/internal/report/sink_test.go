package report

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestWriteReport(t *testing.T) {
	dir := t.TempDir()
	s := Sink{}
	p := filepath.Join(dir, "a", "report")
	if e := s.WriteReport(p, "{}\n"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "{}\n" {
		t.Fatalf("%q %v", b, e)
	}
	occupied := filepath.Join(dir, "occupied")
	if e = os.WriteFile(occupied, nil, 0600); e != nil {
		t.Fatal(e)
	}
	e = s.WriteReport(filepath.Join(occupied, "report"), "x")
	if e == nil || e.Error() != "Error: EEXIST: file already exists, mkdir '"+occupied+"'" {
		t.Fatal(e)
	}
	e = s.WriteReport(dir, "x")
	if e == nil || e.Error() != "Error: EISDIR: illegal operation on a directory, open '"+dir+"'" {
		t.Fatal(e)
	}
}

func TestEmit(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	s := Sink{Stdout: &out}
	rows := records.NewSet()
	copydir := filepath.Join(dir, "copies")
	report := filepath.Join(dir, "report")
	if e := s.Emit(rows, "{}\n", Options{Files: copydir, Out: report}); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(copydir); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(report); !os.IsNotExist(e) {
		t.Fatalf("unexpected report: %v", e)
	}
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
	if e := s.Emit(rows, "{}\n", Options{}); e != nil {
		t.Fatal(e)
	}
	if out.String() != "{}\n\n" {
		t.Fatalf("%q", out.String())
	}
}
