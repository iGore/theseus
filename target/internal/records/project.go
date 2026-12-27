package records

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
)

func IncludeField(format jsvalue.Value, key string) (bool, error) {
	if format.Kind == jsvalue.UndefinedKind {
		return true, nil
	}
	if format.Kind == jsvalue.Null {
		return false, fmt.Errorf("TypeError: Cannot read properties of null (reading '%s')", key)
	}
	if object, ok := format.Data.(*jsvalue.Object); ok {
		v, _ := object.Get(key)
		return !(v.Kind == jsvalue.Boolean && v.Data == false), nil
	}
	if format.Properties != nil {
		v, _ := format.Properties.Get(key)
		return !(v.Kind == jsvalue.Boolean && v.Data == false), nil
	}
	return true, nil
}

func NormalizeRepository(url string) string {
	for _, pair := range [][2]string{
		{"git+ssh://git@", "git://"},
		{"git+https://github.com", "https://github.com"},
		{"git://github.com", "https://github.com"},
		{"git@github.com:", "https://github.com/"},
	} {
		url = strings.Replace(url, pair[0], pair[1], 1)
	}
	return strings.TrimSuffix(url, ".git")
}

func nodeValue(node *npmgraph.Node, key string) jsvalue.Value {
	for _, field := range node.OwnFields {
		if field.Key == key {
			if _, ok := field.Value.(npmgraph.GraphUndefined); ok {
				return jsvalue.Undefined
			}
			return jsvalue.NewValue(field.Value)
		}
	}
	if value, ok := node.Manifest.Fields[key]; ok {
		return jsvalue.NewValue(value)
	}
	switch key {
	case "path":
		if node.Path != "" {
			return jsvalue.NewValue(node.Path)
		}
	case "name":
		if node.Manifest.Name != "" {
			return jsvalue.NewValue(node.Manifest.Name)
		}
	case "version":
		if node.Manifest.Version != "" {
			return jsvalue.NewValue(node.Manifest.Version)
		}
	case "readme":
		if node.Readme != "" {
			return jsvalue.NewValue(node.Readme)
		}
	}
	return jsvalue.Undefined
}

func member(v jsvalue.Value, key string) jsvalue.Value {
	switch obj := v.Data.(type) {
	case map[string]any:
		if x, ok := obj[key]; ok {
			return jsvalue.NewValue(x)
		}
	case *jsvalue.Object:
		x, _ := obj.Get(key)
		return x
	case npmgraph.GraphObject:
		for _, f := range obj.Fields {
			if f.Key == key {
				return jsvalue.NewValue(f.Value)
			}
		}
	case *npmgraph.GraphObject:
		for _, f := range obj.Fields {
			if f.Key == key {
				return jsvalue.NewValue(f.Value)
			}
		}
	}
	return jsvalue.Undefined
}

func ProjectMetadata(record *Record, node *npmgraph.Node, format jsvalue.Value) error {
	included, err := IncludeField(format, "repository")
	if err != nil {
		return err
	}
	repo := nodeValue(node, "repository")
	url := member(repo, "url")
	if included && repo.Kind == jsvalue.ObjectKind && jsvalue.Truthy(repo) && url.Kind == jsvalue.String {
		setRecordField(record, "repository", NormalizeRepository(url.Data.(string)))
	}
	included, err = IncludeField(format, "url")
	if err != nil {
		return err
	}
	web := nodeValue(node, "url")
	if included && web.Kind == jsvalue.ObjectKind && jsvalue.Truthy(web) {
		setRecordField(record, "url", recordValue(member(web, "web")))
	}
	author := nodeValue(node, "author")
	if author.Kind == jsvalue.ObjectKind && jsvalue.Truthy(author) {
		for _, pair := range [][2]string{{"name", "publisher"}, {"email", "email"}, {"url", "url"}} {
			included, err = IncludeField(format, pair[1])
			if err != nil {
				return err
			}
			v := member(author, pair[0])
			if included && jsvalue.Truthy(v) {
				setRecordField(record, pair[1], recordValue(v))
			}
		}
	}
	return nil
}

func ProjectCustom(record *Record, node *npmgraph.Node, format jsvalue.Value, unknown bool) error {
	if unknown {
		setRecordField(record, "dependencyPath", recordValue(nodeValue(node, "path")))
	}
	if !jsvalue.Truthy(format) {
		return nil
	}
	var keys []string
	var object *jsvalue.Object
	if o, ok := format.Data.(*jsvalue.Object); ok {
		object = o
		keys = o.OwnKeys()
	} else if format.Kind == jsvalue.Array {
		object = jsvalue.NewObject()
		for i, v := range format.Data.([]jsvalue.Value) {
			object.DefineOwn(strconv.Itoa(i), v)
		}
		if format.Properties != nil {
			for _, k := range format.Properties.OwnKeys() {
				v, _ := format.Properties.Get(k)
				object.DefineOwn(k, v)
			}
		}
		keys = object.OwnKeys()
	} else if format.Kind == jsvalue.String {
		object = jsvalue.NewObject()
		for i, r := range []rune(format.Data.(string)) {
			object.DefineOwn(strconv.Itoa(i), jsvalue.NewValue(string(r)))
		}
		keys = object.OwnKeys()
	}
	for _, k := range keys {
		included, err := IncludeField(format, k)
		if err != nil {
			return err
		}
		if !included {
			continue
		}
		v := nodeValue(node, k)
		if jsvalue.Truthy(v) {
			if v.Kind == jsvalue.String {
				setRecordField(record, k, v.Data)
			}
		} else {
			def, _ := object.Get(k)
			setRecordField(record, k, recordValue(def))
		}
	}
	return nil
}

func ProjectPath(record *Record, node *npmgraph.Node, format jsvalue.Value) error {
	included, err := IncludeField(format, "path")
	if err != nil {
		return err
	}
	v := nodeValue(node, "path")
	if included && v.Kind == jsvalue.String && jsvalue.Truthy(v) {
		setRecordField(record, "path", v.Data)
	}
	return nil
}

func ExtractNode(record *Record, node *npmgraph.Node, options Options) error {
	if err := ProjectMetadata(record, node, options.Format); err != nil {
		return err
	}
	if err := ProjectCustom(record, node, options.Format, options.Unknown); err != nil {
		return err
	}
	if err := ProjectPath(record, node, options.Format); err != nil {
		return err
	}
	if err := ApplyDeclaration(record, node, options.Classifier, options.FS); err != nil {
		return err
	}
	p := nodeValue(node, "path")
	if !jsvalue.Truthy(p) {
		return nil
	}
	if p.Kind != jsvalue.String {
		return fmt.Errorf("TypeError: path must be a string")
	}
	path := p.Data.(string)
	if !options.FS.Exists(path) {
		return nil
	}
	names, err := options.FS.ReadDir(path)
	if err != nil {
		return err
	}
	if err := ApplyLicenseFiles(record, node, names, options, options.FS, options.Candidates); err != nil {
		return err
	}
	return ApplyNotices(record, node, names, options.BasePath, options.FS)
}

type ProjectOptions struct {
	Classifier        *license.Classifier
	Candidates        *license.Candidates
	CustomFormat      *jsvalue.Object
	CustomFormatValue jsvalue.Value
	HasCustomFormat   bool
	BasePath          string
	CSV               bool
	Production        bool
	Development       bool
}

func ProjectNode(n *npmgraph.Node, options ...ProjectOptions) Record {
	var opt ProjectOptions
	if len(options) > 0 {
		opt = options[0]
	}
	if opt.HasCustomFormat {
		switch opt.CustomFormatValue.Kind {
		case jsvalue.ObjectKind:
			opt.CustomFormat, _ = opt.CustomFormatValue.Data.(*jsvalue.Object)
		case jsvalue.Array:
			opt.CustomFormat = jsvalue.NewObject()
			for i, v := range opt.CustomFormatValue.Data.([]jsvalue.Value) {
				opt.CustomFormat.DefineOwn(strconv.Itoa(i), v)
			}
		case jsvalue.String:
			opt.CustomFormat = jsvalue.NewObject()
			for i, r := range []rune(opt.CustomFormatValue.Data.(string)) {
				opt.CustomFormat.DefineOwn(strconv.Itoa(i), jsvalue.NewValue(string(r)))
			}
		case jsvalue.Boolean, jsvalue.Number:
			if jsvalue.Truthy(opt.CustomFormatValue) {
				opt.CustomFormat = jsvalue.NewObject()
			}
		}
	}
	included := func(key string) bool {
		if opt.CustomFormat == nil {
			return true
		}
		v, _ := opt.CustomFormat.Get(key)
		return !(v.Kind == jsvalue.Boolean && v.Data == false)
	}
	declaration := Declaration(n.Manifest)
	var value any
	switch v := declaration.(type) {
	case string:
		if result := classifyEvidence(opt.Classifier, v); result != "" {
			value = result
		}
	case []any:
		value = v
	}
	e := evidenceWithStages(n.Path, opt.Classifier, opt.Candidates)
	if value == nil || value == "UNKNOWN" {
		if e.License != "" {
			value = e.License
		}
	} else if v, ok := value.(string); ok && strings.HasPrefix(v, "Custom:") && e.License != "" {
		value = e.License
	}
	fields := []Field{{"licenses", value}}
	if private, ok := n.Manifest.Fields["private"].(bool); ok && private {
		fields = append(fields, Field{"private", true})
	}
	if repo := npmgraph.NormalizeRepository(n.Manifest.Fields["repository"]); repo != "" && included("repository") {
		fields = append(fields, Field{"repository", repo})
	}
	if url, ok := n.Manifest.Fields["url"].(map[string]any); ok && included("url") {
		fields = append(fields, Field{"url", url["web"]})
	}
	if author := n.Manifest.Fields["author"]; author != nil {
		person := npmgraph.NormalizePerson(author)
		if person.Name != "" && included("publisher") {
			fields = append(fields, Field{"publisher", person.Name})
		}
		if person.Email != "" && included("email") {
			fields = append(fields, Field{"email", person.Email})
		}
		if person.URL != "" && included("url") {
			replaced := false
			for i := range fields {
				if fields[i].Key == "url" {
					fields[i].Value = person.URL
					replaced = true
					break
				}
			}
			if !replaced {
				fields = append(fields, Field{"url", person.URL})
			}
		}
	}
	put := func(key string, value any) {
		for i := range fields {
			if fields[i].Key == key {
				fields[i].Value = value
				return
			}
		}
		fields = append(fields, Field{key, value})
	}
	if opt.CustomFormat != nil {
		for _, k := range opt.CustomFormat.OwnKeys() {
			if !included(k) {
				continue
			}
			v := n.Manifest.Fields[k]
			if jsvalue.Truthy(jsvalue.NewValue(v)) {
				if s, ok := v.(string); ok {
					put(k, s)
				}
			} else {
				def, _ := opt.CustomFormat.Get(k)
				if def.Kind == jsvalue.Null {
					put(k, nil)
				} else if def.Kind == jsvalue.UndefinedKind {
					put(k, def)
				} else {
					put(k, def.Data)
				}
			}
		}
	}
	if included("path") && n.Path != "" {
		put("path", n.Path)
	}
	if e.LicenseFile != "" {
		if included("licenseFile") {
			put("licenseFile", RelativeEvidence(e.LicenseFile, opt.BasePath))
		}
		if opt.CustomFormat != nil && (included("licenseText") || included("copyright")) {
			if content, err := os.ReadFile(e.LicenseFile); err == nil {
				if included("licenseText") {
					put("licenseText", FormatLicenseText(string(content), opt.CSV))
				}
				if included("copyright") {
					if c := FormatCopyright(string(content)); c != "" {
						put("copyright", c)
					}
				}
			}
		}
	}
	if notice := NoticeFile(n.Path); notice != "" {
		put("noticeFile", RelativeEvidence(notice, opt.BasePath))
	}
	return Record{ID: n.ID, Fields: fields}
}
