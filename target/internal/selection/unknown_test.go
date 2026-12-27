package selection

import (
	"testing"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestIsUnknownLicense(t *testing.T) {
	for _, c := range []struct {
		v    any
		want bool
		bad  bool
	}{{"ISC*", true, false}, {"UNKNOWN", true, false}, {"MIT", false, false}, {[]jsvalue.Value{jsvalue.NewValue("MIT*"), jsvalue.NewValue("ISC")}, false, false}, {[]jsvalue.Value{jsvalue.NewValue("*")}, true, false}, {42, false, true}} {
		got, err := IsUnknownLicense(jsvalue.NewValue(c.v))
		if got != c.want || (err != nil) != c.bad {
			t.Fatalf("%v: %v %v", c.v, got, err)
		}
	}
}
func TestNormalizeLicense(t *testing.T) {
	for _, c := range []struct {
		v     any
		priv  any
		color bool
		want  string
		bad   bool
	}{{"MIT*", true, false, "UNLICENSED", false}, {"MIT*", false, false, "UNKNOWN", false}, {"Undefined", false, false, "Undefined", false}, {"MIT*", false, true, "\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m", false}, {42, false, false, "", true}} {
		r, e := NormalizeLicense(records.Record{Fields: []records.Field{{Key: "licenses", Value: c.v}, {Key: "private", Value: c.priv}}}, true, c.color, ansi.Capability{Enabled: true, Level: 1})
		if (e != nil) != c.bad || (!c.bad && r.Fields[0].Value != c.want) {
			t.Fatalf("%+v %v", r, e)
		}
	}
}
