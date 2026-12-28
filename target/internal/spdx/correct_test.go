package spdx

import "testing"

func TestCorrect(t *testing.T) {
	for _, tc := range []struct {
		in, out string
		ok      bool
	}{{"Apache", "Apache-2.0", true}, {"Public Domain", "", false}, {"GPL-2.0", "GPL-2.0-only", true}, {"UNLICENSED", "Unlicense", true}, {"GPL-2.0+", "GPL-2.0-or-later", true}} {
		v, ok, e := Correct(tc.in)
		if e != nil || v != tc.out || ok != tc.ok {
			t.Errorf("%q: %q %v %v", tc.in, v, ok, e)
		}
	}
	if _, _, e := Correct("  "); e == nil {
		t.Fatal("expected error")
	}
}
