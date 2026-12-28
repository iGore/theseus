package jsvalue

import "testing"

func TestSetRetainsSlot(t *testing.T) {
	o := NewObject()
	o.Set("a", Number(1))
	o.Set("b", Number(2))
	o.Set("a", Number(3))
	if len(o.entries) != 2 || o.entries[0].key != "a" || o.entries[0].value.Number != 3 || o.entries[1].key != "b" {
		t.Fatalf("entries: %#v", o.entries)
	}
}
func TestGet(t *testing.T) {
	o := NewObject()
	o.Set("a", Bool(false))
	v, ok := o.Get("a")
	if !ok || v.Kind != BooleanKind || v.Boolean {
		t.Fatal(v, ok)
	}
	v, ok = o.Get("b")
	if ok || v.Kind != UndefinedKind {
		t.Fatal(v, ok)
	}
}
func TestDeleteReinsert(t *testing.T) {
	o := NewObject()
	o.Set("a", Number(1))
	o.Set("b", Number(2))
	o.Delete("a")
	o.Set("a", Number(3))
	if len(o.entries) != 2 || o.entries[0].key != "b" || o.entries[1].key != "a" {
		t.Fatal(o.entries)
	}
}
func TestKeys(t *testing.T) {
	o := NewObject()
	for _, k := range []string{"b", "10", "2", "a"} {
		o.Set(k, Null())
	}
	got := o.Keys()
	want := []string{"2", "10", "b", "a"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%v", got)
		}
	}
}
func TestNewObjectEmpty(t *testing.T) {
	o := NewObject()
	if o == nil || len(o.entries) != 0 || len(o.hidden) != 0 {
		t.Fatalf("new object: %#v", o)
	}
}
