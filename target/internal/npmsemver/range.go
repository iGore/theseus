package npmsemver

// Range expansion follows semver 5.7.3's strict comparator grammar.
import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Comparator struct {
	Op      string
	Version Version
	Any     bool
}
type Range struct{ Sets [][]Comparator }

func (r Range) String() string {
	sets := []string{}
	for _, set := range r.Sets {
		parts := []string{}
		for _, c := range set {
			if !c.Any {
				parts = append(parts, c.Op+c.Version.String())
			}
		}
		sets = append(sets, strings.Join(parts, " "))
	}
	return strings.Join(sets, "||")
}

var partial = regexp.MustCompile(`^[v=]*([0-9]+|[xX*])(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)

func expand(s string) ([]string, error) {
	op := ""
	for _, x := range []string{"~>", ">=", "<=", "~", "^", ">", "<", "="} {
		if strings.HasPrefix(s, x) {
			op = x
			s = strings.TrimPrefix(s, x)
			break
		}
	}
	m := partial.FindStringSubmatch(s)
	if m == nil {
		return nil, fmt.Errorf("invalid range")
	}
	x := func(s string) bool { return s == "" || s == "*" || s == "x" || s == "X" }
	nums := [3]uint64{}
	for i := 0; i < 3; i++ {
		if !x(m[i+1]) {
			if len(m[i+1]) > 1 && m[i+1][0] == '0' {
				return nil, fmt.Errorf("invalid range")
			}
			n, e := strconv.ParseUint(m[i+1], 10, 64)
			if e != nil || n > 9007199254740991 {
				return nil, fmt.Errorf("invalid range")
			}
			nums[i] = n
		}
	}
	xm := x(m[1])
	xn := xm || x(m[2])
	xp := xn || x(m[3])
	if xm {
		if op == ">" || op == "<" {
			return []string{"<0.0.0"}, nil
		}
		return nil, nil
	}
	a, b, c := nums[0], nums[1], nums[2]
	if xn {
		b = 0
	}
	if xp {
		c = 0
	}
	base := fmt.Sprintf("%d.%d.%d", a, b, c)
	if m[4] != "" && !xp {
		base += "-" + m[4]
	}
	if op == "^" || op == "~" || op == "~>" {
		var upper string
		if xn {
			upper = fmt.Sprintf("%d.0.0", a+1)
		} else if op != "^" || a == 0 && (xp || b != 0) {
			upper = fmt.Sprintf("%d.%d.0", a, b+1)
		} else if a == 0 && b == 0 {
			upper = fmt.Sprintf("0.0.%d", c+1)
		} else {
			upper = fmt.Sprintf("%d.0.0", a+1)
		}
		return []string{">=" + base, "<" + upper}, nil
	}
	if xp {
		if op == ">" || op == "<=" {
			if xn {
				a++
				b = 0
			} else {
				b++
			}
			base = fmt.Sprintf("%d.%d.0", a, b)
			if op == ">" {
				op = ">="
			} else {
				op = "<"
			}
		}
		if op != "" && op != "=" {
			return []string{op + base}, nil
		}
		upper := fmt.Sprintf("%d.%d.0", a, b+1)
		if xn {
			upper = fmt.Sprintf("%d.0.0", a+1)
		}
		return []string{">=" + base, "<" + upper}, nil
	}
	if op == "=" {
		op = ""
	}
	return []string{op + base}, nil
}
func ParseRange(input string) (Range, error) {
	var r Range
	for _, part := range strings.Split(strings.TrimSpace(input), "||") {
		part = strings.TrimSpace(part)
		hy := strings.Split(part, " - ")
		if len(hy) == 2 {
			lo, e := expand(hy[0])
			if e != nil {
				return r, e
			}
			hi, e := expand(hy[1])
			if e != nil {
				return r, e
			}
			l := ""
			h := ""
			if len(lo) > 0 {
				l = lo[0]
				if !strings.HasPrefix(l, ">") {
					l = ">=" + l
				}
			}
			if len(hi) > 1 {
				h = hi[1]
			} else if len(hi) == 1 {
				h = "<=" + hi[0]
			}
			part = l + " " + h
		} else if len(hy) > 2 {
			return r, fmt.Errorf("invalid range")
		}
		for _, op := range []string{">=", "<=", ">", "<", "=", "~>", "~", "^"} {
			part = strings.ReplaceAll(part, op+" ", op)
		}
		set := []Comparator{}
		for _, tok := range strings.Fields(part) {
			expanded, e := expand(tok)
			if e != nil {
				return Range{}, e
			}
			for _, item := range expanded {
				op := ""
				for _, o := range []string{">=", "<=", ">", "<"} {
					if strings.HasPrefix(item, o) {
						op = o
						item = strings.TrimPrefix(item, o)
						break
					}
				}
				v, e := ParseVersion(item, false)
				if e != nil {
					return Range{}, e
				}
				set = append(set, Comparator{Op: op, Version: v})
			}
		}
		if len(set) == 0 {
			set = append(set, Comparator{Any: true})
		}
		r.Sets = append(r.Sets, set)
	}
	return r, nil
}
func ValidRange(s string) bool { _, err := ParseRange(s); return err == nil }
func Satisfies(v Version, r Range) bool {
	for _, set := range r.Sets {
		ok := true
		pre := len(v.Prerelease) == 0
		for _, c := range set {
			if c.Any {
				continue
			}
			n := Compare(v, c.Version)
			switch c.Op {
			case "":
				ok = ok && n == 0
			case ">":
				ok = ok && n > 0
			case ">=":
				ok = ok && n >= 0
			case "<":
				ok = ok && n < 0
			case "<=":
				ok = ok && n <= 0
			}
			if len(c.Version.Prerelease) > 0 && c.Version.Major == v.Major && c.Version.Minor == v.Minor && c.Version.Patch == v.Patch {
				pre = true
			}
		}
		if ok && pre {
			return true
		}
	}
	return false
}
