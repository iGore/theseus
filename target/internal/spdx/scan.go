package spdx

// Scanner ported from spdx-expression-parse 3.0.1 (MIT).
import (
	"fmt"
	"strings"
	"unicode/utf16"
)

type Token struct {
	Type   string
	String string
}

func Scan(input string) ([]Token, error) {
	s := utf16.Encode([]rune(input))
	i := 0
	tokens := []Token{}
	read := func(x string) bool {
		u := utf16.Encode([]rune(x))
		if i+len(u) > len(s) {
			return false
		}
		for j, c := range u {
			if s[i+j] != c {
				return false
			}
		}
		i += len(u)
		return true
	}
	id := func() string {
		start := i
		for start < len(s) && !isID(s[start]) {
			start++
		}
		end := start
		for end < len(s) && isID(s[end]) {
			end++
		}
		i += end - start
		return string(utf16.Decode(s[start:end]))
	}
	for i < len(s) {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i == len(s) {
			break
		}
		found := false
		for _, op := range []string{"WITH", "AND", "OR", "(", ")", ":", "+"} {
			if read(op) {
				if op == "+" && i > 1 && s[i-2] == ' ' {
					return nil, fmt.Errorf("Error: Space before `+`")
				}
				tokens = append(tokens, Token{"OPERATOR", op})
				found = true
				break
			}
		}
		if found {
			continue
		}
		for _, ref := range []struct{ prefix, kind string }{{"DocumentRef-", "DOCUMENTREF"}, {"LicenseRef-", "LICENSEREF"}} {
			if read(ref.prefix) {
				v := id()
				if v == "" {
					return nil, fmt.Errorf("Error: Expected idstring at offset %d", i)
				}
				tokens = append(tokens, Token{ref.kind, v})
				found = true
				break
			}
		}
		if found {
			continue
		}
		begin := i
		v := id()
		kind := ""
		if IsLicenseID(v) {
			kind = "LICENSE"
		} else if IsException(v) {
			kind = "EXCEPTION"
		}
		if kind != "" {
			tokens = append(tokens, Token{kind, v})
			continue
		}
		i = begin
		ch := "undefined"
		if i < len(s) {
			ch = string(utf16.Decode(s[i : i+1]))
		}
		return nil, fmt.Errorf("Error: Unexpected `%s` at offset %d", ch, i)
	}
	return tokens, nil
}
func isID(c uint16) bool {
	return c < 128 && strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-.", rune(c))
}
