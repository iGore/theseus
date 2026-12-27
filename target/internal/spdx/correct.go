package spdx

import (
	"errors"
	"regexp"
	"sort"
	"strings"
)

const ws = `[\x{0009}-\x{000D}\x{0020}\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]`

func jsTrim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r >= 0x09 && r <= 0x0d || r == 0x20 || r == 0xa0 || r == 0x1680 ||
			r >= 0x2000 && r <= 0x200a || r == 0x2028 || r == 0x2029 ||
			r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
	})
}
func replaceRE(s, pattern, repl string) string {
	r := regexp.MustCompile(pattern)
	loc := r.FindStringSubmatchIndex(s)
	if loc == nil {
		return s
	}
	return s[:loc[0]] + string(r.ExpandString(nil, repl, s, loc)) + s[loc[1]:]
}
func ccTransform(s string) string {
	s = strings.Replace(s, "Attribution", "BY", 1)
	s = strings.Replace(s, "NonCommercial", "NC", 1)
	s = strings.Replace(s, "NoDerivatives", "ND", 1)
	s = replaceRE(s, ` (\d)`, `-$1`)
	return replaceRE(s, ` ?International`, ``)
}
func transform(input string, valid func(string) bool) (string, bool, bool) {
	transforms := []func(string) string{
		strings.ToUpper, jsTrim, func(s string) string { return strings.ReplaceAll(s, ".", "") },
		func(s string) string { return regexp.MustCompile(ws+`+`).ReplaceAllString(s, "") },
		func(s string) string { return regexp.MustCompile(ws+`+`).ReplaceAllString(s, "-") },
		func(s string) string { return strings.Replace(s, "v", "-", 1) },
		func(s string) string { return replaceRE(s, `,?`+ws+`*(\d)`, `-$1`) },
		func(s string) string { return replaceRE(s, `,?`+ws+`*(\d)`, `-${1}.0`) },
		func(s string) string { return replaceRE(s, `,?`+ws+`*(V\.|v\.|V|v|Version|version)`+ws+`*(\d)`, `-$2`) },
		func(s string) string {
			return replaceRE(s, `,?`+ws+`*(V\.|v\.|V|v|Version|version)`+ws+`*(\d)`, `-${2}.0`)
		},
		func(s string) string { r := []rune(s); return strings.ToUpper(string(r[0])) + string(r[1:]) },
		func(s string) string { return strings.Replace(s, "/", "-", 1) },
		func(s string) string { return replaceRE(replaceRE(s, ws+`*V`+ws+`*(\d)`, `-$1`), `(\d)$`, `${1}.0`) },
		func(s string) string {
			if strings.Contains(s, "3.0") {
				return s + "-or-later"
			}
			return s + "-only"
		},
		func(s string) string { return s + "only" },
		func(s string) string { return replaceRE(s, `(\d)$`, `-${1}.0`) },
		func(s string) string { return replaceRE(s, `(-| )?(\d)$`, `-${2}-Clause`) },
		func(s string) string { return replaceRE(s, `(-| )clause(-| )(\d)`, `-${3}-Clause`) },
		func(s string) string {
			return replaceRE(s, `(?i)\b(Modified|New|Revised)(-| )?BSD((-| )License)?`, `BSD-3-Clause`)
		},
		func(s string) string { return replaceRE(s, `(?i)\bSimplified(-| )?BSD((-| )License)?`, `BSD-2-Clause`) },
		func(s string) string {
			return replaceRE(s, `(?i)\b(Free|Net)(-| )?BSD((-| )License)?`, `BSD-2-Clause-${1}BSD`)
		},
		func(s string) string {
			return replaceRE(s, `(?i)\bClear(-| )?BSD((-| )License)?`, `BSD-3-Clause-Clear`)
		},
		func(s string) string {
			return replaceRE(s, `(?i)\b(Old|Original)(-| )?BSD((-| )License)?`, `BSD-4-Clause`)
		},
		func(s string) string { return "CC-" + s }, func(s string) string { return "CC-" + s + "-4.0" }, ccTransform, func(s string) string { return "CC-" + ccTransform(s) + "-4.0" },
	}
	for i, f := range transforms {
		if i == 10 && input == "" {
			return "", false, true
		}
		candidate := jsTrim(f(input))
		if candidate != input && valid(candidate) {
			return candidate, true, false
		}
	}
	return "", false, false
}
func Transform(input string, valid func(string) bool) (string, bool) {
	s, ok, _ := transform(input, valid)
	return s, ok
}

type correctionPair struct{ pattern, replacement string }

// Sorted using the specification's en-US reference order and stable ties.
var transpositions = []correctionPair{
	{"GNU LESSER GENERAL PUBLIC LICENSE", "LGPL"}, {"GNU Lesser General Public License", "LGPL"}, {"GNU LESSER GENERAL PUBLIC LICENSE", "LGPL-2.1"}, {"GNU Lesser General Public License", "LGPL-2.1"},
	{"LESSER GENERAL PUBLIC LICENSE", "LGPL"}, {"Lesser General Public License", "LGPL"}, {"LESSER GENERAL PUBLIC LICENSE", "LGPL-2.1"}, {"Lesser General Public License", "LGPL-2.1"},
	{"Universal Permissive License", "UPL"}, {"GNU General Public License", "GPL"}, {"GNU GENERAL PUBLIC LICENSE", "GPL"}, {"Mozilla Public License", "MPL"}, {"Gnu public license", "GPL"}, {"GNU Public License", "GPL"},
	{" International", ""}, {" or later", "+"}, {"-License", ""}, {"GNU LGPL", "LGPL"}, {"GNU GLP", "GPL"}, {"GNU GPL", "GPL"}, {"GNU/GPL", "GPL"}, {"Claude", "Clause"}, {"WTFGPL", "WTFPL"},
	{"APGL", "AGPL"}, {"APL", "Apache"}, {"GLP", "GPL"}, {"GLP", "GPL"}, {"GNU", "GPL"}, {"Gpl", "GPL"}, {"GUN", "GPL"}, {"ISD", "ISC"}, {"IST", "ISC"}, {"MTI", "MIT"}, {"WTH", "WTF"}, {"+", ""},
}

func Transpose(input string, accept func(string) (string, bool)) (string, bool) {
	for _, p := range transpositions {
		if strings.Contains(input, p.pattern) {
			if result, ok := accept(strings.Replace(input, p.pattern, p.replacement, 1)); ok {
				return result, true
			}
		}
	}
	return "", false
}

// Reference en-US stable ordering of the pinned fallback patterns.
var fallbackOrder = []string{
	"ESA-PL-strong-copyleft",
	"MIT +NO-FALSE-ATTRIBS",
	"ESA-PL-weak-copyleft",
	"Sendmail-Open-Source",
	"ParaType-Free-Font",
	"ESA-PL-permissive",
	"LZMA-SDK-9.11-to",
	"Community-Spec",
	"CDLA-Sharing",
	"Hippocratic",
	"LiLiQ-Rplus",
	"OGDL-Taiwan",
	"Ubuntu-font",
	"CERN-OHL-P",
	"CERN-OHL-S",
	"CERN-OHL-W",
	"DL-DE-ZERO",
	"libselinux",
	"OGL-Canada",
	"3D-Slicer",
	"Frameworx",
	"Inner-Net",
	"Interbase",
	"2 CLAUSE",
	"2-CLAUSE",
	"3 CLAUSE",
	"3-CLAUSE",
	"ARTISTIC",
	"DL-DE-BY",
	"LZMA-SDK",
	"Sendmail",
	"TAPR-OHL",
	"CUA-OPL",
	"ECLIPSE",
	"Elastic",
	"LiLiQ-P",
	"LiLiQ-R",
	"NCGL-UK",
	"OpenMDW",
	"OpenPBS",
	"OSET-PL",
	"Unicode",
	"XFree86",
	"AFFERO",
	"Affero",
	"APACHE",
	"CATOSL",
	"CC-PDM",
	"Condor",
	"etalab",
	"JasPer",
	"libpng",
	"ODC-By",
	"OPL-UK",
	"Python",
	"RHeCos",
	"SAX-PD",
	"TORQUE",
	"Watcom",
	"Xdebug",
	"BOOST",
	"C-UDA",
	"CC-SA",
	"D-FSL",
	"ErlPL",
	"GPL-1",
	"GPL-2",
	"GPLV1",
	"GPLV2",
	"NICTA",
	"NPOSL",
	"O-UDA",
	"OPUBL",
	"SimPL",
	"SISSL",
	"TGPPL",
	"AGPL",
	"BEER",
	"BOLA",
	"BUSL",
	"CDDL",
	"COIL",
	"CPAL",
	"CPOL",
	"FUCK",
	"LGPL",
	"NASA",
	"NBPL",
	"OCLC",
	"ODbL",
	"OLFL",
	"PDDL",
	"RPSL",
	"SSPL",
	"UNLI",
	"Zend",
	"ZLIB",
	"BSD",
	"BSL",
	"CAL",
	"CC0",
	"CDL",
	"CPL",
	"GNU",
	"GPL",
	"IPL",
	"MIT",
	"MPL",
	"MVT",
	"OGC",
	"OPL",
	"OSC",
	"PSF",
	"QPL",
	"SPL",
	"SUL",
	"TPL",
	"UCL",
	"UPL",
	"VSL",
	"WTF",
	"X11",
}

func (e *Engine) Fallback(input string) (string, bool) {
	rows := []correctionPair{{"UNLI", "Unlicense"}, {"WTF", "WTFPL"}, {"2 CLAUSE", "BSD-2-Clause"}, {"2-CLAUSE", "BSD-2-Clause"}, {"3 CLAUSE", "BSD-3-Clause"}, {"3-CLAUSE", "BSD-3-Clause"}, {"AFFERO", "AGPL-3.0-or-later"}, {"AGPL", "AGPL-3.0-or-later"}, {"APACHE", "Apache-2.0"}, {"ARTISTIC", "Artistic-2.0"}, {"Affero", "AGPL-3.0-or-later"}, {"BEER", "Beerware"}, {"BOOST", "BSL-1.0"}, {"BSD", "BSD-2-Clause"}, {"CDDL", "CDDL-1.1"}, {"ECLIPSE", "EPL-1.0"}, {"FUCK", "WTFPL"}, {"GNU", "GPL-3.0-or-later"}, {"LGPL", "LGPL-3.0-or-later"}, {"GPLV1", "GPL-1.0-only"}, {"GPL-1", "GPL-1.0-only"}, {"GPLV2", "GPL-2.0-only"}, {"GPL-2", "GPL-2.0-only"}, {"GPL", "GPL-3.0-or-later"}, {"MIT +NO-FALSE-ATTRIBS", "MITNFA"}, {"MIT", "MIT"}, {"MPL", "MPL-2.0"}, {"X11", "X11"}, {"ZLIB", "Zlib"}}
	re := regexp.MustCompile(`^(.*)-\d+\.\d+$`)
	groups := map[string][]string{}
	keys := []string{}
	for _, id := range e.LicenseIDs() {
		m := re.FindStringSubmatch(id)
		key := "null"
		if m != nil {
			key = m[1]
		}
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], id)
	}
	for _, key := range keys {
		if len(groups[key]) == 1 && key != "APL" {
			rows = append(rows, correctionPair{key, groups[key][0]})
		}
	}
	rank := map[string]int{}
	for i, s := range fallbackOrder {
		rank[s] = i
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, aok := rank[rows[i].pattern]
		b, bok := rank[rows[j].pattern]
		if aok && bok {
			return a < b
		}
		if aok {
			return true
		}
		if bok {
			return false
		}
		if len(rows[i].pattern) != len(rows[j].pattern) {
			return len(rows[i].pattern) > len(rows[j].pattern)
		}
		return strings.ToUpper(rows[i].pattern) < strings.ToUpper(rows[j].pattern)
	})
	upper := strings.ToUpper(input)
	for _, row := range rows {
		if strings.Contains(upper, row.pattern) {
			return row.replacement, true
		}
	}
	return "", false
}
func Upgrade(input string, enabled bool) string {
	if !enabled {
		return input
	}
	switch input {
	case "GPL-1.0", "LGPL-1.0", "AGPL-1.0", "GPL-2.0", "LGPL-2.0", "AGPL-2.0", "LGPL-2.1":
		return input + "-only"
	case "GPL-1.0+", "GPL-2.0+", "GPL-3.0+", "LGPL-2.0+", "LGPL-2.1+", "LGPL-3.0+", "AGPL-1.0+", "AGPL-3.0+":
		return strings.TrimSuffix(input, "+") + "-or-later"
	case "GPL-3.0", "LGPL-3.0", "AGPL-3.0":
		return input + "-or-later"
	}
	return input
}
func (e *Engine) Correct(input string, upgrade bool) (string, bool, error) {
	input = jsTrim(input)
	if input == "" {
		return "", false, errors.New("Invalid argument. Expected non-empty string.")
	}
	valid := func(s string) bool { _, err := e.Parse(s); return err == nil }
	done := func(s string) (string, bool, error) { return Upgrade(s, upgrade), true, nil }
	if valid(input) {
		return done(input)
	}
	if s := jsTrim(strings.TrimSuffix(input, "+")); valid(s) {
		return done(s)
	}
	if s, ok, failed := transform(input, valid); failed {
		return "", false, errors.New("Cannot read properties of undefined (reading 'toUpperCase')")
	} else if ok {
		return done(s)
	}
	failed := false
	if s, ok := Transpose(input, func(s string) (string, bool) {
		if valid(s) {
			return s, true
		}
		out, ok, err := transform(s, valid)
		if err {
			failed = true
			return "", true
		}
		return out, ok
	}); ok {
		if failed {
			return "", false, errors.New("Cannot read properties of undefined (reading 'toUpperCase')")
		}
		return done(s)
	}
	if s, ok := e.Fallback(input); ok {
		return done(s)
	}
	if s, ok := Transpose(input, e.Fallback); ok {
		return done(s)
	}
	return "", false, nil
}
