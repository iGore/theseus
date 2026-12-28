package jsvalue

import (
	"math"
	"strconv"
	"strings"
)

type Kind uint8

const (
	UndefinedKind Kind = iota
	NullKind
	BooleanKind
	NumberKind
	StringKind
	ArrayKind
	ObjectKind
	FunctionKind
	PathKind
	ErrorKind
)

type Value struct {
	Kind    Kind
	Boolean bool
	Number  float64
	Text    string
	Array   []Value
	Object  *Object
	Call    func() Value
}

func Function(name string) Value { return Value{Kind: FunctionKind, Text: name} }
func PathObject() Value          { return Value{Kind: PathKind} }

func Undefined() Value            { return Value{Kind: UndefinedKind} }
func Null() Value                 { return Value{Kind: NullKind} }
func Bool(v bool) Value           { return Value{Kind: BooleanKind, Boolean: v} }
func Number(v float64) Value      { return Value{Kind: NumberKind, Number: v} }
func String(v string) Value       { return Value{Kind: StringKind, Text: v} }
func Array(v []Value) Value       { return Value{Kind: ArrayKind, Array: v} }
func ObjectValue(v *Object) Value { return Value{Kind: ObjectKind, Object: v} }

type Object struct {
	entries   []entry
	hidden    map[string]Value
	prototype *Object
}
type entry struct {
	key   string
	value Value
}

func Truthy(v Value) bool {
	switch v.Kind {
	case UndefinedKind, NullKind:
		return false
	case BooleanKind:
		return v.Boolean
	case NumberKind:
		return v.Number != 0 && !math.IsNaN(v.Number)
	case StringKind:
		return v.Text != ""
	default:
		return true
	}
}

func ToString(v Value) string {
	switch v.Kind {
	case UndefinedKind:
		return "undefined"
	case NullKind:
		return "null"
	case BooleanKind:
		return strconv.FormatBool(v.Boolean)
	case NumberKind:
		if math.IsInf(v.Number, 1) {
			return "Infinity"
		}
		if math.IsInf(v.Number, -1) {
			return "-Infinity"
		}
		if math.IsNaN(v.Number) {
			return "NaN"
		}
		if v.Number == 0 {
			return "0"
		}
		return strconv.FormatFloat(v.Number, 'f', -1, 64)
	case StringKind:
		return v.Text
	case ArrayKind:
		parts := make([]string, len(v.Array))
		for i, x := range v.Array {
			if x.Kind != NullKind && x.Kind != UndefinedKind {
				parts[i] = ToString(x)
			}
		}
		return strings.Join(parts, ",")
	case ObjectKind:
		return "[object Object]"
	}
	return "undefined"
}
