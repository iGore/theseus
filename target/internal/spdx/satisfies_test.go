package spdx

import "testing"

func TestSatisfiesNodes(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{{"MIT AND ISC", "ISC AND MIT", true}, {"MIT AND ISC", "MIT", false}, {"MPL-2.0+", "MPL-2.0-no-copyleft-exception+", false}, {"MIT WITH LLVM-exception", "MIT", false}} {
		a, e := Parse(tc.a)
		if e != nil {
			t.Fatal(e)
		}
		b, e := Parse(tc.b)
		if e != nil {
			t.Fatal(e)
		}
		got, e := SatisfiesNodes(a, b)
		if e != nil || got != tc.want {
			t.Fatalf("%+v: %v %v", tc, got, e)
		}
	}
}
func TestSatisfies(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{{"Apache-2.0", "Apache-1.1+", true}, {"Apache-1.0", "Apache-1.1+", false}, {"MIT OR ISC", "( MIT )", true}, {"MPL-1.1+", "MPL-2.0+", true}, {"GPL-3.0-only", "GPL-2.0+", true}, {"GPL-3.0-only", "GPL-2.0-or-later", false}} {
		got, e := Satisfies(tc.a, tc.b)
		if e != nil || got != tc.want {
			t.Fatalf("%+v: %v %v", tc, got, e)
		}
	}
	_, e := Satisfies("ISC", "(  )")
	if e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'type')" {
		t.Fatal(e)
	}
}
