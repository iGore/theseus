package args

import (
	"bytes"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestCompleteSchema(t *testing.T) {
	p := New(Context{CWD: "/work", Home: "/home/u", Warnings: &bytes.Buffer{}})
	names := []string{"production", "development", "json", "csv", "csvComponentPrefix", "markdown", "out", "unknown", "onlyunknown", "version", "color", "start", "help", "relativeLicensePath", "exclude", "customPath", "customFormat", "files", "summary", "failOn", "onlyAllow", "direct", "packages", "excludePackages", "excludePrivatePackages"}
	schema := p.Known()
	if len(schema) != 25 {
		t.Fatal(len(schema))
	}
	for i, s := range schema {
		if s.Name != names[i] {
			t.Fatal(i, s)
		}
		t.Run(s.Name, func(t *testing.T) {
			empty, e := p.Raw([]string{})
			if e != nil {
				t.Fatal(e)
			}
			if _, ok := empty.Values.Lookup(s.Name); ok {
				t.Fatal("invented default")
			}
			argv := []string{"node", "tool", "--" + s.Name}
			switch s.Type {
			case StringType:
				argv = append(argv, " a; b ")
			case PathType:
				argv = append(argv, "nested/../out")
			case UnsupportedType:
				argv = append(argv, "{}")
			}
			r, e := p.Raw(argv)
			if e != nil {
				t.Fatal(e)
			}
			v, ok := r.Values.Lookup(s.Name)
			if s.Type == UnsupportedType {
				if ok {
					t.Fatal("unsupported accepted")
				}
				return
			}
			if !ok {
				t.Fatal("missing")
			}
			switch s.Type {
			case BooleanType:
				if !model.StrictEqual(v, model.Bool(true)) {
					t.Fatal(v)
				}
				r, e = p.Raw([]string{"n", "t", "--no-" + s.Name})
				if e != nil || r.Values.Get(s.Name).Bool() {
					t.Fatal("negation", e)
				}
			case StringType:
				if v.String() != " a; b " {
					t.Fatal(v)
				}
			case PathType:
				if v.String() != "/work/out" {
					t.Fatal(v)
				}
			}
		})
	}
	schema[0].Name = "broken"
	if p.Known()[0].Name != "production" {
		t.Fatal("schema leaked")
	}
	short := p.Shorts()
	if len(short) != 2 {
		t.Fatal(short)
	}
	short["h"][0] = "broken"
	if p.Shorts()["h"][0] != "--help" {
		t.Fatal("shorts leaked")
	}
}
