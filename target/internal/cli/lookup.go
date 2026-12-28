// Package cli ports abbrev 1.1.1 and nopt 4.0.3.
package cli

import (
	"sort"
	"strings"
)

func Abbreviations(names []string) map[string]string {
	args := append([]string(nil), names...)
	sort.Strings(args)
	out := map[string]string{}
	prev := ""
	for i, current := range args {
		next := ""
		if i+1 < len(args) {
			next = args[i+1]
		}
		if current == next {
			continue
		}
		n, p := true, true
		j := 0
		for ; j < len(current); j++ {
			n = n && j < len(next) && current[j] == next[j]
			p = p && j < len(prev) && current[j] == prev[j]
			if !n && !p {
				j++
				break
			}
		}
		prev = current
		if j == len(current) {
			out[current] = current
			continue
		}
		for ; j <= len(current); j++ {
			out[current[:j]] = current
		}
	}
	return out
}

// ResolveShorthand implements nopt resolveShort. Long-option abbreviation is
// deliberately resolved later by the parser, not by resolveShort.
func ResolveShorthand(token string, known []string) []string {
	arg := strings.TrimLeft(token, "-")
	abbrevs := Abbreviations(known)
	if abbrevs[arg] == arg && arg != "" {
		return nil
	}
	shorts := map[string]string{"v": "--version", "h": "--help"}
	if s, ok := shorts[arg]; ok {
		return []string{s}
	}
	result := []string{}
	for _, r := range arg {
		s, ok := shorts[string(r)]
		if !ok {
			result = nil
			break
		}
		result = append(result, s)
	}
	if result != nil {
		return result
	}
	return nil
}
