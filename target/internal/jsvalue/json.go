package jsvalue

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

func JSONSyntaxError(input []byte, offset int) Value {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(input) {
		return NewSyntaxError("Unexpected end of JSON input")
	}
	r, _ := utf8.DecodeRune(input[offset:])
	n := len(utf16.Encode([]rune(string(input[:offset]))))
	return NewSyntaxError(fmt.Sprintf("Unexpected token %c in JSON at position %d", r, n))
}

type JSONToken struct {
	Delimiter byte
	Value     Value
}

func JSONTokens(input []byte) ([]JSONToken, Value) {
	// State encodes the next grammar element in each containing array or object.
	const (
		value = iota
		arrayFirst
		arrayNext
		arrayComma
		objectFirst
		objectNext
		objectColon
		objectValue
		objectComma
		done
	)
	states := []int{value}
	var out []JSONToken
	i := 0
	fail := func(offset int) ([]JSONToken, Value) {
		var raw json.RawMessage
		if err := json.Unmarshal(input, &raw); err != nil {
			if e, ok := err.(*json.SyntaxError); ok && !strings.Contains(e.Error(), "exceeded max depth") {
				offset = int(e.Offset) - 1
				if e.Error() == "unexpected end of JSON input" {
					offset = len(input)
				}
			}
		}
		return nil, JSONSyntaxError(input, offset)
	}
	for len(states) > 0 {
		for i < len(input) && (input[i] == ' ' || input[i] == '\n' || input[i] == '\r' || input[i] == '\t') {
			i++
		}
		state := states[len(states)-1]
		if state == done {
			if i != len(input) {
				return fail(i)
			}
			return out, Undefined()
		}
		if i == len(input) {
			return fail(i)
		}
		c := input[i]
		switch state {
		case arrayFirst, arrayNext:
			if c == ']' && state == arrayFirst {
				out = append(out, JSONToken{Delimiter: c})
				i++
				states = states[:len(states)-1]
				if len(states) > 1 && states[len(states)-1] == done {
					states = states[:len(states)-1]
				}
				continue
			}
			states[len(states)-1] = arrayComma
			states = append(states, value)
			continue
		case arrayComma:
			if c == ']' {
				out = append(out, JSONToken{Delimiter: c})
				i++
				states = states[:len(states)-1]
				if len(states) > 1 && states[len(states)-1] == done {
					states = states[:len(states)-1]
				}
				continue
			}
			if c != ',' {
				return fail(i)
			}
			i++
			states[len(states)-1] = arrayNext
			continue
		case objectFirst, objectNext:
			if c == '}' && state == objectFirst {
				out = append(out, JSONToken{Delimiter: c})
				i++
				states = states[:len(states)-1]
				if len(states) > 1 && states[len(states)-1] == done {
					states = states[:len(states)-1]
				}
				continue
			}
			if c != '"' {
				return fail(i)
			}
			states[len(states)-1] = objectColon
		case objectColon:
			if c != ':' {
				return fail(i)
			}
			i++
			states[len(states)-1] = objectValue
			continue
		case objectValue:
			states[len(states)-1] = objectComma
			states = append(states, value)
			continue
		case objectComma:
			if c == '}' {
				out = append(out, JSONToken{Delimiter: c})
				i++
				states = states[:len(states)-1]
				if len(states) > 1 && states[len(states)-1] == done {
					states = states[:len(states)-1]
				}
				continue
			}
			if c != ',' {
				return fail(i)
			}
			i++
			states[len(states)-1] = objectNext
			continue
		case value:
			states[len(states)-1] = done
			if c == '[' || c == '{' {
				out = append(out, JSONToken{Delimiter: c})
				i++
				if c == '[' {
					states = append(states, arrayFirst)
				} else {
					states = append(states, objectFirst)
				}
				continue
			}
		}
		// A scalar completes the synthetic value frame, but an object key does not.
		isKey := state == objectFirst || state == objectNext
		var v Value
		if c == '"' {
			start := i
			i++
			escaped := false
			for i < len(input) {
				ch := input[i]
				i++
				if escaped {
					escaped = false
					continue
				}
				if ch == '\\' {
					escaped = true
					continue
				}
				if ch == '"' {
					break
				}
			}
			var text string
			if err := json.Unmarshal(input[start:i], &text); err != nil {
				return fail(start)
			}
			v = String(text)
		} else {
			start := i
			for i < len(input) && !strings.ContainsRune(" \t\r\n,]}:{[", rune(input[i])) {
				i++
			}
			if i == start {
				return fail(i)
			}
			part := input[start:i]
			if !json.Valid(part) {
				return fail(start)
			}
			switch string(part) {
			case "true":
				v = Bool(true)
			case "false":
				v = Bool(false)
			case "null":
				v = Null()
			default:
				f, _ := strconv.ParseFloat(string(part), 64)
				v = Number(f)
			}
		}
		out = append(out, JSONToken{Value: v})
		if !isKey && len(states) > 1 {
			states = states[:len(states)-1]
		}
	}
	return fail(i)
}

func parseJSONValue(tokens []JSONToken, pos *int) Value {
	tok := tokens[*pos]
	*pos++
	switch tok.Delimiter {
	case '[':
		var arr []Value
		for tokens[*pos].Delimiter != ']' {
			arr = append(arr, parseJSONValue(tokens, pos))
		}
		*pos++
		return Array(arr)
	case '{':
		obj := NewObject()
		for tokens[*pos].Delimiter != '}' {
			key := tokens[*pos].Value.Text
			*pos++
			obj.Set(key, parseJSONValue(tokens, pos))
		}
		*pos++
		return ObjectValue(obj)
	default:
		return tok.Value
	}
}
func ParseJSON(input []byte) Value {
	tokens, syntax := JSONTokens(input)
	if syntax.Kind != UndefinedKind {
		return syntax
	}
	p := 0
	return parseJSONValue(tokens, &p)
}
