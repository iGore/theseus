package argv

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

var CustomFormatDescriptor = jsvalue.NewObject()

type Debug func(...any)

type Context struct {
	CWD   string
	Home  func() string
	Debug Debug
}

var optionTypes = map[string]string{
	"production": "Boolean", "development": "Boolean", "json": "Boolean", "csv": "Boolean",
	"markdown": "Boolean", "unknown": "Boolean", "onlyunknown": "Boolean", "version": "Boolean",
	"color": "Boolean", "help": "Boolean", "relativeLicensePath": "Boolean", "summary": "Boolean",
	"direct": "Boolean", "excludePrivatePackages": "Boolean",
	"csvComponentPrefix": "String", "start": "String", "exclude": "String", "failOn": "String",
	"onlyAllow": "String", "packages": "String", "excludePackages": "String",
	"out": "path", "customPath": "path", "files": "path", "customFormat": "object",
}

func CleanValues(data *jsvalue.Object, ctx Context) {
	debug := ctx.Debug
	if debug == nil {
		debug = func(...any) {}
	}
	for _, k := range data.OwnKeys() {
		if k == "argv" {
			continue
		}
		original, _ := data.Get(k)
		isArray := original.Kind == jsvalue.Array
		vals := []jsvalue.Value{original}
		if isArray {
			vals = original.Data.([]jsvalue.Value)
		}
		kind, known := optionTypes[k]
		types := []any{false, true, nil, jsvalue.Function{Name: "String"}, jsvalue.Function{Name: "Array"}}
		if known {
			if kind == "object" {
				types = []any{CustomFormatDescriptor}
			} else {
				if kind == "String" || kind == "Boolean" {
					types = []any{jsvalue.Function{Name: kind}}
				} else {
					types = []any{kind}
				}
			}
		}
		debug("val=%j", vals)
		debug("types=", types)
		out := make([]jsvalue.Value, 0, len(vals))
		for _, val := range vals {
			if val.Kind == jsvalue.String {
				debug("string %j", val)
				s := strings.TrimSpace(strings.Trim(val.Data.(string), "\ufeff"))
				val = jsvalue.NewValue(s)
				if (!known && (s == "null" || s == "true" || s == "false")) || (kind == "Boolean" && (s == "true" || s == "false")) {
					switch s {
					case "null":
						val = jsvalue.NewValue(nil)
					case "true":
						val = jsvalue.NewValue(true)
					case "false":
						val = jsvalue.NewValue(false)
					}
					debug("jsonable %j", val)
				}
			}
			if !known {
				out = append(out, val)
				continue
			}
			d := jsvalue.NewObject()
			d.Set(k, val)
			var descriptor any = kind
			if kind == "String" || kind == "Boolean" {
				descriptor = jsvalue.Function{Name: kind}
			}
			if kind == "object" {
				descriptor = CustomFormatDescriptor
			}
			debug("prevalidated val", d, val, descriptor)
			valid := false
			result := val
			if kind == "object" && ValidateCustomFormat(val) {
				debug("Explicitly allowed %j", val)
				valid = true
			} else {
				names := []string{"String", "Boolean", "url", "Number", "path", "Stream", "Date"}
				i := 0
				current := val
				for ; i < len(names); i++ {
					debug("test type %j %j %j", k, current, names[i])
					if names[i] != kind {
						continue
					}
					switch kind {
					case "String":
						result = ValidateString(val)
						valid = true
					case "Boolean":
						result = ValidateBoolean(val)
						valid = true
					case "path":
						home := ""
						if ctx.Home != nil && val.Kind != jsvalue.Null && !(val.Kind == jsvalue.Boolean && val.Data.(bool)) {
							home = ctx.Home()
						}
						result, valid = ValidatePath(val, ctx.CWD, home)
					}
					current = result
					if valid {
						break
					}
				}
				var tested any = jsvalue.Undefined
				if i < len(names) && valid {
					tested = names[i]
				}
				debug("OK? %j (%j %j %j)", valid, k, result, tested)
			}
			if !valid {
				debug("invalid: "+k+"="+jsvalue.ToString(val), descriptor)
				continue
			}
			d.Set(k, result)
			debug("validated val", d, val, descriptor)
			out = append(out, result)
		}
		if len(out) == 0 && known {
			debug("VAL HAS NO LENGTH, DELETE IT", out, k, -1)
			data.Delete(k)
		} else if isArray {
			debug(isArray, original, out)
			data.Set(k, jsvalue.NewValue(out))
		} else if len(out) > 0 {
			data.Set(k, out[0])
		} else {
			data.Set(k, jsvalue.Undefined)
		}
		final, _ := data.Get(k)
		debug("k=%s val=%j", k, out, final)
	}
}

func ValidateCustomFormat(v jsvalue.Value) bool {
	if v.Kind != jsvalue.ObjectKind {
		return false
	}
	p, ok := v.Data.(*jsvalue.Object)
	return ok && p == CustomFormatDescriptor
}

func ValidateBoolean(v jsvalue.Value) jsvalue.Value {
	if v.Kind != jsvalue.String {
		return jsvalue.NewValue(jsvalue.Truthy(v))
	}
	s := strings.TrimSpace(strings.Trim(v.Data.(string), "\ufeff"))
	if s == "" {
		return jsvalue.NewValue(false)
	}
	if len(s) > 2 && s[0] == '0' && strings.ContainsRune("xXoObB", rune(s[1])) {
		n, ok := new(big.Int).SetString(s, 0)
		if ok {
			return jsvalue.NewValue(n.Sign() != 0)
		}
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(n) && (s != "Inf" && s != "+Inf" && s != "-Inf") {
		return jsvalue.NewValue(n != 0)
	}
	return jsvalue.NewValue(v.Data.(string) != "null" && v.Data.(string) != "false")
}

func ValidateString(v jsvalue.Value) jsvalue.Value {
	return jsvalue.NewValue(jsvalue.ToString(v))
}

func ValidatePath(v jsvalue.Value, cwd, home string) (jsvalue.Value, bool) {
	if v.Kind == jsvalue.Boolean && v.Data.(bool) {
		return jsvalue.Undefined, false
	}
	if v.Kind == jsvalue.Null {
		return v, true
	}
	return jsvalue.NewValue(ResolvePath(jsvalue.ToString(v), cwd, home)), true
}
