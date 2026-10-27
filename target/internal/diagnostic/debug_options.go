package diagnostic

import (
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"theseus.local/licensechecker/model"
	"unicode"
)

// parseOptions ports debug@3.1.0's case-insensitive DEBUG_* camel-casing and
// boolean/null/Number conversion. Unknown inspection keys remain available.
func parseOptions(env map[string]string) map[string]model.Value {
	options := make(map[string]model.Value)
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !strings.HasPrefix(strings.ToLower(k), "debug_") {
			continue
		}
		var b strings.Builder
		upper := false
		for _, r := range strings.ToLower(k[6:]) {
			if upper && r >= 'a' && r <= 'z' {
				b.WriteRune(unicode.ToUpper(r))
				upper = false
				continue
			}
			if upper {
				b.WriteByte('_')
				upper = false
			}
			if r == '_' {
				upper = true
			} else {
				b.WriteRune(r)
			}
		}
		if upper {
			b.WriteByte('_')
		}
		s := env[k]
		var v model.Value
		switch strings.ToLower(s) {
		case "yes", "on", "true", "enabled":
			v = model.Bool(true)
		case "no", "off", "false", "disabled":
			v = model.Bool(false)
		default:
			if s == "null" {
				v = model.Null()
			} else {
				v = model.Number(optionNumber(s))
			}
		}
		options[b.String()] = v
	}
	return options
}

func optionNumber(s string) float64 {
	s = model.NewJSString(s).Trim().String()
	if s == "" {
		return 0
	}
	if len(s) > 2 && s[0] == '0' {
		base := 0
		switch s[1] {
		case 'x', 'X':
			base = 16
		case 'b', 'B':
			base = 2
		case 'o', 'O':
			base = 8
		}
		if base != 0 {
			if s[2] == '+' || s[2] == '-' {
				return math.NaN()
			}
			n, ok := new(big.Int).SetString(s[2:], base)
			if !ok {
				return math.NaN()
			}
			f, _ := new(big.Float).SetInt(n).Float64()
			return f
		}
	}
	if s == "Infinity" || s == "+Infinity" {
		return math.Inf(1)
	}
	if s == "-Infinity" {
		return math.Inf(-1)
	}
	// strconv accepts Go-specific Inf and hexadecimal floats; JS Number does not.
	if strings.ContainsAny(s, "pPxX_") || strings.Contains(s, "Inf") {
		return math.NaN()
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil && !math.IsInf(n, 0) {
		return math.NaN()
	}
	return n
}
