package jscompat

import "testing"

func TestCompleteECMAScriptSpaceSet(t *testing.T) {
	spaces := []rune{'\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff}
	for r := rune(0x2000); r <= 0x200a; r++ {
		spaces = append(spaces, r)
	}
	if len(spaces) != 25 {
		t.Fatal("space inventory")
	}
	for _, r := range spaces {
		s := string(r)
		if Trim(s+"v"+s) != "v" || Collapse("a"+s+s+"b") != "a b" {
			t.Errorf("U+%04X", r)
		}
	}
	for _, r := range []rune{0x85, 0x180e, 0x200b, 0x2060, 0xfffd} {
		s := string(r)
		if Trim(s) != s || Collapse(s) != s {
			t.Errorf("unexpected whitespace U+%04X", r)
		}
	}
}
