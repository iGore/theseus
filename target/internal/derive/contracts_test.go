package derive

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

type styleSpy struct {
	calls   []string
	enabled bool
}

func (s *styleSpy) BoldRed(v string) string {
	s.calls = append(s.calls, v)
	if s.enabled {
		return "<red>" + v + "</red>"
	}
	return v
}
func TestSentinelStyleGating(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		for _, color := range []bool{false, true} {
			s := &styleSpy{enabled: enabled}
			d := New(nil, nil, nil, s)
			r := object(t, `{"licenses":"MIT","private":"yes"}`)
			if e := d.NormalizeRecord(r, model.Bool(true), model.Bool(color)); e != nil {
				t.Fatal(e)
			}
			want := "UNLICENSED"
			if enabled && color {
				want = "<red>UNLICENSED</red>"
			}
			assertValue(t, r.Get("licenses"), model.String(want))
			if len(s.calls) != 0 && !color || color && !reflect.DeepEqual(s.calls, []string{"UNLICENSED"}) {
				t.Fatal(s.calls)
			}
		}
	}
}

type failingParser struct{ err error }

func (f failingParser) Parse(string) (*spdxcompat.Expr, error) { return nil, f.err }
func TestClassifierCatchesOnlyValidation(t *testing.T) {
	io := &model.Fault{Kind: "IO", Stage: "spdx", Operation: "parse", Message: "not validation"}
	if _, err := NewClassifier(failingParser{io}).Classify(model.String("MIT")); !errors.Is(err, io) {
		t.Fatal(err)
	}
	for _, v := range []model.Value{model.Bool(true), model.ArrayValue(model.NewArray()), model.ObjectValue(model.NewObject()), model.ErrorValue("oops"), model.FunctionValue(model.NewFunction("f", "f()"))} {
		_, e := classifier().Classify(v)
		var f *model.Fault
		if !errors.As(e, &f) || f.Kind != "Type" {
			t.Fatal("missing typed failure", v.Kind(), e)
		}
	}
	v, err := classifier().Classify(model.StringValue(model.JSStringFromUnits(append(model.NewJSString("GNU GENERAL PUBLIC LICENSE Version ").Units(), 0xd800, ','))))
	if err != nil {
		t.Fatal(err)
	}
	want := append(model.NewJSString("GPL-").Units(), 0xd800)
	want = append(want, model.NewJSString(".0*").Units()...)
	assertValue(t, v, model.StringValue(model.JSStringFromUnits(want)))
}

func TestProjectionTypedOrderAndLiteralPathOverwrite(t *testing.T) {
	d := New(testFS{}, classifier(), customformat.Projector{}, plainStyle{})
	n := object(t, `{"path":"/absent-path-F004","license":"MIT","readme":"present","truthy":17,"falsy":false}`)
	n.Set("path", model.String(t.TempDir()))
	format := object(t, `{"10":"ten","2":"two","licenses":false,"path":"fake","truthy":"no-op","falsy":[17,null],"publisher":null}`)
	r, e := d.DeriveObject(context.Background(), n, Options{Unknown: model.Bool(true), CustomFormat: model.ObjectValue(format)})
	if e != nil {
		t.Fatal(e)
	}
	if want := []string{"2", "10", "licenses", "dependencyPath", "path", "falsy", "publisher"}; !reflect.DeepEqual(r.Keys(), want) {
		t.Fatal(r.Keys())
	}
	assertValue(t, r.Get("path"), n.Get("path"))
	assertValue(t, r.Get("falsy"), format.Get("falsy"))
	if !model.StrictEqual(r.Get("falsy"), format.Get("falsy")) {
		t.Fatal("lost default identity")
	}
	if _, ok := r.Lookup("truthy"); ok {
		t.Fatal("truthy nonstring projected")
	}
	// Inherited property and strict-false access use the real model/projector.
	n = object(t, `{"license":"MIT","readme":"present"}`)
	format = object(t, `{"constructor":"default","toString":"default"}`)
	r, e = d.DeriveObject(context.Background(), n, Options{CustomFormat: model.ObjectValue(format)})
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := r.Lookup("constructor"); ok {
		t.Fatal("inherited function was stringified")
	}
	// Error-as-value config is truthy, not a terminal error or empty-object cast.
	f := model.ErrorValueFromFault(&model.Fault{Kind: "IO", Operation: "readFile", Path: "config", Message: "bad"})
	f.Error().Properties.Set("publisher", model.String("fallback"))
	r, e = d.DeriveObject(context.Background(), n, Options{CustomFormat: f})
	if e != nil {
		t.Fatal(e)
	}
	assertValue(t, r.Get("publisher"), model.String("fallback"))
}

func TestMetadataBranchesAndUnsupportedLicenses(t *testing.T) {
	d := New(testFS{}, classifier(), customformat.Projector{}, plainStyle{})
	for _, tt := range []struct{ node, format, want string }{
		{`{"license":"MIT"}`, `{}`, `{"licenses":"MIT"}`},
		{`{"license":17,"readme":"The ISC License"}`, `{}`, `{"licenses":"UNKNOWN"}`},
		{`{"license":{"type":"MIT","name":"ISC"}}`, `{}`, `{"licenses":"MIT"}`},
		{`{"license":{"type":false,"name":"ISC"}}`, `{}`, `{"licenses":"ISC"}`},
		{`{"license":{"type":false},"licenses":"MIT"}`, `{}`, `{"licenses":"UNKNOWN"}`},
		{`{"license":false,"licenses":"MIT"}`, `{}`, `{"licenses":"MIT"}`},
		{`{"license":"MIT","url":{},"author":{"name":"A","email":"e","url":"u"},"repository":{"url":"git+https://github.com/a.git"}}`, `{"url":false,"publisher":false,"repository":false}`, `{"licenses":"MIT","email":"e"}`},
		{`{"license":"MIT","repository":{"url":"git@github.com:a/b.git"}}`, `{}`, `{"licenses":"MIT","repository":"https://github.com/a/b"}`},
		{`{"license":"MIT","repository":{"url":"git://other/a.git?b"}}`, `{}`, `{"licenses":"MIT","repository":"git://other/a.git?b"}`},
	} {
		r, e := d.DeriveObject(context.Background(), object(t, tt.node), Options{CustomFormat: model.ObjectValue(object(t, tt.format))})
		if e != nil {
			t.Fatal(e)
		}
		assertValue(t, model.ObjectValue(r), model.ObjectValue(object(t, tt.want)))
	}
	r, e := d.DeriveObject(context.Background(), object(t, `{"license":"MIT","url":{}}`), Options{})
	if e != nil {
		t.Fatal(e)
	}
	if v, ok := r.Lookup("url"); !ok || v.Kind() != model.UndefinedKind {
		t.Fatal("missing present Undefined url")
	}
}
