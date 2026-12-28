package records

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/installed"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/localfs"
)

func TestAssemble(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"name":"desk","version":"v1.0.0","repository":"org/desk","author":"Ada <ada@example.org> (https://ada.example)","url":{"web":"https://desk.example"},"license":"MIT OR ISC","dependencies":{"@team/a":"1.x","b":"1.x","c":"1.x","d":"1.x","e":"1.x","f":"1.x","g":"1.x","h":"1.x","i":"1.x","missing":"1.x"},"devDependencies":{"dev":"1.x"},"optionalDependencies":{"opt":"1.x"}}`
	if e := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0600); e != nil {
		t.Fatal(e)
	}
	n, e := new(installed.Resolver).Resolve(dir, installed.Options{Dev: true})
	if e != nil {
		t.Fatal(e)
	}
	schema := jsvalue.ParseJSON([]byte(`{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`))
	a := Assembler{Collector: evidence.Collector{FS: localfs.OS{}}}
	s, e := a.Assemble(n, Options{Schema: schema, Relative: true, Root: dir})
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Keys()) != 1 || s.Keys()[0] != "desk@1.0.0" {
		t.Fatal(s.Keys())
	}
	out, _ := s.Get("desk@1.0.0")
	parts := []string{}
	for _, k := range out.Keys() {
		v, _ := out.Get(k)
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(v.Text)
		parts = append(parts, string(kb)+":"+string(vb))
	}
	got := `{"desk@1.0.0":{` + strings.Join(parts, ",") + `}}`
	want := `{"desk@1.0.0":{"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","name":"desk","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}}`
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	if _, e = a.Assemble(nil, Options{}); e == nil || e.Error() != "TypeError: Cannot read properties of undefined (reading 'name')" {
		t.Fatal(e)
	}
}
func TestAssembleNoEvidenceRemainsUnknown(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"name":"x","version":"1.0.0"}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := new(installed.Resolver).Resolve(dir, installed.Options{})
	if err != nil {
		t.Fatal(err)
	}
	a := Assembler{Collector: evidence.Collector{FS: localfs.OS{}}}
	set, err := a.Assemble(root, Options{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	row, ok := set.Get("x@1.0.0")
	if !ok {
		t.Fatal(set.Keys())
	}
	license, _ := row.Get("licenses")
	if license.Kind != jsvalue.StringKind || license.Text != "UNKNOWN" {
		t.Fatal(license)
	}
}
