package console

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	j "theseus/license-checker/internal/jsvalue"
)

func quoteJSON(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}
func jsonValue(v j.Value) string {
	switch v.Kind {
	case j.UndefinedKind, j.NullKind:
		return "null"
	case j.StringKind:
		return quoteJSON(v.Text)
	case j.ArrayKind:
		p := make([]string, len(v.Array))
		for i, x := range v.Array {
			p[i] = jsonValue(x)
		}
		return "[" + strings.Join(p, ",") + "]"
	case j.ObjectKind:
		p := []string{}
		for _, k := range v.Object.Keys() {
			x, _ := v.Object.Get(k)
			if x.Kind != j.UndefinedKind {
				p = append(p, quoteJSON(k)+":"+jsonValue(x))
			}
		}
		return "{" + strings.Join(p, ",") + "}"
	default:
		return j.ToString(v)
	}
}
func inspect(v j.Value) string { return inspectNested(v, false, map[*j.Object]bool{}) }

var plainProperty = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

func inspectQuote(s string) string {
	quote := "'"
	if strings.Contains(s, "'") {
		if !strings.Contains(s, `"`) {
			quote = `"`
		} else if !strings.Contains(s, "`") {
			quote = "`"
		}
	}
	s = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, "\t", `\t`, "\b", `\b`, "\f", `\f`).Replace(s)
	s = strings.ReplaceAll(s, quote, `\`+quote)
	return quote + s + quote
}

func inspectNested(v j.Value, nested bool, seen map[*j.Object]bool) string {
	switch v.Kind {
	case j.FunctionKind:
		return "[Function: " + v.Text + "]"
	case j.PathKind:
		return pathInspection
	case j.StringKind:
		if nested {
			return inspectQuote(v.Text)
		}
		return v.Text
	case j.ArrayKind:
		p := make([]string, len(v.Array))
		for i, x := range v.Array {
			if x.Kind == j.StringKind {
				p[i] = inspectQuote(x.Text)
			} else {
				p[i] = inspectNested(x, true, seen)
			}
		}
		if len(p) == 0 {
			return "[]"
		}
		return "[ " + strings.Join(p, ", ") + " ]"
	case j.ObjectKind:
		if seen[v.Object] {
			return "[Circular]"
		}
		seen[v.Object] = true
		defer delete(seen, v.Object)
		p := []string{}
		multi := false
		for _, k := range v.Object.Keys() {
			x, _ := v.Object.Get(k)
			part := inspectNested(x, true, seen)
			if strings.Contains(part, "\n") {
				multi = true
				part = strings.ReplaceAll(part, "\n", "\n  ")
			}
			key := k
			if !plainProperty.MatchString(key) {
				key = inspectQuote(key)
			}
			p = append(p, key+": "+part)
		}
		if multi {
			return "{\n  " + strings.Join(p, ",\n  ") + "\n}"
		}
		if len(p) == 0 {
			return "{}"
		}
		return "{ " + strings.Join(p, ", ") + " }"
	default:
		return j.ToString(v)
	}
}
func Format(args ...j.Value) string {
	if len(args) == 0 {
		return ""
	}
	if args[0].Kind != j.StringKind {
		p := make([]string, len(args))
		for i, v := range args {
			p[i] = inspect(v)
		}
		return strings.Join(p, " ")
	}
	f := args[0].Text
	var b strings.Builder
	idx := 1
	for i := 0; i < len(f); i++ {
		if f[i] == '%' && i+1 < len(f) {
			c := f[i+1]
			if c == '%' {
				b.WriteByte('%')
				i++
				continue
			}
			if idx < len(args) && (c == 'j' || c == 's') {
				if c == 'j' {
					if args[idx].Kind == j.UndefinedKind || args[idx].Kind == j.FunctionKind {
						b.WriteString("undefined")
					} else {
						b.WriteString(jsonValue(args[idx]))
					}
				} else {
					b.WriteString(j.ToString(args[idx]))
				}
				idx++
				i++
				continue
			}
		}
		b.WriteByte(f[i])
	}
	for ; idx < len(args); idx++ {
		b.WriteByte(' ')
		b.WriteString(inspect(args[idx]))
	}
	return b.String()
}
