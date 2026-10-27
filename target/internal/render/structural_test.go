package render

import (
	"strings"
	"testing"
)

func TestSixStructuralCells(t *testing.T) {
	cases := map[string]map[string][]string{
		"M-missing-fields":  {"tree": {"foo"}},
		"M-array":           {"tree": {"dual@1", "licenses", "0: MIT", "1: ISC"}},
		"M-quotes-newlines": {"tree": {"a@1", "licenses: MIT", "description: a\"b\nc"}, "summary": {"MIT: 1"}},
		"M-sanitized-text":  {"tree": {"text@1", "licenses: MIT", "licenseText: 'A' B C"}, "summary": {"MIT: 1"}},
	}
	count := 0
	for _, c := range loadCases(t) {
		for mode, parts := range cases[c.ID] {
			count++
			t.Run(c.ID+"/"+mode, func(t *testing.T) {
				r, o := caseInput(t, c, t.TempDir())
				setMode(&o, mode)
				got, e := New(nil).Format(r, o)
				if e != nil {
					t.Fatal(e)
				}
				if _, listed := c.Files[mode+".report"]; listed {
					t.Fatal("structural cell unexpectedly listed")
				}
				pos := 0
				for _, s := range parts {
					i := strings.Index(got[pos:], s)
					if i < 0 {
						t.Fatalf("missing ordered %q in %q", s, got)
					}
					pos += i + len(s)
				}
				if !strings.HasSuffix(got, "\n") {
					t.Fatal("missing node LF")
				}
				if mode == "summary" && strings.Count(got, "\n") != 1 {
					t.Fatal("extra groups")
				}
				if c.ID == "M-missing-fields" && strings.Count(got, "\n") != 1 {
					t.Fatal("invented fields")
				}
				if got+"\n" == got {
					t.Fatal("stdout LF seam")
				}
			})
		}
	}
	if count != 6 {
		t.Fatalf("structural cells=%d", count)
	}
}
