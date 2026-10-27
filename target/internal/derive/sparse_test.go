package derive

import (
	"testing"
	"theseus.local/licensechecker/model"
)

func TestLicenseMapPreservesHolesAndPresentUndefined(t *testing.T) {
	for _, field := range []string{"license", "licenses"} {
		for _, present := range []bool{false, true} {
			a := model.NewArray(model.Undefined(), model.String("MIT"), model.Undefined())
			if !present {
				a.DeleteIndex(0)
			}
			a.DeleteIndex(2)
			n, r := model.NewObject(), model.NewObject()
			n.Set(field, model.ArrayValue(a))
			d := New(nil, classifier(), nil, nil)
			if err := d.licenses(n, r); err != nil {
				t.Fatal(err)
			}
			got := r.Get("licenses").Array()
			if got == a || len(got.Elements) != 3 {
				t.Fatal("map identity/length")
			}
			v, ok := got.LookupIndex(0)
			if ok != present || v.Kind() != model.UndefinedKind {
				t.Fatalf("present=%v got=%v kind=%v", present, ok, v.Kind())
			}
			if v, ok = got.LookupIndex(1); !ok || v.String() != "MIT" {
				t.Fatal("mapped string")
			}
			if _, ok = got.LookupIndex(2); ok {
				t.Fatal("trailing hole became own Undefined")
			}
			if _, ok = a.LookupIndex(0); ok != present {
				t.Fatal("input mutated")
			}
		}
	}
}
