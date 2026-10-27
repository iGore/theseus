// Package orderedjson decodes arbitrary JSON into the shared ordered value model.
package orderedjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"

	"theseus.local/licensechecker/model"
)

// DecodeJSON retains insertion slots, UTF-16 string units and JS Number values.
// JSON property creation uses Set, not the ordinary __proto__ setter.
func DecodeJSON(data []byte) (model.Value, error) {
	if !json.Valid(data) {
		return model.Undefined(), fmt.Errorf("invalid JSON")
	}
	// Replace string tokens before stdlib decoding can discard surrogate units.
	var text bytes.Buffer
	var strings []model.JSString
	for i := 0; i < len(data); {
		if data[i] != '"' {
			text.WriteByte(data[i])
			i++
			continue
		}
		start := i
		i++
		for data[i] != '"' {
			if data[i] == '\\' {
				i++
			}
			i++
		}
		i++
		strings = append(strings, decodeString(data[start+1:i-1]))
		fmt.Fprintf(&text, "\"%d\"", len(strings)-1)
	}
	d := json.NewDecoder(&text)
	d.UseNumber()
	v, err := readValue(d, strings)
	if err != nil {
		return model.Undefined(), err
	}
	if _, err = d.Token(); err != io.EOF {
		return model.Undefined(), fmt.Errorf("expected JSON EOF: %v", err)
	}
	return v, nil
}

func readValue(d *json.Decoder, strings []model.JSString) (model.Value, error) {
	t, err := d.Token()
	if err != nil {
		return model.Undefined(), err
	}
	switch x := t.(type) {
	case nil:
		return model.Null(), nil
	case bool:
		return model.Bool(x), nil
	case string:
		i, err := strconv.Atoi(x)
		if err != nil || i < 0 || i >= len(strings) {
			return model.Undefined(), fmt.Errorf("invalid internal string token")
		}
		return model.StringValue(strings[i]), nil
	case json.Number:
		n, err := strconv.ParseFloat(string(x), 64)
		if err != nil {
			if e, ok := err.(*strconv.NumError); !ok || e.Err != strconv.ErrRange {
				return model.Undefined(), err
			}
		}
		return model.Number(n), nil
	case json.Delim:
		if x == '{' {
			o := model.NewObject()
			for d.More() {
				key, err := readValue(d, strings)
				if err != nil {
					return model.Undefined(), err
				}
				v, err := readValue(d, strings)
				if err != nil {
					return model.Undefined(), err
				}
				o.Set(KeyString(key.JSString()), v)
			}
			if _, err := d.Token(); err != nil {
				return model.Undefined(), err
			}
			return model.ObjectValue(o), nil
		}
		if x == '[' {
			a := model.NewArray()
			for d.More() {
				v, err := readValue(d, strings)
				if err != nil {
					return model.Undefined(), err
				}
				a.Elements = append(a.Elements, v)
			}
			if _, err := d.Token(); err != nil {
				return model.Undefined(), err
			}
			return model.ArrayValue(a), nil
		}
	}
	return model.Undefined(), fmt.Errorf("unexpected JSON token %v", t)
}

// KeyString encodes isolated surrogate keys losslessly as WTF-8. Valid Unicode
// keys remain ordinary UTF-8. Shared model consumers must retain these raw keys.
func KeyString(s model.JSString) string {
	return model.KeyString(s)
}

func decodeString(b []byte) model.JSString {
	var u []uint16
	for i := 0; i < len(b); {
		if b[i] == '\\' {
			i++
			switch b[i] {
			case 'u':
				n, _ := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
				u = append(u, uint16(n))
				i += 5
				continue
			case 'b':
				u = append(u, '\b')
			case 'f':
				u = append(u, '\f')
			case 'n':
				u = append(u, '\n')
			case 'r':
				u = append(u, '\r')
			case 't':
				u = append(u, '\t')
			default:
				u = append(u, uint16(b[i]))
			}
			i++
			continue
		}
		r, n := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && n == 1 {
			// WHATWG/Node maximal-subpart replacement: consume a valid partial
			// multibyte prefix once, but never consume an invalid continuation.
			lead := b[i]
			want := 0
			if lead >= 0xc2 && lead <= 0xdf {
				want = 2
			}
			if lead >= 0xe0 && lead <= 0xef {
				want = 3
			}
			if lead >= 0xf0 && lead <= 0xf4 {
				want = 4
			}
			for n < want && i+n < len(b) {
				c := b[i+n]
				if c < 0x80 || c > 0xbf {
					break
				}
				if n == 1 && ((lead == 0xe0 && c < 0xa0) || (lead == 0xed && c > 0x9f) || (lead == 0xf0 && c < 0x90) || (lead == 0xf4 && c > 0x8f)) {
					break
				}
				n++
			}
		}
		u = append(u, utf16.Encode([]rune{r})...)
		i += n
	}
	return model.JSStringFromUnits(u)
}
