package spdx

import (
	"reflect"
	"testing"
)

func TestAtom(t *testing.T) {
	for _, c := range []struct {
		s    string
		want *Expression
	}{{"MIT", &Expression{License: "MIT"}}, {"GPL-2.0+ WITH Bison-exception-2.2", &Expression{License: "GPL-2.0", Plus: true, Exception: "Bison-exception-2.2"}}, {"DocumentRef-Local:LicenseRef-X", &Expression{License: "DocumentRef-Local:LicenseRef-X"}}} {
		ts, e := Scan(c.s)
		if e != nil {
			t.Fatal(e)
		}
		p := parser{tokens: ts}
		got, e := p.atom()
		if e != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: %#v %v", c.s, got, e)
		}
	}
	ts, _ := Scan("LLVM-exception")
	p := parser{tokens: ts}
	got, e := p.atom()
	if got != nil || e != nil {
		t.Fatal(got, e)
	}
}
func TestExpression(t *testing.T) {
	for _, c := range []struct {
		s    string
		want *Expression
	}{{"MIT AND ISC OR BSD-2-Clause", &Expression{Left: &Expression{Left: &Expression{License: "MIT"}, Conjunction: "and", Right: &Expression{License: "ISC"}}, Conjunction: "or", Right: &Expression{License: "BSD-2-Clause"}}}, {" MIT ORISC ", &Expression{Left: &Expression{License: "MIT"}, Conjunction: "or", Right: &Expression{License: "ISC"}}}} {
		ts, e := Scan(c.s)
		if e != nil {
			t.Fatal(e)
		}
		p := parser{tokens: ts}
		got, e := p.expression()
		if e != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: %#v %v", c.s, got, e)
		}
	}
}
func TestParse(t *testing.T) {
	e, err := Parse("(GPL-2.0+ WITH Bison-exception-2.2)")
	if err != nil || !reflect.DeepEqual(e, &Expression{License: "GPL-2.0", Plus: true, Exception: "Bison-exception-2.2"}) {
		t.Fatal(e, err)
	}
	for _, s := range []string{"MIT OR", "(  )"} {
		_, err := Parse(s)
		if err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'type')" {
			t.Fatal(s, err)
		}
	}
	for _, id := range append(append([]string{}, activeIDs...), deprecatedIDs...) {
		e, err := Parse(id)
		if err != nil || !reflect.DeepEqual(e, &Expression{License: id}) {
			t.Fatal(id, e, err)
		}
	}
	for _, id := range exceptions {
		e, err := Parse("MIT WITH " + id)
		if err != nil || !reflect.DeepEqual(e, &Expression{License: "MIT", Exception: id}) {
			t.Fatal(id, e, err)
		}
	}
	_, err = Parse("LLVM-exception")
	if err == nil || err.Error() != "Error: Syntax error" {
		t.Fatal(err)
	}
}

func TestParserTokenDirect(t *testing.T) {
	p := parser{tokens: []Token{{Type: "LICENSE", String: "MIT"}}}
	if v := p.token(); v == nil || *v != p.tokens[0] || p.index != 0 {
		t.Fatal(v, p.index)
	}
	p.index = 1
	if v := p.token(); v != nil || p.index != 1 {
		t.Fatal(v, p.index)
	}
}
func TestParserOpDirect(t *testing.T) {
	p := parser{tokens: []Token{{Type: "OPERATOR", String: "OR"}}}
	if p.op("AND") || p.index != 0 {
		t.Fatal(p.index)
	}
	if !p.op("OR") || p.index != 1 {
		t.Fatal(p.index)
	}
}
func TestParserBinaryDirect(t *testing.T) {
	tokens, e := Scan("MIT OR ISC OR X11")
	if e != nil {
		t.Fatal(e)
	}
	p := parser{tokens: tokens}
	got, e := p.binary("OR", p.atom)
	want := &Expression{Left: &Expression{License: "MIT"}, Conjunction: "or", Right: &Expression{Left: &Expression{License: "ISC"}, Conjunction: "or", Right: &Expression{License: "X11"}}}
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, e)
	}
	tokens, e = Scan("MIT OR )")
	if e != nil {
		t.Fatal(e)
	}
	p = parser{tokens: tokens}
	_, e = p.binary("OR", p.atom)
	if e == nil || e.Error() != "Error: Expected expression" {
		t.Fatal(e)
	}
}
func TestParserAndDirect(t *testing.T) {
	tokens, e := Scan("MIT AND ISC")
	if e != nil {
		t.Fatal(e)
	}
	p := parser{tokens: tokens}
	got, e := p.and()
	want := &Expression{Left: &Expression{License: "MIT"}, Conjunction: "and", Right: &Expression{License: "ISC"}}
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, e)
	}
}

func TestAtomNestedCallback(t *testing.T) {
	tokens, err := Scan("(MIT)")
	if err != nil {
		t.Fatal(err)
	}
	p := parser{tokens: tokens}
	called := false
	p.parseNested = func() (*Expression, error) {
		called = true
		if p.token() == nil || p.token().Type != "LICENSE" || p.token().String != "MIT" {
			t.Fatal("wrong token", p.token())
		}
		p.index++
		return &Expression{License: "MIT"}, nil
	}
	got, err := p.atom()
	if err != nil || !called || p.index != len(tokens) || !reflect.DeepEqual(got, &Expression{License: "MIT"}) {
		t.Fatal(got, err, called, p.index)
	}
}
func TestParseProductionNestedCallback(t *testing.T) {
	got, err := Parse("(MIT OR (ISC AND X11))")
	want := &Expression{Left: &Expression{License: "MIT"}, Conjunction: "or", Right: &Expression{Left: &Expression{License: "ISC"}, Conjunction: "and", Right: &Expression{License: "X11"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	for _, input := range []string{"MIT OR", "(  )"} {
		_, err := Parse(input)
		if err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'type')" {
			t.Fatal(input, err)
		}
	}
}
