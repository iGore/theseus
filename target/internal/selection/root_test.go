package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestSelectRoot(t *testing.T) {
	r := records.Record{ID: "fixture@1.0.0", Fields: []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "path", Value: "/scan"}}}
	if got := SelectRoot(r); !reflect.DeepEqual(got, r) {
		t.Fatalf("%+v", got)
	}
}
