package jsvalue

import (
	"math"
	"testing"
)

func TestNewValue(t *testing.T) {
	if NewValue(nil).Kind != Null || NewValue(false).Kind != Boolean || NewValue(false).Data != false {
		t.Fatal("incorrect null or boolean")
	}
	if v := NewValue(math.Inf(1)); v.Kind != Number || !math.IsInf(v.Data.(float64), 1) {
		t.Fatal("infinity lost")
	}
	if Undefined.Kind == Null {
		t.Fatal("undefined confused with null")
	}
}

func TestTruthy(t *testing.T) {
	for _, v := range []Value{Undefined, NewValue(nil), NewValue(false), NewValue(0), NewValue(""), NewValue(math.NaN())} {
		if Truthy(v) {
			t.Fatalf("truthy: %#v", v)
		}
	}
	for _, v := range []Value{NewValue("false"), NewValue(struct{}{}), NewValue(math.Inf(1))} {
		if !Truthy(v) {
			t.Fatalf("falsy: %#v", v)
		}
	}
}

func TestToString(t *testing.T) {
	for _, tc := range []struct {
		v    Value
		want string
	}{
		{NewValue(true), "true"}, {NewValue(nil), "null"},
		{NewValue([]Value{NewValue("a"), NewValue(nil), NewValue("b")}), "a,,b"},
	} {
		if got := ToString(tc.v); got != tc.want {
			t.Fatalf("got %q want %q", got, tc.want)
		}
	}
}

func TestCompareUTF16(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{{"a", "b", -1}, {"😀", "\ue000", -1}, {"same", "same", 0}, {"b", "a", 1}} {
		if got := CompareUTF16(tc.a, tc.b); got != tc.want {
			t.Fatalf("%q %q: %d", tc.a, tc.b, got)
		}
	}
}
