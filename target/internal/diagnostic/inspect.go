package diagnostic

import (
	"io/fs"
	"math"
	"reflect"
	"strconv"
	"strings"
	"theseus.local/licensechecker/model"
)

type inspection struct {
	depth                     int
	unlimited, hidden, colors bool
	maxArray                  int
	breakLength               int
	seen                      map[any]bool
}

func defaultInspection() *inspection {
	return &inspection{depth: 2, maxArray: 100, breakLength: 60, seen: make(map[any]bool)}
}

func (l *Logger) inspection(colors bool) *inspection {
	i := defaultInspection()
	i.colors = colors
	if v, ok := l.options["depth"]; ok {
		if v.Kind() == model.NullKind {
			i.unlimited = true
		} else if !math.IsNaN(v.Number()) && !math.IsInf(v.Number(), 0) {
			i.depth = int(v.Number())
		} else if math.IsInf(v.Number(), 1) {
			i.unlimited = true
		}
	}
	if v, ok := l.options["showHidden"]; ok {
		i.hidden = model.Truthy(v)
	}
	if v, ok := l.options["maxArrayLength"]; ok {
		if v.Kind() == model.NullKind || math.IsInf(v.Number(), 1) {
			i.maxArray = -1
		} else if !math.IsNaN(v.Number()) {
			i.maxArray = max(0, int(v.Number()))
		}
	}
	if v, ok := l.options["breakLength"]; ok && !math.IsNaN(v.Number()) && !math.IsInf(v.Number(), 0) {
		i.breakLength = int(v.Number())
	}
	return i
}

func (i *inspection) color(s, code string) string {
	if i.colors {
		return "\x1b[" + code + "m" + s + "\x1b[39m"
	}
	return s
}

func (i *inspection) properties(o *model.Object, depth int) []string {
	var parts []string
	for _, k := range o.Keys() {
		parts = append(parts, strconv.Quote(k)+": "+i.value(o.Get(k), depth))
	}
	return parts
}

func (i *inspection) group(open, close string, parts []string) string {
	if len(parts) == 0 {
		return open + close
	}
	s := open + " " + strings.Join(parts, ", ") + " " + close
	if len(s) > i.breakLength {
		return open + "\n  " + strings.ReplaceAll(strings.Join(parts, ",\n"), "\n", "\n  ") + "\n" + close
	}
	return s
}

func (i *inspection) value(v model.Value, depth int) string {
	var identity any
	switch v.Kind() {
	case model.ObjectKind:
		identity = v.Object()
	case model.ArrayKind:
		identity = v.Array()
	case model.ErrorKind:
		identity = v.Error()
	case model.FunctionKind:
		identity = v.Function()
	}
	if identity != nil {
		if i.seen[identity] {
			return i.color("[Circular]", "36")
		}
		if !i.unlimited && depth < 0 {
			if v.Kind() == model.ArrayKind {
				return i.color("[Array]", "36")
			}
			return i.color("[Object]", "36")
		}
		i.seen[identity] = true
		defer delete(i.seen, identity)
	}
	switch v.Kind() {
	case model.ObjectKind:
		return i.group("{", "}", i.properties(v.Object(), depth-1))
	case model.ArrayKind:
		a := v.Array()
		if a == nil {
			return "[]"
		}
		var parts []string
		n := len(a.Elements)
		if i.maxArray >= 0 {
			n = min(n, i.maxArray)
		}
		for _, x := range a.Elements[:n] {
			parts = append(parts, i.value(x, depth-1))
		}
		if n < len(a.Elements) {
			parts = append(parts, "... "+strconv.Itoa(len(a.Elements)-n)+" more items")
		}
		parts = append(parts, i.properties(a.Properties, depth-1)...)
		if i.hidden {
			parts = append(parts, "[length]: "+strconv.Itoa(len(a.Elements)))
		}
		return i.group("[", "]", parts)
	case model.ErrorKind:
		e := v.Error()
		if e == nil {
			return "Error"
		}
		parts := i.properties(e.Properties, depth-1)
		if i.hidden {
			parts = append(parts, "[message]: "+strconv.Quote(e.Message))
		}
		s := "Error: " + e.Message
		if len(parts) > 0 {
			s += " " + i.group("{", "}", parts)
		}
		return s
	case model.FunctionKind:
		f := v.Function()
		if f == nil {
			return "[Function]"
		}
		return "[Function: " + f.Display + "] " + i.group("{", "}", i.properties(f.Properties, depth-1))
	case model.StringKind:
		return i.color(strconv.Quote(v.String()), "32")
	case model.NumberKind, model.BoolKind:
		s, _ := model.ToString(v)
		return i.color(s, "33")
	case model.UndefinedKind:
		return i.color("undefined", "90")
	case model.NullKind:
		return i.color("null", "1")
	}
	return "undefined"
}

// DiagnosticProperties and DiagnosticHidden are optional error capabilities.
// Hidden data is not treated as enumerable and is shown only when requested.
type DiagnosticProperties interface{ DiagnosticProperties() *model.Object }
type DiagnosticHidden interface{ DiagnosticHidden() *model.Object }

func inspectError(err error, i *inspection) string {
	return errorDetail(err, i, make(map[error]bool))
}

func comparableError(err error) bool { return reflect.TypeOf(err).Comparable() }

func errorDetail(err error, i *inspection, seen map[error]bool) string {
	if err == nil {
		return "null"
	}
	// All standard and model errors are comparable; custom value errors may not be.
	// Use reflection's comparability guard rather than panicking on such values.
	if comparableError(err) {
		if seen[err] {
			return "[Circular]"
		}
		seen[err] = true
		defer delete(seen, err)
	}
	s := "Error: " + err.Error()
	var fields []string
	switch e := err.(type) {
	case *model.Fault:
		if e.Kind != "" {
			fields = append(fields, "kind: "+strconv.Quote(e.Kind))
		}
		for _, f := range []struct{ k, v string }{{"stage", e.Stage}, {"operation", e.Operation}, {"path", e.Path}} {
			if f.v != "" {
				fields = append(fields, f.k+": "+strconv.Quote(f.v))
			}
		}
	case *fs.PathError:
		fields = append(fields, "operation: "+strconv.Quote(e.Op), "path: "+strconv.Quote(e.Path))
	}
	if p, ok := err.(DiagnosticProperties); ok {
		fields = append(fields, i.properties(p.DiagnosticProperties(), i.depth)...)
	}
	if i.hidden {
		if p, ok := err.(DiagnosticHidden); ok {
			fields = append(fields, i.properties(p.DiagnosticHidden(), i.depth)...)
		}
		fields = append(fields, "[message]: "+strconv.Quote(err.Error()))
	}
	if u, ok := err.(interface{ Unwrap() error }); ok && u.Unwrap() != nil {
		if !i.unlimited && i.depth < 0 {
			fields = append(fields, "cause: [Object]")
		} else {
			child := *i
			child.depth--
			fields = append(fields, "cause: "+errorDetail(u.Unwrap(), &child, seen))
		}
	}
	if len(fields) > 0 {
		s += " " + i.group("{", "}", fields)
	}
	return s
}
