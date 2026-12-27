package report

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestTreePrefixExamples(t *testing.T) {
	if got := treePrefix("foo", false); got != "├─ foo" {
		t.Fatal(got)
	}
	if got := treePrefix("", true); got != "└──┐" {
		t.Fatal(got)
	}
}

func TestTreeDirectExamples(t *testing.T) {
	tests := []struct {
		v    any
		want string
	}{
		{[]any{&TreeObject{}}, "└─ 0\n"},
		{&TreeObject{Properties: []TreeProperty{{"foo", &TreeObject{Properties: []TreeProperty{{"licenses", "MIT"}}}}}}, "└─ foo\n   └─ licenses: MIT\n"},
	}
	for _, tc := range tests {
		got, err := Tree(tc.v)
		if err != nil || got != tc.want {
			t.Fatalf("%q %v", got, err)
		}
	}
	r := &TreeObject{}
	r.Properties = []TreeProperty{{"self", r}}
	if got, err := Tree(r); err != nil || got != "└─ self (circular ref.)\n" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestTreeDateAndErrors(t *testing.T) {
	date := "Invalid Date"
	root := &TreeObject{Properties: []TreeProperty{{"when", &TreeObject{DateText: &date, Properties: []TreeProperty{{"note", "child"}}}}}}
	if got, err := Tree(root); err != nil || got != "└─ when: Invalid Date\n   └─ note: child\n" {
		t.Fatalf("%q %v", got, err)
	}
	root.Properties = []TreeProperty{{"a", &TreeObject{Properties: []TreeProperty{{"hasOwnProperty", "shadow"}, {"x", 1}}}}}
	if got, err := Tree(root); got != "" || err == nil {
		t.Fatalf("%q %v", got, err)
	}
}

func TestRenderRecordsNestedIdentity(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("x", jsvalue.NewValue("v"))
	r := []records.Record{{ID: "foo", Fields: []records.Field{{Key: "a", Value: jsvalue.NewValue(o)}, {Key: "b", Value: jsvalue.NewValue(o)}}}}
	got, err := RenderRecords(r)
	want := "└─ foo\n   ├─ a\n   │  └─ x: v\n   └─ b\n      └─ x: v\n"
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
}

func TestRenderRoot(t *testing.T) {
	r := records.Record{ID: "fixture@1.0.0", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "path", Value: "/scan"}}}
	want := "└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: /scan\n"
	if got := RenderRoot(r); got != want {
		t.Fatalf("%q != %q", got, want)
	}
}

func TestRenderRecords(t *testing.T) {
	rs := []records.Record{{ID: "a", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}, {ID: "b", Fields: []records.Field{{Key: "licenses", Value: "ISC"}}}}
	want := "├─ a\n│  └─ licenses: MIT\n└─ b\n   └─ licenses: ISC\n"
	got, err := RenderRecords(rs)
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	_, err = RenderRecords([]records.Record{{ID: "a", Fields: []records.Field{{Key: "hasOwnProperty", Value: "x"}}}})
	if err == nil {
		t.Fatal("expected traversal error")
	}
}
