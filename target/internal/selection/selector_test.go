package selection

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
)

func TestSelector(t *testing.T) {
	s := NewSelector(spdx.New(spdx.PinnedTables()), nil)
	table := &records.Table{Records: []records.Record{{ID: "a", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}, {ID: "b", Fields: []records.Field{{Key: "licenses", Value: "ISC"}}}, {ID: "c", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}}
	o, err := s.Select(table, nil, Options{Packages: "a", ExcludePackages: "b"})
	if err != nil || len(o.Table.Records) != 2 || o.Table.Records[1].ID != "c" {
		t.Fatal(o, err)
	}
	o, err = s.Select(table, nil, Options{OnlyUnknown: true})
	if err != nil || o.CallbackErr == nil {
		t.Fatal(o, err)
	}
	o, err = s.Select(table, nil, Options{Packages: "missing"})
	if err != nil || o.CallbackErr != nil || len(o.Table.Records) != 0 {
		t.Fatal(o, err)
	}
	table.Records[0].Fields[0].Value = 42
	_, err = s.Select(table, nil, Options{Unknown: true, Exclude: jsvalue.NewValue(",")})
	if err == nil || !strings.Contains(err.Error(), "map") {
		t.Fatal(err)
	}
}

func TestSelectionRealisticFixture(t *testing.T) {
	dir := f006Fixture(t)
	engine := spdx.New(spdx.PinnedTables())
	result, err := npmgraph.NewResolver(nil, nil, engine, nil).Resolve(context.Background(), npmgraph.ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	format := jsvalue.NewObject()
	for _, p := range []struct {
		k string
		v any
	}{{"description", "n/a"}, {"audit", "unset"}, {"licenseModified", "no"}, {"publisher", false}} {
		format.Set(p.k, jsvalue.NewValue(p.v))
	}
	table, err := records.NewExtractor(records.OSEvidenceFS{}, license.NewClassifier(engine), license.NewCandidates()).Extract(result.Root, records.NewTable(), records.Options{Format: jsvalue.NewValue(format), BasePath: dir})
	if err != nil {
		t.Fatal(err)
	}
	base := []records.Field{{Key: "description", Value: "n/a"}, {Key: "audit", Value: "unset"}, {Key: "licenseModified", Value: "no"}}
	common := func(id string, v any, fields ...records.Field) records.Record {
		return records.Record{ID: id + "@1.0.0", Fields: append([]records.Field{{Key: "licenses", Value: v}}, fields...)}
	}
	path := func(name string) string { return filepath.Join(dir, "node_modules", name) }
	with := func(id string, v any) records.Record {
		f := append([]records.Field(nil), base...)
		f = append(f, records.Field{Key: "path", Value: path(id)})
		return common(id, v, f...)
	}
	want := []records.Record{
		common("alpha", "MIT OR ISC", records.Field{Key: "repository", Value: "https://code.example/alpha"}, records.Field{Key: "url", Value: "https://author.example"}, records.Field{Key: "email", Value: "a@example.org"}, records.Field{Key: "description", Value: "n/a"}, records.Field{Key: "audit", Value: "checked"}, records.Field{Key: "licenseModified", Value: "no"}, records.Field{Key: "path", Value: path("alpha")}, records.Field{Key: "licenseFile", Value: "node_modules/alpha/LICENSE"}, records.Field{Key: "licenseText", Value: "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\""}, records.Field{Key: "copyright", Value: "Copyright (c) Alpha*"}, records.Field{Key: "noticeFile", Value: "node_modules/alpha/NOTICE.txt"}),
		common("app", "MIT", records.Field{Key: "description", Value: "Root application"}, records.Field{Key: "audit", Value: "unset"}, records.Field{Key: "licenseModified", Value: "no"}, records.Field{Key: "path", Value: dir}),
		common("beta", []any{"BSD-3-Clause", "Public Domain", "MIT"}, append([]records.Field{{Key: "url", Value: "https://beta.example"}}, append(append([]records.Field(nil), base...), records.Field{Key: "path", Value: path("beta")})...)...),
		common("deep", "BSD-3-Clause", append(append([]records.Field(nil), base...), records.Field{Key: "path", Value: path("alpha/node_modules/deep")})...),
		common("devtool", "ISC", records.Field{Key: "description", Value: "n/a"}, records.Field{Key: "licenseModified", Value: "no"}, records.Field{Key: "path", Value: path("devtool")}),
		common("gamma", "UNLICENSED", append([]records.Field{{Key: "private", Value: true}}, append(append([]records.Field(nil), base...), records.Field{Key: "path", Value: path("gamma")})...)...),
		common("kappa", "Apache*", records.Field{Key: "description", Value: "Apache License"}, records.Field{Key: "audit", Value: "unset"}, records.Field{Key: "licenseModified", Value: "no"}, records.Field{Key: "path", Value: path("kappa")}, records.Field{Key: "licenseFile", Value: "node_modules/kappa/README.md"}, records.Field{Key: "licenseText", Value: "Apache License\n\nAutomatic detection."}), with("letter", "Custom: MY-LICENSE.md"),
		common("local", "MIT*", records.Field{Key: "description", Value: "n/a"}, records.Field{Key: "audit", Value: "unset"}, records.Field{Key: "licenseModified", Value: "no"}, records.Field{Key: "path", Value: path("local")}, records.Field{Key: "licenseFile", Value: "node_modules/local/LICENSE"}, records.Field{Key: "licenseText", Value: "Permission is hereby granted, free of charge, to any"}), with("mono", "UNKNOWN"), with("shared", "ISC"), with("spare", "Public Domain"), with("theta", "ISC*")}
	s := NewSelector(engine, nil)
	out, err := s.Select(table, nil, Options{})
	if err != nil || !reflect.DeepEqual(out.Table.Records, want) {
		t.Fatalf("got %#v\nwant %#v\nerr %v", out.Table.Records, want, err)
	}
	for _, c := range []struct {
		opts  Options
		names string
	}{{Options{OnlyUnknown: true}, "kappa local mono theta"}, {Options{Exclude: jsvalue.NewValue("MIT, BSD")}, "devtool gamma kappa letter mono shared spare theta"}, {Options{Packages: "app@1.0.0;gamma@1.0.0", ExcludePackages: "alpha@1.0.0", ExcludePrivatePackages: true}, "app beta deep devtool kappa letter local mono shared spare theta"}} {
		out, err = s.Select(table, nil, c.opts)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range out.Table.Records {
			got = append(got, strings.TrimSuffix(r.ID, "@1.0.0"))
		}
		if strings.Join(got, " ") != c.names {
			t.Fatalf("got %v want %s", got, c.names)
		}
	}
}
func TestSelectorExclusionAndScopedCases(t *testing.T) {
	s := NewSelector(spdx.New(spdx.PinnedTables()), nil)
	t.Run("mixed unknown", func(t *testing.T) {
		table := &records.Table{Records: []records.Record{{ID: "a", Fields: []records.Field{{Key: "licenses", Value: []any{"MIT", "UNKNOWN"}}}}, {ID: "b", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}}
		out, err := s.Select(table, nil, Options{Exclude: jsvalue.NewValue("MIT")})
		if err != nil || len(out.Table.Records) != 1 || out.Table.Records[0].ID != "a" {
			t.Fatal(out, err)
		}
	})
	t.Run("scoped", func(t *testing.T) {
		table := &records.Table{Records: []records.Record{{ID: "@scope/a@1", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}, {ID: "a@1", Fields: []records.Field{{Key: "licenses", Value: "ISC"}}}}}
		out, err := s.Select(table, nil, Options{Packages: "@scope/a@1"})
		if err != nil || len(out.Table.Records) != 1 || out.Table.Records[0].ID != "@scope/a@1" {
			t.Fatal(out, err)
		}
	})
	t.Run("undefined", func(t *testing.T) {
		table := &records.Table{Records: []records.Record{{ID: "beta", Fields: []records.Field{{Key: "licenses", Value: []any{"ISC", jsvalue.Undefined}}}}}}
		_, err := s.Select(table, nil, Options{Exclude: jsvalue.NewValue("MIT")})
		if err == nil || !strings.Contains(err.Error(), "indexOf") {
			t.Fatal(err)
		}
	})
}
