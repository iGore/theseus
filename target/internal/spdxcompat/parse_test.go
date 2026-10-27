package spdxcompat

import "testing"

// Source-derived acceptance of the selected 3.0.0 grammar, not a live oracle.
func TestSelectedGrammar(t *testing.T) {
	e := New(BaselineData())
	for _, s := range []string{"MIT", "LGPL-2.0 OR (ISC AND BSD-3-Clause+)", "MIT+ WITH Bison-exception-2.2", "DocumentRef-doc : LicenseRef-local", "LicenseRef-local", " MIT ", "MIT AND ISC AND BSD-3-Clause"} {
		if _, err := e.Parse(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"", "mit", "Apache 2", "MIT +", "MIT\t", "MIT WITH nope", "LicenseRef-x+", "LicenseRef-x WITH Bison-exception-2.2", "DocumentRef-x:MIT", "()", "MIT OR", "MIT ISC", "(MIT", "MIT)"} {
		if _, err := e.Parse(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	x, err := e.Parse("MIT OR ISC AND BSD-3-Clause")
	if err != nil || x.Op != "or" || x.Right.Op != "and" {
		t.Fatalf("precedence: %#v %v", x, err)
	}
	x, err = e.Parse("MIT AND ISC AND BSD-3-Clause")
	if err != nil || x.Right.Op != "and" {
		t.Fatalf("right association: %#v %v", x, err)
	}
}

func TestEverySelectedIdentifier(t *testing.T) {
	d := BaselineData()
	e := New(d)
	if len(d.Licenses) != 342 || len(d.Deprecated) != 21 || len(d.Exceptions) != 27 {
		t.Fatalf("incomplete tables: %d %d %d", len(d.Licenses), len(d.Deprecated), len(d.Exceptions))
	}
	for _, id := range append(d.Licenses, d.Deprecated...) {
		x, err := e.Parse(id)
		if err != nil || x.License != id {
			t.Errorf("%s: %v", id, err)
		}
	}
	for _, id := range d.Exceptions {
		x, err := e.Parse("MIT WITH " + id)
		if err != nil || x.Exception != id {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"MIT", "MIT OR (ISC AND BSD-3-Clause+)", "LicenseRef-a", "DocumentRef-x:", "(  )"} {
		f.Add(s)
	}
	e := New(BaselineData())
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 8192 {
			t.Skip()
		}
		x, err := e.Parse(s)
		if err == nil && x == nil {
			t.Fatal("nil success")
		}
	})
}
