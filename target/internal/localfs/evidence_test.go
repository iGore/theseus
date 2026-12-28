package localfs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadDirEvidence(t *testing.T) {
	fs := OS{}
	v, e := fs.ReadDir(t.TempDir())
	if e != nil || len(v) != 0 {
		t.Fatal(v, e)
	}
	_, e = fs.ReadDir("/missing-evidence-dir")
	var p *os.PathError
	if !errors.As(e, &p) || p.Op != "scandir" || p.Path != "/missing-evidence-dir" {
		t.Fatal(e)
	}
}
func TestExistsEvidence(t *testing.T) {
	fs := OS{}
	d := t.TempDir()
	if !fs.Exists(d) || fs.Exists(d+"/absent") {
		t.Fatal("existence")
	}
}
func TestLstatEvidence(t *testing.T) {
	fs := OS{}
	d := t.TempDir()
	p := d + "/file"
	if e := os.WriteFile(p, []byte("x"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(p, d+"/link"); e != nil {
		t.Fatal(e)
	}
	f, e := fs.Lstat(p)
	if e != nil || !f.Mode().IsRegular() {
		t.Fatal(f, e)
	}
	f, e = fs.Lstat(d + "/link")
	if e != nil || f.Mode()&os.ModeSymlink == 0 || f.Mode().IsRegular() {
		t.Fatal(f, e)
	}
	_, e = fs.Lstat(d + "/missing")
	var pe *os.PathError
	if !errors.As(e, &pe) || pe.Op != "lstat" || pe.Path != d+"/missing" || !errors.Is(e, os.ErrNotExist) {
		t.Fatal(e)
	}
}

func TestRealpathAlias(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "pkg")
	if err := os.Mkdir(pkg, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(pkg, alias); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(pkg)
	if err != nil {
		t.Fatal(err)
	}
	got, err := (OS{}).Realpath(alias)
	if err != nil || got != want {
		t.Fatal(got, err, want)
	}
	_, err = (OS{}).Realpath(filepath.Join(root, "missing"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
