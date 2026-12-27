package npmgraph

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

func fixName(m *jsvalue.Object) error {
	v, _ := m.Get("name")
	if !jsvalue.Truthy(v) {
		m.Set("name", jsvalue.NewValue(""))
		return nil
	}
	if v.Kind != jsvalue.String {
		return errors.New("name field must be a string.")
	}
	v = jsvalue.NewValue(strings.TrimSpace(v.Data.(string)))
	m.Set("name", v)
	return validateName(v)
}

func fixVersion(m *jsvalue.Object) error {
	v, _ := m.Get("version")
	if !jsvalue.Truthy(v) {
		m.Set("version", jsvalue.NewValue(""))
		return nil
	}
	if v.Kind != jsvalue.String {
		return fmt.Errorf("Invalid version: %q", jsvalue.ToString(v))
	}
	version, ok := parseVersion(v.Data.(string))
	if !ok {
		return fmt.Errorf("Invalid version: \"%s\"", v.Data.(string))
	}
	clean := fmt.Sprintf("%d.%d.%d", version.parts[0], version.parts[1], version.parts[2])
	if len(version.pre) != 0 {
		clean += "-" + strings.Join(version.pre, ".")
	}
	m.Set("version", jsvalue.NewValue(clean))
	return nil
}

func extractDescription(s string) string {
	if s == "" || s == "ERROR: No README data found!" {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(s), "\n")
	start := 0
	for start < len(lines) && lines[start] != "" {
		t := strings.TrimSpace(lines[start])
		if t != "" && !strings.HasPrefix(t, "#") {
			break
		}
		start++
	}
	end := start + 1
	for end < len(lines) && strings.TrimSpace(lines[end]) != "" {
		end++
	}
	if start >= len(lines) {
		return ""
	}
	if end > len(lines) {
		end = len(lines)
	}
	return strings.TrimSpace(strings.Join(lines[start:end], " "))
}

func fixRepository(m *jsvalue.Object) {
	repositories, _ := m.Get("repositories")
	if jsvalue.Truthy(repositories) {
		first := jsvalue.Undefined
		if repositories.Kind == jsvalue.Array {
			values := repositories.Data.([]jsvalue.Value)
			if len(values) > 0 {
				first = values[0]
			}
		} else if obj, ok := repositories.Data.(*jsvalue.Object); ok {
			first, _ = obj.Get("0")
		} else if repositories.Kind == jsvalue.String && repositories.Data.(string) != "" {
			first = jsvalue.NewValue(string([]rune(repositories.Data.(string))[0]))
		}
		m.Set("repository", first)
	}
	repo, _ := m.Get("repository")
	if !jsvalue.Truthy(repo) {
		return
	}
	if repo.Kind == jsvalue.String {
		obj := jsvalue.NewObject()
		obj.Set("type", jsvalue.NewValue("git"))
		obj.Set("url", repo)
		repo = jsvalue.NewValue(obj)
		m.Set("repository", repo)
	}
	if obj, ok := repo.Data.(*jsvalue.Object); ok {
		u, _ := obj.Get("url")
		if u.Kind == jsvalue.String && jsvalue.Truthy(u) {
			obj.Set("url", jsvalue.NewValue(hostedRepository(u.Data.(string))))
		}
	}
}

func fixScripts(m *jsvalue.Object) {
	value, _ := m.Get("scripts")
	if !jsvalue.Truthy(value) {
		return
	}
	if value.Kind != jsvalue.ObjectKind && value.Kind != jsvalue.Array {
		m.Delete("scripts")
		return
	}
	if obj, ok := value.Data.(*jsvalue.Object); ok {
		for _, k := range obj.OwnKeys() {
			v, _ := obj.Get(k)
			if v.Kind != jsvalue.String {
				obj.Delete(k)
			}
		}
	} else if value.Kind == jsvalue.Array {
		values := value.Data.([]jsvalue.Value)
		for i, v := range values {
			if v.Kind != jsvalue.String {
				values[i] = jsvalue.Undefined
			}
		}
		if value.Properties != nil {
			for _, key := range value.Properties.OwnKeys() {
				item, _ := value.Properties.Get(key)
				if item.Kind != jsvalue.String {
					value.Properties.Delete(key)
				}
			}
		}
	}
}

func fixFiles(m *jsvalue.Object) {
	v, _ := m.Get("files")
	if !jsvalue.Truthy(v) {
		return
	}
	if v.Kind != jsvalue.Array {
		m.Delete("files")
		return
	}
	out := []jsvalue.Value{}
	for _, item := range v.Data.([]jsvalue.Value) {
		if item.Kind == jsvalue.String && jsvalue.Truthy(item) {
			out = append(out, item)
		}
	}
	m.Set("files", jsvalue.NewValue(out))
}

func fixMan(m *jsvalue.Object) {
	v, _ := m.Get("man")
	if v.Kind == jsvalue.String && jsvalue.Truthy(v) {
		m.Set("man", jsvalue.NewValue([]jsvalue.Value{v}))
	}
}

var bugEmail = regexp.MustCompile(`^.+@.*\..+$`)
var urlProtocol = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)

func fixBugs(m *jsvalue.Object) {
	bugs, _ := m.Get("bugs")
	if !jsvalue.Truthy(bugs) {
		repo, _ := m.Get("repository")
		if r, ok := repo.Data.(*jsvalue.Object); ok {
			u, _ := r.Get("url")
			if u.Kind == jsvalue.String && jsvalue.Truthy(u) {
				if link := hostedBugs(u.Data.(string)); link != "" {
					out := jsvalue.NewObject()
					out.Set("url", jsvalue.NewValue(link))
					m.Set("bugs", jsvalue.NewValue(out))
				}
			}
		}
		return
	}
	out := jsvalue.NewObject()
	if bugs.Kind == jsvalue.String {
		s := bugs.Data.(string)
		if bugEmail.MatchString(s) {
			out.Set("email", bugs)
		} else if urlProtocol.MatchString(s) {
			out.Set("url", bugs)
		}
	} else if obj, ok := bugs.Data.(*jsvalue.Object); ok {
		for _, k := range obj.OwnKeys() {
			if k == "web" || k == "name" {
				v, _ := obj.Get(k)
				obj.Set("url", v)
				obj.Delete(k)
			}
		}
		u, _ := obj.Get("url")
		if u.Kind == jsvalue.String && urlProtocol.MatchString(u.Data.(string)) {
			out.Set("url", u)
		}
		e, _ := obj.Get("email")
		if e.Kind == jsvalue.String && bugEmail.MatchString(e.Data.(string)) {
			out.Set("email", e)
		}
	}
	if len(out.OwnKeys()) == 0 {
		m.Delete("bugs")
	} else {
		m.Set("bugs", jsvalue.NewValue(out))
	}
}

var keywordSeparator = regexp.MustCompile(`,\s+`)

func fixKeywords(m *jsvalue.Object) {
	v, _ := m.Get("keywords")
	if v.Kind == jsvalue.String {
		parts := keywordSeparator.Split(v.Data.(string), -1)
		a := make([]jsvalue.Value, len(parts))
		for i, s := range parts {
			a[i] = jsvalue.NewValue(s)
		}
		v = jsvalue.NewValue(a)
		m.Set("keywords", v)
	}
	if !jsvalue.Truthy(v) {
		return
	}
	if v.Kind != jsvalue.Array {
		m.Delete("keywords")
		return
	}
	out := []jsvalue.Value{}
	for _, item := range v.Data.([]jsvalue.Value) {
		if item.Kind == jsvalue.String && jsvalue.Truthy(item) {
			out = append(out, item)
		}
	}
	m.Set("keywords", jsvalue.NewValue(out))
}

func fixReadme(m *jsvalue.Object) {
	v, _ := m.Get("readme")
	if !jsvalue.Truthy(v) {
		m.Set("readme", jsvalue.NewValue("ERROR: No README data found!"))
	}
}

func fixHomepage(m *jsvalue.Object) {
	home, _ := m.Get("homepage")
	if !jsvalue.Truthy(home) {
		repo, _ := m.Get("repository")
		if r, ok := repo.Data.(*jsvalue.Object); ok {
			u, _ := r.Get("url")
			if u.Kind == jsvalue.String && jsvalue.Truthy(u) {
				if docs := hostedDocs(u.Data.(string)); docs != "" {
					home = jsvalue.NewValue(docs)
					m.Set("homepage", home)
				}
			}
		}
	}
	if !jsvalue.Truthy(home) {
		return
	}
	if home.Kind != jsvalue.String {
		m.Delete("homepage")
		return
	}
	if !urlProtocol.MatchString(home.Data.(string)) {
		m.Set("homepage", jsvalue.NewValue("http://"+home.Data.(string)))
	}
}

type SPDX interface {
	Parse(string) (*spdx.Expression, error)
	Correct(string, bool) (string, bool, error)
}

func fixLicense(m *jsvalue.Object, engine SPDX) error {
	v, _ := m.Get("license")
	if v.Kind != jsvalue.String || !jsvalue.Truthy(v) || strings.TrimSpace(v.Data.(string)) == "" {
		return nil
	}
	s := v.Data.(string)
	if _, err := engine.Parse(s); err != nil {
		if s == "UNLICENSED" || s == "UNLICENCED" || regexp.MustCompile(`^SEE LICEN[CS]E IN (.+)$`).MatchString(s) {
			return nil
		}
		_, _, err = engine.Correct(s, true)
		return err
	}
	return nil
}

func fixPeople(m *jsvalue.Object) error {
	convert := func(v jsvalue.Value) (jsvalue.Value, error) {
		if v.Kind == jsvalue.Null || v.Kind == jsvalue.UndefinedKind {
			return jsvalue.Undefined, errors.New("TypeError: Cannot read properties of null (reading 'name')")
		}
		p := NormalizePerson(v)
		obj := jsvalue.NewObject()
		if p.Name != "" {
			obj.Set("name", jsvalue.NewValue(p.Name))
		}
		if p.Email != "" {
			obj.Set("email", jsvalue.NewValue(p.Email))
		}
		if p.URL != "" {
			obj.Set("url", jsvalue.NewValue(p.URL))
		}
		return jsvalue.NewValue(obj), nil
	}
	author, _ := m.Get("author")
	if jsvalue.Truthy(author) {
		v, err := convert(author)
		if err != nil {
			return err
		}
		m.Set("author", v)
	}
	for _, k := range []string{"maintainers", "contributors"} {
		v, _ := m.Get(k)
		if v.Kind != jsvalue.Array {
			continue
		}
		a := v.Data.([]jsvalue.Value)
		out := make([]jsvalue.Value, len(a))
		for i, p := range a {
			x, err := convert(p)
			if err != nil {
				return err
			}
			out[i] = x
		}
		m.Set(k, jsvalue.NewValue(out))
	}
	return nil
}

var depListSplit = regexp.MustCompile(`[\s,]+`)
var depSplit = regexp.MustCompile(`:?[@\s><=]`)

func objectifyDependencies(v jsvalue.Value) jsvalue.Value {
	if !jsvalue.Truthy(v) {
		return jsvalue.NewValue(jsvalue.NewObject())
	}
	if v.Kind == jsvalue.String {
		parts := depListSplit.Split(strings.TrimSpace(v.Data.(string)), -1)
		a := make([]jsvalue.Value, len(parts))
		for i, s := range parts {
			a[i] = jsvalue.NewValue(s)
		}
		v = jsvalue.NewValue(a)
	}
	if v.Kind != jsvalue.Array {
		return v
	}
	out := jsvalue.NewObject()
	for _, item := range v.Data.([]jsvalue.Value) {
		if item.Kind != jsvalue.String {
			continue
		}
		s := strings.TrimSpace(item.Data.(string))
		loc := depSplit.FindStringIndex(s)
		name, version := s, ""
		if loc != nil {
			name, version = s[:loc[0]], s[loc[0]:]
		}
		version = strings.TrimPrefix(strings.TrimSpace(version), "@")
		out.Set(name, jsvalue.NewValue(version))
	}
	return jsvalue.NewValue(out)
}

func mergeDependencies(m *jsvalue.Object) {
	for _, k := range []string{"dependencies", "devDependencies", "optionalDependencies"} {
		v, _ := m.Get(k)
		if jsvalue.Truthy(v) {
			m.Set(k, objectifyDependencies(v))
		}
	}
	deps, _ := m.Get("dependencies")
	obj, _ := deps.Data.(*jsvalue.Object)
	opt, _ := m.Get("optionalDependencies")
	if o, ok := opt.Data.(*jsvalue.Object); ok && jsvalue.Truthy(opt) {
		if obj == nil {
			obj = jsvalue.NewObject()
		}
		for _, k := range o.OwnKeys() {
			v, _ := o.Get(k)
			obj.Set(k, v)
		}
		m.Set("dependencies", jsvalue.NewValue(obj))
	}
	bundle, _ := m.Get("bundleDependencies")
	legacy, _ := m.Get("bundledDependencies")
	if jsvalue.Truthy(legacy) && !jsvalue.Truthy(bundle) {
		bundle = legacy
		m.Set("bundleDependencies", legacy)
		m.Delete("bundledDependencies")
	}
	if jsvalue.Truthy(bundle) && bundle.Kind != jsvalue.Array {
		m.Delete("bundleDependencies")
	} else if bundle.Kind == jsvalue.Array {
		filtered := []jsvalue.Value{}
		for _, item := range bundle.Data.([]jsvalue.Value) {
			if item.Kind != jsvalue.String || !jsvalue.Truthy(item) {
				continue
			}
			filtered = append(filtered, item)
			if obj == nil {
				obj = jsvalue.NewObject()
				m.Set("dependencies", jsvalue.NewValue(obj))
			}
			found := false
			for _, k := range obj.OwnKeys() {
				if k == item.Data.(string) {
					found = true
					break
				}
			}
			if !found {
				obj.Set(item.Data.(string), jsvalue.NewValue("*"))
			}
		}
		m.Set("bundleDependencies", jsvalue.NewValue(filtered))
	}
	for _, k := range []string{"dependencies", "devDependencies"} {
		v, exists := m.Get(k)
		if !exists {
			continue
		}
		if !jsvalue.Truthy(v) || (v.Kind != jsvalue.ObjectKind && v.Kind != jsvalue.Array) {
			m.Delete(k)
			continue
		}
		if o, ok := v.Data.(*jsvalue.Object); ok {
			for _, key := range o.OwnKeys() {
				x, _ := o.Get(key)
				if x.Kind != jsvalue.String {
					o.Delete(key)
				} else {
					o.Set(key, jsvalue.NewValue(hostedRange(x.Data.(string))))
				}
			}
		}
	}
}

func finalizeManifest(m *jsvalue.Object, engines ...SPDX) error {
	scripts, _ := m.Get("scripts")
	install, pre := scriptProperty(scripts, "install"), scriptProperty(scripts, "preinstall")
	if install.Kind == jsvalue.String && install.Data == "node-gyp rebuild" && !jsvalue.Truthy(pre) {
		m.Set("gypfile", jsvalue.NewValue(true))
	}
	if err := fixName(m); err != nil {
		return err
	}
	if err := fixVersion(m); err != nil {
		return err
	}
	desc, _ := m.Get("description")
	if jsvalue.Truthy(desc) && desc.Kind != jsvalue.String {
		m.Delete("description")
		desc = jsvalue.Undefined
	}
	readme, _ := m.Get("readme")
	if jsvalue.Truthy(readme) && !jsvalue.Truthy(desc) && readme.Kind == jsvalue.String {
		d := extractDescription(readme.Data.(string))
		if d != "" {
			m.Set("description", jsvalue.NewValue(d))
		} else {
			m.Delete("description")
		}
	}
	fixRepository(m)
	modules, _ := m.Get("modules")
	if jsvalue.Truthy(modules) {
		m.Delete("modules")
	}
	fixScripts(m)
	fixFiles(m)
	bin, _ := m.Get("bin")
	if bin.Kind == jsvalue.String && jsvalue.Truthy(bin) {
		name, _ := m.Get("name")
		s := name.Data.(string)
		if strings.HasPrefix(s, "@") {
			if _, rest, ok := strings.Cut(s, "/"); ok {
				s = rest
			}
		}
		o := jsvalue.NewObject()
		o.Set(s, bin)
		m.Set("bin", jsvalue.NewValue(o))
	}
	fixMan(m)
	fixBugs(m)
	fixKeywords(m)
	fixReadme(m)
	fixHomepage(m)
	if len(engines) > 0 && engines[0] != nil {
		if err := fixLicense(m, engines[0]); err != nil {
			return err
		}
	}
	mergeDependencies(m)
	if err := fixPeople(m); err != nil {
		return err
	}
	name, _ := m.Get("name")
	version, _ := m.Get("version")
	m.Set("_id", jsvalue.NewValue(jsvalue.ToString(name)+"@"+jsvalue.ToString(version)))
	return nil
}
