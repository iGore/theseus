// Package customformat implements configuration loading and ordered projection.
package customformat

import (
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

// Reader is the loader's minimal cwd-relative filesystem contract.
type Reader interface{ ReadFile(string) ([]byte, error) }

// Loader returns configuration errors as ordinary truthy values.
type Loader struct{ fs Reader }

// New binds the filesystem without reading or defaulting configuration.
func New(fs Reader) *Loader { return &Loader{fs: fs} }

// DecodeJSON exposes the shared decoder for normalizer construction.
func DecodeJSON(b []byte) (model.Value, error) { return orderedjson.DecodeJSON(b) }

// Load parses any JSON value. Read/parse errors do not enter a terminal channel.
func (l *Loader) Load(path model.Value) model.Value {
	if path.Kind() != model.StringKind {
		return model.ErrorValueFromFault(&model.Fault{Kind: "Type", Stage: "configuration", Operation: "path", Message: "did not specify a path"})
	}
	b, err := l.fs.ReadFile(path.String())
	if err != nil {
		return errorValue("IO", "readFile", path.String(), err)
	}
	v, err := DecodeJSON(b)
	if err != nil {
		return errorValue("Parse", "JSON.parse", path.String(), err)
	}
	return v
}

func errorValue(kind, operation, path string, cause error) model.Value {
	return model.ErrorValueFromFault(&model.Fault{Kind: kind, Stage: "configuration", Operation: operation, Path: path, Cause: cause})
}

// Replace mutates the original options before downstream policy/resolution.
// Falsy customPath leaves direct configuration unchanged, including null.
func (l *Loader) Replace(options *model.Object) model.Value {
	if path := options.OrdinaryGet("customPath"); model.Truthy(path) {
		options.OrdinarySet("customFormat", l.Load(path))
	}
	return options.OrdinaryGet("customFormat")
}

// Projector gates individual writes, never filters an already-built record.
type Projector struct{}

// Include excludes only strict false and preserves null property-access failure.
func (Projector) Include(format model.Value, key string) (bool, error) {
	if format.Kind() == model.UndefinedKind {
		return true, nil
	}
	v, err := model.Property(format, key)
	if err != nil {
		return false, err
	}
	return !model.StrictEqual(v, model.Bool(false)), nil
}

// Project copies truthy normalized strings, defaults falsy properties unchanged,
// and leaves truthy nonstrings alone. node is the normalized metadata view.
func (p Projector) Project(format model.Value, node model.PropertyView, record *model.Object) error {
	if !model.Truthy(format) {
		return nil
	}
	keys, err := model.OwnKeys(format)
	if err != nil {
		return err
	}
	for _, key := range keys {
		include, err := p.Include(format, key)
		if err != nil {
			return err
		}
		if !include {
			continue
		}
		v := node.OrdinaryGet(key)
		if model.Truthy(v) {
			if v.Kind() == model.StringKind {
				record.OrdinarySet(key, v)
			}
			continue
		}
		v, err = model.Property(format, key)
		if err != nil {
			return err
		}
		record.OrdinarySet(key, v)
	}
	return nil
}
