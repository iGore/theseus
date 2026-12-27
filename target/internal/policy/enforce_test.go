package policy

import (
	"testing"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
)

func TestEnforce(t *testing.T) {
	mk := func(id string, v any) records.Record {
		return records.Record{ID: id, Fields: []records.Field{{Key: "licenses", Value: v}}}
	}
	for _, c := range []struct{ v, token string }{{"MIT", "MIT"}, {"ISC", "ISC"}, {"Apache License, Version 2.0", "Apache License, Version 2.0"}} {
		o := selection.Outcome{Table: &records.Table{Records: []records.Record{mk("a", c.v)}}}
		_, r, e := Enforce(o, Prepared{Deny: []string{c.token}})
		if e != nil || r == nil || r.Status != 1 || r.Diagnostic != DenyDiagnostic(LicenseValue(o.Table.Records[0])) {
			t.Fatal(r, e)
		}
	}
	o := selection.Outcome{Table: &records.Table{Records: []records.Record{mk("a@1", []any{"MIT", "ISC"}), mk("b@1", "MIT")}}}
	_, r, e := Enforce(o, Prepared{Deny: []string{"MIT"}})
	if e != nil || r == nil || r.Diagnostic != "Found license defined by the --failOn flag: \"MIT\". Exiting.\n" {
		t.Fatal(r, e)
	}
	empty := selection.Outcome{Table: records.NewTable()}
	got, r, e := Enforce(empty, Prepared{Deny: []string{"MIT"}})
	if got.Table != empty.Table || r != nil || e != nil {
		t.Fatal(got, r, e)
	}
}
