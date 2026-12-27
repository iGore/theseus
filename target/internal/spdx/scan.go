package spdx

import (
	"fmt"
	"strings"
	"unicode/utf16"
)

type Token struct{ Type, String string }

func nextToken(input string, cursor int, e *Engine) (Token, int, error) {
	units := utf16.Encode([]rune(input))
	pos := cursor
	literal := func(s string) bool {
		u := utf16.Encode([]rune(s))
		if pos+len(u) > len(units) {
			return false
		}
		for i, c := range u {
			if units[pos+i] != c {
				return false
			}
		}
		pos += len(u)
		return true
	}
	for _, op := range []string{"WITH", "AND", "OR", "(", ")", ":", "+"} {
		if literal(op) {
			if op == "+" && pos > 1 && units[pos-2] == ' ' {
				return Token{}, pos, fmt.Errorf("Space before `+`")
			}
			return Token{"OPERATOR", op}, pos, nil
		}
	}
	idstring := func() string {
		start := pos
		for start < len(units) && !idchar(units[start]) {
			start++
		}
		end := start
		for end < len(units) && idchar(units[end]) {
			end++
		}
		if start == end {
			return ""
		}
		pos += end - start
		return string(utf16.Decode(units[start:end]))
	}
	for _, ref := range []struct{ prefix, kind string }{{"DocumentRef-", "DOCUMENTREF"}, {"LicenseRef-", "LICENSEREF"}} {
		if literal(ref.prefix) {
			id := idstring()
			if id == "" {
				return Token{}, pos, fmt.Errorf("Expected idstring at offset %d", pos)
			}
			return Token{ref.kind, id}, pos, nil
		}
	}
	begin := pos
	id := idstring()
	if e.IsLicenseID(id) {
		return Token{"LICENSE", id}, pos, nil
	}
	if e.IsException(id) {
		return Token{"EXCEPTION", id}, pos, nil
	}
	pos = begin
	var c string
	if pos < len(units) {
		c = string(utf16.Decode(units[pos : pos+1]))
	}
	return Token{}, pos, fmt.Errorf("Unexpected `%s` at offset %d", c, pos)
}
func idchar(c uint16) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("-.", rune(c))
}
func (e *Engine) Scan(input string) ([]Token, error) {
	units := utf16.Encode([]rune(input))
	tokens := []Token{}
	for pos := 0; pos < len(units); {
		for pos < len(units) && units[pos] == ' ' {
			pos++
		}
		if pos == len(units) {
			break
		}
		token, next, err := nextToken(input, pos, e)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
		pos = next
	}
	return tokens, nil
}
