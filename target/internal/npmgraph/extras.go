package npmgraph

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"theseus/license-checker/internal/jsvalue"
)

var scriptPathPrefix = regexp.MustCompile(`^(\.[/\\])?node_modules[/\\].bin[\\/]`)

func parseAuthors(s string) []string {
	out := []string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

var markdownReadme = regexp.MustCompile(`(?i)\.m?a?r?k?d?o?w?n?$`)

func chooseReadme(names []string) string {
	if len(names) == 0 {
		return ""
	}
	fallback := 0
	for i, name := range names {
		if markdownReadme.MatchString(name) {
			return name
		}
		if strings.HasSuffix(name, "README") {
			fallback = i
		}
	}
	return names[fallback]
}

var packedRef = regexp.MustCompile(`^([0-9a-f]{40}) (.+)$`)

func readGitHead(dir string) (string, error) {
	head, err := os.ReadFile(filepath.Join(dir, ".git", "HEAD"))
	if err != nil {
		return "", err
	}
	s := string(head)
	if !strings.HasPrefix(s, "ref: ") {
		return strings.TrimSpace(s), nil
	}
	ref := strings.TrimSpace(strings.TrimPrefix(s, "ref: "))
	data, err := os.ReadFile(filepath.Join(dir, ".git", ref))
	if err == nil && len(data) != 0 {
		return strings.TrimSpace(strings.TrimPrefix(string(data), "ref: ")), nil
	}
	data, err = os.ReadFile(filepath.Join(dir, ".git", "packed-refs"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		m := packedRef.FindStringSubmatch(line)
		if m != nil && strings.TrimSpace(m[2]) == ref {
			return m[1], nil
		}
	}
	return "", os.ErrNotExist
}

func addGypfile(m *jsvalue.Object, dir string) error {
	value, _ := m.Get("scripts")
	scripts, _ := value.Data.(*jsvalue.Object)
	if scripts != nil {
		install, _ := scripts.Get("install")
		preinstall, _ := scripts.Get("preinstall")
		if jsvalue.Truthy(install) || jsvalue.Truthy(preinstall) {
			return nil
		}
	}
	files, err := globManifestFiles(dir, "*.gyp")
	if err != nil {
		return err
	}
	gyp, _ := m.Get("gypfile")
	if gyp.Kind == jsvalue.Boolean && !gyp.Data.(bool) || len(files) == 0 {
		return nil
	}
	if scripts == nil {
		scripts = jsvalue.NewObject()
	}
	scripts.Set("install", jsvalue.NewValue("node-gyp rebuild"))
	m.Set("scripts", jsvalue.NewValue(scripts))
	m.Set("gypfile", jsvalue.NewValue(true))
	return nil
}

func addServerJS(m *jsvalue.Object, dir string) error {
	value, _ := m.Get("scripts")
	scripts, _ := value.Data.(*jsvalue.Object)
	if scripts != nil {
		start, _ := scripts.Get("start")
		if jsvalue.Truthy(start) {
			return nil
		}
	}
	files, err := globManifestFiles(dir, "server.js")
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	if scripts == nil {
		scripts = jsvalue.NewObject()
	}
	scripts.Set("start", jsvalue.NewValue("node server.js"))
	m.Set("scripts", jsvalue.NewValue(scripts))
	return nil
}

func addAuthors(m *jsvalue.Object, dir string) error {
	contributors, _ := m.Get("contributors")
	if jsvalue.Truthy(contributors) {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "AUTHORS"))
	if err != nil {
		return nil
	}
	names := parseAuthors(string(data))
	values := make([]jsvalue.Value, len(names))
	for i, name := range names {
		values[i] = jsvalue.NewValue(name)
	}
	m.Set("contributors", jsvalue.NewValue(values))
	return nil
}

func addReadme(m *jsvalue.Object, dir string) error {
	value, _ := m.Get("readme")
	if jsvalue.Truthy(value) {
		return nil
	}
	names, err := globManifestFilesWithOptions(dir, "{README,README.*}", true, true)
	if err != nil {
		return err
	}
	files := names[:0]
	for _, name := range names {
		if !strings.HasSuffix(name, "/") {
			files = append(files, name)
		}
	}
	if len(files) == 0 {
		return nil
	}
	name := chooseReadme(files)
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil
	}
	m.Set("readme", jsvalue.NewValue(string(data)))
	m.Set("readmeFilename", jsvalue.NewValue(name))
	return nil
}

func addMans(m *jsvalue.Object, dir string) error {
	man, _ := m.Get("man")
	if jsvalue.Truthy(man) {
		return nil
	}
	dirs, _ := m.Get("directories")
	obj, ok := dirs.Data.(*jsvalue.Object)
	if !ok {
		return nil
	}
	value, _ := obj.Get("man")
	if !jsvalue.Truthy(value) {
		return nil
	}
	if value.Kind != jsvalue.String {
		return fmt.Errorf("TypeError: path must be a string")
	}
	base := value.Data.(string)
	if !filepath.IsAbs(base) {
		base = filepath.Join(dir, base)
	}
	base, err := filepath.Abs(base)
	if err != nil {
		return err
	}
	files, err := globManifestFiles(base, "**/*.[0-9]")
	if err != nil {
		return err
	}
	out := make([]jsvalue.Value, len(files))
	for i, file := range files {
		out[i] = jsvalue.NewValue(filepath.Join(base, file))
	}
	m.Set("man", jsvalue.NewValue(out))
	return nil
}

func addBins(m *jsvalue.Object, dir string) error {
	bin, _ := m.Get("bin")
	name, _ := m.Get("name")
	nameString := ""
	if jsvalue.Truthy(name) {
		nameString = jsvalue.ToString(name)
	}
	normalized, err := normalizeBin(bin, nameString)
	if err != nil {
		return err
	}
	if normalized.Kind == jsvalue.UndefinedKind {
		m.Delete("bin")
	} else {
		m.Set("bin", normalized)
		return nil
	}
	dirs, _ := m.Get("directories")
	obj, ok := dirs.Data.(*jsvalue.Object)
	if !ok {
		return nil
	}
	value, _ := obj.Get("bin")
	if !jsvalue.Truthy(value) {
		return nil
	}
	if value.Kind != jsvalue.String {
		return fmt.Errorf("TypeError: path must be a string")
	}
	subdir := value.Data.(string)
	base := subdir
	if !filepath.IsAbs(base) {
		base = filepath.Join(dir, base)
	}
	files, err := globManifestFiles(base, "**")
	if err != nil {
		return err
	}
	bins := jsvalue.NewObject()
	for _, file := range files {
		if file != "" && file[0] != '.' {
			bins.Set(path.Base(file), jsvalue.NewValue(filepath.Join(subdir, file)))
		}
	}
	normalized, err = normalizeBin(jsvalue.NewValue(bins))
	if err != nil {
		return err
	}
	if normalized.Kind == jsvalue.UndefinedKind {
		m.Delete("bin")
	} else {
		m.Set("bin", normalized)
	}
	return nil
}

func addGitHead(m *jsvalue.Object, dir string) error {
	head, _ := m.Get("gitHead")
	if jsvalue.Truthy(head) {
		return nil
	}
	s, err := readGitHead(dir)
	if err == nil {
		m.Set("gitHead", jsvalue.NewValue(s))
	}
	return nil
}

func runExtras(v jsvalue.Value, dir string) error {
	return runExtrasScheduled(v, dir, func(_ string, f func()) { go f() })
}

type extraCompletion struct {
	apply func()
	err   error
}

// Each worker owns a snapshot; only the coordinator mutates the manifest.
func extraSnapshot(m *jsvalue.Object) *jsvalue.Object {
	copy := jsvalue.NewObject()
	for _, key := range m.OwnKeys() {
		value, _ := m.Get(key)
		if key == "scripts" {
			if scripts, ok := value.Data.(*jsvalue.Object); ok {
				cloned := jsvalue.NewObject()
				for _, k := range scripts.OwnKeys() {
					v, _ := scripts.Get(k)
					cloned.DefineOwn(k, v)
				}
				value = jsvalue.NewValue(cloned)
			} else if value.Kind == jsvalue.Array {
				value.Data = append([]jsvalue.Value(nil), value.Data.([]jsvalue.Value)...)
				if value.Properties != nil {
					cloned := jsvalue.NewObject()
					for _, k := range value.Properties.OwnKeys() {
						v, _ := value.Properties.Get(k)
						cloned.DefineOwn(k, v)
					}
					value.Properties = cloned
				}
			}
		}
		copy.DefineOwn(key, value)
	}
	return copy
}

func scriptProperty(value jsvalue.Value, name string) jsvalue.Value {
	if obj, ok := value.Data.(*jsvalue.Object); ok {
		result, _ := obj.Get(name)
		return result
	}
	if value.Kind == jsvalue.Array && value.Properties != nil {
		result, _ := value.Properties.Get(name)
		return result
	}
	return jsvalue.Undefined
}

func setScriptProperty(m *jsvalue.Object, name string, item jsvalue.Value) {
	value, _ := m.Get("scripts")
	if value.Kind == jsvalue.Array {
		if value.Properties == nil {
			value.Properties = jsvalue.NewObject()
		}
		value.Properties.Set(name, item)
		m.Set("scripts", value)
		return
	}
	current, _ := value.Data.(*jsvalue.Object)
	if current == nil {
		current = jsvalue.NewObject()
	}
	current.Set(name, item)
	m.Set("scripts", jsvalue.NewValue(current))
}

func runExtrasScheduled(v jsvalue.Value, dir string, schedule func(string, func())) error {
	if v.Kind == jsvalue.Null || v.Kind == jsvalue.UndefinedKind {
		return fmt.Errorf("TypeError: Cannot read properties of null (reading 'bundledDependencies')")
	}
	m, ok := v.Data.(*jsvalue.Object)
	if !ok {
		return nil
	}
	fixBundleExtra(m)
	results := make(chan extraCompletion, 7)
	pending := 0
	launch := func(name string, work func() extraCompletion) {
		pending++
		schedule(name, func() { results <- work() })
	}
	scriptsValue, _ := m.Get("scripts")
	install := scriptProperty(scriptsValue, "install")
	preinstall := scriptProperty(scriptsValue, "preinstall")
	start := scriptProperty(scriptsValue, "start")
	if !jsvalue.Truthy(install) && !jsvalue.Truthy(preinstall) {
		shadow := extraSnapshot(m)
		launch("gypfile", func() extraCompletion {
			err := addGypfile(shadow, dir)
			value, _ := shadow.Get("scripts")
			obj, _ := value.Data.(*jsvalue.Object)
			if obj == nil {
				return extraCompletion{err: err}
			}
			item, _ := obj.Get("install")
			if item.Data != "node-gyp rebuild" {
				return extraCompletion{err: err}
			}
			return extraCompletion{err: err, apply: func() {
				value, _ := m.Get("scripts")
				_, object := value.Data.(*jsvalue.Object)
				if !object && value.Kind != jsvalue.Array {
					if jsvalue.Truthy(value) {
						m.Set("gypfile", jsvalue.NewValue(true))
						return
					}
				}
				setScriptProperty(m, "install", item)
				m.Set("gypfile", jsvalue.NewValue(true))
			}}
		})
	}
	if !jsvalue.Truthy(start) {
		shadow := extraSnapshot(m)
		launch("serverjs", func() extraCompletion {
			err := addServerJS(shadow, dir)
			value, _ := shadow.Get("scripts")
			obj, _ := value.Data.(*jsvalue.Object)
			if obj == nil {
				return extraCompletion{err: err}
			}
			item, _ := obj.Get("start")
			if item.Data != "node server.js" {
				return extraCompletion{err: err}
			}
			return extraCompletion{err: err, apply: func() {
				value, _ := m.Get("scripts")
				_, object := value.Data.(*jsvalue.Object)
				if !object && value.Kind != jsvalue.Array {
					if jsvalue.Truthy(value) {
						return
					}
				}
				setScriptProperty(m, "start", item)
			}}
		})
	}
	cleanScriptPaths(m)
	if item, _ := m.Get("contributors"); !jsvalue.Truthy(item) {
		shadow := extraSnapshot(m)
		launch("authors", func() extraCompletion {
			err := addAuthors(shadow, dir)
			value, ok := shadow.Get("contributors")
			return extraCompletion{err: err, apply: func() {
				if ok {
					m.Set("contributors", value)
				}
			}}
		})
	}
	if item, _ := m.Get("readme"); !jsvalue.Truthy(item) {
		shadow := extraSnapshot(m)
		launch("readme", func() extraCompletion {
			err := addReadme(shadow, dir)
			value, ok := shadow.Get("readme")
			filename, fileOK := shadow.Get("readmeFilename")
			return extraCompletion{err: err, apply: func() {
				if ok {
					m.Set("readme", value)
				}
				if fileOK {
					m.Set("readmeFilename", filename)
				}
			}}
		})
	}
	dirsValue, _ := m.Get("directories")
	dirs, _ := dirsValue.Data.(*jsvalue.Object)
	man, _ := m.Get("man")
	if dirs != nil {
		dirMan, _ := dirs.Get("man")
		if !jsvalue.Truthy(man) && jsvalue.Truthy(dirMan) {
			if dirMan.Kind != jsvalue.String {
				return fmt.Errorf("TypeError: path must be a string")
			}
			shadow := extraSnapshot(m)
			launch("mans", func() extraCompletion {
				err := addMans(shadow, dir)
				value, ok := shadow.Get("man")
				return extraCompletion{err: err, apply: func() {
					if ok {
						m.Set("man", value)
					}
				}}
			})
		}
	}
	bin, _ := m.Get("bin")
	name, _ := m.Get("name")
	nameString := ""
	if jsvalue.Truthy(name) {
		nameString = jsvalue.ToString(name)
	}
	normalized, err := normalizeBin(bin, nameString)
	if err != nil {
		return err
	}
	if normalized.Kind == jsvalue.UndefinedKind {
		m.Delete("bin")
		if dirs != nil {
			dirBin, _ := dirs.Get("bin")
			if jsvalue.Truthy(dirBin) {
				if dirBin.Kind != jsvalue.String {
					return fmt.Errorf("TypeError: path must be a string")
				}
				shadow := extraSnapshot(m)
				launch("bins", func() extraCompletion {
					err := addBins(shadow, dir)
					value, ok := shadow.Get("bin")
					return extraCompletion{err: err, apply: func() {
						if ok {
							m.Set("bin", value)
						}
					}}
				})
			}
		}
	} else {
		m.Set("bin", normalized)
	}
	if item, _ := m.Get("gitHead"); !jsvalue.Truthy(item) {
		shadow := extraSnapshot(m)
		launch("githead", func() extraCompletion {
			err := addGitHead(shadow, dir)
			value, ok := shadow.Get("gitHead")
			return extraCompletion{err: err, apply: func() {
				if ok {
					m.Set("gitHead", value)
				}
			}}
		})
	}
	for i := 0; i < pending; i++ {
		result := <-results
		if result.err != nil {
			return result.err
		}
		if result.apply != nil {
			result.apply()
		}
	}
	return nil
}

func cleanScriptPaths(m *jsvalue.Object) {
	value, _ := m.Get("scripts")
	if !jsvalue.Truthy(value) {
		return
	}
	if value.Kind == jsvalue.Array {
		items := value.Data.([]jsvalue.Value)
		for i, item := range items {
			if item.Kind != jsvalue.String {
				items[i] = jsvalue.Undefined
			} else {
				items[i] = jsvalue.NewValue(scriptPathPrefix.ReplaceAllString(item.Data.(string), ""))
			}
		}
		if value.Properties != nil {
			for _, key := range value.Properties.OwnKeys() {
				item, _ := value.Properties.Get(key)
				if item.Kind != jsvalue.String {
					value.Properties.Delete(key)
				} else {
					value.Properties.Set(key, jsvalue.NewValue(scriptPathPrefix.ReplaceAllString(item.Data.(string), "")))
				}
			}
		}
		return
	}
	scripts, ok := value.Data.(*jsvalue.Object)
	if !ok {
		return
	}
	for _, k := range scripts.OwnKeys() {
		v, _ := scripts.Get(k)
		if v.Kind != jsvalue.String {
			scripts.Delete(k)
			continue
		}
		scripts.Set(k, jsvalue.NewValue(scriptPathPrefix.ReplaceAllString(v.Data.(string), "")))
	}
}

func fixBundleExtra(m *jsvalue.Object) {
	bundle, _ := m.Get("bundleDependencies")
	legacy, _ := m.Get("bundledDependencies")
	if legacy.Kind != jsvalue.UndefinedKind {
		if bundle.Kind == jsvalue.UndefinedKind {
			bundle = legacy
			m.Set("bundleDependencies", bundle)
		}
		m.Delete("bundledDependencies")
	}
	if bundle.Kind == jsvalue.Boolean && !bundle.Data.(bool) {
		m.Delete("bundleDependencies")
	} else if bundle.Kind == jsvalue.Boolean && bundle.Data.(bool) {
		deps, _ := m.Get("dependencies")
		var keys []string
		switch deps.Kind {
		case jsvalue.ObjectKind:
			if obj, ok := deps.Data.(*jsvalue.Object); ok {
				keys = obj.OwnKeys()
			}
		case jsvalue.Array:
			for i := range deps.Data.([]jsvalue.Value) {
				keys = append(keys, strconv.Itoa(i))
			}
		case jsvalue.String:
			for i := range []rune(deps.Data.(string)) {
				keys = append(keys, strconv.Itoa(i))
			}
		}
		values := make([]jsvalue.Value, len(keys))
		for i, k := range keys {
			values[i] = jsvalue.NewValue(k)
		}
		m.Set("bundleDependencies", jsvalue.NewValue(values))
	} else if bundle.Kind != jsvalue.UndefinedKind && bundle.Kind != jsvalue.Array {
		m.Delete("bundleDependencies")
	}
}

func normalizeBin(v jsvalue.Value, name ...string) (jsvalue.Value, error) {
	if !jsvalue.Truthy(v) {
		return jsvalue.Undefined, nil
	}
	orig := jsvalue.NewObject()
	switch v.Kind {
	case jsvalue.String:
		if len(name) == 0 || name[0] == "" {
			return jsvalue.Undefined, nil
		}
		orig.Set(name[0], v)
	case jsvalue.Array:
		for _, x := range v.Data.([]jsvalue.Value) {
			if x.Kind != jsvalue.String {
				return jsvalue.Undefined, fmt.Errorf("TypeError: path must be a string")
			}
			s := x.Data.(string)
			orig.Set(path.Base(s), x)
		}
	case jsvalue.ObjectKind:
		var ok bool
		orig, ok = v.Data.(*jsvalue.Object)
		if !ok {
			return jsvalue.Undefined, nil
		}
	default:
		return jsvalue.Undefined, nil
	}
	clean := jsvalue.NewObject()
	for _, k := range orig.OwnKeys() {
		x, _ := orig.Get(k)
		base := path.Base(strings.NewReplacer("\\", "/", ":", "/").Replace(k))
		base = strings.TrimPrefix(path.Join("/", base), "/")
		if x.Kind != jsvalue.String || base == "" {
			continue
		}
		target := strings.TrimPrefix(path.Join("/", x.Data.(string)), "/")
		target = strings.ReplaceAll(target, "\\", "/")
		if target != "" {
			clean.Set(base, jsvalue.NewValue(target))
		}
	}
	if len(clean.OwnKeys()) == 0 {
		return jsvalue.Undefined, nil
	}
	return jsvalue.NewValue(clean), nil
}
