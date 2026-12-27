package license

import (
	"strings"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

func TestClassifyEvidence(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{"Apache License\n\nAutomatic detection.\n", "Apache*"}, {"Permission is hereby granted, free of charge, to any\n", "MIT*"}, {"The ISC License\n", "ISC*"}, {"MIT", "MIT"}, {"MIT OR ISC", "MIT OR ISC"}, {"MI\nT", "MIT*"}, {"unrecognized terms", ""}, {"GNU GENERAL PUBLIC LICENSE\nVersion 2, June 1991", "GPL-2.0*"}, {"Public Domain", "Public Domain"}} {
		if got := ClassifyEvidence(tc.in); got != tc.want {
			t.Errorf("%q got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestClassifyEvidenceRealistic(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{"MIT OR ISC", "MIT OR ISC"}, {"MIT", "MIT"}, {"BSD-3-Clause", "BSD-3-Clause"}, {"Apache-2.0", "Apache-2.0"}, {"Apache License\n\nAutomatic detection.\n", "Apache*"}, {"See license in MY-LICENSE.md", "Custom: MY-LICENSE.md"}, {"https://license.example/terms", "Custom: https://license.example/terms"}, {"Permission is hereby granted, free of charge, to any\n", "MIT*"}, {"unrecognized terms", ""}, {"ISC", "ISC"}, {"Public Domain", "Public Domain"}, {"unknown declaration", ""}, {"The ISC License\n", "ISC*"}} {
		if got := ClassifyEvidence(tc.in); got != tc.want {
			t.Errorf("%q: %q != %q", tc.in, got, tc.want)
		}
	}
}
func TestClassifier(t *testing.T) {
	c := NewClassifier(spdx.New(spdx.PinnedTables()))
	for _, tc := range []struct {
		in   string
		want any
	}{{"MIT OR ISC", "MIT OR ISC"}, {"MI\nT", "MIT*"}, {"MI\n\nT", nil}, {"The ISC License MIT", "ISC*"}, {"Apache License\n\nAutomatic detection.\n", "Apache*"}, {"See license in MY-LICENSE.md", "Custom: MY-LICENSE.md"}, {"https://license.example/terms", "Custom: https://license.example/terms"}, {"Permission is hereby granted, free of charge, to any\n", "MIT*"}, {"unrecognized terms", nil}, {"unknown declaration", nil}, {"The ISC License\n", "ISC*"}, {"Public Domain", "Public Domain"}} {
		v, err := c.Classify(jsvalue.NewValue(tc.in))
		if err != nil || v.Data != tc.want {
			t.Errorf("%q: %#v %v", tc.in, v, err)
		}
	}
	for _, s := range []string{"MIT", "LGPL-2.0", "Apache-2.0", "BSD-2-Clause", "(GPL-2.0+ WITH Bison-exception-2.2)", "LGPL-2.0 OR (ISC AND BSD-3-Clause+)", "Apache-2.0 OR ISC OR MIT", "ISC"} {
		v, err := c.Classify(jsvalue.NewValue(s))
		if err != nil || v.Data != s {
			t.Errorf("%q: %#v %v", s, v, err)
		}
	}
	if v, err := c.Classify(jsvalue.Undefined); err != nil || v.Data != "Undefined" {
		t.Fatal(v, err)
	}
	if _, err := c.Classify(jsvalue.NewValue(42)); err == nil || !strings.Contains(err.Error(), "TypeError") {
		t.Fatal(err)
	}
}
