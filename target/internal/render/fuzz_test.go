package render

import (
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func FuzzReferenceGraphs(f *testing.F) {
	f.Add("MIT", true)
	f.Add("UNKNOWN", false)
	f.Fuzz(func(t *testing.T, name string, cycle bool) {
		root := model.NewObject()
		child := model.NewObject()
		child.Set("licenses", model.String(strings.ReplaceAll(name, "\n", "")))
		root.Set("a", model.ObjectValue(child))
		root.Set("b", model.ObjectValue(child))
		if cycle {
			child.Set("root", model.ObjectValue(root))
		}
		_, err := EncodeJSON(model.ObjectValue(root), "  ")
		if (err != nil) != cycle {
			t.Fatalf("cycle=%v error=%v", cycle, err)
		}
		first, err := AsTree(root)
		if err != nil {
			t.Fatal(err)
		}
		second, err := AsTree(root)
		if err != nil || first != second {
			t.Fatal("nondeterministic tree", err)
		}
		if cycle && strings.Count(first, "root (circular ref.)\n") != 2 {
			t.Fatal("ancestor identity lost")
		}
	})
}

func FuzzJSONRoundtrip(f *testing.F) {
	for _, s := range []string{"", "<>&\x00\u2028", "😀", "a\nb", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v := model.String(s)
		encoded, e := EncodeJSON(v, "")
		if e != nil {
			t.Fatal(e)
		}
		got, e := orderedjson.DecodeJSON([]byte(encoded))
		if e != nil {
			t.Fatal(e)
		}
		if !model.StrictEqual(v, got) {
			t.Fatalf("roundtrip %q", encoded)
		}
	})
}
func FuzzUTF16Keys(f *testing.F) {
	f.Add(uint16(0xd800), uint16(0xdc00))
	f.Add(uint16(0xdfff), uint16(10))
	f.Fuzz(func(t *testing.T, a, b uint16) {
		u := model.JSStringFromUnits([]uint16{a, b})
		o := model.NewObject()
		o.Set(model.KeyString(u), model.StringValue(u))
		s, e := EncodeJSON(model.ObjectValue(o), "  ")
		if e != nil {
			t.Fatal(e)
		}
		v, e := orderedjson.DecodeJSON([]byte(s))
		if e != nil {
			t.Fatal(e)
		}
		keys := v.Object().Keys()
		if len(keys) != 1 || model.KeyJSString(keys[0]).Compare(u) != 0 || v.Object().Get(keys[0]).JSString().Compare(u) != 0 {
			t.Fatalf("lost units in %q", s)
		}
	})
}
