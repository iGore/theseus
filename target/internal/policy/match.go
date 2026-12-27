package policy

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

func DenyMatches(licenses jsvalue.Value, token string) bool {
	return licenses.Kind == jsvalue.String && licenses.Data.(string) == token
}

func AllowMatches(licenses jsvalue.Value, token string) (bool, error) {
	switch licenses.Kind {
	case jsvalue.String:
		return strings.Contains(licenses.Data.(string), token), nil
	case jsvalue.Array:
		for _, v := range licenses.Data.([]jsvalue.Value) {
			if DenyMatches(v, token) {
				return true, nil
			}
		}
		return false, nil
	case jsvalue.Null, jsvalue.UndefinedKind:
		return false, &TypeError{"licenses.indexOf", "Cannot read properties of " + jsvalue.ToString(licenses) + " (reading 'indexOf')"}
	default:
		return false, &TypeError{"licenses.indexOf", "licenses.indexOf is not a function"}
	}
}
