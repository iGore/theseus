package argv

import (
	"reflect"
	"testing"
)

func TestResolveShorthand(t *testing.T) {
	a := BuildAbbreviations([]string{"production", "packages", "help", "version"})
	for _, tc := range []struct {
		arg  string
		want []string
	}{
		{"--hv", []string{"--help", "--version"}}, {"--no-v", nil}, {"--pr", nil},
		{"-h", []string{"--help"}}, {"--help", nil}, {"--vh", []string{"--version", "--help"}},
	} {
		if got := ResolveShorthand(tc.arg, a); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s: %v", tc.arg, got)
		}
	}
}

func TestStripNegations(t *testing.T) {
	for _, tc := range []struct {
		in, name     string
		neg, present bool
	}{
		{"No-no-start", "start", false, true}, {"no-json", "json", true, true}, {"json", "json", false, false},
	} {
		n, neg, p := StripNegations(tc.in)
		if n != tc.name || neg != tc.neg || p != tc.present {
			t.Fatalf("%q: %q %v %v", tc.in, n, neg, p)
		}
	}
}

func TestIsTerminator(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want bool
	}{{"--", true}, {"---", true}, {"-", false}, {"--x", false}, {"", false}} {
		if got := IsTerminator(tc.s); got != tc.want {
			t.Fatalf("%q: %v", tc.s, got)
		}
	}
}

func TestSplitEquals(t *testing.T) {
	for _, tc := range []struct {
		in, name, value string
		found           bool
	}{
		{"--x=hello=world", "--x", "hello=world", true}, {"--x=", "--x", "", true}, {"--x", "--x", "", false},
	} {
		n, v, f := SplitEquals(tc.in)
		if n != tc.name || v != tc.value || f != tc.found {
			t.Fatalf("%q: %q %q %v", tc.in, n, v, f)
		}
	}
}
