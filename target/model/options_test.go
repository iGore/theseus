package model

import "testing"

func TestOptionsDoNotDefaultOrCopy(t *testing.T) {
	o := NewObject()
	f := FunctionValue(NewFunction("f", "f"))
	o.Set("unknown", f)
	p := ParseOptions{Values: o}
	s := ScanOptions{Values: p.Values}
	if p.Values != o || s.Values != o || !StrictEqual(s.Values.Get("unknown"), f) {
		t.Fatal("bag identity")
	}
	if len(o.Keys()) != 1 {
		t.Fatal("inserted defaults")
	}
}
