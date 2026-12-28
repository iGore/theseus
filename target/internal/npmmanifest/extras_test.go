package npmmanifest

import (
	"os"
	"path/filepath"
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestSelectREADME(t *testing.T) {
	if SelectREADME([]string{"README", "README.md"}) != "README.md" || SelectREADME(nil) != "" {
		t.Fatal("wrong selection")
	}
}
func TestReadExtras(t *testing.T) {
	dir := t.TempDir()
	o := jsvalue.NewObject()
	if e := ReadExtras(dir, o); e != nil {
		t.Fatal(e)
	}
	if _, ok := o.Get("readme"); ok {
		t.Fatal("unexpected readme")
	}
	if e := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Hello"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := ReadExtras(dir, o); e != nil {
		t.Fatal(e)
	}
	v, _ := o.Get("readme")
	if v.Text != "Hello" {
		t.Fatal(v)
	}
}
func TestReadExtrasNormalizeBin(t *testing.T) {
	dir := t.TempDir()
	o := jsvalue.NewObject()
	o.Set("name", jsvalue.String("pkg"))
	o.Set("bin", jsvalue.String("cli.js"))
	if e := ReadExtras(dir, o); e != nil {
		t.Fatal(e)
	}
	v, _ := o.Get("bin")
	if v.Kind != jsvalue.ObjectKind {
		t.Fatalf("bin kind: %v", v.Kind)
	}
}
func TestReadExtrasNormalizeBinArray(t *testing.T) {
	o := jsvalue.NewObject()
	o.Set("bin", jsvalue.Array([]jsvalue.Value{jsvalue.String("bin/tool")}))
	if e := ReadExtras(t.TempDir(), o); e != nil {
		t.Fatal(e)
	}
	v, _ := o.Get("bin")
	if v.Kind != jsvalue.ObjectKind {
		t.Fatalf("bin kind: %v", v.Kind)
	}
}
