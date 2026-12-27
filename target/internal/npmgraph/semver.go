package npmgraph

import (
	"regexp"
	"strconv"
	"strings"
)

var looseVersion = regexp.MustCompile(`^[v=\s]*([0-9]+)\.([0-9]+)\.([0-9]+)(?:-?([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
var rangeVersion = regexp.MustCompile(`^[v=]*([0-9]+|[xX*])(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?(?:-?([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
var operatorSpace = regexp.MustCompile(`(<=|>=|<|>|=|\^|~>?)\s+`)

type versionParts [3]uint64
type semanticVersion struct {
	parts versionParts
	pre   []string
}
type comparator struct {
	op      string
	version semanticVersion
	any     bool
}

func parseVersion(s string) (semanticVersion, bool) {
	var v semanticVersion
	if len(s) > 256 {
		return v, false
	}
	s = strings.TrimSpace(s)
	m := looseVersion.FindStringSubmatch(s)
	if m == nil {
		return v, false
	}
	for i := range v.parts {
		n, e := strconv.ParseUint(m[i+1], 10, 53)
		if e != nil {
			return v, false
		}
		v.parts[i] = n
	}
	if m[4] != "" {
		v.pre = strings.Split(m[4], ".")
		for i, id := range v.pre {
			if n, err := strconv.ParseUint(id, 10, 53); err == nil && n < 9007199254740991 {
				v.pre[i] = strconv.FormatUint(n, 10)
			}
		}
	}
	return v, true
}
func compareParts(a, b versionParts) int {
	for i := range a {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}
func compareVersion(a, b semanticVersion) int {
	if c := compareParts(a.parts, b.parts); c != 0 {
		return c
	}
	if len(a.pre) == 0 && len(b.pre) > 0 {
		return 1
	}
	if len(a.pre) > 0 && len(b.pre) == 0 {
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		x, y := a.pre[i], b.pre[i]
		if x == y {
			continue
		}
		xn, xe := strconv.ParseUint(x, 10, 64)
		yn, ye := strconv.ParseUint(y, 10, 64)
		if xe == nil && ye == nil {
			if xn == yn {
				continue
			}
			if xn < yn {
				return -1
			}
			return 1
		}
		if xe == nil {
			return -1
		}
		if ye == nil {
			return 1
		}
		if x < y {
			return -1
		}
		return 1
	}
	if len(a.pre) < len(b.pre) {
		return -1
	}
	if len(a.pre) > len(b.pre) {
		return 1
	}
	return 0
}
func partialVersion(s string) (semanticVersion, int, bool) {
	var v semanticVersion
	m := rangeVersion.FindStringSubmatch(s)
	if m == nil {
		return v, 0, false
	}
	count := 0
	wild := false
	for i := 0; i < 3; i++ {
		x := m[i+1]
		if x == "" || x == "x" || x == "X" || x == "*" {
			wild = true
			continue
		}
		if wild {
			continue
		}
		n, err := strconv.ParseUint(x, 10, 53)
		if err != nil {
			return v, 0, false
		}
		v.parts[i] = n
		count++
	}
	if m[4] != "" {
		if count != 3 {
			return v, 0, false
		}
		v.pre = strings.Split(m[4], ".")
	}
	return v, count, true
}
func nextPrefix(v semanticVersion, count int) semanticVersion {
	n := v
	n.pre = nil
	if count <= 1 {
		n.parts[0]++
		n.parts[1] = 0
		n.parts[2] = 0
	} else {
		n.parts[1]++
		n.parts[2] = 0
	}
	return n
}
func expandComparator(input string) ([]comparator, bool) {
	if input == "" {
		return []comparator{{any: true}}, true
	}
	op := ""
	for _, p := range []string{"~>", ">=", "<=", "^", "~", ">", "<", "="} {
		if strings.HasPrefix(input, p) {
			op = p
			input = strings.TrimPrefix(input, p)
			break
		}
	}
	v, count, ok := partialVersion(input)
	if !ok {
		return nil, false
	}
	c := func(op string, v semanticVersion) comparator { return comparator{op: op, version: v} }
	if count == 0 {
		if op == ">" || op == "<" {
			return []comparator{c("<", semanticVersion{})}, true
		}
		return []comparator{{any: true}}, true
	}
	if op == "^" || op == "~" || op == "~>" {
		upper := v
		upper.pre = nil
		if op == "~" || op == "~>" {
			upper = nextPrefix(v, count)
		} else if count == 1 || v.parts[0] != 0 {
			upper.parts = versionParts{v.parts[0] + 1, 0, 0}
		} else if count == 2 || v.parts[1] != 0 {
			upper.parts = versionParts{0, v.parts[1] + 1, 0}
		} else {
			upper.parts[2]++
		}
		return []comparator{c(">=", v), c("<", upper)}, true
	}
	if count < 3 {
		upper := nextPrefix(v, count)
		switch op {
		case ">":
			return []comparator{c(">=", upper)}, true
		case "<=":
			return []comparator{c("<", upper)}, true
		case "<":
			return []comparator{c("<", v)}, true
		case ">=":
			return []comparator{c(">=", v)}, true
		default:
			return []comparator{c(">=", v), c("<", upper)}, true
		}
	}
	if op == "=" {
		op = ""
	}
	return []comparator{c(op, v)}, true
}
func parseRangeSet(s string) ([]comparator, bool) {
	s = strings.Join(strings.Fields(s), " ")
	if strings.Contains(s, " - ") {
		pieces := strings.Split(s, " - ")
		if len(pieces) != 2 {
			return nil, false
		}
		lo, lc, ok := partialVersion(pieces[0])
		if !ok {
			return nil, false
		}
		hi, hc, ok := partialVersion(pieces[1])
		if !ok {
			return nil, false
		}
		out := []comparator{}
		if lc > 0 {
			out = append(out, comparator{op: ">=", version: lo})
		}
		if hc > 0 {
			if hc < 3 {
				out = append(out, comparator{op: "<", version: nextPrefix(hi, hc)})
			} else {
				out = append(out, comparator{op: "<=", version: hi})
			}
		}
		if len(out) == 0 {
			out = append(out, comparator{any: true})
		}
		return out, true
	}
	s = operatorSpace.ReplaceAllString(s, "$1")
	if s == "" {
		return []comparator{{any: true}}, true
	}
	var out []comparator
	for _, part := range strings.Fields(s) {
		cs, ok := expandComparator(part)
		if ok {
			out = append(out, cs...)
		}
	}
	return out, len(out) > 0
}
func validRange(requirement string) bool {
	for _, branch := range strings.Split(requirement, "||") {
		if _, ok := parseRangeSet(branch); ok {
			return true
		}
	}
	return false
}
func RangeSatisfied(version, requirement string) bool {
	v, ok := parseVersion(version)
	if !ok {
		return false
	}
	for _, branch := range strings.Split(requirement, "||") {
		set, ok := parseRangeSet(branch)
		if !ok {
			continue
		}
		matches := true
		preAllowed := len(v.pre) == 0
		for _, c := range set {
			if c.any {
				continue
			}
			cmp := compareVersion(v, c.version)
			pass := false
			switch c.op {
			case "":
				pass = cmp == 0
			case ">":
				pass = cmp > 0
			case ">=":
				pass = cmp >= 0
			case "<":
				pass = cmp < 0
			case "<=":
				pass = cmp <= 0
			}
			if !pass {
				matches = false
				break
			}
			if len(c.version.pre) > 0 && v.parts == c.version.parts {
				preAllowed = true
			}
		}
		if matches && preAllowed {
			return true
		}
	}
	return false
}
