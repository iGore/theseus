package policy

import "strings"

func jsSpace(r rune) bool {
	return r == 0x9 || r == 0xb || r == 0xc || r == 0x20 || r == 0xa || r == 0xd || r == 0xa0 || r == 0x1680 || r >= 0x2000 && r <= 0x200a || r == 0x2028 || r == 0x2029 || r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
}
func SplitTokens(raw string) []string {
	out := []string{}
	for _, s := range strings.Split(raw, ";") {
		s = strings.TrimFunc(s, jsSpace)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
