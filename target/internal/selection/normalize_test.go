package selection

import (
	"reflect"
	"strconv"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/termstyle"
)

func TestNormalizeRecord(t *testing.T) {
	for _, tc := range []struct {
		lic           jsvalue.Value
		priv, unknown bool
		want          jsvalue.Value
	}{{jsvalue.String("MIT*"), true, true, jsvalue.String("UNLICENSED")}, {jsvalue.String("MIT*"), false, true, jsvalue.String("UNKNOWN")}, {jsvalue.Null(), false, false, jsvalue.String("UNKNOWN")}, {jsvalue.Array([]jsvalue.Value{jsvalue.String("MIT*"), jsvalue.String("ISC")}), false, true, jsvalue.Array([]jsvalue.Value{jsvalue.String("MIT*"), jsvalue.String("ISC")})}, {jsvalue.Array([]jsvalue.Value{jsvalue.String("*"), jsvalue.String("ISC")}), false, true, jsvalue.String("UNKNOWN")}} {
		o := jsvalue.NewObject()
		o.Set("licenses", tc.lic)
		o.Set("private", jsvalue.Bool(tc.priv))
		if err := NormalizeRecord(o, tc.unknown, termstyle.State{}, false); err != nil {
			t.Fatal(err)
		}
		got, _ := o.Get("licenses")
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("got %#v want %#v", got, tc.want)
		}
		if o.Keys()[0] != "licenses" {
			t.Fatal(o.Keys())
		}
	}
}
func TestNormalizeColor(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("licenses", jsvalue.String("MIT*"))
	o.Set("private", jsvalue.Bool(true))
	s := termstyle.State{Stdout: termstyle.Stream{Enabled: true, Level: 1}}
	if err := NormalizeRecord(o, true, s, true); err != nil {
		t.Fatal(err)
	}
	v, _ := o.Get("licenses")
	if v.Text != "\x1b[1m\x1b[31mUNLICENSED\x1b[39m\x1b[22m" {
		t.Fatal(v.Text)
	}
}
func TestOnlyUnknown(t *testing.T) {
	s := records.NewSet()
	for i, v := range []jsvalue.Value{jsvalue.String("MIT*"), jsvalue.String("UNKNOWN"), jsvalue.String("Undefined"), jsvalue.Array([]jsvalue.Value{jsvalue.String("MIT*"), jsvalue.String("ISC")}), jsvalue.Array([]jsvalue.Value{jsvalue.String("*"), jsvalue.String("ISC")})} {
		o := jsvalue.NewObject()
		o.Set("licenses", v)
		s.Set(strconv.Itoa(i), o)
	}
	out, err := OnlyUnknown(s)
	if err != nil || !reflect.DeepEqual(out.Keys(), []string{"0", "1", "4"}) {
		t.Fatalf("%v %v", out.Keys(), err)
	}
	empty, err := OnlyUnknown(records.NewSet())
	if err != nil || len(empty.Keys()) != 0 {
		t.Fatal(err)
	}
}
