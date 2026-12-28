// Package termstyle ports has-flag 3.0.0, supports-color 5.5.0 and Chalk 2.4.2.
package termstyle

import "strings"

func HasFlag(argv []string, name string) bool {
	prefix := ""
	if !strings.HasPrefix(name, "-") {
		if len(name) == 1 {
			prefix = "-"
		} else {
			prefix = "--"
		}
	}
	pos, end := -1, -1
	for i, a := range argv {
		if pos < 0 && a == prefix+name {
			pos = i
		}
		if end < 0 && a == "--" {
			end = i
		}
	}
	return pos >= 0 && (end < 0 || pos < end)
}
func ForceColor(argv []string, env map[string]string) *bool {
	var force *bool
	for _, flag := range []string{"no-color", "no-colors", "color=false"} {
		if HasFlag(argv, flag) {
			v := false
			force = &v
			break
		}
	}
	if force == nil {
		for _, flag := range []string{"color", "colors", "color=true", "color=always"} {
			if HasFlag(argv, flag) {
				v := true
				force = &v
				break
			}
		}
	}
	if v, ok := env["FORCE_COLOR"]; ok {
		s := strings.TrimSpace(v)
		if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
			s = s[1:]
		}
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		zero := i > 0 && strings.Trim(s[:i], "0") == ""
		b := !zero
		force = &b
	}
	return force
}
