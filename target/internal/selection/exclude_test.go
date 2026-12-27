package selection

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

func TestTokenizeExclude(t *testing.T) {
	for _, c := range []struct {
		in   any
		want []string
		bad  bool
	}{{`Apache License\, Version 2.0`, []string{"Apache License, Version 2.0"}, false}, {" ", []string{""}, false}, {",", nil, true}, {nil, nil, false}, {"MIT,,ISC", []string{"MIT", "ISC"}, false}} {
		got, e := TokenizeExclude(jsvalue.NewValue(c.in))
		if !reflect.DeepEqual(got, c.want) || (e != nil) != c.bad {
			t.Fatalf("%q: %#v %v", c.in, got, e)
		}
	}
}

func TestTokenizeExcludeECMAScriptWhitespace(t *testing.T) {
	for _, r := range []rune{
		'\u0009', '\u000a', '\u000b', '\u000c', '\u000d', '\u0020',
		'\u00a0', '\u1680', '\u2000', '\u2001', '\u2002', '\u2003',
		'\u2004', '\u2005', '\u2006', '\u2007', '\u2008', '\u2009',
		'\u200a', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000', '\ufeff',
	} {
		input := "MIT," + string(r) + ",BSD"
		got, err := TokenizeExclude(jsvalue.NewValue(input))
		if err != nil || !reflect.DeepEqual(got, []string{"MIT", "", "BSD"}) {
			t.Errorf("U+%04X: %#v, %v", r, got, err)
		}
	}
	for _, c := range []struct {
		input string
		want  []string
	}{
		{"MIT,\u0085,BSD", []string{"MIT", "\u0085", "BSD"}},
		{"\u0085MIT\u0085", []string{"\u0085MIT\u0085"}},
		{`MIT\\,ISC`, []string{"MIT", ",ISC"}},
		{`MIT,,BSD`, []string{"MIT", "BSD"}},
	} {
		got, err := TokenizeExclude(jsvalue.NewValue(c.input))
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: %#v, %v; want %#v", c.input, got, err, c.want)
		}
	}
}
func TestTransformBSD(t *testing.T) {
	for _, c := range []struct{ in, want string }{{"BSD", "(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"}, {"BSD-3-Clause", "BSD-3-Clause"}, {"bsd", "bsd"}} {
		if got := TransformBSD(c.in); got != c.want {
			t.Fatal(got)
		}
	}
}
func TestClassifyExclusions(t *testing.T) {
	e := spdx.New(spdx.PinnedTables())
	got, err := ClassifyExclusions([]string{"MIT", "BSD", "Public Domain", "mit"}, e)
	if err != nil || !reflect.DeepEqual(got.Valid, []string{"MIT", TransformBSD("BSD")}) || !reflect.DeepEqual(got.Invalid, []string{"Public Domain", "mit"}) {
		t.Fatal(got, err)
	}
	_, err = ClassifyExclusions([]string{""}, e)
	if err == nil {
		t.Fatal("expected error")
	}
	got, err = ClassifyExclusions([]string{"Public Domain"}, e)
	if err != nil || got.Expression != "(  )" {
		t.Fatal(got, err)
	}
}
func TestCorrectionRegressionForClassification(t *testing.T) {
	e := spdx.New(spdx.PinnedTables())
	for _, c := range []struct {
		in, want string
		ok, bad  bool
	}{{"MTI", "MIT", true, false}, {"terms for CERN-OHL-P", "CERN-OHL-P-2.0", true, false}, {"terms for libselinux", "", false, false}, {"MIT +NO-FALSE-ATTRIBS", "MITNFA", true, false}, {"+", "", false, true}} {
		got, ok, err := e.Correct(c.in, true)
		if got != c.want || ok != c.ok || (err != nil) != c.bad {
			t.Fatalf("%q got %q %v %v", c.in, got, ok, err)
		}
	}
}
