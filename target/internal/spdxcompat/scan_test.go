package spdxcompat

import "testing"

// Assertions are derived from static inspection of the selected upstream scanner,
// including its unanchored regexp quirk, not from a different modern parser.
func TestScannerBoundaryRules(t *testing.T) {
	e := New(BaselineData())
	for _, s := range []string{"MIT+", "MIT WITHBison-exception-2.2", "MIT OR(ISC AND BSD-3-Clause)", "DocumentRef-doc:LicenseRef-local", "DocumentRef-doc : LicenseRef-local", "LicenseRef-a.b-1"} {
		if _, err := e.Parse(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"MIT +", "MIT\t+", "MIT\n", "MITWITH Bison-exception-2.2 OR", "LicenseRef-", "DocumentRef-x", "DocumentRef-x:", "LicenseRef-a++", "MIT WITH MIT", "MIT++", "MIT WITH Bison-exception-2.2+", "DocumentRef-d:LicenseRef-x WITH Bison-exception-2.2", "(MIT) WITH Bison-exception-2.2"} {
		if _, err := e.Parse(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	// Operator matching precedes identifiers and doesn't require word boundaries.
	tokens, err := e.scan("MIT ORISC")
	if err != nil || len(tokens) != 3 || tokens[1].text != "OR" {
		t.Fatal(tokens, err)
	}
	if _, err := e.Parse("MIT ORISC"); err != nil {
		t.Fatal(err)
	}
}
