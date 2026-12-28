package spdx

import (
	"errors"
	"strings"
)

// Correct ports spdx-correct 3.2.0 with its default GPL upgrade option.
func Correct(s string) (string, bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false, errors.New("Invalid argument. Expected non-empty string.")
	}
	valid := func(x string) bool { _, e := Parse(x); return e == nil }
	transform := func(x string) string {
		for _, c := range CorrectionTransforms(x) {
			c = strings.TrimSpace(c)
			if c != x && valid(c) {
				return c
			}
		}
		return ""
	}
	tables := CorrectionTables()
	fallback := func(x string) string {
		u := strings.ToUpper(x)
		for _, p := range tables.LastResorts {
			if strings.Contains(u, p[0]) {
				return p[1]
			}
		}
		return ""
	}
	transpose := func(x string, check func(string) string) string {
		for _, p := range tables.Transpositions {
			if strings.Contains(x, p[0]) {
				if y := check(strings.Replace(x, p[0], p[1], 1)); y != "" {
					return y
				}
			}
		}
		return ""
	}
	post := func(x string) (string, bool, error) {
		switch x {
		case "GPL-1.0", "LGPL-1.0", "AGPL-1.0", "GPL-2.0", "LGPL-2.0", "AGPL-2.0", "LGPL-2.1":
			x += "-only"
		case "GPL-1.0+", "GPL-2.0+", "GPL-3.0+", "LGPL-2.0+", "LGPL-2.1+", "LGPL-3.0+", "AGPL-1.0+", "AGPL-3.0+":
			x = strings.TrimSuffix(x, "+") + "-or-later"
		case "GPL-3.0", "LGPL-3.0", "AGPL-3.0":
			x += "-or-later"
		}
		return x, true, nil
	}
	if valid(s) {
		return post(s)
	}
	noPlus := strings.TrimSpace(strings.TrimSuffix(s, "+"))
	if valid(noPlus) {
		return post(noPlus)
	}
	if x := transform(s); x != "" {
		return post(x)
	}
	if x := transpose(s, func(a string) string {
		if valid(a) {
			return a
		}
		return transform(a)
	}); x != "" {
		return post(x)
	}
	if x := fallback(s); x != "" {
		return post(x)
	}
	if x := transpose(s, fallback); x != "" {
		return post(x)
	}
	return "", false, nil
}
