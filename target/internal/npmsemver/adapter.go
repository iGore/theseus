// Package npmsemver implements the selected npm 5.5 loose range profile using
// Masterminds only for immutable version comparison, never its range grammar.
package npmsemver

import (
	"fmt"
	semver "github.com/Masterminds/semver/v3"
	"regexp"
	"strconv"
	"strings"
	"theseus.local/licensechecker/internal/jscompat"
	"unicode/utf16"
)

// Adapter is stateless and safe to share between independent scans.
type Adapter struct{}

// New returns a selected-profile adapter without changing package globals.
func New() *Adapter { return &Adapter{} }

var versionRE = regexp.MustCompile(`^[v=` + jscompat.SpaceRunes + `]*([0-9]+)\.([0-9]+)\.([0-9]+)(?:-?([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)
var digits = regexp.MustCompile(`^[0-9]+$`)

func numericText(s string) string {
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}
	return s
}

func parse(s string) *semver.Version {
	if len(utf16.Encode([]rune(s))) > 256 {
		return nil
	}
	m := versionRE.FindStringSubmatch(jscompat.Trim(s))
	if m == nil {
		return nil
	}
	v := ""
	for i := 1; i <= 3; i++ {
		n, e := strconv.ParseUint(numericText(m[i]), 10, 53)
		if e != nil || n > 9007199254740991 {
			return nil
		}
		if i > 1 {
			v += "."
		}
		v += strconv.FormatUint(n, 10)
	}
	if m[4] != "" {
		p := strings.Split(m[4], ".")
		for i, x := range p {
			if digits.MatchString(x) {
				p[i] = numericText(x)
			}
		}
		v += "-" + strings.Join(p, ".")
	}
	if m[5] != "" {
		v += "+" + m[5]
	}
	r, e := semver.StrictNewVersion(v)
	if e != nil {
		return nil
	}
	return r
}

// Clean returns npm's canonical version (without build metadata), or empty.
func (a *Adapter) Clean(s string) string {
	s = jscompat.Trim(s)
	s = strings.TrimLeft(s, "=v")
	v := parse(s)
	if v == nil {
		return ""
	}
	r := fmt.Sprintf("%d.%d.%d", v.Major(), v.Minor(), v.Patch())
	if v.Prerelease() != "" {
		// npm keeps numeric identifiers >= MAX_SAFE_INTEGER as strings in
		// its display version, even when they contain leading zeroes.
		m := versionRE.FindStringSubmatch(jscompat.Trim(s))
		p := strings.Split(m[4], ".")
		for i, x := range p {
			if digits.MatchString(x) {
				n, e := strconv.ParseUint(numericText(x), 10, 53)
				if e == nil && n < 9007199254740991 {
					p[i] = strconv.FormatUint(n, 10)
				}
			}
		}
		r += "-" + strings.Join(p, ".")
	}
	return r
}

type comparator struct {
	op string
	v  *semver.Version
}
type partial struct {
	n     [3]uint64
	count int
	pre   string
}

var partialRE = regexp.MustCompile(`^[v=]*([0-9]+|[xX*])(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?(?:-?([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func part(s string) (p partial, ok bool) {
	m := partialRE.FindStringSubmatch(s)
	if m == nil {
		return p, false
	}
	wild := false
	for i := 0; i < 3; i++ {
		x := m[i+1]
		if x == "" || x == "*" || x == "x" || x == "X" {
			wild = true
			continue
		}
		if wild {
			continue
		}
		n, e := strconv.ParseUint(numericText(x), 10, 53)
		if e != nil {
			return p, false
		}
		p.n[i] = n
		p.count++
	}
	p.pre = m[4]
	if p.count < 3 && p.pre != "" {
		return p, false
	}
	return p, true
}
func ver(n [3]uint64, pre string) *semver.Version {
	s := fmt.Sprintf("%d.%d.%d", n[0], n[1], n[2])
	if pre != "" {
		s += "-" + pre
	}
	return parse(s)
}
func cmp(op string, n [3]uint64, pre string) comparator { return comparator{op, ver(n, pre)} }
func upper(p partial, at int) [3]uint64 {
	n := p.n
	n[at]++
	for i := at + 1; i < 3; i++ {
		n[i] = 0
	}
	return n
}
func expand(token string) ([]comparator, bool) {
	op := ""
	for _, x := range []string{">=", "<=", ">", "<", "=", "~>", "~", "^"} {
		if strings.HasPrefix(token, x) {
			op = x
			token = token[len(x):]
			break
		}
	}
	p, ok := part(token)
	if !ok {
		return nil, false
	}
	n := p.n
	if p.count == 0 {
		if op == ">" || op == "<" {
			return []comparator{cmp("<", [3]uint64{}, "")}, true
		}
		return nil, true
	}
	if op == "~" || op == "~>" || op == "^" {
		at := 0
		if op != "^" {
			if p.count >= 2 {
				at = 1
			}
		} else if n[0] == 0 && p.count >= 2 {
			at = 1
			if n[1] == 0 && p.count >= 3 {
				at = 2
			}
		}
		return []comparator{cmp(">=", n, p.pre), cmp("<", upper(p, at), "")}, true
	}
	if p.count == 3 {
		return []comparator{cmp(op, n, p.pre)}, true
	}
	switch op {
	case ">":
		return []comparator{cmp(">=", upper(p, p.count-1), "")}, true
	case ">=":
		return []comparator{cmp(">=", n, "")}, true
	case "<":
		return []comparator{cmp("<", n, "")}, true
	case "<=":
		return []comparator{cmp("<", upper(p, p.count-1), "")}, true
	default:
		return []comparator{cmp(">=", n, ""), cmp("<", upper(p, p.count-1), "")}, true
	}
}

var opSpace = regexp.MustCompile(`([<>]=?|=|~>|~|\^)\s+`)

func ranges(s string) ([][]comparator, bool) {
	sets := [][]comparator{}
	for _, r := range strings.Split(s, "||") {
		r = jscompat.Trim(jscompat.Collapse(r))
		cs := []comparator{}
		validCount := 0
		if r == "" {
			validCount = 1
		}
		if strings.Contains(r, " - ") {
			h := strings.Split(r, " - ")
			if len(h) != 2 {
				continue
			}
			a, ok := part(jscompat.Trim(h[0]))
			if !ok {
				continue
			}
			b, ok := part(jscompat.Trim(h[1]))
			if !ok {
				continue
			}
			validCount++
			if a.count > 0 {
				cs = append(cs, cmp(">=", a.n, a.pre))
			}
			if b.count == 3 {
				cs = append(cs, cmp("<=", b.n, b.pre))
			} else if b.count > 0 {
				cs = append(cs, cmp("<", upper(b, b.count-1), ""))
			}
		} else {
			r = opSpace.ReplaceAllString(r, "$1")
			for _, t := range strings.Split(r, " ") {
				x, ok := expand(t)
				if !ok {
					continue
				}
				validCount++
				cs = append(cs, x...)
			}
		}
		for _, c := range cs {
			if c.v == nil {
				return nil, false
			}
		}
		if validCount > 0 {
			sets = append(sets, cs)
		}
	}
	return sets, len(sets) > 0
}

// ValidRange accepts a range if at least one loose comparator set remains.
func (a *Adapter) ValidRange(s string) bool { _, ok := ranges(s); return ok }

// Satisfies evaluates AND/OR sets and same-tuple prerelease admission.
func (a *Adapter) Satisfies(version, r string) bool {
	v := parse(version)
	if v == nil {
		return false
	}
	sets, ok := ranges(r)
	if !ok {
		return false
	}
	for _, cs := range sets {
		match := true
		admit := v.Prerelease() == ""
		for _, c := range cs {
			n := compare(v, c.v)
			switch c.op {
			case "", "=":
				match = match && n == 0
			case ">":
				match = match && n > 0
			case ">=":
				match = match && n >= 0
			case "<":
				match = match && n < 0
			case "<=":
				match = match && n <= 0
			}
			if c.v.Prerelease() != "" && v.Major() == c.v.Major() && v.Minor() == c.v.Minor() && v.Patch() == c.v.Patch() {
				admit = true
			}
		}
		if match && admit {
			return true
		}
	}
	return false
}

// compare uses Masterminds for main versions, and npm compareIdentifiers for
// prereleases. npm coerces *both* numeric identifiers to JS Number, including
// large strings (where rounding/Infinity differs from uint64/lexical ordering).
func compare(a, b *semver.Version) int {
	av := semver.New(a.Major(), a.Minor(), a.Patch(), "", "")
	bv := semver.New(b.Major(), b.Minor(), b.Patch(), "", "")
	if n := av.Compare(bv); n != 0 {
		return n
	}
	ap, bp := a.Prerelease(), b.Prerelease()
	if ap == bp {
		return 0
	}
	if ap == "" {
		return 1
	}
	if bp == "" {
		return -1
	}
	as, bs := strings.Split(ap, "."), strings.Split(bp, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, y := as[i], bs[i]
		if x == y {
			continue
		}
		xn, yn := digits.MatchString(x), digits.MatchString(y)
		if xn && yn {
			xf, _ := strconv.ParseFloat(x, 64)
			yf, _ := strconv.ParseFloat(y, 64)
			if xf < yf {
				return -1
			}
			if xf > yf {
				return 1
			}
			continue
		}
		if xn {
			return -1
		}
		if yn {
			return 1
		}
		if x < y {
			return -1
		}
		return 1
	}
	if len(as) < len(bs) {
		return -1
	}
	if len(as) > len(bs) {
		return 1
	}
	return 0
}
