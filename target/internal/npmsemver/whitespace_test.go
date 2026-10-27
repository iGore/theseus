package npmsemver

import (
	"strings"
	"testing"
)

func TestECMAScriptWhitespaceGrammar(t *testing.T) {
	a := New()
	for _, s := range []string{"\t", "\v", "\f", "\r", "\n", " ", "\u00a0", "\u1680", "\u2000", "\u200a", "\u2028", "\u2029", "\u202f", "\u205f", "\u3000", "\ufeff"} {
		if got := a.Clean(s + "v=" + s + "01.2.3" + s); got != "1.2.3" {
			t.Errorf("clean %q: %q", s, got)
		}
		for _, r := range []string{">=" + s + "1.0.0" + s + "<2", "1.0" + s + "-" + s + "1.9", "^" + s + "1.2.0", "~" + s + "1.2"} {
			if !a.ValidRange(r) || !a.Satisfies("1.2.3", r) {
				t.Errorf("range %q", r)
			}
		}
	}
	for _, s := range []string{"\u0085", "\u180e"} {
		if a.Clean(s+"1.2.3") != "" || a.ValidRange(s+"1.2.3") {
			t.Errorf("not JS whitespace: %q", s)
		}
	}
}

func TestPinnedNumericIdentifierAndLengthBoundaries(t *testing.T) {
	a := New()
	for _, tt := range []struct{ input, want string }{
		{"1.2.3-0009007199254740991", "1.2.3-0009007199254740991"},
		{"1.2.3-0009007199254740990", "1.2.3-9007199254740990"},
		{strings.Repeat(" ", 300) + "1.2.3", "1.2.3"},
	} {
		if got := a.Clean(tt.input); got != tt.want {
			t.Errorf("Clean(%q)=%q want %q", tt.input, got, tt.want)
		}
	}
	// compareIdentifiers coerces both digit identifiers to IEEE-754 Numbers.
	if !a.Satisfies("1.2.3-9007199254740993", "1.2.3-9007199254740992") {
		t.Error("numeric prerelease comparison must use JS Number")
	}
}
