package evidence

import (
	"strings"
	"unicode"
)

func jsTrim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r == '\ufeff' || r == '\t' || r == '\v' || r == '\f' || r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029' || unicode.Is(unicode.Zs, r)
	})
}
func TransformLicenseText(content string, csv bool) string {
	if csv {
		content = strings.ReplaceAll(content, "\"", "'")
		content = strings.ReplaceAll(content, "\r\n", " ")
		content = strings.ReplaceAll(content, "\r", " ")
		content = strings.ReplaceAll(content, "\n", " ")
	}
	return jsTrim(content)
}
