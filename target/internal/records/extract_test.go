package records

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/spdx"
)

func TestVisitNode(t *testing.T) {
	opt := Options{FS: OSEvidenceFS{}, Classifier: license.NewClassifier(spdx.New(spdx.PinnedTables())), Candidates: license.NewCandidates()}
	p := &npmgraph.Node{Root: true, Manifest: npmgraph.RootManifest{Name: "p", Version: "1", License: "MIT"}}
	q := &npmgraph.Node{Manifest: npmgraph.RootManifest{Name: "q", Version: "1", License: "MIT"}}
	p.Children = map[string]*npmgraph.Node{"q": q}
	p.DependencyOrder = []string{"q"}
	q.Children = map[string]*npmgraph.Node{"p": p}
	q.DependencyOrder = []string{"p"}
	table := NewTable()
	if err := VisitNode(p, table, opt); err != nil || len(table.Records) != 2 || table.Records[0].ID != "p@1" || table.Records[1].ID != "q@1" {
		t.Fatal(table, err)
	}
	unnamed := &npmgraph.Node{Root: true, Children: map[string]*npmgraph.Node{"q": q}, DependencyOrder: []string{"q"}}
	q.Children = nil
	table = NewTable()
	if err := VisitNode(unnamed, table, opt); err != nil || len(table.Records) != 1 || table.Records[0].ID != "q@1" {
		t.Fatal(table, err)
	}
	q.Extraneous = true
	opt.Production = true
	table = NewTable()
	if err := VisitNode(p, table, opt); err != nil || len(table.Records) != 1 {
		t.Fatal(table, err)
	}
}

func TestNewExtractor(t *testing.T) {
	fs := &testEvidenceFS{}
	c := license.NewClassifier(spdx.New(spdx.PinnedTables()))
	selector := license.NewCandidates()
	e := NewExtractor(fs, c, selector)
	if e.fs != fs || e.classifier != c || e.candidates != selector || fs.reads != 0 {
		t.Fatal(e, fs.reads)
	}
}

func TestExtractorExtract(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("Permission is hereby granted, free of charge, to any\n"), 0600); err != nil {
		t.Fatal(err)
	}
	e := NewExtractor(OSEvidenceFS{}, license.NewClassifier(spdx.New(spdx.PinnedTables())), license.NewCandidates())
	q := &npmgraph.Node{Manifest: npmgraph.RootManifest{Name: "q", Version: "1", License: "MIT"}}
	p := &npmgraph.Node{Manifest: npmgraph.RootManifest{Name: "p", Version: "1", License: "MIT"}, Children: map[string]*npmgraph.Node{"q": q}, DependencyOrder: []string{"q"}}
	table := NewTable()
	table.Set(Record{ID: "p@1"})
	got, err := e.Extract(p, table, Options{})
	if err != nil || got != table || len(got.Records) != 1 {
		t.Fatal(got, err)
	}
	n := &npmgraph.Node{Path: dir, Manifest: npmgraph.RootManifest{Name: "locale", Version: "0.1.0", License: "https://license.example/terms"}}
	got, err = e.Extract(n, NewTable(), Options{})
	if err != nil || len(got.Records) != 1 || got.Records[0].Fields[0].Value != "MIT*" {
		t.Fatal(got, err)
	}
}

func TestVisitNodeDepthZeroSelfReference(t *testing.T) {
	p := &npmgraph.Node{Root: true, Manifest: npmgraph.RootManifest{Name: "p", Version: "1", License: "MIT"}}
	p.Children = map[string]*npmgraph.Node{"p": p}
	p.DependencyOrder = []string{"p"}
	e := NewExtractor(OSEvidenceFS{}, license.NewClassifier(spdx.New(spdx.PinnedTables())), license.NewCandidates())
	got, err := e.Extract(p, NewTable(), Options{})
	if err != nil || len(got.Records) != 1 || got.Records[0].ID != "p@1" {
		t.Fatal(got, err)
	}
	dir := t.TempDir()
	child := filepath.Join(dir, "node_modules", "p")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := []byte(`{"name":"p","version":"1.0.0","license":"MIT"}`)
	if err := os.WriteFile(filepath.Join(child, "package.json"), manifest, 0600); err != nil {
		t.Fatal(err)
	}
	resolver := npmgraph.NewResolver(nil, nil, nil, nil)
	result, err := resolver.Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err = e.Extract(result.Root, NewTable(), Options{})
	if err != nil || len(got.Records) != 1 || got.Records[0].ID != "p@1.0.0" {
		t.Fatal(got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"p","version":"1.0.0","license":"MIT","dependencies":{"p":"1.0.0"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	result, err = resolver.Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Depth: 0, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err = e.Extract(result.Root, NewTable(), Options{})
	if err != nil || len(got.Records) != 1 || got.Records[0].ID != "p@1.0.0" {
		t.Fatal(got, err)
	}
}

func TestSyntheticRootInvalidVersionExtraction(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "node_modules", "p")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "package.json"), []byte(`{"name":"p","version":"1","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := npmgraph.NewResolver(nil, nil, nil, nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	e := NewExtractor(OSEvidenceFS{}, license.NewClassifier(spdx.New(spdx.PinnedTables())), license.NewCandidates())
	table, err := e.Extract(result.Root, NewTable(), Options{})
	if err != nil || len(table.Records) != 0 {
		t.Fatalf("%+v %v", table, err)
	}
}

func TestThreeBOMRootProducesNoRecords(t *testing.T) {
	dir := t.TempDir()
	data := append([]byte{0xef, 0xbb, 0xbf, 0xef, 0xbb, 0xbf, 0xef, 0xbb, 0xbf}, []byte("{\"name\":\"bom\",\"version\":\"1.0.0\",\"license\":\"MIT\"}\n")...)
	if err := os.WriteFile(filepath.Join(dir, "package.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := npmgraph.NewResolver(nil, nil, nil, nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	records, err := ExtractGraphChecked(result.Root, ProjectOptions{})
	if err != nil || len(records) != 0 {
		t.Fatalf("%v %v", records, err)
	}
}

func TestExtractGraphScopeModes(t *testing.T) {
	dir := t.TempDir()
	root := &npmgraph.Node{ID: "app@1.0.0", Root: true, Path: dir, Manifest: npmgraph.RootManifest{Name: "app", Version: "1.0.0"}, Children: map[string]*npmgraph.Node{}}
	for _, name := range []string{"alpha", "beta", "deep", "gamma", "kappa", "letter", "local", "mono", "shared", "theta", "devtool", "spare"} {
		root.Children[name] = &npmgraph.Node{ID: name + "@1.0.0", Path: dir, Extraneous: name == "devtool" || name == "spare", Manifest: npmgraph.RootManifest{Name: name, Version: "1.0.0"}}
	}
	for _, tc := range []struct {
		options ProjectOptions
		want    []string
	}{
		{ProjectOptions{Production: true}, []string{"alpha", "app", "beta", "deep", "gamma", "kappa", "letter", "local", "mono", "shared", "theta"}},
		{ProjectOptions{Development: true}, []string{"app", "devtool", "spare"}},
		{ProjectOptions{Production: true, Development: true}, []string{"app"}},
	} {
		rs, err := extractGraph(root, tc.options)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rs {
			got = append(got, strings.TrimSuffix(r.ID, "@1.0.0"))
		}
		sort.Strings(got)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%v != %v", got, tc.want)
		}
	}
}

func TestProductionTraversalRetainsHoistedPeer(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","dependencies":{"client":"1.0.0"}}`,
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","peerDependencies":{"shared":"1.0.0"}}`,
		"node_modules/shared/package.json": `{"name":"shared","version":"1.0.0"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := npmgraph.NewResolver(nil, nil, nil, nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Production: true})
	if err != nil {
		t.Fatal(err)
	}
	root := result.Root
	if root.Extraneous || root.Children["client"].Extraneous || root.Children["shared"].Extraneous ||
		root.Children["client"].Children["shared"] != nil {
		t.Fatal("incorrect hoisted peer closure")
	}
	out, err := ExtractGraphChecked(root, ProjectOptions{Production: true})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, record := range out {
		ids = append(ids, record.ID)
	}
	sort.Strings(ids)
	if !reflect.DeepEqual(ids, []string{"app@1.0.0", "client@1.0.0", "shared@1.0.0"}) {
		t.Fatal(ids)
	}
}

func TestExtractGraphProjectOptions(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "node_modules", "alpha")
	if err := os.MkdirAll(alpha, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(alpha, "LICENSE"), []byte("Copyright (c) Alpha\n"), 0644); err != nil {
		t.Fatal(err)
	}
	format := jsvalue.NewObject()
	format.Set("description", jsvalue.NewValue("n/a"))
	format.Set("audit", jsvalue.NewValue("unset"))
	root := &npmgraph.Node{ID: "app@1.0.0", Path: dir, Manifest: npmgraph.RootManifest{Name: "app", Version: "1.0.0", License: "MIT", Fields: map[string]any{"description": "Root application"}}, Children: map[string]*npmgraph.Node{"alpha": {ID: "alpha@1.0.0", Path: alpha, Manifest: npmgraph.RootManifest{Name: "alpha", Version: "1.0.0", License: "MIT"}}}}
	rs := ExtractGraph(root, ProjectOptions{CustomFormat: format, BasePath: dir})
	if len(rs) != 2 {
		t.Fatal(rs)
	}
	for _, r := range rs {
		fields := map[string]any{}
		for _, f := range r.Fields {
			fields[f.Key] = f.Value
		}
		if fields["audit"] != "unset" {
			t.Fatal(fields)
		}
		if r.ID == "alpha@1.0.0" && fields["licenseFile"] != "node_modules/alpha/LICENSE" {
			t.Fatal(fields)
		}
	}
}

func TestExtractGraph(t *testing.T) {
	root := t.TempDir()
	files := []struct{ path, body string }{
		{"package.json", "{\"name\":\"app\",\"version\":\"1.0.0\",\"description\":\"Root application\",\"license\":\"MIT\",\"dependencies\":{\"alpha\":\"1.0.0\",\"beta\":\"1.0.0\",\"gamma\":\"1.0.0\",\"kappa\":\"1.0.0\",\"letter\":\"1.0.0\",\"local\":\"1.0.0\",\"mono\":\"1.0.0\",\"theta\":\"1.0.0\",\"unmet\":\"1.0.0\"},\"devDependencies\":{\"devtool\":\"1.0.0\"},\"optionalDependencies\":{\"ghost\":\"1.0.0\"}}\n"},
		{"format.json", "{\"description\":\"n/a\",\"audit\":\"unset\",\"licenseModified\":\"no\",\"publisher\":false}\n"},
		{"node_modules/alpha/package.json", "{\"name\":\"alpha\",\"version\":\"1.0.0\",\"repository\":{\"type\":\"git\",\"url\":\"https://code.example/alpha.git\"},\"url\":{\"web\":\"https://web.example/alpha\"},\"author\":\"A. Dev <a@example.org> (https://author.example)\",\"license\":\"MIT OR ISC\",\"licenses\":[\"BSD-3-Clause\"],\"audit\":\"checked\",\"dependencies\":{\"alpha\":\"*\",\"deep\":\"1.0.0\",\"shared\":\"1.0.0\"}}\n"},
		{"node_modules/alpha/LICENSE", "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n"},
		{"node_modules/alpha/NOTICE.txt", "Alpha notices\n"},
		{"node_modules/alpha/node_modules/deep/package.json", "{\"name\":\"deep\",\"version\":\"1.0.0\",\"license\":{\"name\":\"BSD-3-Clause\"}}\n"},
		{"node_modules/beta/package.json", "{\"name\":\"beta\",\"version\":\"1.0.0\",\"url\":{\"web\":\"https://beta.example\"},\"licenses\":[{\"type\":\"BSD-3-Clause\",\"url\":\"https://ignored.example\"},{\"name\":\"Public Domain\"},\"MIT\"]}\n"},
		{"node_modules/devtool/package.json", "{\"name\":\"devtool\",\"version\":\"1.0.0\",\"licenses\":[{\"type\":\"ISC\"}],\"audit\":9}\n"},
		{"node_modules/gamma/package.json", "{\"name\":\"gamma\",\"version\":\"1.0.0\",\"private\":true,\"license\":\"Apache-2.0\"}\n"},
		{"node_modules/kappa/package.json", "{\"name\":\"kappa\",\"version\":\"1.0.0\"}\n"},
		{"node_modules/kappa/README.md", "Apache License\n\nAutomatic detection.\n"},
		{"node_modules/letter/package.json", "{\"name\":\"letter\",\"version\":\"1.0.0\",\"license\":\"See license in MY-LICENSE.md\"}\n"},
		{"node_modules/local/package.json", "{\"name\":\"local\",\"version\":\"1.0.0\",\"license\":\"https://license.example/terms\"}\n"},
		{"node_modules/local/LICENSE", "Permission is hereby granted, free of charge, to any\n"},
		{"node_modules/mono/package.json", "{\"name\":\"mono\",\"version\":\"1.0.0\",\"license\":\"unrecognized terms\"}\n"},
		{"node_modules/shared/package.json", "{\"name\":\"shared\",\"version\":\"1.0.0\",\"license\":{\"type\":\"ISC\"}}\n"},
		{"node_modules/spare/package.json", "{\"name\":\"spare\",\"version\":\"1.0.0\",\"license\":\"Public Domain\"}\n"},
		{"node_modules/theta/package.json", "{\"name\":\"theta\",\"version\":\"1.0.0\",\"license\":\"unknown declaration\"}\n"},
		{"node_modules/theta/COPYING", "The ISC License\n"},
	}
	for _, f := range files {
		p := filepath.Join(root, f.path)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "node_modules/theta/LICENSE"), 0755); err != nil {
		t.Fatal(err)
	}
	graph, err := npmgraph.ResolveGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	rs := ExtractGraph(graph)
	var ids []string
	for _, r := range rs {
		ids = append(ids, r.ID)
		if r.ID == "app@1.0.0" && r.Fields[0].Value != "MIT" {
			t.Fatal(r)
		}
		if r.ID == "theta@1.0.0" && r.Fields[0].Value != "ISC*" {
			t.Fatal(r)
		}
	}
	sort.Strings(ids)
	want := []string{"alpha@1.0.0", "app@1.0.0", "beta@1.0.0", "deep@1.0.0", "devtool@1.0.0", "gamma@1.0.0", "kappa@1.0.0", "letter@1.0.0", "local@1.0.0", "mono@1.0.0", "shared@1.0.0", "spare@1.0.0", "theta@1.0.0"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("%v", ids)
	}
	for _, tc := range []struct {
		production, development bool
		want                    []string
	}{
		{true, false, []string{"alpha", "app", "beta", "deep", "gamma", "kappa", "letter", "local", "mono", "shared", "theta"}},
		{false, true, []string{"app", "devtool", "spare"}},
		{true, true, []string{"app"}},
	} {
		result, err := npmgraph.NewResolver(nil, nil, spdx.New(spdx.PinnedTables()), nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: root, Production: tc.production, Development: tc.development})
		if err != nil {
			t.Fatal(err)
		}
		got, err := ExtractGraphChecked(result.Root, ProjectOptions{Production: tc.production, Development: tc.development})
		if err != nil {
			t.Fatal(err)
		}
		var actual []string
		for _, record := range got {
			actual = append(actual, strings.TrimSuffix(record.ID, "@1.0.0"))
		}
		sort.Strings(actual)
		if !reflect.DeepEqual(actual, tc.want) {
			t.Errorf("production=%v development=%v: %v", tc.production, tc.development, actual)
		}
	}
	direct, err := npmgraph.NewResolver(nil, nil, spdx.New(spdx.PinnedTables()), nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: root, Dev: true, Depth: 0})
	if err != nil {
		t.Fatal(err)
	}
	records, err := ExtractGraphChecked(direct.Root, ProjectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var directIDs []string
	for _, record := range records {
		directIDs = append(directIDs, record.ID)
	}
	sort.Strings(directIDs)
	wantDirect := []string{"alpha@1.0.0", "app@1.0.0", "beta@1.0.0", "devtool@1.0.0", "gamma@1.0.0", "kappa@1.0.0", "letter@1.0.0", "local@1.0.0", "mono@1.0.0", "shared@1.0.0", "spare@1.0.0", "theta@1.0.0"}
	if !reflect.DeepEqual(directIDs, wantDirect) {
		t.Fatalf("depth 0: %v", directIDs)
	}
}
