package jsvalue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

func DecodeJSONValue(data []byte) Value {
	var raw json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		v := NewErrorValue("SyntaxError", err.Error())
		if syntax, ok := err.(*json.SyntaxError); ok {
			v.Data.(*Object).SetHidden("position", NewValue(float64(syntax.Offset-1)))
		}
		return v
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	v, err := decodeToken(d)
	if err != nil {
		return NewErrorValue("SyntaxError", err.Error())
	}
	return v
}

func decodeToken(d *json.Decoder) (Value, error) {
	token, err := d.Token()
	if err != nil {
		return Undefined, err
	}
	switch v := token.(type) {
	case json.Delim:
		switch v {
		case '{':
			o := NewObject()
			for d.More() {
				key, e := d.Token()
				if e != nil {
					return Undefined, e
				}
				item, e := decodeToken(d)
				if e != nil {
					return Undefined, e
				}
				o.DefineOwn(key.(string), item)
			}
			_, err = d.Token()
			return NewValue(o), err
		case '[':
			a := []Value{}
			for d.More() {
				item, e := decodeToken(d)
				if e != nil {
					return Undefined, e
				}
				a = append(a, item)
			}
			_, err = d.Token()
			return NewValue(a), err
		}
		return Undefined, fmt.Errorf("unexpected delimiter")
	case json.Number:
		return decodeNumber(string(v)), nil
	default:
		return NewValue(v), nil
	}
}

func decodeNumber(s string) Value {
	n, _ := strconv.ParseFloat(s, 64)
	return NewValue(n)
}
