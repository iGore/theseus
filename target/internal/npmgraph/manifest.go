package npmgraph

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"theseus/license-checker/internal/jsvalue"
)

func stripReaderBOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
}

func stripSafeJSONBOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
}

var embeddedStart = regexp.MustCompile(`(?m)^/\*\*package(?:\s|$)`)
var embeddedEnd = regexp.MustCompile(`(?m)\*\*/$`)
var embeddedStars = regexp.MustCompile(`(?m)^\s*\*`)

func readEmbeddedPackage(dir string) (jsvalue.Value, error) {
	b, err := os.ReadFile(filepath.Join(dir, "index.js"))
	if err != nil {
		return jsvalue.Undefined, err
	}
	return parseEmbeddedPackage(b)
}

func parseEmbeddedPackage(b []byte) (jsvalue.Value, error) {
	start := embeddedStart.FindIndex(b)
	if start == nil {
		return jsvalue.Undefined, errors.New("embedded package missing")
	}
	remaining := b[start[1]:]
	end := embeddedEnd.FindIndex(remaining)
	if end == nil {
		return jsvalue.Undefined, errors.New("embedded package missing")
	}
	text := embeddedStars.ReplaceAll(remaining[:end[0]], nil)
	text = stripSafeJSONBOM(text)
	if !json.Valid(text) {
		return jsvalue.Undefined, errors.New("invalid embedded package")
	}
	return jsvalue.DecodeJSONValue(text), nil
}

type ManifestParseError struct {
	File  string
	Cause error
}

func (e *ManifestParseError) Error() string {
	return "EJSONPARSE: Failed to parse json\n" + e.Cause.Error()
}

func readManifest(dir string) (jsvalue.Value, error) {
	filename := filepath.Join(dir, "package.json")
	b, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			if v, e := readEmbeddedPackage(dir); e == nil && jsvalue.Truthy(v) {
				return v, nil
			}
		}
		return jsvalue.Undefined, err
	}
	text := stripSafeJSONBOM(stripReaderBOM(b))
	if json.Valid(text) {
		return jsvalue.DecodeJSONValue(text), nil
	}
	if v, e := parseEmbeddedPackage(b); e == nil && jsvalue.Truthy(v) {
		return v, nil
	}
	var raw any
	err = json.Unmarshal(text, &raw)
	if err == nil {
		err = fmt.Errorf("invalid JSON")
	}
	return jsvalue.Undefined, &ManifestParseError{File: filename, Cause: err}
}

type fatalExtrasError struct{ cause error }

func (e *fatalExtrasError) Error() string { return e.cause.Error() }
func (e *fatalExtrasError) Unwrap() error { return e.cause }

func normalizeManifest(dir string, engines ...SPDX) (jsvalue.Value, error) {
	v, err := readManifest(dir)
	if err != nil {
		return jsvalue.Undefined, err
	}
	normalizationValue := v
	if v.Kind == jsvalue.Array {
		properties := jsvalue.NewObject()
		for i, item := range v.Data.([]jsvalue.Value) {
			properties.DefineOwn(strconv.Itoa(i), item)
		}
		v.Properties = properties
		normalizationValue = jsvalue.NewValue(properties)
	} else if v.Kind != jsvalue.ObjectKind && v.Kind != jsvalue.Null && v.Kind != jsvalue.UndefinedKind {
		// Non-null primitives are boxed by JavaScript for property reads; their
		// temporary writes do not replace the original primitive result.
		normalizationValue = jsvalue.NewValue(jsvalue.NewObject())
	}
	if err := runExtras(normalizationValue, dir); err != nil {
		if strings.HasPrefix(err.Error(), "TypeError:") {
			return jsvalue.Undefined, &fatalExtrasError{cause: err}
		}
		return jsvalue.Undefined, err
	}
	if m, ok := normalizationValue.Data.(*jsvalue.Object); ok {
		if err := finalizeManifest(m, engines...); err != nil {
			return jsvalue.Undefined, err
		}
	}
	return v, nil
}

type RootManifest struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	License              any               `json:"license"`
	Licenses             []any             `json:"licenses"`
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	Fields               map[string]any    `json:"-"`
	OrderedFields        map[string]any    `json:"-"`
	FieldOrder           []string          `json:"-"`
	DependencyOrder      []string          `json:"-"`
	OptionalOrder        []string          `json:"-"`
	DevOrder             []string          `json:"-"`
	PeerOrder            []string          `json:"-"`
}

func jsonObjectOrder(data []byte) ([]string, map[string]json.RawMessage) {
	d := json.NewDecoder(bytes.NewReader(data))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, nil
	}
	var order []string
	fields := make(map[string]json.RawMessage)
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return nil, nil
		}
		var raw json.RawMessage
		if d.Decode(&raw) != nil {
			return nil, nil
		}
		name, ok := key.(string)
		if !ok {
			return nil, nil
		}
		if _, exists := fields[name]; !exists {
			order = append(order, name)
		}
		fields[name] = raw
	}
	return order, fields
}

func decodeRootManifest(data []byte) (RootManifest, error) {
	var m RootManifest
	err := json.Unmarshal(data, &m)
	if err == nil {
		err = json.Unmarshal(data, &m.Fields)
		if err == nil {
			var fields map[string]json.RawMessage
			m.FieldOrder, fields = jsonObjectOrder(data)
			m.DependencyOrder, _ = jsonObjectOrder(fields["dependencies"])
			m.OptionalOrder, _ = jsonObjectOrder(fields["optionalDependencies"])
			m.DevOrder, _ = jsonObjectOrder(fields["devDependencies"])
			m.PeerOrder, _ = jsonObjectOrder(fields["peerDependencies"])
		}
	}
	return m, err
}
func ReadRootManifest(dir string) (RootManifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return RootManifest{}, err
	}
	return decodeRootManifest(data)
}
