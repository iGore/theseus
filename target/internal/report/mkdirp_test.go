package report

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/localfs"
)

type failedStatFS struct{ localfs.OS }

func (f failedStatFS) Mkdir(path string, mode os.FileMode) error {
	return &os.PathError{Op: "mkdir", Path: path, Err: syscall.EACCES}
}
func (f failedStatFS) Stat(path string) (os.FileInfo, error) { return nil, syscall.ENOENT }
func TestMkdirp(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a", "b")
	if e := Mkdirp(p); e != nil {
		t.Fatal(e)
	}
	if e := Mkdirp(p); e != nil {
		t.Fatal(e)
	}
	occupied := filepath.Join(dir, "occupied")
	if e := os.WriteFile(occupied, nil, 0600); e != nil {
		t.Fatal(e)
	}
	e := Mkdirp(occupied)
	if e == nil || e.Error() != "Error: EEXIST: file already exists, mkdir '"+occupied+"'" {
		t.Fatal(e)
	}
	e = mkdirpWith(failedStatFS{}, "/audit/denied")
	if !errors.Is(e, syscall.EACCES) || e.Error() != "Error: EACCES: permission denied, mkdir '/audit/denied'" {
		t.Fatal(e)
	}
}

func TestFSErrorString(t *testing.T) {
	for _, tc := range []struct {
		err  FSError
		want string
	}{{FSError{Op: "mkdir", Path: "/audit/occupied", Code: "EEXIST", Description: "file already exists"}, "Error: EEXIST: file already exists, mkdir '/audit/occupied'"}, {FSError{Op: "read", Code: "EISDIR", Description: "illegal operation on a directory"}, "Error: EISDIR: illegal operation on a directory, read"}} {
		if got := tc.err.Error(); got != tc.want {
			t.Fatalf("%q != %q", got, tc.want)
		}
	}
}

func TestFSErrorUnwrap(t *testing.T) {
	e := &FSError{Cause: syscall.EACCES}
	if !errors.Is(e, syscall.EACCES) {
		t.Fatal(e)
	}
}

func TestFSErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		cause error
		want  string
	}{{syscall.ENOENT, "Error: ENOENT: no such file or directory, open '/audit/d'"}, {syscall.EACCES, "Error: EACCES: permission denied, open '/audit/d'"}} {
		e := fsError("open", "/audit/d", tc.cause)
		if e.Error() != tc.want || !errors.Is(e, tc.cause) {
			t.Fatalf("%v", e)
		}
	}
}

func TestMkdirpWithAdapter(t *testing.T) {
	root := t.TempDir()
	fs := localfs.OS{}
	p := filepath.Join(root, "a", "b")
	if e := mkdirpWith(fs, p); e != nil {
		t.Fatal(e)
	}
	info, e := os.Stat(p)
	if e != nil || !info.IsDir() {
		t.Fatal(info, e)
	}
	if e = mkdirpWith(fs, p); e != nil {
		t.Fatal(e)
	}
	occupied := filepath.Join(root, "occupied")
	if e = os.WriteFile(occupied, nil, 0600); e != nil {
		t.Fatal(e)
	}
	e = mkdirpWith(fs, occupied)
	if e == nil || e.Error() != "Error: EEXIST: file already exists, mkdir '"+occupied+"'" {
		t.Fatal(e)
	}
	e = mkdirpWith(failedStatFS{}, "/audit/denied")
	if !errors.Is(e, syscall.EACCES) {
		t.Fatal(e)
	}
}

func TestMkdirpRealAdapter(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a", "b")
	if e := Mkdirp(p); e != nil {
		t.Fatal(e)
	}
	info, e := os.Stat(p)
	if e != nil || !info.IsDir() {
		t.Fatal(info, e)
	}
	occupied := filepath.Join(root, "occupied")
	if e = os.WriteFile(occupied, nil, 0600); e != nil {
		t.Fatal(e)
	}
	e = Mkdirp(occupied)
	var failure *FSError
	if !errors.As(e, &failure) || failure.Code != "EEXIST" || failure.Op != "mkdir" || !errors.Is(e, syscall.EEXIST) {
		t.Fatal(e)
	}
}
