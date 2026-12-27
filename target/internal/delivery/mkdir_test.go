package delivery

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type mkdirFailureFS struct {
	OSSinkFS
	failure     error
	statFailure bool
	failPath    string
}

func (f mkdirFailureFS) Mkdir(path string, mode os.FileMode) error {
	if path == f.failPath {
		return f.failure
	}
	return f.OSSinkFS.Mkdir(path, mode)
}
func (f mkdirFailureFS) Stat(path string) (os.FileInfo, error) {
	if f.statFailure {
		return nil, syscall.EACCES
	}
	return f.OSSinkFS.Stat(path)
}
func TestMkdirp(t *testing.T) {
	root := t.TempDir()
	fs := OSSinkFS{}
	if err := Mkdirp(fs, root, "a/b"); err != nil {
		t.Fatal(err)
	}
	if err := Mkdirp(fs, root, "a/b"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "file")
	if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Mkdirp(fs, root, p); !errors.Is(err, syscall.EEXIST) {
		t.Fatal(err)
	}
	original := &os.PathError{Op: "mkdir", Path: p, Err: syscall.EACCES}
	if err := Mkdirp(mkdirFailureFS{failure: original, statFailure: true, failPath: p}, root, p); err != original {
		t.Fatal(err)
	}
	parent := filepath.Join(root, "bad")
	parentErr := &os.PathError{Op: "mkdir", Path: parent, Err: syscall.EACCES}
	if err := Mkdirp(mkdirFailureFS{failure: parentErr, statFailure: true, failPath: parent}, root, filepath.Join(parent, "child")); err != parentErr {
		t.Fatal(err)
	}
}
