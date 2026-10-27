package spdxcompat

import (
	"regexp"
	"strings"
)

type token struct{ kind, text string }

var idPattern = regexp.MustCompile(`[A-Za-z0-9-.]+`)

// scan preserves upstream token ordering and its unanchored idstring matcher.
func (e *Engine) scan(source string) ([]token, error) {
	var out []token
	for i := 0; i < len(source); {
		for i < len(source) && source[i] == ' ' {
			i++
		}
		if i == len(source) {
			break
		}
		matched := false
		for _, op := range []string{"WITH", "AND", "OR", "(", ")", ":", "+"} {
			if strings.HasPrefix(source[i:], op) {
				i += len(op)
				if op == "+" && i > 1 && source[i-2] == ' ' {
					return nil, invalid("Space before `+`")
				}
				out = append(out, token{"OPERATOR", op})
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		for _, ref := range []struct{ prefix, kind string }{{"DocumentRef-", "DOCUMENTREF"}, {"LicenseRef-", "LICENSEREF"}} {
			if strings.HasPrefix(source[i:], ref.prefix) {
				i += len(ref.prefix)
				s := idPattern.FindString(source[i:])
				if s == "" {
					return nil, invalid("Expected idstring")
				}
				i += len(s)
				out = append(out, token{ref.kind, s})
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		s := idPattern.FindString(source[i:])
		kind := ""
		if e.licenses[s] {
			kind = "LICENSE"
		} else if e.exceptions[s] {
			kind = "EXCEPTION"
		}
		if kind == "" {
			return nil, invalid("Unexpected token")
		}
		i += len(s)
		out = append(out, token{kind, s})
	}
	return out, nil
}
