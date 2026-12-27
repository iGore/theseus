package npmgraph

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

func braceSentinel(name string) string {
	return fmt.Sprintf("\x00%s0.%016d\x00", name, rand.Uint64()%10000000000000000)
}

var (
	braceEscSlash  = braceSentinel("SLASH")
	braceEscOpen   = braceSentinel("OPEN")
	braceEscClose  = braceSentinel("CLOSE")
	braceEscComma  = braceSentinel("COMMA")
	braceEscPeriod = braceSentinel("PERIOD")
)

func braceBound(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func escapeBraces(s string) string {
	s = strings.ReplaceAll(s, `\\`, braceEscSlash)
	s = strings.ReplaceAll(s, `\{`, braceEscOpen)
	s = strings.ReplaceAll(s, `\}`, braceEscClose)
	s = strings.ReplaceAll(s, `\,`, braceEscComma)
	return strings.ReplaceAll(s, `\.`, braceEscPeriod)
}

func unescapeBraces(s string) string {
	s = strings.ReplaceAll(s, braceEscSlash, `\`)
	s = strings.ReplaceAll(s, braceEscOpen, "{")
	s = strings.ReplaceAll(s, braceEscClose, "}")
	s = strings.ReplaceAll(s, braceEscComma, ",")
	return strings.ReplaceAll(s, braceEscPeriod, ".")
}

type braceBudget struct{ remaining int }

type braceLimits struct {
	max, maxLength, maxDepth, maxRewrites int
	budget                                *braceBudget
	base                                  []int
	outBase                               *[]int
	dropEmpties                           bool
}

func defaultBraceLimits() braceLimits {
	return braceLimits{max: 100000, maxLength: 4000000, maxDepth: 1000, maxRewrites: 1000, budget: &braceBudget{remaining: 20000000}}
}

func combineBraceParts(prefixes, values []string, pre string, limits braceLimits) []string {
	out := []string{}
	length := 0
	for i, part := range prefixes {
		prefix := part + pre
		base := 0
		if i < len(limits.base) {
			base = limits.base[i]
		}
		for _, value := range values {
			if limits.dropEmpties && len(utf16.Encode([]rune(prefix))) == base && value == "" {
				continue
			}
			if len(out) >= limits.max {
				limits.budget.remaining -= len(out)
				return out
			}
			expansion := prefix + value
			n := len(utf16.Encode([]rune(expansion)))
			if length+n > limits.maxLength {
				limits.budget.remaining -= len(out)
				return out
			}
			out = append(out, expansion)
			if limits.outBase != nil {
				*limits.outBase = append(*limits.outBase, base)
			}
			length += n
		}
	}
	limits.budget.remaining -= len(out)
	return out
}

var braceAlphaSequence = regexp.MustCompile(`^[a-zA-Z]\.\.[a-zA-Z](?:\.\.-?\d+)?$`)
var bracePadded = regexp.MustCompile(`^-?0\d`)
var braceNumericSequence = regexp.MustCompile(`^-?\d+\.\.-?\d+(?:\.\.-?\d+)?$`)

func commaSetFollows(s string, budget *braceBudget) bool {
	units := utf16.Encode([]rune(s))
	budget.remaining -= len(units)
	if budget.remaining < 0 {
		return false
	}
	close := false
	for i := len(units) - 1; i >= 0; i-- {
		c := units[i]
		if c == '}' {
			close = true
		} else if c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029 {
			close = false
		} else if c == ',' && close && (i+1 == len(units) || units[i+1] != ',') {
			return true
		}
	}
	return false
}

func expandBrace(s string, limits braceLimits, depth int, top bool) []string {
	limits.budget.remaining -= 16
	if depth > limits.maxDepth {
		return []string{s}
	}
	acc, base := []string{""}, []int{0}
	rewrites := 0
	dropEmpties, firstGroup := false, true
	masked := s
	combine := func(pre string, values []string, drop bool) ([]string, []int) {
		nextBase := []int{}
		local := limits
		local.base, local.outBase, local.dropEmpties = base, &nextBase, drop
		return combineBraceParts(acc, values, pre, local), nextBase
	}
	for {
		m := balancedBraceWithBudget(s, masked, limits.budget)
		if m == nil {
			out, _ := combine(s, []string{""}, dropEmpties)
			return out
		}
		if m.unmatched {
			masked = maskUnmatchedOpens(masked, limits.budget)
		}
		pre := m.pre
		literal := func() []string {
			out, _ := combine(pre+"{"+m.body+"}"+m.post, []string{""}, dropEmpties)
			return out
		}
		if strings.HasSuffix(pre, "$") {
			out, _ := combine(s, []string{""}, dropEmpties)
			return out
		}
		isSequence := braceNumericSequence.MatchString(m.body) || braceAlphaSequence.MatchString(m.body)
		isOptions := strings.Contains(m.body, ",")
		if !isSequence && !isOptions {
			if rewrites < limits.maxRewrites && commaSetFollows(m.post, limits.budget) {
				rewrites++
				s = m.pre + "{" + m.body + braceEscClose + m.post
				units := utf16.Encode([]rune(masked))
				masked = sliceUTF16(units, 0, m.end) + braceEscClose + sliceUTF16(units, m.end+1, len(units))
				top, firstGroup, dropEmpties = true, true, false
				base = make([]int, len(acc))
				for i, item := range acc {
					base[i] = len(utf16.Encode([]rune(item)))
				}
				continue
			}
			return literal()
		}
		if firstGroup {
			dropEmpties = top && !isSequence
			firstGroup = false
		}
		var values []string
		if isSequence {
			values = expandBraceSequence(m.body, limits)
			if values == nil {
				return literal()
			}
		} else {
			n := parseCommaParts(m.body, limits.budget)
			if n == nil {
				return literal()
			}
			if len(n) == 1 {
				inner := expandBrace(n[0], limits, depth+1, false)
				n = make([]string, len(inner))
				for i, item := range inner {
					n[i] = "{" + item + "}"
				}
				if limits.budget.remaining < 0 {
					return literal()
				}
				if len(n) == 1 {
					next, nextBase := combine(pre+n[0], []string{""}, dropEmpties && m.post == "")
					if limits.budget.remaining < 0 {
						return literal()
					}
					acc, base = next, nextBase
					if m.post == "" {
						break
					}
					s = m.post
					units := utf16.Encode([]rune(masked))
					masked = sliceUTF16(units, m.end+1, len(units))
					continue
				}
			}
			dropsEmpties := dropEmpties && m.post == "" && pre == ""
			for i := 0; dropsEmpties && i < len(acc); i++ {
				if len(utf16.Encode([]rune(acc[i]))) != base[i] {
					dropsEmpties = false
				}
			}
			values = []string{}
			valuesLength := 0
		outer:
			for _, part := range n {
				expanded := expandBrace(part, limits, depth+1, false)
				if limits.budget.remaining < 0 {
					return literal()
				}
				for _, item := range expanded {
					if dropsEmpties && item == "" {
						continue
					}
					n := len(utf16.Encode([]rune(item)))
					if len(values) >= limits.max || valuesLength+n > limits.maxLength {
						break outer
					}
					values = append(values, item)
					valuesLength += n
				}
			}
		}
		next, nextBase := combine(pre, values, dropEmpties && m.post == "")
		if limits.budget.remaining < 0 {
			return literal()
		}
		acc, base = next, nextBase
		if m.post == "" {
			break
		}
		s = m.post
		units := utf16.Encode([]rune(masked))
		masked = sliceUTF16(units, m.end+1, len(units))
	}
	return acc
}

func expandBraceTop(s string) []string {
	if s == "" {
		return []string{}
	}
	if strings.HasPrefix(s, "{}") {
		s = `\{\}` + s[2:]
	}
	out := expandBrace(escapeBraces(s), defaultBraceLimits(), 0, true)
	for i := range out {
		out[i] = unescapeBraces(out[i])
	}
	return out
}

func expandBraceSequence(body string, limits braceLimits) []string {
	n := strings.Split(body, "..")
	out := []string{}
	if len(n) < 2 {
		return out
	}
	alpha := braceAlphaSequence.MatchString(body)
	numeric := func(s string) float64 {
		if parsed, err := strconv.ParseFloat(s, 64); err == nil || errors.Is(err, strconv.ErrRange) {
			return parsed
		}
		units := utf16.Encode([]rune(s))
		if len(units) == 0 {
			return math.NaN()
		}
		return float64(units[0])
	}
	x, y := numeric(n[0]), numeric(n[1])
	width := max(len(utf16.Encode([]rune(n[0]))), len(utf16.Encode([]rune(n[1]))))
	incr := 1.0
	if len(n) == 3 {
		incr = math.Max(math.Abs(numeric(n[2])), 1)
	}
	if y < x {
		incr = -incr
	}
	pad := false
	for _, part := range n {
		if bracePadded.MatchString(part) {
			pad = true
		}
	}
	cost := 1
	if pad {
		cost = width
	}
	length := 0
	for i := x; ((incr > 0 && i <= y) || (incr < 0 && i >= y)) && len(out) < limits.max; i += incr {
		limits.budget.remaining -= cost
		if limits.budget.remaining < 0 {
			return nil
		}
		var value string
		if alpha {
			value = string(utf16.Decode([]uint16{uint16(i)}))
			if value == `\` {
				value = ""
			}
		} else {
			switch {
			case math.IsInf(i, 1):
				value = "Infinity"
			case math.IsInf(i, -1):
				value = "-Infinity"
			case i == 0:
				value = "0"
			case math.Abs(i) >= 1e21:
				value = strconv.FormatFloat(i, 'e', -1, 64)
			default:
				value = strconv.FormatFloat(i, 'f', -1, 64)
			}
			if pad {
				need := width - len(value)
				if need > 0 {
					zeros := strings.Repeat("0", need)
					if i < 0 {
						value = "-" + zeros + value[1:]
					} else {
						value = zeros + value
					}
				}
			}
		}
		n := len(utf16.Encode([]rune(value)))
		if length+n > limits.maxLength {
			break
		}
		out = append(out, value)
		length += n
	}
	return out
}

func maskUnmatchedOpens(s string, budget *braceBudget) string {
	units := utf16.Encode([]rune(s))
	budget.remaining -= len(units)
	var open []int
	for i, unit := range units {
		if unit == '{' {
			open = append(open, i)
		} else if unit == '}' && len(open) > 0 {
			open = open[:len(open)-1]
		}
	}
	for _, i := range open {
		units[i] = 0
	}
	return string(utf16.Decode(units))
}

func parseCommaParts(s string, budget *braceBudget) []string {
	parts := []string{}
	carry := ""
	for {
		m := balancedBraceWithBudget(s, s, budget)
		if budget.remaining < 0 {
			return nil
		}
		if m == nil {
			tail := strings.Split(s, ",")
			tail[0] = carry + tail[0]
			return append(parts, tail...)
		}
		p := strings.Split(m.pre, ",")
		p[0] = carry + p[0]
		p[len(p)-1] += "{" + m.body + "}"
		if m.post == "" {
			return append(parts, p...)
		}
		carry = p[len(p)-1]
		parts = append(parts, p[:len(p)-1]...)
		s = m.post
	}
}

func sliceUTF16(s []uint16, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > len(s) {
		start = len(s)
	}
	if end > len(s) {
		end = len(s)
	}
	if end < start {
		end = start
	}
	return string(utf16.Decode(s[start:end]))
}

func balancedBraceWithBudget(s, masked string, budget *braceBudget) *balancedResult {
	if budget.remaining < 0 {
		return nil
	}
	start, end, ok := balancedRange("{", "}", masked)
	maskedUnits := utf16.Encode([]rune(masked))
	units := utf16.Encode([]rune(s))
	unmatched := ok && indexUTF16(maskedUnits, []uint16{'{'}, 0) < start
	if ok && !unmatched {
		budget.remaining -= end + 1
	} else {
		budget.remaining -= len(units)
	}
	if !ok || budget.remaining < 0 {
		return nil
	}
	return &balancedResult{
		start: start, end: end,
		pre:       sliceUTF16(units, 0, start),
		body:      sliceUTF16(units, start+1, end),
		post:      sliceUTF16(units, end+1, len(units)),
		unmatched: unmatched,
	}
}
