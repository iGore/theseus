package spdx

import "errors"

// TypeError identifies a source parser failure caused by reading a null token.
type TypeError struct{ Message string }

func (e *TypeError) Error() string { return "TypeError: " + e.Message }

type Expression struct {
	License     string
	Plus        bool
	Exception   string
	Left, Right *Expression
	Conjunction string
}
type parser struct {
	tokens     []Token
	index      int
	expression func(*parser) (*Expression, error)
}

func (p *parser) token() *Token {
	if p.index >= len(p.tokens) {
		return nil
	}
	return &p.tokens[p.index]
}
func (p *parser) operator(s string) bool {
	t := p.token()
	if t != nil && t.Type == "OPERATOR" && t.String == s {
		p.index++
		return true
	}
	return false
}
func parseAtom(p *parser) (*Expression, error) {
	if p.operator("(") {
		node, err := p.expression(p)
		if err != nil {
			return nil, err
		}
		if !p.operator(")") {
			return nil, errors.New("Expected `)`")
		}
		if node != nil {
			return node, nil
		}
	}
	t := p.token()
	if t == nil {
		return nil, &TypeError{"Cannot read properties of null (reading 'type')"}
	}
	begin := p.index
	ref := ""
	if t.Type == "DOCUMENTREF" {
		ref = "DocumentRef-" + t.String + ":"
		p.index++
		if !p.operator(":") {
			return nil, errors.New("Expected `:` after `DocumentRef-...`")
		}
		t = p.token()
		if t == nil {
			return nil, &TypeError{"Cannot read properties of null (reading 'type')"}
		}
	}
	if t.Type == "LICENSEREF" {
		p.index++
		return &Expression{License: ref + "LicenseRef-" + t.String}, nil
	}
	p.index = begin
	t = p.token()
	if t != nil && t.Type == "LICENSE" {
		p.index++
		node := &Expression{License: t.String}
		node.Plus = p.operator("+")
		if p.operator("WITH") {
			t = p.token()
			if t == nil || t.Type != "EXCEPTION" {
				return nil, errors.New("Expected exception after `WITH`")
			}
			p.index++
			node.Exception = t.String
		}
		return node, nil
	}
	return nil, nil
}
func parseAnd(p *parser) (*Expression, error) {
	left, err := parseAtom(p)
	if err != nil || left == nil {
		return left, err
	}
	if !p.operator("AND") {
		return left, nil
	}
	right, err := parseAnd(p)
	if err != nil {
		return nil, err
	}
	if right == nil {
		return nil, errors.New("Expected expression")
	}
	return &Expression{Left: left, Right: right, Conjunction: "and"}, nil
}
func parseOr(p *parser) (*Expression, error) {
	left, err := parseAnd(p)
	if err != nil || left == nil {
		return left, err
	}
	if !p.operator("OR") {
		return left, nil
	}
	right, err := parseOr(p)
	if err != nil {
		return nil, err
	}
	if right == nil {
		return nil, errors.New("Expected expression")
	}
	return &Expression{Left: left, Right: right, Conjunction: "or"}, nil
}
func (e *Engine) Parse(input string) (*Expression, error) {
	tokens, err := e.Scan(input)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens, expression: parseOr}
	node, err := parseOr(p)
	if err != nil {
		return nil, err
	}
	if node == nil || p.index < len(tokens) {
		return nil, errors.New("Syntax error")
	}
	return node, nil
}
