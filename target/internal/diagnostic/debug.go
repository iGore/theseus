package diagnostic

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"theseus.local/licensechecker/model"
	"time"
	"unicode"
)

func (l *Logger) enabled(namespace string) bool {
	included := false
	for _, s := range strings.FieldsFunc(l.env.Env["DEBUG"], func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
		exclude := strings.HasPrefix(s, "-")
		s = strings.TrimPrefix(s, "-")
		// debug 3.1.0 preserves regular expression metacharacters in selectors.
		r, err := regexp.Compile("^(?:" + strings.ReplaceAll(s, "*", ".*?") + ")$")
		if err != nil || !r.MatchString(namespace) {
			continue
		}
		if exclude {
			return false
		}
		included = true
	}
	return included
}

// DebugLog forwards resolver messages and scan events to the log namespace on
// stdout, irrespective of the selected report mode or delivery destination.
func (l *Logger) DebugLog(format string, values ...model.Value) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.enabled("license-checker:log") {
		return nil
	}
	// debug@3.1.0 probes stderr even when the application overrides log to
	// console.log/stdout. Do not infer presentation from the report stream.
	colors := l.useColors(l.env.StderrTTY)
	s, err := l.format(format, values, l.inspection(colors))
	if err != nil {
		return err
	}
	return l.write(l.env.Stdout, "stdout", l.decorate("license-checker:log", s, colors))
}

// DebugError emits the surviving callback error before completion. Disabled
// namespaces do not inspect the error, call the clock or write either stream.
func (l *Logger) DebugError(err error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.enabled("license-checker:error") {
		return nil
	}
	colors := l.useColors(l.env.StderrTTY)
	return l.write(l.env.Stderr, "stderr", l.decorate("license-checker:error", inspectError(err, l.inspection(colors)), colors))
}

func (l *Logger) useColors(tty bool) bool {
	if v, ok := l.options["colors"]; ok {
		return model.Truthy(v)
	}
	return tty
}

func (l *Logger) decorate(namespace, s string, colors bool) string {
	now := l.env.Clock()
	elapsed := time.Duration(0)
	if prev, ok := l.last[namespace]; ok {
		elapsed = now.Sub(prev)
	}
	l.last[namespace] = now
	if colors {
		// debug's stable namespace hash and basic six-color palette.
		var hash int32
		for _, u := range model.NewJSString(namespace).Units() {
			hash = hash*31 + int32(u)
		}
		n := int64(hash)
		if n < 0 {
			n = -n
		}
		palette := []int{6, 2, 3, 4, 5, 1}
		code := "\x1b[3" + strconv.Itoa(palette[n%int64(len(palette))])
		prefix := "  " + code + ";1m" + namespace + " \x1b[0m"
		return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix) + " " + code + "m+" + humanize(elapsed) + "\x1b[0m\n"
	}
	date := ""
	if !model.Truthy(l.options["hideDate"]) {
		date = now.UTC().Format("2006-01-02T15:04:05.000Z") + " "
	}
	return date + namespace + " " + s + "\n"
}

func humanize(d time.Duration) string {
	ms := float64(d) / float64(time.Millisecond)
	for _, u := range []struct {
		n float64
		s string
	}{{86400000, "d"}, {3600000, "h"}, {60000, "m"}, {1000, "s"}} {
		if math.Abs(ms) >= u.n {
			return strconv.FormatFloat(math.Floor(ms/u.n+0.5), 'f', 0, 64) + u.s
		}
	}
	return strconv.FormatFloat(ms, 'f', -1, 64) + "ms"
}

func (l *Logger) format(format string, values []model.Value, i *inspection) (string, error) {
	var b strings.Builder
	n := 0
	for p := 0; p < len(format); p++ {
		if format[p] != '%' || p+1 == len(format) {
			b.WriteByte(format[p])
			continue
		}
		c := format[p+1]
		if c == '%' {
			b.WriteByte('%')
			p++
			continue
		}
		if n >= len(values) || !strings.ContainsRune("sdifjoO", rune(c)) {
			b.WriteByte('%')
			continue
		}
		v := values[n]
		n++
		p++
		s := ""
		switch c {
		case 's':
			var err error
			s, err = model.ToString(v)
			if err != nil {
				return "", err
			}
		case 'd', 'i', 'f':
			num, err := numericFormat(c, v)
			if err != nil {
				return "", err
			}
			s, _ = model.ToString(model.Number(num))
		case 'o', 'O':
			s = i.value(v, i.depth)
			if c == 'o' {
				var parts []string
				for _, line := range strings.Split(s, "\n") {
					parts = append(parts, strings.TrimSpace(line))
				}
				s = strings.Join(parts, " ")
			}
		case 'j':
			var ok bool
			s, ok = jsonValue(v, make(map[any]bool), false)
			if !ok {
				s = "[Circular]"
			}
		}
		b.WriteString(s)
	}
	for _, v := range values[n:] {
		b.WriteByte(' ')
		if v.Kind() == model.StringKind {
			b.WriteString(v.String())
		} else {
			b.WriteString(i.value(v, i.depth))
		}
	}
	return b.String(), nil
}

func numericFormat(c byte, v model.Value) (float64, error) {
	if c == 'd' {
		switch v.Kind() {
		case model.NumberKind:
			return v.Number(), nil
		case model.NullKind:
			return 0, nil
		case model.BoolKind:
			if v.Bool() {
				return 1, nil
			}
			return 0, nil
		}
	}
	s, err := model.ToString(v)
	if err != nil {
		return 0, err
	}
	if c == 'd' {
		return optionNumber(s), nil
	}
	s = model.NewJSString(s).Trim().String()
	pattern := `^[+-]?(?:Infinity|(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?)`
	if c == 'i' {
		pattern = `^[+-]?(?:0[xX][0-9a-fA-F]+|[0-9]+)`
	}
	r := regexp.MustCompile(pattern)
	s = r.FindString(s)
	if s == "" {
		return math.NaN(), nil
	}
	if c == 'f' {
		return optionNumber(s), nil
	}
	sign := 1.0
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	if strings.HasPrefix(strings.ToLower(s), "0x") {
		return sign * optionNumber(s), nil
	}
	n, e := strconv.ParseFloat(s, 64)
	if e != nil {
		return math.NaN(), nil
	}
	return sign * math.Trunc(n), nil
}

// jsonValue supplies util.format's %j without evaluating functions or losing
// ordered object keys. Circular graphs use the documented [Circular] marker.
func jsonValue(v model.Value, seen map[any]bool, array bool) (string, bool) {
	var id any
	switch v.Kind() {
	case model.ObjectKind:
		id = v.Object()
	case model.ArrayKind:
		id = v.Array()
	case model.ErrorKind:
		id = v.Error()
	}
	if id != nil {
		if seen[id] {
			return "", false
		}
		seen[id] = true
		defer delete(seen, id)
	}
	switch v.Kind() {
	case model.ObjectKind, model.ErrorKind:
		o := v.Object()
		if v.Kind() == model.ErrorKind && v.Error() != nil {
			o = v.Error().Properties
		}
		var parts []string
		for _, k := range o.Keys() {
			x := o.Get(k)
			if x.Kind() == model.UndefinedKind || x.Kind() == model.FunctionKind {
				continue
			}
			s, ok := jsonValue(x, seen, false)
			if !ok {
				return "", false
			}
			parts = append(parts, strconv.Quote(k)+":"+s)
		}
		return "{" + strings.Join(parts, ",") + "}", true
	case model.ArrayKind:
		var parts []string
		if a := v.Array(); a != nil {
			for _, x := range a.Elements {
				s, ok := jsonValue(x, seen, true)
				if !ok {
					return "", false
				}
				parts = append(parts, s)
			}
		}
		return "[" + strings.Join(parts, ",") + "]", true
	case model.StringKind:
		return strconv.Quote(v.String()), true
	case model.NumberKind:
		if math.IsNaN(v.Number()) || math.IsInf(v.Number(), 0) {
			return "null", true
		}
	case model.UndefinedKind, model.FunctionKind:
		if array {
			return "null", true
		}
		return "undefined", true
	}
	s, _ := model.ToString(v)
	return s, true
}
