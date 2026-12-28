package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestMatchLicenseElement(t *testing.T) {
	x, e := CompileExclusions([]string{"MIT", "Public Domain"})
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		v    jsvalue.Value
		u, m bool
	}{{jsvalue.String("UNKNOWN"), true, false}, {jsvalue.String("MIT"), false, true}, {jsvalue.String("Public Domain"), false, true}} {
		u, m, e := matchLicenseElement(tc.v, x)
		if e != nil || u != tc.u || m != tc.m {
			t.Fatalf("%+v: %v %v %v", tc, u, m, e)
		}
	}
	_, _, e = matchLicenseElement(jsvalue.Number(7), x)
	if e == nil || e.Error() != "TypeError: license.indexOf is not a function" {
		t.Fatal(e)
	}
	_, m, e := matchLicenseElement(jsvalue.String("MIT*x"), Exclusions{Valid: "( MIT )", Invalid: []string{"MIT*"}})
	if e != nil || !m {
		t.Fatalf("last character not removed: %v %v", m, e)
	}
}
func TestFilterLicenses(t *testing.T) {
	x, e := CompileExclusions([]string{"MIT"})
	if e != nil {
		t.Fatal(e)
	}
	in := records.NewSet()
	for _, tc := range []struct {
		k string
		v []jsvalue.Value
	}{{"a", []jsvalue.Value{jsvalue.String("MIT"), jsvalue.String("UNKNOWN")}}, {"b", []jsvalue.Value{jsvalue.String("UNKNOWN"), jsvalue.String("MIT")}}, {"c", []jsvalue.Value{jsvalue.String("MIT"), jsvalue.String("ISC")}}} {
		o := jsvalue.NewObject()
		o.Set("licenses", jsvalue.Array(tc.v))
		in.Set(tc.k, o)
	}
	out, e := FilterLicenses(in, x)
	if e != nil || !reflect.DeepEqual(out.Keys(), []string{"a", "b"}) {
		t.Fatalf("%v %v", out.Keys(), e)
	}
	o := jsvalue.NewObject()
	o.Set("licenses", jsvalue.Array([]jsvalue.Value{jsvalue.String("UNKNOWN"), jsvalue.Number(7)}))
	bad := records.NewSet()
	bad.Set("bad", o)
	out, e = FilterLicenses(bad, x)
	if out != nil || e == nil || e.Error() != "TypeError: license.indexOf is not a function" {
		t.Fatalf("%v %v", out, e)
	}
	o.Set("licenses", jsvalue.String("ISC"))
	out, e = FilterLicenses(bad, Exclusions{Valid: "(  )"})
	if out != nil || e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'type')" {
		t.Fatalf("%v %v", out, e)
	}
}
