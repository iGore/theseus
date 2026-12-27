package delivery

import (
	"testing"
	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestShouldColorizeOutput(t *testing.T) {
	v := jsvalue.NewValue
	cases := []struct {
		c, o, csv, j, m any
		want            bool
	}{
		{true, "", false, false, false, true}, {true, "report", false, false, false, false},
		{true, "", true, false, false, false}, {true, "", false, true, false, false},
		{true, "", false, false, true, false}, {false, "", false, false, false, false},
	}
	for _, x := range cases {
		if got := ShouldColorizeOutput(v(x.c), v(x.o), v(x.csv), v(x.j), v(x.m)); got != x.want {
			t.Fatalf("%+v: %v", x, got)
		}
	}
}

func TestRekeyRecords(t *testing.T) {
	enabled := ansi.Capability{Enabled: true, Level: 1}
	table := &records.Table{Records: []records.Record{{ID: "alpha@1.0.0"}}}
	RekeyRecords(table, enabled)
	if got := table.Records[0].ID; got != "\x1b[34malpha\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1.0.0\x1b[39m" {
		t.Fatal(got)
	}
	table = &records.Table{Records: []records.Record{{ID: "a@1"}}}
	RekeyRecords(table, ansi.Capability{})
	if len(table.Records) != 0 {
		t.Fatal(table)
	}
	table = &records.Table{Records: []records.Record{{ID: "@scope/pkg@1", Fields: []records.Field{{Key: "licenses", Value: "first"}}}, {ID: "@scope/pkg@2", Fields: []records.Field{{Key: "licenses", Value: "second"}}}}}
	RekeyRecords(table, enabled)
	if len(table.Records) != 1 || table.Records[0].ID != "\x1b[2m@\x1b[22m\x1b[32mscope/pkg\x1b[39m" || table.Records[0].Fields[0].Value != "second" {
		t.Fatal(table)
	}
	table = &records.Table{Records: []records.Record{{ID: "10"}, {ID: "2"}}}
	RekeyRecords(table, enabled)
	if len(table.Records) != 2 || table.Records[0].ID != "\x1b[34m2\x1b[39m\x1b[2m@\x1b[22m\x1b[32mundefined\x1b[39m" {
		t.Fatal(table)
	}
}
