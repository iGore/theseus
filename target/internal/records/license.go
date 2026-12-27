package records

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
)

type EvidenceFS interface {
	Exists(path string) bool
	ReadFile(path string) ([]byte, error)
	ReadDir(path string) ([]string, error)
	Lstat(path string) (os.FileInfo, error)
}

type Classifier interface {
	Classify(jsvalue.Value) (jsvalue.Value, error)
}

func setRecordField(r *Record, key string, value any) {
	for i := range r.Fields {
		if r.Fields[i].Key == key {
			r.Fields[i].Value = value
			return
		}
	}
	index, err := strconv.ParseUint(key, 10, 32)
	if err == nil && index < 4294967295 && strconv.FormatUint(index, 10) == key {
		pos := 0
		for pos < len(r.Fields) {
			other, e := strconv.ParseUint(r.Fields[pos].Key, 10, 32)
			if e != nil || other >= 4294967295 || strconv.FormatUint(other, 10) != r.Fields[pos].Key || other > index {
				break
			}
			pos++
		}
		r.Fields = append(r.Fields, Field{})
		copy(r.Fields[pos+1:], r.Fields[pos:])
		r.Fields[pos] = Field{key, value}
		return
	}
	r.Fields = append(r.Fields, Field{key, value})
}

func recordValue(v jsvalue.Value) any {
	if v.Kind == jsvalue.UndefinedKind {
		return v
	}
	if v.Kind == jsvalue.Null {
		return nil
	}
	if v.Kind == jsvalue.Array {
		out := make([]any, 0, len(v.Data.([]jsvalue.Value)))
		for _, x := range v.Data.([]jsvalue.Value) {
			out = append(out, recordValue(x))
		}
		return out
	}
	return v.Data
}

func arrayValue(a []any) jsvalue.Value {
	out := make([]jsvalue.Value, 0, len(a))
	for _, v := range a {
		out = append(out, jsvalue.NewValue(v))
	}
	return jsvalue.NewValue(out)
}

func ApplyDeclaration(record *Record, node *npmgraph.Node, classifier Classifier, fs EvidenceFS) error {
	if err := ReadFallbackReadme(node, fs); err != nil {
		return err
	}
	v := jsvalue.NewValue(node.Manifest.License)
	if a, ok := node.Manifest.License.([]any); ok {
		v = arrayValue(a)
	}
	if !jsvalue.Truthy(v) {
		v = jsvalue.Undefined
		if node.Manifest.Licenses != nil {
			v = arrayValue(node.Manifest.Licenses)
		}
	}
	var result jsvalue.Value
	assign := false
	switch {
	case v.Kind == jsvalue.Array:
		a := v.Data.([]jsvalue.Value)
		if len(a) > 0 {
			mapped, err := MapLicenseArray(a)
			if err != nil {
				return err
			}
			result = jsvalue.NewValue(mapped)
			assign = true
		}
	case v.Kind == jsvalue.ObjectKind:
		mapped, err := MapLicenseArray([]jsvalue.Value{v})
		if err != nil {
			return err
		}
		if jsvalue.Truthy(mapped[0]) {
			result, err = classifier.Classify(mapped[0])
			if err != nil {
				return err
			}
			assign = true
		}
	case v.Kind == jsvalue.String && jsvalue.Truthy(v):
		var err error
		result, err = classifier.Classify(v)
		if err != nil {
			return err
		}
		assign = true
	case !jsvalue.Truthy(v):
		readme, ok := node.Manifest.Fields["readme"]
		if !ok && node.Readme != "" {
			readme = node.Readme
			ok = true
		}
		input := jsvalue.Undefined
		if ok {
			input = jsvalue.NewValue(readme)
		}
		var err error
		result, err = classifier.Classify(input)
		if err != nil {
			return err
		}
		assign = jsvalue.Truthy(result)
	}
	if assign {
		if result.Kind == jsvalue.Array && len(result.Data.([]jsvalue.Value)) == 1 {
			result = result.Data.([]jsvalue.Value)[0]
		}
		setRecordField(record, "licenses", recordValue(result))
	}
	return nil
}

func ReadFallbackReadme(node *npmgraph.Node, fs EvidenceFS) error {
	pathValue := nodeValue(node, "path")
	if !jsvalue.Truthy(pathValue) {
		return nil
	}
	v := nodeValue(node, "readme")
	if jsvalue.Truthy(v) {
		if v.Kind != jsvalue.String {
			return fmt.Errorf("TypeError: json.readme.toLowerCase is not a function")
		}
		if !strings.Contains(strings.ToLower(v.Data.(string)), "no readme data found") {
			return nil
		}
	}
	if pathValue.Kind != jsvalue.String {
		return fmt.Errorf("TypeError: path must be a string")
	}
	path := filepath.Join(pathValue.Data.(string), "README.md")
	if !fs.Exists(path) {
		return nil
	}
	data, err := fs.ReadFile(path)
	if err != nil {
		return err
	}
	if node.Manifest.Fields == nil {
		node.Manifest.Fields = make(map[string]any)
	}
	node.Manifest.Fields["readme"] = string(data)
	node.Readme = string(data)
	for i := range node.OwnFields {
		if node.OwnFields[i].Key == "readme" {
			node.OwnFields[i].Value = string(data)
			break
		}
	}
	return nil
}

func EligibleForFileGuess(value jsvalue.Value) bool {
	if !jsvalue.Truthy(value) {
		return true
	}
	if value.Kind == jsvalue.String {
		s := value.Data.(string)
		return strings.Contains(s, "UNKNOWN") || strings.HasPrefix(s, "Custom:")
	}
	if value.Kind == jsvalue.Array {
		for i, v := range value.Data.([]jsvalue.Value) {
			if v.Kind == jsvalue.String && (v.Data == "UNKNOWN" || i == 0 && v.Data == "Custom:") {
				return true
			}
		}
	}
	return false
}

func MapLicenseArray(values []jsvalue.Value) ([]jsvalue.Value, error) {
	out := make([]jsvalue.Value, 0, len(values))
	for _, v := range values {
		if v.Kind == jsvalue.Null {
			return nil, fmt.Errorf("TypeError: Cannot read properties of null (reading 'type')")
		}
		if v.Kind == jsvalue.String {
			out = append(out, v)
			continue
		}
		if v.Kind == jsvalue.ObjectKind || v.Kind == jsvalue.Array {
			typ, name := jsvalue.Undefined, jsvalue.Undefined
			if o, ok := v.Data.(*jsvalue.Object); ok {
				typ, _ = o.Get("type")
				name, _ = o.Get("name")
			} else if o, ok := v.Data.(map[string]any); ok {
				if x, ok := o["type"]; ok {
					typ = jsvalue.NewValue(x)
				}
				if x, ok := o["name"]; ok {
					name = jsvalue.NewValue(x)
				}
			}
			if jsvalue.Truthy(typ) {
				out = append(out, typ)
			} else {
				out = append(out, name)
			}
		} else {
			out = append(out, jsvalue.Undefined)
		}
	}
	return out, nil
}

func Declaration(m npmgraph.RootManifest) any {
	value := m.License
	if value == nil || value == "" {
		if m.Licenses != nil {
			value = m.Licenses
		}
	}
	switch v := value.(type) {
	case map[string]any:
		if x := v["type"]; x != nil && x != "" {
			return x
		}
		return v["name"]
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			switch x := item.(type) {
			case map[string]any:
				if x["type"] != nil && x["type"] != "" {
					out = append(out, x["type"])
				} else {
					out = append(out, x["name"])
				}
			case string:
				out = append(out, x)
			default:
				out = append(out, nil)
			}
		}
		if len(out) == 1 {
			return out[0]
		}
		return out
	default:
		return value
	}
}
