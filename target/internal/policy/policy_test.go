package policy

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

func record(v model.Value) *model.Object { o := model.NewObject(); o.Set("licenses", v); return o }
func records(v ...model.Value) *model.Object {
	o := model.NewObject()
	for i, x := range v {
		o.Set(string(rune('a'+i))+"@1", model.ObjectValue(record(x)))
	}
	return o
}
func engine() *Selector { return New(spdxcompat.New(spdxcompat.BaselineData()), nil) }
func TestTokenize(t *testing.T) {
	s := engine()
	for _, tt := range []struct {
		in   string
		want []string
	}{
		{`MIT,ISC`, []string{"MIT", "ISC"}}, {`Custom\, License`, []string{"Custom, License"}}, {`[MIT]^ISC]`, []string{"MIT", "ISC"}}, {" \ufeffMIT\u00a0, ISC ", []string{"MIT", "ISC"}}, {`a\b`, []string{"a", "b"}}, {" ", []string{""}},
	} {
		p, err := s.PrepareExclude(model.String(tt.in))
		if err != nil || !reflect.DeepEqual(p.Tokens, tt.want) {
			t.Fatalf("%q => %v,%v want %v", tt.in, p, err, tt.want)
		}
	}
	for _, v := range []model.Value{model.String(","), model.String(`\][^,`), model.Bool(true)} {
		if _, err := s.PrepareExclude(v); err == nil {
			t.Fatal("missing tokenizer fault", v)
		}
	}
	for _, v := range []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.String("")} {
		p, err := s.PrepareExclude(v)
		if err != nil || p.Enabled {
			t.Fatal(p, err)
		}
	}
}
func TestUnknownAndRestrictions(t *testing.T) {
	s := engine()
	for _, tt := range []struct {
		v    model.Value
		want bool
	}{
		{model.String("MIT"), false}, {model.String("MIT*"), true}, {model.String("UNKNOWN"), true}, {model.ArrayValue(model.NewArray(model.String("MIT*"))), false}, {model.ArrayValue(model.NewArray(model.String("UNKNOWN"))), true}, {model.ArrayValue(model.NewArray(model.String("*"))), true},
	} {
		got, err := s.KeepUnknown(record(tt.v), model.Bool(true))
		if err != nil || got != tt.want {
			t.Fatal(tt, got, err)
		}
		if got, err := s.KeepUnknown(record(tt.v), model.Bool(false)); err != nil || !got {
			t.Fatal("disabled", err)
		}
	}
	if _, err := s.KeepUnknown(record(model.Number(1)), model.Bool(true)); err == nil {
		t.Fatal("missing indexOf failure")
	}
	in := records(model.String("MIT"), model.String("ISC"), model.String("MIT"))
	in.Get("a@1").Object().Set("opaque", model.ArrayValue(model.NewArray(model.Null())))
	got, err := s.ApplyRestrictions(in, PreparedExclude{}, PolicyOptions{Packages: model.String("a@1"), ExcludePackages: model.String("b@1")})
	if err != nil || !reflect.DeepEqual(got.Keys(), []string{"a@1", "c@1"}) {
		t.Fatal(got, err)
	}
	if !model.StrictEqual(got.Get("a@1"), in.Get("a@1")) {
		t.Fatal("copied record")
	}
	got, err = s.ApplyRestrictions(in, PreparedExclude{}, PolicyOptions{Packages: model.String(" a@1")})
	if err != nil || len(got.Keys()) != 0 {
		t.Fatal(got, err)
	}
	in.Get("a@1").Object().Set("private", model.String("false"))
	got, err = s.ApplyRestrictions(in, PreparedExclude{}, PolicyOptions{ExcludePrivatePackages: model.Bool(true)})
	if err != nil || !reflect.DeepEqual(got.Keys(), []string{"b@1", "c@1"}) {
		t.Fatal(got, err)
	}
}
func TestExclusion(t *testing.T) {
	for _, tt := range []struct {
		v          model.Value
		exclude    string
		keep, fail bool
	}{
		{model.String("MIT*"), "MIT", false, false}, {model.ArrayValue(model.NewArray(model.String("UNKNOWN"), model.String("MIT"))), "MIT", true, false}, {model.String("ISC"), "MIT", true, false}, {model.String("No idea what license"), "MIT", true, false}, {model.String("Custom, License"), `Custom\, License`, false, false}, {model.String("BSD"), "BSD", false, false}, {model.String("MIT"), "mit", false, true}, {model.String("UNKNOWN"), "mit", true, false}, {model.Null(), "MIT", true, false},
	} {
		t.Run(tt.exclude+tt.v.String(), func(t *testing.T) {
			s := engine()
			p, err := s.PrepareExclude(model.String(tt.exclude))
			if err != nil {
				t.Fatal(err)
			}
			in := records(tt.v)
			got, err := s.ApplyRestrictions(in, p, PolicyOptions{})
			if (err != nil) != tt.fail {
				t.Fatalf("error %v expected fail %v", err, tt.fail)
			}
			if err == nil && (len(got.Keys()) > 0) != tt.keep {
				t.Fatalf("keys %v", got.Keys())
			}
		})
	}
	// Even zero records partition; whitespace token throws correction, not callback.
	p, _ := engine().PrepareExclude(model.String(" "))
	if _, err := engine().ApplyRestrictions(model.NewObject(), p, PolicyOptions{}); err == nil {
		t.Fatal("empty partition skipped")
	}
}
func TestPoliciesAndPreflightBytes(t *testing.T) {
	for _, tt := range []struct {
		flag, text string
		v          model.Value
		want       string
	}{
		{"failOn", " ; MIT ; ", model.String("MIT"), "Found license defined by the --failOn flag: \"MIT\". Exiting.\n"},
		{"failOn", "MIT", model.ArrayValue(model.NewArray(model.String("MIT"))), ""},
		{"onlyAllow", "Apache-2.0;MIT", model.String("MIT OR ISC"), ""},
		{"onlyAllow", "Apache-2.0;MIT", model.ArrayValue(model.NewArray(model.String("MIT OR ISC"))), "Package \"a@1\" is licensed under \"MIT OR ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"},
		{"onlyAllow", " ; ; ", model.String("MIT"), ""},
	} {
		var b bytes.Buffer
		s := New(spdxcompat.New(spdxcompat.BaselineData()), diagnostic.New(diagnostic.Config{Environment: model.Environment{Stderr: &b}}))
		o := model.NewObject()
		o.Set(tt.flag, model.String(tt.text))
		p, err := s.PreparePolicies(o)
		if err != nil {
			t.Fatal(err)
		}
		err = s.Enforce(records(tt.v), p)
		if b.String() != tt.want {
			t.Fatalf("bytes %q want %q", b.String(), tt.want)
		}
		if tt.want != "" {
			var exit *model.PolicyExit
			if !errors.As(err, &exit) || exit.Code != 1 || !exit.Emitted {
				t.Fatal("exit", err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	var b bytes.Buffer
	s := New(nil, diagnostic.New(diagnostic.Config{Environment: model.Environment{Stderr: &b}}))
	o := model.NewObject()
	o.Set("failOn", model.String("MIT,ISC"))
	o.Set("onlyAllow", model.String("ISC"))
	if err := s.Preflight(o); err == nil {
		t.Fatal("missing conflict")
	}
	if b.String() != "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n" {
		t.Fatal(b.String())
	}
	p, err := s.PreparePolicies(o)
	if err != nil || !reflect.DeepEqual(p.FailOn, []string{"MIT,ISC"}) || len(p.OnlyAllow) != 0 {
		t.Fatal(p, err)
	}
	for _, flag := range []string{"failOn", "onlyAllow"} {
		o = model.NewObject()
		o.Set(flag, model.String("MIT,ISC"))
		b.Reset()
		if err := s.Preflight(o); err != nil {
			t.Fatal(err)
		}
		want := "Warning: As of v17 the --" + flag + " argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"
		if b.String() != want {
			t.Fatal(b.String())
		}
	}
}
func FuzzExcludeTokenizer(f *testing.F) {
	for _, s := range []string{"MIT,ISC", `Custom\, License`, ",", "[a]^b"} {
		f.Add(s)
	}
	s := engine()
	f.Fuzz(func(t *testing.T, in string) {
		p, err := s.PrepareExclude(model.String(in))
		if err == nil && p.Enabled && len(p.Tokens) == 0 {
			t.Fatal("enabled without match")
		}
	})
}
