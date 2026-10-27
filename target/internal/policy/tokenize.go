package policy

import "theseus.local/licensechecker/model"

// PrepareExclude reproduces the legacy global regex on UTF-16 units. In
// /([^\\\][^,]|\\,)+/g the first class excludes backslash, closing bracket,
// opening bracket, caret and comma; it is not a two-character CSV matcher.
func (s *Selector) PrepareExclude(v model.Value) (PreparedExclude, error) {
	if !model.Truthy(v) {
		return PreparedExclude{}, nil
	}
	if v.Kind() != model.StringKind {
		return PreparedExclude{}, typeError("match")
	}
	u := v.JSString().Units()
	tokens := []string{}
	for i := 0; i < len(u); {
		out := []uint16{}
		start := i
		for i < len(u) {
			c := u[i]
			if c == '\\' && i+1 < len(u) && u[i+1] == ',' {
				out = append(out, ',')
				i += 2
			} else if c != '\\' && c != ']' && c != '[' && c != '^' && c != ',' {
				out = append(out, c)
				i++
			} else {
				break
			}
		}
		if i > start {
			tokens = append(tokens, model.JSStringFromUnits(out).Trim().String())
		} else {
			i++
		}
	}
	if len(tokens) == 0 {
		return PreparedExclude{}, typeError("null.map")
	}
	return PreparedExclude{Enabled: true, Tokens: tokens}, nil
}
