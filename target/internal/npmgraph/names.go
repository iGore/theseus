package npmgraph

import (
	"encoding/json"
	"errors"
	"strings"

	"theseus/license-checker/internal/jsvalue"
)

func validateName(name jsvalue.Value) error {
	if name.Kind != jsvalue.String {
		return errors.New("name field must be a string.")
	}
	s := name.Data.(string)
	encoded := func(part string) bool {
		for i := 0; i < len(part); i++ {
			c := part[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-_.!~*'()", rune(c))) {
				return false
			}
		}
		return true
	}
	valid := encoded(s)
	if strings.HasPrefix(s, "@") {
		parts := strings.Split(s[1:], "/")
		valid = len(parts) == 2 && parts[0] != "" && parts[1] != "" && encoded(parts[0]) && encoded(parts[1])
	}
	if strings.HasPrefix(s, ".") || !valid || strings.EqualFold(s, "node_modules") || strings.EqualFold(s, "favicon.ico") {
		b, _ := json.Marshal(s)
		return errors.New("Invalid name: " + string(b))
	}
	return nil
}
