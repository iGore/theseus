package npmsemver

import "testing"

func TestParseRange(t *testing.T) {
	r, e := ParseRange("1.x")
	if e != nil || r.String() != ">=1.0.0 <2.0.0" {
		t.Fatal(r, e)
	}
	if _, e = ParseRange("latest"); e == nil {
		t.Fatal("expected error")
	}
}
func TestValidRange(t *testing.T) {
	if !ValidRange("1.x") || ValidRange("latest") {
		t.Fatal("wrong validity")
	}
}
func TestSatisfies(t *testing.T) {
	v, _ := ParseVersion("1.0.0", false)
	a, _ := ParseRange("1.x")
	b, _ := ParseRange("2.x")
	if !Satisfies(v, a) || Satisfies(v, b) {
		t.Fatal("wrong satisfaction")
	}
	p, _ := ParseVersion("1.2.3-beta.2", false)
	a, _ = ParseRange(">=1.2.3-beta.1 <2.0.0")
	if !Satisfies(p, a) {
		t.Fatal("prerelease")
	}
}
