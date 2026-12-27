package delivery

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestWarnMissingLicense(t *testing.T) {
	for _, name := range []string{"alpha@1.0.0", "@scope/pkg@1.0.0"} {
		var b bytes.Buffer
		WarnMissingLicense(&b, name)
		if b.String() != "no license file found for: "+name+"\n" {
			t.Fatal(b.String())
		}
	}
}

type readFailureFS struct {
	OSSinkFS
	failure error
}

func (f readFailureFS) ReadFile(string) ([]byte, error) { return nil, f.failure }

func TestCopyLicense(t *testing.T) {
	root := t.TempDir()
	scan := filepath.Join(root, "scan")
	other := filepath.Join(root, "other")
	export := filepath.Join(root, "export")
	if err := os.MkdirAll(filepath.Join(scan, "node_modules/alpha"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scan, "node_modules/alpha/LICENSE"), []byte("alpha\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fs := OSSinkFS{}
	var stderr bytes.Buffer
	record := records.Record{ID: "foo", Fields: []records.Field{{Key: "licenseFile", Value: "node_modules/alpha/LICENSE"}}}
	if err := CopyLicense(fs, &stderr, scan, export, record); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(export, "foo-LICENSE.txt")
	if got, err := os.ReadFile(target); err != nil || string(got) != "alpha\n" {
		t.Fatalf("%q %v", got, err)
	}
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := CopyLicense(fs, &stderr, scan, export, record); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); string(got) != "alpha\n" {
		t.Fatal(string(got))
	}
	record.ID = "@scope/pkg@1.0.0"
	if err := CopyLicense(fs, &stderr, scan, export, record); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(export, "@scope/pkg@1.0.0-LICENSE.txt")); err != nil || string(got) != "alpha\n" {
		t.Fatalf("%q %v", got, err)
	}
	record.ID = "bar"
	if err := CopyLicense(fs, &stderr, other, export, record); err != nil || stderr.String() != "no license file found for: bar\n" {
		t.Fatalf("%q %v", stderr.String(), err)
	}
	record.Fields[0].Value = "node_modules/alpha"
	err := CopyLicense(fs, &stderr, scan, export, record)
	var pe *os.PathError
	if !errors.As(err, &pe) || pe.Op != "read" || pe.Path != "" || !errors.Is(err, syscall.EISDIR) {
		t.Fatalf("%#v", err)
	}
	record.Fields[0].Value = "node_modules/alpha/LICENSE"
	err = CopyLicense(readFailureFS{failure: &os.PathError{Op: "open", Path: "ignored", Err: syscall.EACCES}}, &stderr, scan, export, record)
	if !errors.As(err, &pe) || pe.Op != "open" || pe.Path != "node_modules/alpha/LICENSE" || !errors.Is(err, syscall.EACCES) {
		t.Fatalf("%#v", err)
	}
}

func TestAsFiles(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "license")
	if err := os.WriteFile(source, []byte("alpha\n"), 0600); err != nil {
		t.Fatal(err)
	}
	export := filepath.Join(root, "export")
	var stderr bytes.Buffer
	tab := &records.Table{Records: []records.Record{{ID: "foo", Fields: []records.Field{{Key: "licenseFile", Value: source}}}, {ID: "bar"}}}
	if err := AsFiles(OSSinkFS{}, &stderr, root, export, tab); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(export)
	if err != nil || len(entries) != 1 || entries[0].Name() != "foo-LICENSE.txt" || stderr.String() != "no license file found for: bar\n" {
		t.Fatal(entries, stderr.String(), err)
	}
	empty := filepath.Join(root, "empty")
	stderr.Reset()
	if err := AsFiles(OSSinkFS{}, &stderr, root, empty, records.NewTable()); err != nil || stderr.Len() != 0 {
		t.Fatal(err, stderr.String())
	}
	if info, err := os.Stat(empty); err != nil || !info.IsDir() {
		t.Fatal(err)
	}
	tab.Records = []records.Record{{ID: "alpha", Fields: []records.Field{{Key: "licenseFile", Value: source}}}, {ID: "app"}, {ID: "kappa", Fields: []records.Field{{Key: "licenseFile", Value: source}}}, {ID: "local", Fields: []records.Field{{Key: "licenseFile", Value: source}}}}
	failing := readNthFS{failAt: 2}
	stderr.Reset()
	err = AsFiles(&failing, &stderr, root, export, tab)
	if !errors.Is(err, syscall.EACCES) || stderr.String() != "no license file found for: app\n" || failing.count != 2 {
		t.Fatal(err, stderr.String(), failing.count)
	}
	if got, err := os.ReadFile(filepath.Join(export, "alpha-LICENSE.txt")); err != nil || string(got) != "alpha\n" {
		t.Fatal(err, string(got))
	}
	if _, err := os.Stat(filepath.Join(export, "local-LICENSE.txt")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

type readNthFS struct {
	OSSinkFS
	count, failAt int
}

func (f *readNthFS) ReadFile(p string) ([]byte, error) {
	f.count++
	if f.count == f.failAt {
		return nil, &os.PathError{Op: "open", Path: p, Err: syscall.EACCES}
	}
	return f.OSSinkFS.ReadFile(p)
}
