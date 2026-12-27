package selection

import (
	"errors"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestSortAndNormalize(t *testing.T) {
	sentinel := errors.New("resolver")
	in := &records.Table{Records: []records.Record{{ID: "b", Fields: []records.Field{{Key: "licenses", Value: "ISC*"}}}, {ID: "a", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}}
	o, e := SortAndNormalize(in, sentinel, Options{OnlyUnknown: true})
	if e != nil || o.CallbackErr != sentinel || len(o.Table.Records) != 1 || o.Table.Records[0].ID != "b" {
		t.Fatal(o, e)
	}
	o, e = SortAndNormalize(&records.Table{}, sentinel, Options{})
	if e != nil || o.CallbackErr == sentinel || o.CallbackErr.Error() != "No packages found in this path.." {
		t.Fatal(o, e)
	}
}
