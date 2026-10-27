package model

import (
	"reflect"
	"testing"
)

func TestObjectOrderPresenceAndPrototype(t *testing.T) {
	o := NewObject()
	for _, k := range []string{"b", "10", "2", "01", "4294967295", "4294967294", "-0", "a"} {
		o.Set(k, Undefined())
	}
	if _, ok := o.Lookup("b"); !ok {
		t.Fatal("present undefined missing")
	}
	if _, ok := o.Lookup("missing"); ok {
		t.Fatal("missing present")
	}
	o.Set("b", Bool(false))
	o.Delete("a")
	o.Set("a", Null())
	o.Delete("b")
	o.Set("b", Number(1))
	if got, want := o.Keys(), []string{"2", "10", "4294967294", "01", "4294967295", "-0", "a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	for _, k := range []string{"constructor", "toString", "hasOwnProperty"} {
		if o.OrdinaryGet(k).Kind() != FunctionKind {
			t.Fatal(k)
		}
		if _, ok := o.Lookup(k); ok {
			t.Fatal("inherited own")
		}
	}
	p := NewObject()
	p.Set("x", String("inherited"))
	o.OrdinarySet("__proto__", ObjectValue(p))
	if o.OrdinaryGet("x").String() != "inherited" {
		t.Fatal("prototype")
	}
	if _, ok := o.Lookup("__proto__"); ok {
		t.Fatal("accessor became own")
	}
	o.Set("__proto__", String("own"))
	o.OrdinarySet("__proto__", Number(2))
	if o.Get("__proto__").Number() != 2 {
		t.Fatal("own data overrides accessor")
	}
	keys, _ := OwnKeys(String("😀"))
	if !reflect.DeepEqual(keys, []string{"0", "1"}) {
		t.Fatal(keys)
	}
	if _, e := OwnKeys(Undefined()); e == nil {
		t.Fatal("undefined boxing")
	}
}
