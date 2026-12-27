package jsvalue

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

type Kind uint8

// Function is a JavaScript function identity used by diagnostic formatting.
type Function struct{ Name string }

const (
	UndefinedKind Kind = iota
	Null
	Boolean
	Number
	String
	ObjectKind
	Array
)

type Value struct {
	Kind       Kind
	Data       any
	Properties *Object
}

func CompareUTF16(a, b string) int {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] < y[i] {
			return -1
		}
		if x[i] > y[i] {
			return 1
		}
	}
	if len(x) < len(y) {
		return -1
	}
	if len(x) > len(y) {
		return 1
	}
	return 0
}

var Undefined = Value{Kind: UndefinedKind}

func NewValue(x any) Value {
	switch v := x.(type) {
	case nil:
		return Value{Kind: Null}
	case Value:
		return v
	case bool:
		return Value{Kind: Boolean, Data: v}
	case string:
		return Value{Kind: String, Data: v}
	case int:
		return Value{Kind: Number, Data: float64(v)}
	case float64:
		return Value{Kind: Number, Data: v}
	case []any:
		a := make([]Value, len(v))
		for i, x := range v {
			a[i] = NewValue(x)
		}
		return Value{Kind: Array, Data: a}
	case []Value:
		return Value{Kind: Array, Data: v}
	default:
		return Value{Kind: ObjectKind, Data: v}
	}
}

func Truthy(v Value) bool {
	switch v.Kind {
	case UndefinedKind, Null:
		return false
	case Boolean:
		return v.Data.(bool)
	case Number:
		n := v.Data.(float64)
		return n != 0 && !math.IsNaN(n)
	case String:
		return v.Data.(string) != ""
	default:
		return true
	}
}

func ToString(v Value) string {
	switch v.Kind {
	case UndefinedKind:
		return "undefined"
	case Null:
		return "null"
	case Boolean:
		return strconv.FormatBool(v.Data.(bool))
	case Number:
		n := v.Data.(float64)
		if math.IsInf(n, 1) {
			return "Infinity"
		}
		if math.IsInf(n, -1) {
			return "-Infinity"
		}
		return strconv.FormatFloat(n, 'f', -1, 64)
	case String:
		return v.Data.(string)
	case Array:
		a := v.Data.([]Value)
		parts := make([]string, len(a))
		for i, item := range a {
			if item.Kind != Null && item.Kind != UndefinedKind {
				parts[i] = ToString(item)
			}
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}
