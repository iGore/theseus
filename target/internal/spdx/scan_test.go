package spdx

import (
	"reflect"
	"testing"
)

func TestScan(t *testing.T) {
	v, e := Scan("MIT")
	if e != nil || !reflect.DeepEqual(v, []Token{{Type: "LICENSE", String: "MIT"}}) {
		t.Fatal(v, e)
	}
	for _, c := range []struct{ s, w string }{{"!MIT", "Error: Unexpected `T` at offset 3"}, {"MIT WITH Nokia-Qt-exception-1.1", "Error: Unexpected `N` at offset 9"}, {"GPL-2.0 +", "Error: Space before `+`"}, {"LicenseRef-", "Error: Expected idstring at offset 11"}} {
		_, e := Scan(c.s)
		if e == nil || e.Error() != c.w {
			t.Fatalf("%q: %v", c.s, e)
		}
	}
}
