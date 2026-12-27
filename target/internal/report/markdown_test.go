package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestMarkdownRecord(t *testing.T) {
	r := records.Record{ID: "foo", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "repository", Value: "/path/to/foo"}}}
	got, err := MarkdownRecord(r, jsvalue.Undefined)
	if err != nil || got != "[foo](/path/to/foo) - MIT" {
		t.Fatal(got, err)
	}
	o := jsvalue.NewObject()
	o.Set("x", jsvalue.NewValue(false))
	got, err = MarkdownRecord(records.Record{ID: "foo", Fields: []records.Field{{Key: "repository", Value: "/x"}}}, jsvalue.NewValue(o))
	if err != nil || got != " - **[foo](/x)**\n    - x: undefined" {
		t.Fatal(got, err)
	}
	got, err = MarkdownRecord(records.Record{ID: "foo"}, jsvalue.Undefined)
	if err != nil || got != "[foo](undefined) - undefined" {
		t.Fatal(got, err)
	}
}

func TestMarkdownNullRecord(t *testing.T) {
	custom := jsvalue.NewObject()
	custom.Set("x", jsvalue.NewValue(false))
	for _, tc := range []struct {
		name   string
		format jsvalue.Value
	}{
		{"default", jsvalue.Undefined}, {"custom", jsvalue.NewValue(custom)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := records.Record{ID: "foo", IsNull: true}
			const want = "TypeError: Cannot read properties of null (reading 'repository')"
			got, err := MarkdownRecord(r, tc.format)
			if got != "" || err == nil || err.Error() != want {
				t.Fatalf("record %q %v", got, err)
			}
			table := records.NewTable()
			table.Set(records.Record{ID: "valid"})
			table.Set(r)
			got, err = AsMarkDown(table, tc.format)
			if got != "" || err == nil || err.Error() != want {
				t.Fatalf("table %q %v", got, err)
			}
		})
	}
}

func TestAsMarkdown(t *testing.T) {
	table := records.NewTable()
	table.Set(records.Record{ID: "foo", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "repository", Value: "/x"}}})
	got, err := AsMarkDown(table, jsvalue.Undefined)
	if err != nil || got != "[foo](/x) - MIT" {
		t.Fatal(got, err)
	}
	if _, err = AsMarkDown(nil, jsvalue.Undefined); err == nil {
		t.Fatal("missing error")
	}
	got, err = AsMarkDown(records.NewTable(), jsvalue.Undefined)
	if err != nil || got != "" {
		t.Fatal(got, err)
	}
	table = records.NewTable()
	table.Set(records.Record{ID: "abbrev@1.0.9", Fields: []records.Field{{Key: "licenses", Value: "ISC"}, {Key: "repository", Value: "https://github.com/isaacs/abbrev-js"}}})
	got, err = AsMarkDown(table, jsvalue.Undefined)
	if err != nil || got != "[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC" {
		t.Fatal(got, err)
	}
	format := jsvalue.NewObject()
	for _, key := range []string{"name", "description", "pewpew"} {
		format.Set(key, jsvalue.NewValue("x"))
	}
	got, err = AsMarkDown(table, jsvalue.NewValue(format))
	want := " - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**\n    - name: undefined\n    - description: undefined\n    - pewpew: undefined"
	if err != nil || got != want {
		t.Fatal(got, err)
	}
}
