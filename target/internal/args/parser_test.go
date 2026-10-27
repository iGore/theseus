package args

import (
	"math"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestParserBoundaries(t *testing.T) {
	current := []string{"n", "t", "--no-color", "--direct"}
	p := New(Context{CWD: "/work", Argv: current, ColorSupport: model.Bool(true)})
	current[2] = "--json"
	r, e := p.Raw(nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := r.Values.Lookup("start"); ok {
		t.Fatal("raw default")
	}
	if !model.StrictEqual(r.Values.Get("color"), model.Bool(false)) {
		t.Fatal("current not copied")
	}
	a, e := p.Parse(nil)
	if e != nil {
		t.Fatal(e)
	}
	if a.Values.Get("direct").Number() != 0 {
		t.Fatal("default twice")
	}
	if _, ok := a.Values.Lookup("argv"); ok {
		t.Fatal("not clean")
	}
	empty, e := p.Parse([]string{})
	if e != nil {
		t.Fatal(e)
	}
	if !empty.Values.Get("color").Bool() || !math.IsInf(empty.Values.Get("direct").Number(), 1) {
		t.Fatal("empty current fallback")
	}
	if yes, e := p.Has("color"); e != nil || !yes {
		t.Fatal(yes, e)
	}
	if yes, e := p.Has("json"); e != nil || yes {
		t.Fatal(yes, e)
	}
	p = New(Context{CWD: "/work", Argv: []string{"n", "t", "--colorful"}})
	if yes, e := p.Has("color"); e != nil || yes {
		t.Fatal(yes, e)
	}
	o, e := p.Parse([]string{"n", "t", "--json", "--markdown", "--csv", "--production", "--development", "--extra=42"})
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"json", "markdown", "csv", "production", "development"} {
		if !o.Values.Get(k).Bool() {
			t.Fatal(k)
		}
	}
	if o.Values.Get("color").Bool() || o.Values.Get("extra").Number() != 42 {
		t.Fatal("override/unknown")
	}
}
