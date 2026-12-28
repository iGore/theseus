package records

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestProjectCustom(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("path", jsvalue.String("/audit/desk"))
	s := jsvalue.NewObject()
	s.Set("dependencyPath", jsvalue.String("schema path"))
	s.Set("path", jsvalue.String("fallback"))
	out := jsvalue.NewObject()
	if e := ProjectCustom(m, out, jsvalue.ObjectValue(s), true); e != nil {
		t.Fatal(e)
	}
	d, _ := out.Get("dependencyPath")
	p, _ := out.Get("path")
	if d.Text != "schema path" || p.Text != "/audit/desk" {
		t.Fatal(d, p)
	}
	s.Set("path", jsvalue.Bool(false))
	out = jsvalue.NewObject()
	if e := ProjectCustom(m, out, jsvalue.ObjectValue(s), false); e != nil {
		t.Fatal(e)
	}
	if _, ok := out.Get("path"); ok {
		t.Fatal("path")
	}
}
