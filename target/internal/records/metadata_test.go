package records

import (
	"reflect"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestNormalizeRepository(t *testing.T) {
	for _, tc := range []struct{ in, out string }{{"git+ssh://git@github.com/org/desk.git", "https://github.com/org/desk"}, {"https://example.org/repo.git", "https://example.org/repo"}} {
		if got := NormalizeRepository(tc.in); got != tc.out {
			t.Fatal(got)
		}
	}
}
func TestProjectMetadata(t *testing.T) {
	m := jsvalue.NewObject()
	repo := jsvalue.NewObject()
	repo.Set("url", jsvalue.String("git+https://github.com/org/desk.git"))
	m.Set("repository", jsvalue.ObjectValue(repo))
	u := jsvalue.NewObject()
	u.Set("web", jsvalue.String("https://desk.example"))
	m.Set("url", jsvalue.ObjectValue(u))
	a := jsvalue.NewObject()
	a.Set("name", jsvalue.String("Ada"))
	a.Set("email", jsvalue.String("ada@example.org"))
	a.Set("url", jsvalue.String("https://ada.example"))
	m.Set("author", jsvalue.ObjectValue(a))
	out := jsvalue.NewObject()
	if e := ProjectMetadata(m, out, jsvalue.Undefined()); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(out.Keys(), []string{"repository", "url", "publisher", "email"}) {
		t.Fatal(out.Keys())
	}
	for k, w := range map[string]string{"repository": "https://github.com/org/desk", "url": "https://ada.example", "publisher": "Ada", "email": "ada@example.org"} {
		v, _ := out.Get(k)
		if v.Text != w {
			t.Fatal(k, v)
		}
	}
}
