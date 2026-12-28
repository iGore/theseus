package policy

import (
	"fmt"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/records"
)

type IndexOfError struct{}

func (*IndexOfError) Error() string {
	return "TypeError: restricted[item].licenses.indexOf is not a function"
}

func (l Lists) CheckRecord(key string, licenses jsvalue.Value) (string, error) {
	tokens := make([]jsvalue.Value, len(l.Fail))
	for i, s := range l.Fail {
		tokens[i] = jsvalue.String(s)
	}
	if n, _ := jsvalue.IndexOf(jsvalue.Array(tokens), licenses); n >= 0 {
		return fmt.Sprintf("Found license defined by the --failOn flag: \"%s\". Exiting.", jsvalue.ToString(licenses)), nil
	}
	if len(l.Allow) > 0 {
		good := false
		for _, token := range l.Allow {
			n, err := jsvalue.IndexOf(licenses, jsvalue.String(token))
			if err != nil {
				return "", &IndexOfError{}
			}
			if n >= 0 {
				good = true
			}
		}
		if !good {
			return fmt.Sprintf("Package \"%s\" is licensed under \"%s\" which is not permitted by the --onlyAllow flag. Exiting.", key, jsvalue.ToString(licenses)), nil
		}
	}
	return "", nil
}
func (l Lists) Check(set *records.Set) (string, error) {
	for _, key := range set.Keys() {
		row, _ := set.Get(key)
		licenses, _ := row.Get("licenses")
		diagnostic, err := l.CheckRecord(key, licenses)
		if diagnostic != "" || err != nil {
			return diagnostic, err
		}
	}
	return "", nil
}
