package args

import (
	"bytes"
	"errors"
	"io"
	"math"
	"reflect"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestEveryBooleanExplicitLiterals(t *testing.T) {
	p := New(Context{CWD: "/work"})
	for _, s := range p.Known() {
		if s.Type != BooleanType {
			continue
		}
		for _, lit := range []string{"true", "false"} {
			for _, equals := range []bool{false, true} {
				tokens := []string{"n", "t", "--" + s.Name, lit}
				if equals {
					tokens = []string{"n", "t", "--" + s.Name + "=" + lit}
				}
				r, e := p.Raw(tokens)
				if e != nil || !model.StrictEqual(r.Values.Get(s.Name), model.Bool(lit == "true")) {
					t.Fatalf("%v: %v", tokens, e)
				}
			}
		}
	}
}

func TestPathsAndMalformedValues(t *testing.T) {
	for _, key := range []string{"out", "customPath", "files"} {
		for _, tt := range []struct{ input, want string }{{"a/../b", "/work/b"}, {"/a//b/../c", "/a/c"}, {"~/x", "/u/x"}, {"", "/work"}, {"../up", "/up"}} {
			p := New(Context{CWD: "/work", Home: "/u"})
			r, e := p.Raw([]string{"n", "t", "--" + key + "=" + tt.input})
			if e != nil || r.Values.Get(key).String() != tt.want {
				t.Fatal(key, tt, r.Values.Get(key), e)
			}
		}
		var warnings bytes.Buffer
		p := New(Context{CWD: "/work", Warnings: &warnings})
		r, e := p.Raw([]string{"n", "t", "--" + key})
		if e != nil {
			t.Fatal(e)
		}
		if _, ok := r.Values.Lookup(key); ok || warnings.Len() == 0 {
			t.Fatal("missing path should warn/drop", key)
		}
	}
	p := New(Context{CWD: "/work"})
	r, e := p.Raw([]string{"n", "t", "--start", "--json", "--packages=a; b ", "--start=last"})
	if e != nil || r.Values.Get("start").String() != "last" || r.Values.Get("packages").String() != "a; b " || !r.Values.Get("json").Bool() {
		t.Fatal(r, e)
	}
}

func TestUnknownNumberGrammar(t *testing.T) {
	for _, tt := range []struct {
		s    string
		want model.Value
	}{{"1000", model.Number(1000)}, {"0x10000000000000000", model.Number(18446744073709551616)}, {"0b11", model.Number(3)}, {"0o10", model.Number(8)}, {"1e3", model.Number(1000)}, {"", model.Number(0)}, {"Infinity", model.Number(math.Inf(1))}, {"NaN", model.String("NaN")}, {"inf", model.String("inf")}, {"infinity", model.String("infinity")}, {"1_0", model.String("1_0")}, {"0x-1", model.String("0x-1")}, {" true ", model.Bool(true)}} {
		r, e := New(Context{}).Raw([]string{"n", "t", "--x=" + tt.s})
		if e != nil || !model.StrictEqual(r.Values.Get("x"), tt.want) {
			t.Fatalf("%q: %#v %v", tt.s, r.Values.Get("x"), e)
		}
	}
	r, e := New(Context{}).Raw([]string{"n", "t", "--x", "false", "--x", "true"})
	if e != nil || !reflect.DeepEqual(r.Remain, []string{"false", "true"}) {
		t.Fatal(r.Remain, e)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestWarningIOError(t *testing.T) {
	_, e := New(Context{Warnings: brokenWriter{}}).Raw([]string{"n", "t", "--customFormat={}"})
	if !errors.Is(e, io.ErrClosedPipe) {
		t.Fatal(e)
	}
}

func TestIsolationAndCookedExactHas(t *testing.T) {
	p := New(Context{CWD: "/a", Argv: []string{"n", "t", "--prod", "-hv", "--json=false", "---", "--csv"}})
	r, e := p.Raw(nil)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(r.Cooked, []string{"--prod", "--help", "--version", "--json", "false", "--", "--csv"}) {
		t.Fatal(r.Cooked)
	}
	// Has searches every cooked token, including post-terminator tokens; it is not
	// parsed-option presence, and nopt does not expand cooked abbreviations.
	for _, tt := range []struct {
		name string
		want bool
	}{{"production", false}, {"prod", true}, {"help", true}, {"json", true}, {"csv", true}} {
		v, e := p.Has(tt.name)
		if e != nil || v != tt.want {
			t.Fatal(tt, v, e)
		}
	}
	r.Original[0] = "bad"
	r.Cooked[0] = "bad"
	r.Values.Get("argv").Object().Get("original").Array().Elements[0] = model.String("bad")
	again, e := p.Raw(nil)
	if e != nil || again.Original[0] != "--prod" {
		t.Fatal("leaked tokens", e)
	}
	other, e := New(Context{CWD: "/b"}).Parse([]string{})
	if e != nil || other.Values.Get("start").String() != "/b" {
		t.Fatal("cross context", e)
	}
}
