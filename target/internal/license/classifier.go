package license

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

const jsSpace = `[\x{0009}-\x{000D}\x{0020}\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]`

func jsPattern(s string) *regexp.Regexp {
	s = strings.TrimPrefix(s, "(?i)")
	var b strings.Builder
	inClass := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			i++
			if s[i] == 's' {
				b.WriteString(jsSpace)
			} else {
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
			continue
		}
		if c == '[' {
			inClass = true
		} else if c == ']' {
			inClass = false
		}
		if c == '.' && !inClass {
			// A non-Unicode JS dot consumes one UTF-16 code unit. Before
			// another token a supplementary rune cannot match as one dot.
			// At the end, matching its first surrogate is already sufficient.
			if i == len(s)-1 {
				b.WriteString(`[^\r\n\x{2028}\x{2029}]`)
			} else {
				b.WriteString(`[^\r\n\x{2028}\x{2029}\x{10000}-\x{10FFFF}]`)
			}
			continue
		}
		if !inClass && (c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			lower := c | 0x20
			b.WriteByte('[')
			b.WriteByte(lower - 0x20)
			b.WriteByte(lower)
			b.WriteByte(']')
		} else {
			b.WriteByte(c)
		}
	}
	return regexp.MustCompile(b.String())
}

var evidenceRules = []struct {
	re     *regexp.Regexp
	result string
}{
	{regexp.MustCompile(`The ISC License`), "ISC*"},
	{regexp.MustCompile(`ermission is hereby granted, free of charge, to any`), "MIT*"},
	{regexp.MustCompile(`edistribution and use in source and binary forms, with or withou`), "BSD*"},
	{regexp.MustCompile(`edistribution and use of this software in source and binary forms, with or withou`), "BSD-Source-Code*"},
	{regexp.MustCompile(`DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE`), "WTFPL*"},
	{regexp.MustCompile(`\bISC\b`), "ISC*"}, {regexp.MustCompile(`\bMIT\b`), "MIT*"}, {regexp.MustCompile(`\bBSD\b`), "BSD*"}, {regexp.MustCompile(`\bWTFPL\b`), "WTFPL*"}, {regexp.MustCompile(`\bApache License\b`), "Apache*"},
	{jsPattern(`(?i)The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission.`), "CC0-1.0*"},
}
var gpl = jsPattern(`(?i)\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)`)
var lgpl = jsPattern(`(?i)(?:LESSER|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)`)
var publicDomain = regexp.MustCompile(`[Pp]ublic [Dd]omain`)
var url = regexp.MustCompile(`https?://[-a-zA-Z0-9/.]*`)
var seeLicense = jsPattern(`(?i)SEE LICENSE IN ([^\r\n\x{2028}\x{2029}]*)`)

type Classifier struct{ engine *spdx.Engine }

func NewClassifier(engine *spdx.Engine) *Classifier { return &Classifier{engine: engine} }
func (c *Classifier) Classify(v jsvalue.Value) (jsvalue.Value, error) {
	if !jsvalue.Truthy(v) {
		return jsvalue.NewValue("Undefined"), nil
	}
	if v.Kind != jsvalue.String {
		return jsvalue.Value{}, errors.New("TypeError: str.replace is not a function")
	}
	text := v.Data.(string)
	if _, err := c.engine.Parse(text); err == nil {
		return v, nil
	}
	if result, ok := MatchTextRule(RemoveFirstLF(text)); ok {
		return jsvalue.NewValue(result), nil
	}
	return jsvalue.NewValue(nil), nil
}

var defaultClassifier *Classifier
var defaultClassifierOnce sync.Once

// ClassifyEvidence retains the pre-existing string-only interface.
func ClassifyEvidence(text string) string {
	defaultClassifierOnce.Do(func() { defaultClassifier = NewClassifier(spdx.New(spdx.PinnedTables())) })
	v, _ := defaultClassifier.Classify(jsvalue.NewValue(text))
	if v.Kind == jsvalue.String {
		return v.Data.(string)
	}
	return ""
}
