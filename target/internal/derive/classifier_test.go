package derive

import (
	"encoding/json"
	"os"
	"testing"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

func classifier() *Classifier { return NewClassifier(spdxcompat.New(spdxcompat.BaselineData())) }
func TestRecordedClassifierValues(t *testing.T) {
	b, err := os.ReadFile("../../../specs/fixtures/recorded/classifier-values.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			InputKind, Input string
			Expected         *string
		}
	}
	if err = json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, r := range fixture.Cases {
		in := model.String(r.Input)
		if r.InputKind == "undefined" {
			in = model.Undefined()
		}
		got, err := classifier().Classify(in)
		if err != nil {
			t.Fatal(err)
		}
		want := model.Null()
		if r.Expected != nil {
			want = model.String(*r.Expected)
		}
		if !model.StrictEqual(got, want) {
			t.Errorf("%q: %v %q want %v", r.Input, got.Kind(), got.String(), r.Expected)
		}
	}
}
func TestClassifierRules(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"The ISC License MIT", "ISC*"}, {"Permission is hereby granted, free of charge, to any", "MIT*"},
		{"Redistribution and use in source and binary forms, with or without", "BSD*"},
		{"Redistribution and use of this software in source and binary forms, with or without", "BSD-Source-Code*"},
		{"DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE", "WTFPL*"}, {"(ISC hi)", "ISC*"}, {"(MIT hi)", "MIT*"}, {"(BSD hi)", "BSD*"}, {"(WTFPL hi)", "WTFPL*"}, {"Apache License", "Apache*"},
		{"GNU GENERAL PUBLIC LICENSE\u00a0Version X,", "GPL-X.0*"}, {"LESSER GENERAL PUBLIC LICENSE Version 2.1,", "LGPL-2.1*"}, {"LIBRARY GENERAL PUBLIC LICENSE Version Z,", "LGPL-Z.0*"}, {"Public domain", "Public Domain"}, {"SEE LICENSE IN abc https://example.org/a?b", "Custom: https://example.org/a"}, {"See license in a\nb", "Custom: ab"},
		{"MIT OR (ISC AND BSD-3-Clause+)", "MIT OR (ISC AND BSD-3-Clause+)"},
		{"GNU GENERAL PUBLIC LICENSE Version 😀,", "GPL-😀*"},
	} {
		got, err := classifier().Classify(model.String(tt.in))
		if err != nil || got.String() != tt.want {
			t.Errorf("%q: %q %v want %q", tt.in, got.String(), err, tt.want)
		}
	}
	for _, v := range []model.Value{model.Undefined(), model.Null(), model.Bool(false), model.Number(0), model.String("")} {
		got, err := classifier().Classify(v)
		if err != nil || got.String() != "Undefined" {
			t.Fatalf("falsy: %v %v", got, err)
		}
	}
	for _, s := range []string{"Apache 2", "unrecognized", "apache license", "mit", "Public\nd\nomain"} {
		v, err := classifier().Classify(model.String(s))
		if err != nil || v.Kind() != model.NullKind {
			t.Errorf("%q: %v %q %v", s, v.Kind(), v.String(), err)
		}
	}
	if _, err := classifier().Classify(model.Number(17)); err == nil {
		t.Fatal("nonstring accepted")
	}
}
