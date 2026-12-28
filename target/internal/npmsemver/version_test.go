package npmsemver

import "testing"

func TestParseVersion(t *testing.T) {
	v, e := ParseVersion("v1.0.0", true)
	if e != nil || v.String() != "1.0.0" {
		t.Fatal(v, e)
	}
	if _, e = ParseVersion("not-a-version", true); e == nil {
		t.Fatal("expected error")
	}
}
func TestClean(t *testing.T) {
	for _, tc := range []struct {
		in, out string
		ok      bool
	}{{"v1.0.0", "1.0.0", true}, {"not-a-version", "", false}} {
		s, ok := Clean(tc.in)
		if s != tc.out || ok != tc.ok {
			t.Fatal(s, ok)
		}
	}
}
func TestCompare(t *testing.T) {
	a, _ := ParseVersion("1.0.0", false)
	b, _ := ParseVersion("2.0.0", false)
	if Compare(a, a) != 0 || Compare(a, b) != -1 {
		t.Fatal("wrong comparison")
	}
	p, _ := ParseVersion("1.0.0-alpha.2", false)
	q, _ := ParseVersion("1.0.0-alpha.10", false)
	if Compare(p, q) != -1 || Compare(p, a) != -1 {
		t.Fatal("prerelease")
	}
}
