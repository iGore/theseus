package report

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"theseus/license-checker/internal/localfs"
)

// mkdirpFS implements the synchronous mkdirp 0.5.6 filesystem surface.
type mkdirpFS interface {
	Mkdir(string, os.FileMode) error
	Stat(string) (os.FileInfo, error)
}
type FSError struct {
	Op, Path, Code, Description string
	Cause                       error
}

func (e *FSError) Error() string {
	s := fmt.Sprintf("Error: %s: %s, %s", e.Code, e.Description, e.Op)
	if e.Path != "" {
		s += " '" + e.Path + "'"
	}
	return s
}
func (e *FSError) Unwrap() error { return e.Cause }
func fsError(op, path string, err error) error {
	code, desc := "UNKNOWN", err.Error()
	switch {
	case errors.Is(err, syscall.EEXIST):
		code, desc = "EEXIST", "file already exists"
	case errors.Is(err, syscall.ENOENT):
		code, desc = "ENOENT", "no such file or directory"
	case errors.Is(err, syscall.EACCES):
		code, desc = "EACCES", "permission denied"
	case errors.Is(err, syscall.EPERM):
		code, desc = "EPERM", "operation not permitted"
	case errors.Is(err, syscall.EISDIR):
		code, desc = "EISDIR", "illegal operation on a directory"
	case errors.Is(err, syscall.ENOTDIR):
		code, desc = "ENOTDIR", "not a directory"
	}
	return &FSError{op, path, code, desc, err}
}
func Mkdirp(path string) error { return mkdirpWith(localfs.OS{}, path) }
func mkdirpWith(fs mkdirpFS, path string) error {
	p, err := filepath.Abs(path)
	if err != nil {
		return fsError("mkdir", path, err)
	}
	return mkdirpAbs(fs, p)
}
func mkdirpAbs(fs mkdirpFS, p string) error {
	err := fs.Mkdir(p, 0777)
	if err == nil {
		return nil
	}
	if errors.Is(err, syscall.ENOENT) {
		parent := filepath.Dir(p)
		if parent == p {
			return fsError("mkdir", p, err)
		}
		if e := mkdirpAbs(fs, parent); e != nil {
			return e
		}
		return mkdirpAbs(fs, p)
	}
	st, e := fs.Stat(p)
	if e == nil && st.IsDir() {
		return nil
	}
	return fsError("mkdir", p, err)
}
