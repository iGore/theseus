package render

import (
	"math"
	"strconv"
	"strings"
	"theseus.local/licensechecker/model"
	"unicode/utf16"
)

// EncodeJSON implements JSON.stringify over ordered values. Undefined/function
// roots produce an empty result (the absence of a JSON text), without a LF.
func EncodeJSON(v model.Value, indent string) (string, error) {
	if len(indent) > 10 {
		indent = indent[:10]
	}
	return encode(v, indent, 0, nil)
}
func quote(s model.JSString) string {
	var b strings.Builder
	b.WriteByte('"')
	u := s.Units()
	for i := 0; i < len(u); i++ {
		x := u[i]
		switch x {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(byte(x))
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if x < 32 || (x >= 0xd800 && x <= 0xdfff && !(x <= 0xdbff && i+1 < len(u) && u[i+1] >= 0xdc00 && u[i+1] <= 0xdfff)) {
				b.WriteString(`\u`)
				h := strconv.FormatUint(uint64(x), 16)
				b.WriteString(strings.Repeat("0", 4-len(h)))
				b.WriteString(h)
			} else if x >= 0xd800 && x <= 0xdbff {
				b.WriteRune(utf16.DecodeRune(rune(x), rune(u[i+1])))
				i++
			} else {
				b.WriteRune(rune(x))
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
func reference(v model.Value) bool {
	return v.Kind() == model.ObjectKind || v.Kind() == model.ArrayKind || v.Kind() == model.ErrorKind || v.Kind() == model.FunctionKind
}
func encode(v model.Value, gap string, depth int, ancestors []model.Value) (string, error) {
	switch v.Kind() {
	case model.UndefinedKind, model.FunctionKind:
		return "", nil
	case model.NullKind:
		return "null", nil
	case model.BoolKind, model.NumberKind:
		if v.Kind() == model.NumberKind && (math.IsNaN(v.Number()) || math.IsInf(v.Number(), 0)) {
			return "null", nil
		}
		return model.ToString(v)
	case model.StringKind:
		return quote(v.JSString()), nil
	}
	for _, a := range ancestors {
		if model.StrictEqual(a, v) {
			return "", &model.Fault{Kind: "Type", Stage: "render", Operation: "JSON.stringify", Message: "Converting circular structure to JSON"}
		}
	}
	ancestors = append(ancestors, v)
	array := v.Kind() == model.ArrayKind
	open, close := "{", "}"
	if array {
		open, close = "[", "]"
	}
	var parts []string
	if array {
		if a := v.Array(); a != nil {
			for i := range a.Elements {
				x, _ := a.LookupIndex(i)
				s, e := encode(x, gap, depth+1, ancestors)
				if e != nil {
					return "", e
				}
				if s == "" {
					s = "null"
				}
				parts = append(parts, s)
			}
		}
	} else {
		keys, e := model.OwnKeys(v)
		if e != nil {
			return "", e
		}
		for _, k := range keys {
			x, e := model.Property(v, k)
			if e != nil {
				return "", e
			}
			s, e := encode(x, gap, depth+1, ancestors)
			if e != nil {
				return "", e
			}
			if s == "" {
				continue
			}
			colon := ":"
			if gap != "" {
				colon = ": "
			}
			parts = append(parts, quote(model.KeyJSString(k))+colon+s)
		}
	}
	if len(parts) == 0 {
		return open + close, nil
	}
	if gap == "" {
		return open + strings.Join(parts, ",") + close, nil
	}
	pad := strings.Repeat(gap, depth+1)
	return open + "\n" + pad + strings.Join(parts, ",\n"+pad) + "\n" + strings.Repeat(gap, depth) + close, nil
}
