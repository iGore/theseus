package policy

import (
	"errors"
	"reflect"
	"testing"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
)

func TestCompletePolicy(t *testing.T) {
	for _, broken := range []bool{false, true} {
		table := &records.Table{Records: []records.Record{{ID: "a@1", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}}}
		var e error
		if broken {
			e = errors.New("broken")
		}
		calls := []string{}
		CompletePolicy(selection.Outcome{Table: table, CallbackErr: e}, func(err error) {
			if err != e {
				t.Fatal(err)
			}
			calls = append(calls, "debug")
		}, func(err error, got *records.Table) {
			if err != e || got != table {
				t.Fatal(err, got)
			}
			calls = append(calls, "callback")
		})
		want := []string{"callback"}
		if broken {
			want = []string{"debug", "callback"}
		}
		if !reflect.DeepEqual(calls, want) {
			t.Fatal(calls)
		}
	}
}
