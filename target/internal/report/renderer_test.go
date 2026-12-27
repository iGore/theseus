package report

import (
	"os"
	"strings"
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestNewRenderer(t *testing.T) {
	if NewRenderer() == nil {
		t.Fatal("nil")
	}
}

func TestRendererCompleteExamples(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/report-rendering/SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	example := func(heading string, finalLF bool) string {
		t.Helper()
		s := string(raw)
		i := strings.Index(s, heading)
		if i < 0 {
			t.Fatal(heading)
		}
		s = s[i:]
		i = strings.Index(s, "```")
		if i < 0 {
			t.Fatal(heading)
		}
		s = s[i+3:]
		i = strings.IndexByte(s, '\n')
		s = s[i+1:]
		i = strings.Index(s, "\n```")
		if i < 0 {
			t.Fatal(heading)
		}
		s = s[:i]
		if finalLF {
			s += "\n"
		}
		return s
	}
	obj := jsvalue.DecodeJSONValue([]byte(fixtureJSON)).Data.(*jsvalue.Object)
	table := records.NewTable()
	for _, id := range obj.OwnKeys() {
		v, _ := obj.Get(id)
		fields := v.Data.(*jsvalue.Object)
		r := records.Record{ID: id}
		for _, k := range fields.OwnKeys() {
			v, _ := fields.Get(k)
			r.Fields = append(r.Fields, records.Field{Key: k, Value: v})
		}
		table.Set(r)
	}
	format := jsvalue.DecodeJSONValue([]byte(`{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}`))
	for _, tc := range []struct {
		name, heading string
		opts          RenderOptions
		lf            bool
	}{
		{"json", "### JSON\n", RenderOptions{JSON: true}, true},
		{"tree", "### Tree\n", RenderOptions{}, true},
		{"summary", "### Summary\n", RenderOptions{Summary: true}, true},
		{"csv", "### CSV custom\n", RenderOptions{CSV: true, CustomFormat: format}, false},
		{"markdown", "### Markdown custom\n", RenderOptions{Markdown: true, CustomFormat: format}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewRenderer().Render(table, tc.opts)
			want := example(tc.heading, tc.lf)
			if err != nil || got != want {
				t.Fatalf("got %q\nwant %q\n%v", got, want, err)
			}
		})
	}
	for i := range table.Records {
		r := &table.Records[i]
		for j := range r.Fields {
			if r.Fields[j].Key != "licenseText" {
				continue
			}
			switch r.ID {
			case "alpha@1.0.0":
				r.Fields[j].Value = "Copyright (c) Alpha  Copyright (c) Other  License 'body'"
			case "kappa@1.0.0":
				r.Fields[j].Value = "Apache License  Automatic detection."
			}
		}
	}
	got, err := NewRenderer().Render(table, RenderOptions{JSON: true, CSV: true, Markdown: true, Summary: true})
	want := example("### Mixed flags: complete collision output", true)
	if err != nil || got != want {
		t.Fatalf("collision mismatch: %v\n%q\nwant %q", err, got, want)
	}
}

func TestRendererPrecedence(t *testing.T) {
	r := NewRenderer()
	table := records.NewTable()
	for _, tc := range []struct {
		opts RenderOptions
		want string
	}{
		{RenderOptions{JSON: true, CSV: true}, "{}\n"},
		{RenderOptions{CSV: true, Markdown: true}, `"module name","license","repository"`},
		{RenderOptions{Markdown: true, Summary: true}, "\n"},
		{RenderOptions{Summary: true}, ""},
		{RenderOptions{}, ""},
	} {
		got, err := r.Render(table, tc.opts)
		if err != nil || got != tc.want {
			t.Fatalf("%q %v", got, err)
		}
	}
	table.Set(records.Record{ID: "x", Fields: []records.Field{{Key: "licenses", Value: "hasOwnProperty"}}})
	if got, err := r.Render(table, RenderOptions{Summary: true}); got != "" || err == nil {
		t.Fatal(got, err)
	}
}

func TestRendererSelectedPackageOrder(t *testing.T) {
	table := records.NewTable()
	table.Set(records.Record{ID: "readable-stream@1.1.14"})
	table.Set(records.Record{ID: "y18n@3.2.1"})
	got, err := NewRenderer().Render(table, RenderOptions{JSON: true})
	want := "{\n  \"readable-stream@1.1.14\": {},\n  \"y18n@3.2.1\": {}\n}\n"
	if got != want || err != nil {
		t.Fatalf("%q %v", got, err)
	}
}
