package license

import (
	"regexp"
	"strings"
)

var candidatePatterns = []*regexp.Regexp{regexp.MustCompile(`^LICENSE$`), regexp.MustCompile(`^LICENSE-\w+$`), regexp.MustCompile(`^LICENCE$`), regexp.MustCompile(`^LICENCE-\w+$`), regexp.MustCompile(`^COPYING$`), regexp.MustCompile(`^README$`)}

type Candidates struct{}

func NewCandidates() *Candidates { return &Candidates{} }
func (c *Candidates) Select(names []string) []string {
	var buckets [6]string
	var seen [6]bool
	for _, name := range names {
		n := CandidateBucket(CandidateStem(name))
		if n >= 0 && !seen[n] {
			buckets[n] = name
			seen[n] = true
		}
	}
	out := []string{}
	for i, name := range buckets {
		if seen[i] {
			out = append(out, name)
		}
	}
	return out
}
func CandidateNames(names []string) []string { return NewCandidates().Select(names) }

func CandidateStem(name string) string {
	name = strings.TrimRight(name, "/")
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	if name == "." || name == ".." {
		return name
	}
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		return name[:i]
	}
	return name
}
func CandidateBucket(stem string) int {
	upper := strings.ToUpper(strings.NewReplacer("ß", "SS", "ﬀ", "FF", "ﬁ", "FI", "ﬂ", "FL", "ﬃ", "FFI", "ﬄ", "FFL", "ﬅ", "ST", "ﬆ", "ST").Replace(stem))
	for i, p := range candidatePatterns {
		if p.MatchString(upper) {
			return i
		}
	}
	return -1
}
