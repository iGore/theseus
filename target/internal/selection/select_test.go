package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestSelectRecords(t *testing.T) {
	in := []records.Record{{ID: "theta@1.0.0", Fields: []records.Field{{Key: "licenses", Value: "ISC"}}}, {ID: "app@1.0.0", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}
	want := []records.Record{in[1], in[0]}
	if got := SelectRecords(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	if got := SelectRecords(nil); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestEmptyResultError(t *testing.T) {
	if err := EmptyResultError(nil); err == nil || err.Error() != "No packages found in this path.." {
		t.Fatal(err)
	}
	if err := EmptyResultError([]records.Record{{ID: "a"}}); err != nil {
		t.Fatal(err)
	}
}

func TestSelectSortNormalize(t *testing.T) {
	in := []records.Record{{ID: "b@1", Fields: []records.Field{{Key: "licenses", Value: nil}}}, {ID: "a@1", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}
	got := SelectRecords(in)
	if got[0].ID != "a@1" || got[1].Fields[0].Value != "UNKNOWN" {
		t.Fatal(got)
	}
}
