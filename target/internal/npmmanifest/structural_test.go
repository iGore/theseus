package npmmanifest

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestFixRepository(t *testing.T) {
	for _, tc := range []struct{ in, out string }{{"org/desk", "git+https://github.com/org/desk.git"}, {"https://example.org/repo.git", "https://example.org/repo.git"}} {
		o := jsvalue.NewObject()
		o.Set("repository", jsvalue.String(tc.in))
		FixRepository(o)
		r, _ := o.Get("repository")
		v, _ := r.Object.Get("url")
		if v.Text != tc.out {
			t.Fatal(v)
		}
	}
}
func TestFixDependencies(t *testing.T) {
	o := jsvalue.NewObject()
	d := jsvalue.NewObject()
	d.Set("b", jsvalue.String("1.x"))
	d.Set("x", jsvalue.Number(7))
	opt := jsvalue.NewObject()
	opt.Set("b", jsvalue.String("2.x"))
	o.Set("dependencies", jsvalue.ObjectValue(d))
	o.Set("optionalDependencies", jsvalue.ObjectValue(opt))
	FixDependencies(o)
	v, _ := d.Get("b")
	if v.Text != "2.x" {
		t.Fatal(v)
	}
	if _, ok := d.Get("x"); ok {
		t.Fatal("x remains")
	}
}
func TestFixPackageFields(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("name", jsvalue.String("x"))
	o.Set("bin", jsvalue.String("cli.js"))
	FixPackageFields(o)
	v, _ := o.Get("readme")
	if v.Text != "ERROR: No README data found!" {
		t.Fatal(v)
	}
	b, _ := o.Get("bin")
	x, _ := b.Object.Get("x")
	if x.Text != "cli.js" {
		t.Fatal(x)
	}
}
