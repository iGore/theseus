package spdx

import "testing"

func TestNew(t *testing.T) {
	e := New(PinnedTables())
	if e == nil || len(e.tables.Current) != 708 {
		t.Fatal("missing current IDs")
	}
}
func TestIsLicenseID(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		id   string
		want bool
	}{{"MIT", true}, {"mit", false}, {"BSD", false}, {"UNKNOWN", false}, {"LGPL-2.0", true}} {
		if e.IsLicenseID(c.id) != c.want {
			t.Errorf("%s", c.id)
		}
	}
}
func TestIsException(t *testing.T) {
	e := New(PinnedTables())
	if !e.IsException("Bison-exception-2.2") || e.IsException("MIT") {
		t.Fatal("exception lookup")
	}
}
func TestLicenseIDs(t *testing.T) {
	e := New(PinnedTables())
	ids := e.LicenseIDs()
	if len(ids) != 708 {
		t.Fatal(len(ids))
	}
	before := ids[0]
	ids[0] = "changed"
	if e.LicenseIDs()[0] != before {
		t.Fatal("aliased")
	}
}
