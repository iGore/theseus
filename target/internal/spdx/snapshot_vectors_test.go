package spdx

import (
	"encoding/json"
	"testing"
)

func TestPinnedDependencyVectors(t *testing.T) {
	if e := VerifySnapshot(); e != nil {
		t.Fatal(e)
	}
	for _, id := range append(append([]string{}, activeIDs...), deprecatedIDs...) {
		e, err := Parse(id)
		if err != nil || e.License != id || e.Conjunction != "" || e.Plus || e.Exception != "" {
			t.Fatalf("%s: %+v %v", id, e, err)
		}
	}
	for _, id := range exceptions {
		e, err := Parse("MIT WITH " + id)
		if err != nil || e.License != "MIT" || e.Exception != id {
			t.Fatalf("%s: %+v %v", id, e, err)
		}
	}
	for _, tc := range []struct{ in, want string }{{"MIT WITH Nokia-Qt-exception-1.1", "Error: Unexpected `N` at offset 9"}, {"!MIT", "Error: Unexpected `T` at offset 3"}} {
		_, err := Parse(tc.in)
		if err == nil || err.Error() != tc.want {
			t.Fatalf("%q: %v", tc.in, err)
		}
	}
	for _, tc := range []struct {
		in, want string
		ok       bool
	}{{"GPL-2.0+", "GPL-2.0-or-later", true}, {"GPL-2.0", "GPL-2.0-only", true}, {"(GPL-2.0+)", "(GPL-2.0+)", true}, {"Public Domain", "", false}, {"FSL-1.1-MIT", "FSL-1.1-MIT", true}, {"Hippocratic 2.1", "Hippocratic-2.1", true}} {
		v, ok, e := Correct(tc.in)
		if e != nil || v != tc.want || ok != tc.ok {
			t.Fatalf("%q: %q %v %v", tc.in, v, ok, e)
		}
	}
	for _, tc := range []struct {
		a, b string
		want bool
	}{{"MPL-1.1+", "MPL-2.0+", true}, {"Apache-2.0", "Apache-1.1+", true}, {"Apache-1.0", "Apache-1.1+", false}, {"Apache-1.0+", "Apache-2.0+", true}, {"GPL-3.0-only", "GPL-2.0+", true}, {"GPL-2.0-only", "GPL-2.0+", true}, {"GPL-2.0", "GPL-2.0-only", false}, {"GPL-3.0-only", "GPL-2.0-or-later", false}, {"MPL-2.0+", "MPL-1.1+", true}, {"MPL-1.1+", "MPL-2.0-no-copyleft-exception+", true}, {"MPL-2.0+", "MPL-2.0-no-copyleft-exception+", false}, {"MIT+", "MIT+", true}, {"MIT+", "ISC+", false}, {"MIT WITH LLVM-exception", "MIT", false}, {"GPL-2.0+ WITH Bison-exception-2.2", "GPL-3.0-only WITH Bison-exception-2.2", true}, {"MIT AND ISC", "ISC AND MIT", true}, {"MIT AND ISC", "MIT", false}, {"MIT AND (ISC OR X11)", "(MIT AND ISC) OR (MIT AND X11)", false}} {
		v, e := Satisfies(tc.a, tc.b)
		if e != nil || v != tc.want {
			t.Fatalf("%s %s: %v %v", tc.a, tc.b, v, e)
		}
	}
	for _, f := range Ranges() {
		for i, item := range f {
			var group []string
			var id string
			if json.Unmarshal(item, &id) == nil {
				group = []string{id}
			} else if e := json.Unmarshal(item, &group); e != nil {
				t.Fatal(e)
			}
			for _, id := range group {
				if FindRank(f, id) != i {
					t.Fatalf("%s rank", id)
				}
				for _, other := range group {
					v, e := Compare("eq", id, other)
					if e != nil || !v {
						t.Fatalf("equal rank %s %s %v", id, other, e)
					}
				}
			}
		}
	}
}
func TestSpecParserVectors(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{"MIT WITH GPL-2.0", "Error: Expected exception after `WITH`"}, {"LicenseRef-local+", "Error: Syntax error"}, {"LicenseRef-", "Error: Expected idstring at offset 11"}, {"GPL-2.0 +", "Error: Space before `+`"}, {"mit", "Error: Unexpected `m` at offset 0"}, {"MIT\tOR ISC", "Error: Unexpected `\t` at offset 3"}, {"(MIT", "Error: Expected `)`"}, {"MIT OR )", "Error: Expected expression"}, {"MIT OR", "TypeError: Cannot read properties of null (reading 'type')"}, {"(  )", "TypeError: Cannot read properties of null (reading 'type')"}, {"DocumentRef-Local:", "TypeError: Cannot read properties of null (reading 'type')"}} {
		_, e := Parse(tc.in)
		if e == nil || e.Error() != tc.want {
			t.Errorf("%q: %v want %s", tc.in, e, tc.want)
		}
	}
	for _, tc := range []struct{ in, want string }{{"LicenseRef-local", `{"license":"LicenseRef-local"}`}, {" MIT ORISC ", `{"left":{"license":"MIT"},"conjunction":"or","right":{"license":"ISC"}}`}, {"MIT OR ISC OR X11", `{"left":{"license":"MIT"},"conjunction":"or","right":{"left":{"license":"ISC"},"conjunction":"or","right":{"license":"X11"}}}`}, {"MIT OR ISC AND X11", `{"left":{"license":"MIT"},"conjunction":"or","right":{"left":{"license":"ISC"},"conjunction":"and","right":{"license":"X11"}}}`}} {
		v, e := Parse(tc.in)
		b, _ := json.Marshal(v)
		if e != nil || string(b) != tc.want {
			t.Errorf("%s: %s %v", tc.in, b, e)
		}
	}
}
func TestEveryRangeOrdering(t *testing.T) {
	for _, family := range Ranges() {
		for i, a := range family {
			var left []string
			var s string
			if json.Unmarshal(a, &s) == nil {
				left = []string{s}
			} else if e := json.Unmarshal(a, &left); e != nil {
				t.Fatal(e)
			}
			for j, b := range family {
				var right []string
				if json.Unmarshal(b, &s) == nil {
					right = []string{s}
				} else if e := json.Unmarshal(b, &right); e != nil {
					t.Fatal(e)
				}
				for _, l := range left {
					for _, r := range right {
						op := "eq"
						if i > j {
							op = "gt"
						} else if i < j {
							op = "lt"
						}
						got, e := Compare(op, l, r)
						if e != nil || !got {
							t.Fatalf("%s %s %s: %v %v", op, l, r, got, e)
						}
						both, e := Satisfies(l+"+", r+"+")
						if e != nil || !both {
							t.Fatalf("plus %s %s %v", l, r, e)
						}
					}
				}
			}
		}
	}
}
