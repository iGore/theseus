package spdx

import "testing"

func TestNextToken(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		in, kind string
		end      int
	}{{"MIT", "LICENSE", 3}, {"OR", "OPERATOR", 2}} {
		tok, n, err := nextToken(c.in, 0, e)
		if err != nil || tok.Type != c.kind || tok.String != c.in || n != c.end {
			t.Fatalf("%q: %#v %d %v", c.in, tok, n, err)
		}
	}
}
func TestScan(t *testing.T) {
	e := New(PinnedTables())
	tokens, err := e.Scan("MIT OR ISC")
	if err != nil || len(tokens) != 3 || tokens[0] != (Token{"LICENSE", "MIT"}) || tokens[1] != (Token{"OPERATOR", "OR"}) || tokens[2] != (Token{"LICENSE", "ISC"}) {
		t.Fatalf("%v %v", tokens, err)
	}
	for _, s := range []string{"MIT +", "mit"} {
		if _, err = e.Scan(s); err == nil {
			t.Errorf("%q accepted", s)
		}
	}
}
