package render

import (
	"math"
	"reflect"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestModelConsumerContract(t *testing.T) {
	o := model.NewObject()
	o.Set("b", model.Undefined())
	o.Set("2", model.Null())
	o.Set("1", model.Bool(false))
	o.Set("b", model.Number(2))
	if _, ok := o.Lookup("missing"); ok {
		t.Fatal("missing present")
	}
	o.Set("u", model.Undefined())
	if _, ok := o.Lookup("u"); !ok {
		t.Fatal("present undefined lost")
	}
	o.Delete("b")
	o.Set("b", model.Number(1))
	want := []string{"1", "2", "u", "b"}
	for i, k := range o.Keys() {
		if k != want[i] {
			t.Fatal(o.Keys())
		}
	}
	if !model.Truthy(model.ObjectValue(model.NewObject())) || model.Truthy(model.Null()) {
		t.Fatal("truthiness")
	}
	a := model.NewArray(model.String("a"), model.Null(), model.ArrayValue(model.NewArray(model.String("b"), model.Undefined())))
	s, e := model.ToString(model.ArrayValue(a))
	if e != nil || s != "a,,b," {
		t.Fatalf("%q %v", s, e)
	}
	o.OrdinarySet("__proto__", model.Number(1))
	if _, ok := o.Lookup("__proto__"); ok {
		t.Fatal("prototype assignment repaired")
	}
	if o.OrdinaryGet("constructor").Kind() != model.FunctionKind {
		t.Fatal("missing intrinsic")
	}
}

func TestModelConsumerBoxingUTF16AndIdentity(t *testing.T) {
	u := model.JSStringFromUnits([]uint16{'x', 0xd800, 'y'})
	v := model.StringValue(u)
	keys, err := model.OwnKeys(v)
	if err != nil || !reflect.DeepEqual(keys, []string{"0", "1", "2"}) {
		t.Fatal("UTF-16 boxed keys", keys, err)
	}
	unit, err := model.Property(v, "1")
	if err != nil || !reflect.DeepEqual(unit.JSString().Units(), []uint16{0xd800}) {
		t.Fatal("surrogate storage", unit, err)
	}
	for _, name := range []string{"constructor", "toString", "hasOwnProperty"} {
		if got := model.NewObject().OrdinaryGet(name); got.Kind() != model.FunctionKind {
			t.Fatal("inherited operation", name, got)
		}
	}
	o := model.NewObject()
	ref := model.ObjectValue(o)
	if !model.StrictEqual(ref, model.ObjectValue(o)) || model.StrictEqual(ref, model.ObjectValue(model.NewObject())) {
		t.Fatal("reference identity replaced with structural equality")
	}
	for _, tt := range []struct {
		value model.Value
		want  float64
	}{
		{model.Null(), 0}, {model.Bool(true), 1}, {model.String("0x10"), 16},
		{model.ArrayValue(model.NewArray(model.String("2"))), 2},
	} {
		got, err := model.ToNumber(tt.value)
		if err != nil || got != tt.want {
			t.Fatal("number coercion", got, err)
		}
	}
	n, err := model.ToNumber(model.Undefined())
	if err != nil || !math.IsNaN(n) {
		t.Fatal("undefined number", n, err)
	}
	for _, value := range []model.Value{model.Null(), model.Undefined()} {
		if _, err := model.OwnKeys(value); err == nil {
			t.Fatal("nullish boxing accepted")
		}
	}
}
