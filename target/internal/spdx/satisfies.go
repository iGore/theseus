package spdx

import "strings"

func SatisfiesAST(a, b *Expression) bool {
	if a.Conjunction != "" {
		return recurseConjunction(a, b)
	}
	if b.Conjunction != "" {
		return recurseConjunction(b, a)
	}
	return CompareLicense(a, b)
}
func recurseConjunction(a, b *Expression) bool {
	if a.Conjunction == "and" && b.Conjunction == "and" {
		return SatisfiesAST(a.Left, b.Left) && SatisfiesAST(a.Right, b.Right) || SatisfiesAST(a.Left, b.Right) && SatisfiesAST(a.Right, b.Left)
	}
	if a.Conjunction == "and" {
		return SatisfiesAST(a.Left, b) && SatisfiesAST(a.Right, b)
	}
	if a.Conjunction == "or" {
		return SatisfiesAST(a.Left, b) || SatisfiesAST(a.Right, b)
	}
	return false
}

func normalizeIdentifier(e *Expression) {
	if e.License != "" {
		s := e.License
		if strings.Index(s, "-or-later") == len(s)-1 {
			e.License = strings.Replace(s, "-or-later", "", 1)
			e.Plus = true
		} else if strings.Index(s, "-only") == len(s)-1 {
			e.License = strings.Replace(s, "-or-later", "", 1)
			e.Plus = false
		}
		return
	}
	normalizeIdentifier(e.Left)
	normalizeIdentifier(e.Right)
}
func (e *Engine) Satisfies(candidate, constraint string) (bool, error) {
	a, err := e.Parse(candidate)
	if err != nil {
		return false, err
	}
	b, err := e.Parse(constraint)
	if err != nil {
		return false, err
	}
	normalizeIdentifier(a)
	normalizeIdentifier(b)
	return SatisfiesAST(a, b), nil
}
