package evidence

import (
	"os"
	"path/filepath"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
)

func TestIsNotice(t *testing.T) {
	for _, c := range []struct {
		s string
		w bool
	}{{"NOTICE", true}, {"NOTICE.md", true}, {"notice.txt.bak", false}, {"notice.txt", true}} {
		if IsNotice(c.s) != c.w {
			t.Fatal(c)
		}
	}
}
func TestProcessNotices(t *testing.T) {
	d := t.TempDir()
	for _, s := range []string{"NOTICE", "NOTICE.md", "notice.txt", "notice.txt.bak"} {
		if e := os.WriteFile(filepath.Join(d, s), []byte("x"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	os.Mkdir(filepath.Join(d, "notice.zip"), 0700)
	os.Symlink(filepath.Join(d, "notice.txt"), filepath.Join(d, "notice.zzz"))
	f := jsvalue.NewObject()
	entries := []string{"NOTICE", "NOTICE.md", "notice.txt", "notice.txt.bak", "notice.zip", "notice.zzz"}
	if e := ProcessNotices(localfs.OS{}, entries, d, filepath.Dir(d), true, f); e != nil {
		t.Fatal(e)
	}
	v, _ := f.Get("noticeFile")
	if v.Text != filepath.Join(filepath.Base(d), "notice.txt") {
		t.Fatal(v)
	}
	entries[1], entries[2] = entries[2], entries[1]
	if e := ProcessNotices(localfs.OS{}, entries, d, filepath.Dir(d), true, f); e != nil {
		t.Fatal(e)
	}
	v, _ = f.Get("noticeFile")
	if v.Text != filepath.Join(filepath.Base(d), "NOTICE.md") {
		t.Fatal(v)
	}
	e := ProcessNotices(localfs.OS{}, []string{"NOTICE"}, "/audit/desk/node_modules/d", "/audit/desk", true, f)
	if e == nil || e.Error() != "Error: ENOENT: no such file or directory, lstat '/audit/desk/node_modules/d/NOTICE'" {
		t.Fatal(e)
	}
}
