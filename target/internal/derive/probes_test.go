package derive

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

// Immutable source-derived static-compat-v1 expectations, NOT live captures.
// Actual records are produced without a renderer or precomputed input records.
func TestSourceDerivedProducers(t *testing.T) {
	const fixtures = "../../../specs/fixtures/source-derived"
	b, err := os.ReadFile(fixtures + "/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Cases []struct{ ID, InputRecords, Options, CustomFormat, NormalizedNode, TreeManifest, Assertions string }
	}
	if err = json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, c := range manifest.Cases {
		if !strings.HasPrefix(c.ID, "P-") {
			continue
		}
		count++
		t.Run(c.ID, func(t *testing.T) {
			root := t.TempDir()
			load := func(name string) model.Value {
				t.Helper()
				b, e := os.ReadFile(fixtures + "/" + name)
				if e != nil {
					t.Fatal(e)
				}
				v, e := orderedjson.DecodeJSON([]byte(strings.ReplaceAll(string(b), "<ROOT>", root)))
				if e != nil {
					t.Fatal(e)
				}
				return v
			}
			node := load(c.NormalizedNode).Object()
			args := load(c.Options).Object()
			format := model.Undefined()
			if c.CustomFormat != "" {
				format = load(c.CustomFormat)
			}
			tree := load(c.TreeManifest).Object().Get("entries").Array()
			names := make([]string, 0, len(tree.Elements))
			for _, entry := range tree.Elements {
				e := entry.Object()
				if e.Get("type").String() != "regular" {
					t.Fatal("unsupported fixture tree entry", e.Get("type"))
				}
				names = append(names, e.Get("path").String())
				p := filepath.Join(root, e.Get("path").String())
				if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
					t.Fatal(err)
				}
				content, e2 := os.ReadFile(filepath.Join(fixtures, filepath.Dir(c.TreeManifest), e.Get("contentFile").String()))
				if e2 != nil {
					t.Fatal(e2)
				}
				if err := os.WriteFile(p, content, 0644); err != nil {
					t.Fatal(err)
				}
			}
			d := New(&orderedFS{names: names}, classifier(), customformat.Projector{}, plainStyle{})
			rec, err := d.DeriveObject(context.Background(), node, Options{CustomFormat: format, Unknown: args.Get("unknown"), Color: args.Get("color"), OriginalArgs: args})
			if err != nil {
				t.Fatal(err)
			}
			var assertions *model.Object
			if c.Assertions != "" {
				assertions = load(c.Assertions).Object()
				for _, key := range assertions.Keys() {
					if !strings.HasPrefix(key, "record.") && !strings.HasPrefix(key, "scanFinal.") && !strings.HasPrefix(key, "mutatedNode.") {
						t.Fatal("unhandled assertion seam", key)
					}
				}
			}
			check := func(prefix string, obj *model.Object) {
				if assertions == nil {
					return
				}
				for _, k := range assertions.Keys() {
					if strings.HasPrefix(k, prefix) {
						assertValue(t, obj.Get(strings.TrimPrefix(k, prefix)), assertions.Get(k))
					}
				}
			}
			check("preNormalizationRecord.", rec)
			check("preFinalRecord.", rec)
			check("mutatedNode.", node)
			check("record.", rec)
			if err = d.NormalizeRecord(rec, args.Get("unknown"), args.Get("color")); err != nil {
				t.Fatal(err)
			}
			check("scanFinal.", rec)
			expected := load(c.InputRecords).Object()
			keys := expected.Keys()
			if len(keys) != 1 {
				t.Fatal(keys)
			}
			// Supply F-003's documented identity at this normalized-node seam;
			// this is not evidence of graph traversal, pruning, or sorting.
			name, e := model.ToJSString(node.OrdinaryGet("name"))
			if e != nil {
				t.Fatal(e)
			}
			version, e := model.ToJSString(node.OrdinaryGet("version"))
			if e != nil {
				t.Fatal(e)
			}
			units := append(name.Units(), '@')
			units = append(units, version.Units()...)
			actual := model.NewObject()
			actual.OrdinarySet(model.KeyString(model.JSStringFromUnits(units)), model.ObjectValue(rec))
			assertValue(t, model.ObjectValue(actual), model.ObjectValue(expected))
		})
	}
	if count != 15 {
		t.Fatalf("producer matrix count %d", count)
	}
}

func assertValue(t *testing.T, got, want model.Value) {
	t.Helper()
	if got.Kind() != want.Kind() {
		t.Fatalf("kind %v != %v", got.Kind(), want.Kind())
	}
	switch want.Kind() {
	case model.ObjectKind:
		if !reflect.DeepEqual(got.Object().Keys(), want.Object().Keys()) {
			t.Fatalf("ordered keys %v != %v", got.Object().Keys(), want.Object().Keys())
		}
		for _, k := range want.Object().Keys() {
			assertValue(t, got.Object().Get(k), want.Object().Get(k))
		}
	case model.ArrayKind:
		if len(got.Array().Elements) != len(want.Array().Elements) {
			t.Fatal("array length")
		}
		for i, v := range want.Array().Elements {
			assertValue(t, got.Array().Elements[i], v)
		}
	default:
		if !model.StrictEqual(got, want) {
			t.Fatalf("value %v %q != %v %q", got.Kind(), got.String(), want.Kind(), want.String())
		}
	}
}

type plainStyle struct{}

func (plainStyle) BoldRed(s string) string { return s }

type testFS struct{}

func (testFS) ReadFile(ctx context.Context, p string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}
func (testFS) Stat(ctx context.Context, p string) (os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.Stat(p)
}
func (testFS) Lstat(ctx context.Context, p string) (os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.Lstat(p)
}
func (testFS) ReadDirNames(ctx context.Context, p string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.Readdirnames(-1)
}
