package spdxcompat

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"theseus.local/licensechecker/model"
)

func TestCorrectionProfile(t *testing.T) {
	e := New(BaselineData())
	for _, tt := range [][2]string{
		{"nonsense MTI text", "MIT"}, {"APGL 3", "AGPL-3.0-or-later"},
		{"mit", "MIT"}, {"Apache 2", "Apache-2.0"}, {"No idea what license", ""}, {"GPL-2.0", "GPL-2.0-only"},
		{"M.I.T.", "MIT"}, {"Apache- 2.0", "Apache-2.0"}, {"CC BY 4.0", "CC-BY-4.0"}, {"LGPLv2.1", "LGPL-2.1-only"}, {"Apache Version 2.0", "Apache-2.0"}, {"Apache Version 2", "Apache-2.0"}, {"MPL/2.0", "MPL-2.0"}, {"GPL2", "GPL-2.0-only"}, {"BSD 3", "BSD-3-Clause"}, {"BSD clause 3", "BSD-3-Clause"}, {"BY-NC-4.0", "CC-BY-NC-4.0"}, {"BY-NC", "CC-BY-NC-4.0"}, {"Attribution-NonCommercial", "CC-BY-NC-4.0"}, {"MTI", "MIT"}, {"ISD", "ISC"}, {"GNU/GPL", "GPL-3.0-or-later"}, {"MIT+", "MIT"}, {" GPL-3.0 ", "GPL-3.0-or-later"},
	} {
		t.Run(tt[0], func(t *testing.T) {
			v, err := e.Correct(model.String(tt[0]))
			if err != nil || v.String() != tt[1] {
				t.Fatalf("%s => %v %v want %s", tt[0], v, err, tt[1])
			}
			if tt[1] == "" && v.Kind() != model.NullKind {
				t.Fatal("not null")
			}
		})
	}
	for _, v := range []model.Value{model.Null(), model.Bool(true), model.String("\ufeff \t"), model.String("+"), model.String(" +")} {
		if _, err := e.Correct(v); err == nil {
			t.Fatal("missing argument rejection")
		}
	}
	if len(transformations("Apache 2")) != 22 || len(transpositions()) != 24 || len(fixedLastResorts()) != 27 {
		t.Fatal("incomplete correction inventory")
	}
	// Every active identifier must pass parser and correction (including upgrades).
	for _, id := range BaselineData().Licenses {
		v, err := e.Correct(model.String(id))
		if err != nil || v.String() != upgradeGPL(id) {
			t.Fatalf("active %s => %s %v", id, v.String(), err)
		}
	}
	for _, p := range fixedLastResorts() {
		if p[0] != strings.ToUpper(p[0]) {
			continue
		}
		v, err := e.Correct(model.String("nonsense " + p[0] + " text"))
		if err != nil || v.Kind() != model.StringKind {
			t.Fatalf("last resort %v: %v", p, err)
		}
	}
}

func TestOrderedCorrectionInventory(t *testing.T) {
	for _, tt := range []struct {
		v    any
		hash string
	}{
		{transpositions(), "9b791cda5137139245049127ace848c84c2f1c84fd0e6a42e123525b4534ffe2"},
		{fixedLastResorts(), "94605b19cd8449774913ccfa952e8a6e78a8d1d59ce4ed56da5a9bee41848b04"},
		{oneVersionFamilies(), "83de00e54f99e21ca5292462a4be2728cd429d2968f4e694cd1c01fb311695e1"},
	} {
		b, err := json.Marshal(tt.v)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != tt.hash {
			t.Fatalf("rule inventory hash %s", got)
		}
	}
	// Each transformation independently tested in source order, including those
	// shadowed by earlier transforms or the initial trim in normal correction.
	for i, tt := range [][2]string{
		{"mit", "MIT"}, {" MIT ", "MIT"}, {"M.I.T.", "MIT"}, {"Apache- 2.0", "Apache-2.0"}, {"CC BY 4.0", "CC-BY-4.0"}, {"LGPLv2.1", "LGPL-2.1"},
		{"Apache 2.0", "Apache-2.0"}, {"GPL 2", "GPL-2.0"}, {"Apache Version 2.0", "Apache-2.0"}, {"Apache Version 2", "Apache-2.0"}, {"zlib", "Zlib"}, {"MPL/2.0", "MPL-2.0"},
		{"GPL V2", "GPL-2.0"}, {"GPL-3.0", "GPL-3.0-or-later"}, {"GPL-2.0-", "GPL-2.0-only"}, {"GPL2", "GPL-2.0"}, {"BSD 3", "BSD-3-Clause"}, {"BSD clause 3", "BSD-3-Clause"},
		{"BY-NC-4.0", "CC-BY-NC-4.0"}, {"BY-NC", "CC-BY-NC-4.0"}, {"Attribution-NonCommercial 4.0 International", "BY-NC-4.0"}, {"Attribution-NonCommercial", "CC-BY-NC-4.0"},
	} {
		if got := transformations(tt[0])[i]; got != tt[1] {
			t.Fatalf("transform %d: %q != %q", i, got, tt[1])
		}
	}
	// The sole-version family inventory is derived from all active IDs, never a
	// hand-picked common-license list. Every eligible family is reachable by the
	// case-sensitive uppercase substring check, except documented earlier hits.
	e := New(BaselineData())
	for _, id := range []string{"EUPL-1.1", "ECL-2.0", "IPL-1.0", "QPL-1.0", "ZPL-2.0"} {
		v, err := e.Correct(model.String(id))
		if err != nil || v.String() != id {
			t.Fatal("uncommon ID", id, v, err)
		}
	}
	if got := upgradeGPL("LGPL-1.0"); got != "LGPL-1.0-only" {
		t.Fatal(got)
	}
	if legacyEnds("GPL-3.0-or-later", "-or-later") {
		t.Fatal("legacy suffix predicate repaired")
	}
}

func TestCompleteRangeInventory(t *testing.T) {
	b, err := json.Marshal(rangeGroups())
	if err != nil {
		t.Fatal(err)
	}
	// Independently computed from retrieved ranges 2.0.0 after wrapping scalar
	// ranks in singleton arrays, not from target output.
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != "1faa506e3823b5065c8d66aed03faae8897b6d938a11513a00c354e741411070" {
		t.Fatalf("range content hash %s", got)
	}
	e := New(BaselineData())
	for _, g := range rangeGroups() {
		for i, a := range g {
			for j, b := range g {
				for _, x := range a {
					for _, y := range b {
						for _, r := range []string{"lt", "gt", "eq"} {
							want := r == "lt" && i < j || r == "gt" && i > j || r == "eq" && i == j
							got, err := e.Compare(x, y, r)
							if err != nil || got != want {
								t.Fatalf("%s %s %s = %v,%v", x, r, y, got, err)
							}
						}
					}
				}
			}
		}
	}
	for _, tt := range [][2]string{{"MIT", "MIT"}, {"MIT", "Apache-2.0"}, {"MPL-2.0", "MPL-2.0-no-copyleft-exception"}} {
		got, err := e.Compare(tt[0], tt[1], "eq")
		if err != nil || got {
			t.Fatal("unrelated equality", tt, got, err)
		}
	}
	if _, err := e.Compare("MIT AND ISC", "MIT", "eq"); err == nil {
		t.Fatal("compound accepted")
	}
}

func TestSatisfactionProfile(t *testing.T) {
	e := New(BaselineData())
	for _, tt := range []struct {
		a, b string
		want bool
	}{
		{"MIT", "MIT", true}, {"MIT", "(ISC OR MIT)", true}, {"GPL-3.0", "(ISC OR MIT)", false}, {"GPL-3.0", "GPL-2.0+", true}, {"GPL-1.0+", "GPL-2.0+", true}, {"GPL-1.0", "GPL-2.0+", false}, {"GPL-2.0", "GPL-2.0+ WITH Bison-exception-2.2", false}, {"GPL-3.0 WITH Bison-exception-2.2", "GPL-2.0+ WITH Bison-exception-2.2", true}, {"(MIT AND GPL-2.0)", "(ISC OR GPL-2.0)", false},
		{"MIT OR ISC", "MIT", true}, {"MIT", "MIT AND ISC", false}, {"MIT", "ISC OR MIT AND Apache-2.0", false}, {"GPL-2.0+", "GPL-3.0", true}, {"GPL-3.0+", "GPL-2.0", false}, {"MIT+", "ISC+", false}, {"MIT+", "MIT+", true}, {"LicenseRef-A", "LicenseRef-A", true}, {"DocumentRef-A:LicenseRef-B", "DocumentRef-A:LicenseRef-B", true}, {"GPL-3.0-or-later", "GPL-3.0", false},
	} {
		got, err := e.Satisfies(tt.a, tt.b)
		if err != nil || got != tt.want {
			t.Errorf("%s vs %s => %v,%v want %v", tt.a, tt.b, got, err, tt.want)
		}
	}
	for _, bad := range []string{"(  )", "Apache 2", "", "MIT WITH nonsense"} {
		if _, err := e.Satisfies("MIT", bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, g := range rangeGroups() {
		a, b := g[0][0], g[len(g)-1][0]
		got, err := e.Satisfies(a+"+", b+"+")
		if err != nil || !got {
			t.Fatal("range family", a, b, got, err)
		}
	}
}

func FuzzPolicySPDX(f *testing.F) {
	for _, s := range []string{"MIT", "GPL-2.0+", "Apache 2", "(MIT OR ISC)"} {
		f.Add(s)
	}
	e := New(BaselineData())
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 200 {
			return
		}
		_, _ = e.Correct(model.String(s))
		_, _ = e.Satisfies(s, "MIT")
	})
}
