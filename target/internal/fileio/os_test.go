package fileio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotLinksTruncateCancel(t *testing.T) {
	d := t.TempDir()
	f := OS{CWD: d}
	c := context.Background()
	if e := f.MkdirAll(c, "nested"); e != nil {
		t.Fatal(e)
	}
	if e := f.WriteFile(c, "nested/data", []byte{0, 255, 1, 2}); e != nil {
		t.Fatal(e)
	}
	if e := f.WriteFile(c, "nested/data", []byte{255}); e != nil {
		t.Fatal(e)
	}
	b, e := f.ReadFile(c, "nested/data")
	if e != nil || len(b) != 1 || b[0] != 255 {
		t.Fatal(b, e)
	}
	if e = os.Symlink("nested/data", filepath.Join(d, "link")); e != nil {
		t.Fatal(e)
	}
	l, e := f.Lstat(c, "link")
	if e != nil || l.Mode()&os.ModeSymlink == 0 {
		t.Fatal(e)
	}
	s, e := f.Stat(c, "link")
	if e != nil || s.Size() != 1 {
		t.Fatal(e)
	}
	p, e := f.Realpath(c, "link")
	want, er := filepath.EvalSymlinks(filepath.Join(d, "nested/data"))
	if e != nil || er != nil || p != want {
		t.Fatal(p, e)
	}
	names, e := f.ReadDirNames(c, "nested")
	if e != nil || len(names) != 1 || names[0] != "data" {
		t.Fatal(names, e)
	}
	ctx, cancel := context.WithCancel(c)
	cancel()
	if _, e = f.ReadFile(ctx, "link"); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
