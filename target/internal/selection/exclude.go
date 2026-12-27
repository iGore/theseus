package selection

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

func TokenizeExclude(v jsvalue.Value) ([]string, error) {
	if !jsvalue.Truthy(v) {
		return nil, nil
	}
	if v.Kind != jsvalue.String {
		return nil, &spdx.TypeError{Message: "options.exclude.match is not a function"}
	}
	s := v.Data.(string)
	var out []string
	for i := 0; i < len(s); {
		var b strings.Builder
		for i < len(s) {
			c := s[i]
			if c == '\\' && i+1 < len(s) && s[i+1] == ',' {
				b.WriteByte(',')
				i += 2
				continue
			}
			if strings.ContainsRune("\\][^,", rune(c)) {
				break
			}
			b.WriteByte(c)
			i++
		}
		if b.Len() > 0 {
			out = append(out, strings.TrimFunc(b.String(), isECMAScriptWhitespace))
		} else {
			i++
		}
	}
	if len(out) == 0 {
		return nil, &spdx.TypeError{Message: "Cannot read properties of null (reading 'map')"}
	}
	return out, nil
}

func isECMAScriptWhitespace(r rune) bool {
	return r >= 0x09 && r <= 0x0d || r == 0x20 || r == 0xa0 || r == 0x1680 ||
		r >= 0x2000 && r <= 0x200a || r == 0x2028 || r == 0x2029 ||
		r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
}

func TransformBSD(s string) string {
	if s == "BSD" {
		return "(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"
	}
	return s
}

type Exclusions struct {
	Valid, Invalid []string
	Expression     string
}

func ClassifyExclusions(tokens []string, engine *spdx.Engine) (Exclusions, error) {
	var out Exclusions
	for pass := 0; pass < 2; pass++ {
		for _, token := range tokens {
			v := TransformBSD(token)
			correct, ok, err := engine.Correct(v, true)
			if err != nil {
				return out, err
			}
			valid := ok && correct == v
			if pass == 0 && valid {
				out.Valid = append(out.Valid, v)
			}
			if pass == 1 && !valid {
				out.Invalid = append(out.Invalid, v)
			}
		}
	}
	out.Expression = "( " + strings.Join(out.Valid, " OR ") + " )"
	return out, nil
}
