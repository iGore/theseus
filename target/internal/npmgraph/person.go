package npmgraph

import (
	"regexp"
	"strings"

	"theseus/license-checker/internal/jsvalue"
)

type Person struct{ Name, Email, URL string }

var personName = regexp.MustCompile(`^[^<(]+`)
var personEmail = regexp.MustCompile(`<([^>]+)>`)
var personURL = regexp.MustCompile(`\(([^)]+)\)`)

func NormalizePerson(value any) Person {
	if v, ok := value.(jsvalue.Value); ok {
		value = v.Data
	}
	if obj, ok := value.(*jsvalue.Object); ok {
		values := make(map[string]any)
		for _, k := range []string{"name", "email", "mail", "url", "web"} {
			v, _ := obj.Get(k)
			if jsvalue.Truthy(v) {
				values[k] = jsvalue.ToString(v)
			}
		}
		value = values
	}
	s, ok := value.(string)
	if !ok {
		if obj, ok := value.(map[string]any); ok {
			name, _ := obj["name"].(string)
			email, _ := obj["email"].(string)
			if email == "" {
				email, _ = obj["mail"].(string)
			}
			url, _ := obj["url"].(string)
			if url == "" {
				url, _ = obj["web"].(string)
			}
			s = name
			if email != "" {
				s += " <" + email + ">"
			}
			if url != "" {
				s += " (" + url + ")"
			}
		}
	}
	var p Person
	p.Name = strings.TrimSpace(personName.FindString(s))
	if v := personEmail.FindStringSubmatch(s); v != nil {
		p.Email = v[1]
	}
	if v := personURL.FindStringSubmatch(s); v != nil {
		p.URL = v[1]
	}
	return p
}
