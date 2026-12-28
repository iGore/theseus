package evidence

import (
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
)

type scandirDenied struct{ localfs.OS }

func (scandirDenied) ReadDir(string) ([]string, error) { return nil, syscall.EACCES }
func TestCollectorFixture(t *testing.T) {
	root := t.TempDir()
	dtext := "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"
	type row struct {
		name    string
		license jsvalue.Value
		readme  string
		want    jsvalue.Value
	}
	bLicense := obj("type", jsvalue.String("BSD-3-Clause"))
	bLicense.Set("name", jsvalue.String("ignore"))
	rows := []row{{"@team/a", jsvalue.ObjectValue(obj("name", jsvalue.String("ISC"))), "", jsvalue.String("ISC")}, {"b", jsvalue.Array([]jsvalue.Value{jsvalue.ObjectValue(bLicense), jsvalue.String("MIT")}), "", jsvalue.Array([]jsvalue.Value{jsvalue.String("BSD-3-Clause"), jsvalue.String("MIT")})}, {"c", jsvalue.Array([]jsvalue.Value{jsvalue.ObjectValue(obj("type", jsvalue.String("Public Domain")))}), "", jsvalue.String("Public Domain")}, {"d", jsvalue.String("See license in NOT-A-CANDIDATE.txt"), "", jsvalue.String("Apache*")}, {"desk", jsvalue.String("MIT OR ISC"), "", jsvalue.String("MIT OR ISC")}, {"dev", jsvalue.String("ISC"), "", jsvalue.String("ISC")}, {"e", jsvalue.String("unmatched text"), "", jsvalue.String("GPL-2.0*")}, {"extra", jsvalue.String("BSD-2-Clause"), "", jsvalue.String("BSD-2-Clause")}, {"f", jsvalue.String("MIT"), "", jsvalue.String("MIT")}, {"g", jsvalue.Undefined(), "# G\n\nA report uses MIT terms.\n", jsvalue.String("MIT*")}, {"h", jsvalue.String("https://example.org/terms"), "", jsvalue.String("Custom: https://example.org/terms")}, {"i", jsvalue.String("unmatched"), "", jsvalue.Null()}}
	for _, r := range rows {
		dir := root
		if r.name != "desk" {
			dir = filepath.Join(root, "node_modules", r.name)
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0600)
		switch r.name {
		case "d":
			os.WriteFile(filepath.Join(dir, "LICENSE"), []byte(dtext), 0600)
			os.WriteFile(filepath.Join(dir, "NOTICE"), []byte("notice\n"), 0600)
		case "e":
			os.Mkdir(filepath.Join(dir, "LICENSE"), 0700)
			os.WriteFile(filepath.Join(dir, "COPYING"), []byte("GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n"), 0600)
		case "g":
			os.WriteFile(filepath.Join(dir, "Readme.md"), []byte(r.readme), 0600)
			os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("ISC\n"), 0600)
		}
		pkg := obj("path", jsvalue.String(dir))
		if r.license.Kind != jsvalue.UndefinedKind {
			if r.name == "b" || r.name == "c" {
				pkg.Set("licenses", r.license)
			} else {
				pkg.Set("license", r.license)
			}
		}
		if r.name == "f" {
			pkg.Set("private", jsvalue.Bool(true))
		}
		readme := r.readme
		if readme == "" {
			readme = "ERROR: No README data found!"
		}
		pkg.Set("readme", jsvalue.String(readme))
		fields := obj("licenses", jsvalue.String("UNKNOWN"))
		fields.Set("licenseText", jsvalue.String("none"))
		fields.Set("copyright", jsvalue.String("none"))
		in := Input{Package: pkg, Root: root, Relative: true, Custom: true}
		if err := (Collector{FS: localfs.OS{}}).Collect(in, fields); err != nil {
			t.Fatal(r.name, err)
		}
		got, _ := fields.Get("licenses")
		if !reflect.DeepEqual(got, r.want) {
			t.Fatalf("%s: %#v want %#v", r.name, got, r.want)
		}

		expectedKeys := []string{"licenses", "licenseText", "copyright"}
		wantText, wantCopyright := "none", "none"
		switch r.name {
		case "d":
			expectedKeys = append(expectedKeys, "licenseFile", "noticeFile")
			wantText = dtext[:len(dtext)-2]
			wantCopyright = "Copyright D. Second line*"
		case "g":
			expectedKeys = append(expectedKeys, "licenseFile")
			wantText = "ISC"
		}
		if got := fields.Keys(); !reflect.DeepEqual(got, expectedKeys) {
			t.Fatalf("%s keys %v != %v", r.name, got, expectedKeys)
		}
		for k, w := range map[string]string{"licenseText": wantText, "copyright": wantCopyright} {
			v, _ := fields.Get(k)
			if v.Text != w {
				t.Fatalf("%s %s: %q != %q", r.name, k, v.Text, w)
			}
		}
		if r.name == "g" {
			v, _ := fields.Get("licenseFile")
			if v.Text != "node_modules/g/LICENSE" {
				t.Fatal(v)
			}
		}
		if r.name == "d" {
			for k, w := range map[string]string{"licenseFile": "node_modules/d/LICENSE", "noticeFile": "node_modules/d/NOTICE", "licenseText": dtext[:len(dtext)-2], "copyright": "Copyright D. Second line*"} {
				v, _ := fields.Get(k)
				if v.Text != w {
					t.Fatalf("%s: %q != %q", k, v.Text, w)
				}
			}
		}
		if r.name == "e" {
			if _, ok := fields.Get("licenseFile"); ok {
				t.Fatal("e primary")
			}
		}
		if r.name == "g" {
			v, _ := fields.Get("licenseText")
			if v.Text != "ISC" {
				t.Fatal(v)
			}
		}
	}
}
func TestCollectorScandirFailure(t *testing.T) {
	d := t.TempDir()
	p := obj("path", jsvalue.String(d))
	p.Set("license", jsvalue.String("MIT"))
	p.Set("readme", jsvalue.String("x"))
	e := (Collector{FS: scandirDenied{}}).Collect(Input{Package: p}, obj("licenses", jsvalue.String("UNKNOWN")))
	if e == nil || e.Error() != "Error: EACCES: permission denied, scandir '"+d+"'" {
		t.Fatal(e)
	}
}
func TestCollectorEmptyPathAndAbbrev(t *testing.T) {
	p := obj("path", jsvalue.String(""))
	p.Set("readme", jsvalue.String("ERROR: No README data found!"))
	fields := obj("licenses", jsvalue.String("UNKNOWN"))
	if err := (Collector{FS: localfs.OS{}}).Collect(Input{Package: p}, fields); err != nil {
		t.Fatal(err)
	}
	v, _ := fields.Get("licenses")
	if v.Text != "UNKNOWN" {
		t.Fatal(v)
	}
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "LICENSE"), []byte("Copyright (c) Isaac Z. Schlueter and Contributors\n"), 0600)
	p.Set("path", jsvalue.String(d))
	p.Set("license", jsvalue.String("ISC"))
	if err := (Collector{FS: localfs.OS{}}).Collect(Input{Package: p, Custom: true}, fields); err != nil {
		t.Fatal(err)
	}
	v, _ = fields.Get("copyright")
	if v.Text != "Copyright (c) Isaac Z. Schlueter and Contributors" {
		t.Fatal(v)
	}
}
