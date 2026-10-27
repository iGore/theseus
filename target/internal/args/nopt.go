package args

import (
	"fmt"
	"path"
	"strings"
	"theseus.local/licensechecker/model"
)

// Raw parses helper-boundary argv without defaults. nil selects current argv;
// even a non-nil empty argv is explicitly supplied and sliced by two.
func (p *Parser) Raw(argv []string) (model.RawResult, error) {
	if argv == nil {
		argv = p.context.Argv
	}
	tokens := []string{}
	if len(argv) > 2 {
		tokens = append(tokens, argv[2:]...)
	}
	original := append([]string{}, tokens...)
	remain := []string{}
	values := model.NewObject()
	// Validate each occurrence before assignment so invalid repeated known values
	// cannot erase a preceding valid scalar. Unknown repetitions retain order.
	assign := func(name string, typ OptionType, known bool, v model.Value) error {
		if known {
			clean, ok := p.validate(typ, v)
			if !ok {
				_, e := fmt.Fprintf(p.context.Warnings, "nopt invalid value for --%s (%s)\n", name, typ)
				return e
			}
			values.Set(name, clean)
			return nil
		}
		v = coerceUnknown(v)
		if old, present := values.Lookup(name); present {
			if old.Kind() == model.ArrayKind {
				old.Array().Elements = append(old.Array().Elements, v)
			} else {
				values.Set(name, model.ArrayValue(model.NewArray(old, v)))
			}
		} else {
			values.Set(name, v)
		}
		return nil
	}
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if terminator(token) {
			tokens[i] = "--"
			remain = append(remain, tokens[i+1:]...)
			break
		}
		if len(token) < 2 || token[0] != '-' {
			remain = append(remain, token)
			continue
		}
		hadEq := false
		if at := strings.IndexByte(token, '='); at >= 0 {
			hadEq = true
			value := token[at+1:]
			token = token[:at]
			tokens = splice(tokens, i, 1, token, value)
		}
		bare := strings.TrimLeft(token, "-")
		if expanded := expandShort(bare); len(expanded) > 0 {
			tokens = splice(tokens, i, 1, expanded...)
			i--
			continue
		}
		negated := false
		hadNo := false
		for len(bare) >= 3 && strings.EqualFold(bare[:3], "no-") {
			bare = bare[3:]
			negated = !negated
			hadNo = true
		}
		name, typ, known := resolve(bare)
		// Normalize only recognized abbreviations; retain repeated no- spelling for
		// exact Has comparisons, as nopt does. Equals and aliases are split in cooked.
		hasNext := i+1 < len(tokens)
		next := ""
		if hasNext {
			next = tokens[i+1]
		}
		isBool := hadNo || typ == BooleanType || (!known && !hadEq)
		var v model.Value
		if isBool {
			v = model.Bool(!negated)
			// A bare unknown never consumes any adjacent operand, including true/false.
			// Explicit =true/false does, as do known Booleans and known negated types.
			if hasNext && (next == "true" || next == "false") && (known || hadEq) {
				b := next == "true"
				if negated {
					b = !b
				}
				v = model.Bool(b)
				i++
			}
			if err := assign(name, typ, known, v); err != nil {
				return model.RawResult{}, fmt.Errorf("parser warning: %w", err)
			}
			continue
		}
		if typ == StringType {
			if !hasNext {
				v = model.String("")
			} else if !hadEq && looksLikeOption(next) {
				v = model.String("")
			} else if terminator(next) {
				v = model.String("")
			} else {
				v = model.String(next)
				i++
			}
		} else {
			if !hasNext || terminator(next) {
				v = model.Bool(true)
			} else {
				v = model.String(next)
				i++
			}
		}
		if err := assign(name, typ, known, v); err != nil {
			return model.RawResult{}, fmt.Errorf("parser warning: %w", err)
		}
	}
	book := model.NewObject()
	book.Set("remain", stringArray(remain))
	book.Set("cooked", stringArray(tokens))
	book.Set("original", stringArray(original))
	values.Set("argv", model.ObjectValue(book))
	return model.RawResult{Values: values, Original: original, Cooked: append([]string{}, tokens...), Remain: remain}, nil
}
func splice(s []string, i, n int, insert ...string) []string {
	r := make([]string, 0, len(s)-n+len(insert))
	r = append(r, s[:i]...)
	r = append(r, insert...)
	return append(r, s[i+n:]...)
}
func terminator(s string) bool { return len(s) >= 2 && strings.Trim(s, "-") == "" }
func looksLikeOption(s string) bool {
	return len(s) >= 2 && s[0] == '-' && strings.TrimLeft(s, "-") != ""
}
func expandShort(s string) []string {
	if s == "" {
		return nil
	}
	if n, _, known := resolve(s); known && n == s {
		return nil
	}
	out := []string{}
	for _, r := range s {
		switch r {
		case 'h':
			out = append(out, "--help")
		case 'v':
			out = append(out, "--version")
		default:
			return nil
		}
	}
	return out
}
func stringArray(s []string) model.Value {
	v := make([]model.Value, len(s))
	for i, x := range s {
		v[i] = model.String(x)
	}
	return model.ArrayValue(model.NewArray(v...))
}
func coerceUnknown(v model.Value) model.Value {
	if v.Kind() != model.StringKind {
		return v
	}
	s := model.NewJSString(v.String()).Trim().String()
	switch s {
	case "true":
		return model.Bool(true)
	case "false":
		return model.Bool(false)
	case "null":
		return model.Null()
	}
	if n, ok := jsNumber(s); ok {
		return model.Number(n)
	}
	return model.String(s)
}

func jsNumber(s string) (float64, bool) {
	return model.StringToNumber(model.NewJSString(s))
}
func (p *Parser) validate(typ OptionType, v model.Value) (model.Value, bool) {
	switch typ {
	case BooleanType:
		if v.Kind() == model.StringKind {
			s := model.NewJSString(v.String()).Trim().String()
			if n, ok := jsNumber(s); ok {
				return model.Bool(n != 0), true
			}
			return model.Bool(s != "false" && s != "null"), true
		}
		return model.Bool(model.Truthy(v)), true
	case StringType:
		s, e := model.ToString(v)
		return model.String(s), e == nil
	case PathType:
		if v.Kind() == model.BoolKind && v.Bool() {
			return model.Undefined(), false
		}
		s, e := model.ToString(v)
		if e != nil {
			return model.Undefined(), false
		}
		s = model.NewJSString(s).Trim().String()
		if strings.HasPrefix(s, "~/") && p.context.Home != "" {
			s = path.Join(p.context.Home, s[2:])
		}
		if !path.IsAbs(s) {
			s = path.Join(p.context.CWD, s)
		}
		return model.String(path.Clean(s)), true
	default:
		return model.Undefined(), false
	}
}

// Has reparses only the snapshotted current argv and checks exact cooked tokens.
func (p *Parser) Has(name string) (bool, error) {
	r, e := p.Raw(nil)
	if e != nil {
		return false, e
	}
	for _, s := range r.Cooked {
		if s == "--"+name || s == "--no-"+name {
			return true, nil
		}
	}
	return false, nil
}
