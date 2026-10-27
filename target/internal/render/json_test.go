package render

import (
	"math"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestOrderedJSON(t *testing.T) {
	o := model.NewObject()
	o.Set("b", model.String("<>&\u2028\u2029\x1b"))
	o.Set("10", model.Number(10))
	o.Set("2", model.Number(2))
	o.Set("missing", model.Undefined())
	o.Set("f", model.FunctionValue(model.NewFunction("f", "function f() {}")))
	u := model.JSStringFromUnits([]uint16{0xd800})
	o.Set(model.KeyString(u), model.StringValue(u))
	s, e := EncodeJSON(model.ObjectValue(o), "")
	want := "{\"2\":2,\"10\":10,\"b\":\"<>&\u2028\u2029\\u001b\",\"\\ud800\":\"\\ud800\"}"
	if e != nil || s != want {
		t.Fatalf("%q want %q %v", s, want, e)
	}
	a := model.NewArray(model.Undefined(), model.FunctionValue(model.NewFunction("f", "f")), model.Number(math.Inf(1)), model.Number(math.Copysign(0, -1)), model.Number(1e-7), model.Number(1e20), model.StringValue(model.JSStringFromUnits([]uint16{0xd83d, 0xde00})))
	s, e = EncodeJSON(model.ArrayValue(a), "")
	if e != nil || s != "[null,null,null,0,1e-7,100000000000000000000,\"😀\"]" {
		t.Fatalf("%q %v", s, e)
	}
	o = model.NewObject()
	o.Set("self", model.ObjectValue(o))
	if _, e = EncodeJSON(model.ObjectValue(o), "  "); e == nil {
		t.Fatal("cycle accepted")
	}
	shared := model.NewObject()
	shared.Set("x", model.Bool(true))
	a = model.NewArray(model.ObjectValue(shared), model.ObjectValue(shared))
	if _, e = EncodeJSON(model.ArrayValue(a), ""); e != nil {
		t.Fatal(e)
	}
}
