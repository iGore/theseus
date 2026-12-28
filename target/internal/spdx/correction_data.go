package spdx

import (
	"regexp"
	"sort"
	"strings"
)

// Ordered tables ported from spdx-correct 3.2.0, Apache-2.0.
type Tables struct{ Transpositions, LastResorts, Generated [][2]string }

func CorrectionTables() Tables {
	trans := [][2]string{{"APGL", "AGPL"}, {"Gpl", "GPL"}, {"GLP", "GPL"}, {"APL", "Apache"}, {"ISD", "ISC"}, {"GLP", "GPL"}, {"IST", "ISC"}, {"Claude", "Clause"}, {" or later", "+"}, {" International", ""}, {"GNU", "GPL"}, {"GUN", "GPL"}, {"+", ""}, {"GNU GPL", "GPL"}, {"GNU LGPL", "LGPL"}, {"GNU/GPL", "GPL"}, {"GNU GLP", "GPL"}, {"GNU LESSER GENERAL PUBLIC LICENSE", "LGPL"}, {"GNU Lesser General Public License", "LGPL"}, {"GNU LESSER GENERAL PUBLIC LICENSE", "LGPL-2.1"}, {"GNU Lesser General Public License", "LGPL-2.1"}, {"LESSER GENERAL PUBLIC LICENSE", "LGPL"}, {"Lesser General Public License", "LGPL"}, {"LESSER GENERAL PUBLIC LICENSE", "LGPL-2.1"}, {"Lesser General Public License", "LGPL-2.1"}, {"GNU General Public License", "GPL"}, {"Gnu public license", "GPL"}, {"GNU Public License", "GPL"}, {"GNU GENERAL PUBLIC LICENSE", "GPL"}, {"MTI", "MIT"}, {"Mozilla Public License", "MPL"}, {"Universal Permissive License", "UPL"}, {"WTH", "WTF"}, {"WTFGPL", "WTFPL"}, {"-License", ""}}
	last := [][2]string{{"UNLI", "Unlicense"}, {"WTF", "WTFPL"}, {"2 CLAUSE", "BSD-2-Clause"}, {"2-CLAUSE", "BSD-2-Clause"}, {"3 CLAUSE", "BSD-3-Clause"}, {"3-CLAUSE", "BSD-3-Clause"}, {"AFFERO", "AGPL-3.0-or-later"}, {"AGPL", "AGPL-3.0-or-later"}, {"APACHE", "Apache-2.0"}, {"ARTISTIC", "Artistic-2.0"}, {"Affero", "AGPL-3.0-or-later"}, {"BEER", "Beerware"}, {"BOOST", "BSL-1.0"}, {"BSD", "BSD-2-Clause"}, {"CDDL", "CDDL-1.1"}, {"ECLIPSE", "EPL-1.0"}, {"FUCK", "WTFPL"}, {"GNU", "GPL-3.0-or-later"}, {"LGPL", "LGPL-3.0-or-later"}, {"GPLV1", "GPL-1.0-only"}, {"GPL-1", "GPL-1.0-only"}, {"GPLV2", "GPL-2.0-only"}, {"GPL-2", "GPL-2.0-only"}, {"GPL", "GPL-3.0-or-later"}, {"MIT +NO-FALSE-ATTRIBS", "MITNFA"}, {"MIT", "MIT"}, {"MPL", "MPL-2.0"}, {"X11", "X11"}, {"ZLIB", "Zlib"}}
	re := regexp.MustCompile(`^(.*)-[0-9]+\.[0-9]+$`)
	groups := map[string][]string{}
	keys := []string{}
	for _, id := range activeIDs {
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
	generated := [][2]string{}
	for _, k := range keys {
		if len(groups[k]) == 1 && k != "APL" {
			generated = append(generated, [2]string{k, groups[k][0]})
		}
	}
	last = append(last, generated...)
	less := func(a, b [2]string) bool {
		if len(a[0]) != len(b[0]) {
			return len(a[0]) > len(b[0])
		}
		return strings.ToUpper(a[0]) < strings.ToUpper(b[0])
	}
	sort.SliceStable(trans, func(i, j int) bool { return less(trans[i], trans[j]) })
	sort.SliceStable(last, func(i, j int) bool { return less(last[i], last[j]) })
	return Tables{trans, last, generated}
}

// CorrectionTransforms returns the 27 independent spdx-correct transformations in source order.
func CorrectionTransforms(s string) []string {
	replaceFirst := func(pattern, repl string) string {
		re := regexp.MustCompile(pattern)
		loc := re.FindStringIndex(s)
		if loc == nil {
			return s
		}
		return s[:loc[0]] + re.ReplaceAllString(s[loc[0]:loc[1]], repl) + s[loc[1]:]
	}
	cc := strings.Replace(s, "Attribution", "BY", 1)
	cc = strings.Replace(cc, "NonCommercial", "NC", 1)
	cc = strings.Replace(cc, "NoDerivatives", "ND", 1)
	cc = replaceFirstIn(cc, ` ([0-9])`, `-$1`)
	cc = replaceFirstIn(cc, ` ?International`, ``)
	first := s
	if len([]rune(s)) > 0 {
		r := []rune(s)
		first = strings.ToUpper(string(r[0])) + string(r[1:])
	}
	suffix := "-only"
	if strings.Contains(s, "3.0") {
		suffix = "-or-later"
	}
	version := replaceFirst(`\s*V\s*([0-9])`, `-$1`)
	version = replaceFirstIn(version, `([0-9])$`, `${1}.0`)
	return []string{strings.ToUpper(s), strings.TrimSpace(s), strings.ReplaceAll(s, ".", ""), regexp.MustCompile(`\s+`).ReplaceAllString(s, ""), regexp.MustCompile(`\s+`).ReplaceAllString(s, "-"), strings.Replace(s, "v", "-", 1), replaceFirst(`,?\s*([0-9])`, `-$1`), replaceFirst(`,?\s*([0-9])`, `-${1}.0`), replaceFirst(`,?\s*(V\.|v\.|V|v|Version|version)\s*([0-9])`, `-$2`), replaceFirst(`,?\s*(V\.|v\.|V|v|Version|version)\s*([0-9])`, `-${2}.0`), first, strings.Replace(s, "/", "-", 1), version, s + suffix, s + "only", replaceFirst(`([0-9])$`, `-${1}.0`), replaceFirst(`(-| )?([0-9])$`, `-$2-Clause`), replaceFirst(`(-| )clause(-| )([0-9])`, `-$3-Clause`), replaceFirst(`(?i)\b(Modified|New|Revised)(-| )?BSD((-| )License)?`, `BSD-3-Clause`), replaceFirst(`(?i)\bSimplified(-| )?BSD((-| )License)?`, `BSD-2-Clause`), replaceFirst(`(?i)\b(Free|Net)(-| )?BSD((-| )License)?`, `BSD-2-Clause-${1}BSD`), replaceFirst(`(?i)\bClear(-| )?BSD((-| )License)?`, `BSD-3-Clause-Clear`), replaceFirst(`(?i)\b(Old|Original)(-| )?BSD((-| )License)?`, `BSD-4-Clause`), "CC-" + s, "CC-" + s + "-4.0", cc, "CC-" + cc + "-4.0"}
}
func replaceFirstIn(s, pattern, repl string) string {
	r := regexp.MustCompile(pattern)
	loc := r.FindStringIndex(s)
	if loc == nil {
		return s
	}
	return s[:loc[0]] + r.ReplaceAllString(s[loc[0]:loc[1]], repl) + s[loc[1]:]
}
