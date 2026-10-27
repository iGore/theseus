package spdxcompat

import "theseus.local/licensechecker/model"

// Expr preserves the selected parser's right-associative AST and lower-case operations.
type Expr struct {
	License, Exception string
	Plus               bool
	Op                 string
	Left, Right        *Expr
}

// Engine owns immutable lookup tables, safe for concurrent independent calls.
type Engine struct{ licenses, exceptions map[string]bool }

// New copies all selected tables. The caller may subsequently mutate Data.
func New(d Data) *Engine {
	e := &Engine{make(map[string]bool), make(map[string]bool)}
	for _, id := range d.Licenses {
		e.licenses[id] = true
	}
	for _, id := range d.Deprecated {
		e.licenses[id] = true
	}
	for _, id := range d.Exceptions {
		e.exceptions[id] = true
	}
	return e
}

func invalid(message string) error {
	return &model.Fault{Kind: "Parse", Stage: "spdx", Operation: "parse", Message: message}
}

// Parse validates complete input without correcting, trimming or normalizing it.
func (e *Engine) Parse(source string) (*Expr, error) {
	tokens, err := e.scan(source)
	if err != nil {
		return nil, err
	}
	p := parser{tokens: tokens}
	x, err := p.binary("OR")
	if err != nil {
		return nil, err
	}
	if x == nil || p.i != len(tokens) {
		return nil, invalid("Syntax error")
	}
	return x, nil
}
