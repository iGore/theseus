package cli

import (
	"strconv"
	"strings"
	j "theseus/license-checker/internal/jsvalue"
)

type Kind uint8

const (
	Unknown Kind = iota
	Boolean
	String
	Path
	Object
)

type Context struct {
	Cwd, Home string
	Debug     func(...j.Value)
}

func emit(c Context, args ...j.Value) {
	if c.Debug != nil {
		c.Debug(args...)
	}
}
func descriptor(kind Kind) j.Value {
	switch kind {
	case Boolean:
		return j.Function("Boolean")
	case String:
		return j.Function("String")
	case Path:
		return j.PathObject()
	case Object:
		return j.ObjectValue(j.NewObject())
	}
	return j.Undefined()
}
func ValidateValue(key string, v j.Value, kind Kind, c Context) (j.Value, bool) {
	names := []string{"String", "Boolean", "url", "Number", "path", "Stream", "Date"}
	target := map[Kind]string{String: "String", Boolean: "Boolean", Path: "path"}[kind]
	result := j.Undefined()
	ok := false
	at := j.Undefined()
	for _, name := range names {
		emit(c, j.String("test type %j %j %j"), j.String(key), v, j.String(name))
		if target != name {
			continue
		}
		at = j.String(name)
		switch kind {
		case Boolean:
			if v.Kind == j.StringKind {
				s := strings.TrimSpace(v.Text)
				if s == "" {
					result = j.Bool(false)
				} else if n, e := strconv.ParseFloat(s, 64); e == nil {
					result = j.Bool(n != 0)
				} else if n, e := strconv.ParseInt(s, 0, 64); e == nil {
					result = j.Bool(n != 0)
				} else {
					result = j.Bool(v.Text != "false" && v.Text != "null")
				}
			} else {
				result = j.Bool(j.Truthy(v))
			}
			ok = true
		case String:
			result = j.String(j.ToString(v))
			ok = true
		case Path:
			if v.Kind == j.BooleanKind && v.Boolean {
				v = j.Undefined()
				break
			}
			if v.Kind == j.NullKind {
				result = j.Undefined()
				ok = true
			} else {
				result = j.String(ResolvePath(j.ToString(v), c.Cwd, c.Home))
				ok = true
			}
		}
		v = result
		if ok {
			break
		}
	}
	if !ok {
		at = j.Undefined()
	}
	emit(c, j.String("OK? %j (%j %j %j)"), j.Bool(ok), j.String(key), v, at)
	return result, ok
}

var _ = strings.TrimSpace
var optionKinds = map[string]Kind{"production": Boolean, "development": Boolean, "unknown": Boolean, "onlyunknown": Boolean, "json": Boolean, "csv": Boolean, "markdown": Boolean, "summary": Boolean, "color": Boolean, "relativeLicensePath": Boolean, "direct": Boolean, "excludePrivatePackages": Boolean, "help": Boolean, "version": Boolean, "start": String, "csvComponentPrefix": String, "exclude": String, "failOn": String, "onlyAllow": String, "packages": String, "excludePackages": String, "out": Path, "customPath": Path, "files": Path, "customFormat": Object}

func CleanValues(raw *j.Object, c Context) *j.Object {
	for _, k := range raw.Keys() {
		if k == "argv" {
			continue
		}
		v, _ := raw.Get(k)
		isArray := v.Kind == j.ArrayKind
		values := []j.Value{v}
		if isArray {
			values = v.Array
		}
		kind, known := optionKinds[k]
		types := []j.Value{}
		if known {
			types = []j.Value{descriptor(kind)}
		} else {
			types = []j.Value{j.Bool(false), j.Bool(true), j.Null(), j.Function("String"), j.Function("Array")}
		}
		emit(c, j.String("val=%j"), j.Array(values))
		emit(c, j.String("types="), j.Array(types))
		clean := []j.Value{}
		for _, x := range values {
			if x.Kind == j.StringKind {
				emit(c, j.String("string %j"), x)
				x.Text = strings.TrimSpace(x.Text)
				if kind == Boolean || !known {
					switch x.Text {
					case "true":
						x = j.Bool(true)
					case "false":
						x = j.Bool(false)
					case "null":
						if !known {
							x = j.Null()
						}
					}
					if x.Kind != j.StringKind {
						emit(c, j.String("jsonable %j"), x)
					}
				}
			}
			if known {
				d := j.NewObject()
				d.Set(k, x)
				emit(c, j.String("prevalidated val"), j.ObjectValue(d), x, descriptor(kind))
				v2, ok := ValidateValue(k, x, kind, c)
				if !ok {
					emit(c, j.String("invalid: "+k+"="+j.ToString(x)), descriptor(kind))
					continue
				}
				d.Set(k, v2)
				emit(c, j.String("validated val"), j.ObjectValue(d), x, descriptor(kind))
				x = v2
			}
			clean = append(clean, x)
		}
		if len(clean) == 0 && known {
			emit(c, j.String("VAL HAS NO LENGTH, DELETE IT"), j.Array(clean), j.String(k), j.Number(-1))
			raw.Delete(k)
		} else if isArray {
			emit(c, j.Bool(true), v, j.Array(clean))
			raw.Set(k, j.Array(clean))
		} else if len(clean) > 0 {
			raw.Set(k, clean[0])
		}
		final, ok := raw.Get(k)
		if !ok {
			final = j.Undefined()
		}
		emit(c, j.String("k=%s val=%j"), j.String(k), j.Array(clean), final)
	}
	return raw
}
