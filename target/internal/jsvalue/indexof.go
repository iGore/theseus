package jsvalue

import (
	"errors"
	"unicode/utf16"
)

func IndexOf(v, needle Value) (int, error) {
	switch v.Kind {
	case StringKind:
		a := utf16.Encode([]rune(v.Text))
		b := utf16.Encode([]rune(ToString(needle)))
		for i := 0; i+len(b) <= len(a); i++ {
			ok := true
			for j := range b {
				if a[i+j] != b[j] {
					ok = false
					break
				}
			}
			if ok {
				return i, nil
			}
		}
		return -1, nil
	case ArrayKind:
		for i, x := range v.Array {
			if strictEqual(x, needle) {
				return i, nil
			}
		}
		return -1, nil
	}
	return -1, errors.New("TypeError: moduleInfo.licenses.indexOf is not a function")
}
func strictEqual(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case UndefinedKind, NullKind:
		return true
	case BooleanKind:
		return a.Boolean == b.Boolean
	case NumberKind:
		return a.Number == b.Number
	case StringKind:
		return a.Text == b.Text
	case ObjectKind, ErrorKind:
		return a.Object == b.Object
	default:
		return false
	}
}

// IndexOfSelection retains the receiver name used by the selection loop.
func IndexOfSelection(v, needle Value) (int, error) {
	n, err := IndexOf(v, needle)
	if err != nil {
		return -1, errors.New("TypeError: license.indexOf is not a function")
	}
	return n, nil
}
