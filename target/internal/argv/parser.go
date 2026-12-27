package argv

import (
	"os"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

type Parser struct {
	cwd          string
	homeLookup   func() string
	capability   jsvalue.Value
	debug        Debug
	singlesBuilt bool
	ProcessArgs  []string
}

func NewParser(cwd string, homeLookup func() string, capability jsvalue.Value, parserDebug Debug) *Parser {
	return &Parser{cwd: cwd, homeLookup: homeLookup, capability: capability, debug: parserDebug, ProcessArgs: append([]string{"go-runtime"}, os.Args...)}
}

type RawResult struct {
	Data                     *jsvalue.Object
	Remain, Cooked, Original []string
}

var optionNames = []string{"production", "development", "json", "csv", "csvComponentPrefix", "markdown", "out", "unknown", "onlyunknown", "version", "color", "start", "help", "relativeLicensePath", "exclude", "customPath", "customFormat", "files", "summary", "failOn", "onlyAllow", "direct", "packages", "excludePackages", "excludePrivatePackages"}

func (p *Parser) Raw(args []string) RawResult {
	if args == nil {
		args = p.ProcessArgs
	}
	if p.debug != nil {
		types := jsvalue.NewObject()
		for _, k := range optionNames {
			types.Set(k, jsvalue.NewValue(optionTypes[k]))
		}
		short := jsvalue.NewObject()
		short.Set("v", jsvalue.NewValue("--version"))
		short.Set("h", jsvalue.NewValue("--help"))
		p.debug(types, short, args, 2)
	}
	tail := []string{}
	if len(args) > 2 {
		tail = append(tail, args[2:]...)
	}
	r := p.ParseTokens(tail)
	CleanValues(r.Data, Context{CWD: p.cwd, Home: p.homeLookup, Debug: p.debug})
	meta := jsvalue.NewObject()
	toValues := func(s []string) jsvalue.Value {
		a := make([]jsvalue.Value, len(s))
		for i, v := range s {
			a[i] = jsvalue.NewValue(v)
		}
		return jsvalue.NewValue(a)
	}
	meta.Set("remain", toValues(r.Remain))
	meta.Set("cooked", toValues(r.Cooked))
	meta.Set("original", toValues(tail))
	meta.SetHidden("toString", jsvalue.NewValue(func(receiver *jsvalue.Object) string {
		current, _ := receiver.Get("original")
		values := current.Data.([]jsvalue.Value)
		parts := make([]string, len(values))
		for i, v := range values {
			parts[i] = jsvalue.ToString(v)
		}
		return ArgvString(parts)
	}))
	r.Data.Set("argv", jsvalue.NewValue(meta))
	return RawResult{Data: r.Data, Remain: r.Remain, Cooked: r.Cooked, Original: tail}
}

type TokenResult struct {
	Data   *jsvalue.Object
	Cooked []string
	Remain []string
}

func (p *Parser) ParseTokens(tail []string) TokenResult {
	cooked := append([]string{}, tail...)
	remain := []string{}
	data := jsvalue.NewObject()
	debug := p.debug
	if debug == nil {
		debug = func(...any) {}
	}
	debug("parse", cooked, data, remain)
	abbrevs := BuildAbbreviations(optionNames)
	for i := 0; i < len(cooked); i++ {
		arg := cooked[i]
		debug("arg", arg)
		if IsTerminator(arg) {
			remain = append(remain, cooked[i+1:]...)
			cooked[i] = "--"
			break
		}
		if len(arg) <= 1 || arg[0] != '-' {
			remain = append(remain, arg)
			continue
		}
		name, suffix, hadEq := SplitEquals(arg)
		if hadEq {
			cooked = append(cooked[:i+1], append([]string{suffix}, cooked[i+1:]...)...)
			cooked[i] = name
			arg = name
		}
		bare := strings.TrimLeft(arg, "-")
		exact := abbrevs[bare] == bare && bare != ""
		if !p.singlesBuilt && !exact && bare != "h" && bare != "v" {
			p.singlesBuilt = true
			singles := jsvalue.NewObject()
			singles.Set("v", jsvalue.NewValue(true))
			singles.Set("h", jsvalue.NewValue(true))
			debug("shorthand singles", singles)
		}
		short := ResolveShorthand(arg, abbrevs)
		var sh any = jsvalue.Undefined
		if exact {
			sh = nil
		}
		if short != nil {
			sh = short
		}
		debug("arg=%j shRes=%j", arg, sh)
		if short != nil {
			debug(arg, short)
			cooked = append(cooked[:i], append(append([]string{}, short...), cooked[i+1:]...)...)
			if len(short) == 0 {
				i--
				continue
			}
			if arg != short[0] {
				i--
				continue
			}
		}
		name, neg, present := StripNegations(strings.TrimLeft(arg, "-"))
		if a, ok := abbrevs[name]; ok {
			name = a
		}
		kind, known := optionTypes[name]
		own := false
		for _, k := range data.OwnKeys() {
			if k == name {
				own = true
				break
			}
		}
		isArray := !known && own
		boolean := present || kind == "Boolean" || (!known && !hadEq)
		if !known {
			if _, inherited := jsvalue.NewObject().Get(name); inherited && !present {
				boolean = false
			}
		}
		var val jsvalue.Value
		hasNext := i+1 < len(cooked)
		next := ""
		if hasNext {
			next = cooked[i+1]
		}
		if boolean {
			b := !neg
			if hasNext && (next == "true" || next == "false") {
				b = next == "true"
				if neg {
					b = !b
				}
				i++
			}
			val = jsvalue.NewValue(b)
		} else {
			if kind == "String" {
				if !hasNext {
					next = ""
					hasNext = true
				} else if len(next) > 1 && next[0] == '-' && (next[1] != '-' || len(next) > 2 && next[2] != '-') {
					next = ""
					i--
				}
			}
			if hasNext && IsTerminator(next) {
				hasNext = false
				i--
			}
			if hasNext {
				val = jsvalue.NewValue(next)
			} else {
				val = jsvalue.NewValue(true)
			}
			i++
		}
		if isArray {
			old, _ := data.Get(name)
			var values []jsvalue.Value
			if old.Kind == jsvalue.Array {
				values = old.Data.([]jsvalue.Value)
			} else {
				values = []jsvalue.Value{old}
			}
			data.Set(name, jsvalue.NewValue(append(values, val)))
		} else {
			data.Set(name, val)
		}
	}
	return TokenResult{Data: data, Cooked: cooked, Remain: remain}
}
