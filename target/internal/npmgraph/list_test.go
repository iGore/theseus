package npmgraph

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExpandScopedNames(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "@s", "x"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := expandScopedNames(dir, []string{"@s", "b"})
	if err != nil || !reflect.DeepEqual(got, []string{"@s/x", "b"}) {
		t.Fatalf("%v %v", got, err)
	}
	got, err = expandScopedNames(dir, []string{"@missing", "b"})
	if err == nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestInstalledNames(t *testing.T) {
	dir := t.TempDir()
	got, err := InstalledNames(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
	base := filepath.Join(dir, "node_modules")
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	got, err = InstalledNames(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
	for _, p := range []string{"b", "a", "@scope/z", "@scope/c"} {
		if err := os.MkdirAll(filepath.Join(base, p), 0755); err != nil {
			t.Fatal(err)
		}
	}
	got, err = InstalledNames(dir)
	if err != nil || !reflect.DeepEqual(got, []string{"@scope/c", "@scope/z", "a", "b"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestInstalledNamesScopeFailure(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "node_modules")
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "@scope"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(base, "a"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := InstalledNames(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
}
