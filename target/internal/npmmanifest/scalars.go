package npmmanifest

import (
	"fmt"
	"regexp"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmsemver"
)

var namepart = regexp.MustCompile(`^[A-Za-z0-9._!~*'()-]+$`)

func FixNameVersion(o *jsvalue.Object) error {
	n, _ := o.Get("name")
	if !jsvalue.Truthy(n) {
		o.Set("name", jsvalue.String(""))
	} else {
		if n.Kind != jsvalue.StringKind {
			return fmt.Errorf("name field must be a string.")
		}
		s := strings.TrimSpace(n.Text)
		valid := namepart.MatchString(s)
		if strings.HasPrefix(s, "@") {
			parts := strings.Split(s[1:], "/")
			valid = len(parts) == 2 && namepart.MatchString(parts[0]) && namepart.MatchString(parts[1])
		}
		if strings.HasPrefix(s, ".") || !valid || strings.EqualFold(s, "node_modules") || strings.EqualFold(s, "favicon.ico") {
			return fmt.Errorf("Invalid name: %q", s)
		}
		o.Set("name", jsvalue.String(s))
	}
	v, _ := o.Get("version")
	if !jsvalue.Truthy(v) {
		o.Set("version", jsvalue.String(""))
		return nil
	}
	if v.Kind != jsvalue.StringKind {
		return fmt.Errorf("Invalid version: \"%s\"", jsvalue.ToString(v))
	}
	if _, e := npmsemver.ParseVersion(v.Text, true); e != nil {
		return fmt.Errorf("Invalid version: \"%s\"", v.Text)
	}
	clean, _ := npmsemver.Clean(v.Text)
	o.Set("version", jsvalue.String(clean))
	return nil
}
func FixDescription(o *jsvalue.Object) {
	d, _ := o.Get("description")
	if jsvalue.Truthy(d) && d.Kind != jsvalue.StringKind {
		o.Delete("description")
		d = jsvalue.Undefined()
	}
	r, _ := o.Get("readme")
	if jsvalue.Truthy(r) && !jsvalue.Truthy(d) {
		if r.Kind != jsvalue.StringKind || r.Text == "ERROR: No README data found!" {
			o.Delete("description")
			return
		}
		lines := strings.Split(strings.TrimSpace(r.Text), "\n")
		s := 0
		for s < len(lines) && lines[s] != "" && strings.HasPrefix(strings.TrimSpace(lines[s]), "#") {
			s++
		}
		e := s + 1
		for e < len(lines) && strings.TrimSpace(lines[e]) != "" {
			e++
		}
		if s > len(lines) {
			s = len(lines)
		}
		if e > len(lines) {
			e = len(lines)
		}
		o.Set("description", jsvalue.String(strings.TrimSpace(strings.Join(lines[s:e], " "))))
	}
}

var personName = regexp.MustCompile(`^[^\(<]+`)
var personMail = regexp.MustCompile(`<([^>]+)>`)
var personURL = regexp.MustCompile(`\(([^\)]+)\)`)

func FixPeople(o *jsvalue.Object) {
	fix := func(v jsvalue.Value) jsvalue.Value {
		if v.Kind != jsvalue.StringKind {
			var n, e, u jsvalue.Value
			if v.Kind == jsvalue.ObjectKind {
				n, _ = v.Object.Get("name")
				e, _ = v.Object.Get("email")
				if !jsvalue.Truthy(e) {
					e, _ = v.Object.Get("mail")
				}
				u, _ = v.Object.Get("url")
				if !jsvalue.Truthy(u) {
					u, _ = v.Object.Get("web")
				}
			}
			s := ""
			if jsvalue.Truthy(n) {
				s = jsvalue.ToString(n)
			}
			if jsvalue.Truthy(e) {
				s += " <" + jsvalue.ToString(e) + ">"
			}
			if jsvalue.Truthy(u) {
				s += " (" + jsvalue.ToString(u) + ")"
			}
			v = jsvalue.String(s)
		}
		p := jsvalue.NewObject()
		if m := personName.FindString(v.Text); strings.TrimSpace(m) != "" {
			p.Set("name", jsvalue.String(strings.TrimSpace(m)))
		}
		if m := personMail.FindStringSubmatch(v.Text); m != nil {
			p.Set("email", jsvalue.String(m[1]))
		}
		if m := personURL.FindStringSubmatch(v.Text); m != nil {
			p.Set("url", jsvalue.String(m[1]))
		}
		return jsvalue.ObjectValue(p)
	}
	if a, _ := o.Get("author"); jsvalue.Truthy(a) {
		o.Set("author", fix(a))
	}
	for _, key := range []string{"maintainers", "contributors"} {
		v, _ := o.Get(key)
		if v.Kind == jsvalue.ArrayKind {
			a := make([]jsvalue.Value, len(v.Array))
			for i, p := range v.Array {
				a[i] = fix(p)
			}
			o.Set(key, jsvalue.Array(a))
		}
	}
}
func FixLicense(o *jsvalue.Object) {
	v, _ := o.Get("license")
	if v.Kind == jsvalue.StringKind && strings.TrimSpace(v.Text) != "" {
		_ = ValidateLicense(v)
	}
}
