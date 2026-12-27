package jsvalue

import (
	"reflect"
	"testing"
)

func TestDefineOwn(t *testing.T) {
	o := NewObject()
	o.DefineOwn("a", NewValue(1))
	o.DefineOwn("b", NewValue(2))
	o.DefineOwn("a", NewValue(3))
	if !reflect.DeepEqual(o.OwnKeys(), []string{"a", "b"}) {
		t.Fatal(o.OwnKeys())
	}
	if v, _ := o.Get("a"); v.Data != float64(3) {
		t.Fatal(v)
	}
	p := NewObject()
	p.DefineOwn("__proto__", NewValue(4))
	if !reflect.DeepEqual(p.OwnKeys(), []string{"__proto__"}) {
		t.Fatal(p.OwnKeys())
	}
	if v, _ := p.Get("__proto__"); v.Data != float64(4) {
		t.Fatal(v)
	}
	q := NewObject()
	for _, k := range []string{"10", "2", "a"} {
		q.DefineOwn(k, NewValue(1))
	}
	if !reflect.DeepEqual(q.OwnKeys(), []string{"2", "10", "a"}) {
		t.Fatal(q.OwnKeys())
	}
}
