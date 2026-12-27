package policy

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestDenyMatches(t *testing.T) {
	for _, c := range []struct {
		v    any
		s    string
		want bool
	}{{"Apache License, Version 2.0", "Apache License, Version 2.0", true}, {"ISC", "ISC", true}, {"MIT OR ISC", "MIT", false}, {[]any{"MIT"}, "MIT", false}} {
		if got := DenyMatches(jsvalue.NewValue(c.v), c.s); got != c.want {
			t.Fatalf("%v: %v", c.v, got)
		}
	}
}
func TestAllowMatches(t *testing.T) {
	for _, c := range []struct {
		v    any
		s    string
		want bool
	}{{"MIT OR ISC", "IT", true}, {[]any{"MIT", "ISC"}, "IT", false}, {[]any{"MIT", "ISC"}, "MIT", true}, {"MIT OR ISC", "BSD", false}} {
		got, e := AllowMatches(jsvalue.NewValue(c.v), c.s)
		if e != nil || got != c.want {
			t.Fatalf("%v: %v %v", c.v, got, e)
		}
	}
	_, e := AllowMatches(jsvalue.NewValue(nil), "MIT")
	if _, ok := e.(*TypeError); !ok {
		t.Fatalf("%v", e)
	}
}
