package model

import (
	"errors"
	"math"
	"testing"
)

func TestValues(t *testing.T) {
	for _, v := range []Value{{}, Null(), Bool(false), Number(0), Number(math.Copysign(0, -1)), Number(math.NaN()), String("")} {
		if Truthy(v) {
			t.Fatalf("truthy: %#v", v)
		}
	}
	for _, v := range []Value{Bool(true), Number(math.Inf(1)), String("false"), ArrayValue(NewArray()), ObjectValue(NewObject()), FunctionValue(NewFunction("f", "function f() {}")), ErrorValue("bad")} {
		if !Truthy(v) {
			t.Fatal("falsy reference/value")
		}
	}
	a := ArrayValue(NewArray(String("a"), Null(), ArrayValue(NewArray(Number(2), Undefined()))))
	if s, e := ToString(a); e != nil || s != "a,,2," {
		t.Fatalf("%q %v", s, e)
	}
	if !StrictEqual(a, a) || StrictEqual(a, ArrayValue(NewArray())) || StrictEqual(Number(math.NaN()), Number(math.NaN())) || !StrictEqual(Number(0), Number(math.Copysign(0, -1))) {
		t.Fatal("strict equality")
	}
	for _, tt := range []struct {
		n float64
		s string
	}{{0, "0"}, {1e-7, "1e-7"}, {1e-6, "0.000001"}, {1e20, "100000000000000000000"}, {1e21, "1e+21"}, {math.Inf(1), "Infinity"}, {math.Inf(-1), "-Infinity"}, {math.NaN(), "NaN"}} {
		if s, _ := ToString(Number(tt.n)); s != tt.s {
			t.Errorf("%v => %s want %s", tt.n, s, tt.s)
		}
	}
}

func TestOperationFaultContract(t *testing.T) {
	for _, tt := range []struct {
		name string
		op   string
		run  func() error
	}{
		{"indexOf", "indexOf", func() error { _, err := IndexOf(Number(1), String("1")); return err }},
		{"keys", "Object.keys", func() error { _, err := OwnKeys(Undefined()); return err }},
		{"property", "property", func() error { _, err := Property(Null(), "x"); return err }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var fault *Fault
			if err := tt.run(); !errors.As(err, &fault) || fault.Kind != "Type" || fault.Stage != "model" || fault.Operation != tt.op || fault.Message == "" {
				t.Fatalf("operation must retain the published F-008 typed failure: %v", err)
			}
		})
	}
}

func TestUTF16Operations(t *testing.T) {
	s := NewJSString("a😀b")
	if s.Len() != 4 || s.Substring(1, 3).String() != "😀" {
		t.Fatal("UTF16 indexing")
	}
	lone := JSStringFromUnits([]uint16{0xd800})
	if lone.Units()[0] != 0xd800 {
		t.Fatal("surrogate lost")
	}
	u := lone.Units()
	u[0] = 0
	if lone.Units()[0] != 0xd800 {
		t.Fatal("units aliased")
	}
	if JSCompare("😀", "\ue000") >= 0 {
		t.Fatal("rune sort instead of unit sort")
	}
	if n, e := IndexOf(String("a😀b"), String("b")); e != nil || n != 3 {
		t.Fatal(n, e)
	}
	if n, e := IndexOf(ArrayValue(NewArray(String("MIT"))), String("MI")); e != nil || n != -1 {
		t.Fatal(n, e)
	}
	if _, e := IndexOf(Number(1), String("1")); e == nil {
		t.Fatal("missing receiver error")
	}
	if s := NewJSString("\ufeff \u2028x\u00a0").Trim().String(); s != "x" {
		t.Fatal(s)
	}
	if v, e := Property(String("😀"), "length"); e != nil || v.Number() != 2 {
		t.Fatal(v, e)
	}
	if _, e := Property(Null(), "x"); e == nil {
		t.Fatal("null access")
	}
}
