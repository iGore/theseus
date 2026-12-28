package jsvalue

import "testing"

func TestDistinctKinds(t *testing.T) {
	values := []Value{Undefined(), Null(), Bool(false), String("false")}
	seen := map[Kind]bool{}
	for _, v := range values {
		if seen[v.Kind] {
			t.Fatalf("duplicate kind %v", v.Kind)
		}
		seen[v.Kind] = true
	}
}
func TestTruthy(t *testing.T) {
	for _, tc := range []struct {
		v    Value
		want bool
	}{{Undefined(), false}, {Null(), false}, {Bool(false), false}, {Number(0), false}, {String(""), false}, {String("false"), true}, {Array(nil), true}} {
		if got := Truthy(tc.v); got != tc.want {
			t.Errorf("%#v: %v", tc.v, got)
		}
	}
}
func TestToString(t *testing.T) {
	for _, tc := range []struct {
		v    Value
		want string
	}{{Bool(false), "false"}, {Null(), "null"}, {Array([]Value{Number(1), Number(2)}), "1,2"}} {
		if got := ToString(tc.v); got != tc.want {
			t.Errorf("%#v: %q want %q", tc.v, got, tc.want)
		}
	}
}
