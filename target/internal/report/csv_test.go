package report

import (
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestCSVHeader(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("x", jsvalue.NewValue(false))
	custom := jsvalue.NewObject()
	for _, key := range []string{"name", "description", "pewpew"} {
		custom.Set(key, jsvalue.NewValue("x"))
	}
	for _, tc := range []struct {
		f, p jsvalue.Value
		want string
	}{
		{jsvalue.Undefined, jsvalue.Undefined, `"module name","license","repository"`},
		{jsvalue.NewValue(o), jsvalue.NewValue("prefix"), `"component","module name","x"`},
		{jsvalue.NewValue(o), jsvalue.Undefined, `"module name","x"`},
		{jsvalue.NewValue(custom), jsvalue.NewValue("main-module"), `"component","module name","name","description","pewpew"`},
	} {
		got, err := CSVHeader(tc.f, tc.p)
		if err != nil || got != tc.want {
			t.Fatalf("%q %v", got, err)
		}
	}
}

func TestCSVRow(t *testing.T) {
	r := records.Record{ID: "foo", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "repository", Value: "/path/to/foo"}}}
	got, err := CSVRow(r, jsvalue.Undefined, jsvalue.Undefined)
	if err != nil || got != `"foo","MIT","/path/to/foo"` {
		t.Fatal(got, err)
	}
	o := jsvalue.NewObject()
	o.Set("x", jsvalue.NewValue(false))
	got, err = CSVRow(records.Record{ID: "foo"}, jsvalue.NewValue(o), jsvalue.Undefined)
	if err != nil || got != `"foo","undefined"` {
		t.Fatal(got, err)
	}
	got, err = CSVRow(records.Record{ID: "foo"}, jsvalue.Undefined, jsvalue.Undefined)
	if err != nil || got != `"foo","",""` {
		t.Fatal(got, err)
	}
	got, err = CSVRow(records.Record{ID: "foo", Fields: []records.Field{{Key: "x", Value: `a"b`}}}, jsvalue.NewValue(o), jsvalue.Undefined)
	if err != nil || got != `"foo","a"b"` {
		t.Fatal(got, err)
	}
}

func TestCSVNullRecord(t *testing.T) {
	custom := jsvalue.NewObject()
	custom.Set("x", jsvalue.NewValue(false))
	for _, tc := range []struct {
		name    string
		format  jsvalue.Value
		message string
	}{
		{"default", jsvalue.Undefined, "TypeError: Cannot read properties of null (reading 'licenses')"},
		{"custom", jsvalue.NewValue(custom), "TypeError: Cannot read properties of null (reading 'x')"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := records.Record{ID: "foo", IsNull: true}
			got, err := CSVRow(r, tc.format, jsvalue.Undefined)
			if got != "" || err == nil || err.Error() != tc.message {
				t.Fatalf("row %q %v", got, err)
			}
			table := records.NewTable()
			table.Set(records.Record{ID: "valid"})
			table.Set(r)
			got, err = AsCSV(table, tc.format, jsvalue.Undefined)
			if got != "" || err == nil || err.Error() != tc.message {
				t.Fatalf("table %q %v", got, err)
			}
		})
	}
}

func TestAsCSV(t *testing.T) {
	table := records.NewTable()
	table.Set(records.Record{ID: "foo", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "repository", Value: "/path/to/foo"}}})
	got, err := AsCSV(table, jsvalue.Undefined, jsvalue.Undefined)
	if err != nil || got != "\"module name\",\"license\",\"repository\"\n\"foo\",\"MIT\",\"/path/to/foo\"" {
		t.Fatal(got, err)
	}
	if _, err = AsCSV(nil, jsvalue.Undefined, jsvalue.Undefined); err == nil {
		t.Fatal("missing TypeError")
	}
	got, err = AsCSV(records.NewTable(), jsvalue.Undefined, jsvalue.Undefined)
	if err != nil || got != `"module name","license","repository"` {
		t.Fatal(got, err)
	}
	format := jsvalue.NewObject()
	for _, key := range []string{"name", "description", "pewpew"} {
		format.Set(key, jsvalue.NewValue("x"))
	}
	table = records.NewTable()
	table.Set(records.Record{ID: "abbrev@1.0.9", Fields: []records.Field{{Key: "name", Value: "abbrev"}, {Key: "description", Value: "Like ruby's abbrev module, but in js"}, {Key: "pewpew", Value: "<<Should Never be set>>"}}})
	got, err = AsCSV(table, jsvalue.NewValue(format), jsvalue.Undefined)
	want := "\"module name\",\"name\",\"description\",\"pewpew\"\n\"abbrev@1.0.9\",\"abbrev\",\"Like ruby's abbrev module, but in js\",\"<<Should Never be set>>\""
	if err != nil || got != want {
		t.Fatal(got, err)
	}
	got, err = AsCSV(table, jsvalue.NewValue(format), jsvalue.NewValue("main-module"))
	want = "\"component\",\"module name\",\"name\",\"description\",\"pewpew\"\n\"main-module\",\"abbrev@1.0.9\",\"abbrev\",\"Like ruby's abbrev module, but in js\",\"<<Should Never be set>>\""
	if err != nil || got != want {
		t.Fatal(got, err)
	}
}
