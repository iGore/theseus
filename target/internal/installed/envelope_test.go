package installed

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

// Expectations come from static extras/final, non-strict assignments, then in.
func TestRawManifestEnvelopes(t *testing.T) {
	for _, raw := range []string{`[]`, `[null, {"custom":true}, [1]]`, `true`, `false`, `0`, `17`, `""`, `"abc"`, `null`} {
		t.Run(raw, func(t *testing.T) {
			dir := t.TempDir()
			pkg(t, dir, "", raw)
			n := NewNormalizer(fileio.OS{CWD: dir}, orderedjson.DecodeJSON, npmsemver.New())
			var warnings []string
			v, err := n.ReadWithWarnings(context.Background(), filepath.Join(dir, "package.json"), func(s string) { warnings = append(warnings, s) })
			if raw == `null` {
				var f *model.Fault
				if !errors.As(err, &f) || f.Operation != "data.scripts" || len(warnings) != 0 {
					t.Fatalf("null timing: %v %v", err, warnings)
				}
				return
			}
			want := []string{"No description", "No repository field.", "No README data"}
			if !reflect.DeepEqual(warnings, want) {
				t.Fatalf("warnings=%q want %q", warnings, want)
			}
			if raw[0] == '[' {
				if err != nil || v.Kind() != model.ArrayKind {
					t.Fatalf("array=%v %v", v.Kind(), err)
				}
				if property(v, "name").String() != "" || property(v, "version").String() != "" || property(v, "_id").String() != "@" || property(v, "readme").String() != "ERROR: No README data found!" {
					t.Fatal("array named metadata missing")
				}
			} else {
				var f *model.Fault
				if !errors.As(err, &f) || f.Operation != "dependencies in data" {
					t.Fatalf("primitive failure=%v", err)
				}
				original, _ := orderedjson.DecodeJSON([]byte(raw))
				if !model.StrictEqual(v, original) {
					t.Fatal("primitive boxed writes persisted")
				}
			}
		})
	}
}

func TestArrayManifestExtrasAndResolverCopy(t *testing.T) {
	dir := t.TempDir()
	pkg(t, dir, "", `[{"nested":[1,null]}]`)
	for name, body := range map[string]string{"README.md": "# Title\nAbout the array", "AUTHORS": "A <a@b>\n", "binding.gyp": "", "server.js": "", ".git/HEAD": "abcdef\n"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	n := NewNormalizer(fileio.OS{CWD: dir}, orderedjson.DecodeJSON, npmsemver.New())
	v, err := n.Read(context.Background(), filepath.Join(dir, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := v.Array()
	if a == nil || len(a.Elements) != 1 || a.Get("description").String() != "About the array" || a.Get("gitHead").String() != "abcdef" || !a.Get("gypfile").Bool() || a.Get("contributors").Array().Elements[0].Object().Get("name").String() != "A" {
		t.Fatal("typed array extras lost")
	}
	if a.Get("scripts").Object().Get("start").String() != "node server.js" {
		t.Fatal("array script metadata")
	}
	copied := copyManifest(v)
	b := copied.Array()
	if b == nil || b == a || b.Get("name").Kind() != model.UndefinedKind || len(b.Properties.Keys()) != 0 {
		t.Fatal("Array.map must discard named properties")
	}
	a.Elements[0].Object().Get("nested").Array().Elements[0] = model.Number(99)
	if b.Elements[0].Object().Get("nested").Array().Elements[0].Number() != 1 {
		t.Fatal("recursive array/object copy aliases input")
	}
	root, err := New(fileio.OS{CWD: dir}, n, npmsemver.New()).Resolve(context.Background(), model.ResolveOptions{Start: model.String(dir)})
	if err != nil {
		t.Fatal(err)
	}
	graph := root.Manifest.Value().Array()
	if graph == nil || len(graph.Elements) != 1 || graph.Get("realName").Kind() != model.UndefinedKind || graph.Get("_id").Kind() != model.UndefinedKind || !graph.Get("root").Bool() || graph.Get("extraneous").Bool() || graph.Get("path").String() != dir {
		t.Fatal("array graph type/annotation contract")
	}
}

func TestManifestCopyObjectPropertiesAndSparseArrays(t *testing.T) {
	v, err := orderedjson.DecodeJSON([]byte(`{"__proto__":{"inherited":{"x":1}},"own":{"nested":[1,null]},"null":null}`))
	if err != nil {
		t.Fatal(err)
	}
	first := copyManifest(v).Object()
	if _, own := first.Lookup("__proto__"); own {
		t.Fatal("copy used data assignment instead of ordinary proto setter")
	}
	if first.OrdinaryGet("inherited").Object().Get("x").Number() != 1 {
		t.Fatal("copied prototype missing")
	}
	second := copyManifest(model.ObjectValue(first)).Object()
	if _, own := second.Lookup("inherited"); !own {
		t.Fatal("object for-in omitted inherited enumerable property")
	}
	first.Get("own").Object().Get("nested").Array().Elements[0] = model.Number(9)
	if second.Get("own").Object().Get("nested").Array().Elements[0].Number() != 1 || second.Get("null").Kind() != model.NullKind {
		t.Fatal("object recursive copy contract")
	}
	a := model.NewArray(model.Undefined(), model.Null(), model.String("last"))
	a.DeleteIndex(1)
	a.Set("named", model.Bool(true))
	b := copyManifest(model.ArrayValue(a)).Array()
	if len(b.Elements) != 3 {
		t.Fatal("map length")
	}
	if _, present := b.LookupIndex(0); !present {
		t.Fatal("explicit undefined became hole")
	}
	if _, present := b.LookupIndex(1); present {
		t.Fatal("hole became present")
	}
	if b.Get("named").Kind() != model.UndefinedKind {
		t.Fatal("map copied named metadata")
	}
	proto := model.NewObject()
	proto.Set("1", model.Undefined())
	a.Properties.OrdinarySet("__proto__", model.ObjectValue(proto))
	c := copyManifest(model.ArrayValue(a)).Array()
	if v, present := c.LookupIndex(1); !present || v.Kind() != model.UndefinedKind {
		t.Fatal("map omitted inherited present-undefined index")
	}
}

func TestRawEnvelopeWarningAndExtrasFailureOrder(t *testing.T) {
	for _, raw := range []string{`[]`, `true`, `null`} {
		t.Run(raw, func(t *testing.T) {
			dir := t.TempDir()
			pkg(t, dir, "", raw)
			fs := &envelopeFS{OS: fileio.OS{CWD: dir}}
			n := NewNormalizer(fs, orderedjson.DecodeJSON, npmsemver.New())
			_, err := n.ReadWithWarnings(context.Background(), filepath.Join(dir, "package.json"), func(s string) { fs.events = append(fs.events, "warning:"+s) })
			if raw == `null` {
				if err == nil || !reflect.DeepEqual(fs.events, []string{"read:package.json"}) {
					t.Fatalf("null extras order %v %v", fs.events, err)
				}
			} else {
				// A glob error precedes all normalization warnings, including primitives.
				if !errors.Is(err, errEnvelopeGlob) || !reflect.DeepEqual(fs.events, []string{"read:package.json", "glob"}) {
					t.Fatalf("extras order %v %v", fs.events, err)
				}
			}
		})
	}
}

func TestPrimitiveExtrasWritesAndWarningTiming(t *testing.T) {
	dir := t.TempDir()
	pkg(t, dir, "", `"abc"`)
	for name, body := range map[string]string{"README.md": "ignored on a primitive", "AUTHORS": "A\n", "binding.gyp": "", "server.js": "", ".git/HEAD": "abcdef\n"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fs := &envelopeTraceFS{OS: fileio.OS{CWD: dir}}
	v, err := NewNormalizer(fs, orderedjson.DecodeJSON, npmsemver.New()).ReadWithWarnings(context.Background(), filepath.Join(dir, "package.json"), func(s string) { fs.events = append(fs.events, "warning:"+s) })
	if err == nil || v.String() != "abc" {
		t.Fatalf("primitive result %v %v", v, err)
	}
	fs.events = append(fs.events, "terminal")
	wantTail := []string{"warning:No description", "warning:No repository field.", "warning:No README data", "terminal"}
	if len(fs.events) < 5 || !reflect.DeepEqual(fs.events[len(fs.events)-4:], wantTail) {
		t.Fatalf("warning/failure order %v", fs.events)
	}
	for _, name := range []string{"read:AUTHORS", "read:README.md", "read:HEAD"} {
		found := false
		for _, event := range fs.events[:len(fs.events)-4] {
			if event == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("extras skipped before primitive failure: %s %v", name, fs.events)
		}
	}
}

func TestFalsyFallbackVersusDirectJSON(t *testing.T) {
	for _, raw := range []string{`null`, `false`, `0`, `""`} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte("/**package "+raw+" **/\n"), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := NewNormalizer(fileio.OS{CWD: dir}, orderedjson.DecodeJSON, npmsemver.New()).Read(context.Background(), filepath.Join(dir, "package.json"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("falsy parseIndex must retain original ENOENT, %s: %v", raw, err)
		}
	}
}

func TestRawChildEnvelopeAndFailedChildArray(t *testing.T) {
	for _, raw := range []string{`[]`, `true`, `0`, `"abc"`, `null`} {
		t.Run(raw, func(t *testing.T) {
			dir := t.TempDir()
			pkg(t, dir, "", `{"name":"root","version":"1.0.0","dependencies":{"dep":"1"}}`)
			pkg(t, dir, "node_modules/dep", raw)
			fs := fileio.OS{CWD: dir}
			r := New(fs, NewNormalizer(fs, orderedjson.DecodeJSON, npmsemver.New()), npmsemver.New())
			root, err := r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(dir)})
			if raw == `null` {
				var terminal interface{ Terminal() bool }
				if !errors.As(err, &terminal) || !terminal.Terminal() {
					t.Fatalf("null child recovered: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if raw == `[]` {
				edge, ok := root.Dependency("dep")
				if !ok || edge.Node == nil || edge.Node.Manifest.Value().Kind() != model.ArrayKind || !edge.Node.Invalid || edge.Node.Extraneous || edge.Node.Manifest.Get("parent").Object() != root.Manifest {
					t.Fatal("normalized child array must be annotated and required, not next-error placeholder")
				}
			} else {
				edge, ok := root.Dependency("undefined")
				if !ok || edge.Node == nil || edge.Node.Manifest.Value().Kind() != model.ArrayKind {
					t.Fatal("next-error callback [] was converted to object")
				}
				view := edge.Node.Manifest
				if !reflect.DeepEqual(view.Keys(), []string{"dependencies", "peerDependencies"}) {
					t.Fatalf("failed child fabricated acquisition annotations: %v", view.Keys())
				}
				declared, ok := root.Dependency("dep")
				if !ok || declared.Node != nil || declared.Unmet.String() != "1" {
					t.Fatal("failed child replaced declaration")
				}
			}
		})
	}
}

func TestTopLevelPropertyShadowWarningOrder(t *testing.T) {
	for _, raw := range []string{`{"hasOwnProperty":false}`, `{"hasOwnProperty":null}`, `{"hasOwnProperty":"bad"}`, `{"hasOwnProperty":false,"private":true}`} {
		dir := t.TempDir()
		pkg(t, dir, "", raw)
		var warnings []string
		_, err := NewNormalizer(fileio.OS{CWD: dir}, orderedjson.DecodeJSON, npmsemver.New()).ReadWithWarnings(context.Background(), filepath.Join(dir, "package.json"), func(s string) { warnings = append(warnings, s) })
		var f *model.Fault
		if !errors.As(err, &f) || f.Operation != "data.hasOwnProperty" {
			t.Fatalf("shadowed own method accepted: %s %v", raw, err)
		}
		want := []string{"No description", "No repository field.", "No README data"}
		if raw == `{"hasOwnProperty":false,"private":true}` {
			want = nil
		}
		if !reflect.DeepEqual(warnings, want) {
			t.Fatalf("late typo failure warning order %q want %q", warnings, want)
		}
	}
}

type envelopeTraceFS struct {
	fileio.OS
	events []string
}

func (f *envelopeTraceFS) ReadFile(ctx context.Context, p string) ([]byte, error) {
	f.events = append(f.events, "read:"+filepath.Base(p))
	return f.OS.ReadFile(ctx, p)
}

var errEnvelopeGlob = errors.New("envelope glob failure")

type envelopeFS struct {
	fileio.OS
	events []string
}

func (f *envelopeFS) ReadFile(ctx context.Context, p string) ([]byte, error) {
	f.events = append(f.events, "read:"+filepath.Base(p))
	return f.OS.ReadFile(ctx, p)
}
func (f *envelopeFS) ReadDirNames(context.Context, string) ([]string, error) {
	f.events = append(f.events, "glob")
	return nil, errEnvelopeGlob
}
