package spdx

import "testing"

func TestJSTrimWhitespace(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"\u0085MIT\u0085", "\u0085MIT\u0085"},
		{"\ufeff MIT \u00a0", "MIT"},
		{"\u0085", "\u0085"},
	} {
		if got := jsTrim(tc.input); got != tc.want {
			t.Errorf("jsTrim(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestTransform(t *testing.T) {
	e := New(PinnedTables())
	valid := func(s string) bool { _, err := e.Parse(s); return err == nil }
	for _, c := range []struct {
		in, out string
		ok      bool
	}{{"mit", "MIT", true}, {"unrecognized terms", "", false}, {"BSD clause 3", "BSD-3-Clause", true}, {"Simplified BSD license", "BSD-2-Clause", true}} {
		s, ok := Transform(c.in, valid)
		if s != c.out || ok != c.ok {
			t.Errorf("%q: %q %v", c.in, s, ok)
		}
	}
}
func TestTranspose(t *testing.T) {
	e := New(PinnedTables())
	valid := func(s string) bool { _, err := e.Parse(s); return err == nil }
	accept := func(s string) (string, bool) {
		if valid(s) {
			return s, true
		}
		return Transform(s, valid)
	}
	s, ok := Transpose("Apache License, Version 2.0", accept)
	if ok || s != "" {
		t.Fatalf("%q %v", s, ok)
	}
}
func TestFallback(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		in, out string
		ok      bool
	}{{"UNLICENSED", "Unlicense", true}, {"Public Domain", "", false}, {"terms for CERN-OHL-P", "CERN-OHL-P-2.0", true}, {"terms for libselinux", "", false}, {"MIT +NO-FALSE-ATTRIBS", "MITNFA", true}} {
		s, ok := e.Fallback(c.in)
		if s != c.out || ok != c.ok {
			t.Errorf("%q: %q %v", c.in, s, ok)
		}
	}
}
func TestUpgrade(t *testing.T) {
	for _, c := range []struct {
		in, out string
		on      bool
	}{{"GPL-2.0", "GPL-2.0-only", true}, {"GPL-3.0+", "GPL-3.0-or-later", true}, {"GPL-2.0", "GPL-2.0", false}, {"GPL-3.0", "GPL-3.0-or-later", true}} {
		if s := Upgrade(c.in, c.on); s != c.out {
			t.Errorf("%q: %q", c.in, s)
		}
	}
}
func TestCorrect(t *testing.T) {
	e := New(PinnedTables())
	for _, c := range []struct {
		in, out string
		ok      bool
	}{{"mit", "MIT", true}, {"Apache License, Version 2.0", "Apache-2.0", true}, {"UNLICENSED", "Unlicense", true}, {"Public Domain", "", false}, {"MTI", "MIT", true}, {"terms for CERN-OHL-P", "CERN-OHL-P-2.0", true}, {"terms for libselinux", "", false}, {"MIT +NO-FALSE-ATTRIBS", "MITNFA", true}} {
		s, ok, err := e.Correct(c.in, true)
		if err != nil || s != c.out || ok != c.ok {
			t.Errorf("%q: %q %v %v", c.in, s, ok, err)
		}
	}
	_, _, err := e.Correct("", true)
	if err == nil || err.Error() != "Invalid argument. Expected non-empty string." {
		t.Fatalf("empty: %v", err)
	}
	if _, _, err = e.Correct("+", true); err == nil {
		t.Fatal("plus should throw")
	}
}
