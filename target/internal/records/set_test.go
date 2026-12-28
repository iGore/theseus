package records

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestNewSet(t *testing.T) {
	s := NewSet()
	a := jsvalue.NewObject()
	b := jsvalue.NewObject()
	c := jsvalue.NewObject()
	s.Set("x@1", a)
	s.Set("y@1", b)
	s.Set("x@1", c)
	if !reflect.DeepEqual(s.Keys(), []string{"x@1", "y@1"}) {
		t.Fatal(s.Keys())
	}
	got, _ := s.Get("x@1")
	if got != c {
		t.Fatal(got)
	}
}
func TestNewSetStartsEmpty(t *testing.T) {
	s := NewSet()
	if s == nil || s.entries == nil || len(s.Keys()) != 0 {
		t.Fatal(s)
	}
}
func TestSetGetMissingAndDeleteReinsert(t *testing.T) {
	s := NewSet()
	if got, ok := s.Get("x@1"); got != nil || ok {
		t.Fatal(got, ok)
	}
	a, b := jsvalue.NewObject(), jsvalue.NewObject()
	s.Set("x@1", a)
	s.Set("y@1", b)
	if got, ok := s.Get("x@1"); !ok || got != a {
		t.Fatal(got, ok)
	}
	s.Delete("x@1")
	s.Set("x@1", a)
	if got := s.Keys(); !reflect.DeepEqual(got, []string{"y@1", "x@1"}) {
		t.Fatal(got)
	}
}
func TestSetReplaceRetainsPositionAndValue(t *testing.T) {
	s := NewSet()
	makeRow := func(license string) *jsvalue.Object {
		o := jsvalue.NewObject()
		o.Set("licenses", jsvalue.String(license))
		return o
	}
	s.Set("x@1", makeRow("MIT"))
	s.Set("y@1", makeRow("ISC"))
	s.Set("x@1", makeRow("Apache"))
	if got := s.Keys(); !reflect.DeepEqual(got, []string{"x@1", "y@1"}) {
		t.Fatal(got)
	}
	row, ok := s.Get("x@1")
	if !ok {
		t.Fatal("missing x")
	}
	license, _ := row.Get("licenses")
	if license.Text != "Apache" {
		t.Fatal(license)
	}
}
