package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestCSV(t *testing.T) {
	r := records.NewSet()
	o := jsvalue.NewObject()
	o.Set("licenses", jsvalue.String("MIT"))
	o.Set("repository", jsvalue.String("/path/to/foo"))
	r.Set("foo", o)
	if x := AsCSV(r, jsvalue.Undefined(), ""); x != "\"module name\",\"license\",\"repository\"\n\"foo\",\"MIT\",\"/path/to/foo\"" {
		t.Fatal(x)
	}
	s := jsvalue.NewObject()
	s.Set("10", jsvalue.Bool(false))
	s.Set("2", jsvalue.Bool(false))
	if x := AsCSV(r, jsvalue.ObjectValue(s), "p"); x != "\"component\",\"module name\",\"2\",\"10\"\n\"p\",\"foo\",\"undefined\",\"undefined\"" {
		t.Fatal(x)
	}
}
