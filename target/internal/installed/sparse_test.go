package installed

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func TestArrayPropertyMutationPresence(t *testing.T) {
	a := model.NewArray(model.String("old"))
	v := model.ArrayValue(a)
	deleteProperty(v, "0")
	if _, ok := a.LookupIndex(0); ok || len(a.Elements) != 1 {
		t.Fatal("delete must leave an absent slot without shrinking")
	}
	if err := setProperty(v, "0", model.Undefined()); err != nil {
		t.Fatal(err)
	}
	if x, ok := a.LookupIndex(0); !ok || x.Kind() != model.UndefinedKind {
		t.Fatal("assignment of Undefined must restore presence")
	}
	if err := setProperty(v, "3", model.String("new")); err != nil {
		t.Fatal(err)
	}
	if x, ok := a.LookupIndex(3); !ok || x.String() != "new" || len(a.Elements) != 4 {
		t.Fatal("indexed extension must use own slots")
	}
	for _, k := range []string{"01", "-0", "+1", "1.0", "4294967295", "4294967296"} {
		if err := setProperty(v, k, model.String(k)); err != nil {
			t.Fatal(err)
		}
		if x, ok := a.Properties.Lookup(k); !ok || x.String() != k {
			t.Fatalf("noncanonical index %q is an extra", k)
		}
		deleteProperty(v, k)
		if _, ok := a.Properties.Lookup(k); ok {
			t.Fatalf("extra %q not deleted", k)
		}
	}
	keys, err := model.OwnKeys(v)
	if err != nil || !reflect.DeepEqual(keys, []string{"0", "3"}) {
		t.Fatalf("keys %v: %v", keys, err)
	}
}

func TestArrayIndexNames(t *testing.T) {
	for _, tt := range []struct {
		key   string
		index int
		valid bool
	}{
		{"0", 0, true}, {"42", 42, true}, {"4294967294", 4294967294, true},
		{"", 0, false}, {"01", 0, false}, {"-0", 0, false}, {"+1", 0, false},
		{"1.0", 0, false}, {"1e0", 0, false}, {" 1", 0, false}, {"1_0", 0, false},
		{"4294967295", 0, false}, {"4294967296", 0, false},
	} {
		i, ok := arrayIndex(tt.key)
		if i != tt.index || ok != tt.valid {
			t.Errorf("arrayIndex(%q) = %d,%v", tt.key, i, ok)
		}
	}
}

func TestPresentUndefinedFilterWarning(t *testing.T) {
	n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
	for _, tt := range []struct{ key, warning string }{
		{"files", "invalidFilename"}, {"keywords", "nonStringKeyword"},
		{"bundleDependencies", "nonStringBundleDependency"},
	} {
		t.Run(tt.key, func(t *testing.T) {
			o := model.NewObject()
			a := model.NewArray(model.Undefined(), model.Undefined())
			a.DeleteIndex(0)
			o.Set(tt.key, model.ArrayValue(a))
			count := 0
			if err := n.fix(o, func(s string, _ ...any) {
				if s == tt.warning {
					count++
				}
			}); err != nil {
				t.Fatal(err)
			}
			if count != 1 || len(o.Get(tt.key).Array().Elements) != 0 {
				t.Fatalf("only present Undefined must warn once: %d", count)
			}
		})
	}
}

func TestSparseNormalizerFiltersAndPeopleMap(t *testing.T) {
	n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
	for _, key := range []string{"files", "keywords", "bundleDependencies", "dependencies", "devDependencies", "optionalDependencies", "contributors", "maintainers"} {
		t.Run(key, func(t *testing.T) {
			a := model.NewArray(model.String("discard"), model.String("keep"))
			a.DeleteIndex(0)
			o := model.NewObject()
			o.Set(key, model.ArrayValue(a))
			warnings := []string{}
			if err := n.fix(o, func(s string, _ ...any) { warnings = append(warnings, s) }); err != nil {
				t.Fatal("hole must not invoke callback:", err)
			}
			for _, s := range warnings {
				if s == "invalidFilename" || s == "nonStringKeyword" || s == "nonStringBundleDependency" {
					t.Fatalf("hole generated item warning %s", s)
				}
			}
			if key == "contributors" || key == "maintainers" {
				b := o.Get(key).Array()
				keys, err := model.OwnKeys(model.ArrayValue(b))
				if err != nil || len(b.Elements) != 2 || !reflect.DeepEqual(keys, []string{"1"}) || b.Elements[1].Object().Get("name").String() != "keep" {
					t.Fatalf("map must preserve hole and length: %v %v", keys, err)
				}
			} else if b := o.Get(key).Array(); b != nil && (len(b.Elements) != 1 || b.Elements[0].String() != "keep") {
				t.Fatal("filter must compact present items only")
			} else if key == "dependencies" || key == "devDependencies" || key == "optionalDependencies" {
				d := o.Get(key).Object()
				if d == nil || !reflect.DeepEqual(d.Keys(), []string{"keep"}) || d.Get("keep").String() != "" {
					t.Fatal("deprecated array forEach must skip holes")
				}
			}
		})
	}
	for _, key := range []string{"contributors", "maintainers"} {
		o := model.NewObject()
		o.Set(key, model.ArrayValue(model.NewArray(model.Undefined())))
		var fault *model.Fault
		if err := n.fix(o, func(string, ...any) {}); !errors.As(err, &fault) || fault.Kind != "Type" || fault.Operation != "person.name" {
			t.Fatalf("present Undefined must still invoke person: %v", err)
		}
	}
}

func TestPeopleMapTrailingHolesAndExtras(t *testing.T) {
	n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
	a := model.NewArray(model.String("A"), model.Undefined(), model.Undefined())
	a.DeleteIndex(1)
	a.DeleteIndex(2)
	a.Properties.Set("extra", model.Undefined())
	o := model.NewObject()
	o.Set("contributors", model.ArrayValue(a))
	if err := n.fix(o, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	b := o.Get("contributors").Array()
	keys, err := model.OwnKeys(model.ArrayValue(b))
	if err != nil || len(b.Elements) != 3 || !reflect.DeepEqual(keys, []string{"0"}) {
		t.Fatalf("map must preserve trailing holes, omit nonindexed extras: %v %v", keys, err)
	}
}

func TestSparseBinForEach(t *testing.T) {
	dir := t.TempDir()
	n := NewNormalizer(fileio.OS{CWD: dir}, orderedjson.DecodeJSON, npmsemver.New())
	a := model.NewArray(model.Number(42), model.Undefined(), model.String("bin/run"))
	a.DeleteIndex(0)
	a.Properties.Set("ignored", model.Number(42))
	o := model.NewObject()
	o.Set("bin", model.ArrayValue(a))
	if err := n.extras(context.Background(), dir, o); err != nil {
		t.Fatal(err)
	}
	b := o.Get("bin").Object()
	if b == nil || !reflect.DeepEqual(b.Keys(), []string{"run"}) || b.Get("run").String() != "bin/run" {
		t.Fatal("bin forEach must skip holes/extras and falsy present Undefined")
	}
}

func TestScriptCleanupLeavesHoles(t *testing.T) {
	dir := t.TempDir()
	n := NewNormalizer(fileio.OS{CWD: dir}, orderedjson.DecodeJSON, npmsemver.New())
	a := model.NewArray(model.Undefined(), model.String("./node_modules/.bin/run"), model.Number(2))
	a.Properties.Set("tests", model.String("./node_modules/.bin/check"))
	o := model.NewObject()
	o.Set("scripts", model.ArrayValue(a))
	if err := n.extras(context.Background(), dir, o); err != nil {
		t.Fatal(err)
	}
	warnings := []string{}
	if err := n.fix(o, func(s string, _ ...any) { warnings = append(warnings, s) }); err != nil {
		t.Fatal(err)
	}
	keys, err := model.OwnKeys(model.ArrayValue(a))
	if err != nil || !reflect.DeepEqual(keys, []string{"1", "tests"}) || len(a.Elements) != 3 || a.Elements[1].String() != "run" || a.Properties.Get("tests").String() != "check" {
		t.Fatalf("cleanup presence/values %v %v", keys, err)
	}
	for _, s := range warnings {
		if s == "nonStringScript" {
			t.Fatal("fixer revisited deleted script")
		}
	}
}
