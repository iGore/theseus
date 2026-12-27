package jsvalue

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// BigInt and JSONCallable represent the non-JSON native values at this boundary.
type BigInt string
type JSONCallable func(key string) (Value, error)

// SparseArray preserves array identity and holes independently from its properties.
type SparseArray struct {
	Length     int
	Elements   map[int]Value
	Properties *Object
}

func QuoteJSONString(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s)
	s = strings.TrimSuffix(b.String(), "\n")
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) {
			if strings.HasPrefix(s[i:], `\u2028`) {
				out.WriteString("\u2028")
				i += 6
				continue
			}
			if strings.HasPrefix(s[i:], `\u2029`) {
				out.WriteString("\u2029")
				i += 6
				continue
			}
			out.WriteString(s[i : i+2])
			i += 2
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func jsonNumber(n float64) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "null"
	}
	if n == 0 {
		return "0"
	}
	a := math.Abs(n)
	if a >= 1e-6 && a < 1e21 {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	s := strconv.FormatFloat(n, 'e', -1, 64)
	s = strings.Replace(s, "e-0", "e-", 1)
	return strings.Replace(s, "e+0", "e+", 1)
}

func EmitJSONValue(v Value, depth int) (string, error) {
	stack := map[any]bool{}
	var emit func(Value, int, string) (string, bool, error)
	emit = func(v Value, d int, key string) (string, bool, error) {
		var obj *Object
		if o, ok := v.Data.(*Object); ok {
			obj = o
		}
		if arr, ok := v.Data.(*SparseArray); ok {
			obj = arr.Properties
		}
		if v.Kind == Array && v.Properties != nil {
			obj = v.Properties
		}
		if obj != nil {
			if method, ok := obj.Get("toJSON"); ok {
				if fn, ok := method.Data.(JSONCallable); ok {
					var err error
					v, err = fn(key)
					if err != nil {
						return "", false, err
					}
				}
			}
		}
		if _, ok := v.Data.(BigInt); ok {
			return "", false, errors.New("TypeError: Do not know how to serialize a BigInt")
		}
		if _, ok := v.Data.(*big.Int); ok {
			return "", false, errors.New("TypeError: Do not know how to serialize a BigInt")
		}
		if _, ok := v.Data.(JSONCallable); ok {
			return "", false, nil
		}
		switch v.Kind {
		case UndefinedKind:
			return "", false, nil
		case Null:
			return "null", true, nil
		case Boolean:
			return strconv.FormatBool(v.Data.(bool)), true, nil
		case String:
			return QuoteJSONString(v.Data.(string)), true, nil
		case Number:
			return jsonNumber(v.Data.(float64)), true, nil
		}
		indent := func(n int) string { return strings.Repeat("  ", n) }
		if v.Kind == Array {
			var items []Value
			var identity any
			switch a := v.Data.(type) {
			case []Value:
				items = a
				if len(a) > 0 {
					identity = &a[0]
				}
			case *SparseArray:
				identity = a
				items = make([]Value, a.Length)
				for i, x := range a.Elements {
					if i >= 0 && i < len(items) {
						items[i] = x
					}
				}
			}
			if identity != nil {
				if stack[identity] {
					return "", false, errors.New("TypeError: Converting circular structure to JSON")
				}
				stack[identity] = true
				defer delete(stack, identity)
			}
			parts := make([]string, len(items))
			for i, x := range items {
				s, ok, err := emit(x, d+1, strconv.Itoa(i))
				if err != nil {
					return "", false, err
				}
				if !ok {
					s = "null"
				}
				parts[i] = indent(d+1) + s
			}
			if len(parts) == 0 {
				return "[]", true, nil
			}
			return "[\n" + strings.Join(parts, ",\n") + "\n" + indent(d) + "]", true, nil
		}
		obj, _ = v.Data.(*Object)
		if obj == nil {
			return "{}", true, nil
		}
		if stack[obj] {
			return "", false, errors.New("TypeError: Converting circular structure to JSON")
		}
		stack[obj] = true
		defer delete(stack, obj)
		var parts []string
		for _, k := range obj.OwnKeys() {
			x, _ := obj.Get(k)
			s, ok, err := emit(x, d+1, k)
			if err != nil {
				return "", false, err
			}
			if ok {
				parts = append(parts, indent(d+1)+QuoteJSONString(k)+": "+s)
			}
		}
		if len(parts) == 0 {
			return "{}", true, nil
		}
		return "{\n" + strings.Join(parts, ",\n") + "\n" + indent(d) + "}", true, nil
	}
	s, _, err := emit(v, depth, "")
	return s, err
}

func JSONStringify(v Value) (string, error) { return EmitJSONValue(v, 0) }
