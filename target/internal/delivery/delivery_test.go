package delivery

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

type recordingFS struct {
	OSSinkFS
	operations int
}

func TestDeliver(t *testing.T) {
	root := t.TempDir()
	export := filepath.Join(root, "export")
	report := filepath.Join(export, "report")
	var out, stderr bytes.Buffer
	d := New(OSSinkFS{}, &out, &stderr, ansi.Capability{}, root)
	table := records.NewTable()
	v := jsvalue.NewValue
	if err := d.Deliver(table, "{}\n", v(export), v(report)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(export); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(report); !os.IsNotExist(err) || out.Len() != 0 {
		t.Fatal(err, out.String())
	}
	if err := d.Deliver(table, "{}\n", v(""), v(report)); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(report); err != nil || string(b) != "{}\n" || out.Len() != 0 {
		t.Fatal(string(b), err)
	}
	if err := d.Deliver(table, "{}\n", v(""), v("")); err != nil || out.String() != "{}\n\n" {
		t.Fatal(err, out.String())
	}
	out.Reset()
	err := d.Deliver(table, "x", v(""), v(export))
	if !errors.Is(err, syscall.EISDIR) || out.Len() != 0 {
		t.Fatal(err, out.String())
	}
}

func TestPrepare(t *testing.T) {
	v := jsvalue.NewValue
	var out, stderr bytes.Buffer
	d := New(OSSinkFS{}, &out, &stderr, ansi.Capability{Enabled: true, Level: 1}, "/scan")
	table := records.NewTable()
	if got := d.Prepare(errors.New("No packages found in this path.."), table, v(false), v(""), v(false), v(true), v(false)); got != table || len(got.Records) != 0 || stderr.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatal(got, stderr.String())
	}
	table = &records.Table{Records: []records.Record{{ID: "alpha@1.0.0"}}}
	d.Prepare(nil, table, v(true), v(""), v(false), v(false), v(false))
	if table.Records[0].ID != "\x1b[34malpha\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1.0.0\x1b[39m" {
		t.Fatal(table)
	}
	table = &records.Table{Records: []records.Record{{ID: "alpha@1.0.0"}}}
	d.Prepare(nil, table, v(true), v("report"), v(false), v(false), v(false))
	if table.Records[0].ID != "alpha@1.0.0" {
		t.Fatal(table)
	}
	d.styler = ansi.Capability{}
	d.Prepare(nil, table, v(true), v(""), v(false), v(false), v(false))
	if len(table.Records) != 0 {
		t.Fatal(table)
	}
}

func (f *recordingFS) Mkdir(p string, m os.FileMode) error {
	f.operations++
	return f.OSSinkFS.Mkdir(p, m)
}
func (f *recordingFS) Stat(p string) (os.FileInfo, error) { f.operations++; return f.OSSinkFS.Stat(p) }
func (f *recordingFS) WriteFile(p string, b []byte, m os.FileMode) error {
	f.operations++
	return f.OSSinkFS.WriteFile(p, b, m)
}
func (f *recordingFS) ReadFile(p string) ([]byte, error) {
	f.operations++
	return f.OSSinkFS.ReadFile(p)
}
func TestNew(t *testing.T) {
	fs := &recordingFS{}
	var out, err bytes.Buffer
	d := New(fs, &out, &err, ansi.Capability{}, "/scan")
	if d.cwd != "/scan" || fs.operations != 0 || out.Len() != 0 || err.Len() != 0 {
		t.Fatal(d, fs.operations, out.String(), err.String())
	}
}
