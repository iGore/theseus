package jsvalue

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
)

// Stringify implements JSON.stringify with an indentation width of two.
func Stringify(v Value) (string, error) {
	return stringify(v, 0, map[*Object]bool{}, map[*Value]bool{})
}
func stringify(v Value, depth int, seen map[*Object]bool, arrays map[*Value]bool) (string, error) {
	switch v.Kind {
	case NullKind, UndefinedKind, FunctionKind:
		return "null", nil
	case BooleanKind:
		return strconv.FormatBool(v.Boolean), nil
	case NumberKind:
		if math.IsInf(v.Number, 0) || math.IsNaN(v.Number) {
			return "null", nil
		}
		if v.Number == 0 {
			return "0", nil
		}
		n := v.Number
		f := 'f'
		if math.Abs(n) >= 1e21 || math.Abs(n) < 1e-6 {
			f = 'e'
		}
		s := strconv.FormatFloat(n, byte(f), -1, 64)
		s = strings.ReplaceAll(s, "e-0", "e-")
		s = strings.ReplaceAll(s, "e+0", "e+")
		return s, nil
	case StringKind:
		b, _ := json.Marshal(v.Text)
		s := string(b)
		s = strings.ReplaceAll(s, `\u003c`, "<")
		s = strings.ReplaceAll(s, `\u003e`, ">")
		s = strings.ReplaceAll(s, `\u0026`, "&")
		s = strings.ReplaceAll(s, `\u2028`, "\u2028")
		s = strings.ReplaceAll(s, `\u2029`, "\u2029")
		return s, nil
	case ArrayKind:
		if len(v.Array) > 0 {
			ptr := &v.Array[0]
			if arrays[ptr] {
				return "", errors.New("TypeError: Converting circular structure to JSON")
			}
			arrays[ptr] = true
			defer delete(arrays, ptr)
		}
		p := make([]string, 0, len(v.Array))
		for _, x := range v.Array {
			s, e := stringify(x, depth+1, seen, arrays)
			if e != nil {
				return "", e
			}
			p = append(p, s)
		}
		return indentJSON("[", "]", p, depth), nil
	case ObjectKind, ErrorKind:
		if v.Object == nil {
			return "{}", nil
		}
		if seen[v.Object] {
			return "", errors.New("TypeError: Converting circular structure to JSON")
		}
		seen[v.Object] = true
		defer delete(seen, v.Object)
		p := []string{}
		for _, k := range v.Object.Keys() {
			x, _ := v.Object.Get(k)
			if x.Kind == UndefinedKind || x.Kind == FunctionKind {
				continue
			}
			key, _ := stringify(String(k), 0, seen, arrays)
			s, e := stringify(x, depth+1, seen, arrays)
			if e != nil {
				return "", e
			}
			p = append(p, key+": "+s)
		}
		return indentJSON("{", "}", p, depth), nil
	}
	return "{}", nil
}
func indentJSON(a, b string, p []string, d int) string {
	if len(p) == 0 {
		return a + b
	}
	pad := strings.Repeat("  ", d+1)
	return a + "\n" + pad + strings.Join(p, ",\n"+pad) + "\n" + strings.Repeat("  ", d) + b
}
