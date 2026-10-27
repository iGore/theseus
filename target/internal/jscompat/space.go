// Package jscompat supplies selected ECMAScript lexical operations, not a VM.
package jscompat

import (
	"regexp"
	"strings"
)

// SpaceRunes is the ECMAScript WhiteSpace + LineTerminator class. In particular
// U+FEFF is included and U+0085/U+180E are not (unlike Unicode IsSpace).
const SpaceRunes = `\x09-\x0d\x20\x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

var spaces = regexp.MustCompile("[" + SpaceRunes + "]+")

// Trim applies String.trim's selected whitespace set.
func Trim(s string) string {
	return strings.Trim(s, "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
}

// Collapse is the range parser's /\s+/g replacement, preserving nonspaces.
func Collapse(s string) string { return spaces.ReplaceAllString(s, " ") }
