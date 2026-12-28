package spdx

import (
	"reflect"
	"testing"
)

func TestCorrectionTables(t *testing.T) {
	tables := CorrectionTables()
	if len(tables.Generated) != 93 {
		t.Fatalf("generated %d", len(tables.Generated))
	}
	for _, p := range tables.Generated {
		if p[0] == "APL" {
			t.Fatal("APL must be excluded")
		}
	}
}
func TestCorrectionTransforms(t *testing.T) {
	got := CorrectionTransforms("Apache")
	if len(got) != 27 || got[0] != "APACHE" {
		t.Fatal(got)
	}
	for _, v := range got {
		if v == "Apache-2.0" {
			t.Fatal("fallback is not a standalone transform")
		}
	}
	p := CorrectionTransforms("Apache 2.0")
	if p[6] != "Apache-2.0" {
		t.Fatal(p)
	}
}
func TestCorrectionTransformsMITOrder(t *testing.T) {
	want := make([]string, 0, 27)
	for i := 0; i < 13; i++ {
		want = append(want, "MIT")
	}
	want = append(want, "MIT-only", "MITonly")
	for i := 0; i < 8; i++ {
		want = append(want, "MIT")
	}
	want = append(want, "CC-MIT", "CC-MIT-4.0", "MIT", "CC-MIT-4.0")
	if got := CorrectionTransforms("MIT"); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
func TestEachCorrectionTransform(t *testing.T) {
	tests := []struct{ in, out string }{
		{"mit", "MIT"}, {" MIT ", "MIT"}, {"M.I.T.", "MIT"}, {"Apache- 2.0", "Apache-2.0"}, {"CC BY 4.0", "CC-BY-4.0"}, {"LGPLv2.1", "LGPL-2.1"}, {"Apache 2.0", "Apache-2.0"}, {"GPL 2", "GPL-2.0"}, {"Apache Version 2.0", "Apache-2.0"}, {"Apache Version 2", "Apache-2.0"}, {"zlib", "Zlib"}, {"MPL/2.0", "MPL-2.0"}, {"Apache V2", "Apache-2.0"}, {"GPL-3.0", "GPL-3.0-or-later"}, {"GPL-2.0-", "GPL-2.0-only"}, {"GPL2", "GPL-2.0"}, {"BSD 3", "BSD-3-Clause"}, {"BSD clause 3", "BSD-3-Clause"}, {"New BSD License", "BSD-3-Clause"}, {"Simplified BSD License", "BSD-2-Clause"}, {"Free BSD License", "BSD-2-Clause-FreeBSD"}, {"Clear BSD License", "BSD-3-Clause-Clear"}, {"Old BSD License", "BSD-4-Clause"}, {"BY-NC-4.0", "CC-BY-NC-4.0"}, {"BY-NC", "CC-BY-NC-4.0"}, {"Attribution-NonCommercial 4.0 International", "BY-NC-4.0"}, {"Attribution-NonCommercial", "CC-BY-NC-4.0"}}
	for i, tc := range tests {
		if got := CorrectionTransforms(tc.in)[i]; got != tc.out {
			t.Errorf("transform %d: %q got %q want %q", i, tc.in, got, tc.out)
		}
	}
}
