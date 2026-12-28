package report

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "license")
	if e := os.WriteFile(src, []byte("MIT\r\n"), 0600); e != nil {
		t.Fatal(e)
	}
	r := records.NewSet()
	o := jsvalue.NewObject()
	o.Set("licenseFile", jsvalue.String("license"))
	r.Set("foo", o)
	r.Set("bar", jsvalue.NewObject())
	var warnings bytes.Buffer
	s := Sink{Cwd: dir, Stderr: &warnings}
	out := filepath.Join(dir, "copies")
	if e := s.AsFiles(r, out); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(out, "foo-LICENSE.txt"))
	if e != nil || string(b) != "MIT\r\n" || warnings.String() != "no license file found for: bar\n" {
		t.Fatalf("%q %q %v", b, warnings.String(), e)
	}
	empty := filepath.Join(dir, "empty")
	if e := s.AsFiles(records.NewSet(), empty); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(empty); e != nil {
		t.Fatal(e)
	}
	o.Set("licenseFile", jsvalue.String(dir))
	e = s.AsFiles(r, filepath.Join(dir, "directory"))
	if e == nil || e.Error() != "Error: EISDIR: illegal operation on a directory, read" {
		t.Fatal(e)
	}
}
func TestRealisticCopiesAndPartialProgress(t *testing.T) {
	dir := t.TempDir()
	d := "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"
	for _, p := range []struct{ name, data string }{{"node_modules/d/LICENSE", d}, {"node_modules/g/LICENSE", "ISC\n"}} {
		name := filepath.Join(dir, p.name)
		if e := os.MkdirAll(filepath.Dir(name), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(name, []byte(p.data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	rows := fixtureRows()
	var warnings bytes.Buffer
	s := Sink{Cwd: dir, Stderr: &warnings}
	out := filepath.Join(dir, "copies")
	if e := s.AsFiles(rows, out); e != nil {
		t.Fatal(e)
	}
	for _, p := range []struct{ name, data string }{{"d@1.0.0-LICENSE.txt", d}, {"g@1.0.0-LICENSE.txt", "ISC\n"}} {
		b, e := os.ReadFile(filepath.Join(out, p.name))
		if e != nil || string(b) != p.data {
			t.Fatalf("%s %q %v", p.name, b, e)
		}
	}
	want := ""
	for _, k := range []string{"@team/a@1.0.0", "b@1.0.0", "c@1.0.0", "desk@1.0.0", "dev@1.0.0", "e@1.0.0", "extra@1.0.0", "f@1.0.0", "h@1.0.0", "i@1.0.0"} {
		want += "no license file found for: " + k + "\n"
	}
	if warnings.String() != want {
		t.Fatalf("warnings %q", warnings.String())
	}
	warnings.Reset()
	out = filepath.Join(dir, "partial")
	dest := filepath.Join(out, "g@1.0.0-LICENSE.txt")
	if e := os.MkdirAll(dest, 0755); e != nil {
		t.Fatal(e)
	}
	e := s.AsFiles(rows, out)
	if e == nil || e.Error() != "Error: EISDIR: illegal operation on a directory, open '"+dest+"'" {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(out, "d@1.0.0-LICENSE.txt"))
	if e != nil || string(b) != d || warnings.String() != strings.Split(want, "no license file found for: h@1.0.0\n")[0] {
		t.Fatalf("%q %v warnings=%q", b, e, warnings.String())
	}
}
