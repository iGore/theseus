package evidence

import "strings"

func ExtractCopyright(content string) (string, bool) {
	parts := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n\n")
	matches := []string{}
	for _, p := range parts {
		if len(p) < 1 || !strings.HasPrefix(p[1:], "opyright") || strings.HasPrefix(p[1:], "opyright notice") || strings.HasPrefix(p[1:], "opyright and related rights") {
			continue
		}
		matches = append(matches, p)
	}
	if len(matches) == 0 {
		return "", false
	}
	n := 1
	for _, p := range matches[1:] {
		if p != matches[0] {
			n++
		}
	}
	s := jsTrim(strings.ReplaceAll(jsTrim(matches[0]), "\n", ". "))
	if n > 1 {
		s += "*"
	}
	return s, true
}
