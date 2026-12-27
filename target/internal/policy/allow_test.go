package policy

import (
	"strings"
	"testing"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
)

func TestFirstAllowFailure(t *testing.T) {
	complete := strings.Split("MIT;ISC;MIT;BSD-3-Clause;BSD;Apache-2.0;BSD-2-Clause;Apache*;BSD*;CC-BY-3.0;Unlicense;CC0-1.0;The MIT License;AFLv2.1,BSD;Public Domain;Custom: http://i.imgur.com/goJdO.png;WTFPL*;Apache License, Version 2.0;WTFPL;(MIT AND CC-BY-3.0);Custom: https://github.com/substack/node-browserify;BSD-3-Clause OR MIT;(WTFPL OR MIT)", ";")
	mk := func(id string, v any) records.Record {
		return records.Record{ID: id, Fields: []records.Field{{Key: "licenses", Value: v}}}
	}
	for _, c := range []struct {
		rs     []records.Record
		tokens []string
		want   string
	}{{[]records.Record{mk("a@1", "MIT"), mk("b@1", "BSD")}, []string{"MIT", "ISC"}, "b@1"}, {[]records.Record{mk("a@1", "MIT")}, []string{"ISC"}, "a@1"}, {[]records.Record{mk("a@1", "MIT"), mk("b@1", "ISC")}, complete, ""}, {[]records.Record{mk("a@1", []any{"MIT", "ISC"})}, []string{"IT"}, "a@1"}, {[]records.Record{mk("a@1", "MIT")}, nil, ""}} {
		r, e := FirstAllowFailure(&records.Table{Records: c.rs}, c.tokens)
		if e != nil {
			t.Fatal(e)
		}
		if c.want == "" {
			if r != nil {
				t.Fatal(r)
			}
			continue
		}
		if r == nil || !strings.Contains(r.Diagnostic, "\""+c.want+"\"") || r.Status != 1 {
			t.Fatalf("%+v", r)
		}
		if c.want == "a@1" && len(c.tokens) == 1 && c.tokens[0] == "IT" && r.Diagnostic != "Package \"a@1\" is licensed under \"MIT,ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n" {
			t.Fatal(r.Diagnostic)
		}
	}
}
func TestAllowControlledExamples(t *testing.T) {
	for _, c := range []struct{ value, token, want string }{{"MIT OR ISC", "IT", ""}, {"MIT OR ISC", "BSD", "Package \"a@1\" is licensed under \"MIT OR ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"}, {"MIT", "ISC", "Package \"a@1\" is licensed under \"MIT\" which is not permitted by the --onlyAllow flag. Exiting.\n"}} {
		o := selection.Outcome{Table: &records.Table{Records: []records.Record{{ID: "a@1", Fields: []records.Field{{Key: "licenses", Value: c.value}}}}}}
		got, r, e := Enforce(o, Prepared{Allow: []string{c.token}})
		if e != nil || got.Table != o.Table {
			t.Fatal(got, e)
		}
		if c.want == "" && r != nil || c.want != "" && (r == nil || r.Diagnostic != c.want) {
			t.Fatal(r)
		}
	}
	o := selection.Outcome{Table: records.NewTable()}
	got, r, e := Enforce(o, Prepared{Allow: []string{"MIT"}})
	if e != nil || r != nil || got.Table != o.Table {
		t.Fatal(got, r, e)
	}
}
