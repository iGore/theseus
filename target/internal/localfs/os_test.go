package localfs

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestGetwd(t *testing.T) {
	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(before); err != nil {
			t.Error(err)
		}
	})
	got, err := (OS{}).Getwd()
	if err != nil || got != dir {
		t.Fatalf("%q %v", got, err)
	}
}
func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a")
	if err := os.WriteFile(p, []byte("false"), 0600); err != nil {
		t.Fatal(err)
	}
	b, e := (OS{}).ReadFile(p)
	if e != nil || string(b) != "false" {
		t.Fatal(b, e)
	}
	p = filepath.Join(dir, "missing.json")
	b, e = (OS{}).ReadFile(p)
	pe, ok := e.(*os.PathError)
	if b != nil || !ok || pe.Op != "open" || pe.Path != p {
		t.Fatal(b, e)
	}
}
func TestRealpath(t *testing.T) {
	dir := t.TempDir()
	want, e := filepath.EvalSymlinks(dir)
	if e != nil {
		t.Fatal(e)
	}
	got, e := (OS{}).Realpath(dir)
	if e != nil || got != want {
		t.Fatal(got, e)
	}
	_, e = (OS{}).Realpath(filepath.Join(dir, "absent"))
	if !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
func TestLstat(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	if e := os.Symlink(dir, link); e != nil {
		t.Fatal(e)
	}
	info, e := (OS{}).Lstat(link)
	if e != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatal(info, e)
	}
	_, e = (OS{}).Lstat(filepath.Join(dir, "missing"))
	if !os.IsNotExist(e) {
		t.Fatal(e)
	}
}

func TestMkdirAdapter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a")
	fs := OS{}
	if e := fs.Mkdir(path, 0777); e != nil {
		t.Fatal(e)
	}
	info, e := os.Stat(path)
	if e != nil || !info.IsDir() {
		t.Fatal(info, e)
	}
	if e = fs.Mkdir(path, 0777); !errors.Is(e, syscall.EEXIST) {
		t.Fatal(e)
	}
}

func TestStatAdapter(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	if e := os.Mkdir(a, 0755); e != nil {
		t.Fatal(e)
	}
	link := filepath.Join(dir, "link")
	if e := os.Symlink(a, link); e != nil {
		t.Fatal(e)
	}
	st, e := (OS{}).Stat(link)
	if e != nil || !st.IsDir() {
		t.Fatal(st, e)
	}
	_, e = (OS{}).Stat(filepath.Join(dir, "missing"))
	if !errors.Is(e, syscall.ENOENT) {
		t.Fatal(e)
	}
}

func TestWriteFileAdapter(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "file")
	if e := os.WriteFile(p, []byte("long"), 0600); e != nil {
		t.Fatal(e)
	}
	fs := OS{}
	if e := fs.WriteFile(p, []byte("x"), 0666); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "x" {
		t.Fatalf("%q %v", b, e)
	}
	if e = fs.WriteFile(dir, []byte("x"), 0666); !errors.Is(e, syscall.EISDIR) {
		t.Fatal(e)
	}
}
