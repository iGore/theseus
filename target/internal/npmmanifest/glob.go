package npmmanifest

import (
	"path"
	"strings"
)

// MatchGlob matches the ordinary path components used by manifest extras.
func MatchGlob(name, pattern string) bool {
	if a := strings.IndexByte(pattern, '{'); a >= 0 {
		if b := strings.IndexByte(pattern[a:], '}'); b > 0 {
			b += a
			for _, alt := range strings.Split(pattern[a+1:b], ",") {
				if MatchGlob(name, pattern[:a]+alt+pattern[b+1:]) {
					return true
				}
			}
			return false
		}
	}
	if strings.HasPrefix(pattern, "#") {
		return false
	}
	neg := false
	for strings.HasPrefix(pattern, "!") {
		neg = !neg
		pattern = pattern[1:]
	}
	ns, ps := strings.Split(name, "/"), strings.Split(pattern, "/")
	var match func(int, int) bool
	match = func(i, j int) bool {
		if j == len(ps) {
			return i == len(ns)
		}
		if ps[j] == "**" {
			if match(i, j+1) {
				return true
			}
			return i < len(ns) && !strings.HasPrefix(ns[i], ".") && match(i+1, j)
		}
		if i == len(ns) || strings.HasPrefix(ns[i], ".") && !strings.HasPrefix(ps[j], ".") {
			return false
		}
		return matchComponent(ns[i], ps[j]) && match(i+1, j+1)
	}
	v := match(0, 0)
	if neg {
		return !v
	}
	return v
}

// matchComponent expands extglob alternatives while retaining glob matching
// for the ordinary components around them.
func matchComponent(name, pattern string) bool {
	for i := 0; i+1 < len(pattern); i++ {
		if !strings.ContainsRune("@?+*!", rune(pattern[i])) || pattern[i+1] != '(' {
			continue
		}
		depth, end := 1, i+2
		for ; end < len(pattern) && depth > 0; end++ {
			switch pattern[end] {
			case '(':
				depth++
			case ')':
				depth--
			}
		}
		if depth != 0 {
			break
		}
		prefix, suffix := pattern[:i], pattern[end:]
		body := pattern[i+2 : end-1]
		alts := []string{}
		start, level := 0, 0
		for j, c := range body {
			switch c {
			case '(':
				level++
			case ')':
				level--
			case '|':
				if level == 0 {
					alts = append(alts, body[start:j])
					start = j + 1
				}
			}
		}
		alts = append(alts, body[start:])
		for a := 0; a <= len(name); a++ {
			if !matchComponent(name[:a], prefix) {
				continue
			}
			var repeat func(string, bool) bool
			repeat = func(part string, used bool) bool {
				if part == "" {
					return used || pattern[i] == '*' || pattern[i] == '?'
				}
				for k := 1; k <= len(part); k++ {
					for _, alt := range alts {
						if matchComponent(part[:k], alt) && (k == len(part) || (pattern[i] == '*' || pattern[i] == '+') && repeat(part[k:], true)) {
							return true
						}
					}
				}
				return false
			}
			for b := a; b <= len(name); b++ {
				matched := repeat(name[a:b], false)
				if pattern[i] == '!' {
					matched = true
					for _, alt := range alts {
						if matchComponent(name[a:b], alt) {
							matched = false
						}
					}
				}
				if matched && matchComponent(name[b:], suffix) {
					return true
				}
			}
		}
		return false
	}
	ok, _ := path.Match(pattern, name)
	return ok
}
