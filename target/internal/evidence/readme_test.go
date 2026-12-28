package evidence

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
)

type deniedFS struct{ localfs.OS }

func (deniedFS) ReadFile(string) ([]byte, error) { return nil, syscall.EACCES }
func TestReloadREADME(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "README.md"), []byte("ISC\n"), 0600)
	p := jsvalue.NewObject()
	p.Set("path", jsvalue.String(d))
	p.Set("readme", jsvalue.String("ERROR: No README data found!"))
	if e := ReloadREADME(localfs.OS{}, p); e != nil {
		t.Fatal(e)
	}
	v, _ := p.Get("readme")
	if v.Text != "ISC\n" {
		t.Fatal(v)
	}
	p.Set("path", jsvalue.String(""))
	p.Set("readme", jsvalue.String("placeholder"))
	if e := ReloadREADME(localfs.OS{}, p); e != nil {
		t.Fatal(e)
	}
	v, _ = p.Get("readme")
	if v.Text != "placeholder" {
		t.Fatal(v)
	}
	p.Set("path", jsvalue.String(d))
	p.Set("readme", jsvalue.Number(7))
	if e := ReloadREADME(localfs.OS{}, p); e == nil || e.Error() != "TypeError: json.readme.toLowerCase is not a function" {
		t.Fatal(e)
	}
	p.Set("readme", jsvalue.String("ERROR: No README data found!"))
	e := ReloadREADME(deniedFS{}, p)
	if e == nil || e.Error() != "Error: EACCES: permission denied, open '"+filepath.Join(d, "README.md")+"'" {
		t.Fatal(e)
	}
}

func TestReadFailureDirect(t *testing.T) {
	p := "/audit/desk/node_modules/g/README.md"
	for _, c := range []struct {
		err  error
		want string
	}{{syscall.EACCES, "Error: EACCES: permission denied, open '/audit/desk/node_modules/g/README.md'"}, {syscall.EISDIR, "Error: EISDIR: illegal operation on a directory, read"}} {
		e := readFailure(p, c.err)
		if e.Error() != c.want || !errors.Is(e, c.err) {
			t.Fatal(e)
		}
	}
}
