package report

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestIntegrationReports(t *testing.T) {
	schema := jsvalue.NewObject()
	for _, key := range []string{"name", "description", "licenseModified", "path", "licenseText", "copyright"} {
		schema.Set(key, jsvalue.Bool(true))
	}
	for _, tc := range []struct {
		name string
		opts Options
		want string
	}{{"json", Options{JSON: true}, fixtureJSON}, {"csv", Options{CSV: true}, fixtureCSV}, {"markdown", Options{Markdown: true}, fixtureMarkdown}, {"tree", Options{}, fixtureTree}, {"summary", Options{Summary: true}, fixtureSummary}} {
		t.Run(tc.name, func(t *testing.T) {
			rows := fixtureRows()
			if tc.opts.CSV {
				d, _ := rows.Get("d@1.0.0")
				d.Set("licenseText", jsvalue.String("Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'"))
			}
			var out, errout bytes.Buffer
			c := Callback{Sink: Sink{Stdout: &out, Stderr: &errout}, Options: tc.opts, Schema: jsvalue.ObjectValue(schema)}
			if e := c.Deliver(nil, rows); e != nil || out.String() != tc.want+"\n" || errout.Len() != 0 {
				t.Fatalf("stdout %q stderr %q error %v", out.String(), errout.String(), e)
			}
		})
	}
	empty := records.NewSet()
	if AsMarkdown(empty, jsvalue.Undefined()) != "" {
		t.Fatal("helper")
	}
	var out bytes.Buffer
	dir := t.TempDir()
	path := filepath.Join(dir, "report")
	c := Callback{Sink: Sink{Stdout: &out}, Options: Options{Markdown: true, Out: path}}
	if e := c.Deliver(nil, empty); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != "\n" {
		t.Fatalf("%q %v", b, e)
	}
	c.Options.Out = ""
	if e = c.Deliver(nil, empty); e != nil || out.String() != "\n\n" {
		t.Fatalf("%q %v", out.String(), e)
	}
}

func TestCallbackWiringSinks(t *testing.T) {
	dir := t.TempDir()
	reportPath := filepath.Join(dir, "report")
	copies := filepath.Join(dir, "copies")
	var stdout, stderr bytes.Buffer
	rows := records.NewSet()
	cb := Callback{Sink: Sink{Stdout: &stdout, Stderr: &stderr}, Options: Options{Markdown: true, Out: reportPath}}
	if e := cb.Deliver(nil, rows); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(reportPath)
	if e != nil || string(b) != "\n" || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("file=%q stdout=%q stderr=%q err=%v", b, stdout.String(), stderr.String(), e)
	}
	cb.Options.Out = ""
	if e = cb.Deliver(nil, rows); e != nil || stdout.String() != "\n\n" || stderr.Len() != 0 {
		t.Fatalf("stdout=%q stderr=%q err=%v", stdout.String(), stderr.String(), e)
	}
	if e = os.Remove(reportPath); e != nil {
		t.Fatal(e)
	}
	stdout.Reset()
	obj := jsvalue.NewObject()
	obj.Set("hasOwnProperty", jsvalue.String("value"))
	rows.Set("foo", obj)
	cb.Options = Options{Files: copies, Out: reportPath}
	e = cb.Deliver(nil, rows)
	if e == nil || e.Error() != "TypeError: obj.hasOwnProperty is not a function" || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("stdout=%q stderr=%q err=%v", stdout.String(), stderr.String(), e)
	}
	for _, p := range []string{reportPath, copies} {
		if _, e = os.Stat(p); !os.IsNotExist(e) {
			t.Fatalf("unexpected sink %s: %v", p, e)
		}
	}
}
