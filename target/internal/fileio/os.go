// Package fileio provides cwd-snapshotted native filesystem operations.
package fileio

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
)

// OS resolves relative IO against CWD; it never changes the process directory.
// Construct with an absolute CWD snapshot.
type OS struct{ CWD string }

// Absolute exposes the same cwd-relative lexical resolution used by IO.
func (f OS) Absolute(p string) string { return f.path(p) }

func (f OS) path(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(f.CWD, p)
}
func (f OS) ReadFile(c context.Context, p string) ([]byte, error) {
	if e := c.Err(); e != nil {
		return nil, e
	}
	return os.ReadFile(f.path(p))
}
func (f OS) Stat(c context.Context, p string) (fs.FileInfo, error) {
	if e := c.Err(); e != nil {
		return nil, e
	}
	return os.Stat(f.path(p))
}
func (f OS) Lstat(c context.Context, p string) (fs.FileInfo, error) {
	if e := c.Err(); e != nil {
		return nil, e
	}
	return os.Lstat(f.path(p))
}
func (f OS) Realpath(c context.Context, p string) (string, error) {
	if e := c.Err(); e != nil {
		return "", e
	}
	return filepath.EvalSymlinks(f.path(p))
}

// ReadDirNames retains native directory order, not os.ReadDir's sorted order.
func (f OS) ReadDirNames(c context.Context, p string) (names []string, err error) {
	if e := c.Err(); e != nil {
		return nil, e
	}
	d, e := os.Open(f.path(p))
	if e != nil {
		return nil, e
	}
	defer func() {
		if e := d.Close(); err == nil {
			err = e
		}
	}()
	entries, e := d.ReadDir(-1)
	if e != nil {
		return nil, e
	}
	for _, x := range entries {
		names = append(names, x.Name())
	}
	return names, nil
}
func (f OS) MkdirAll(c context.Context, p string) error {
	if e := c.Err(); e != nil {
		return e
	}
	return os.MkdirAll(f.path(p), 0777)
}
func (f OS) WriteFile(c context.Context, p string, b []byte) error {
	if e := c.Err(); e != nil {
		return e
	}
	return os.WriteFile(f.path(p), b, 0666)
}
