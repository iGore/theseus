package npmgraph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestParseAuthors(t *testing.T) {
	got := parseAuthors("# comment\n Alice \n\nBob\n")
	if !reflect.DeepEqual(got, []string{"Alice", "Bob"}) {
		t.Fatal(got)
	}
}

func TestChooseReadme(t *testing.T) {
	if got := chooseReadme([]string{"README", "README.md"}); got != "README.md" {
		t.Fatal(got)
	}
	if got := chooseReadme([]string{"README.txt", "README"}); got != "README" {
		t.Fatal(got)
	}
}

func TestReadGitHead(t *testing.T) {
	dir := t.TempDir()
	ref := filepath.Join(dir, ".git", "refs", "heads")
	if err := os.MkdirAll(ref, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ref, "main"), []byte("abc\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := readGitHead(dir)
	if err != nil || got != "abc" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestAddGypfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "binding.gyp"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addGypfile(m, dir); err != nil {
		t.Fatal(err)
	}
	scripts, _ := m.Get("scripts")
	install, _ := scripts.Data.(*jsvalue.Object).Get("install")
	gyp, _ := m.Get("gypfile")
	if install.Data != "node-gyp rebuild" || gyp.Data != true {
		t.Fatalf("%v %v", install, gyp)
	}
}

func TestAddServerJS(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "server.js"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addServerJS(m, dir); err != nil {
		t.Fatal(err)
	}
	scripts, _ := m.Get("scripts")
	start, _ := scripts.Data.(*jsvalue.Object).Get("start")
	if start.Data != "node server.js" {
		t.Fatal(start)
	}
}

func TestAddAuthors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AUTHORS"), []byte("Alice\n#ignored\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addAuthors(m, dir); err != nil {
		t.Fatal(err)
	}
	got, _ := m.Get("contributors")
	if !reflect.DeepEqual(got.Data, []jsvalue.Value{jsvalue.NewValue("Alice")}) {
		t.Fatal(got)
	}
}

func TestAddReadme(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("First\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addReadme(m, dir); err != nil {
		t.Fatal(err)
	}
	readme, _ := m.Get("readme")
	filename, _ := m.Get("readmeFilename")
	if readme.Data != "First\n" || filename.Data != "README.md" {
		t.Fatalf("%v %v", readme, filename)
	}
}

func TestAddReadmeGlobOptionsAndErrors(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"readme.md": "First\n", "README": "Other\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "README.txt"), 0755); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addReadme(m, dir); err != nil {
		t.Fatal(err)
	}
	readme, _ := m.Get("readme")
	filename, _ := m.Get("readmeFilename")
	if readme.Data != "First\n" || filename.Data != "readme.md" {
		t.Fatalf("%v %v", readme, filename)
	}
	if err := os.Chmod(dir, 0111); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	if err := addReadme(jsvalue.NewObject(), dir); !os.IsPermission(err) {
		t.Fatalf("want EACCES: %v", err)
	}
}

func TestAddReadmeUsesGlobEnglishCollation(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"README.Z": "upper", "README.b": "lower"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := jsvalue.NewObject()
	if err := addReadme(m, dir); err != nil {
		t.Fatal(err)
	}
	value, _ := m.Get("readmeFilename")
	if value.Data != "README.b" {
		t.Fatalf("got %v", value)
	}
}

func TestAddReadmeIgnoresGlobSymlinkLoop(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "loop")
	if err := os.Symlink("loop", link); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addReadme(m, link); err != nil {
		t.Fatalf("glob read error should be ignored: %v", err)
	}
	if _, ok := m.Get("readme"); ok {
		t.Fatal("unexpected readme")
	}
}

func TestAddMans(t *testing.T) {
	dir := t.TempDir()
	manDir := filepath.Join(dir, "man")
	if err := os.Mkdir(manDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(manDir, "x.1"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	m, dirs := jsvalue.NewObject(), jsvalue.NewObject()
	dirs.Set("man", jsvalue.NewValue("man"))
	m.Set("directories", jsvalue.NewValue(dirs))
	if err := addMans(m, dir); err != nil {
		t.Fatal(err)
	}
	got, _ := m.Get("man")
	want := []jsvalue.Value{jsvalue.NewValue(filepath.Join(manDir, "x.1"))}
	if !reflect.DeepEqual(got.Data, want) {
		t.Fatalf("%v", got)
	}
}

func TestAddBins(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin", "tool"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	m, dirs := jsvalue.NewObject(), jsvalue.NewObject()
	dirs.Set("bin", jsvalue.NewValue("bin"))
	m.Set("directories", jsvalue.NewValue(dirs))
	if err := addBins(m, dir); err != nil {
		t.Fatal(err)
	}
	bins, _ := m.Get("bin")
	tool, _ := bins.Data.(*jsvalue.Object).Get("tool")
	if tool.Data != "bin/tool" {
		t.Fatal(tool)
	}
}

func TestAddGitHead(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("abc\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m := jsvalue.NewObject()
	if err := addGitHead(m, dir); err != nil {
		t.Fatal(err)
	}
	head, _ := m.Get("gitHead")
	if head.Data != "abc" {
		t.Fatal(head)
	}
}

func TestRunExtras(t *testing.T) {
	dir := t.TempDir()
	err := runExtras(jsvalue.NewValue(nil), dir)
	if err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'bundledDependencies')" {
		t.Fatal(err)
	}
	if err := runExtras(jsvalue.NewValue(jsvalue.NewObject()), dir); err != nil {
		t.Fatal(err)
	}
}

func TestRunExtrasCompletionOrder(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"binding.gyp": "", "server.js": "", "AUTHORS": "Alice\n",
		"README.md": "# Hello\n", ".git/HEAD": "abc\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := jsvalue.NewObject()
	m.Set("name", jsvalue.NewValue("app"))
	type task struct {
		name string
		fn   func()
	}
	scheduled := make(chan task, 8)
	done := make(chan error, 1)
	go func() {
		done <- runExtrasScheduled(jsvalue.NewValue(m), dir, func(name string, fn func()) { scheduled <- task{name, fn} })
	}()
	jobs := map[string]func(){}
	for i := 0; i < 5; i++ {
		item := <-scheduled
		jobs[item.name] = item.fn
	}
	for _, name := range []string{"githead", "authors", "readme", "gypfile", "serverjs"} {
		if jobs[name] == nil {
			t.Fatalf("missing job %s", name)
		}
		jobs[name]()
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if want := []string{"name", "gitHead", "contributors", "readme", "readmeFilename", "scripts", "gypfile"}; !reflect.DeepEqual(m.OwnKeys(), want) {
		t.Fatalf("keys %v want %v", m.OwnKeys(), want)
	}
	scripts, _ := m.Get("scripts")
	if got := scripts.Data.(*jsvalue.Object).OwnKeys(); !reflect.DeepEqual(got, []string{"install", "start"}) {
		t.Fatal(got)
	}
}

func TestRunExtrasChecksScriptsBeforeCleanup(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "binding.gyp"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	m, scripts := jsvalue.NewObject(), jsvalue.NewObject()
	scripts.Set("install", jsvalue.NewValue(7))
	m.Set("scripts", jsvalue.NewValue(scripts))
	if err := runExtras(jsvalue.NewValue(m), dir); err != nil {
		t.Fatal(err)
	}
	value, _ := m.Get("scripts")
	if _, ok := value.Data.(*jsvalue.Object).Get("install"); ok {
		t.Fatal("non-string install survived cleanup")
	}
	if _, ok := m.Get("gypfile"); ok {
		t.Fatal("gypfile launched despite initially truthy install")
	}
}

func TestRunExtrasServerBeforeGyp(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"binding.gyp", "server.js"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := jsvalue.NewObject()
	type task struct {
		name string
		fn   func()
	}
	scheduled := make(chan task, 8)
	done := make(chan error, 1)
	go func() {
		done <- runExtrasScheduled(jsvalue.NewValue(m), dir, func(name string, fn func()) { scheduled <- task{name, fn} })
	}()
	jobs := map[string]func(){}
	for i := 0; i < 5; i++ {
		item := <-scheduled
		jobs[item.name] = item.fn
	}
	for _, name := range []string{"serverjs", "gypfile", "authors", "readme", "githead"} {
		jobs[name]()
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	value, _ := m.Get("scripts")
	if got := value.Data.(*jsvalue.Object).OwnKeys(); !reflect.DeepEqual(got, []string{"start", "install"}) {
		t.Fatal(got)
	}
}

func TestFixBundleExtra(t *testing.T) {
	m, deps := jsvalue.NewObject(), jsvalue.NewObject()
	deps.Set("a", jsvalue.NewValue("1"))
	deps.Set("b", jsvalue.NewValue("2"))
	m.Set("dependencies", jsvalue.NewValue(deps))
	m.Set("bundleDependencies", jsvalue.NewValue(true))
	fixBundleExtra(m)
	v, _ := m.Get("bundleDependencies")
	want := []jsvalue.Value{jsvalue.NewValue("a"), jsvalue.NewValue("b")}
	if v.Kind != jsvalue.Array || !reflect.DeepEqual(v.Data, want) {
		t.Fatalf("%+v", v)
	}
}

func TestNormalizeBin(t *testing.T) {
	v := jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("a/tool"), jsvalue.NewValue("b/tool")})
	result, err := normalizeBin(v)
	if err != nil {
		t.Fatal(err)
	}
	obj := result.Data.(*jsvalue.Object)
	got, ok := obj.Get("tool")
	if !ok || got.Data != "b/tool" || len(obj.OwnKeys()) != 1 {
		t.Fatalf("%+v", obj)
	}
	_, err = normalizeBin(jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue(1)}))
	if err == nil || !strings.HasPrefix(err.Error(), "TypeError:") {
		t.Fatalf("%v", err)
	}
}

func TestCleanScriptPaths(t *testing.T) {
	m, scripts := jsvalue.NewObject(), jsvalue.NewObject()
	scripts.Set("test", jsvalue.NewValue("./node_modules/.bin/mocha"))
	scripts.Set("bad", jsvalue.NewValue(2))
	m.Set("scripts", jsvalue.NewValue(scripts))
	cleanScriptPaths(m)
	v, _ := scripts.Get("test")
	if v.Data != "mocha" || !reflect.DeepEqual(scripts.OwnKeys(), []string{"test"}) {
		t.Fatalf("%v %+v", v, scripts.OwnKeys())
	}
}
