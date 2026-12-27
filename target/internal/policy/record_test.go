package policy

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestLicenseValue(t *testing.T) {
	for _, c := range []struct {
		fields []records.Field
		want   jsvalue.Value
	}{{[]records.Field{{Key: "licenses", Value: "MIT"}, {Key: "path", Value: "/scan"}}, jsvalue.NewValue("MIT")}, {[]records.Field{{Key: "licenses", Value: []any{"MIT", "ISC"}}}, jsvalue.NewValue([]any{"MIT", "ISC"})}, {nil, jsvalue.Undefined}} {
		if got := LicenseValue(records.Record{Fields: c.fields}); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%v", got)
		}
	}
}
