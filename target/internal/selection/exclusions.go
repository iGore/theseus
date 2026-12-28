package selection

import (
	"errors"
	"strings"
	"theseus/license-checker/internal/spdx"
	"unicode"
)

func SplitExclusions(raw string) ([]string, error) {
	var result []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			result = append(result, strings.TrimFunc(b.String(), unicode.IsSpace))
			b.Reset()
		}
	}
	r := []rune(raw)
	for i := 0; i < len(r); {
		if i+1 < len(r) && r[i] == '\\' && r[i+1] == ',' {
			b.WriteRune(',')
			i += 2
		} else if !strings.ContainsRune("\\,[]^", r[i]) {
			b.WriteRune(r[i])
			i++
		} else {
			flush()
			i++
		}
	}
	flush()
	if len(result) == 0 {
		return nil, errors.New("TypeError: Cannot read properties of null (reading 'map')")
	}
	return result, nil
}
func ExpandBSD(s string) string {
	if s == "BSD" {
		return "(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"
	}
	return s
}

type Exclusions struct {
	Valid   string
	Invalid []string
}

func CompileExclusions(tokens []string) (Exclusions, error) {
	var valid, invalid []string
	for _, token := range tokens {
		s := ExpandBSD(token)
		corrected, ok, err := spdx.Correct(s)
		if err != nil {
			return Exclusions{}, err
		}
		if ok && corrected == s {
			valid = append(valid, s)
		} else {
			invalid = append(invalid, s)
		}
	}
	return Exclusions{Valid: "( " + strings.Join(valid, " OR ") + " )", Invalid: invalid}, nil
}
