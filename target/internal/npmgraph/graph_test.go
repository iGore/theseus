package npmgraph

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"theseus/license-checker/internal/spdx"
)

func TestReadPhysicalNodeNormalFixture(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","repositories":["github:team/tool"],"author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	n, err := readPhysicalNode(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	repo, _ := n.Manifest.Fields["repository"].(map[string]any)
	license, _ := n.Manifest.License.(map[string]any)
	if n.Manifest.Version != "1.2.3" || n.ID != "tool@1.2.3" || repo["url"] != "git+https://github.com/team/tool.git" || n.Author != (Person{"Dev", "dev@example.test", "https://author.example"}) || license["type"] != "MIT" {
		t.Fatalf("%+v", n)
	}
	for key, want := range map[string][]string{
		"repository": {"type", "url"}, "license": {"type"}, "author": {"name", "email", "url"},
	} {
		var got []string
		for _, field := range n.OwnFields {
			if field.Key == key {
				object, ok := field.Value.(GraphObject)
				if !ok {
					t.Fatalf("%s not ordered: %T", key, field.Value)
				}
				for _, item := range object.Fields {
					got = append(got, item.Key)
				}
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s order=%v want=%v", key, got, want)
		}
	}
	spy := &resolverEngineSpy{}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"tool","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readPhysicalNode(dir, nil, spy); err != nil || spy.calls == 0 {
		t.Fatalf("calls=%d err=%v", spy.calls, err)
	}
}

func TestResolveGraphNormalFixture(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","repositories":["github:team/tool"],"author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	n, err := resolveGraphWithOptions(dir, math.Inf(1), true, &resolverEngineSpy{})
	if err != nil {
		t.Fatal(err)
	}
	wantDeps := map[string]string{"carry": "~1.0.0", "bundle": "*", "combo": "^3.0.0", "missing": "*"}
	wantReq := map[string]string{"combo": "^3.0.0", "carry": "~1.0.0", "opt": "1.0.0", "bundle": "*", "other": "2.0.0", "missing": "*"}
	if n.ID != "tool@1.2.3" || n.Manifest.Fields["description"] != "First line. Second line." || !reflect.DeepEqual(n.Unmet, wantDeps) || !reflect.DeepEqual(n.Requirements, wantReq) {
		t.Fatalf("id=%s description=%v deps=%v requirements=%v", n.ID, n.Manifest.Fields["description"], n.Unmet, n.Requirements)
	}
	if !reflect.DeepEqual(n.RequirementOrder, []string{"combo", "carry", "opt", "bundle", "other", "missing"}) {
		t.Fatalf("snapshot order: %v", n.RequirementOrder)
	}
	var dependencies GraphObject
	for _, field := range n.OwnFields {
		if field.Key == "dependencies" {
			dependencies, _ = field.Value.(GraphObject)
		}
	}
	var keys []string
	for _, field := range dependencies.Fields {
		keys = append(keys, field.Key)
	}
	if !reflect.DeepEqual(keys, []string{"carry", "bundle", "combo", "missing"}) {
		t.Fatalf("mutable dependency order: %v", keys)
	}
}

func TestResolveGraphWithOptionsNormalizesWithoutEngine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"tool","version":"v1.2.3+pkg"}`), 0600); err != nil {
		t.Fatal(err)
	}
	n, err := resolveGraphWithOptions(dir, math.Inf(1), true)
	if err != nil || n.ID != "tool@1.2.3" {
		t.Fatalf("%+v %v", n, err)
	}
}

type cancellingSPDX struct{ cancel context.CancelFunc }

func (s cancellingSPDX) Parse(string) (*spdx.Expression, error)     { s.cancel(); return nil, nil }
func (s cancellingSPDX) Correct(string, bool) (string, bool, error) { return "", false, nil }

func TestResolverCancelsDuringManifestRead(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"tool","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := NewResolver(nil, nil, cancellingSPDX{cancel}, nil).Resolve(ctx, ResolveOptions{Start: dir, Dev: true})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context cancellation, got %v", err)
	}
}

func TestResolverFatalChildAndInvalidRoot(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "node_modules", "child")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "package.json"), []byte("null\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'bundledDependencies')" {
		t.Fatalf("child null: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "node_modules")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":".bad","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil || result.Root == nil || result.Root.ID != "" || result.Root.Manifest.Name != "" {
		t.Fatalf("invalid root: %+v %v", result.Root, err)
	}
}

func TestResolverArrayManifestCopiesIndicesNotProperties(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`[{"x":1}]`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Array package\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil || result.Root == nil {
		t.Fatalf("%v %v", result.Root, err)
	}
	n := result.Root
	if !n.ArrayRoot || !n.Root || n.ID != "" {
		t.Fatalf("%+v", n)
	}
	var keys []string
	for _, field := range n.OwnFields {
		keys = append(keys, field.Key)
	}
	want := []string{"0", "realName", "dependencies", "_dependencies", "extraneous", "path", "realPath", "link", "depth", "peerDependencies", "root"}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("keys=%v want=%v", keys, want)
	}
}

func TestResolverOrderedInheritanceAndHoistedPeer(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","dependencies":{"client":"1.0.0"}}`,
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","dependencies":{"b":"^1.0.0","a":"^1.0.0"},"peerDependencies":{"shared":"1.0.0"}}`,
		"node_modules/a/package.json":      `{"name":"a","version":"2.0.0"}`,
		"node_modules/b/package.json":      `{"name":"b","version":"2.0.0"}`,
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
	clientPath := filepath.Join(dir, "node_modules/client")
	want := [][]string{
		{"unmet dependency", clientPath + " requires b@'^1.0.0' but will load\n" + filepath.Join(dir, "node_modules/b") + ",\nwhich is version 2.0.0"},
		{"unmet dependency", clientPath + " requires a@'^1.0.0' but will load\n" + filepath.Join(dir, "node_modules/a") + ",\nwhich is version 2.0.0"},
	}
	for i := 0; i < 100; i++ {
		logger := &capturedLogger{}
		result, err := NewResolver(nil, nil, nil, logger).Resolve(context.Background(), ResolveOptions{Start: dir, Production: true})
		if err != nil {
			t.Fatal(err)
		}
		root := result.Root
		client, shared := root.Children["client"], root.Children["shared"]
		if !reflect.DeepEqual(logger.calls, want) || client == nil || shared == nil || shared.Extraneous || root.Children["shared"] != shared || client.Children["shared"] != nil {
			t.Fatalf("run=%d logs=%v client=%+v shared=%+v", i, logger.calls, client, shared)
		}
	}
}

func TestReadTreeAliasBroken(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","dependencies":{"alias":"1.0.0","broken":"1.0.0"}}`,
		"node_modules/broken/package.json": "{\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "node_modules", "alias")); err != nil {
		t.Fatal(err)
	}
	n, err := readTree(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if n.Children["app"] != n || n.Unmet["broken"] != "1.0.0" {
		t.Fatalf("%+v", n)
	}
}

func TestAssignResolverFields(t *testing.T) {
	n := NewNode()
	n.Path, n.RealPath = "/normal", "/normal"
	n.Manifest.Fields = map[string]any{}
	assignResolverFields(n, nil)
	var keys []string
	var link any
	for _, field := range n.OwnFields {
		keys = append(keys, field.Key)
		if field.Key == "link" {
			link = field.Value
		}
	}
	i := -1
	for j, k := range keys {
		if k == "path" {
			i = j
			break
		}
	}
	if i < 0 || !reflect.DeepEqual(keys[i:i+4], []string{"path", "realPath", "link", "depth"}) || link != (GraphUndefined{}) || n.Depth != 0 {
		t.Fatalf("%v %v", keys, link)
	}
}

func TestValidatePhysicalRequirement(t *testing.T) {
	n := &Node{Manifest: RootManifest{Version: "2.0.0"}}
	validatePhysicalRequirement(n, "^1.0.0")
	if !n.Invalid {
		t.Fatal("mismatch not marked")
	}
	n.Invalid = false
	validatePhysicalRequirement(n, "latest")
	if n.Invalid {
		t.Fatal("non-range marked invalid")
	}
}

func TestPrepareChildReads(t *testing.T) {
	got := prepareChildReads(NewNode(), []string{"b", "a"})
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatal(got)
	}
}

func TestApplyDepthCutoff(t *testing.T) {
	n := NewNode()
	n.Children["child"] = NewNode()
	n.Unmet["x"] = "1"
	if got := applyDepthCutoff(n, 1, 0); got != n || len(n.Children) != 0 || len(n.Unmet) != 0 {
		t.Fatal(n)
	}
	leaf := NewNode()
	leaf.Unmet["x"] = "1"
	applyDepthCutoff(leaf, 1, 0)
	if leaf.Unmet["x"] != "1" {
		t.Fatal("leaf should not be cleared")
	}
}

func TestSynthesizeRoot(t *testing.T) {
	n := synthesizeRoot("/empty", nil)
	if n.Path != "/empty" || n.Manifest.Name != "" || n.Manifest.Version != "" || len(n.Children) != 0 {
		t.Fatal(n)
	}
	n = synthesizeRoot("/scan", []string{"a", "b"})
	if n.AnyRequirements["a"] == nil || n.AnyRequirements["a"] != n.AnyRequirements["b"] {
		t.Fatal(n.AnyRequirements)
	}
}

func TestResolveGraphAssignedEdges(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                      `{"name":"app","version":"1.0.0","dependencies":{"alpha":"1.0.0","unmet":"1.0.0"},"devDependencies":{"devtool":"1.0.0"},"optionalDependencies":{"ghost":"1.0.0"}}`,
		"node_modules/alpha/package.json":   `{"name":"alpha","version":"1.0.0","dependencies":{"alpha":"*","shared":"1.0.0"}}`,
		"node_modules/shared/package.json":  `{"name":"shared","version":"1.0.0"}`,
		"node_modules/spare/package.json":   `{"name":"spare","version":"1.0.0"}`,
		"node_modules/devtool/package.json": `{"name":"devtool","version":"1.0.0"}`,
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
	root, err := ResolveGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	alpha := root.Children["alpha"]
	if alpha.Children["alpha"] != alpha || alpha.Children["shared"] != root.Children["shared"] || !root.Children["spare"].Extraneous || root.Unmet["unmet"] != "1.0.0" || root.Unmet["ghost"] != "" || root.Requirements["devtool"] != "1.0.0" {
		t.Fatal("graph fixture mismatch")
	}
}

func TestReadPhysicalNodeLink(t *testing.T) {
	dir, external := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(external, "package.json"), []byte(`{"name":"linked","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked")
	if err := os.Symlink(external, link); err != nil {
		t.Fatal(err)
	}
	n, err := readPhysicalNode(link, NewNode())
	if err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(external)
	if err != nil {
		t.Fatal(err)
	}
	if n.Path != link || n.RealPath != real || n.Link != real || n.Parent != nil {
		t.Fatalf("%+v", n)
	}
}

func TestResolverRealisticCompleteGraph(t *testing.T) {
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
	n, err := ResolveGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[*Node]bool{}
	var ids []string
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil || seen[n] {
			return
		}
		seen[n] = true
		ids = append(ids, n.ID)
		for _, v := range n.Children {
			walk(v)
		}
	}
	walk(n)
	sort.Strings(ids)
	want := []string{"alpha@1.0.0", "app@1.0.0", "beta@1.0.0", "deep@1.0.0", "devtool@1.0.0", "gamma@1.0.0", "kappa@1.0.0", "letter@1.0.0", "local@1.0.0", "mono@1.0.0", "shared@1.0.0", "spare@1.0.0", "theta@1.0.0"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("IDs %v", ids)
	}
	alpha := n.Children["alpha"]
	if alpha == nil || alpha.Children["alpha"] != alpha || alpha.Children["shared"] != n.Children["shared"] || alpha.Children["deep"] == nil || n.Children["unmet"] != nil {
		t.Fatal("edge identity incorrect")
	}
	if n.Requirements["devtool"] != "1.0.0" || n.Unmet["unmet"] != "1.0.0" || !n.Root || n.RealName != "app" || n.Depth != 0 || n.Readme != "ERROR: No README data found!" {
		t.Fatalf("root metadata: %+v", n)
	}
	if alpha.Author != (Person{Name: "A. Dev", Email: "a@example.org", URL: "https://author.example"}) || alpha.Parent != n || alpha.RealName != "alpha" || alpha.Depth != 1 || alpha.Readme != "ERROR: No README data found!" {
		t.Fatalf("alpha metadata: %+v", alpha)
	}
	if author, ok := alpha.Manifest.Fields["author"].(map[string]any); !ok || author["name"] != "A. Dev" || author["email"] != "a@example.org" || author["url"] != "https://author.example" {
		t.Fatalf("normalized author: %#v", alpha.Manifest.Fields["author"])
	}
	if n.Manifest.Fields["readme"] != "ERROR: No README data found!" || n.Manifest.Fields["_id"] != "app@1.0.0" {
		t.Fatalf("normalized manifest: %#v", n.Manifest.Fields)
	}
	if k := n.Children["kappa"]; k.Readme != "Apache License\n\nAutomatic detection.\n" || k.Manifest.Fields["description"] != "Apache License" {
		t.Fatalf("kappa: %+v", k)
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	rootWant := map[string]any{
		"name": "app", "version": "1.0.0", "description": "Root application", "license": "MIT",
		"dependencies":    GraphObject{Fields: []GraphField{{"alpha", n.Children["alpha"]}, {"beta", n.Children["beta"]}, {"gamma", n.Children["gamma"]}, {"kappa", n.Children["kappa"]}, {"letter", n.Children["letter"]}, {"local", n.Children["local"]}, {"mono", n.Children["mono"]}, {"theta", n.Children["theta"]}, {"unmet", "1.0.0"}, {"devtool", n.Children["devtool"]}, {"shared", n.Children["shared"]}, {"spare", n.Children["spare"]}}},
		"devDependencies": map[string]any{"devtool": "1.0.0"}, "optionalDependencies": map[string]any{"ghost": "1.0.0"},
		"readme": "ERROR: No README data found!", "_id": "app@1.0.0", "realName": "app",
		"_dependencies": GraphObject{Fields: []GraphField{{"alpha", "1.0.0"}, {"beta", "1.0.0"}, {"gamma", "1.0.0"}, {"kappa", "1.0.0"}, {"letter", "1.0.0"}, {"local", "1.0.0"}, {"mono", "1.0.0"}, {"theta", "1.0.0"}, {"unmet", "1.0.0"}, {"ghost", "1.0.0"}, {"devtool", "1.0.0"}}},
		"extraneous":    false, "path": root, "realPath": realRoot, "link": GraphUndefined{}, "depth": 0, "peerDependencies": map[string]any{}, "root": true,
	}
	assertGraphFields(t, n.OwnFields, rootWant)
	for _, f := range n.OwnFields {
		if f.Key == "dependencies" {
			got := f.Value.(GraphObject).Fields
			for i, key := range []string{"alpha", "beta", "gamma", "kappa", "letter", "local", "mono", "theta", "unmet"} {
				if got[i].Key != key {
					t.Fatalf("declared dependency order: %+v", got)
				}
			}
		}
	}
	alphaReal, err := filepath.EvalSymlinks(alpha.Path)
	if err != nil {
		t.Fatal(err)
	}
	alphaWant := map[string]any{
		"name": "alpha", "version": "1.0.0", "repository": map[string]any{"type": "git", "url": "https://code.example/alpha.git"},
		"url": map[string]any{"web": "https://web.example/alpha"}, "author": map[string]any{"name": "A. Dev", "email": "a@example.org", "url": "https://author.example"},
		"license": "MIT OR ISC", "licenses": []any{"BSD-3-Clause"}, "audit": "checked",
		"dependencies": GraphObject{Fields: []GraphField{{"alpha", alpha}, {"deep", alpha.Children["deep"]}, {"shared", n.Children["shared"]}}},
		"readme":       "ERROR: No README data found!", "_id": "alpha@1.0.0", "realName": "alpha",
		"_dependencies": GraphObject{Fields: []GraphField{{"alpha", "*"}, {"deep", "1.0.0"}, {"shared", "1.0.0"}}},
		"extraneous":    false, "path": alpha.Path, "realPath": alphaReal, "link": GraphUndefined{}, "parent": n, "depth": 1, "peerDependencies": map[string]any{},
	}
	assertGraphFields(t, alpha.OwnFields, alphaWant)
	for _, f := range alpha.OwnFields {
		if f.Key == "dependencies" {
			got := f.Value.(GraphObject).Fields
			for i, key := range []string{"alpha", "deep", "shared"} {
				if got[i].Key != key {
					t.Fatalf("alpha dependency order: %+v", got)
				}
			}
		}
	}
	extras := map[string]map[string]any{
		"beta":    {"url": map[string]any{"web": "https://beta.example"}, "licenses": []any{map[string]any{"type": "BSD-3-Clause", "url": "https://ignored.example"}, map[string]any{"name": "Public Domain"}, "MIT"}},
		"deep":    {"license": map[string]any{"name": "BSD-3-Clause"}},
		"devtool": {"licenses": []any{map[string]any{"type": "ISC"}}, "audit": float64(9)},
		"gamma":   {"private": true, "license": "Apache-2.0"},
		"kappa":   {"readme": "Apache License\n\nAutomatic detection.\n", "readmeFilename": "README.md", "description": "Apache License"},
		"letter":  {"license": "See license in MY-LICENSE.md"},
		"local":   {"license": "https://license.example/terms"},
		"mono":    {"license": "unrecognized terms"},
		"shared":  {"license": map[string]any{"type": "ISC"}},
		"spare":   {"license": "Public Domain"},
		"theta":   {"license": "unknown declaration"},
	}
	for name, extra := range extras {
		parent := n
		node := n.Children[name]
		if name == "deep" {
			parent, node = alpha, alpha.Children[name]
		}
		if node == nil {
			t.Fatalf("missing %s", name)
		}
		path := filepath.Join(root, "node_modules", name)
		if name == "deep" {
			path = filepath.Join(root, "node_modules", "alpha", "node_modules", "deep")
		}
		real, err := filepath.EvalSymlinks(path)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]any{
			"name": name, "version": "1.0.0", "readme": "ERROR: No README data found!",
			"_id": name + "@1.0.0", "realName": name, "dependencies": GraphObject{},
			"_dependencies": GraphObject{}, "extraneous": name == "spare", "path": path,
			"realPath": real, "link": GraphUndefined{}, "parent": parent,
			"depth": 1, "peerDependencies": map[string]any{},
		}
		if name == "deep" {
			want["depth"] = 2
		}
		for key, value := range extra {
			want[key] = value
		}
		t.Run(name, func(t *testing.T) { assertGraphFields(t, node.OwnFields, want) })
	}
}

func assertGraphFields(t *testing.T, fields []GraphField, want map[string]any) {
	t.Helper()
	if len(fields) != len(want) {
		t.Fatalf("own field count %d want %d: %+v", len(fields), len(want), fields)
	}
	for _, f := range fields {
		w, ok := want[f.Key]
		if !ok {
			t.Fatalf("unexpected field %q", f.Key)
		}
		a, aok := f.Value.(GraphObject)
		b, bok := w.(GraphObject)
		if aok && bok {
			if len(a.Fields) != len(b.Fields) {
				t.Fatalf("%s count", f.Key)
			}
			seen := map[string]any{}
			for _, p := range a.Fields {
				seen[p.Key] = p.Value
			}
			for _, p := range b.Fields {
				if !reflect.DeepEqual(seen[p.Key], p.Value) {
					t.Fatalf("%s.%s differs", f.Key, p.Key)
				}
			}
			continue
		}
		if !reflect.DeepEqual(f.Value, w) {
			t.Fatalf("%s got %#v want %#v", f.Key, f.Value, w)
		}
	}
}

func TestResolveGraphVersionMismatch(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","dependencies":{"wrong":"^1.0.0","client":"1.0.0"}}`,
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0"}`,
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","dependencies":{"wrong":"^3.0.0"},"peerDependencies":{"absent":"^1.0.0"}}`,
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	n, err := ResolveGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !n.Children["wrong"].Invalid || n.Children["client"].Children["wrong"] != n.Children["wrong"] || n.Children["client"].Unmet["absent"] != "^1.0.0" {
		t.Fatalf("incorrect graph")
	}
}

func TestResolveGraphBrokenAndAlias(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alias":"1.0.0","broken":"1.0.0","client":"1.0.0","wire":"1.0.0","wrong":"^1.0.0"}}`,
		"node_modules/broken/package.json": "{\n",
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","license":"ISC","dependencies":{"wrong":"^3.0.0"},"peerDependencies":{"absent":"^1.0.0"}}`,
		"node_modules/wire/package.json":   `{"name":"renamed","version":"1.0.0","license":"MIT"}`,
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0","license":"MIT"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "node_modules", "alias")); err != nil {
		t.Fatal(err)
	}
	n, err := ResolveGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n.Children["app"] != n || n.Unmet["alias"] != "1.0.0" || n.Unmet["broken"] != "1.0.0" || !n.Children["wire"].Invalid || !n.Children["wrong"].Invalid || n.Children["client"].Children["wrong"] != n.Children["wrong"] || n.Children["client"].Unmet["absent"] != "^1.0.0" {
		t.Fatalf("unexpected /graph result: %+v", n)
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"name": "app", "version": "1.0.0", "license": "MIT",
		"dependencies": GraphObject{Fields: []GraphField{{"alias", "1.0.0"}, {"broken", "1.0.0"}, {"client", n.Children["client"]}, {"wire", n.Children["wire"]}, {"wrong", n.Children["wrong"]}, {"app", n}}},
		"readme":       "ERROR: No README data found!", "_id": "app@1.0.0", "realName": "app",
		"_dependencies": GraphObject{Fields: []GraphField{{"alias", "1.0.0"}, {"broken", "1.0.0"}, {"client", "1.0.0"}, {"wire", "1.0.0"}, {"wrong", "^1.0.0"}}},
		"extraneous":    false, "path": dir, "realPath": real, "link": GraphUndefined{}, "depth": 0, "peerDependencies": map[string]any{}, "root": true,
	}
	assertGraphFields(t, n.OwnFields, want)
	wantOrder := []string{"name", "version", "license", "dependencies", "readme", "_id", "realName", "_dependencies", "extraneous", "path", "realPath", "link", "depth", "peerDependencies", "root"}
	order := make([]string, 0, len(n.OwnFields))
	for _, field := range n.OwnFields {
		order = append(order, field.Key)
	}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("root own-field order: %v", order)
	}
	c := n.Children["client"]
	clientReal, err := filepath.EvalSymlinks(c.Path)
	if err != nil {
		t.Fatal(err)
	}
	clientWant := map[string]any{
		"name": "client", "version": "1.0.0", "license": "ISC",
		"dependencies":     GraphObject{Fields: []GraphField{{"wrong", n.Children["wrong"]}, {"absent", "^1.0.0"}}},
		"peerDependencies": map[string]any{"absent": "^1.0.0"}, "readme": "ERROR: No README data found!", "_id": "client@1.0.0", "realName": "client",
		"_dependencies": GraphObject{Fields: []GraphField{{"wrong", "^3.0.0"}, {"absent", "^1.0.0"}}},
		"extraneous":    false, "path": c.Path, "realPath": clientReal, "link": GraphUndefined{}, "parent": n, "depth": 1,
	}
	assertGraphFields(t, c.OwnFields, clientWant)
	for _, name := range []string{"wire", "wrong"} {
		child := n.Children[name]
		childReal, err := filepath.EvalSymlinks(child.Path)
		if err != nil {
			t.Fatal(err)
		}
		expectedName := "wrong"
		if name == "wire" {
			expectedName = "renamed"
		}
		expectedVersion := "2.0.0"
		if name == "wire" {
			expectedVersion = "1.0.0"
		}
		want := map[string]any{"name": expectedName, "version": expectedVersion, "license": "MIT", "readme": "ERROR: No README data found!", "_id": expectedName + "@" + expectedVersion, "invalid": true, "realName": name, "dependencies": GraphObject{}, "_dependencies": GraphObject{}, "extraneous": false, "path": child.Path, "realPath": childReal, "link": GraphUndefined{}, "parent": n, "depth": 1, "peerDependencies": map[string]any{}}
		assertGraphFields(t, child.OwnFields, want)
		wantOrder := []string{"name", "version", "license", "readme", "_id", "realName", "dependencies", "_dependencies", "invalid", "extraneous", "path", "realPath", "link", "parent", "depth", "peerDependencies"}
		if name == "wire" {
			wantOrder = []string{"name", "version", "license", "readme", "_id", "invalid", "realName", "dependencies", "_dependencies", "extraneous", "path", "realPath", "link", "parent", "depth", "peerDependencies"}
		}
		var gotOrder []string
		for _, f := range child.OwnFields {
			gotOrder = append(gotOrder, f.Key)
		}
		if !reflect.DeepEqual(gotOrder, wantOrder) {
			t.Fatalf("%s own-field order: %v", name, gotOrder)
		}
	}
}

func TestResolveGraphUncachedLink(t *testing.T) {
	dir := t.TempDir()
	external := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"linkscan","version":"1.0.0","license":"MIT","dependencies":{"linked":"1.0.0"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(external, "package.json"), []byte(`{"name":"linked","version":"1.0.0","license":"ISC"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "node_modules", "linked")
	if err := os.Symlink(external, path); err != nil {
		t.Fatal(err)
	}
	root, err := ResolveGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := root.Children["linked"]
	real, err := filepath.EvalSymlinks(external)
	if err != nil {
		t.Fatal(err)
	}
	if n == nil || n.Parent != nil || n.Link != real || n.RealPath != real || n.Path != path || n.Extraneous || n.Depth != 1 {
		t.Fatalf("%+v", n)
	}
}

func TestGraphRequirementsAndExtraneous(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{"package.json": `{"name":"app","version":"1","dependencies":{"a":"1","unmet":"1"},"devDependencies":{"dev":"1"},"optionalDependencies":{"ghost":"1"}}`, "node_modules/a/package.json": `{"name":"a","version":"1"}`, "node_modules/dev/package.json": `{"name":"dev","version":"1"}`, "node_modules/spare/package.json": `{"name":"spare","version":"1"}`} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	n, err := ResolveGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	if n.Unmet["unmet"] != "1" || n.Unmet["ghost"] != "" || n.Requirements["dev"] != "1" || n.Children["a"].Extraneous || n.Children["dev"].Extraneous || !n.Children["spare"].Extraneous {
		t.Fatalf("root: %+v a:%+v dev:%+v spare:%+v", n, n.Children["a"], n.Children["dev"], n.Children["spare"])
	}
}

func TestResolveGraphMissingPeer(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"package.json":                     `{"name":"root","version":"1.0.0","dependencies":{"client":"1.0.0"}}`,
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","peerDependencies":{"absent":"^1.0.0"}}`,
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := ResolveGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	client := root.Children["client"]
	if client == nil || client.Unmet["absent"] != "^1.0.0" || client.Requirements["absent"] != "^1.0.0" {
		t.Fatalf("%+v", client)
	}
}
