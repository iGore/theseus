package license

import (
	"strings"
	"testing"
)

func TestMatchTextRuleCC0JSDot(t *testing.T) {
	input := "The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n"
	for _, tc := range []struct {
		name, input, want string
	}{
		{"original", input, "CC0-1.0*"},
		{"carriage return", strings.Replace(input, "allowed by law.", "allowed by law\r", 1), "Public Domain"},
		{"emoji", strings.Replace(input, "allowed by law.", "allowed by law😀", 1), "Public Domain"},
		{"line separator", strings.Replace(input, "allowed by law.", "allowed by law\u2028", 1), "Public Domain"},
		{"bmp wildcard", strings.Replace(input, "allowed by law.", "allowed by law!", 1), "CC0-1.0*"},
		{"terminal emoji", strings.Replace(input, "permission.", "permission😀", 1), "CC0-1.0*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MatchTextRule(tc.input)
			if !ok || got != tc.want {
				t.Fatalf("got %q, %v; want %q, true", got, ok, tc.want)
			}
		})
	}
}

func TestMatchTextRuleJSCaseFold(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		ok          bool
	}{
		{"SEE LICENſE IN file", "", false},
		{"SEE LICENSE IN file", "Custom: file", true},
		{"GNU GENERAL PUBLIC LICENſE Version 1,", "", false},
		{"gnu general public license version 1,", "GPL-1.0*", true},
	} {
		got, ok := MatchTextRule(tc.input)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%q: got %q, %v; want %q, %v", tc.input, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRemoveFirstLF(t *testing.T) {
	for _, c := range []struct{ in, out string }{{"MI\nT", "MIT"}, {"MI\n\nT", "MI\nT"}, {"MIT", "MIT"}} {
		if s := RemoveFirstLF(c.in); s != c.out {
			t.Errorf("%q: %q", c.in, s)
		}
	}
}
func TestFormatVersion(t *testing.T) {
	for _, c := range []struct{ p, v, w string }{{"GPL-", "1", "GPL-1.0*"}, {"LGPL-", "2.1", "LGPL-2.1*"}, {"GPL-", "1 ", "GPL-1 *"}, {"GPL-", "😀", "GPL-😀*"}} {
		if s := FormatVersion(c.p, c.v); s != c.w {
			t.Errorf("%q", s)
		}
	}
}
func TestMatchTextRule(t *testing.T) {
	cases := []struct{ in, out string }{
		{"asdf\nasdf\nasdf\nPermission is hereby granted, free of charge, to any", "MIT*"}, {"asdf\nasdf\nMIT\nasdf\n", "MIT*"},
		{"GNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989", "GPL-1.0*"}, {"GNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991", "GPL-2.0*"}, {"GNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007", "GPL-3.0*"},
		{"GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, June 1991", "LGPL-2.0*"}, {"GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, February 1999", "LGPL-2.1*"}, {"GNU LESSER GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007", "LGPL-3.0*"},
		{"asdf\nRedistribution and use in source and binary forms, with or without\nasdf\n", "BSD*"}, {"asdf\nRedistribution and use of this software in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nasdf\n", "BSD-Source-Code*"}, {"asdf\nasdf\nBSD\nasdf\n", "BSD*"}, {"asdf\nasdf\nApache License\nasdf\n", "Apache*"}, {"DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE", "WTFPL*"}, {"asdf\nasdf\nWTFPL\nasdf\n", "WTFPL*"}, {"asdfasdf\nThe ISC License\nasdfasdf", "ISC*"}, {"asdf\nasdf\nISC\nasdf\n", "ISC*"},
		{"The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n", "CC0-1.0*"},
		{"Public Domain", "Public Domain"}, {"public domain", "Public Domain"}, {"Public domain", "Public Domain"}, {"http://example.com/foo", "Custom: http://example.com/foo"}, {"See license at http://example.com/foo", "Custom: http://example.com/foo"}, {"https://example.com/foo", "Custom: https://example.com/foo"}, {"See license in LICENSE.md", "Custom: LICENSE.md"}, {"SEE LICENSE IN LICENSE.md", "Custom: LICENSE.md"}, {"The ISC License MIT", "ISC*"}, {"SEE LICENSE IN file http://example.com/a", "Custom: http://example.com/a"}, {"SEE LICENSE IN file", "Custom: file"},
	}
	for _, c := range cases {
		got, ok := MatchTextRule(RemoveFirstLF(c.in))
		if !ok || got != c.out {
			t.Errorf("%q got %q %v want %q", c.in, got, ok, c.out)
		}
	}
	for _, c := range []struct{ in, not string }{{"prefixMIT\n", "MIT*"}, {"preGNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989", "GPL-1.0*"}, {"preGNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991", "GPL-2.0*"}, {"preGNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007", "GPL-3.0*"}, {"prefixBSD\n", "BSD*"}, {"prefixApache License\n", "Apache*"}, {"prefixWTFPL\n", "WTFPL*"}, {"prefixISC\n", "ISC*"}} {
		got, _ := MatchTextRule(RemoveFirstLF(c.in))
		if got == c.not {
			t.Errorf("%q unexpectedly %q", c.in, got)
		}
	}
}
