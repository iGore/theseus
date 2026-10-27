package fileio

import (
	"strings"
	"unicode/utf8"
)

// DecodeUTF8 uses maximal-subpart replacement, matching Node text reads while
// binary ReadFile/WriteFile remain byte-preserving.
func DecodeUTF8(b []byte) string {
	var out strings.Builder
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if r != utf8.RuneError || n > 1 {
			out.WriteRune(r)
			b = b[n:]
			continue
		}
		n = 1
		want := 0
		switch {
		case b[0] >= 0xc2 && b[0] <= 0xdf:
			want = 2
		case b[0] >= 0xe0 && b[0] <= 0xef:
			want = 3
		case b[0] >= 0xf0 && b[0] <= 0xf4:
			want = 4
		}
		for n < want && n < len(b) {
			c := b[n]
			if c < 0x80 || c > 0xbf {
				break
			}
			if n == 1 && (b[0] == 0xe0 && c < 0xa0 || b[0] == 0xed && c >= 0xa0 || b[0] == 0xf0 && c < 0x90 || b[0] == 0xf4 && c >= 0x90) {
				break
			}
			n++
		}
		out.WriteRune(utf8.RuneError)
		b = b[n:]
	}
	return out.String()
}
