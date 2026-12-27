package delivery

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

type SinkFS interface {
	Mkdir(string, os.FileMode) error
	Stat(string) (os.FileInfo, error)
	WriteFile(string, []byte, os.FileMode) error
	ReadFile(string) ([]byte, error)
}
type OSSinkFS struct{}

func (OSSinkFS) Mkdir(path string, mode os.FileMode) error { return os.Mkdir(path, mode) }
func (OSSinkFS) Stat(path string) (os.FileInfo, error)     { return os.Stat(path) }
func (OSSinkFS) WriteFile(path string, b []byte, mode os.FileMode) error {
	return os.WriteFile(path, b, mode)
}
func (OSSinkFS) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

func Mkdirp(fs SinkFS, cwd, path string) error {
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	path = filepath.Clean(path)
	err := fs.Mkdir(path, 0777)
	if err == nil {
		return nil
	}
	if errors.Is(err, syscall.ENOENT) {
		parent := filepath.Dir(path)
		if parent == path {
			return err
		}
		if e := Mkdirp(fs, cwd, parent); e != nil {
			return e
		}
		return Mkdirp(fs, cwd, path)
	}
	info, e := fs.Stat(path)
	if e == nil && info.IsDir() {
		return nil
	}
	return err
}
