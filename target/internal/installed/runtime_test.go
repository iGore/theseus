package installed

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

type faultFS struct {
	FS
	op, path string
	err      error
}

func (f faultFS) Lstat(c context.Context, p string) (fs.FileInfo, error) {
	if f.op == "lstat" && p == f.path {
		return nil, f.err
	}
	return f.FS.Lstat(c, p)
}
func (f faultFS) Realpath(c context.Context, p string) (string, error) {
	if f.op == "realpath" && p == f.path {
		return "", f.err
	}
	return f.FS.Realpath(c, p)
}
func (f faultFS) ReadFile(c context.Context, p string) ([]byte, error) {
	if f.op == "read" && p == f.path {
		return nil, f.err
	}
	return f.FS.ReadFile(c, p)
}
func TestResolverNextFaultsAndRootFailures(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*"}}`)
	pkg(t, d, "node_modules/a", `{"name":"a","version":"1.0.0"}`)
	v := npmsemver.New()
	for _, op := range []string{"lstat", "realpath"} {
		f := faultFS{FS: fileio.OS{CWD: d}, op: op, path: d, err: fs.ErrPermission}
		n, err := New(f, NewNormalizer(f, orderedjson.DecodeJSON, v), v).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
		if n != nil || err != nil {
			t.Fatal(op, n, err)
		}
	}
	f := faultFS{FS: fileio.OS{CWD: d}, op: "read", path: filepath.Join(d, "package.json"), err: fs.ErrPermission}
	n, err := New(f, NewNormalizer(f, orderedjson.DecodeJSON, v), v).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
	if err != nil || n.Manifest.Get("name").Kind() != model.UndefinedKind || child(t, n, "a").Extraneous {
		t.Fatal(n, err)
	}
	if n.Declarations.Get("a").Kind() != model.ObjectKind {
		t.Fatal("synthetic ANY lost")
	}
	for _, start := range []model.Value{model.Undefined(), model.Null(), model.Bool(true), model.Number(0)} {
		_, err := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: start})
		var f *model.Fault
		if !errors.As(err, &f) || f.Kind != "Type" {
			t.Fatal(start, err)
		}
	}
}

func TestResolverSharedRealpathAndInstalledOptional(t *testing.T) {
	d := t.TempDir()
	target := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*","b":"*"}}`)
	pkg(t, target, "", `{"name":"a","version":"1.0.0","optionalDependencies":{"yes":"*","missing":"*"},"devDependencies":{"dev":"*"}}`)
	pkg(t, target, "node_modules/yes", `{"name":"yes","version":"1.0.0"}`)
	pkg(t, target, "node_modules/dev", `{"name":"dev","version":"1.0.0"}`)
	if err := os.MkdirAll(filepath.Join(d, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		if err := os.Symlink(target, filepath.Join(d, "node_modules", name)); err != nil {
			t.Fatal(err)
		}
	}
	r := resolver(d)
	for _, dev := range []bool{false, true} {
		n, err := r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(d), Dev: dev})
		if err != nil {
			t.Fatal(err)
		}
		a := child(t, n, "a")
		// The cached link's first realName replaces both installed slots; the
		// original b declaration remains unmet, not a second descriptor copy.
		if e, _ := n.Dependency("b"); e.Node != nil || e.Unmet.String() != "*" {
			t.Fatal(e)
		}
		if !a.Link || a.Parent != nil || child(t, a, "yes").Extraneous || child(t, a, "dev").Extraneous == dev {
			t.Fatal("link dev/optional annotations")
		}
		if _, ok := a.Dependency("missing"); ok {
			t.Fatal("optional string retained")
		}
	}
}

func TestGlobProfilePatternMatrixAndFaults(t *testing.T) {
	d := t.TempDir()
	for _, name := range []string{"README.MD", "README.txt", ".README", "a.gyp", "server.js", "man/a.1", "man/deep/b.2", "man/.hidden.1", "bin/x"} {
		p := filepath.Join(d, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("man", filepath.Join(d, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(d, "README.dir"), 0755); err != nil {
		t.Fatal(err)
	}
	n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	for _, x := range []struct {
		pattern string
		want    []string
	}{
		{"*.gyp", []string{"a.gyp"}}, {"server.js", []string{"server.js"}},
		{"{README,README.*}", []string{"README.dir/", "README.MD", "README.txt"}},
		{"**/*.[0-9]", []string{"linked/a.1", "man/a.1", "man/deep/b.2"}},
		{"**", []string{"README.MD", "README.dir", "README.txt", "a.gyp", "bin", "bin/x", "linked", "man", "man/a.1", "man/deep", "man/deep/b.2", "server.js"}},
	} {
		got, err := n.glob(context.Background(), d, x.pattern)
		if err != nil || !reflect.DeepEqual(got, x.want) {
			t.Fatal(x.pattern, got, err)
		}
	}
	f := listFS{FS: fileio.OS{CWD: d}, fail: map[string]error{d: fs.ErrPermission}}
	n = NewNormalizer(f, orderedjson.DecodeJSON, npmsemver.New())
	if _, err := n.glob(context.Background(), d, "**"); !errors.Is(err, fs.ErrPermission) {
		t.Fatal(err)
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := n.glob(c, d, "**"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestResolverInvalidChildrenSlotOrderAndRootPeers(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"z":"*","wrong":"*","broken":"*","absent":"*"},"peerDependencies":{"z":"^2"}}`)
	pkg(t, d, "node_modules/z", `{"name":"z","version":"1.0.0"}`)
	pkg(t, d, "node_modules/wrong", `{"name":"actual","version":"1.0.0"}`)
	pkg(t, d, "node_modules/broken", `not JSON and not package data`)
	n, err := resolver(d).Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(n.Manifest.Get("dependencies").Object().Keys(), []string{"z", "wrong", "broken", "absent", "undefined"}) {
		t.Fatal(n.Manifest.Get("dependencies").Object().Keys())
	}
	if !reflect.DeepEqual(n.Declarations.Keys(), []string{"z", "wrong", "broken", "absent"}) {
		t.Fatal(n.Declarations.Keys())
	}
	if !child(t, n, "z").PeerInvalid || child(t, n, "z").Extraneous || !child(t, n, "wrong").Invalid || child(t, n, "wrong").RealName != "wrong" {
		t.Fatal("invalid/root-peer annotation")
	}
	for _, name := range []string{"broken", "absent"} {
		e, ok := n.Dependency(name)
		if !ok || e.Node != nil || e.Unmet.String() != "*" {
			t.Fatal(name, e)
		}
	}
	u := child(t, n, "undefined")
	if u.Manifest.Get("name").Kind() != model.UndefinedKind || u.Manifest.Get("version").Kind() != model.UndefinedKind || u.RealName != "undefined" {
		t.Fatal("invalid child callback descriptor")
	}
	for _, name := range []string{"z", "wrong"} {
		c := child(t, n, name)
		if c.Parent != n || c.Depth != 1 || c.Link || c.RealPath == "" || c.Path != filepath.Join(d, "node_modules", name) {
			t.Fatal("physical annotations", name)
		}
	}
}

type cancellingFS struct {
	FS
	cancel context.CancelFunc
	at     string
}

func (f cancellingFS) ReadFile(c context.Context, p string) ([]byte, error) {
	b, e := f.FS.ReadFile(c, p)
	if p == f.at {
		f.cancel()
	}
	return b, e
}
func TestResolverMidReadCancellationAndRetry(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"r","version":"1.0.0","dependencies":{"a":"*"}}`)
	pkg(t, d, "node_modules/a", `{"name":"a","version":"1.0.0"}`)
	c, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := cancellingFS{FS: fileio.OS{CWD: d}, cancel: cancel, at: filepath.Join(d, "node_modules/a/package.json")}
	v := npmsemver.New()
	r := New(f, NewNormalizer(f, orderedjson.DecodeJSON, v), v)
	n, err := r.Resolve(c, model.ResolveOptions{Start: model.String(d)})
	if !errors.Is(err, context.Canceled) || n == nil {
		t.Fatal(n, err)
	}
	// Retry on a fresh context: the previous session's realpath cache cannot
	// mask the child read or return a stale incomplete root.
	n, err = r.Resolve(context.Background(), model.ResolveOptions{Start: model.String(d)})
	if err != nil || child(t, n, "a").Manifest.Get("name").String() != "a" {
		t.Fatal(n, err)
	}
}
