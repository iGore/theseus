package records

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/spdx"
)

func TestExtractNode(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Permission is hereby granted, free of charge, to any\n"), 0600); err != nil {
		t.Fatal(err)
	}
	marker := "ERROR: No README data found!"
	n := &npmgraph.Node{Path: dir, Manifest: npmgraph.RootManifest{Fields: map[string]any{"readme": marker}}}
	f := jsvalue.NewObject()
	f.Set("readme", jsvalue.NewValue("fallback"))
	opts := Options{FS: OSEvidenceFS{}, Classifier: license.NewClassifier(spdx.New(spdx.PinnedTables())), Candidates: license.NewCandidates(), Format: jsvalue.NewValue(f)}
	r := NewRecord("p@1", jsvalue.NewValue(false))
	if err := ExtractNode(&r, n, opts); err != nil {
		t.Fatal(err)
	}
	want := []Field{{"licenses", "MIT*"}, {"readme", marker}, {"path", dir}, {"licenseFile", filepath.Join(dir, "README.md")}, {"licenseText", "Permission is hereby granted, free of charge, to any"}}
	if !reflect.DeepEqual(r.Fields, want) {
		t.Fatalf("%v", r.Fields)
	}
	opts.Format = jsvalue.NewValue(nil)
	r = NewRecord("p@1", jsvalue.NewValue(false))
	if err := ExtractNode(&r, n, opts); err == nil {
		t.Fatal("expected TypeError")
	}
}

func TestProjectNodeCustomFormat(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "node_modules", "alpha")
	if err := os.MkdirAll(alpha, 0755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, body string }{{"LICENSE", "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n"}, {"NOTICE.txt", "Alpha notices\n"}} {
		if err := os.WriteFile(filepath.Join(alpha, tt.name), []byte(tt.body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	format := jsvalue.NewObject()
	for _, tt := range []struct {
		k string
		v any
	}{{"description", "n/a"}, {"audit", "unset"}, {"licenseModified", "no"}, {"publisher", false}} {
		format.Set(tt.k, jsvalue.NewValue(tt.v))
	}
	n := &npmgraph.Node{ID: "alpha@1.0.0", Path: alpha, Manifest: npmgraph.RootManifest{License: "MIT OR ISC", Fields: map[string]any{"repository": map[string]any{"type": "git", "url": "https://code.example/alpha.git"}, "url": map[string]any{"web": "https://web.example/alpha"}, "author": "A. Dev <a@example.org> (https://author.example)", "audit": "checked"}}}
	got := ProjectNode(n, ProjectOptions{CustomFormat: format, BasePath: dir})
	want := []Field{{"licenses", "MIT OR ISC"}, {"repository", "https://code.example/alpha"}, {"url", "https://author.example"}, {"email", "a@example.org"}, {"description", "n/a"}, {"audit", "checked"}, {"licenseModified", "no"}, {"path", alpha}, {"licenseFile", "node_modules/alpha/LICENSE"}, {"licenseText", "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\""}, {"copyright", "Copyright (c) Alpha*"}, {"noticeFile", "node_modules/alpha/NOTICE.txt"}}
	if !reflect.DeepEqual(got.Fields, want) {
		t.Fatalf("got %+v\nwant %+v", got.Fields, want)
	}
	app := &npmgraph.Node{ID: "app@1.0.0", Path: "/scan", Manifest: npmgraph.RootManifest{License: "MIT", Fields: map[string]any{"description": "Root application"}}}
	want = []Field{{"licenses", "MIT"}, {"description", "Root application"}, {"audit", "unset"}, {"licenseModified", "no"}, {"path", "/scan"}}
	if got := ProjectNode(app, ProjectOptions{CustomFormat: format, BasePath: "/scan"}); !reflect.DeepEqual(got.Fields, want) {
		t.Fatal(got.Fields)
	}
}

func TestIncludeField(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("path", jsvalue.NewValue(false))
	for _, tt := range []struct {
		format  jsvalue.Value
		key     string
		want    bool
		failure bool
	}{
		{jsvalue.Undefined, "path", true, false},
		{jsvalue.NewValue(o), "path", false, false},
		{jsvalue.NewValue(nil), "repository", false, true},
	} {
		got, err := IncludeField(tt.format, tt.key)
		if got != tt.want || (err != nil) != tt.failure {
			t.Fatalf("%v %v", got, err)
		}
	}
}

func TestNormalizeRepository(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"git+ssh://git@github.com/a/b.git", "https://github.com/a/b"},
		{"https://example.test/a.git", "https://example.test/a"},
	} {
		if got := NormalizeRepository(tt.input); got != tt.want {
			t.Fatalf("%q != %q", got, tt.want)
		}
	}
}

func TestProjectMetadata(t *testing.T) {
	n := &npmgraph.Node{Manifest: npmgraph.RootManifest{Fields: map[string]any{
		"url": map[string]any{"web": "https://web"}, "author": map[string]any{"url": "https://author"},
	}}}
	r := NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectMetadata(&r, n, jsvalue.Undefined); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Fields, []Field{{"licenses", "UNKNOWN"}, {"url", "https://author"}}) {
		t.Fatal(r.Fields)
	}
	n.Manifest.Fields["url"] = map[string]any{}
	n.Manifest.Fields["author"] = "Alice"
	r = NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectMetadata(&r, n, jsvalue.Undefined); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Fields, []Field{{"licenses", "UNKNOWN"}, {"url", jsvalue.Undefined}}) {
		t.Fatal(r.Fields)
	}
}

func TestProjectCustom(t *testing.T) {
	n := &npmgraph.Node{Path: "/p", Manifest: npmgraph.RootManifest{Fields: map[string]any{"audit": 9}}}
	format := jsvalue.NewObject()
	format.Set("dependencyPath", jsvalue.NewValue("override"))
	format.Set("audit", jsvalue.NewValue("unset"))
	r := NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectCustom(&r, n, jsvalue.NewValue(format), true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Fields, []Field{{"licenses", "UNKNOWN"}, {"dependencyPath", "override"}}) {
		t.Fatal(r.Fields)
	}
	format.Set("dependencyPath", jsvalue.NewValue(false))
	r = NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectCustom(&r, n, jsvalue.NewValue(format), true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Fields, []Field{{"licenses", "UNKNOWN"}, {"dependencyPath", "/p"}}) {
		t.Fatal(r.Fields)
	}
}

func TestProjectCustomIntegerKeys(t *testing.T) {
	format := jsvalue.NewObject()
	format.Set("10", jsvalue.NewValue("ten"))
	format.Set("2", jsvalue.NewValue("two"))
	format.Set("audit", jsvalue.NewValue("unset"))
	r := NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectCustom(&r, &npmgraph.Node{}, jsvalue.NewValue(format), false); err != nil {
		t.Fatal(err)
	}
	want := []Field{{"2", "two"}, {"10", "ten"}, {"licenses", "UNKNOWN"}, {"audit", "unset"}}
	if !reflect.DeepEqual(r.Fields, want) {
		t.Fatalf("%v", r.Fields)
	}
	setRecordField(&r, "2", "TWO")
	want[0].Value = "TWO"
	if !reflect.DeepEqual(r.Fields, want) {
		t.Fatalf("%v", r.Fields)
	}
}

func TestProjectPath(t *testing.T) {
	n := &npmgraph.Node{Path: "not-present"}
	r := NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectPath(&r, n, jsvalue.Undefined); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Fields, []Field{{"licenses", "UNKNOWN"}, {"path", "not-present"}}) {
		t.Fatal(r.Fields)
	}
	o := jsvalue.NewObject()
	o.Set("path", jsvalue.NewValue(false))
	n.Path = "/p"
	r = NewRecord("p@1", jsvalue.NewValue(false))
	if err := ProjectPath(&r, n, jsvalue.NewValue(o)); err != nil {
		t.Fatal(err)
	}
	if len(r.Fields) != 1 {
		t.Fatal(r.Fields)
	}
}

func TestProjectNode(t *testing.T) {
	app := &npmgraph.Node{ID: "app@1.0.0", Path: "/scan", Manifest: npmgraph.RootManifest{Name: "app", Version: "1.0.0", License: "MIT"}}
	got := ProjectNode(app)
	want := Record{ID: "app@1.0.0", Fields: []Field{{"licenses", "MIT"}, {"path", "/scan"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	dir := t.TempDir()
	if e := os.Mkdir(filepath.Join(dir, "LICENSE"), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "COPYING"), []byte("The ISC License\n"), 0644); e != nil {
		t.Fatal(e)
	}
	theta := ProjectNode(&npmgraph.Node{ID: "theta@1.0.0", Path: dir, Manifest: npmgraph.RootManifest{License: "unknown declaration"}})
	if !reflect.DeepEqual(theta.Fields, []Field{{"licenses", "ISC*"}, {"path", dir}}) {
		t.Fatalf("%+v", theta)
	}
	gamma := ProjectNode(&npmgraph.Node{ID: "gamma@1.0.0", Path: "/scan/gamma", Manifest: npmgraph.RootManifest{License: "Apache-2.0", Fields: map[string]any{"private": true}}})
	if !reflect.DeepEqual(gamma.Fields, []Field{{"licenses", "Apache-2.0"}, {"private", true}, {"path", "/scan/gamma"}}) {
		t.Fatalf("%+v", gamma)
	}
}

func TestProjectNodeMetadata(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"LICENSE": "Copyright (c) Alpha\n", "NOTICE.txt": "Alpha notices\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	n := &npmgraph.Node{ID: "alpha@1.0.0", Path: dir, Manifest: npmgraph.RootManifest{License: "MIT OR ISC", Fields: map[string]any{"repository": map[string]any{"type": "git", "url": "https://code.example/alpha.git"}, "url": map[string]any{"web": "https://web.example/alpha"}, "author": "A. Dev <a@example.org> (https://author.example)"}}}
	want := []Field{{"licenses", "MIT OR ISC"}, {"repository", "https://code.example/alpha"}, {"url", "https://author.example"}, {"publisher", "A. Dev"}, {"email", "a@example.org"}, {"path", dir}, {"licenseFile", filepath.Join(dir, "LICENSE")}, {"noticeFile", filepath.Join(dir, "NOTICE.txt")}}
	if got := ProjectNode(n); !reflect.DeepEqual(got.Fields, want) {
		t.Fatalf("%+v != %+v", got.Fields, want)
	}
	beta := &npmgraph.Node{ID: "beta@1.0.0", Path: "/scan/beta", Manifest: npmgraph.RootManifest{Licenses: []any{map[string]any{"type": "BSD-3-Clause"}, map[string]any{"name": "Public Domain"}, "MIT"}, Fields: map[string]any{"url": map[string]any{"web": "https://beta.example"}}}}
	want = []Field{{"licenses", []any{"BSD-3-Clause", "Public Domain", "MIT"}}, {"url", "https://beta.example"}, {"path", "/scan/beta"}}
	if got := ProjectNode(beta); !reflect.DeepEqual(got.Fields, want) {
		t.Fatalf("%+v != %+v", got.Fields, want)
	}
}
