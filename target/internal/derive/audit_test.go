package derive

import (
	"testing"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

func TestClassifierCompleteCC0AndBoundaryAudit(t *testing.T) {
	cc0 := "The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law. You can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission."
	for _, tt := range []struct{ in, want string }{
		{cc0, "CC0-1.0*"},
		{"prefix " + cc0 + " GNU GENERAL PUBLIC LICENSE Version 2,", "CC0-1.0*"},
		{"éMITé", "MIT*"},   // JS ASCII word boundary, not Unicode word class.
		{"M\nIT\n", "MIT*"}, // remove only the first LF.
		{"GNU GENERAL PUBLIC LICENSE Version 2 ", "GPL-2 *"}, // no trimming capture.
		{"SEE LICENSE IN A\rB\nC", "Custom: A"},
	} {
		v, err := classifier().Classify(model.String(tt.in))
		if err != nil || v.String() != tt.want {
			t.Errorf("%q: %q %v want %q", tt.in, v.String(), err, tt.want)
		}
	}
	for _, in := range []string{"XMITY", "Public\nd\nomain"} {
		v, err := classifier().Classify(model.String(in))
		if err != nil || v.Kind() != model.NullKind {
			t.Fatalf("%q: %v %v", in, v, err)
		}
	}
}

func TestSentinelWithRealSharedStyle(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		d := New(nil, nil, nil, style.New(style.Profile{Enabled: enabled, Level: 1}))
		r := model.NewObject()
		r.Set("private", model.String("yes"))
		r.Set("licenses", model.String("MIT"))
		if err := d.NormalizeRecord(r, model.Bool(true), model.Bool(true)); err != nil {
			t.Fatal(err)
		}
		want := "UNLICENSED"
		if enabled {
			want = "\x1b[1m\x1b[31mUNLICENSED\x1b[39m\x1b[22m"
		}
		if r.Get("licenses").String() != want {
			t.Fatalf("real styling %q", r.Get("licenses").String())
		}
	}
}
