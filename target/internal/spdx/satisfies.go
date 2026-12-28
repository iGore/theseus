package spdx

import "strings"

// SatisfiesNodes ports spdx-satisfies 4.0.1 (MIT) without modifying the inputs.
func SatisfiesNodes(a, b *Expression) (bool, error) {
	var normalize func(*Expression) *Expression
	normalize = func(e *Expression) *Expression {
		if e == nil {
			return nil
		}
		n := *e
		if n.License != "" {
			if strings.Index(n.License, "-or-later") == len(n.License)-1 {
				n.License = strings.Replace(n.License, "-or-later", "", 1)
				n.Plus = true
			} else if strings.Index(n.License, "-only") == len(n.License)-1 {
				n.License = strings.Replace(n.License, "-or-later", "", 1)
				n.Plus = false
			}
		} else {
			n.Left = normalize(n.Left)
			n.Right = normalize(n.Right)
		}
		return &n
	}
	var rec func(*Expression, *Expression) (bool, error)
	rec = func(x, y *Expression) (bool, error) {
		if x.Conjunction == "" && y.Conjunction != "" {
			x, y = y, x
		}
		if x.Conjunction != "" {
			if x.Conjunction == "and" && y.Conjunction == "and" {
				p, e := rec(x.Left, y.Left)
				if e != nil {
					return false, e
				}
				if p {
					q, e := rec(x.Right, y.Right)
					if e != nil || q {
						return q, e
					}
				}
				p, e = rec(x.Left, y.Right)
				if e != nil || !p {
					return p, e
				}
				return rec(x.Right, y.Left)
			}
			p, e := rec(x.Left, y)
			if e != nil {
				return false, e
			}
			if x.Conjunction == "and" {
				if !p {
					return false, nil
				}
				return rec(x.Right, y)
			}
			if p {
				return true, nil
			}
			return rec(x.Right, y)
		}
		if x.Exception != y.Exception {
			return false, nil
		}
		if x.Plus && y.Plus {
			if x.License == y.License {
				return true, nil
			}
			for _, f := range Ranges() {
				if FindRank(f, x.License) >= 0 && FindRank(f, y.License) >= 0 {
					return true, nil
				}
			}
			return false, nil
		}
		if !x.Plus && !y.Plus {
			return x.License == y.License, nil
		}
		if x.Plus {
			x, y = y, x
		}
		if x.License == y.License {
			return true, nil
		}
		v, e := Compare("gt", x.License, y.License)
		if e != nil || v {
			return v, e
		}
		return Compare("eq", x.License, y.License)
	}
	return rec(normalize(a), normalize(b))
}
func Satisfies(a, b string) (bool, error) {
	x, e := Parse(a)
	if e != nil {
		return false, e
	}
	y, e := Parse(b)
	if e != nil {
		return false, e
	}
	return SatisfiesNodes(x, y)
}
