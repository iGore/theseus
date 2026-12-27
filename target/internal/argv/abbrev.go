package argv

import (
	"sort"
	"unicode/utf16"

	"theseus/license-checker/internal/jsvalue"
)

func BuildAbbreviations(names []string) map[string]string {
	args := append([]string(nil), names...)
	sort.Slice(args, func(i, j int) bool { return jsvalue.CompareUTF16(args[i], args[j]) < 0 })
	out := make(map[string]string)
	prev := []uint16(nil)
	for i, name := range args {
		cur := utf16.Encode([]rune(name))
		var next []uint16
		if i+1 < len(args) {
			next = utf16.Encode([]rune(args[i+1]))
		}
		if i+1 < len(args) && name == args[i+1] {
			continue
		}
		nextMatches, prevMatches := true, true
		j := 0
		for ; j < len(cur); j++ {
			nextMatches = nextMatches && j < len(next) && cur[j] == next[j]
			prevMatches = prevMatches && j < len(prev) && cur[j] == prev[j]
			if !nextMatches && !prevMatches {
				j++
				break
			}
		}
		prev = cur
		if j == len(cur) {
			out[name] = name
			continue
		}
		for ; j <= len(cur); j++ {
			out[string(utf16.Decode(cur[:j]))] = name
		}
	}
	return out
}
