package argv

import "strings"

func IsTerminator(s string) bool {
	return len(s) >= 2 && strings.Trim(s, "-") == ""
}

func StripNegations(s string) (name string, negated bool, present bool) {
	for len(s) >= 3 && strings.EqualFold(s[:3], "no-") {
		present = true
		negated = !negated
		s = s[3:]
	}
	return s, negated, present
}

func ResolveShorthand(arg string, abbreviations map[string]string) []string {
	arg = strings.TrimLeft(arg, "-")
	if a, ok := abbreviations[arg]; ok && a == arg {
		return nil
	}
	switch arg {
	case "h":
		return []string{"--help"}
	case "v":
		return []string{"--version"}
	}
	out := make([]string, 0, len(arg))
	for _, c := range arg {
		switch c {
		case 'h':
			out = append(out, "--help")
		case 'v':
			out = append(out, "--version")
		default:
			return nil
		}
	}
	return out
}

func SplitEquals(s string) (name, value string, found bool) {
	i := strings.IndexByte(s, '=')
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+1:], true
}
