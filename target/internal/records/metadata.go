package records

import (
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

func NormalizeRepository(s string) string {
	for _, p := range [][2]string{{"git+ssh://git@", "git://"}, {"git+https://github.com", "https://github.com"}, {"git://github.com", "https://github.com"}, {"git@github.com:", "https://github.com/"}} {
		s = strings.Replace(s, p[0], p[1], 1)
	}
	return strings.TrimSuffix(s, ".git")
}
func ProjectMetadata(m, out *jsvalue.Object, schema jsvalue.Value) error {
	private, _ := m.Get("private")
	if jsvalue.Truthy(private) {
		out.Set("private", jsvalue.Bool(true))
	}
	allowed, e := Include(schema, "repository")
	if e != nil {
		return e
	}
	repo, _ := m.Get("repository")
	if allowed && repo.Kind == jsvalue.ObjectKind {
		u, _ := repo.Object.Get("url")
		if u.Kind == jsvalue.StringKind && jsvalue.Truthy(u) {
			out.Set("repository", jsvalue.String(NormalizeRepository(u.Text)))
		}
	}
	allowed, e = Include(schema, "url")
	if e != nil {
		return e
	}
	u, _ := m.Get("url")
	if allowed && u.Kind == jsvalue.ObjectKind {
		web, _ := u.Object.Get("web")
		out.Set("url", web)
	}
	author, _ := m.Get("author")
	if author.Kind == jsvalue.ObjectKind {
		for _, pair := range [][2]string{{"name", "publisher"}, {"email", "email"}, {"url", "url"}} {
			allowed, e = Include(schema, pair[1])
			if e != nil {
				return e
			}
			v, _ := author.Object.Get(pair[0])
			if allowed && jsvalue.Truthy(v) {
				out.Set(pair[1], v)
			}
		}
	}
	return nil
}
