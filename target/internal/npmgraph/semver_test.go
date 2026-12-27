package npmgraph

import "testing"

func TestParseVersion(t *testing.T) {
	v, ok := parseVersion("v1.2.3+pkg")
	if !ok || v.parts != (versionParts{1, 2, 3}) || len(v.pre) != 0 {
		t.Fatalf("unexpected parsed version: %+v %v", v, ok)
	}
	if _, ok := parseVersion("invalid"); ok {
		t.Fatal("invalid version accepted")
	}
	v, ok = parseVersion("1.2.3-001")
	if !ok || v.pre[0] != "1" {
		t.Fatal("numeric prerelease not normalized")
	}
}

func TestCompareVersion(t *testing.T) {
	a, _ := parseVersion("1.0.0")
	b, _ := parseVersion("2.0.0")
	if compareVersion(a, b) != -1 || compareVersion(a, a) != 0 || compareVersion(b, a) != 1 {
		t.Fatal("incorrect version comparison")
	}
	x, _ := parseVersion("1.0.0-01")
	y, _ := parseVersion("1.0.0-1")
	if compareVersion(x, y) != 0 {
		t.Fatal("numeric prereleases must compare equally")
	}
}

func TestValidRange(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  bool
	}{{"^1.0.0", true}, {"latest", false}, {"", true}, {"1.2.x", true}, {">=1.0.0 <2.0.0", true}} {
		if got := validRange(tc.input); got != tc.want {
			t.Errorf("validRange(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestRangeSatisfied(t *testing.T) {
	for _, tc := range []struct {
		version, requirement string
		want                 bool
	}{
		{"2.0.0", "^1.0.0", false}, {"1.0.0", "^1.0.0", true}, {"1.0.0", "*", true},
		{"0.2.9", "^0.2.3", true}, {"0.3.0", "^0.2.3", false},
	} {
		if got := RangeSatisfied(tc.version, tc.requirement); got != tc.want {
			t.Errorf("%s %s: %v", tc.version, tc.requirement, got)
		}
	}
}

func TestLooseRangeSemantics(t *testing.T) {
	for _, tc := range []struct {
		version, requirement string
		want                 bool
	}{
		{"1.2.5", "~1.2.3", true}, {"1.3.0", "~1.2.3", false},
		{"1.2.5", "1.2.x", true}, {"1.3.0", "1.2.x", false},
		{"2.1.0", ">=1.0.0 <2.0.0 || ^2.0.0", true},
		{"1.3.0", "1.2.0 - 1.4.0", true},
		{"1.2.4-alpha", "^1.2.3", false},
		{"1.2.3-beta.2", "^1.2.3-beta.1", true},
		{"1.2.4-beta.2", "^1.2.3-beta.1", false},
		{"v1.2.3+pkg", "=1.2.3", true},
		{" 1.2.3 ", "1.2.3", true},
		{"1.0.0", "invalid-range", false},
	} {
		if got := RangeSatisfied(tc.version, tc.requirement); got != tc.want {
			t.Errorf("%s %s: %v != %v", tc.version, tc.requirement, got, tc.want)
		}
	}
}
