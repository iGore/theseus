package spdx

import "testing"

func TestSatisfiesAST(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		a, b string
		want bool
	}{{"MIT OR ISC", "MIT OR BSD-3-Clause", true}, {"ISC", "MIT OR BSD-3-Clause", false}, {"MIT", "MIT", true}, {"MIT AND ISC", "MIT", false}, {"MIT", "MIT OR ISC", true}} {
		a, err := e.Parse(c.a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := e.Parse(c.b)
		if err != nil {
			t.Fatal(err)
		}
		if got := SatisfiesAST(a, b); got != c.want {
			t.Fatalf("%s %s: %v", c.a, c.b, got)
		}
	}
}
func TestSatisfies(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		a, b string
		want bool
		bad  bool
	}{{"MIT OR ISC", "( MIT OR BSD-3-Clause )", true, false}, {"ISC", "( MIT OR BSD-3-Clause )", false, false}, {"MIT", "(  )", false, true}} {
		got, err := e.Satisfies(c.a, c.b)
		if got != c.want || (err != nil) != c.bad {
			t.Fatalf("%+v %v %v", c, got, err)
		}
	}
}
