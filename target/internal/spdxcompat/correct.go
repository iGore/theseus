package spdxcompat

import (
	"regexp"
	"strings"
	"theseus.local/licensechecker/model"
)

func transpositions() [][2]string {
	return [][2]string{{"APGL", "AGPL"}, {"Gpl", "GPL"}, {"GLP", "GPL"}, {"APL", "Apache"}, {"ISD", "ISC"}, {"GLP", "GPL"}, {"IST", "ISC"}, {"Claude", "Clause"}, {" or later", "+"}, {" International", ""}, {"GNU", "GPL"}, {"GUN", "GPL"}, {"+", ""}, {"GNU GPL", "GPL"}, {"GNU/GPL", "GPL"}, {"GNU GLP", "GPL"}, {"GNU General Public License", "GPL"}, {"Gnu public license", "GPL"}, {"GNU Public License", "GPL"}, {"GNU GENERAL PUBLIC LICENSE", "GPL"}, {"MTI", "MIT"}, {"Mozilla Public License", "MPL"}, {"WTH", "WTF"}, {"-License", ""}}
}
func fixedLastResorts() [][2]string {
	return [][2]string{{"UNLI", "Unlicense"}, {"WTF", "WTFPL"}, {"2 CLAUSE", "BSD-2-Clause"}, {"2-CLAUSE", "BSD-2-Clause"}, {"3 CLAUSE", "BSD-3-Clause"}, {"3-CLAUSE", "BSD-3-Clause"}, {"AFFERO", "AGPL-3.0-or-later"}, {"AGPL", "AGPL-3.0-or-later"}, {"APACHE", "Apache-2.0"}, {"ARTISTIC", "Artistic-2.0"}, {"Affero", "AGPL-3.0-or-later"}, {"BEER", "Beerware"}, {"BOOST", "BSL-1.0"}, {"BSD", "BSD-2-Clause"}, {"CDDL", "CDDL-1.1"}, {"ECLIPSE", "EPL-1.0"}, {"FUCK", "WTFPL"}, {"GNU", "GPL-3.0-or-later"}, {"LGPL", "LGPL-3.0-or-later"}, {"GPLV1", "GPL-1.0-only"}, {"GPLV2", "GPL-2.0-only"}, {"GPL", "GPL-3.0-or-later"}, {"MIT +NO-FALSE-ATTRIBS", "MITNFA"}, {"MIT", "MIT"}, {"MPL", "MPL-2.0"}, {"X11", "X11"}, {"ZLIB", "Zlib"}}
}
func trim(s string) string { return model.NewJSString(s).Trim().String() }

// replaceFirst preserves JavaScript's non-global regexp replacement semantics.
func replaceFirst(s, pattern, replacement string) string {
	r := regexp.MustCompile(pattern)
	p := r.FindStringSubmatchIndex(s)
	if p == nil {
		return s
	}
	return s[:p[0]] + string(r.ExpandString(nil, replacement, s, p)) + s[p[1]:]
}

const ws = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

func attribution(s string) string {
	for _, p := range [][2]string{{"Attribution", "BY"}, {"NonCommercial", "NC"}, {"NoDerivatives", "ND"}} {
		s = strings.Replace(s, p[0], p[1], 1)
	}
	s = replaceFirst(s, ` (\d)`, `-${1}`)
	return replaceFirst(s, ` ?International`, "")
}
func transformations(s string) []string {
	version := `,?` + ws + `*(V\.|v\.|V|v|Version|version)` + ws + `*(\d)`
	upperFirst := s
	if len(s) > 0 {
		r := []rune(s)
		upperFirst = strings.ToUpper(string(r[0])) + string(r[1:])
	}
	gpl := s + "-only"
	if strings.Contains(s, "3.0") {
		gpl = s + "-or-later"
	}
	return []string{strings.ToUpper(s), trim(s), strings.ReplaceAll(s, ".", ""), regexp.MustCompile(ws+`+`).ReplaceAllString(s, ""), regexp.MustCompile(ws+`+`).ReplaceAllString(s, "-"), strings.Replace(s, "v", "-", 1), replaceFirst(s, `,?`+ws+`*(\d)`, `-${1}`), replaceFirst(s, `,?`+ws+`*(\d)`, `-${1}.0`), replaceFirst(s, version, `-${2}`), replaceFirst(s, version, `-${2}.0`), upperFirst, strings.Replace(s, "/", "-", 1), replaceFirst(replaceFirst(s, ws+`*V`+ws+`*(\d)`, `-${1}`), `(\d)$`, `${1}.0`), gpl, s + "only", replaceFirst(s, `(\d)$`, `-${1}.0`), replaceFirst(s, `(-| )?(\d)$`, `-${2}-Clause`), replaceFirst(s, `(-| )clause(-| )(\d)`, `-${3}-Clause`), "CC-" + s, "CC-" + s + "-4.0", attribution(s), "CC-" + attribution(s) + "-4.0"}
}
func upgradeGPL(s string) string {
	switch s {
	case "GPL-1.0", "LGPL-1.0", "AGPL-1.0", "GPL-2.0", "LGPL-2.0", "AGPL-2.0", "LGPL-2.1":
		return s + "-only"
	case "GPL-3.0", "LGPL-3.0", "AGPL-3.0":
		return s + "-or-later"
	}
	return s
}

// Correct ports all 22 transformations, 24 ordered transpositions, 27 fixed
// last resorts plus every one-version family derived from the full active list.
// Parse failure is intentionally caught here, unlike exclusion satisfaction.
func (e *Engine) Correct(v model.Value) (model.Value, error) {
	if v.Kind() != model.StringKind || trim(v.String()) == "" {
		return model.Null(), &model.Fault{Kind: "Type", Stage: "spdx", Operation: "correct", Message: "Invalid argument. Expected non-empty string."}
	}
	s := trim(strings.TrimSuffix(v.String(), "+"))
	// A nonblank plus-only argument becomes empty after the strip. The source
	// reaches transform 11's missing first character and throws, not null.
	if s == "" {
		return model.Null(), &model.Fault{Kind: "Type", Stage: "spdx", Operation: "correct.transform", Message: "cannot uppercase missing first character"}
	}
	valid := func(x string) bool { _, err := e.Parse(x); return err == nil }
	transform := func(x string) string {
		for _, y := range transformations(x) {
			y = trim(y)
			if y != x && valid(y) {
				return y
			}
		}
		return ""
	}
	if valid(s) {
		return model.String(upgradeGPL(s)), nil
	}
	if x := transform(s); x != "" {
		return model.String(upgradeGPL(x)), nil
	}
	correction := func(check func(string) string) string {
		for _, p := range transpositions() {
			if strings.Contains(s, p[0]) {
				if x := check(strings.Replace(s, p[0], p[1], 1)); x != "" {
					return x
				}
			}
		}
		return ""
	}
	if x := correction(func(x string) string {
		if valid(x) {
			return x
		}
		return transform(x)
	}); x != "" {
		return model.String(upgradeGPL(x)), nil
	}
	last := append(fixedLastResorts(), oneVersionFamilies()...)
	resort := func(x string) string {
		x = strings.ToUpper(x)
		for _, p := range last {
			if strings.Contains(x, p[0]) {
				return p[1]
			}
		}
		return ""
	}
	if x := resort(s); x != "" {
		return model.String(upgradeGPL(x)), nil
	}
	if x := correction(resort); x != "" {
		return model.String(upgradeGPL(x)), nil
	}
	return model.Null(), nil
}

func oneVersionFamilies() [][2]string {
	last := [][2]string{}
	families := map[string][]string{}
	order := []string{}
	r := regexp.MustCompile(`^(.*)-\d+\.\d+$`)
	for _, id := range BaselineData().Licenses {
		key := "null"
		if m := r.FindStringSubmatch(id); m != nil {
			key = m[1]
		}
		if _, ok := families[key]; !ok {
			order = append(order, key)
		}
		families[key] = append(families[key], id)
	}
	for _, key := range order {
		ids := families[key]
		if len(ids) == 1 && key != "APL" {
			last = append(last, [2]string{key, ids[0]})
		}
	}
	return last
}
