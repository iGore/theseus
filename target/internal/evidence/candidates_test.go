package evidence

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
)

func TestLicenseFiles(t *testing.T) {
	for _, c := range []struct{ in, w []string }{{[]string{}, []string{}}, {[]string{".gitignore", ".travis.yml", "TODO"}, []string{}}, {[]string{"LICENSE", ".gitignore", "src"}, []string{"LICENSE"}}, {[]string{"COPYING", ".gitignore", "LICENCE", "LICENSE", "src", "README"}, []string{"LICENSE", "LICENCE", "COPYING", "README"}}, {[]string{"LICENCE.txt", ".gitignore", "src"}, []string{"LICENCE.txt"}}, {[]string{"LiCeNcE", ".gitignore", "src"}, []string{"LiCeNcE"}}, {[]string{"LICENSE", ".gitignore", "LICENSE-MIT", "src"}, []string{"LICENSE", "LICENSE-MIT"}}, {[]string{"license-foobar.txt", ".gitignore", "LICENSE-MIT"}, []string{"license-foobar.txt"}}} {
		got := LicenseFiles(c.in)
		if !reflect.DeepEqual(got, c.w) {
			t.Fatal(c.in, got, c.w)
		}
	}
}

func TestShouldReclassify(t *testing.T) {
	for _, c := range []struct {
		v    jsvalue.Value
		want bool
	}{{jsvalue.Null(), true}, {jsvalue.String("Custom: X"), true}, {jsvalue.String("MIT*"), false}, {jsvalue.Array([]jsvalue.Value{jsvalue.String("UNKNOWN"), jsvalue.String("MIT")}), true}, {jsvalue.Array([]jsvalue.Value{jsvalue.String("UNKNOWN*"), jsvalue.String("MIT")}), false}} {
		got, err := ShouldReclassify(c.v)
		if err != nil || got != c.want {
			t.Fatal(got, err)
		}
	}
	_, err := ShouldReclassify(jsvalue.Number(7))
	if err == nil || err.Error() != "TypeError: moduleInfo.licenses.indexOf is not a function" {
		t.Fatal(err)
	}
}

func TestProcessCandidates(t *testing.T) {
	d := t.TempDir()
	content := "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"
	if err := os.WriteFile(filepath.Join(d, "LICENSE"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	pkg := obj("path", jsvalue.String(d))
	in := Input{Package: pkg, Root: filepath.Dir(d), Relative: true, Custom: true, Include: func(string) bool { return true }}
	fields := obj("licenses", jsvalue.String("Custom: NOT-A-CANDIDATE.txt"))
	if e := ProcessCandidates(localfs.OS{}, []string{"LICENSE"}, in, fields); e != nil {
		t.Fatal(e)
	}
	for k, w := range map[string]string{"licenses": "Apache*", "licenseFile": filepath.Join(filepath.Base(d), "LICENSE"), "licenseText": strings.TrimSpace(content), "copyright": "Copyright D. Second line*"} {
		v, _ := fields.Get(k)
		if v.Text != w {
			t.Fatalf("%s: %q != %q", k, v.Text, w)
		}
	}
	fields = obj("licenses", jsvalue.String("MIT*"))
	os.WriteFile(filepath.Join(d, "LICENSE"), []byte("ISC\n"), 0600)
	in.Relative = false
	if e := ProcessCandidates(localfs.OS{}, []string{"LICENSE"}, in, fields); e != nil {
		t.Fatal(e)
	}
	for k, w := range map[string]string{"licenses": "MIT*", "licenseText": "ISC", "licenseFile": filepath.Join(d, "LICENSE")} {
		v, _ := fields.Get(k)
		if v.Text != w {
			t.Fatal(k, v)
		}
	}
	os.Remove(filepath.Join(d, "LICENSE"))
	os.Mkdir(filepath.Join(d, "LICENSE"), 0700)
	os.WriteFile(filepath.Join(d, "COPYING"), []byte("GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n"), 0600)
	fields = obj("licenses", jsvalue.String("UNKNOWN"))
	if e := ProcessCandidates(localfs.OS{}, []string{"LICENSE", "COPYING"}, in, fields); e != nil {
		t.Fatal(e)
	}
	v, _ := fields.Get("licenses")
	if v.Text != "GPL-2.0*" {
		t.Fatal(v)
	}
	if _, ok := fields.Get("licenseFile"); ok {
		t.Fatal("unexpected primary")
	}
	os.Remove(filepath.Join(d, "LICENSE"))
	os.WriteFile(filepath.Join(d, "LICENSE"), nil, 0600)
	fields = obj("licenses", jsvalue.String("UNKNOWN"))
	if e := ProcessCandidates(localfs.OS{}, []string{"LICENSE"}, in, fields); e != nil {
		t.Fatal(e)
	}
	v, _ = fields.Get("licenses")
	if v.Text != "Undefined" {
		t.Fatal(v)
	}
	fields = obj("licenses", jsvalue.String("UNKNOWN"))
	if e := ProcessCandidates(deniedFS{}, []string{"LICENSE"}, in, fields); e == nil || !strings.Contains(e.Error(), "EACCES: permission denied, open") {
		t.Fatal(e)
	}
}

type countingFS struct {
	localfs.OS
	reads int
}

func (f *countingFS) ReadFile(p string) ([]byte, error) { f.reads++; return f.OS.ReadFile(p) }
func TestCandidatesAdditionalVectors(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "LICENSE")
	os.WriteFile(p, []byte("Permission is hereby granted, free of charge, to any\n"), 0600)
	input := Input{Package: obj("path", jsvalue.String(d))}
	fields := obj("licenses", jsvalue.String("Custom: http://example.org/terms"))
	if e := ProcessCandidates(localfs.OS{}, []string{"LICENSE"}, input, fields); e != nil {
		t.Fatal(e)
	}
	v, _ := fields.Get("licenses")
	if v.Text != "MIT*" {
		t.Fatal(v)
	}
	os.Remove(p)
	os.Symlink(filepath.Join(d, "other"), p)
	fields = obj("licenses", jsvalue.String("UNKNOWN"))
	if e := ProcessCandidates(localfs.OS{}, []string{"LICENSE"}, input, fields); e != nil {
		t.Fatal(e)
	}
	v, _ = fields.Get("licenses")
	if v.Text != "UNKNOWN" {
		t.Fatal(v)
	}
	os.Remove(p)
	os.WriteFile(p, nil, 0600)
	fs := &countingFS{}
	fields = obj("licenses", jsvalue.String("UNKNOWN"))
	input.Custom = true
	if e := ProcessCandidates(fs, []string{"LICENSE"}, input, fields); e != nil {
		t.Fatal(e)
	}
	if fs.reads != 3 {
		t.Fatal("empty content rereads", fs.reads)
	}
}
