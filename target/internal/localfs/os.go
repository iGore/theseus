// Package localfs adapts operating-system filesystem operations.
package localfs

import (
	"os"
	"path/filepath"
)

type OS struct{}

func (OS) Getwd() (string, error)               { return os.Getwd() }
func (OS) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

func (OS) ReadDir(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if p, ok := err.(*os.PathError); ok {
			return nil, &os.PathError{Op: "scandir", Path: path, Err: p.Err}
		}
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		if p, ok := err.(*os.PathError); ok {
			return nil, &os.PathError{Op: "scandir", Path: path, Err: p.Err}
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names, nil
}
func (OS) Exists(path string) bool                { _, err := os.Stat(path); return err == nil }
func (OS) Lstat(path string) (os.FileInfo, error) { return os.Lstat(path) }

// Realpath resolves filesystem aliases for package discovery.
func (OS) Realpath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

func (OS) Mkdir(path string, mode os.FileMode) error { return os.Mkdir(path, mode) }
func (OS) Stat(path string) (os.FileInfo, error)     { return os.Stat(path) }
func (OS) WriteFile(path string, data []byte, mode os.FileMode) error {
	return os.WriteFile(path, data, mode)
}
