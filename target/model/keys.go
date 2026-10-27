package model

import (
	"unicode/utf16"
	"unicode/utf8"
)

// KeyString encodes UTF-16 property names as canonical WTF-8: paired surrogates
// use normal UTF-8, isolated units use their three-byte surrogate encoding.
// These strings are opaque keys, not UTF-8 text for range or JSON marshaling.
func KeyString(s JSString) string {
	var b []byte
	for i := 0; i < len(s.units); i++ {
		x := s.units[i]
		if x >= 0xd800 && x <= 0xdbff && i+1 < len(s.units) && s.units[i+1] >= 0xdc00 && s.units[i+1] <= 0xdfff {
			b = utf8.AppendRune(b, utf16.DecodeRune(rune(x), rune(s.units[i+1])))
			i++
		} else if x >= 0xd800 && x <= 0xdfff {
			b = append(b, byte(0xe0|x>>12), byte(0x80|(x>>6)&63), byte(0x80|x&63))
		} else {
			b = utf8.AppendRune(b, rune(x))
		}
	}
	return string(b)
}

// KeyJSString reverses KeyString without replacing isolated surrogates. Ordinary
// UTF-8 keys are accepted too; other invalid bytes follow NewJSString replacement.
// Encoders must quote these units, not feed opaque keys to encoding/json.
func KeyJSString(key string) JSString {
	var units []uint16
	for i := 0; i < len(key); {
		if i+2 < len(key) && key[i] == 0xed && key[i+1] >= 0xa0 && key[i+1] <= 0xbf && key[i+2] >= 0x80 && key[i+2] <= 0xbf {
			units = append(units, uint16(key[i]&15)<<12|uint16(key[i+1]&63)<<6|uint16(key[i+2]&63))
			i += 3
			continue
		}
		r, n := utf8.DecodeRuneInString(key[i:])
		units = append(units, utf16.Encode([]rune{r})...)
		i += n
	}
	return JSStringFromUnits(units)
}
