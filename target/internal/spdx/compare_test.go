package spdx

import (
	"encoding/json"
	"testing"
)

func TestFindRank(t *testing.T) {
	var f RangeFamily
	if err := json.Unmarshal([]byte(`["GPL-1.0",["GPL-2.0","GPL-2.0-only"],"GPL-2.0-only"]`), &f); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id   string
		want int
	}{{"GPL-2.0-only", 1}, {"MIT", -1}} {
		if got := FindRank(f, tc.id); got != tc.want {
			t.Fatalf("%s: %d", tc.id, got)
		}
	}
}
func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		op, a, b string
		want     bool
	}{{"gt", "Apache-2.0", "Apache-1.1", true}, {"lt", "Apache-1.1", "Apache-2.0", true}, {"eq", "GPL-2.0", "GPL-2.0-only", true}, {"eq", "MIT", "MIT", false}, {"gt", "OLDAP-2.2.2", "OLDAP-2.2.1", true}, {"gt", "PHP-3.01", "PHP-3.0", true}} {
		v, e := Compare(tc.op, tc.a, tc.b)
		if e != nil || v != tc.want {
			t.Fatalf("%+v: %v %v", tc, v, e)
		}
	}
	_, e := Compare("gt", "MIT OR ISC", "MIT")
	if e == nil || e.Error() != `Error: "MIT OR ISC" is not a simple license identifier` {
		t.Fatal(e)
	}
}
