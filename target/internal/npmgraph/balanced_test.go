package npmgraph

import (
	"reflect"
	"testing"
)

func TestBalancedRange(t *testing.T) {
	for _, tc := range []struct {
		open, close, input string
		start, end         int
		ok                 bool
	}{
		{"{", "}", "x{a{b}c}z", 1, 7, true},
		{"{", "}", "abc", 0, 0, false},
		{"{", "}", "😀{a}z", 2, 4, true},
		{"|", "|", "a|b|c", 1, 3, true},
		{"{", "}", "{{a}", 1, 3, true},
	} {
		start, end, ok := balancedRange(tc.open, tc.close, tc.input)
		if start != tc.start || end != tc.end || ok != tc.ok {
			t.Errorf("%q: (%d,%d,%v), want (%d,%d,%v)", tc.input, start, end, ok, tc.start, tc.end, tc.ok)
		}
	}
}

func TestBalancedMatch(t *testing.T) {
	want := &balancedResult{start: 1, end: 7, pre: "x", body: "a{b}c", post: "z"}
	if got := balancedMatch("{", "}", "x{a{b}c}z"); !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	want = &balancedResult{start: 2, end: 4, pre: "😀", body: "a", post: "z"}
	if got := balancedMatch("{", "}", "😀{a}z"); !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	if got := balancedMatch("{", "}", "abc"); got != nil {
		t.Fatalf("%+v", got)
	}
}
