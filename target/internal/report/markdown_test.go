package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestMarkdown(t *testing.T) {
	r := records.NewSet()
	o := jsvalue.NewObject()
	o.Set("licenses", jsvalue.String("MIT"))
	o.Set("repository", jsvalue.String("/path/to/foo"))
	o.Set("tail", jsvalue.String("end\r\n"))
	r.Set("foo", o)
	if x := AsMarkdown(r, jsvalue.Undefined()); x != "[foo](/path/to/foo) - MIT" {
		t.Fatal(x)
	}
	s := jsvalue.NewObject()
	s.Set("tail", jsvalue.Bool(true))
	if x := AsMarkdown(r, jsvalue.ObjectValue(s)); x != " - **[foo](/path/to/foo)**\n    - tail: end\r\n" {
		t.Fatal(x)
	}
}
