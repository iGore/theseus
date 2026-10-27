package licensechecker_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	lc "theseus.local/licensechecker"
	"theseus.local/licensechecker/model"
)

func TestF003RawEnvelopeProductionSelection(t *testing.T) {
	for _, raw := range []string{`[]`, `[null,17,{"custom":true}]`, `true`, `false`, `0`, `17`, `""`, `"abc"`, `null`, `{"name":false}`} {
		for _, production := range []bool{false, true} {
			t.Run(raw+map[bool]string{false: "/all", true: "/production"}[production], func(t *testing.T) {
				dir := t.TempDir()
				child := filepath.Join(dir, "node_modules", "dep")
				if err := os.MkdirAll(child, 0700); err != nil {
					t.Fatal(err)
				}
				for p, body := range map[string]string{filepath.Join(dir, "package.json"): raw, filepath.Join(child, "package.json"): `{"name":"dep","version":"1.0.0","license":"ISC"}`} {
					if err := os.WriteFile(p, []byte(body), 0600); err != nil {
						t.Fatal(err)
					}
				}
				o := model.NewObject()
				o.Set("start", model.String(dir))
				o.Set("production", model.Bool(production))
				result, err := lc.New(model.Environment{CWD: dir}).Scan(context.Background(), model.ScanOptions{Values: o})
				if raw == `null` {
					var f *model.Fault
					if !errors.As(err, &f) || f.Operation != "data.scripts" || result.Records != nil || result.CallbackErr != nil {
						t.Fatalf("null must be terminal: %+v %v", result, err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				want := []string{"dep@1.0.0"}
				// Arrays normalize successfully, but Array.map drops name/declarations.
				// Their installed dep stays extraneous; primitives fail final's in and
				// recover as a synthetic ANY root, unlike an array or a valid empty object.
				if production && (raw[0] == '[' || raw == `{"name":false}`) {
					want = []string{}
				}
				if !reflect.DeepEqual(result.Records.Keys(), want) {
					t.Fatalf("got %v want %v", result.Records.Keys(), want)
				}
				if (len(want) == 0) != (result.CallbackErr != nil) {
					t.Fatalf("empty callback channel %v", result.CallbackErr)
				}
			})
		}
	}
}

func TestF003ArrayViewDerivationAndSharedEdges(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("later README"), 0600); err != nil {
		t.Fatal(err)
	}
	a := model.NewArray(model.String("indexed"))
	a.Set("name", model.String("array"))
	a.Set("version", model.String("1"))
	a.Set("path", model.String(dir))
	a.Set("license", model.String("MIT"))
	n := model.NewNode(a)
	n.Path = dir
	parent := model.NewNode(model.NewObject())
	parent.SetEdge(model.Edge{Name: "array", Node: n})
	parent.Sync()
	n.Parent = parent
	n.Sync()
	if parent.Manifest.Get("dependencies").Object().Get("array").Array() != a || a.Get("parent").Object() != parent.Manifest {
		t.Fatal("typed array edge or parent identity lost")
	}
	format := model.NewObject()
	format.Set("0", model.String("fallback"))
	format.Set("length", model.Number(0))
	result, err := lc.New(model.Environment{CWD: dir}).Derive(context.Background(), n, model.DeriveOptions{CustomFormat: model.ObjectValue(format)})
	if err != nil {
		t.Fatal(err)
	}
	// Projector keeps truthy strings only; non-string length is not emitted.
	if result.Get("0").String() != "indexed" || result.Get("length").Kind() != model.UndefinedKind || a.Get("length").Number() != 1 || result.Get("licenses").String() != "MIT" {
		t.Fatalf("array projection %+v", result.Keys())
	}
	if a.Get("readme").String() != "later README" || parent.Manifest.Get("dependencies").Object().Get("array").Array().Get("readme").String() != "later README" {
		t.Fatal("array mutable README not shared")
	}
}
