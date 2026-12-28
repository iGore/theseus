package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestCountLicenses(t *testing.T) {
	r := records.NewSet()
	for i, v := range []jsvalue.Value{jsvalue.Array([]jsvalue.Value{jsvalue.String("MIT"), jsvalue.String("ISC")}), jsvalue.String("ISC"), jsvalue.String("ISC")} {
		o := jsvalue.NewObject()
		o.Set("licenses", v)
		r.Set(string(rune('a'+i)), o)
	}
	o := CountLicenses(r)
	k := o.Keys()
	if len(k) != 2 || k[0] != "ISC" || k[1] != "MIT,ISC" {
		t.Fatal(k)
	}
	v, _ := o.Get("ISC")
	if v.Number != 2 {
		t.Fatal(v)
	}
}
func TestAsSummary(t *testing.T) {
	r := records.NewSet()
	o := jsvalue.NewObject()
	o.Set("licenses", jsvalue.String("MIT"))
	r.Set("foo", o)
	s, e := AsSummary(r)
	if e != nil || s != "└─ MIT: 1\n" {
		t.Fatalf("%q %v", s, e)
	}
}
