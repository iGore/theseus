package npmmanifest

import "testing"

func TestMatchGlob(t *testing.T) {
	if !MatchGlob("README.md", "README*") || MatchGlob("LICENSE", "README*") {
		t.Fatal("wrong glob result")
	}
	if MatchGlob(".secret", "*") {
		t.Fatal("hidden file")
	}
}
func TestMatchGlobBrace(t *testing.T) {
	if !MatchGlob("README.md", "{README,README.*}") {
		t.Fatal("brace expansion")
	}
}
func TestMatchGlobExtglob(t *testing.T) {
	if !MatchGlob("README.md", "README.@(md|txt)") {
		t.Fatal("extglob")
	}
	if !MatchGlob("a.txt", "a.!(md)") || MatchGlob("a.md", "a.!(md)") {
		t.Fatal("negated extglob")
	}
}
