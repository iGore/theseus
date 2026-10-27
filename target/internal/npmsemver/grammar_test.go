package npmsemver

import "testing"

// Each row names a selected npm grammar production, independently of installed
// fixtures. Prerelease admission belongs to its own OR comparator set.
func TestGrammarProductionBoundaries(t *testing.T) {
	a := New()
	for _, x := range []struct {
		rule, v, r string
		want       bool
	}{
		{"exact", "1.2.3", "=1.2.3", true}, {"exact-build", "1.2.3+two", "1.2.3+one", true},
		{"major-partial", "1.9.9", "1", true}, {"minor-partial", "1.2.9", "1.2", true},
		{"X", "1.2.9", "1.2.X", true}, {"star", "99.1.2", "*", true},
		{"inequality-partial", "1.2.0", ">1.2", false}, {"inequality-major", "2.0.0", ">1", true},
		{"lte-partial", "1.2.99", "<=1.2", true}, {"lt-partial", "1.2.0", "<1.2", false},
		{"tilde-major", "1.99.0", "~1", true}, {"tilde-minor", "1.3.0", "~1.2", false},
		{"tilde-gt", "1.2.9", "~>1.2.3", true}, {"caret-zero-minor", "0.3.0", "^0.2", false},
		{"caret-zero-patch", "0.0.3", "^0.0.3", true}, {"caret-zero-major", "0.9.0", "^0", true},
		{"caret-major", "2.0.0", "^1.2.3", false}, {"caret-partial-patch", "0.0.9", "^0.0", true},
		{"hyphen-partial", "2.3.99", "1.2 - 2.3", true}, {"hyphen-major", "2.99.0", "1 - 2", true},
		{"hyphen-upper", "3.0.0", "1 - 2", false}, {"and", "1.5.0", ">=1 <2", true},
		{"or", "3.0.0", "^1 || ^3", true}, {"empty-or", "9.0.0", "1 ||", true},
		{"pre-same-tuple", "1.2.3-beta.2", ">=1.2.3-beta.1 <1.3", true},
		{"pre-wrong-set", "1.3.0-beta.1", ">=1.2.3-beta.1 <1.3 || >=1.3.0", false},
		{"pre-second-set", "1.3.0-beta.1", ">=1.2.3-beta.1 <1.3 || >=1.3.0-alpha", true},
		{"pre-build", "1.2.3-beta+build", ">=1.2.3-alpha <2", true},
	} {
		t.Run(x.rule, func(t *testing.T) {
			if got := a.Satisfies(x.v, x.r); got != x.want {
				t.Fatalf("%s satisfies %s: %v", x.v, x.r, got)
			}
		})
	}
	if got := a.Clean("1.2.3-"); got != "1.2.3--" {
		t.Fatal("loose hyphen identifier", got)
	}
	for _, v := range []string{"", "1.2", "word", "1.2.3.4", "1.2.3+", "9007199254740992.0.0"} {
		if a.Clean(v) != "" {
			t.Fatal("invalid version cleaned", v)
		}
	}
	for _, r := range []string{"git://host/project", "latest", "npm:alias@1", "!=1.2.3", "=>1", "=<1", "1,2"} {
		if a.ValidRange(r) || a.Satisfies("1.2.3", r) {
			t.Fatal("nonrange", r)
		}
	}
}
