package npmmanifest

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestFixNameVersion(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("name", jsvalue.String(" x "))
	o.Set("version", jsvalue.String("v1.0.0"))
	if e := FixNameVersion(o); e != nil {
		t.Fatal(e)
	}
	n, _ := o.Get("name")
	v, _ := o.Get("version")
	if n.Text != "x" || v.Text != "1.0.0" {
		t.Fatal(n, v)
	}
	o.Set("version", jsvalue.String("not-a-version"))
	if e := FixNameVersion(o); e == nil || e.Error() != `Invalid version: "not-a-version"` {
		t.Fatal(e)
	}
}
func TestFixDescription(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("readme", jsvalue.String("# Title\n\nHello world\n"))
	FixDescription(o)
	v, _ := o.Get("description")
	if v.Text != "Hello world" {
		t.Fatal(v)
	}
	o.Set("description", jsvalue.String("B data"))
	FixDescription(o)
	v, _ = o.Get("description")
	if v.Text != "B data" {
		t.Fatal(v)
	}
}
func TestFixPeople(t *testing.T) {
	o := jsvalue.NewObject()
	person := jsvalue.NewObject()
	person.Set("name", jsvalue.String("Ada"))
	person.Set("mail", jsvalue.String("ada@example.org"))
	person.Set("web", jsvalue.String("https://ada.example"))
	o.Set("author", jsvalue.ObjectValue(person))
	FixPeople(o)
	a, _ := o.Get("author")
	email, _ := a.Object.Get("email")
	url, _ := a.Object.Get("url")
	if email.Text != "ada@example.org" || url.Text != "https://ada.example" {
		t.Fatal(a)
	}
}
func TestFixLicense(t *testing.T) {
	for _, s := range []string{"Apache", "MIT"} {
		o := jsvalue.NewObject()
		o.Set("license", jsvalue.String(s))
		FixLicense(o)
		v, _ := o.Get("license")
		if v.Text != s {
			t.Fatal(v)
		}
	}
}
