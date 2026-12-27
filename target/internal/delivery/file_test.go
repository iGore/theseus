package delivery

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWriteReportFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "report")
	if err := WriteReportFile(path, "{}\n"); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "{}\n" {
		t.Fatalf("%q %v", got, err)
	}
	if err := WriteReportFile(path, "csv"); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "csv" {
		t.Fatalf("%q %v", got, err)
	}
	parent := filepath.Join(dir, "regular")
	if err := os.WriteFile(parent, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := WriteReportFile(filepath.Join(parent, "report"), "x"); err == nil {
		t.Fatal("expected filesystem error")
	}
}

func TestWriteReport(t *testing.T) {
	root := t.TempDir()
	fs := OSSinkFS{}
	path := filepath.Join(root, "nested", "report")
	for _, content := range []string{"{}\n", "old", "{}\n"} {
		if err := WriteReport(fs, root, path, content); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != content {
			t.Fatalf("%q %v", got, err)
		}
	}
	dir := filepath.Join(root, "directory")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := WriteReport(fs, root, dir, "x"); !errors.Is(err, syscall.EISDIR) {
		t.Fatal(err)
	}
	regular := filepath.Join(root, "regular")
	if err := os.WriteFile(regular, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := WriteReport(fs, root, filepath.Join(regular, "report"), "x"); !errors.Is(err, syscall.EEXIST) {
		t.Fatal(err)
	}
}
