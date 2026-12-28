package selection

import (
	"reflect"
	"testing"
)

func TestSplitExclusions(t *testing.T) {
	for _, x := range []struct {
		in  string
		out []string
	}{{`Apache License\, Version 2.0`, []string{"Apache License, Version 2.0"}}, {"MIT, BSD, Public Domain", []string{"MIT", "BSD", "Public Domain"}}} {
		v, e := SplitExclusions(x.in)
		if e != nil || !reflect.DeepEqual(v, x.out) {
			t.Fatalf("%q: %#v %v", x.in, v, e)
		}
	}
	_, e := SplitExclusions(",")
	if e == nil || e.Error() != "TypeError: Cannot read properties of null (reading 'map')" {
		t.Fatal(e)
	}
}
func TestSplitExclusionsSingleCharacters(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
		err   string
	}{
		{"M", []string{"M"}, ""},
		{",", nil, "TypeError: Cannot read properties of null (reading 'map')"},
		{"MI", []string{"MI"}, ""},
		{"MIT", []string{"MIT"}, ""},
		{"BSD", []string{"BSD"}, ""},
		{`Apache License\, Version 2.0`, []string{"Apache License, Version 2.0"}, ""},
	} {
		got, err := SplitExclusions(tc.input)
		if tc.err != "" {
			if err == nil || err.Error() != tc.err || got != nil {
				t.Errorf("%q: %#v %v", tc.input, got, err)
			}
		} else if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %#v %v; want %#v", tc.input, got, err, tc.want)
		}
	}
}

func TestSplitExclusionsLiteralClass(t *testing.T) {
	for _, input := range []string{"[", "]", "^", "[]^"} {
		got, err := SplitExclusions(input)
		if got != nil || err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'map')" {
			t.Errorf("%q: %#v %v", input, got, err)
		}
	}
	got, err := SplitExclusions("MIT[BSD]^ISC")
	if err != nil || !reflect.DeepEqual(got, []string{"MIT", "BSD", "ISC"}) {
		t.Fatalf("separated tokens: %#v %v", got, err)
	}
}

func TestBSDTokenBeforeCorrection(t *testing.T) {
	tokens, err := SplitExclusions("BSD")
	if err != nil || !reflect.DeepEqual(tokens, []string{"BSD"}) {
		t.Fatalf("BSD tokens: %q, %v", tokens, err)
	}
	x, err := CompileExclusions(tokens)
	if err != nil || x.Valid != "( (0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause) )" || len(x.Invalid) != 0 {
		t.Fatalf("BSD compilation: %+v, %v", x, err)
	}
}
func TestExpandBSD(t *testing.T) {
	if got := ExpandBSD("BSD"); got != "(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)" {
		t.Fatal(got)
	}
	if got := ExpandBSD("BSD-3-Clause"); got != "BSD-3-Clause" {
		t.Fatal(got)
	}
}
func TestCompileExclusions(t *testing.T) {
	for _, tc := range []struct {
		in      []string
		valid   string
		invalid []string
	}{{[]string{"MIT", "BSD", "Public Domain"}, "( MIT OR (0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause) )", []string{"Public Domain"}}, {[]string{"Public Domain"}, "(  )", []string{"Public Domain"}}} {
		got, e := CompileExclusions(tc.in)
		if e != nil || got.Valid != tc.valid || !reflect.DeepEqual(got.Invalid, tc.invalid) {
			t.Fatalf("%+v: %+v %v", tc, got, e)
		}
	}
}
