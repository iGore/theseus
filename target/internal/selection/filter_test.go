package selection

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
)

func TestMatchExcludedMember(t *testing.T) {
	e := spdx.New(spdx.PinnedTables())
	ex, _ := ClassifyExclusions([]string{"MIT"}, e)
	for _, c := range []struct {
		v                   jsvalue.Value
		match, unknown, bad bool
	}{{jsvalue.NewValue("MIT"), true, false, false}, {jsvalue.NewValue("UNKNOWN"), false, true, false}, {jsvalue.NewValue("Custom: MY-LICENSE.md"), false, false, false}, {jsvalue.Undefined, false, false, true}} {
		m, u, err := MatchExcludedMember(c.v, ex, e)
		if m != c.match || u != c.unknown || (err != nil) != c.bad {
			t.Fatalf("%+v %v %v %v", c, m, u, err)
		}
	}
	ex, _ = ClassifyExclusions([]string{"Public Domain"}, e)
	_, _, err := MatchExcludedMember(jsvalue.NewValue("MIT"), ex, e)
	if err == nil {
		t.Fatal("expected parser error")
	}
	ex, _ = ClassifyExclusions([]string{"Apache License, Version 2.0"}, e)
	m, _, err := MatchExcludedMember(jsvalue.NewValue("Apache License, Version 2.0"), ex, e)
	if !m || err != nil {
		t.Fatal(m, err)
	}
}

var _ records.Record

func TestFilterLicenses(t *testing.T) {
	e := spdx.New(spdx.PinnedTables())
	ex, _ := ClassifyExclusions([]string{"MIT"}, e)
	table := &records.Table{Records: []records.Record{{ID: "a", Fields: []records.Field{{Key: "licenses", Value: []any{"MIT", "UNKNOWN"}}}}, {ID: "b", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}}
	out, err := FilterLicenses(table, ex, e)
	if err != nil || len(out.Records) != 1 || out.Records[0].ID != "a" {
		t.Fatal(out, err)
	}
	table.Records[0].Fields[0].Value = []any{"ISC", jsvalue.Undefined}
	_, err = FilterLicenses(table, ex, e)
	if err == nil {
		t.Fatal("expected undefined error")
	}
}
