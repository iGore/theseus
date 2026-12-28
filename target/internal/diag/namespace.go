// Package diag contains diagnostic compatibility helpers.
package diag

import (
	"regexp"
	"strings"
	"unicode"
)

// NamespaceEnabled implements debug 3.2.7 enable/skip ordering.
func NamespaceEnabled(patterns, name string) bool {
	if strings.HasSuffix(name, "*") {
		return true
	}
	found := false
	for _, p := range strings.FieldsFunc(patterns, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
		skip := strings.HasPrefix(p, "-")
		if skip {
			p = p[1:]
		}
		re, e := regexp.Compile("^" + strings.ReplaceAll(p, "*", ".*?") + "$")
		if e == nil && re.MatchString(name) {
			if skip {
				return false
			}
			found = true
		}
	}
	return found
}
