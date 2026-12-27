package spdx

import (
	"errors"
	"testing"
)

func TestEmptyParenthesisFallthrough(t *testing.T) {
	e := New(PinnedTables())
	for _, input := range []string{"()MIT", "(MIT)"} {
		node, err := e.Parse(input)
		if err != nil || node == nil || node.License != "MIT" {
			t.Errorf("Parse(%q) = %#v, %v", input, node, err)
		}
	}
	_, err := e.Parse("(  )")
	var typeErr *TypeError
	if !errors.As(err, &typeErr) {
		t.Errorf("Parse empty parentheses: expected TypeError, got %v", err)
	}
}

func TestParseAtom(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		in, license, exception string
		plus                   bool
	}{{"MIT", "MIT", "", false}, {"GPL-2.0+ WITH Bison-exception-2.2", "GPL-2.0", "Bison-exception-2.2", true}, {"DocumentRef-doc:LicenseRef-local", "DocumentRef-doc:LicenseRef-local", "", false}} {
		tokens, err := e.Scan(c.in)
		if err != nil {
			t.Fatal(err)
		}
		node, err := parseAtom(&parser{tokens: tokens})
		if err != nil || node == nil || node.License != c.license || node.Plus != c.plus || node.Exception != c.exception {
			t.Fatalf("%s: %#v %v", c.in, node, err)
		}
	}
}
func TestParseAnd(t *testing.T) {
	e := New(PinnedTables())
	ts, err := e.Scan("MIT AND ISC AND Apache-2.0")
	if err != nil {
		t.Fatal(err)
	}
	n, err := parseAnd(&parser{tokens: ts})
	if err != nil || n.Conjunction != "and" || n.Left.License != "MIT" || n.Right.Conjunction != "and" || n.Right.Left.License != "ISC" || n.Right.Right.License != "Apache-2.0" {
		t.Fatalf("%#v %v", n, err)
	}
}
func TestParseOr(t *testing.T) {
	e := New(PinnedTables())
	ts, err := e.Scan("MIT OR ISC AND Apache-2.0")
	if err != nil {
		t.Fatal(err)
	}
	n, err := parseOr(&parser{tokens: ts})
	if err != nil || n.Conjunction != "or" || n.Left.License != "MIT" || n.Right.Conjunction != "and" || n.Right.Left.License != "ISC" || n.Right.Right.License != "Apache-2.0" {
		t.Fatalf("%#v %v", n, err)
	}
}
func TestParse(t *testing.T) {
	e := New(PinnedTables())
	for _, s := range []string{"MIT", "LGPL-2.0", "Apache-2.0", "BSD-2-Clause", "(GPL-2.0+ WITH Bison-exception-2.2)", "LGPL-2.0 OR (ISC AND BSD-3-Clause+)", "Apache-2.0 OR ISC OR MIT"} {
		if _, err := e.Parse(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"mit", "", "MIT OR"} {
		if _, err := e.Parse(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
