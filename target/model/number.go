package model

import (
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

var decimalNumber = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

// StringToNumber applies the JavaScript StringNumericLiteral grammar, including
// UTF-16 whitespace, unsigned radix integers and decimal overflow/underflow.
// Invalid syntax returns NaN,false, allowing nopt to retain a nonnumeric string.
func StringToNumber(text JSString) (float64, bool) {
	s := text.Trim().String()
	if s == "" {
		return 0, true
	}
	if len(s) >= 2 && s[0] == '0' && strings.ContainsRune("xXbBoO", rune(s[1])) {
		base := 16
		switch s[1] {
		case 'b', 'B':
			base = 2
		case 'o', 'O':
			base = 8
		}
		// big.Int accepts signs and underscores in some modes; JS does not.
		digits := s[2:]
		if digits == "" || strings.ContainsAny(digits, "+-_") {
			return math.NaN(), false
		}
		n, ok := new(big.Int).SetString(digits, base)
		if !ok {
			return math.NaN(), false
		}
		f, _ := n.Float64()
		return f, true
	}
	if s == "Infinity" || s == "+Infinity" {
		return math.Inf(1), true
	}
	if s == "-Infinity" {
		return math.Inf(-1), true
	}
	if !decimalNumber.MatchString(s) {
		return math.NaN(), false
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		if e, ok := err.(*strconv.NumError); !ok || e.Err != strconv.ErrRange {
			return math.NaN(), false
		}
	}
	return n, true
}

// ToNumber converts the selected model domain without invoking user code.
// Reference values use the model's opaque/default primitive coercion (recursive
// array join, object tag, function source, error text), not a JS evaluator.
func ToNumber(v Value) (float64, error) {
	switch v.Kind() {
	case UndefinedKind:
		return math.NaN(), nil
	case NullKind:
		return 0, nil
	case BoolKind:
		if v.Bool() {
			return 1, nil
		}
		return 0, nil
	case NumberKind:
		return v.Number(), nil
	default:
		s, err := ToJSString(v)
		if err != nil {
			return 0, err
		}
		n, _ := StringToNumber(s)
		return n, nil
	}
}
