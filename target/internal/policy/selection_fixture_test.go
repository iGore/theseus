package policy

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

func TestSelectionFixtureIntegrity(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(fixtureRoot(), "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Profile string
		Cases   []struct {
			ID    string
			Files map[string]struct {
				Path   string
				Bytes  int
				SHA256 string
			}
		}
	}
	if err := json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Profile != "static-compat-v1" {
		t.Fatal("baseline changed")
	}
	for _, name := range []string{"README.md", "coverage.json"} {
		if _, err := os.ReadFile(filepath.Join(fixtureRoot(), name)); err != nil {
			t.Fatal(err)
		}
	}
	cases := map[string]bool{"M-onlyunknown": true, "M-unknown": true, "M-exclude": true, "M-whitelist": true, "M-blacklist-replaces": true, "M-private-filter": true, "M-empty-after-filter": true}
	count := 0
	for _, c := range manifest.Cases {
		if !cases[c.ID] {
			continue
		}
		count++
		for _, f := range c.Files {
			raw, err := os.ReadFile(filepath.Join(fixtureRoot(), f.Path))
			if err != nil {
				t.Fatal(err)
			}
			if len(raw) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA256 {
				t.Fatalf("fixture modified: %s", f.Path)
			}
		}
	}
	if count != 7 {
		t.Fatal("missing producing cases", count)
	}
}

func fixtureRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../..", "specs/fixtures/source-derived")
}
func load(t *testing.T, path string) model.Value {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := orderedjson.DecodeJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func equalValue(t *testing.T, a, b model.Value) {
	t.Helper()
	if a.Kind() != b.Kind() {
		t.Fatalf("kind %v != %v", a.Kind(), b.Kind())
	}
	switch a.Kind() {
	case model.ObjectKind:
		if !reflect.DeepEqual(a.Object().Keys(), b.Object().Keys()) {
			t.Fatalf("ordered keys %v != %v", a.Object().Keys(), b.Object().Keys())
		}
		for _, k := range a.Object().Keys() {
			equalValue(t, a.Object().Get(k), b.Object().Get(k))
		}
	case model.ArrayKind:
		if len(a.Array().Elements) != len(b.Array().Elements) {
			t.Fatal("array lengths")
		}
		for i, x := range a.Array().Elements {
			equalValue(t, x, b.Array().Elements[i])
		}
	default:
		if !model.StrictEqual(a, b) {
			t.Fatalf("value %v != %v", a, b)
		}
	}
}

// This is a producing-stage leaf harness, NOT a replacement scan coordinator.
// F003 must separately prove pending-error and terminal timing on its real path.
func TestProducingSelectionFixtures(t *testing.T) {
	for _, id := range []string{"M-onlyunknown", "M-unknown", "M-exclude", "M-whitelist", "M-blacklist-replaces", "M-private-filter", "M-empty-after-filter"} {
		t.Run(id, func(t *testing.T) {
			dir := filepath.Join(fixtureRoot(), "cases", id)
			in := load(t, filepath.Join(dir, "selection-input-records.json")).Object()
			o := load(t, filepath.Join(dir, "options.json")).Object()
			want := load(t, filepath.Join(dir, "input-records.json"))
			s := engine()
			p, err := s.PrepareExclude(o.Get("exclude"))
			if err != nil {
				t.Fatal(err)
			}
			d := derive.New(nil, nil, nil, nil)
			selected := model.NewObject()
			keys := in.Keys()
			sort.Slice(keys, func(i, j int) bool { return model.JSCompare(keys[i], keys[j]) < 0 })
			for _, k := range keys {
				r := in.Get(k).Object()
				if err := d.NormalizeRecord(r, o.Get("unknown"), o.Get("color")); err != nil {
					t.Fatal(err)
				}
				keep, err := s.KeepUnknown(r, o.Get("onlyunknown"))
				if err != nil {
					t.Fatal(err)
				}
				if keep {
					selected.Set(k, in.Get(k))
				}
			}
			got, err := s.ApplyRestrictions(selected, p, OptionsFrom(o))
			if err != nil {
				t.Fatal(err)
			}
			equalValue(t, model.ObjectValue(got), want)
		})
	}
}
func TestFixedDiagnosticFixtures(t *testing.T) {
	for _, id := range []string{"D-failOn", "D-onlyAllow", "D-conflict"} {
		t.Run(id, func(t *testing.T) {
			dir := filepath.Join(fixtureRoot(), "diagnostics", id)
			b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			var manifest struct {
				Argv           []string
				ExpectedStatus int
				Stdout, Stderr string
			}
			if err := json.Unmarshal(b, &manifest); err != nil {
				t.Fatal(err)
			}
			o := model.NewObject()
			for i := 0; i < len(manifest.Argv); i += 2 {
				o.Set(manifest.Argv[i][2:], model.String(manifest.Argv[i+1]))
			}
			var out, diag bytes.Buffer
			s := New(spdxcompat.New(spdxcompat.BaselineData()), diagnostic.New(diagnostic.Config{Environment: model.Environment{Stdout: &out, Stderr: &diag}}))
			err = s.Preflight(o)
			if err == nil {
				p, e := s.PreparePolicies(o)
				if e != nil {
					t.Fatal(e)
				}
				r := model.NewObject()
				r.Set("alpha@1.0.0", model.ObjectValue(record(model.String("MIT"))))
				err = s.Enforce(r, p)
			}
			exit, ok := err.(*model.PolicyExit)
			if !ok || exit.Code != manifest.ExpectedStatus || !exit.Emitted {
				t.Fatal("exit", err)
			}
			for name, got := range map[string][]byte{manifest.Stdout: out.Bytes(), manifest.Stderr: diag.Bytes()} {
				want, e := os.ReadFile(filepath.Join(dir, name))
				if e != nil {
					t.Fatal(e)
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("%s byte mismatch: %q != %q", name, got, want)
				}
			}
		})
	}
}
