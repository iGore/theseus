package installed

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func pkg(t *testing.T, root, sub, body string) {
	t.Helper()
	p := filepath.Join(root, sub)
	if e := os.MkdirAll(p, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(p, "package.json"), []byte(body), 0644); e != nil {
		t.Fatal(e)
	}
}
func resolver(root string) *Resolver {
	f := fileio.OS{CWD: root}
	v := npmsemver.New()
	return New(f, NewNormalizer(f, orderedjson.DecodeJSON, v), v)
}
func child(t *testing.T, n *model.Node, k string) *model.Node {
	t.Helper()
	e, ok := n.Dependency(k)
	if !ok || e.Node == nil {
		t.Fatalf("missing %s on %s", k, n.RealName)
	}
	return e.Node
}
func TestHoistedSharedCycle(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"root","version":"1.0.0","dependencies":{"foo":"*","asdf":"*"}}`)
	pkg(t, d, "node_modules/foo", `{"name":"foo","version":"1.0.0","dependencies":{"bar":"*","baz":"*","asdf":"*","root":"*"}}`)
	pkg(t, d, "node_modules/foo/node_modules/bar", `{"name":"bar","version":"1.0.0","dependencies":{"baz":"*"}}`)
	pkg(t, d, "node_modules/foo/node_modules/baz", `{"name":"baz","version":"1.0.0"}`)
	pkg(t, d, "node_modules/asdf", `{"name":"asdf","version":"1.0.0"}`)
	n, e := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Dev: true})
	if e != nil {
		t.Fatal(e)
	}
	foo := child(t, n, "foo")
	baz := child(t, foo, "baz")
	if child(t, foo, "asdf") != child(t, n, "asdf") || child(t, child(t, foo, "bar"), "baz") != baz || child(t, foo, "root") != n {
		t.Fatal("logical sharing/cycle lost")
	}
	if !n.Root || n.Extraneous || baz.Extraneous || foo.Parent != n {
		t.Fatal("annotations")
	}
	if foo.Manifest.Get("dependencies").Object().Get("asdf").Object() != child(t, n, "asdf").Manifest {
		t.Fatal("metadata view copied")
	}
}
func TestOptionalPeerDevAndRepeated(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"root","version":"1.0.0","dependencies":{"a":"*"},"devDependencies":{"dev":"*"}}`)
	pkg(t, d, "node_modules/a", `{"name":"a","version":"1.0.0","dependencies":{"missing":"*"},"optionalDependencies":{"optional":"*"},"peerDependencies":{"dev":"^2"}}`)
	pkg(t, d, "node_modules/dev", `{"name":"dev","version":"1.0.0"}`)
	r := resolver(d)
	for _, dev := range []bool{false, true} {
		n, e := r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Dev: dev})
		if e != nil {
			t.Fatal(e)
		}
		a := child(t, n, "a")
		if _, ok := a.Dependency("optional"); ok {
			t.Fatal("missing optional retained")
		}
		if e, ok := a.Dependency("missing"); !ok || e.Unmet.String() != "*" {
			t.Fatal("unmet lost")
		}
		v := child(t, n, "dev")
		if !v.PeerInvalid || v.Extraneous {
			t.Fatal("peer must mark required even without dev option")
		}
	}
	pkg(t, d, "node_modules/dev", `{"name":"dev","version":"2.0.0"}`)
	n, e := r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
	if e != nil || child(t, n, "dev").PeerInvalid {
		t.Fatal("stale per-resolve cache", e)
	}
}
