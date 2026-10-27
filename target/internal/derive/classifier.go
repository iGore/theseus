// Package derive implements current-node metadata/license/file derivation.
package derive

import (
	"errors"
	"regexp"
	"strings"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

// ExpressionParser validates SPDX without correction.
type ExpressionParser interface {
	Parse(string) (*spdxcompat.Expr, error)
}

// Classifier preserves parser acceptance before applying ordered text heuristics.
type Classifier struct{ spdx ExpressionParser }

// NewClassifier binds the full selected expression engine.
func NewClassifier(spdx ExpressionParser) *Classifier { return &Classifier{spdx} }

const jsWhitespace = `[\x09-\x0d \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

type rule struct {
	re      *regexp.Regexp
	result  string
	version bool
}

func re(s string) *regexp.Regexp {
	return regexp.MustCompile(strings.ReplaceAll(s, `\s`, jsWhitespace))
}

var classifierRules = []rule{
	{re(`The ISC License`), "ISC*", false},
	{re(`ermission is hereby granted, free of charge, to any`), "MIT*", false},
	{re(`edistribution and use in source and binary forms, with or withou`), "BSD*", false},
	{re(`edistribution and use of this software in source and binary forms, with or withou`), "BSD-Source-Code*", false},
	{re(`DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE`), "WTFPL*", false},
	{re(`\bISC\b`), "ISC*", false}, {re(`\bMIT\b`), "MIT*", false}, {re(`\bBSD\b`), "BSD*", false}, {re(`\bWTFPL\b`), "WTFPL*", false}, {re(`\bApache License\b`), "Apache*", false},
	{re(`(?i)The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission.`), "CC0-1.0*", false},
	{re(`(?i)\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)`), "GPL-", true},
	{re(`(?i)(?:LESSER|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)`), "LGPL-", true},
	{re(`[Pp]ublic [Dd]omain`), "Public Domain", false},
	{re(`(https?://[-a-zA-Z0-9/.]*)`), "Custom: ", false},
	{re(`(?i)SEE LICENSE IN ([^\r\n\x{2028}\x{2029}]*)`), "Custom: ", false},
}

// regexString maps each UTF-16 unit to one rune, escaping surrogates and the
// two non-ASCII-to-ASCII folds absent in JavaScript non-unicode /i regexes.
func regexString(s model.JSString) string {
	var b strings.Builder
	for _, u := range s.Units() {
		r := rune(u)
		if u >= 0xd800 && u <= 0xdfff || u == 0x17f || u == 0x212a {
			r += 0xf0000
		}
		b.WriteRune(r)
	}
	return b.String()
}
func fromRegex(s string) model.JSString {
	var u []uint16
	for _, r := range s {
		if r >= 0xf0000 {
			r -= 0xf0000
		}
		u = append(u, uint16(r))
	}
	return model.JSStringFromUnits(u)
}

// Classify returns typed Null on no heuristic match, not the string "null".
func (c *Classifier) Classify(v model.Value) (model.Value, error) {
	if v.Kind() == model.StringKind {
		if _, err := c.spdx.Parse(v.String()); err == nil {
			return v, nil
		} else {
			var f *model.Fault
			if !errors.As(err, &f) || f.Kind != "Parse" {
				return model.Undefined(), err
			}
		}
	}
	if !model.Truthy(v) {
		return model.String("Undefined"), nil
	}
	if v.Kind() != model.StringKind {
		return model.Undefined(), &model.Fault{Kind: "Type", Stage: "derive", Operation: "replace", Message: "license.replace is not a function"}
	}
	s := strings.Replace(regexString(v.JSString()), "\n", "", 1)
	for _, r := range classifierRules {
		m := r.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		if r.version {
			capture := fromRegex(m[1])
			suffix := "*"
			if capture.Len() == 1 {
				suffix = ".0*"
			}
			u := append(model.NewJSString(r.result).Units(), capture.Units()...)
			u = append(u, model.NewJSString(suffix).Units()...)
			return model.StringValue(model.JSStringFromUnits(u)), nil
		}
		if len(m) > 1 {
			u := append(model.NewJSString(r.result).Units(), fromRegex(m[1]).Units()...)
			return model.StringValue(model.JSStringFromUnits(u)), nil
		}
		return model.String(r.result), nil
	}
	return model.Null(), nil
}
