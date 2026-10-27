package args

import (
	"bytes"
	"reflect"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestGrammar(t *testing.T) {
	tests := []struct {
		name   string
		tokens []string
		key    string
		want   model.Value
		remain []string
	}{
		{"unknown number", []string{"--blatzk=1000"}, "blatzk", model.Number(1000), nil},
		{"unknown adjacent", []string{"--blatzk", "1000"}, "blatzk", model.Bool(true), []string{"1000"}},
		{"unknown false", []string{"--blatzk=false"}, "blatzk", model.Bool(false), nil},
		{"unknown null", []string{"--blatzk=null"}, "blatzk", model.Null(), nil},
		{"boolean false", []string{"--json", "false", "--", "--csv"}, "json", model.Bool(false), []string{"--csv"}},
		{"abbreviation", []string{"--prod"}, "production", model.Bool(true), nil},
		{"ambiguous", []string{"--ex"}, "ex", model.Bool(true), nil},
		{"toggle", []string{"--no-no-json"}, "json", model.Bool(true), nil},
		{"negated explicit", []string{"--no-json=false"}, "json", model.Bool(true), nil},
		{"home", []string{"--out=~/a/../b"}, "out", model.String("/home/u/b"), nil},
		{"absolute", []string{"--files=/a/./b/../c"}, "files", model.String("/a/c"), nil},
		{"string missing", []string{"--start", "--json"}, "start", model.String(""), nil},
		{"case", []string{"--JSON"}, "JSON", model.Bool(true), nil},
		// No explicit j alias exists, but nopt resolves unique option prefixes
		// after stripping either one or multiple leading dashes.
		{"single dash abbreviation", []string{"-j"}, "json", model.Bool(true), nil},
		{"dash operand", []string{"-", "x"}, "missing", model.Undefined(), []string{"-", "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(Context{CWD: "/work", Home: "/home/u"})
			a := append([]string{"n", "t"}, tt.tokens...)
			copyA := append([]string(nil), a...)
			r, e := p.Raw(a)
			if e != nil {
				t.Fatal(e)
			}
			if !model.StrictEqual(r.Values.Get(tt.key), tt.want) {
				t.Fatalf("%s got %#v want %#v", tt.key, r.Values.Get(tt.key), tt.want)
			}
			if !reflect.DeepEqual(a, copyA) {
				t.Fatal("input mutated")
			}
			if len(r.Remain) != len(tt.remain) {
				t.Fatal(r.Remain)
			}
			for i := range tt.remain {
				if r.Remain[i] != tt.remain[i] {
					t.Fatal(r.Remain)
				}
			}
			book := r.Values.Get("argv").Object()
			if book == nil || len(book.Get("original").Array().Elements) != len(tt.tokens) {
				t.Fatal("bookkeeping")
			}
		})
	}
}

func TestSingleDashPrefixesAreNotAliases(t *testing.T) {
	p := New(Context{CWD: "/work"})
	for _, tt := range []struct {
		token, key string
		want       model.Value
	}{
		{"-j", "json", model.Bool(true)},
		{"-c", "c", model.Bool(true)}, // color/csv/custom* are ambiguous
		{"-s", "s", model.Bool(true)}, // start/summary are ambiguous
	} {
		t.Run(tt.token, func(t *testing.T) {
			r, err := p.Raw([]string{"n", "t", tt.token})
			if err != nil {
				t.Fatal(err)
			}
			if !model.StrictEqual(r.Values.Get(tt.key), tt.want) {
				t.Fatalf("%s did not resolve to %s", tt.token, tt.key)
			}
			if !reflect.DeepEqual(r.Cooked, []string{tt.token}) {
				t.Fatalf("prefix must retain cooked spelling: %v", r.Cooked)
			}
			if tt.key != tt.token[1:] {
				if _, present := r.Values.Lookup(tt.token[1:]); present {
					t.Fatal("prefix also inserted an unknown option")
				}
			}
		})
	}
	if got := p.Shorts(); len(got) != 2 || !reflect.DeepEqual(got["h"], []string{"--help"}) || !reflect.DeepEqual(got["v"], []string{"--version"}) {
		t.Fatalf("explicit aliases changed: %v", got)
	}
}

func TestRepeatsCookingWarnings(t *testing.T) {
	var warnings bytes.Buffer
	p := New(Context{CWD: "/work", Warnings: &warnings})
	r, e := p.Raw([]string{"n", "t", "-hv", "--out=a", "--out", "--", "--json"})
	if e != nil {
		t.Fatal(e)
	}
	if !r.Values.Get("help").Bool() || !r.Values.Get("version").Bool() || r.Values.Get("out").String() != "/work/a" {
		t.Fatal("last valid/aliases")
	}
	if warnings.Len() == 0 {
		t.Fatal("missing path warning")
	}
	want := []string{"--help", "--version", "--out", "a", "--out", "--", "--json"}
	if !reflect.DeepEqual(r.Cooked, want) {
		t.Fatal(r.Cooked)
	}
	r, e = p.Raw([]string{"n", "t", "--x=1", "--x=false", "--x=null", "--customFormat={}"})
	if e != nil {
		t.Fatal(e)
	}
	a := r.Values.Get("x").Array()
	if a == nil || len(a.Elements) != 3 || a.Elements[0].Number() != 1 || a.Elements[2].Kind() != model.NullKind {
		t.Fatal(a)
	}
	if _, ok := r.Values.Lookup("customFormat"); ok {
		t.Fatal("unsupported")
	}
	if !bytes.Contains(warnings.Bytes(), []byte("invalid")) {
		t.Fatal(warnings.String())
	}
}
