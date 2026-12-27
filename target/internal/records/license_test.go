package records

import (
	"os"
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/spdx"
)

func TestApplyDeclaration(t *testing.T) {
	c := license.NewClassifier(spdx.New(spdx.PinnedTables()))
	fs := &testEvidenceFS{}
	for _, tt := range []struct {
		license  any
		licenses []any
		want     any
		failure  bool
	}{
		{"MIT OR ISC", []any{"BSD-3-Clause"}, "MIT OR ISC", false},
		{nil, []any{map[string]any{"type": "ISC"}}, "ISC", false},
		{map[string]any{"type": 42}, nil, nil, true},
	} {
		r := NewRecord("p@1", jsvalue.NewValue(false))
		n := &npmgraph.Node{Manifest: npmgraph.RootManifest{License: tt.license, Licenses: tt.licenses}}
		err := ApplyDeclaration(&r, n, c, fs)
		if (err != nil) != tt.failure {
			t.Fatal(err)
		}
		if !tt.failure && !reflect.DeepEqual(r.Fields[0].Value, tt.want) {
			t.Fatalf("%v", r.Fields)
		}
	}
}

type testEvidenceFS struct {
	files map[string][]byte
	reads int
}

func (f *testEvidenceFS) Exists(path string) bool                { _, ok := f.files[path]; return ok }
func (f *testEvidenceFS) ReadFile(path string) ([]byte, error)   { f.reads++; return f.files[path], nil }
func (f *testEvidenceFS) ReadDir(path string) ([]string, error)  { return nil, nil }
func (f *testEvidenceFS) Lstat(path string) (os.FileInfo, error) { return nil, nil }

func TestReadFallbackReadme(t *testing.T) {
	fs := &testEvidenceFS{files: map[string][]byte{"/p/README.md": []byte("ISC")}}
	n := &npmgraph.Node{Manifest: npmgraph.RootManifest{Fields: map[string]any{"readme": "ERROR: No README data found!"}}}
	if err := ReadFallbackReadme(n, fs); err != nil || fs.reads != 0 {
		t.Fatal(err, fs.reads)
	}
	n.Path = "/p"
	if err := ReadFallbackReadme(n, fs); err != nil || n.Manifest.Fields["readme"] != "ISC" {
		t.Fatal(err, n.Manifest.Fields)
	}
	n.Manifest.Fields["readme"] = 42
	if err := ReadFallbackReadme(n, fs); err == nil {
		t.Fatal("expected TypeError")
	}
	n.OwnFields = []npmgraph.GraphField{{Key: "path", Value: "/p"}, {Key: "readme", Value: "ERROR: No README data found!"}}
	if err := ReadFallbackReadme(n, fs); err != nil || n.OwnFields[1].Value != "ISC" {
		t.Fatal(err, n.OwnFields)
	}
}

func TestMapLicenseArray(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("name", jsvalue.NewValue("Public Domain"))
	got, err := MapLicenseArray([]jsvalue.Value{jsvalue.NewValue("MIT"), jsvalue.NewValue(o)})
	want := []jsvalue.Value{jsvalue.NewValue("MIT"), jsvalue.NewValue("Public Domain")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%v %v", got, err)
	}
	_, err = MapLicenseArray([]jsvalue.Value{jsvalue.NewValue(nil)})
	if err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'type')" {
		t.Fatal(err)
	}
}

func TestEligibleForFileGuess(t *testing.T) {
	s := jsvalue.NewValue
	for _, tt := range []struct {
		v    jsvalue.Value
		want bool
	}{
		{s("Custom: x"), true}, {s("MIT"), false},
		{s([]jsvalue.Value{s("UNKNOWN"), s("MIT")}), true},
		{s([]jsvalue.Value{s("Custom: x"), s("MIT")}), false},
	} {
		if got := EligibleForFileGuess(tt.v); got != tt.want {
			t.Errorf("%v: %v", tt.v, got)
		}
	}
}

func TestDeclaration(t *testing.T) {
	for _, tc := range []struct {
		m    npmgraph.RootManifest
		want any
	}{{npmgraph.RootManifest{License: "MIT OR ISC", Licenses: []any{"BSD-3-Clause"}}, "MIT OR ISC"}, {npmgraph.RootManifest{License: map[string]any{"name": "BSD-3-Clause"}}, "BSD-3-Clause"}, {npmgraph.RootManifest{Licenses: []any{map[string]any{"type": "BSD-3-Clause"}, map[string]any{"name": "Public Domain"}, "MIT"}}, []any{"BSD-3-Clause", "Public Domain", "MIT"}}} {
		if got := Declaration(tc.m); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("got %#v want %#v", got, tc.want)
		}
	}
}
