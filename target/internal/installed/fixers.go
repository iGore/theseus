package installed

import (
	"fmt"
	"regexp"
	"strings"
	"theseus.local/licensechecker/internal/jscompat"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

var safeName = regexp.MustCompile(`^[A-Za-z0-9_!~*'().-]+$`)
var namePerson = regexp.MustCompile(`^([^\(<]+)`)
var emailPerson = regexp.MustCompile(`<([^>]+)>`)
var urlPerson = regexp.MustCompile(`\(([^)]+)\)`)
var emailRE = regexp.MustCompile(`^.+@.*\..+$`)

func person(v model.Value) model.Value {
	if v.Kind() != model.StringKind {
		s := ""
		if model.Truthy(property(v, "name")) {
			s = rawText(property(v, "name"))
		}
		e := property(v, "email")
		if !model.Truthy(e) {
			e = property(v, "mail")
		}
		u := property(v, "url")
		if !model.Truthy(u) {
			u = property(v, "web")
		}
		if model.Truthy(e) {
			s += " <" + rawText(e) + ">"
		}
		if model.Truthy(u) {
			s += " (" + rawText(u) + ")"
		}
		v = textValue(s)
	}
	s := rawText(v)
	r := model.NewObject()
	if m := namePerson.FindStringSubmatch(s); m != nil && jsTrim(m[1]) != "" {
		r.Set("name", textValue(jsTrim(m[1])))
	}
	if m := emailPerson.FindStringSubmatch(s); m != nil {
		r.Set("email", textValue(m[1]))
	}
	if m := urlPerson.FindStringSubmatch(s); m != nil {
		r.Set("url", textValue(m[1]))
	}
	return model.ObjectValue(r)
}

var protocolRE = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

// Legacy url.parse detects protocol before path decoding; a malformed escape
// in the path must not cause a second "http://" to be prepended.
func protocol(s string) bool { return protocolRE.MatchString(jsTrim(s)) }
func description(s string) string {
	if s == "ERROR: No README data found!" {
		return ""
	}
	ls := strings.Split(jsTrim(s), "\n")
	start := 0
	for start < len(ls) && strings.HasPrefix(jsTrim(ls[start]), "#") {
		start++
	}
	end := start + 1
	for end < len(ls) && jsTrim(ls[end]) != "" {
		end++
	}
	if start >= len(ls) {
		return ""
	}
	return jsTrim(strings.Join(ls[start:end], " "))
}
func (n *Normalizer) fix(o model.PropertyView, warn func(string, ...any)) error {
	if s := obj(o, "scripts"); s != nil && s.Get("install").String() == "node-gyp rebuild" && !truth(s, "preinstall") {
		o.Set("gypfile", model.Bool(true))
	}
	name := o.Get("name")
	if !model.Truthy(name) {
		o.Set("name", model.String(""))
	} else {
		if name.Kind() != model.StringKind {
			return fmt.Errorf("name field must be a string.")
		}
		s := jsTrim(name.String())
		valid := safeName.MatchString(s)
		if strings.HasPrefix(s, "@") {
			p := strings.Split(s[1:], "/")
			valid = len(p) == 2 && safeName.MatchString(p[0]) && safeName.MatchString(p[1])
		}
		if !valid || strings.HasPrefix(s, ".") || strings.EqualFold(s, "node_modules") || strings.EqualFold(s, "favicon.ico") {
			return fmt.Errorf("Invalid name: %q", s)
		}
		o.Set("name", model.String(s))
	}
	for _, name := range coreModuleNames {
		if name == o.Get("name").String() {
			warn("conflictingName", name)
		}
	}
	v := o.Get("version")
	if !model.Truthy(v) {
		o.Set("version", model.String(""))
	} else if v.Kind() != model.StringKind || v.JSString().Len() > 256 || regexp.MustCompile(`[`+jscompat.SpaceRunes+`]$`).MatchString(v.String()) || n.versions.Clean(v.String()) == "" {
		return fmt.Errorf("Invalid version: %q", stringOf(v))
	} else {
		o.Set("version", model.String(n.versions.Clean(v.String())))
	}
	if truth(o, "description") && o.Get("description").Kind() != model.StringKind {
		warn("nonStringDescription")
		o.Delete("description")
	}
	if truth(o, "readme") && !truth(o, "description") {
		if o.Get("readme").Kind() != model.StringKind {
			return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "readme.trim"}
		}
		if o.Get("readme").String() == "ERROR: No README data found!" {
			o.Delete("description")
		} else {
			o.Set("description", textValue(description(rawText(o.Get("readme")))))
		}
	}
	if !truth(o, "description") {
		warn("missingDescription")
	}
	if a := o.Get("repositories"); model.Truthy(a) {
		warn("repositories")
		o.Set("repository", property(a, "0"))
	}
	if !truth(o, "repository") {
		warn("missingRepository")
	}
	if o.Get("repository").Kind() == model.StringKind {
		r := model.NewObject()
		r.Set("type", model.String("git"))
		r.Set("url", o.Get("repository"))
		o.Set("repository", model.ObjectValue(r))
	}
	if r := obj(o, "repository"); r != nil {
		h, err := parseHost(r.Get("url").String())
		if err != nil {
			return err
		}
		if h != nil {
			r.Set("url", model.String(h.value(true)))
		}
		if model.Truthy(r.Get("url")) && r.Get("url").Kind() != model.StringKind {
			return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "repository.url.match"}
		}
		if regexp.MustCompile(`github.com/[^/]+/[^/]+\.git\.git$`).MatchString(r.Get("url").String()) {
			warn("brokenGitUrl", r.Get("url").String())
		}
	}
	if truth(o, "modules") {
		warn("deprecatedModules")
		o.Delete("modules")
	}
	if truth(o, "scripts") && obj(o, "scripts") == nil && o.Get("scripts").Kind() != model.ArrayKind {
		warn("nonObjectScripts")
		o.Delete("scripts")
		return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "Object.keys(scripts)", Message: "Cannot convert undefined or null to object"}
	}
	if scripts := o.Get("scripts"); model.Truthy(scripts) {
		keys, err := model.OwnKeys(scripts)
		if err != nil {
			return err
		}
		for _, k := range keys {
			if property(scripts, k).Kind() != model.StringKind {
				warn("nonStringScript")
				deleteProperty(scripts, k)
				continue
			}
			for _, x := range scriptTypos {
				if k == x[0] && !model.Truthy(property(scripts, x[1])) {
					warn("typo", "scripts['"+x[0]+"']", "scripts['"+x[1]+"']")
				}
			}
		}
	}
	filter := func(key string) {
		badArray, badItem := "nonArrayFiles", "invalidFilename"
		switch key {
		case "keywords":
			badArray, badItem = "nonArrayKeywords", "nonStringKeyword"
		}
		v := o.Get(key)
		if !model.Truthy(v) {
			return
		}
		if a := v.Array(); a != nil {
			b := model.NewArray()
			for i := range a.Elements {
				x, present := a.LookupIndex(i)
				if !present {
					continue
				}
				if x.Kind() == model.StringKind && model.Truthy(x) {
					b.Elements = append(b.Elements, x)
				} else {
					if badItem == "nonStringKeyword" {
						warn(badItem)
					} else {
						warn(badItem, stringOf(x))
					}
				}
			}
			o.Set(key, model.ArrayValue(b))
		} else {
			warn(badArray)
			o.Delete(key)
		}
	}
	filter("files")
	if v := o.Get("bin"); v.Kind() == model.StringKind && model.Truthy(v) {
		b := model.NewObject()
		b.Set(o.Get("name").String(), v)
		o.Set("bin", model.ObjectValue(b))
	}
	if v := o.Get("man"); v.Kind() == model.StringKind && model.Truthy(v) {
		o.Set("man", model.ArrayValue(model.NewArray(v)))
	}
	repo := obj(o, "repository")
	var h *hosted
	if repo != nil {
		var err error
		h, err = parseHost(repo.Get("url").String())
		if err != nil {
			return err
		}
	}
	if !truth(o, "bugs") && h != nil && h.bugs() != "" {
		b := model.NewObject()
		b.Set("url", model.String(h.bugs()))
		o.Set("bugs", model.ObjectValue(b))
	} else if truth(o, "bugs") {
		b := o.Get("bugs")
		out := model.NewObject()
		if b.Kind() == model.StringKind {
			if emailRE.MatchString(b.String()) {
				out.Set("email", b)
			} else if protocol(b.String()) {
				out.Set("url", b)
			} else {
				warn("nonEmailUrlBugsString")
			}
		} else if b.Object() != nil {
			bo := b.Object()
			for _, x := range bugTypos {
				if v, ok := bo.Lookup(x[0]); ok {
					warn("typo", "bugs['"+x[0]+"']", "bugs['"+x[1]+"']")
					bo.Set(x[1], v)
					bo.Delete(x[0])
				}
			}
			for _, k := range []string{"url", "email"} {
				x := bo.Get(k)
				if x.Kind() == model.StringKind && ((k == "url" && protocol(x.String())) || (k == "email" && emailRE.MatchString(x.String()))) {
					out.Set(k, x)
				} else if model.Truthy(x) {
					if k == "url" {
						warn("nonUrlBugsUrlField")
					} else {
						warn("nonEmailBugsEmailField")
					}
				}
			}
		}
		if len(out.Keys()) == 0 {
			warn("emptyNormalizedBugs")
			o.Delete("bugs")
		} else {
			o.Set("bugs", model.ObjectValue(out))
		}
	}
	if v := o.Get("keywords"); v.Kind() == model.StringKind {
		a := model.NewArray()
		for _, s := range regexp.MustCompile(`,[`+jscompat.SpaceRunes+`]+`).Split(rawText(v), -1) {
			a.Elements = append(a.Elements, textValue(s))
		}
		o.Set("keywords", model.ArrayValue(a))
	}
	filter("keywords")
	if !truth(o, "readme") {
		warn("missingReadme")
		o.Set("readme", model.String("ERROR: No README data found!"))
	}
	if !truth(o, "homepage") && h != nil {
		o.Set("homepage", model.String(h.docs()))
	}
	if truth(o, "homepage") {
		v := o.Get("homepage")
		if v.Kind() != model.StringKind {
			warn("nonUrlHomepage")
			o.Delete("homepage")
		} else if !protocol(v.String()) {
			warn("missingProtocolHomepage")
			o.Set("homepage", textValue("http://"+rawText(v)))
		}
	}
	for _, key := range []string{"dependencies", "devDependencies", "optionalDependencies"} {
		v := o.Get(key)
		if !model.Truthy(v) {
			continue
		}
		if v.Kind() == model.StringKind {
			a := model.NewArray()
			for _, s := range regexp.MustCompile(`[`+jscompat.SpaceRunes+`,]+`).Split(jsTrim(rawText(v)), -1) {
				a.Elements = append(a.Elements, textValue(s))
			}
			v = model.ArrayValue(a)
		}
		if a := v.Array(); a != nil {
			warn("deprecatedArrayDependencies", key)
			d := model.NewObject()
			for i := range a.Elements {
				x, present := a.LookupIndex(i)
				if !present {
					continue
				}
				if x.Kind() != model.StringKind {
					continue
				}
				s := jsTrim(rawText(x))
				loc := regexp.MustCompile(`:?[@` + jscompat.SpaceRunes + `><=]`).FindStringIndex(s)
				if loc == nil {
					d.OrdinarySet(s, model.String(""))
				} else {
					d.OrdinarySet(s[:loc[0]], textValue(strings.TrimPrefix(jsTrim(s[loc[0]:]), "@")))
				}
			}
			v = model.ObjectValue(d)
		}
		o.Set(key, v)
	}
	if optional := o.Get("optionalDependencies"); model.Truthy(optional) {
		d := o.Get("dependencies")
		if !model.Truthy(d) {
			d = model.ObjectValue(model.NewObject())
		}
		keys, err := model.OwnKeys(optional)
		if err != nil {
			return err
		}
		for _, k := range keys {
			if err := setProperty(d, k, property(optional, k)); err != nil {
				return err
			}
		}
		o.Set("dependencies", d)
	}
	if truth(o, "bundledDependencies") && !truth(o, "bundleDependencies") {
		o.Set("bundleDependencies", o.Get("bundledDependencies"))
		o.Delete("bundledDependencies")
	}
	if truth(o, "bundleDependencies") {
		if a := o.Get("bundleDependencies").Array(); a != nil {
			kept := model.NewArray()
			for i := range a.Elements {
				x, present := a.LookupIndex(i)
				if !present {
					continue
				}
				if x.Kind() != model.StringKind || !model.Truthy(x) {
					warn("nonStringBundleDependency", stringOf(x))
					continue
				}
				d := o.Get("dependencies")
				if !model.Truthy(d) {
					d = model.ObjectValue(model.NewObject())
					o.Set("dependencies", d)
				}
				key := model.KeyString(x.JSString())
				own, err := dependencyHasOwn(d, key)
				if err != nil {
					return err
				}
				if !own {
					warn("nonDependencyBundleDependency", x.String())
					if err := setProperty(d, key, model.String("*")); err != nil {
						return err
					}
				}
				kept.Elements = append(kept.Elements, x)
			}
			o.Set("bundleDependencies", model.ArrayValue(kept))
		} else {
			warn("nonArrayBundleDependencies")
			o.Delete("bundleDependencies")
		}
	}
	for _, key := range []string{"dependencies", "devDependencies"} {
		if o.Value().Kind() != model.ObjectKind && o.Value().Kind() != model.ArrayKind {
			return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "dependencies in data"}
		}
		v, exists := o.Lookup(key)
		if !exists {
			continue
		}
		d := v.Object()
		if d == nil {
			warn("nonObjectDependencies", key)
			o.Delete(key)
			continue
		}
		for _, k := range d.Keys() {
			x := d.Get(k)
			if x.Kind() != model.StringKind {
				// JSON.stringify is evaluated even when warnings are suppressed.
				s, err := render.EncodeJSON(x, "")
				if err != nil {
					return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "JSON.stringify", Cause: err}
				}
				if x.Kind() == model.UndefinedKind || x.Kind() == model.FunctionKind {
					s = "undefined"
				}
				warn("nonStringDependency", k, s)
				d.Delete(k)
			} else {
				h, err := parseHost(x.String())
				if err != nil {
					return err
				}
				if h != nil {
					d.Set(k, model.String(h.value(false)))
				}
			}
		}
	}
	if truth(o, "author") {
		o.Set("author", person(o.Get("author")))
	}
	for _, key := range []string{"maintainers", "contributors"} {
		if a := o.Get(key).Array(); a != nil {
			b := model.NewArray()
			// Array.map preserves length and gaps; only present slots invoke person.
			b.Elements = make([]model.Value, len(a.Elements))
			for i := range a.Elements {
				v, present := a.LookupIndex(i)
				if !present {
					b.DeleteIndex(i)
					continue
				}
				if v.Kind() == model.NullKind || v.Kind() == model.UndefinedKind {
					return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "person.name"}
				}
				if err := b.SetIndex(i, person(v)); err != nil {
					return err
				}
			}
			o.Set(key, model.ArrayValue(b))
		}
	}
	for _, x := range topLevelTypos {
		own, err := dependencyHasOwn(o.Value(), x[0])
		if err != nil {
			return &model.Fault{Kind: "Type", Stage: "manifest", Operation: "data.hasOwnProperty", Cause: err}
		}
		if own {
			warn("typo", x[0], x[1])
		}
	}
	o.Set("_id", model.String(o.Get("name").String()+"@"+o.Get("version").String()))
	return nil
}
