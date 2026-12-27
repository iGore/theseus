package records

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
)

func TestRootRecord(t *testing.T) {
	got := RootRecord(npmgraph.RootManifest{Name: "fixture", Version: "1.0.0", License: "MIT"}, "/scan")
	want := Record{ID: "fixture@1.0.0", Fields: []Field{{"licenses", "MIT"}, {"path", "/scan"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v != %+v", got, want)
	}
}

func TestRecordID(t *testing.T) {
	if got := RecordID(jsvalue.NewValue("p"), jsvalue.NewValue("1")); got != "p@1" {
		t.Fatal(got)
	}
	if got := RecordID(jsvalue.Undefined, jsvalue.Undefined); got != "undefined@undefined" {
		t.Fatal(got)
	}
}

func TestNewRecord(t *testing.T) {
	for _, tt := range []struct {
		private bool
		fields  []Field
	}{
		{true, []Field{{"licenses", "UNKNOWN"}, {"private", true}}},
		{false, []Field{{"licenses", "UNKNOWN"}}},
	} {
		got := NewRecord("p@1", jsvalue.NewValue(tt.private))
		if got.ID != "p@1" || !reflect.DeepEqual(got.Fields, tt.fields) {
			t.Fatal(got)
		}
	}
}

func TestNewTableOrder(t *testing.T) {
	table := NewTable()
	if len(table.Records) != 0 {
		t.Fatal(table.Records)
	}
	table.Set(Record{ID: "p@1"})
	table.Set(Record{ID: "q@1"})
	table.Set(Record{ID: "p@1", Fields: []Field{{"x", 1}}})
	if !reflect.DeepEqual(table.Records, []Record{{ID: "p@1", Fields: []Field{{"x", 1}}}, {ID: "q@1"}}) {
		t.Fatal(table.Records)
	}
}
