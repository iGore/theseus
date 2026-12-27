package policy

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

type TypeError struct{ Operation, Message string }

func (e *TypeError) Error() string { return e.Message }
func SplitPolicyTokens(value jsvalue.Value) ([]string, error) {
	if value.Kind != jsvalue.String {
		return nil, &TypeError{"checker.split", "checker.split is not a function"}
	}
	out := []string{}
	for _, s := range strings.Split(value.Data.(string), ";") {
		s = strings.TrimFunc(s, func(r rune) bool {
			return r >= 9 && r <= 13 || r == 0x20 || r == 0xa0 || r == 0x1680 || r >= 0x2000 && r <= 0x200a || r == 0x2028 || r == 0x2029 || r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
		})
		if s != "" {
			out = append(out, s)
		}
	}
	return out, nil
}
