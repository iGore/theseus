package evidence

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestClassify(t *testing.T) {
	cc := "The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n"
	for _, c := range []struct{ in, w string }{{"MIT", "MIT"}, {"LGPL-2.0", "LGPL-2.0"}, {"Apache-2.0", "Apache-2.0"}, {"BSD-2-Clause", "BSD-2-Clause"}, {"(GPL-2.0+ WITH Bison-exception-2.2)", "(GPL-2.0+ WITH Bison-exception-2.2)"}, {"LGPL-2.0 OR (ISC AND BSD-3-Clause+)", "LGPL-2.0 OR (ISC AND BSD-3-Clause+)"}, {"Apache-2.0 OR ISC OR MIT", "Apache-2.0 OR ISC OR MIT"}, {"The ISC License Permission is hereby granted, free of charge, to any", "ISC*"}, {"Permission is hereby granted, free of charge, to any", "MIT*"}, {"Redistribution and use in source and binary forms, with or without", "BSD*"}, {"Redistribution and use of this software in source and binary forms, with or without", "BSD-Source-Code*"}, {"DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE", "WTFPL*"}, {"x ISC\n", "ISC*"}, {"MIT OR", "MIT*"}, {"MIT\n", "MIT*"}, {"BSD\n", "BSD*"}, {"WTFPL\n", "WTFPL*"}, {"Apache License\n", "Apache*"}, {cc, "CC0-1.0*"}, {"GNU GENERAL PUBLIC LICENSE\nVersion 2, test", "GPL-2.0*"}, {"GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, x", "LGPL-2.0*"}, {"GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, x", "LGPL-2.1*"}, {"public domain", "Public Domain"}, {"See license at http://example.com/foo", "Custom: http://example.com/foo"}, {"See license in LICENSE.md", "Custom: LICENSE.md"}, {"prefixMIT\n", "<null>"}, {"this is empty, hi", "<null>"}} {
		v, e := Classify(jsvalue.String(c.in))
		if e != nil {
			t.Fatal(c.in, e)
		}
		if c.w == "<null>" {
			if v.Kind != jsvalue.NullKind {
				t.Fatal(c.in, v)
			}
		} else if v.Kind != jsvalue.StringKind || v.Text != c.w {
			t.Fatalf("%q got %#v want %s", c.in, v, c.w)
		}
	}
	v, e := Classify(jsvalue.Undefined())
	if e != nil || v.Text != "Undefined" {
		t.Fatal(v, e)
	}
	_, e = Classify(jsvalue.Number(7))
	if e == nil || e.Error() != "TypeError: str.replace is not a function" {
		t.Fatal(e)
	}
}

func TestClassifierSourceVectors(t *testing.T) {
	for _, c := range []struct{ input, want string }{
		{"asdf\nasdf\nasdf\nPermission is hereby granted, free of charge, to any", "MIT*"},
		{"asdf\nasdf\nMIT\nasdf\n", "MIT*"},
		{"GNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989", "GPL-1.0*"},
		{"GNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991", "GPL-2.0*"},
		{"GNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007", "GPL-3.0*"},
		{"GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, June 1991", "LGPL-2.0*"},
		{"GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, February 1999", "LGPL-2.1*"},
		{"GNU LESSER GENERAL PUBLIC LICENSE\nVersion 3, 29 June 2007", "LGPL-3.0*"},
		{"asdf\nRedistribution and use in source and binary forms, with or without\nasdf\n", "BSD*"},
		{"asdf\nRedistribution and use of this software in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nasdf\n", "BSD-Source-Code*"},
		{"asdf\nasdf\nBSD\nasdf\n", "BSD*"}, {"asdf\nasdf\nApache License\nasdf\n", "Apache*"},
		{"asdf\nasdf\nWTFPL\nasdf\n", "WTFPL*"}, {"asdfasdf\nThe ISC License\nasdfasdf", "ISC*"}, {"asdf\nasdf\nISC\nasdf\n", "ISC*"},
		{"Public Domain", "Public Domain"}, {"public domain", "Public Domain"}, {"Public domain", "Public Domain"},
		{"http://example.com/foo", "Custom: http://example.com/foo"}, {"https://example.com/foo", "Custom: https://example.com/foo"},
		{"See license in LICENSE.md", "Custom: LICENSE.md"}, {"SEE LICENSE IN LICENSE.md", "Custom: LICENSE.md"},
	} {
		v, e := Classify(jsvalue.String(c.input))
		if e != nil || v.Kind != jsvalue.StringKind || v.Text != c.want {
			t.Fatalf("%q: %#v %v want %q", c.input, v, e, c.want)
		}
	}
	for _, c := range []struct{ input, not string }{{"prefixMIT\n", "MIT*"}, {"prefixBSD\n", "BSD*"}, {"prefixApache License\n", "Apache*"}, {"prefixWTFPL\n", "WTFPL*"}, {"prefixISC\n", "ISC*"}, {"preGNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989", "GPL-1.0*"}, {"preGNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991", "GPL-2.0*"}, {"preGNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007", "GPL-3.0*"}} {
		v, e := Classify(jsvalue.String(c.input))
		if e != nil || (v.Kind == jsvalue.StringKind && v.Text == c.not) {
			t.Fatalf("%q: %#v %v", c.input, v, e)
		}
	}
}
