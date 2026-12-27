package spdx

import "testing"

func TestPinnedTables(t *testing.T) {
	x := PinnedTables()
	if len(x.Current) != 708 || len(x.Deprecated) != 26 || len(x.Exceptions) != 66 {
		t.Fatalf("counts: %d %d %d", len(x.Current), len(x.Deprecated), len(x.Exceptions))
	}
	seen := map[string]bool{}
	for _, group := range [][]string{x.Current, x.Deprecated, x.Exceptions} {
		for _, s := range group {
			if seen[s] {
				t.Fatalf("overlap %s", s)
			}
			seen[s] = true
		}
	}
	if !seen["MIT"] || !seen["Bison-exception-2.2"] {
		t.Fatal("missing IDs")
	}
}
