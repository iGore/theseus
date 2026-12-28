package cli

import "testing"

func TestAbbreviations(t *testing.T) {
	a := Abbreviations([]string{"summary", "start"})
	if a["summ"] != "summary" || a["s"] != "" || a["start"] != "start" {
		t.Fatal(a)
	}
}
func TestResolveShorthand(t *testing.T) {
	known := []string{"summary", "start"}
	v := ResolveShorthand("-vh", known)
	if len(v) != 2 || v[0] != "--version" || v[1] != "--help" {
		t.Fatal(v)
	}
	if ResolveShorthand("--summ", known) != nil || ResolveShorthand("--summary", known) != nil {
		t.Fatal("known long options are not shorthand expansions")
	}
}
