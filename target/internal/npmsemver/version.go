// Package npmsemver ports the reached semver 5.7.3 version semantics.
package npmsemver

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Version struct {
	Major, Minor, Patch uint64
	Prerelease, Build   []string
}

var strictVersion = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)
var looseVersion = regexp.MustCompile(`^[v=\s]*([0-9]+)\.([0-9]+)\.([0-9]+)(?:-?([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)

func ParseVersion(s string, loose bool) (Version, error) {
	var v Version
	if len(s) > 256 {
		return v, fmt.Errorf("invalid version")
	}
	r := strictVersion
	if loose {
		r = looseVersion
	}
	m := r.FindStringSubmatch(s)
	if m == nil {
		return v, fmt.Errorf("invalid version")
	}
	nums := []*uint64{&v.Major, &v.Minor, &v.Patch}
	for i, p := range nums {
		n, e := strconv.ParseUint(m[i+1], 10, 64)
		if e != nil || n > 9007199254740991 {
			return Version{}, fmt.Errorf("invalid version")
		}
		*p = n
	}
	if m[4] != "" {
		v.Prerelease = strings.Split(m[4], ".")
		for i, x := range v.Prerelease {
			if isDigits(x) {
				if !loose && len(x) > 1 && x[0] == '0' {
					return Version{}, fmt.Errorf("invalid version")
				}
				if n, e := strconv.ParseUint(x, 10, 64); e == nil && n < 9007199254740991 {
					v.Prerelease[i] = strconv.FormatUint(n, 10)
				}
			}
		}
	}
	if m[5] != "" {
		v.Build = strings.Split(m[5], ".")
	}
	return v, nil
}
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Prerelease) > 0 {
		s += "-" + strings.Join(v.Prerelease, ".")
	}
	return s
}
func Clean(s string) (string, bool) {
	v, e := ParseVersion(strings.TrimLeft(strings.TrimSpace(s), "=v"), true)
	if e != nil {
		return "", false
	}
	return v.String(), true
}
func Compare(a, b Version) int {
	for _, p := range [][2]uint64{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if p[0] < p[1] {
			return -1
		}
		if p[0] > p[1] {
			return 1
		}
	}
	if len(a.Prerelease) == 0 && len(b.Prerelease) > 0 {
		return 1
	}
	if len(b.Prerelease) == 0 && len(a.Prerelease) > 0 {
		return -1
	}
	for i, x := range a.Prerelease {
		if i >= len(b.Prerelease) {
			return 1
		}
		y := b.Prerelease[i]
		if x == y {
			continue
		}
		nx, ny := isDigits(x), isDigits(y)
		if nx && ny {
			xx, ex := strconv.ParseFloat(x, 64)
			yy, ey := strconv.ParseFloat(y, 64)
			if ex == nil && ey == nil {
				if xx < yy {
					return -1
				}
				if xx > yy {
					return 1
				}
				continue
			}
		}
		if nx && !ny {
			return -1
		}
		if !nx && ny {
			return 1
		}
		if x < y {
			return -1
		}
		return 1
	}
	if len(a.Prerelease) < len(b.Prerelease) {
		return -1
	}
	return 0
}
