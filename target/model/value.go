// Package model holds invocation-owned JavaScript-compatible ordered values.
package model

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Kind identifies a Value's representation. UndefinedKind is the zero value.
type Kind uint8

const (
	UndefinedKind Kind = iota
	NullKind
	BoolKind
	NumberKind
	StringKind
	ArrayKind
	ObjectKind
	ErrorKind
	FunctionKind
)

// JSString stores UTF-16 units, including unpaired surrogates. Adapters copy.
type JSString struct{ units []uint16 }

func NewJSString(s string) JSString         { return JSStringFromUnits(utf16.Encode([]rune(s))) }
func JSStringFromUnits(u []uint16) JSString { return JSString{append([]uint16(nil), u...)} }
func (s JSString) Units() []uint16          { return append([]uint16(nil), s.units...) }

// String replaces isolated surrogates only at the UTF-8 adapter boundary.
func (s JSString) String() string { return string(utf16.Decode(s.units)) }
func (s JSString) Len() int       { return len(s.units) }
func (s JSString) Substring(start, end int) JSString {
	start = max(0, min(start, s.Len()))
	end = max(0, min(end, s.Len()))
	if start > end {
		start, end = end, start
	}
	return JSStringFromUnits(s.units[start:end])
}
func jsSpace(u uint16) bool {
	return u == 0x9 || u == 0xa || u == 0xb || u == 0xc || u == 0xd || u == 0x20 || u == 0xa0 || u == 0x1680 || (u >= 0x2000 && u <= 0x200a) || u == 0x2028 || u == 0x2029 || u == 0x202f || u == 0x205f || u == 0x3000 || u == 0xfeff
}
func (s JSString) Trim() JSString {
	a, b := 0, s.Len()
	for a < b && jsSpace(s.units[a]) {
		a++
	}
	for b > a && jsSpace(s.units[b-1]) {
		b--
	}
	return s.Substring(a, b)
}
func (s JSString) Compare(b JSString) int {
	for i := 0; i < min(s.Len(), b.Len()); i++ {
		if s.units[i] < b.units[i] {
			return -1
		}
		if s.units[i] > b.units[i] {
			return 1
		}
	}
	if s.Len() < b.Len() {
		return -1
	}
	if s.Len() > b.Len() {
		return 1
	}
	return 0
}

// JSCompare orders ordinary UTF-8 and opaque WTF-8 keys by UTF-16 lexical order.
func JSCompare(a, b string) int { return KeyJSString(a).Compare(KeyJSString(b)) }

// Value distinguishes absence/undefined, null, primitives and identity references.
type Value struct {
	kind       Kind
	boolean    bool
	number     float64
	text       JSString
	array      *Array
	object     *Object
	function   *Function
	errorValue *ErrorData
}

func Undefined() Value                { return Value{} }
func Null() Value                     { return Value{kind: NullKind} }
func Bool(b bool) Value               { return Value{kind: BoolKind, boolean: b} }
func Number(n float64) Value          { return Value{kind: NumberKind, number: n} }
func String(s string) Value           { return StringValue(NewJSString(s)) }
func StringValue(s JSString) Value    { return Value{kind: StringKind, text: JSStringFromUnits(s.units)} }
func ArrayValue(a *Array) Value       { return Value{kind: ArrayKind, array: a} }
func ObjectValue(o *Object) Value     { return Value{kind: ObjectKind, object: o} }
func FunctionValue(f *Function) Value { return Value{kind: FunctionKind, function: f} }
func (v Value) Kind() Kind            { return v.kind }
func (v Value) Bool() bool            { return v.boolean }
func (v Value) Number() float64       { return v.number }
func (v Value) String() string        { return v.text.String() }
func (v Value) JSString() JSString    { return JSStringFromUnits(v.text.units) }
func (v Value) Array() *Array         { return v.array }
func (v Value) Object() *Object       { return v.object }
func (v Value) Function() *Function   { return v.function }
func (v Value) Error() *ErrorData     { return v.errorValue }

// Array has reference identity, indexed slots, and non-index enumerable extras.
// Elements retains dense-slice compatibility: appended slots, even Undefined,
// are present. Use SetIndex/DeleteIndex for sparse mutation; a direct overwrite
// cannot restore a deleted slot. Holes read as Undefined but are not own keys.
type Array struct {
	Elements   []Value
	Properties *Object
	holes      map[int]bool
}

func NewArray(values ...Value) *Array {
	return &Array{Elements: append([]Value(nil), values...), Properties: NewObject()}
}

// LookupIndex distinguishes a present Undefined from a hole or absent index.
func (a *Array) LookupIndex(index int) (Value, bool) {
	if a == nil || index < 0 || index >= len(a.Elements) || a.holes[index] {
		return Undefined(), false
	}
	return a.Elements[index], true
}

// SetIndex assigns an own slot, extending length with holes when necessary.
// This slice-backed model is intended for bounded application arrays, not huge
// JavaScript allocations. Negative/non-array indices are rejected, not coerced.
func (a *Array) SetIndex(index int, v Value) error {
	if a == nil || index < 0 || uint64(index) >= 4294967295 {
		return typeFault("array index", "invalid array index")
	}
	if index >= len(a.Elements) {
		if a.holes == nil {
			a.holes = make(map[int]bool)
		}
		for i := len(a.Elements); i < index; i++ {
			a.holes[i] = true
		}
		a.Elements = append(a.Elements, make([]Value, index+1-len(a.Elements))...)
	}
	delete(a.holes, index)
	a.Elements[index] = v
	return nil
}

// DeleteIndex removes an own slot without changing length. Repeated or absent
// deletes are no-ops. The stored zero releases references and joins as empty.
func (a *Array) DeleteIndex(index int) {
	if a == nil || index < 0 || index >= len(a.Elements) {
		return
	}
	if a.holes == nil {
		a.holes = make(map[int]bool)
	}
	a.holes[index] = true
	a.Elements[index] = Undefined()
}

// Function is opaque; no operation invokes its source.
type Function struct {
	Display, Source string
	Properties      *Object
}

func NewFunction(display, source string) *Function { return &Function{display, source, NewObject()} }

func Truthy(v Value) bool {
	switch v.kind {
	case UndefinedKind, NullKind:
		return false
	case BoolKind:
		return v.boolean
	case NumberKind:
		return v.number != 0 && !math.IsNaN(v.number)
	case StringKind:
		return v.text.Len() != 0
	default:
		return true
	}
}
func StrictEqual(a, b Value) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case UndefinedKind, NullKind:
		return true
	case BoolKind:
		return a.boolean == b.boolean
	case NumberKind:
		return a.number == b.number
	case StringKind:
		return a.text.Compare(b.text) == 0
	case ObjectKind:
		return a.object == b.object
	case ArrayKind:
		return a.array == b.array
	case FunctionKind:
		return a.function == b.function
	case ErrorKind:
		return a.errorValue == b.errorValue
	}
	return false
}
func numberString(n float64) string {
	if math.IsNaN(n) {
		return "NaN"
	}
	if math.IsInf(n, 1) {
		return "Infinity"
	}
	if math.IsInf(n, -1) {
		return "-Infinity"
	}
	if n == 0 {
		return "0"
	}
	f := byte('f')
	if math.Abs(n) < 1e-6 || math.Abs(n) >= 1e21 {
		f = 'e'
	}
	s := strconv.FormatFloat(n, f, -1, 64)
	if i := strings.IndexByte(s, 'e'); i >= 0 {
		e, _ := strconv.Atoi(s[i+1:])
		sign := "+"
		if e < 0 {
			sign = "-"
			e = -e
		}
		s = s[:i] + "e" + sign + strconv.Itoa(e)
	}
	return s
}

// ToJSString preserves code units during recursive coercion, including cycles.
func ToJSString(v Value) (JSString, error) { return stringify(v, make(map[*Array]bool)) }
func stringify(v Value, seen map[*Array]bool) (JSString, error) {
	s := ""
	switch v.kind {
	case UndefinedKind:
		s = "undefined"
	case NullKind:
		s = "null"
	case BoolKind:
		s = strconv.FormatBool(v.boolean)
	case NumberKind:
		s = numberString(v.number)
	case StringKind:
		return v.JSString(), nil
	case ObjectKind:
		s = "[object Object]"
	case FunctionKind:
		if v.function != nil {
			s = v.function.Source
			if s == "" {
				s = v.function.Display
			}
		}
	case ErrorKind:
		s = "Error"
		if v.errorValue != nil && v.errorValue.Message != "" {
			s += ": " + v.errorValue.Message
		}
	case ArrayKind:
		if v.array == nil || seen[v.array] {
			return NewJSString(""), nil
		}
		seen[v.array] = true
		defer delete(seen, v.array)
		var u []uint16
		for i := range v.array.Elements {
			if i > 0 {
				u = append(u, ',')
			}
			x, _ := v.array.LookupIndex(i)
			if x.kind == NullKind || x.kind == UndefinedKind {
				continue
			}
			t, e := stringify(x, seen)
			if e != nil {
				return JSString{}, e
			}
			u = append(u, t.units...)
		}
		return JSStringFromUnits(u), nil
	}
	return NewJSString(s), nil
}
func ToString(v Value) (string, error) { s, e := ToJSString(v); return s.String(), e }

// IndexOf supports only string substring and array strict-element searches.
func IndexOf(receiver, search Value) (int, error) {
	switch receiver.kind {
	case StringKind:
		s, e := ToJSString(search)
		if e != nil {
			return -1, e
		}
		for i := 0; i+s.Len() <= receiver.text.Len(); i++ {
			if receiver.text.Substring(i, i+s.Len()).Compare(s) == 0 {
				return i, nil
			}
		}
		return -1, nil
	case ArrayKind:
		if receiver.array != nil {
			for i, x := range receiver.array.Elements {
				if _, present := receiver.array.LookupIndex(i); present && StrictEqual(x, search) {
					return i, nil
				}
			}
		}
		return -1, nil
	default:
		return -1, typeFault("indexOf", "receiver has no indexOf method")
	}
}

func typeFault(op, message string) error {
	return &Fault{Kind: "Type", Stage: "model", Operation: op, Message: message}
}

func OwnKeys(v Value) ([]string, error) {
	switch v.kind {
	case UndefinedKind, NullKind:
		return nil, typeFault("Object.keys", "cannot convert undefined or null to object")
	case ObjectKind:
		if v.object != nil {
			return v.object.Keys(), nil
		}
	case ArrayKind:
		o := NewObject()
		if v.array != nil {
			for i := range v.array.Elements {
				if _, present := v.array.LookupIndex(i); present {
					o.Set(strconv.Itoa(i), Undefined())
				}
			}
			for _, k := range v.array.Properties.Keys() {
				if k != "length" {
					o.Set(k, Undefined())
				}
			}
		}
		return o.Keys(), nil
	case StringKind:
		r := make([]string, v.text.Len())
		for i := range r {
			r[i] = strconv.Itoa(i)
		}
		return r, nil
	case FunctionKind:
		if v.function != nil {
			return v.function.Properties.Keys(), nil
		}
	case ErrorKind:
		if v.errorValue != nil {
			return v.errorValue.Properties.Keys(), nil
		}
	}
	return []string{}, nil
}

// Property applies boxing and ordinary lookup; length is never enumerable.
func Property(v Value, key string) (Value, error) {
	switch v.kind {
	case UndefinedKind, NullKind:
		return Undefined(), typeFault("property", "cannot read property "+key)
	case ObjectKind:
		if v.object != nil {
			return v.object.OrdinaryGet(key), nil
		}
	case ArrayKind:
		if v.array != nil {
			if key == "length" {
				return Number(float64(len(v.array.Elements))), nil
			}
			if n, ok := indexKey(key); ok && n < uint64(len(v.array.Elements)) {
				if x, present := v.array.LookupIndex(int(n)); present {
					return x, nil
				}
			}
			return v.array.Properties.OrdinaryGet(key), nil
		}
	case StringKind:
		if key == "length" {
			return Number(float64(v.text.Len())), nil
		}
		if n, ok := indexKey(key); ok && n < uint64(v.text.Len()) {
			return StringValue(v.text.Substring(int(n), int(n)+1)), nil
		}
	case FunctionKind:
		if v.function != nil {
			return v.function.Properties.OrdinaryGet(key), nil
		}
	case ErrorKind:
		if v.errorValue != nil {
			if own, ok := v.errorValue.Properties.Lookup(key); ok {
				return own, nil
			}
			if key == "message" {
				return String(v.errorValue.Message), nil
			}
			return v.errorValue.Properties.OrdinaryGet(key), nil
		}
	}
	return Undefined(), nil
}
