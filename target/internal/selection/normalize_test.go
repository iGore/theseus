package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestNormalizeRecord(t *testing.T) {
	for _, tc := range []struct{ in, want records.Record }{{records.Record{ID: "gamma", Fields: []records.Field{{Key: "licenses", Value: "Apache-2.0"}, {Key: "private", Value: true}}}, records.Record{ID: "gamma", Fields: []records.Field{{Key: "licenses", Value: "UNLICENSED"}, {Key: "private", Value: true}}}}, {records.Record{ID: "mono", Fields: []records.Field{{Key: "licenses", Value: nil}}}, records.Record{ID: "mono", Fields: []records.Field{{Key: "licenses", Value: "UNKNOWN"}}}}, {records.Record{ID: "app", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}, records.Record{ID: "app", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}} {
		if got := NormalizeRecord(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%+v != %+v", got, tc.want)
		}
	}
}

func TestNormalizeTruthAndMissing(t *testing.T) {
	for _, c := range []struct {
		fields []records.Field
		want   any
	}{
		{[]records.Field{{Key: "licenses", Value: "MIT"}, {Key: "private", Value: "yes"}}, "UNLICENSED"},
		{[]records.Field{{Key: "private", Value: false}}, "UNKNOWN"},
		{[]records.Field{{Key: "licenses", Value: "MIT"}, {Key: "private", Value: false}}, "MIT"},
	} {
		r := NormalizeRecord(records.Record{Fields: c.fields})
		var got any
		for _, f := range r.Fields {
			if f.Key == "licenses" {
				got = f.Value
			}
		}
		if got != c.want {
			t.Fatalf("got %v want %v", got, c.want)
		}
	}
}
