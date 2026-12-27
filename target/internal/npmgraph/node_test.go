package npmgraph

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestNewAnySentinel(t *testing.T) {
	a, b := NewAnySentinel(), NewAnySentinel()
	var requirement any = a
	copy := requirement
	if a == b || copy != a {
		t.Fatal("sentinel identity not preserved")
	}
}

func TestNewNode(t *testing.T) {
	a, b := NewNode(), NewNode()
	if a == b || a.Children == nil || a.Unmet == nil || a.Requirements == nil || len(a.Children)+len(a.Unmet)+len(a.Requirements) != 0 {
		t.Fatal("nodes must have distinct identities and empty collections")
	}
}

func TestNewArrayRoot(t *testing.T) {
	n := NewArrayRoot()
	var keys []string
	for _, field := range n.OwnFields {
		keys = append(keys, field.Key)
	}
	if !n.ArrayRoot || !n.Root || n.Extraneous || len(n.Children) != 0 || !reflect.DeepEqual(keys, []string{"dependencies", "peerDependencies", "root", "extraneous"}) {
		t.Fatalf("unexpected array root: %+v", n)
	}
}

func TestCopyManifest(t *testing.T) {
	child := jsvalue.NewObject()
	child.Set("b", jsvalue.NewValue(1))
	root := jsvalue.NewObject()
	root.Set("a", jsvalue.NewValue(child))
	copied := CopyManifest(jsvalue.NewValue(root)).Data.(*jsvalue.Object)
	v, _ := copied.Get("a")
	got := v.Data.(*jsvalue.Object)
	b, _ := got.Get("b")
	if copied == root || got == child || b.Data != float64(1) || !reflect.DeepEqual(copied.OwnKeys(), []string{"a"}) {
		t.Fatal("manifest copy is not independent and ordered")
	}
}

func TestCopyRequirements(t *testing.T) {
	child := jsvalue.NewObject()
	root := jsvalue.NewObject()
	root.Set("a", jsvalue.NewValue(child))
	copy := CopyRequirements(jsvalue.NewValue(root)).Data.(*jsvalue.Object)
	v, _ := copy.Get("a")
	if copy == root || v.Data.(*jsvalue.Object) == child || len(v.Data.(*jsvalue.Object).OwnKeys()) != 0 {
		t.Fatal("requirement snapshot must be independent")
	}
}

func TestReadNode(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "deep")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	n, err := ReadNode(dir)
	if err != nil || n.ID != "deep@1.0.0" || n.Path != dir || len(n.Children) != 0 {
		t.Fatalf("%+v %v", n, err)
	}
}
