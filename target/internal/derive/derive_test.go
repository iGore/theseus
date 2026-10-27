package derive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func object(t *testing.T, s string) *model.Object {
	t.Helper()
	v, e := orderedjson.DecodeJSON([]byte(s))
	if e != nil {
		t.Fatal(e)
	}
	return v.Object()
}
func TestLicenseChoiceAndProjection(t *testing.T) {
	d := New(testFS{}, classifier(), customformat.Projector{}, plainStyle{})
	for _, tt := range []struct{ node, format, want string }{
		{`{}`, `{}`, `{"licenses":"Undefined"}`},
		{`{"license":[],"readme":"MIT"}`, `{}`, `{"licenses":"UNKNOWN"}`},
		{`{"license":[17,17]}`, `{}`, `{"licenses":[null,null]}`},
		{`{"license":[""]}`, `{"licenses":false}`, `{"licenses":""}`},
		{`{"license":[{"name":"MIT"},"The ISC License"]}`, `{}`, `{"licenses":["MIT","The ISC License"]}`},
		{`{"url":{"web":"first"},"author":{"name":"A","email":"e","url":"last"},"license":"MIT"}`, `{"publisher":"default"}`, `{"licenses":"MIT","url":"last","publisher":"default","email":"e"}`},
		{`{"license":"MIT","repository":{"url":"git+ssh://git@github.com/a/b.git"}}`, `{}`, `{"licenses":"MIT","repository":"https://github.com/a/b"}`},
	} {
		t.Run(tt.node, func(t *testing.T) {
			n := object(t, tt.node)
			r, e := d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(object(t, tt.format))})
			if e != nil {
				t.Fatal(e)
			}
			want := object(t, tt.want)
			if tt.node == `{"license":[17,17]}` {
				want.Set("licenses", model.ArrayValue(model.NewArray(model.Undefined(), model.Undefined())))
			}
			assertValue(t, model.ObjectValue(r), model.ObjectValue(want))
		})
	}
	if _, e := d.DeriveObject(context.Background(), object(t, `{"license":[null]}`), Options{}); e == nil {
		t.Fatal("null member accepted")
	}
	if _, e := d.DeriveObject(context.Background(), object(t, `{}`), Options{CustomFormat: model.Null()}); e == nil {
		t.Fatal("null config accepted")
	}
	r, e := d.DeriveObject(context.Background(), object(t, `{"license":"MIT"}`), Options{Unknown: model.Bool(true)})
	if e != nil {
		t.Fatal(e)
	}
	if v, ok := r.Lookup("dependencyPath"); !ok || v.Kind() != model.UndefinedKind {
		t.Fatal("lost present undefined")
	}
}

func TestCandidates(t *testing.T) {
	got := LicenseFiles([]string{"LICENSE-z", "LICENSE-a", "README.md", "LICENSE", "LICENCE.txt", "LICENCE-W.txt", "COPYING", "NOTICE", "license-abc.def"})
	want := []string{"LICENSE", "LICENSE-z", "LICENCE.txt", "LICENCE-W.txt", "COPYING", "README.md"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal(got)
		}
	}
	if len(LicenseFiles([]string{"license-", "license-a-b", ".LICENSE", "notice.txt"})) != 0 {
		t.Fatal("unexpected candidate")
	}
}

func TestTextCopyrightAndOriginalCSV(t *testing.T) {
	for _, tt := range []struct {
		s, want string
		args    *model.Object
	}{
		{"  \"A\"\r\nB\rC  ", "'A' B C", nil},
		{"  \"A\"\r\nB\rC  ", "\"A\"\r\nB\rC", model.NewObject()},
		{"\ufeff\"A\"\r\nB  C\ufeff", "'A' B  C", object(t, `{"csv":"yes"}`)},
	} {
		assertValue(t, LicenseText(tt.s, tt.args), model.String(tt.want))
	}
	for _, tt := range []struct {
		s, w string
		ok   bool
	}{
		{"Copyright A\nline\n\nCopyright B", "Copyright A. line*", true},
		{"Copyright A\n\nCopyright A", "Copyright A", true},
		{"Copyright A\n\nCopyright B\n\nCopyright B", "Copyright A*", true},
		{"Copyright notice xyz\n\nCopyright and related rights abc", "", false},
		{"xopyright A\r\nline", "xopyright A. line", true},
		{" Copyright A\n\ncopyright A", "copyright A", true},
	} {
		v, ok := Copyright(tt.s)
		if ok != tt.ok || ok && v.String() != tt.w {
			t.Errorf("%q -> %q %v", tt.s, v.String(), ok)
		}
	}
}

func TestREADMERefreshAndRelativePaths(t *testing.T) {
	root := t.TempDir()
	for p, s := range map[string]string{"README.md": "The ISC License\n", "LICENSE": "MIT", "NOTICE": "notice"} {
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	n := object(t, `{"license":"MIT","readme":"ERROR: NO README DATA FOUND!"}`)
	n.Set("path", model.String(root))
	d := New(testFS{}, classifier(), customformat.Projector{}, plainStyle{})
	r, e := d.DeriveObject(context.Background(), n, Options{BasePath: model.String(root), Unknown: model.Bool(true), CustomFormat: model.ObjectValue(object(t, `{"noticeFile":false,"path":"fake"}`))})
	if e != nil {
		t.Fatal(e)
	}
	for k, w := range map[string]string{"licenses": "MIT", "path": root, "dependencyPath": root, "licenseFile": "LICENSE", "noticeFile": "NOTICE"} {
		assertValue(t, r.Get(k), model.String(w))
	}
	assertValue(t, n.Get("readme"), model.String("The ISC License\n"))
}

func TestNormalizeTypedAndStyled(t *testing.T) {
	d := New(nil, nil, nil, plainStyle{})
	for _, tt := range []struct {
		licenses         model.Value
		unknown, private bool
		want             model.Value
	}{
		{model.String("MIT"), false, true, model.String("UNLICENSED")},
		{model.Null(), false, false, model.String("UNKNOWN")},
		{model.String("MIT*"), true, false, model.String("UNKNOWN")},
		{model.ArrayValue(model.NewArray(model.String("MIT*"), model.String("ISC"))), true, false, model.ArrayValue(model.NewArray(model.String("MIT*"), model.String("ISC")))},
		{model.ArrayValue(model.NewArray(model.String("*"), model.String("ISC"))), true, false, model.String("UNKNOWN")},
	} {
		r := model.NewObject()
		r.Set("licenses", tt.licenses)
		r.Set("private", model.Bool(tt.private))
		if e := d.NormalizeRecord(r, model.Bool(tt.unknown), model.Bool(false)); e != nil {
			t.Fatal(e)
		}
		assertValue(t, r.Get("licenses"), tt.want)
	}
	r := model.NewObject()
	r.Set("licenses", model.Number(17))
	if e := d.NormalizeRecord(r, model.Bool(true), model.Bool(false)); e == nil {
		t.Fatal("number indexOf accepted")
	}
}
