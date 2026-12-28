package spdx

// Parser ported from spdx-expression-parse 3.0.1 (MIT).
import "errors"

type Expression struct {
	License     string      `json:"license,omitempty"`
	Plus        bool        `json:"plus,omitempty"`
	Exception   string      `json:"exception,omitempty"`
	Left        *Expression `json:"left,omitempty"`
	Conjunction string      `json:"conjunction,omitempty"`
	Right       *Expression `json:"right,omitempty"`
}
type parser struct {
	tokens      []Token
	index       int
	parseNested func() (*Expression, error)
}

func (p *parser) token() *Token {
	if p.index >= len(p.tokens) {
		return nil
	}
	return &p.tokens[p.index]
}
func (p *parser) op(op string) bool {
	t := p.token()
	if t != nil && t.Type == "OPERATOR" && t.String == op {
		p.index++
		return true
	}
	return false
}
func (p *parser) atom() (*Expression, error) {
	if p.op("(") {
		e, err := p.parseNested()
		if err != nil {
			return nil, err
		}
		if !p.op(")") {
			return nil, errors.New("Error: Expected `)`")
		}
		if e != nil {
			return e, nil
		}
	}
	t := p.token()
	if t == nil {
		return nil, errors.New("TypeError: Cannot read properties of null (reading 'type')")
	}
	begin := p.index
	ref := ""
	if t.Type == "DOCUMENTREF" {
		p.index++
		ref = "DocumentRef-" + t.String + ":"
		if !p.op(":") {
			return nil, errors.New("Error: Expected `:` after `DocumentRef-...`")
		}
		t = p.token()
		if t == nil {
			return nil, errors.New("TypeError: Cannot read properties of null (reading 'type')")
		}
	}
	if t.Type == "LICENSEREF" {
		p.index++
		return &Expression{License: ref + "LicenseRef-" + t.String}, nil
	}
	p.index = begin
	t = p.token()
	if t.Type == "LICENSE" {
		p.index++
		e := &Expression{License: t.String}
		e.Plus = p.op("+")
		if p.op("WITH") {
			t = p.token()
			if t == nil || t.Type != "EXCEPTION" {
				return nil, errors.New("Error: Expected exception after `WITH`")
			}
			p.index++
			e.Exception = t.String
		}
		return e, nil
	}
	return nil, nil
}

func (p *parser) expression() (*Expression, error) { return p.binary("OR", p.and) }
func (p *parser) and() (*Expression, error)        { return p.binary("AND", p.atom) }
func (p *parser) binary(op string, next func() (*Expression, error)) (*Expression, error) {
	left, err := next()
	if err != nil || left == nil {
		return left, err
	}
	if !p.op(op) {
		return left, nil
	}
	right, err := p.binary(op, next)
	if err != nil {
		return nil, err
	}
	if right == nil {
		return nil, errors.New("Error: Expected expression")
	}
	conjunction := "and"
	if op == "OR" {
		conjunction = "or"
	}
	return &Expression{Left: left, Conjunction: conjunction, Right: right}, nil
}
func Parse(input string) (*Expression, error) {
	tokens, err := Scan(input)
	if err != nil {
		return nil, err
	}
	p := parser{tokens: tokens}
	p.parseNested = p.expression
	e, err := p.expression()
	if err != nil {
		return nil, err
	}
	if e == nil || p.index < len(tokens) {
		return nil, errors.New("Error: Syntax error")
	}
	return e, nil
}
