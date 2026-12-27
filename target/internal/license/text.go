package license

import (
	"regexp"
	"strings"
	"unicode/utf16"
)

func RemoveFirstLF(s string) string { return strings.Replace(s, "\n", "", 1) }

func FormatVersion(prefix, version string) string {
	if len(utf16.Encode([]rune(version))) == 1 {
		version += ".0"
	}
	return prefix + version + "*"
}
func MatchTextRule(text string) (string, bool) {
	for _, rule := range evidenceRules {
		if rule.re.MatchString(text) {
			return rule.result, true
		}
	}
	for _, v := range []struct {
		r      *regexp.Regexp
		prefix string
	}{{gpl, "GPL-"}, {lgpl, "LGPL-"}} {
		if m := v.r.FindStringSubmatch(text); m != nil {
			return FormatVersion(v.prefix, m[1]), true
		}
	}
	if publicDomain.MatchString(text) {
		return "Public Domain", true
	}
	if match := url.FindString(text); match != "" {
		return "Custom: " + match, true
	}
	if match := seeLicense.FindStringSubmatch(text); match != nil {
		return "Custom: " + match[1], true
	}
	return "", false
}
