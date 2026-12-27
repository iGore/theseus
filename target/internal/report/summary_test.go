package report

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

func TestCountLicenses(t *testing.T) {
	table := records.NewTable()
	for _, s := range []string{"MIT", "ISC", "MIT", "constructor", "__proto__"} {
		table.Records = append(table.Records, records.Record{Fields: []records.Field{{Key: "licenses", Value: s}}})
	}
	o, err := CountLicenses(table)
	if err != nil {
		t.Fatal(err)
	}
	mit, _ := o.Get("MIT")
	if mit.Data.(float64) != 2 {
		t.Fatal(mit)
	}
	isc, _ := o.Get("ISC")
	if isc.Data.(float64) != 1 {
		t.Fatal(isc)
	}
	c, _ := o.Get("constructor")
	if !math.IsNaN(c.Data.(float64)) {
		t.Fatal(c)
	}
	for _, k := range o.OwnKeys() {
		if k == "__proto__" {
			t.Fatal(k)
		}
	}
}

func TestCountLicensesEmptyArrayAndNullRecord(t *testing.T) {
	table := records.NewTable()
	table.Set(records.Record{ID: "a", Fields: []records.Field{{Key: "licenses", Value: []any{}}}})
	counts, err := CountLicenses(table)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := counts.Get("")
	if !ok || v.Data.(float64) != 1 {
		t.Fatal(v, ok)
	}
	table.Set(records.Record{ID: "null", IsNull: true})
	if result, err := CountLicenses(table); result != nil || err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'licenses')" {
		t.Fatal(result, err)
	}
}

func TestSortCounts(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("10", jsvalue.NewValue(1))
	o.Set("2", jsvalue.NewValue(1))
	o.Set("MIT", jsvalue.NewValue(2))
	got := SortCounts(o).OwnKeys()
	if len(got) != 3 || got[0] != "2" || got[1] != "10" || got[2] != "MIT" {
		t.Fatal(got)
	}
	o = jsvalue.NewObject()
	o.Set("MIT", jsvalue.NewValue(1))
	o.Set("ISC", jsvalue.NewValue(1))
	got = SortCounts(o).OwnKeys()
	if !reflect.DeepEqual(got, []string{"MIT", "ISC"}) {
		t.Fatal(got)
	}
}

func TestAsSummary(t *testing.T) {
	table := records.NewTable()
	for _, s := range []string{"MIT", "ISC", "MIT"} {
		table.Records = append(table.Records, records.Record{Fields: []records.Field{{Key: "licenses", Value: s}}})
	}
	got, err := AsSummary(table)
	if err != nil || got != "├─ MIT: 2\n└─ ISC: 1\n" {
		t.Fatal(got, err)
	}
	table.Records = []records.Record{{Fields: []records.Field{{Key: "licenses", Value: "hasOwnProperty"}}}}
	if got, err = AsSummary(table); got != "" || err == nil || err.Error() != "TypeError: obj.hasOwnProperty is not a function" {
		t.Fatal(got, err)
	}
	for _, tc := range []struct {
		licenses []string
		want     string
	}{
		{[]string{"MIT"}, "└─ MIT: 1\n"},
		{[]string{"constructor", "toString"}, "├─ constructor: NaN\n└─ toString: NaN\n"},
	} {
		table := records.NewTable()
		for i, s := range tc.licenses {
			table.Set(records.Record{ID: fmt.Sprint(i), Fields: []records.Field{{Key: "licenses", Value: s}}})
		}
		got, err := AsSummary(table)
		if err != nil || got != tc.want {
			t.Fatalf("%q %v", got, err)
		}
	}
}
