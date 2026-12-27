package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/records"
)

func TestFilterPackages(t *testing.T) {
	table := &records.Table{Records: []records.Record{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "@scope/a@1"}, {ID: "p", Fields: []records.Field{{Key: "private", Value: true}}}}}
	for _, c := range []struct {
		p, x string
		priv bool
		want []string
	}{{"a", "b", false, []string{"a", "c", "@scope/a@1", "p"}}, {"a;b", "", false, []string{"a", "b"}}, {"b;a", "", false, []string{"a", "b"}}, {"a; b", "", false, []string{"a"}}, {"@scope/a@1", "", false, []string{"@scope/a@1"}}, {"p", "", true, nil}} {
		r := FilterPackages(table, c.p, c.x, c.priv)
		var got []string
		for _, v := range r.Records {
			got = append(got, v.ID)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%+v: %v", c, got)
		}
	}
}
