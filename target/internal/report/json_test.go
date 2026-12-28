package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestJSON(t *testing.T) {
	r := records.NewSet()
	s, e := AsJSON(r)
	if s != "{}\n" || e != nil {
		t.Fatalf("%q %v", s, e)
	}
	o := jsvalue.NewObject()
	o.Set("licenses", jsvalue.String("MIT"))
	r.Set("foo", o)
	s, e = AsJSON(r)
	if e != nil || s != "{\n  \"foo\": {\n    \"licenses\": \"MIT\"\n  }\n}\n" {
		t.Fatalf("%q %v", s, e)
	}
}
