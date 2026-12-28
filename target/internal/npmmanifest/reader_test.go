package npmmanifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReaderRead(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "package.json")
	if e := os.WriteFile(p, nil, 0600); e != nil {
		t.Fatal(e)
	}
	r := Reader{}
	_, e := r.Read(p)
	de, ok := e.(*DocumentError)
	if !ok || de.Code != "EJSONPARSE" || de.File != p || de.Error() != "Failed to parse json\nUnexpected end of JSON input while parsing empty string" {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, []byte(`{"name":"x","version":"v1.0.0"}`), 0600); e != nil {
		t.Fatal(e)
	}
	o, e := r.Read(p)
	if e != nil {
		t.Fatal(e)
	}
	v, _ := o.Get("_id")
	if v.Text != "x@1.0.0" {
		t.Fatal(v)
	}
}
func TestReaderRealisticRoot(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "package.json")
	input := `{"name":"desk","version":"v1.0.0","repository":"org/desk","author":"Ada <ada@example.org> (https://ada.example)","url":{"web":"https://desk.example"},"license":"MIT OR ISC","dependencies":{"@team/a":"1.x","b":"1.x","c":"1.x","d":"1.x","e":"1.x","f":"1.x","g":"1.x","h":"1.x","i":"1.x","missing":"1.x"},"devDependencies":{"dev":"1.x"},"optionalDependencies":{"opt":"1.x"}}`
	if e := os.WriteFile(p, []byte(input), 0600); e != nil {
		t.Fatal(e)
	}
	o, e := new(Reader).Read(p)
	if e != nil {
		t.Fatal(e)
	}
	id, _ := o.Get("_id")
	if id.Text != "desk@1.0.0" {
		t.Fatal(id)
	}
	deps, _ := o.Get("dependencies")
	opt, _ := deps.Object.Get("opt")
	if opt.Text != "1.x" {
		t.Fatal(opt)
	}
	author, _ := o.Get("author")
	email, _ := author.Object.Get("email")
	if email.Text != "ada@example.org" {
		t.Fatal(email)
	}
}
