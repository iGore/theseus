package customfmt

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"theseus/license-checker/internal/jsvalue"
)

type ReadFile func(string) ([]byte, error)

type Loader struct{ readFile ReadFile }

func New(readFile ReadFile) *Loader { return &Loader{readFile: readFile} }

func (l *Loader) SelectFormat(options *jsvalue.Object) (jsvalue.Value, bool) {
	path, _ := options.Get("customPath")
	if jsvalue.Truthy(path) {
		options.Set("customFormat", l.ParseJSON(path))
	}
	return options.Get("customFormat")
}

func (l *Loader) ParseJSON(path jsvalue.Value) jsvalue.Value {
	if path.Kind != jsvalue.String {
		return jsvalue.NewErrorValue("Error", "did not specify a path")
	}
	name := path.Data.(string)
	data, err := l.readFile(name)
	if err != nil {
		return jsvalue.MapReadError(name, err)
	}
	return jsvalue.DecodeJSONValue(data)
}

func LoadFormat(path string) (*jsvalue.Object, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.UseNumber()
	v, err := readValue(d)
	if err != nil {
		return nil, err
	}
	if _, err = d.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("extra JSON value")
		}
		return nil, err
	}
	o, ok := v.Data.(*jsvalue.Object)
	if !ok || v.Kind != jsvalue.ObjectKind {
		return nil, errors.New("format must be an object")
	}
	return o, nil
}

func readValue(d *json.Decoder) (jsvalue.Value, error) {
	t, err := d.Token()
	if err != nil {
		return jsvalue.Undefined, err
	}
	switch v := t.(type) {
	case json.Delim:
		switch v {
		case '{':
			o := jsvalue.NewObject()
			for d.More() {
				key, e := d.Token()
				if e != nil {
					return jsvalue.Undefined, e
				}
				item, e := readValue(d)
				if e != nil {
					return jsvalue.Undefined, e
				}
				o.Set(key.(string), item)
			}
			_, err = d.Token()
			return jsvalue.NewValue(o), err
		case '[':
			a := []jsvalue.Value{}
			for d.More() {
				item, e := readValue(d)
				if e != nil {
					return jsvalue.Undefined, e
				}
				a = append(a, item)
			}
			_, err = d.Token()
			return jsvalue.NewValue(a), err
		}
	case json.Number:
		n, e := v.Float64()
		return jsvalue.NewValue(n), e
	default:
		return jsvalue.NewValue(v), nil
	}
	return jsvalue.Undefined, errors.New("unexpected delimiter")
}
