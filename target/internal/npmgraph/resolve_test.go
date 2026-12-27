package npmgraph

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

type countingScheduler struct{ calls atomic.Int32 }

func TestSyntheticRootInvalidChildVersion(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "node_modules", "p")
	if err := os.MkdirAll(p, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "package.json"), []byte(`{"name":"p","version":"1","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRootManifest(dir); !os.IsNotExist(err) {
		t.Fatalf("missing reader: %v", err)
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil || result.Root == nil || result.Root.Manifest.Name != "" || result.Root.Children["p"] != nil {
		t.Fatalf("%+v %v", result.Root, err)
	}
}

func TestResolveRootFieldsF006(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "node_modules", "p")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "package.json"), []byte(`{"name":"p","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(nil, nil, nil, nil)
	result, err := r.Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil || result.Root.Manifest.Name != "" || result.Root.Children["p"] == nil {
		t.Fatalf("%+v %v", result.Root, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"p","version":"1.0.0","path":"not-present","dependencies":{"p":"1.0.0"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	result, err = r.Resolve(context.Background(), ResolveOptions{Start: dir, Depth: 0, Dev: true})
	if err != nil || result.Root.Path != "not-present" {
		t.Fatalf("%+v %v", result.Root, err)
	}
}

func (s *countingScheduler) Schedule(f func()) { s.calls.Add(1); f() }

type queuedScheduler struct {
	mu    sync.Mutex
	ready chan struct{}
	jobs  []func()
}

func (s *queuedScheduler) Schedule(f func()) {
	s.mu.Lock()
	s.jobs = append(s.jobs, f)
	if len(s.jobs) == 3 {
		close(s.ready)
	}
	s.mu.Unlock()
}

type channelScheduler struct{ jobs chan func() }

func (s *channelScheduler) Schedule(f func()) { s.jobs <- f }

func TestResolverControlledCompletionOrder(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                `{"name":"root","version":"1.0.0"}`,
		"node_modules/a/package.json": `{"name":"a","version":"1.0.0"}`,
		"node_modules/b/package.json": `{"name":"b","version":"1.0.0"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s := &channelScheduler{jobs: make(chan func(), 16)}
	result := make(chan Result, 1)
	errs := make(chan error, 1)
	go func() {
		r, err := NewResolver(nil, s, nil, nil).Resolve(ctx, ResolveOptions{Start: dir})
		result <- r
		errs <- err
	}()
	next := func() func() {
		t.Helper()
		select {
		case f := <-s.jobs:
			return f
		case <-ctx.Done():
			t.Fatal("timed out waiting for scheduled work")
			return nil
		}
	}
	rootJobs := []func(){next(), next(), next()}
	for _, f := range rootJobs {
		f()
	}
	childJobs := []func(){next(), next(), next(), next(), next(), next()}
	for _, f := range childJobs[3:] {
		f()
	}
	for _, f := range childJobs[:3] {
		f()
	}
	r := <-result
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Root.DependencyOrder, []string{"b", "a"}) {
		t.Fatalf("child completion order: %v", r.Root.DependencyOrder)
	}
}

func TestResolverCancelsQueuedScheduler(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s := &queuedScheduler{ready: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := NewResolver(nil, s, nil, nil).Resolve(ctx, ResolveOptions{Start: dir})
		result <- err
	}()
	<-s.ready
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	s.mu.Lock()
	jobs := append([]func(){}, s.jobs...)
	s.mu.Unlock()
	for _, job := range jobs {
		job()
	}
}

func TestResolverSchedulesCoordinatorWork(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s := &countingScheduler{}
	if _, err := NewResolver(nil, s, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir}); err != nil {
		t.Fatal(err)
	}
	if s.calls.Load() == 0 {
		t.Fatal("coordinator did not use injected scheduler")
	}
}

func TestSyntheticRootSharesHoistedReferences(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                "{\n",
		"node_modules/a/package.json": `{"name":"a","version":"1.0.0","dependencies":{"b":"1.0.0"}}`,
		"node_modules/b/package.json": `{"name":"b","version":"1.0.0"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	root := result.Root
	if root.Children["a"] == nil || root.Children["b"] == nil || root.Children["a"].Children["b"] != root.Children["b"] {
		t.Fatalf("synthetic root does not share hoisted node: %+v", root)
	}
	if root.Path != dir || root.Manifest.Name != "" || root.Children["a"].ID != "a@1.0.0" || root.ID == "app@1.0.0" {
		t.Fatalf("incorrect synthetic root or child: %+v", root)
	}
	if root.AnyRequirements["a"] == nil || root.AnyRequirements["a"] != root.AnyRequirements["b"] {
		t.Fatal("synthetic requirements do not share ANY sentinel")
	}
	if root.Children["a"].Extraneous || root.Children["b"].Extraneous {
		t.Fatal("synthetic required children marked extraneous")
	}
}

type resolverEngineSpy struct{ calls int }

func (s *resolverEngineSpy) Parse(string) (*spdx.Expression, error)     { s.calls++; return nil, nil }
func (s *resolverEngineSpy) Correct(string, bool) (string, bool, error) { return "", false, nil }

func TestResolverUsesInvocationSPDX(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	spy := &resolverEngineSpy{}
	_, err := NewResolver(nil, nil, spy, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	if spy.calls == 0 {
		t.Fatal("resolver did not invoke the supplied SPDX engine")
	}
}

func TestResolverInvocationOptionsAndAdapters(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"package.json":                      `{"name":"app","version":"1.0.0","license":"MIT","devDependencies":{"devtool":"1.0.0"}}`,
		"node_modules/devtool/package.json": `{"name":"devtool","version":"1.0.0","license":"MIT"}`,
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, dev := range []bool{false, true} {
		scheduler := &countingScheduler{}
		engine := &resolverEngineSpy{}
		result, err := NewResolver(nil, scheduler, engine, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: dev})
		if err != nil {
			t.Fatal(err)
		}
		child := result.Root.Children["devtool"]
		if child == nil || child.Extraneous == dev || scheduler.calls.Load() == 0 || engine.calls == 0 {
			t.Fatalf("dev=%v child=%+v scheduler=%d engine=%d", dev, child, scheduler.calls.Load(), engine.calls)
		}
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: filepath.Join(dir, "absent")})
	if err != nil || result.Root == nil || !result.Root.ArrayRoot {
		t.Fatalf("absent root: %+v %v", result.Root, err)
	}
}

func TestResolverBOMBoundary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "package.json")
	bom := []byte{0xef, 0xbb, 0xbf}
	content := []byte("{\"name\":\"bom\",\"version\":\"1.0.0\",\"license\":\"MIT\"}\n")
	for _, tc := range []struct {
		count      int
		normalized bool
	}{{2, true}, {3, false}} {
		data := make([]byte, 0, len(content)+3*tc.count)
		for i := 0; i < tc.count; i++ {
			data = append(data, bom...)
		}
		data = append(data, content...)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
		if err != nil {
			t.Fatal(err)
		}
		root := result.Root
		if !root.Root {
			t.Fatalf("%d BOMs: root flag absent", tc.count)
		}
		if tc.normalized {
			if root.Manifest.Name != "bom" || root.Manifest.Version != "1.0.0" || root.ID != "bom@1.0.0" {
				t.Fatalf("%+v", root)
			}
		} else if root.ID != "" || root.Manifest.Name != "" || len(root.Children) != 0 {
			t.Fatalf("%+v", root)
		}
	}
}

func TestResolverDanglingRootSymlink(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "dangling")
	if err := os.Symlink(filepath.Join(dir, "missing"), link); err != nil {
		t.Fatal(err)
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: link})
	if err != nil || result.Root == nil {
		t.Fatalf("%v %v", result.Root, err)
	}
	want := []GraphField{
		{Key: "dependencies", Value: &GraphObject{}},
		{Key: "peerDependencies", Value: &GraphObject{}},
		{Key: "root", Value: true}, {Key: "extraneous", Value: false},
	}
	if !result.Root.ArrayRoot || result.Root.Path != "" || !reflect.DeepEqual(result.Root.OwnFields, want) {
		t.Fatalf("%+v", result.Root)
	}
}

func TestNormalizeResolveOptions(t *testing.T) {
	if v := normalizeResolveOptions(ResolveOptions{Depth: -2, Dev: true, Production: true}); v.Depth != float64(0) || v.Dev {
		t.Fatal(v)
	}
	if v := normalizeResolveOptions(ResolveOptions{Depth: "bad"}); !math.IsInf(v.Depth.(float64), 1) {
		t.Fatal(v)
	}
	if v := normalizeResolveOptions(ResolveOptions{Depth: math.NaN()}); !math.IsNaN(v.Depth.(float64)) {
		t.Fatal(v)
	}
}

func TestValidateStart(t *testing.T) {
	err := validateStart(jsvalue.NewValue(42))
	if err == nil || err.Error() != `TypeError [ERR_INVALID_ARG_TYPE]: The "paths[0]" argument must be of type string. Received type number (42)` {
		t.Fatal(err)
	}
	if err := validateStart(jsvalue.NewValue("42")); err != nil {
		t.Fatal(err)
	}
}

type testGraphFS struct{ calls int }

func (f *testGraphFS) ResolveGraph(context.Context, string) (*Node, error) {
	f.calls++
	return NewNode(), nil
}

func TestNewResolver(t *testing.T) {
	fs := &testGraphFS{}
	if NewResolver(fs, nil, nil, nil) == nil || fs.calls != 0 {
		t.Fatal("constructor performed I/O")
	}
}

func TestResolverGraph(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","dependencies":{"alias":"1.0.0","wrong":"^1.0.0","client":"1.0.0"}}`,
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0"}`,
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","peerDependencies":{"absent":"^1.0.0"}}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "node_modules", "alias")); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(nil, nil, nil, nil)
	result, err := r.Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	n := result.Root
	if n.Manifest.Name != "app" || !n.Children["wrong"].Invalid || n.Children["client"].Unmet["absent"] != "^1.0.0" || n.Children["app"] != n {
		t.Fatalf("%+v", n)
	}
}

func TestResolverGraphCompleteEdgeFixture(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alias":"1.0.0","broken":"1.0.0","client":"1.0.0","wire":"1.0.0","wrong":"^1.0.0"}}`,
		"node_modules/broken/package.json": "{\n",
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","license":"ISC","dependencies":{"wrong":"^3.0.0"},"peerDependencies":{"absent":"^1.0.0"}}`,
		"node_modules/wire/package.json":   `{"name":"renamed","version":"1.0.0","license":"MIT"}`,
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0","license":"MIT"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "node_modules", "alias")); err != nil {
		t.Fatal(err)
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: dir, Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	a := result.Root
	c, w, v := a.Children["client"], a.Children["wire"], a.Children["wrong"]
	if c == nil || w == nil || v == nil {
		t.Fatalf("children: %v", a.Children)
	}
	if a.Children["app"] != a || a.Unmet["alias"] != "1.0.0" || a.Unmet["broken"] != "1.0.0" ||
		c.Children["wrong"] != v || c.Unmet["absent"] != "^1.0.0" || !w.Invalid || !v.Invalid ||
		w.Manifest.Name != "renamed" || c.Parent != a || w.Parent != a || v.Parent != a {
		t.Fatal("edge fixture reference or validation mismatch")
	}
	expected := []string{"name", "version", "license", "dependencies", "readme", "_id", "realName", "_dependencies", "extraneous", "path", "realPath", "link", "depth", "peerDependencies", "root"}
	var keys []string
	for _, field := range a.OwnFields {
		keys = append(keys, field.Key)
	}
	if !reflect.DeepEqual(keys, expected) {
		t.Fatalf("root fields: %v", keys)
	}
	var deps GraphObject
	for _, field := range a.OwnFields {
		if field.Key == "dependencies" {
			deps, _ = field.Value.(GraphObject)
		}
	}
	keys = nil
	for _, field := range deps.Fields {
		keys = append(keys, field.Key)
	}
	if !reflect.DeepEqual(keys, []string{"alias", "broken", "client", "wire", "wrong", "app"}) {
		t.Fatalf("root dependency keys: %v", keys)
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	empty := map[string]any{}
	want := []GraphField{
		{"name", "app"}, {"version", "1.0.0"}, {"license", "MIT"},
		{"dependencies", GraphObject{Fields: []GraphField{{"alias", "1.0.0"}, {"broken", "1.0.0"}, {"client", c}, {"wire", w}, {"wrong", v}, {"app", a}}}},
		{"readme", "ERROR: No README data found!"}, {"_id", "app@1.0.0"}, {"realName", "app"},
		{"_dependencies", GraphObject{Fields: []GraphField{{"alias", "1.0.0"}, {"broken", "1.0.0"}, {"client", "1.0.0"}, {"wire", "1.0.0"}, {"wrong", "^1.0.0"}}}},
		{"extraneous", false}, {"path", dir}, {"realPath", real}, {"link", GraphUndefined{}}, {"depth", 0}, {"peerDependencies", empty}, {"root", true},
	}
	if !reflect.DeepEqual(a.OwnFields, want) {
		t.Fatalf("root fields:\n%#v\nwant:\n%#v", a.OwnFields, want)
	}
	commonTail := func(n *Node, name string) []GraphField {
		return []GraphField{{"extraneous", false}, {"path", filepath.Join(dir, "node_modules", name)},
			{"realPath", filepath.Join(real, "node_modules", name)}, {"link", GraphUndefined{}}, {"parent", a}, {"depth", 1}}
	}
	clientWant := []GraphField{
		{"name", "client"}, {"version", "1.0.0"}, {"license", "ISC"},
		{"dependencies", GraphObject{Fields: []GraphField{{"wrong", v}, {"absent", "^1.0.0"}}}},
		{"peerDependencies", GraphObject{Fields: []GraphField{{"absent", "^1.0.0"}}}},
		{"readme", "ERROR: No README data found!"}, {"_id", "client@1.0.0"}, {"realName", "client"},
		{"_dependencies", GraphObject{Fields: []GraphField{{"wrong", "^3.0.0"}, {"absent", "^1.0.0"}}}},
	}
	clientWant = append(clientWant, commonTail(c, "client")...)
	wireWant := []GraphField{{"name", "renamed"}, {"version", "1.0.0"}, {"license", "MIT"}, {"readme", "ERROR: No README data found!"},
		{"_id", "renamed@1.0.0"}, {"invalid", true}, {"realName", "wire"}, {"dependencies", GraphObject{}}, {"_dependencies", GraphObject{}}}
	wireWant = append(wireWant, commonTail(w, "wire")...)
	wireWant = append(wireWant, GraphField{"peerDependencies", empty})
	wrongWant := []GraphField{{"name", "wrong"}, {"version", "2.0.0"}, {"license", "MIT"}, {"readme", "ERROR: No README data found!"},
		{"_id", "wrong@2.0.0"}, {"realName", "wrong"}, {"dependencies", GraphObject{}}, {"_dependencies", GraphObject{}}, {"invalid", true}}
	wrongWant = append(wrongWant, commonTail(v, "wrong")...)
	wrongWant = append(wrongWant, GraphField{"peerDependencies", empty})
	for _, tc := range []struct {
		name string
		node *Node
		want []GraphField
	}{{"client", c, clientWant}, {"wire", w, wireWant}, {"wrong", v, wrongWant}} {
		if !reflect.DeepEqual(tc.node.OwnFields, tc.want) {
			t.Errorf("%s fields:\n%#v\nwant:\n%#v", tc.name, tc.node.OwnFields, tc.want)
		}
	}
}

func TestResolveInstalled(t *testing.T) {
	root := t.TempDir()
	alpha := filepath.Join(root, "node_modules", "alpha")
	shared := filepath.Join(root, "node_modules", "shared")
	for _, p := range []string{alpha, shared} {
		if e := os.MkdirAll(p, 0755); e != nil {
			t.Fatal(e)
		}
	}
	got, ok := ResolveInstalled(alpha, "shared")
	if !ok || got != shared {
		t.Fatalf("%q %v", got, ok)
	}
	got, ok = ResolveInstalled(alpha, "ghost")
	if ok || got != "" {
		t.Fatalf("%q %v", got, ok)
	}
}

type completionFS struct {
	result Result
	fatal  error
}

func (f completionFS) ResolveGraph(context.Context, string) (*Node, error) {
	return nil, errors.New("legacy path called")
}
func (f completionFS) ResolveGraphCompletion(context.Context, string) (Result, error) {
	return f.result, f.fatal
}
func TestResolveCallbackAndFatalLanes(t *testing.T) {
	root := NewNode()
	warning := errors.New("resolver warning")
	result, err := NewResolver(completionFS{result: Result{Root: root, CallbackErr: warning}}, nil, nil, nil).Resolve(context.Background(), ResolveOptions{})
	if err != nil || result.Root != root || result.CallbackErr != warning {
		t.Fatalf("%+v %v", result, err)
	}
	fatal := errors.New("fatal")
	result, err = NewResolver(completionFS{result: Result{Root: root, CallbackErr: warning}, fatal: fatal}, nil, nil, nil).Resolve(context.Background(), ResolveOptions{})
	if err != fatal || result.Root != nil || result.CallbackErr != nil {
		t.Fatalf("%+v %v", result, err)
	}
}
