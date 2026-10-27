package installed

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

type listFS struct {
	FS
	lists map[string][]string
	fail  map[string]error
}

func (f listFS) ReadDirNames(c context.Context, p string) ([]string, error) {
	if e := f.fail[p]; e != nil {
		return nil, e
	}
	if names, ok := f.lists[p]; ok {
		return append([]string(nil), names...), nil
	}
	return f.FS.ReadDirNames(c, p)
}
func TestScopedInventoryAndFaults(t *testing.T) {
	d := t.TempDir()
	f := listFS{FS: fileio.OS{CWD: d}, lists: map[string][]string{filepath.Join(d, "node_modules"): {"z", ".hidden", "@scope", "a"}, filepath.Join(d, "node_modules/@scope"): {"b", ".hidden", "a", ".", ".."}}, fail: map[string]error{}}
	s := session{ctx: context.Background(), r: &Resolver{fs: f}}
	if got := s.inventory(d); !reflect.DeepEqual(got, []string{"@scope/.hidden", "@scope/a", "@scope/b", "a", "z"}) {
		t.Fatal(got)
	}
	f.fail[filepath.Join(d, "node_modules/@scope")] = errors.New("unreadable scope")
	if got := s.inventory(d); len(got) != 0 {
		t.Fatal("scope error must invalidate entire inventory", got)
	}
	n := NewNormalizer(f, orderedjson.DecodeJSON, npmsemver.New())
	if _, e := n.glob(context.Background(), "unreadable", "**"); e != nil {
		t.Fatal("missing directory glob", e)
	}
	f.fail["unreadable"] = errors.New("unusual glob error")
	if _, e := n.glob(context.Background(), "unreadable", "**"); e == nil {
		t.Fatal("glob strict failure lost")
	}
}
func TestDevScopeAndPhysicalConflicts(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*","b":"*"},"devDependencies":{"dev":"*"}}`)
	for _, branch := range []string{"a", "b"} {
		pkg(t, d, "node_modules/"+branch, `{"name":"`+branch+`","version":"1.0.0","dependencies":{"x":"*"},"devDependencies":{"localdev":"*"}}`)
		pkg(t, d, "node_modules/"+branch+"/node_modules/x", `{"name":"x","version":"1.0.0"}`)
		pkg(t, d, "node_modules/"+branch+"/node_modules/localdev", `{"name":"localdev","version":"1.0.0"}`)
	}
	pkg(t, d, "node_modules/dev", `{"name":"dev","version":"1.0.0"}`)
	for _, dev := range []bool{false, true} {
		n, e := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Dev: dev})
		if e != nil {
			t.Fatal(e)
		}
		a, b := child(t, n, "a"), child(t, n, "b")
		if child(t, a, "x") == child(t, b, "x") {
			t.Fatal("physical identities incorrectly collapsed by version")
		}
		if child(t, n, "dev").Extraneous == dev {
			t.Fatal("root dev selection")
		}
		if !child(t, a, "localdev").Extraneous {
			t.Fatal("nonroot dev dependency wrongly required")
		}
		if a.Declarations.Get("x").String() != "*" || a.Manifest.Get("dependencies").Object().Get("x").Object() != child(t, a, "x").Manifest {
			t.Fatal("saved declarations/logical view")
		}
	}
}
func TestHoistedMismatchLogsAndMissingPeers(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*","x":"*"}}`)
	pkg(t, d, "node_modules/a", `{"name":"a","version":"1.0.0","dependencies":{"x":"^2"},"peerDependencies":{"absent":"^1"}}`)
	pkg(t, d, "node_modules/x", `{"name":"x","version":"1.0.0"}`)
	logs := 0
	n, e := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Log: func(message string, args ...model.Value) {
		logs++
		if message != "unmet dependency" {
			t.Fatal(message)
		}
	}})
	if e != nil {
		t.Fatal(e)
	}
	a := child(t, n, "a")
	x := child(t, n, "x")
	if child(t, a, "x") != x || !x.Invalid || logs != 1 {
		t.Fatal("hoisted mismatch/log/reference")
	}
	if edge, ok := a.Dependency("absent"); !ok || edge.Node != nil || edge.Unmet.String() != "^1" {
		t.Fatal("missing peer lost")
	}
}
