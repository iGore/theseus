package model

import (
	"math"
	"testing"
)

func TestToNumber(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value Value
		want  float64
	}{
		{"undefined", Undefined(), math.NaN()}, {"null", Null(), 0},
		{"false", Bool(false), 0}, {"true", Bool(true), 1},
		{"number", Number(-3), -3}, {"NaN", Number(math.NaN()), math.NaN()},
		{"empty", String(""), 0}, {"space", String("\ufeff\u00a0\u2028"), 0},
		{"negative zero", String("-0"), math.Copysign(0, -1)},
		{"decimal", String(" +.5e2 "), 50}, {"hex", String("0x20000000000001"), 9007199254740992},
		{"binary", String("0b101"), 5}, {"octal", String("0O77"), 63},
		{"overflow", String("1e999"), math.Inf(1)}, {"underflow", String("-1e-999"), math.Copysign(0, -1)},
		{"infinity", String("+Infinity"), math.Inf(1)},
		{"empty array", ArrayValue(NewArray()), 0}, {"null slot", ArrayValue(NewArray(Null())), 0},
		{"nested array", ArrayValue(NewArray(ArrayValue(NewArray(String("42"))))), 42},
		{"multiple slots", ArrayValue(NewArray(Number(1), Number(2))), math.NaN()},
		{"object", ObjectValue(NewObject()), math.NaN()},
		{"function", FunctionValue(NewFunction("f", "function f() {}")), math.NaN()},
		{"error", ErrorValue("oops"), math.NaN()},
		{"isolated unit", StringValue(JSStringFromUnits([]uint16{0xd800})), math.NaN()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToNumber(tt.value)
			if err != nil || !(math.IsNaN(got) && math.IsNaN(tt.want) || got == tt.want && math.Signbit(got) == math.Signbit(tt.want)) {
				t.Fatalf("got %v, %v; want %v", got, err, tt.want)
			}
		})
	}
	for _, s := range []string{"NaN", "Inf", "infinity", "0x", "-0x1", "+0b1", "0b2", "1_0", "0x1p2", "1e", "1 2", "\u00851"} {
		got, err := ToNumber(String(s))
		if err != nil || !math.IsNaN(got) {
			t.Errorf("%q = %v, %v", s, got, err)
		}
	}
}

func TestNumberStringBoundaries(t *testing.T) {
	for _, tt := range []struct {
		n    float64
		want string
	}{
		{math.Copysign(0, -1), "0"}, {math.SmallestNonzeroFloat64, "5e-324"},
		{1e-7, "1e-7"}, {1e-6, "0.000001"}, {1e20, "100000000000000000000"},
		{1e21, "1e+21"}, {1000000000000000128, "1000000000000000100"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
	} {
		got, err := ToString(Number(tt.n))
		if err != nil || got != tt.want {
			t.Errorf("%.17g: %q, %v; want %q", tt.n, got, err, tt.want)
		}
	}
}

func TestSparseNumericCoercion(t *testing.T) {
	a := NewArray(Number(7))
	a.DeleteIndex(0)
	n, err := ToNumber(ArrayValue(a))
	if err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if _, own := a.LookupIndex(0); own {
		t.Fatal("coercion restored hole")
	}
	if err := a.SetIndex(2, Number(1)); err != nil {
		t.Fatal(err)
	}
	n, err = ToNumber(ArrayValue(a))
	if err != nil || !math.IsNaN(n) {
		t.Fatal(n, err)
	}
	cycle := NewArray()
	cycle.Elements = append(cycle.Elements, ArrayValue(cycle))
	n, err = ToNumber(ArrayValue(cycle))
	if err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestInheritedSummaryNumericDomain(t *testing.T) {
	o := NewObject()
	for _, key := range []string{"constructor", "toString", "hasOwnProperty", "__proto__"} {
		v := o.OrdinaryGet(key)
		if !Truthy(v) {
			t.Fatalf("%s lost intrinsic", key)
		}
		n, err := ToNumber(v)
		if err != nil || !math.IsNaN(n) {
			t.Fatalf("%s = %v, %v", key, n, err)
		}
		if _, own := o.Lookup(key); own {
			t.Fatal("coercion created own key")
		}
	}
}
