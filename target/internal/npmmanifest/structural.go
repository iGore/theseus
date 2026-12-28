package npmmanifest

import (
	"regexp"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

func FixRepository(o *jsvalue.Object) {
	if r, _ := o.Get("repositories"); jsvalue.Truthy(r) {
		if r.Kind == jsvalue.ArrayKind && len(r.Array) > 0 {
			o.Set("repository", r.Array[0])
		} else {
			o.Set("repository", jsvalue.Undefined())
		}
	}
	r, _ := o.Get("repository")
	if !jsvalue.Truthy(r) {
		return
	}
	if r.Kind == jsvalue.StringKind {
		ob := jsvalue.NewObject()
		ob.Set("type", jsvalue.String("git"))
		ob.Set("url", r)
		r = jsvalue.ObjectValue(ob)
		o.Set("repository", r)
	}
	if r.Kind != jsvalue.ObjectKind {
		return
	}
	u, _ := r.Object.Get("url")
	if u.Kind != jsvalue.StringKind || u.Text == "" {
		return
	}
	h, ok := ParseHosted(u.Text)
	if !ok {
		return
	}
	if h.Representation == "shortcut" {
		r.Object.Set("url", jsvalue.String(HostedURLs(h).Repository))
		return
	}
	value := u.Text
	if !strings.Contains(value, ".git") {
		parts := strings.SplitN(value, "#", 2)
		value = parts[0] + ".git"
		if len(parts) == 2 {
			value += "#" + parts[1]
		}
	}
	r.Object.Set("url", jsvalue.String(value))
}
func FixDependencies(o *jsvalue.Object) {
	get := func(k string) jsvalue.Value { v, _ := o.Get(k); return v }
	for _, key := range []string{"dependencies", "devDependencies", "optionalDependencies"} {
		v := get(key)
		if !jsvalue.Truthy(v) {
			continue
		}
		var list []jsvalue.Value
		if v.Kind == jsvalue.StringKind {
			for _, p := range regexp.MustCompile(`[\s,]+`).Split(strings.TrimSpace(v.Text), -1) {
				list = append(list, jsvalue.String(p))
			}
		} else if v.Kind == jsvalue.ArrayKind {
			list = v.Array
		} else {
			continue
		}
		obj := jsvalue.NewObject()
		for _, item := range list {
			if item.Kind != jsvalue.StringKind {
				continue
			}
			p := strings.TrimSpace(item.Text)
			i := strings.IndexAny(p, "@ \t\r\n><=")
			name, version := p, ""
			if i >= 0 {
				name, version = p[:i], strings.TrimSpace(p[i:])
				version = strings.TrimPrefix(version, "@")
			}
			obj.Set(name, jsvalue.String(version))
		}
		o.Set(key, jsvalue.ObjectValue(obj))
	}
	opt := get("optionalDependencies")
	if opt.Kind == jsvalue.ObjectKind {
		d := get("dependencies")
		if !jsvalue.Truthy(d) {
			d = jsvalue.ObjectValue(jsvalue.NewObject())
			o.Set("dependencies", d)
		}
		if d.Kind == jsvalue.ObjectKind {
			for _, k := range opt.Object.Keys() {
				v, _ := opt.Object.Get(k)
				d.Object.Set(k, v)
			}
		}
	}
	bundle := get("bundleDependencies")
	alias := get("bundledDependencies")
	if jsvalue.Truthy(alias) && !jsvalue.Truthy(bundle) {
		bundle = alias
		o.Set("bundleDependencies", bundle)
		o.Delete("bundledDependencies")
	}
	if jsvalue.Truthy(bundle) {
		if bundle.Kind != jsvalue.ArrayKind {
			o.Delete("bundleDependencies")
		} else {
			valid := []jsvalue.Value{}
			for _, v := range bundle.Array {
				if v.Kind != jsvalue.StringKind || v.Text == "" {
					continue
				}
				valid = append(valid, v)
				d := get("dependencies")
				if !jsvalue.Truthy(d) {
					d = jsvalue.ObjectValue(jsvalue.NewObject())
					o.Set("dependencies", d)
				}
				if d.Kind == jsvalue.ObjectKind {
					if _, ok := d.Object.Get(v.Text); !ok {
						d.Object.Set(v.Text, jsvalue.String("*"))
					}
				}
			}
			o.Set("bundleDependencies", jsvalue.Array(valid))
		}
	}
	for _, key := range []string{"dependencies", "devDependencies"} {
		d, exists := o.Get(key)
		if !exists {
			continue
		}
		if d.Kind != jsvalue.ObjectKind {
			o.Delete(key)
			continue
		}
		for _, k := range d.Object.Keys() {
			v, _ := d.Object.Get(k)
			if v.Kind != jsvalue.StringKind {
				d.Object.Delete(k)
				continue
			}
			if h, ok := ParseHosted(v.Text); ok && h.Representation == "shortcut" {
				d.Object.Set(k, jsvalue.String(h.Type+":"+h.User+"/"+h.Project+func() string {
					if h.Committish != "" {
						return "#" + h.Committish
					}
					return ""
				}()))
			}
		}
	}
}
func FixPackageFields(o *jsvalue.Object) {
	for _, field := range []string{"modules", "scripts", "files", "bin", "man", "bugs", "keywords", "readme", "homepage"} {
		fixPackageField(o, field)
	}
}
func fixPackageField(o *jsvalue.Object, key string) {
	v, _ := o.Get(key)
	switch key {
	case "modules":
		if jsvalue.Truthy(v) {
			o.Delete(key)
		}
	case "scripts":
		if jsvalue.Truthy(v) {
			if v.Kind != jsvalue.ObjectKind {
				o.Delete(key)
			} else {
				for _, k := range v.Object.Keys() {
					x, _ := v.Object.Get(k)
					if x.Kind != jsvalue.StringKind {
						v.Object.Delete(k)
					}
				}
			}
		}
	case "files", "keywords":
		if key == "keywords" && v.Kind == jsvalue.StringKind {
			parts := regexp.MustCompile(`,\s+`).Split(v.Text, -1)
			a := []jsvalue.Value{}
			for _, p := range parts {
				a = append(a, jsvalue.String(p))
			}
			v = jsvalue.Array(a)
			o.Set(key, v)
		}
		if jsvalue.Truthy(v) {
			if v.Kind != jsvalue.ArrayKind {
				o.Delete(key)
			} else {
				a := []jsvalue.Value{}
				for _, x := range v.Array {
					if x.Kind == jsvalue.StringKind && x.Text != "" {
						a = append(a, x)
					}
				}
				o.Set(key, jsvalue.Array(a))
			}
		}
	case "bin":
		if v.Kind == jsvalue.StringKind && jsvalue.Truthy(v) {
			name, _ := o.Get("name")
			n := name.Text
			if strings.HasPrefix(n, "@") && strings.Contains(n, "/") {
				n = strings.SplitN(n, "/", 2)[1]
			}
			obj := jsvalue.NewObject()
			obj.Set(n, v)
			o.Set(key, jsvalue.ObjectValue(obj))
		}
	case "man":
		if v.Kind == jsvalue.StringKind && jsvalue.Truthy(v) {
			o.Set(key, jsvalue.Array([]jsvalue.Value{v}))
		}
	case "readme":
		if !jsvalue.Truthy(v) {
			o.Set(key, jsvalue.String("ERROR: No README data found!"))
		}
	case "bugs":
		repo, _ := o.Get("repository")
		if !jsvalue.Truthy(v) && repo.Kind == jsvalue.ObjectKind {
			u, _ := repo.Object.Get("url")
			if h, ok := ParseHosted(u.Text); ok {
				b := jsvalue.NewObject()
				b.Set("url", jsvalue.String(HostedURLs(h).Bugs))
				o.Set(key, jsvalue.ObjectValue(b))
			}
		} else if v.Kind == jsvalue.ObjectKind {
			// Indexed bugs typo mapping: web and name alias url.
			for _, k := range v.Object.Keys() {
				if k == "web" || k == "name" {
					x, _ := v.Object.Get(k)
					v.Object.Set("url", x)
					v.Object.Delete(k)
				}
			}
			b := jsvalue.NewObject()
			u, _ := v.Object.Get("url")
			e, _ := v.Object.Get("email")
			if u.Kind == jsvalue.StringKind && strings.Contains(u.Text, ":") {
				b.Set("url", u)
			}
			if e.Kind == jsvalue.StringKind && regexp.MustCompile(`^.+@.*\..+$`).MatchString(e.Text) {
				b.Set("email", e)
			}
			if len(b.Keys()) > 0 {
				o.Set(key, jsvalue.ObjectValue(b))
			} else {
				o.Delete(key)
			}
		} else if v.Kind == jsvalue.StringKind && v.Text != "" {
			b := jsvalue.NewObject()
			if strings.Contains(v.Text, "@") && strings.Contains(v.Text, ".") {
				b.Set("email", v)
			} else if strings.Contains(v.Text, ":") {
				b.Set("url", v)
			}
			if len(b.Keys()) > 0 {
				o.Set(key, jsvalue.ObjectValue(b))
			} else {
				o.Delete(key)
			}
		}
	case "homepage":
		if !jsvalue.Truthy(v) {
			repo, _ := o.Get("repository")
			if repo.Kind == jsvalue.ObjectKind {
				u, _ := repo.Object.Get("url")
				if h, ok := ParseHosted(u.Text); ok {
					v = jsvalue.String(HostedURLs(h).Homepage)
					o.Set(key, v)
				}
			}
		}
		if jsvalue.Truthy(v) {
			if v.Kind != jsvalue.StringKind {
				o.Delete(key)
			} else if !strings.Contains(v.Text, ":") {
				o.Set(key, jsvalue.String("http://"+v.Text))
			}
		}
	}
}
