package render

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

func TestColorManifest(t *testing.T) {
	b, e := os.ReadFile(fixtureRoot + "/color/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	m, e := orderedjson.DecodeJSON(b)
	if e != nil {
		t.Fatal(e)
	}
	cases, e := model.Property(m, "cases")
	if e != nil {
		t.Fatal(e)
	}
	if len(cases.Array().Elements) != 3 {
		t.Fatal("color count")
	}
	for _, c := range cases.Array().Elements {
		id, _ := model.Property(c, "id")
		t.Run(id.String(), func(t *testing.T) {
			v, _ := model.Property(c, "inputRecords")
			enabled, _ := model.Property(c, "globalChalkEnabled")
			s := style.New(style.Profile{Enabled: model.Truthy(enabled), Level: 1})
			r := v.Object()
			_, e := New(s).Format(r, RenderOptions{Color: model.Bool(true)})
			if e != nil {
				t.Fatal(e)
			}
			want, _ := model.Property(c, "expectedRecords")
			if want.Kind() != model.UndefinedKind {
				actual, e := EncodeJSON(v, "")
				if e != nil {
					t.Fatal(e)
				}
				expected, e := EncodeJSON(want, "")
				if e != nil {
					t.Fatal(e)
				}
				if !bytes.Equal([]byte(actual), []byte(expected)) {
					t.Fatalf("%q want %q", actual, expected)
				}
			} else {
				segments, _ := model.Property(c, "expectedKeySegments")
				a := segments.Array().Elements
				key := s.Blue(a[0].String()) + s.Dim(a[1].String()) + s.Green(a[2].String())
				if len(r.Keys()) != 1 || r.Keys()[0] != key || strings.Contains(key, "1") {
					t.Fatal("scoped version behavior", r.Keys())
				}
			}
		})
	}
}
func TestCollisionAndOutEligibility(t *testing.T) {
	// The second original key is overwritten by the first assignment, then read
	// from its current value when its original-snapshot turn arrives.
	r := model.NewObject()
	a := model.ObjectValue(model.NewObject())
	b := model.ObjectValue(model.NewObject())
	r.Set("x", a)
	r.Set("x@undefined", b)
	_, e := New(nil).Format(r, RenderOptions{Color: model.Bool(true)})
	if e != nil || len(r.Keys()) != 0 {
		t.Fatalf("snapshot collision %v %v", r.Keys(), e)
	}
	r = model.NewObject()
	o := model.NewObject()
	o.Set("licenses", model.String("\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m"))
	r.Set("pkg@1", model.ObjectValue(o))
	s, e := New(nil).Format(r, RenderOptions{Color: model.Bool(true), Out: model.String("out"), JSON: model.Bool(true)})
	if e != nil || len(r.Keys()) != 1 || !strings.Contains(s, `\u001b[31mUNKNOWN`) {
		t.Fatalf("%q %v", s, e)
	}
}
