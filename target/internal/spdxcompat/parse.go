package spdxcompat

import "strings"

type parser struct {
	tokens []token
	i      int
}

func (p *parser) current() token {
	if p.i < len(p.tokens) {
		return p.tokens[p.i]
	}
	return token{}
}
func (p *parser) operator(s string) bool {
	t := p.current()
	if t.kind == "OPERATOR" && t.text == s {
		p.i++
		return true
	}
	return false
}
func (p *parser) binary(op string) (*Expr, error) {
	var left *Expr
	var err error
	if op == "OR" {
		left, err = p.binary("AND")
	} else {
		left, err = p.atom()
	}
	if err != nil || left == nil {
		return left, err
	}
	if !p.operator(op) {
		return left, nil
	}
	right, err := p.binary(op)
	if err != nil {
		return nil, err
	}
	if right == nil {
		return nil, invalid("Expected expression")
	}
	return &Expr{Op: strings.ToLower(op), Left: left, Right: right}, nil
}
func (p *parser) atom() (*Expr, error) {
	if p.operator("(") {
		x, err := p.binary("OR")
		if err != nil {
			return nil, err
		}
		if !p.operator(")") {
			return nil, invalid("Expected `)`")
		}
		return x, nil
	}
	start := p.i
	prefix := ""
	if t := p.current(); t.kind == "DOCUMENTREF" {
		p.i++
		prefix = "DocumentRef-" + t.text + ":"
		if !p.operator(":") {
			return nil, invalid("Expected `:` after DocumentRef")
		}
	}
	if t := p.current(); t.kind == "LICENSEREF" {
		p.i++
		return &Expr{License: prefix + "LicenseRef-" + t.text}, nil
	}
	p.i = start
	t := p.current()
	if t.kind != "LICENSE" {
		return nil, nil
	}
	p.i++
	x := &Expr{License: t.text, Plus: p.operator("+")}
	if p.operator("WITH") {
		t = p.current()
		if t.kind != "EXCEPTION" {
			return nil, invalid("Expected exception after `WITH`")
		}
		p.i++
		x.Exception = t.text
	}
	return x, nil
}
