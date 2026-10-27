package spdxcompat

import "strings"

// Satisfies ports the full selected 4.0.0 recursive expression relation.
func (e *Engine) Satisfies(a, b string) (bool, error) {
	x, err := e.Parse(a)
	if err != nil {
		return false, err
	}
	y, err := e.Parse(b)
	if err != nil {
		return false, err
	}
	normalizeGPL(x)
	normalizeGPL(y)
	return e.satisfies(x, y)
}

// This deliberately preserves indexOf === length-1, NOT a suffix check.
func legacyEnds(s, sub string) bool { return strings.Index(s, sub) == len(s)-1 }
func normalizeGPL(x *Expr) {
	if x.License != "" {
		if legacyEnds(x.License, "-or-later") {
			x.License = strings.Replace(x.License, "-or-later", "", 1)
			x.Plus = true
		} else if legacyEnds(x.License, "-only") {
			x.License = strings.Replace(x.License, "-or-later", "", 1)
			x.Plus = false
		}
	} else {
		normalizeGPL(x.Left)
		normalizeGPL(x.Right)
	}
}
func (e *Engine) satisfies(x, y *Expr) (bool, error) {
	if x.Op != "" {
		a, err := e.satisfies(x.Left, y)
		if err != nil {
			return false, err
		}
		if x.Op == "and" && !a || x.Op == "or" && a {
			return a, nil
		}
		return e.satisfies(x.Right, y)
	}
	if y.Op != "" {
		return e.satisfies(y, x)
	}
	if x.Exception != y.Exception {
		return false, nil
	}
	if x.Plus && y.Plus {
		if x.License == y.License {
			return true, nil
		}
		for _, g := range rangeGroups() {
			if rank(g, x.License) >= 0 && rank(g, y.License) >= 0 {
				return true, nil
			}
		}
		return false, nil
	}
	if y.Plus {
		return e.inRange(x.License, y.License)
	}
	if x.Plus {
		return e.inRange(y.License, x.License)
	}
	return x.License == y.License, nil
}
func (e *Engine) inRange(a, b string) (bool, error) {
	if a == b {
		return true, nil
	}
	gt, err := e.Compare(a, b, "gt")
	if err != nil || gt {
		return gt, err
	}
	return e.Compare(a, b, "eq")
}
