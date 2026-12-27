package records

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/spdx"
)

func f006Fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                                      `{"name":"app","version":"1.0.0","description":"Root application","license":"MIT","dependencies":{"alpha":"1.0.0","beta":"1.0.0","gamma":"1.0.0","kappa":"1.0.0","letter":"1.0.0","local":"1.0.0","mono":"1.0.0","theta":"1.0.0","unmet":"1.0.0"},"devDependencies":{"devtool":"1.0.0"},"optionalDependencies":{"ghost":"1.0.0"}}` + "\n",
		"format.json":                                       `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}` + "\n",
		"node_modules/alpha/package.json":                   `{"name":"alpha","version":"1.0.0","repository":{"type":"git","url":"https://code.example/alpha.git"},"url":{"web":"https://web.example/alpha"},"author":"A. Dev <a@example.org> (https://author.example)","license":"MIT OR ISC","licenses":["BSD-3-Clause"],"audit":"checked","dependencies":{"alpha":"*","deep":"1.0.0","shared":"1.0.0"}}` + "\n",
		"node_modules/alpha/LICENSE":                        "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n",
		"node_modules/alpha/NOTICE.txt":                     "Alpha notices\n",
		"node_modules/alpha/node_modules/deep/package.json": `{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"}}` + "\n",
		"node_modules/beta/package.json":                    `{"name":"beta","version":"1.0.0","url":{"web":"https://beta.example"},"licenses":[{"type":"BSD-3-Clause","url":"https://ignored.example"},{"name":"Public Domain"},"MIT"]}` + "\n",
		"node_modules/devtool/package.json":                 `{"name":"devtool","version":"1.0.0","licenses":[{"type":"ISC"}],"audit":9}` + "\n",
		"node_modules/gamma/package.json":                   `{"name":"gamma","version":"1.0.0","private":true,"license":"Apache-2.0"}` + "\n",
		"node_modules/kappa/package.json":                   `{"name":"kappa","version":"1.0.0"}` + "\n",
		"node_modules/kappa/README.md":                      "Apache License\n\nAutomatic detection.\n",
		"node_modules/letter/package.json":                  `{"name":"letter","version":"1.0.0","license":"See license in MY-LICENSE.md"}` + "\n",
		"node_modules/local/package.json":                   `{"name":"local","version":"1.0.0","license":"https://license.example/terms"}` + "\n",
		"node_modules/local/LICENSE":                        "Permission is hereby granted, free of charge, to any\n",
		"node_modules/mono/package.json":                    `{"name":"mono","version":"1.0.0","license":"unrecognized terms"}` + "\n",
		"node_modules/shared/package.json":                  `{"name":"shared","version":"1.0.0","license":{"type":"ISC"}}` + "\n",
		"node_modules/spare/package.json":                   `{"name":"spare","version":"1.0.0","license":"Public Domain"}` + "\n",
		"node_modules/theta/package.json":                   `{"name":"theta","version":"1.0.0","license":"unknown declaration"}` + "\n",
		"node_modules/theta/COPYING":                        "The ISC License\n",
	}
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules/theta/LICENSE"), 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSyntheticPredicates(t *testing.T) {
	dir := t.TempDir()
	engine := spdx.New(spdx.PinnedTables())
	extractor := NewExtractor(OSEvidenceFS{}, license.NewClassifier(engine), license.NewCandidates())
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	resolve := func(path string, format jsvalue.Value) *Table {
		t.Helper()
		result, err := npmgraph.NewResolver(nil, nil, engine, nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: path, Dev: true})
		if err != nil {
			t.Fatal(err)
		}
		out, err := extractor.Extract(result.Root, NewTable(), Options{Format: format})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	write("locale/package.json", `{"name":"locale","version":"0.1.0","license":"https://license.example/terms"}`+"\n")
	write("locale/LICENSE", "Permission is hereby granted, free of charge, to any\n")
	locale := filepath.Join(dir, "locale")
	out := resolve(locale, jsvalue.Undefined)
	if len(out.Records) != 1 || out.Records[0].Fields[0].Value != "MIT*" {
		t.Fatal(out.Records)
	}
	if err := os.Remove(filepath.Join(locale, "LICENSE")); err != nil {
		t.Fatal(err)
	}
	out = resolve(locale, jsvalue.Undefined)
	if out.Records[0].Fields[0].Value != "Custom: https://license.example/terms" {
		t.Fatal(out.Records)
	}
	write("abbrev/node_modules/abbrev/package.json", `{"name":"abbrev","version":"1.0.9","license":"ISC","description":"Like ruby's abbrev module, but in js","repository":"git+https://github.com/isaacs/abbrev-js.git"}`+"\n")
	write("abbrev/node_modules/abbrev/LICENSE", "Copyright (c) Isaac Z. Schlueter and Contributors\n\nFixture body.\n")
	format := jsvalue.NewObject()
	for _, v := range []struct {
		k string
		v any
	}{{"copyright", ""}, {"email", false}, {"licenseFile", false}, {"licenseText", false}, {"publisher", false}} {
		format.Set(v.k, jsvalue.NewValue(v.v))
	}
	out = resolve(filepath.Join(dir, "abbrev"), jsvalue.NewValue(format))
	expected := []Field{{"licenses", "ISC"}, {"repository", "https://github.com/isaacs/abbrev-js"}, {"copyright", "Copyright (c) Isaac Z. Schlueter and Contributors"}, {"path", filepath.Join(dir, "abbrev/node_modules/abbrev")}}
	if len(out.Records) != 1 || !reflect.DeepEqual(out.Records[0].Fields, expected) {
		t.Fatal(out.Records)
	}
	for i := 1; i <= 70; i++ {
		name := fmt.Sprintf("m%03d", i)
		write("abbrev/node_modules/"+name+"/package.json", fmt.Sprintf(`{"name":"%s","version":"1.0.0","license":"ISC"}`+"\n", name))
	}
	out = resolve(filepath.Join(dir, "abbrev"), jsvalue.NewValue(format))
	if len(out.Records) != 71 {
		t.Fatalf("got %d", len(out.Records))
	}
}

type controlledScheduler struct{ jobs chan func() }

func (s controlledScheduler) Schedule(f func()) { s.jobs <- f }

func TestRealisticExtraction(t *testing.T) {
	for _, order := range [][]string{{"devtool", "shared", "spare"}, {"spare", "shared", "devtool"}} {
		t.Run(order[0], func(t *testing.T) { testRealisticControlled(t, order) })
	}
}

func testRealisticControlled(t *testing.T, order []string) {
	dir := f006Fixture(t)
	engine := spdx.New(spdx.PinnedTables())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	scheduler := controlledScheduler{jobs: make(chan func(), 128)}
	type answer struct {
		result npmgraph.Result
		err    error
	}
	done := make(chan answer, 1)
	go func() {
		result, err := npmgraph.NewResolver(nil, scheduler, engine, nil).Resolve(ctx, npmgraph.ResolveOptions{Start: dir, Dev: true})
		done <- answer{result, err}
	}()
	next := func() func() {
		t.Helper()
		select {
		case f := <-scheduler.jobs:
			return f
		case <-ctx.Done():
			t.Fatal("resolver scheduling timed out")
			return nil
		}
	}
	for i := 0; i < 3; i++ {
		next()()
	}
	names := []string{"alpha", "beta", "devtool", "gamma", "kappa", "letter", "local", "mono", "shared", "spare", "theta"}
	groups := make(map[string][]func(), len(names))
	for _, name := range names {
		groups[name] = []func(){next(), next(), next()}
	}
	release := append([]string(nil), order...)
	for _, name := range names {
		skip := false
		for _, earlier := range order {
			if name == earlier {
				skip = true
			}
		}
		if !skip {
			release = append(release, name)
		}
	}
	for _, name := range release {
		for _, job := range groups[name] {
			job()
		}
	}
	for i := 0; i < 3; i++ {
		next()()
	}
	var result answer
	select {
	case result = <-done:
	case <-ctx.Done():
		t.Fatal("resolver did not complete")
	}
	resolved, err := result.result, result.err
	if err != nil {
		t.Fatal(err)
	}
	var actual []string
	for _, name := range resolved.Root.DependencyOrder {
		if name == "devtool" || name == "shared" || name == "spare" {
			actual = append(actual, name)
		}
	}
	if !reflect.DeepEqual(actual, order) {
		t.Fatalf("root completion order %v, want %v", actual, order)
	}
	alphaOrder := resolved.Root.Children["alpha"].DependencyOrder
	if !reflect.DeepEqual(alphaOrder, []string{"alpha", "deep", "shared"}) {
		t.Fatalf("alpha dependency order %v", alphaOrder)
	}
	format := jsvalue.NewObject()
	for _, p := range []struct {
		k string
		v any
	}{{"description", "n/a"}, {"audit", "unset"}, {"licenseModified", "no"}, {"publisher", false}} {
		format.Set(p.k, jsvalue.NewValue(p.v))
	}
	extractor := NewExtractor(OSEvidenceFS{}, license.NewClassifier(engine), license.NewCandidates())
	base := []Field{{"description", "n/a"}, {"audit", "unset"}, {"licenseModified", "no"}}
	common := func(id string, value any, fields ...Field) Record {
		f := []Field{{"licenses", value}}
		f = append(f, fields...)
		return Record{ID: id + "@1.0.0", Fields: f}
	}
	path := func(name string) string { return filepath.Join(dir, "node_modules", name) }
	with := func(id string, v any) Record {
		f := append([]Field(nil), base...)
		f = append(f, Field{"path", path(id)})
		return common(id, v, f...)
	}
	want := []Record{
		common("app", "MIT", Field{"description", "Root application"}, Field{"audit", "unset"}, Field{"licenseModified", "no"}, Field{"path", dir}),
		common("alpha", "MIT OR ISC", Field{"repository", "https://code.example/alpha"}, Field{"url", "https://author.example"}, Field{"email", "a@example.org"}, Field{"description", "n/a"}, Field{"audit", "checked"}, Field{"licenseModified", "no"}, Field{"path", path("alpha")}, Field{"licenseFile", "node_modules/alpha/LICENSE"}, Field{"licenseText", "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\""}, Field{"copyright", "Copyright (c) Alpha*"}, Field{"noticeFile", "node_modules/alpha/NOTICE.txt"}),
		common("deep", "BSD-3-Clause", append(append([]Field(nil), base...), Field{"path", path("alpha/node_modules/deep")})...),
		with("shared", "ISC"),
		common("beta", []any{"BSD-3-Clause", "Public Domain", "MIT"}, append([]Field{{"url", "https://beta.example"}}, append(append([]Field(nil), base...), Field{"path", path("beta")})...)...),
		common("gamma", "Apache-2.0", append([]Field{{"private", true}}, append(append([]Field(nil), base...), Field{"path", path("gamma")})...)...),
		common("kappa", "Apache*", Field{"description", "Apache License"}, Field{"audit", "unset"}, Field{"licenseModified", "no"}, Field{"path", path("kappa")}, Field{"licenseFile", "node_modules/kappa/README.md"}, Field{"licenseText", "Apache License\n\nAutomatic detection."}),
		with("letter", "Custom: MY-LICENSE.md"),
		common("local", "MIT*", Field{"description", "n/a"}, Field{"audit", "unset"}, Field{"licenseModified", "no"}, Field{"path", path("local")}, Field{"licenseFile", "node_modules/local/LICENSE"}, Field{"licenseText", "Permission is hereby granted, free of charge, to any"}),
		with("mono", nil), with("theta", "ISC*"),
		common("devtool", "ISC", Field{"description", "n/a"}, Field{"licenseModified", "no"}, Field{"path", path("devtool")}),
		with("spare", "Public Domain"),
	}
	got, err := extractor.Extract(resolved.Root, NewTable(), Options{Format: jsvalue.NewValue(format), BasePath: dir})
	if err != nil {
		t.Fatal(err)
	}
	expected := append([]Record(nil), want...)
	if order[0] == "spare" {
		expected[len(expected)-1], expected[len(expected)-2] = expected[len(expected)-2], expected[len(expected)-1]
	}
	if !reflect.DeepEqual(got.Records, expected) {
		t.Fatalf("got %#v\nwant %#v", got.Records, expected)
	}
}
