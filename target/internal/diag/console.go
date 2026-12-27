package diag

import (
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"

	"theseus/license-checker/internal/jsvalue"
)

type Profile struct{ Depth int }

type Console struct {
	stdout, stderr io.Writer
	profile        Profile
}

func NewConsole(stdout, stderr io.Writer, profile Profile) *Console {
	return &Console{stdout: stdout, stderr: stderr, profile: profile}
}

func render(v any, jsonMode, nested bool, depth int) string {
	if v == nil {
		return "null"
	}
	if f, ok := v.(jsvalue.Function); ok {
		if jsonMode {
			return "undefined"
		}
		return "[Function: " + f.Name + "]"
	}
	if x, ok := v.(jsvalue.Value); ok {
		switch x.Kind {
		case jsvalue.UndefinedKind:
			return "undefined"
		case jsvalue.Null:
			return "null"
		case jsvalue.String:
			v = x.Data
		case jsvalue.Array, jsvalue.ObjectKind:
			v = x.Data
		default:
			return jsvalue.ToString(x)
		}
	}
	if s, ok := v.(string); ok {
		if jsonMode {
			return strconv.Quote(s)
		}
		if nested {
			return "'" + strings.ReplaceAll(strings.ReplaceAll(s, "\\", "\\\\"), "'", "\\'") + "'"
		}
		return s
	}
	if o, ok := v.(*jsvalue.Object); ok {
		keys := o.OwnKeys()
		if len(keys) == 0 {
			return "{}"
		}
		if !jsonMode && depth < 0 {
			return "[Object]"
		}
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			val, _ := o.Get(k)
			if jsonMode && val.Kind == jsvalue.UndefinedKind {
				continue
			}
			key := k
			sep := ": "
			if jsonMode {
				key = strconv.Quote(k)
				sep = ":"
			}
			parts = append(parts, key+sep+render(val, jsonMode, true, depth-1))
		}
		if jsonMode {
			return "{" + strings.Join(parts, ",") + "}"
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Slice, reflect.Array:
		if r.Len() == 0 {
			return "[]"
		}
		if !jsonMode && depth < 0 {
			return "[Array]"
		}
		parts := make([]string, r.Len())
		for i := range parts {
			parts[i] = render(r.Index(i).Interface(), jsonMode, true, depth-1)
			if jsonMode && parts[i] == "undefined" {
				parts[i] = "null"
			}
		}
		if jsonMode {
			return "[" + strings.Join(parts, ",") + "]"
		}
		return "[ " + strings.Join(parts, ", ") + " ]"
	case reflect.Map:
		if r.Len() == 0 {
			return "{}"
		}
		if !jsonMode && depth < 0 {
			return "[Object]"
		}
	}
	return fmt.Sprint(v)
}

func (c *Console) Format(args ...any) string {
	if len(args) == 0 {
		return ""
	}
	out := make([]string, 0, len(args))
	first, ok := args[0].(string)
	if !ok {
		for _, a := range args {
			out = append(out, render(a, false, false, c.profile.Depth))
		}
		return strings.Join(out, " ")
	}
	var b strings.Builder
	next := 1
	for i := 0; i < len(first); i++ {
		if first[i] == '%' && i+1 < len(first) {
			code := first[i+1]
			if code == '%' {
				b.WriteByte('%')
				i++
				continue
			}
			if next < len(args) && (code == 's' || code == 'j' || code == 'd' || code == 'i' || code == 'f' || code == 'o' || code == 'O') {
				b.WriteString(render(args[next], code == 'j', false, c.profile.Depth))
				next++
				i++
				continue
			}
		}
		b.WriteByte(first[i])
	}
	out = append(out, b.String())
	for ; next < len(args); next++ {
		out = append(out, render(args[next], false, false, c.profile.Depth))
	}
	return strings.Join(out, " ")
}

func (c *Console) Error(args ...any) {
	_, _ = io.WriteString(c.stderr, c.Format(args...)+"\n")
}
