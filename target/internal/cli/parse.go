package cli

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	j "theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/termstyle"
)

type Invocation struct {
	Argv                 []string
	Cwd, Home            string
	PID                  int
	Env                  map[string]string
	EnvOrder             []string
	StdoutTTY, StderrTTY bool
	Debug                func(...j.Value)
	State                *termstyle.State
}
type RawResult struct {
	Data                     *j.Object
	Remain, Cooked, Original []string
}

var orderedOptions = []string{"production", "development", "json", "csv", "csvComponentPrefix", "markdown", "out", "unknown", "onlyunknown", "version", "color", "start", "help", "relativeLicensePath", "exclude", "customPath", "customFormat", "files", "summary", "failOn", "onlyAllow", "direct", "packages", "excludePackages", "excludePrivatePackages"}

func valuesOf(ss []string) j.Value {
	v := make([]j.Value, len(ss))
	for i, s := range ss {
		v[i] = j.String(s)
	}
	return j.Array(v)
}
func (r RawResult) ArgvString() string {
	p := make([]string, len(r.Original))
	for i, s := range r.Original {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(s)
		p[i] = strings.TrimSuffix(b.String(), "\n")
	}
	return strings.Join(p, " ")
}

var stringOption = regexp.MustCompile(`^-{1,2}[^-]+`)

func ParseRaw(inv Invocation) RawResult {
	debug := inv.Debug
	if !DebugEnabled(inv.Env) {
		debug = nil
	}
	c := Context{Cwd: inv.Cwd, Home: inv.Home, Debug: debug}
	types := j.NewObject()
	for _, key := range orderedOptions {
		types.Set(key, descriptor(optionKinds[key]))
	}
	shorts := j.NewObject()
	shorts.Set("v", valuesOf([]string{"--version"}))
	shorts.Set("h", valuesOf([]string{"--help"}))
	emit(c, j.ObjectValue(types), j.ObjectValue(shorts), valuesOf(inv.Argv), j.Number(2))
	args := []string{}
	if len(inv.Argv) > 2 {
		args = append(args, inv.Argv[2:]...)
	}
	original := append([]string{}, args...)
	data := j.NewObject()
	remain := []string{}
	names := make([]string, 0, len(optionKinds))
	for k := range optionKinds {
		names = append(names, k)
	}
	abbr := Abbreviations(names)
	emit(c, j.String("parse"), valuesOf(args), j.ObjectValue(data), valuesOf(remain))
	singlesDone := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		emit(c, j.String("arg"), j.String(arg))
		if len(arg) >= 2 && strings.Trim(arg, "-") == "" {
			remain = append(remain, args[i+1:]...)
			args[i] = "--"
			break
		}
		if !strings.HasPrefix(arg, "-") || len(arg) == 1 {
			remain = append(remain, arg)
			continue
		}
		hadEq := false
		if at := strings.IndexByte(arg, '='); at >= 0 {
			hadEq = true
			args = append(args[:i+1], append([]string{arg[at+1:]}, args[i+1:]...)...)
			arg = arg[:at]
			args[i] = arg
		}
		if !singlesDone && abbr[strings.TrimLeft(arg, "-")] != strings.TrimLeft(arg, "-") && strings.TrimLeft(arg, "-") != "v" && strings.TrimLeft(arg, "-") != "h" {
			singlesDone = true
			singles := j.NewObject()
			singles.Set("v", j.Bool(true))
			singles.Set("h", j.Bool(true))
			emit(c, j.String("shorthand singles"), j.ObjectValue(singles))
		}
		sh := ResolveShorthand(arg, names)
		shValue := j.Null()
		if sh == nil && abbr[strings.TrimLeft(arg, "-")] == "" {
			shValue = j.Undefined()
		}
		if sh != nil {
			shValue = valuesOf(sh)
		}
		emit(c, j.String("arg=%j shRes=%j"), j.String(arg), shValue)
		if sh != nil {
			emit(c, j.String(arg), shValue)
		}
		if sh != nil {
			args = append(args[:i], append(sh, args[i+1:]...)...)
			if len(sh) == 0 {
				i--
				continue
			}
			if arg != sh[0] {
				i--
				continue
			}
		}
		arg = strings.TrimLeft(arg, "-")
		neg, hasNeg := false, false
		for len(arg) >= 3 && strings.EqualFold(arg[:3], "no-") {
			neg = !neg
			hasNeg = true
			arg = arg[3:]
		}
		if a := abbr[arg]; a != "" {
			arg = a
		}
		kind, known := optionKinds[arg]
		la := ""
		hasLa := i+1 < len(args)
		if hasLa {
			la = args[i+1]
		}
		var v j.Value
		isBool := hasNeg || kind == Boolean || (!known && !hadEq)
		if isBool {
			b := !neg
			if hasLa && (la == "true" || la == "false") {
				b = la == "true"
				if neg {
					b = !b
				}
				i++
			}
			v = j.Bool(b)
		} else {
			if kind == String && !hasLa {
				la = ""
				hasLa = true
			}
			if kind == String && hasLa && stringOption.MatchString(la) {
				la = ""
				hasLa = true
				i--
			}
			if hasLa && len(la) >= 2 && strings.Trim(la, "-") == "" {
				hasLa = false
				i--
			}
			if hasLa {
				v = j.String(la)
			} else {
				v = j.Bool(true)
			}
			i++
		}
		if old, ok := data.Get(arg); ok && !known {
			if old.Kind != j.ArrayKind {
				old = j.Array([]j.Value{old})
			}
			old.Array = append(old.Array, v)
			data.Set(arg, old)
		} else {
			data.Set(arg, v)
		}
	}
	CleanValues(data, c)
	meta := j.NewObject()
	toArray := func(ss []string) j.Value {
		values := make([]j.Value, len(ss))
		for i, s := range ss {
			values[i] = j.String(s)
		}
		return j.Array(values)
	}
	meta.Set("remain", toArray(remain))
	meta.Set("cooked", toArray(args))
	meta.Set("original", toArray(original))
	f := j.Function("toString")
	f.Call = func() j.Value { return j.String((RawResult{Original: original}).ArgvString()) }
	meta.SetHidden("toString", f)
	data.Set("argv", j.ObjectValue(meta))
	return RawResult{data, remain, args, original}
}

// Options carries insertion-ordered normalized properties across stages.
type Options = *j.Object

func Clean(raw RawResult) Options { raw.Data.Delete("argv"); return raw.Data }

func Parse(inv Invocation) Options {
	state := inv.State
	if state == nil {
		s := termstyle.NewState(inv.Argv, inv.Env, inv.StdoutTTY, inv.StderrTTY)
		state = &s
	}
	return Defaults(Clean(ParseRaw(inv)), inv.Cwd, state.Stdout.Capability)
}
