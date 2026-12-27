package jsvalue

import "testing"

func TestOwnKeys(t *testing.T) {
	o := NewObject()
	for _, k := range []string{"b", "10", "2", "a", "01", "4294967295", "0"} {
		o.Set(k, NewValue(true))
	}
	want := []string{"0", "2", "10", "b", "a", "01", "4294967295"}
	got := o.OwnKeys()
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestNewObject(t *testing.T) {
	a, b := NewObject(), NewObject()
	if a == b || len(a.keys) != 0 {
		t.Fatal("object identity or keys")
	}
}

func TestSet(t *testing.T) {
	o := NewObject()
	o.Set("a", NewValue(1))
	o.Set("b", NewValue(2))
	o.Set("a", NewValue(3))
	if len(o.keys) != 2 || o.keys[0] != "a" || o.values["a"] != NewValue(3) {
		t.Fatal(o)
	}
	p := NewObject()
	o.Set("__proto__", NewValue(p))
	if o.prototype != p || len(o.keys) != 2 {
		t.Fatal("prototype assignment")
	}
}

func TestGet(t *testing.T) {
	o := NewObject()
	o.Set("a", Undefined)
	if v, ok := o.Get("a"); !ok || v.Kind != UndefinedKind {
		t.Fatal("own undefined")
	}
	if v, ok := o.Get("z"); ok || v.Kind != UndefinedKind {
		t.Fatal("missing")
	}
	p := NewObject()
	p.Set("inherited", NewValue(true))
	o.Set("__proto__", NewValue(p))
	if v, ok := o.Get("inherited"); !ok || !Truthy(v) {
		t.Fatal("prototype lookup")
	}
	if v, ok := NewObject().Get("toString"); !ok || !Truthy(v) {
		t.Fatal("standard prototype")
	}
}

func TestDelete(t *testing.T) {
	o := NewObject()
	o.Set("a", NewValue(1))
	o.Set("b", NewValue(2))
	o.Delete("a")
	o.Set("a", NewValue(3))
	if len(o.keys) != 2 || o.keys[0] != "b" || o.keys[1] != "a" {
		t.Fatal(o.keys)
	}
}
