package npmgraph

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"theseus/license-checker/internal/jsvalue"
)

func TestReadRootManifestF006(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"p","version":"1","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := ReadRootManifest(dir)
	if err != nil || m.Name != "p" || m.Version != "1" || m.License != "MIT" {
		t.Fatal(m, err)
	}
	result, err := NewResolver(nil, nil, nil, nil).Resolve(context.Background(), ResolveOptions{Start: t.TempDir(), Dev: true})
	if err != nil || result.Root == nil || result.Root.Manifest.Name != "" {
		t.Fatal(result, err)
	}
}

func TestReadRootManifestMissingBoundary(t *testing.T) {
	dir := t.TempDir()
	m, err := ReadRootManifest(dir)
	if !os.IsNotExist(err) || !reflect.DeepEqual(m, RootManifest{}) {
		t.Fatalf("manifest %#v error %v", m, err)
	}
}

func TestStripReaderBOM(t *testing.T) {
	in := []byte{0xef, 0xbb, 0xbf, 0xef, 0xbb, 0xbf, '{', '}'}
	want := []byte{0xef, 0xbb, 0xbf, '{', '}'}
	if got := stripReaderBOM(in); !bytes.Equal(got, want) {
		t.Fatalf("%x", got)
	}
}

func TestStripSafeJSONBOM(t *testing.T) {
	in := []byte{0xef, 0xbb, 0xbf, '{', '}'}
	if got := stripSafeJSONBOM(in); !bytes.Equal(got, []byte("{}")) {
		t.Fatalf("%x", got)
	}
}

func TestReadEmbeddedPackage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte(`/**package {"name":"x"} **/`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readEmbeddedPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := v.Data.(*jsvalue.Object)
	name, _ := o.Get("name")
	if name.Data != "x" {
		t.Fatal(name)
	}
}

func TestReadManifestEmbeddedFallback(t *testing.T) {
	dir := t.TempDir()
	index := filepath.Join(dir, "index.js")
	if err := os.WriteFile(index, []byte(`/**package {"name":"x","version":"1.0.0"} **/`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := v.Data.(*jsvalue.Object)
	name, _ := o.Get("name")
	version, _ := o.Get("version")
	if name.Data != "x" || version.Data != "1.0.0" {
		t.Fatal(v)
	}
	if err := os.Remove(index); err != nil {
		t.Fatal(err)
	}
	if _, err := readManifest(dir); !os.IsNotExist(err) {
		t.Fatalf("want original ENOENT, got %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = readManifest(dir)
	var parseErr *ManifestParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("want EJSONPARSE, got %v", err)
	}
}

func TestReadManifestBOM(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "package.json")
	bom := []byte{0xef, 0xbb, 0xbf}
	content := append(append(append([]byte{}, bom...), bom...), []byte(`{"name":"bom","version":"1.0.0"}`)...)
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	name, _ := v.Data.(*jsvalue.Object).Get("name")
	if name.Data != "bom" {
		t.Fatal(name)
	}
	if err := os.WriteFile(path, append(append([]byte{}, bom...), content...), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = readManifest(dir)
	var parseErr *ManifestParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("%v", err)
	}
}

func TestNormalizeManifestNormal(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","repositories":["github:team/tool"],"author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := normalizeManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := v.Data.(*jsvalue.Object)
	for k, want := range map[string]string{"version": "1.2.3", "_id": "tool@1.2.3", "description": "First line. Second line."} {
		got, _ := o.Get(k)
		if got.Data != want {
			t.Errorf("%s: %v", k, got)
		}
	}
}

func TestNormalizeManifestNormalFields(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","repositories":["github:team/tool"],"author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := normalizeManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := v.Data.(*jsvalue.Object)
	assertObj := func(key string, fields map[string]string) {
		t.Helper()
		item, _ := o.Get(key)
		obj, ok := item.Data.(*jsvalue.Object)
		if !ok {
			t.Fatalf("%s: %v", key, item)
		}
		if len(obj.OwnKeys()) != len(fields) {
			t.Errorf("%s keys %v", key, obj.OwnKeys())
		}
		for k, want := range fields {
			x, _ := obj.Get(k)
			if x.Data != want {
				t.Errorf("%s.%s=%v want %q", key, k, x, want)
			}
		}
	}
	assertObj("dependencies", map[string]string{"combo": "^2.0.0", "carry": "~1.0.0", "opt": "1.0.0", "bundle": "*"})
	assertObj("devDependencies", map[string]string{"combo": "^4.0.0", "other": "2.0.0"})
	assertObj("repository", map[string]string{"type": "git", "url": "git+https://github.com/team/tool.git"})
	assertObj("bugs", map[string]string{"url": "https://github.com/team/tool/issues"})
	assertObj("author", map[string]string{"name": "Dev", "email": "dev@example.test", "url": "https://author.example"})
	assertObj("license", map[string]string{"type": "MIT"})
	for key, want := range map[string][]jsvalue.Value{
		"repositories":       {jsvalue.NewValue("github:team/tool")},
		"bundleDependencies": {jsvalue.NewValue("combo"), jsvalue.NewValue("bundle"), jsvalue.NewValue("drop")},
	} {
		got, _ := o.Get(key)
		if got.Kind != jsvalue.Array || !reflect.DeepEqual(got.Data, want) {
			t.Errorf("%s=%v want %v", key, got, want)
		}
	}
	for key, want := range map[string][]string{
		"dependencies":    {"combo", "carry", "opt", "bundle"},
		"devDependencies": {"combo", "other"},
		"repository":      {"type", "url"},
		"author":          {"name", "email", "url"},
	} {
		item, _ := o.Get(key)
		got := item.Data.(*jsvalue.Object).OwnKeys()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s order %v want %v", key, got, want)
		}
	}
	for key, want := range map[string]string{
		"version": "1.2.3", "_id": "tool@1.2.3",
		"description": "First line. Second line.", "readmeFilename": "README.md",
		"readme": "# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n",
	} {
		got, _ := o.Get(key)
		if got.Data != want {
			t.Errorf("%s=%v want %q", key, got, want)
		}
	}
	homepage, _ := o.Get("homepage")
	if homepage.Data != "https://github.com/team/tool#readme" {
		t.Errorf("homepage %v", homepage)
	}
}

func TestNormalizeManifestWithoutLegacyRepository(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := normalizeManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := v.Data.(*jsvalue.Object)
	repo, _ := o.Get("repository")
	repoObj := repo.Data.(*jsvalue.Object)
	url, _ := repoObj.Get("url")
	if url.Data != "https://ignored.example/old.git" {
		t.Fatal(url)
	}
	kind, _ := repoObj.Get("type")
	if kind.Data != "git" || !reflect.DeepEqual(repoObj.OwnKeys(), []string{"type", "url"}) {
		t.Fatal(repoObj)
	}
	for key, want := range map[string]string{"version": "1.2.3", "_id": "tool@1.2.3", "description": "First line. Second line."} {
		value, _ := o.Get(key)
		if value.Data != want {
			t.Errorf("%s=%v want %q", key, value, want)
		}
	}
	for key, fields := range map[string][]struct{ name, value string }{
		"dependencies":    {{"combo", "^2.0.0"}, {"carry", "~1.0.0"}, {"opt", "1.0.0"}, {"bundle", "*"}},
		"devDependencies": {{"combo", "^4.0.0"}, {"other", "2.0.0"}},
		"author":          {{"name", "Dev"}, {"email", "dev@example.test"}, {"url", "https://author.example"}},
	} {
		item, _ := o.Get(key)
		obj := item.Data.(*jsvalue.Object)
		var keys []string
		for _, field := range fields {
			keys = append(keys, field.name)
			value, _ := obj.Get(field.name)
			if value.Data != field.value {
				t.Errorf("%s.%s=%v", key, field.name, value)
			}
		}
		if !reflect.DeepEqual(obj.OwnKeys(), keys) {
			t.Errorf("%s order %v", key, obj.OwnKeys())
		}
	}
	for _, k := range []string{"repositories", "bugs", "homepage"} {
		if _, ok := o.Get(k); ok {
			t.Errorf("%s unexpectedly present", k)
		}
	}
}

func TestNormalizeManifestUsesEngine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"tool","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	spy := &resolverEngineSpy{}
	if _, err := normalizeManifest(dir, spy); err != nil {
		t.Fatal(err)
	}
	if spy.calls == 0 {
		t.Fatal("supplied SPDX engine was not used")
	}
}

func TestNormalizeManifestUsesPortedReadmeGlob(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"tool","version":"v1.2.3+pkg","license":"MIT","repositories":["github:team/tool"]}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Title\n\nFirst line.\nSecond line.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	engine := &resolverEngineSpy{}
	v, err := normalizeManifest(dir, engine)
	if err != nil {
		t.Fatal(err)
	}
	m := v.Data.(*jsvalue.Object)
	for key, want := range map[string]string{"_id": "tool@1.2.3", "description": "First line. Second line.", "readmeFilename": "readme.md"} {
		got, _ := m.Get(key)
		if got.Data != want {
			t.Errorf("%s=%v want %q", key, got, want)
		}
	}
	repository, _ := m.Get("repository")
	url, _ := repository.Data.(*jsvalue.Object).Get("url")
	if url.Data != "git+https://github.com/team/tool.git" || engine.calls == 0 {
		t.Fatalf("url=%v engine=%d", url, engine.calls)
	}
}

func TestNormalizeManifestPrimitiveScriptsWithGyp(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0","scripts":"abc"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "binding.gyp"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	value, err := normalizeManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := value.Data.(*jsvalue.Object)
	if _, ok := m.Get("scripts"); ok {
		t.Fatal("non-object scripts should be removed by final fixer")
	}
	gyp, ok := m.Get("gypfile")
	if !ok || gyp.Data != true {
		t.Fatalf("gypfile=%v", gyp)
	}
}

func TestNormalizeManifestArrayScripts(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"app","version":"1.0.0","scripts":["./node_modules/.bin/mocha",7]}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"binding.gyp", "server.js"} {
		if err := os.WriteFile(filepath.Join(dir, file), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	value, err := normalizeManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := value.Data.(*jsvalue.Object)
	scripts, _ := m.Get("scripts")
	if scripts.Kind != jsvalue.Array {
		t.Fatalf("scripts=%v", scripts)
	}
	items := scripts.Data.([]jsvalue.Value)
	if len(items) != 2 || items[0].Data != "mocha" || items[1].Kind != jsvalue.UndefinedKind {
		t.Fatalf("items=%v", items)
	}
	if scripts.Properties == nil {
		t.Fatal("array named properties missing")
	}
	for key, want := range map[string]string{"install": "node-gyp rebuild", "start": "node server.js"} {
		item, _ := scripts.Properties.Get(key)
		if item.Data != want {
			t.Errorf("%s=%v", key, item)
		}
	}
}

func TestNormalizeArrayManifestRetainsNamedProperties(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`[{"x":1}]`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("Array package\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := normalizeManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if v.Kind != jsvalue.Array || len(v.Data.([]jsvalue.Value)) != 1 || v.Properties == nil {
		t.Fatalf("%v", v)
	}
	for key, want := range map[string]string{"name": "", "version": "", "_id": "@", "readme": "Array package\n", "readmeFilename": "README.md"} {
		got, _ := v.Properties.Get(key)
		if got.Data != want {
			t.Errorf("%s=%v want %q", key, got, want)
		}
	}
	copy := CopyManifest(v)
	if copy.Kind != jsvalue.Array || copy.Properties != nil {
		t.Fatalf("array copy retains named properties: %v", copy)
	}
}

func TestNormalizePrimitiveManifestRunsExtras(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`"hello"`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0111); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	if _, err := normalizeManifest(dir); err == nil {
		t.Fatal("expected reached glob read failure")
	}
}

func TestDecodeRootManifest(t *testing.T) {
	m, err := decodeRootManifest([]byte(`{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}`))
	if err != nil || m.Name != "fixture" || m.Version != "1.0.0" || m.License != "MIT" || len(m.Dependencies) != 0 {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err := decodeRootManifest([]byte("{")); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestReadRootManifest(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}`)
	if err := os.WriteFile(filepath.Join(dir, "package.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	m, err := ReadRootManifest(dir)
	if err != nil || m.Name != "fixture" || m.Version != "1.0.0" || m.License != "MIT" || len(m.Dependencies) != 0 {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err = ReadRootManifest(t.TempDir()); err == nil {
		t.Fatal("expected missing file error")
	}
}

func TestDecodeManifestValues(t *testing.T) {
	deep, err := decodeRootManifest([]byte(`{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"},"extra":{"x":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	if deep.License.(map[string]any)["name"] != "BSD-3-Clause" || deep.Fields["extra"].(map[string]any)["x"] != float64(1) {
		t.Fatalf("%+v", deep)
	}
	beta, err := decodeRootManifest([]byte(`{"name":"beta","version":"1.0.0","licenses":[{"type":"BSD-3-Clause"},{"name":"Public Domain"},"MIT"],"devDependencies":{"a":"1"},"optionalDependencies":{"b":"2"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(beta.Licenses) != 3 || beta.Licenses[0].(map[string]any)["type"] != "BSD-3-Clause" || beta.Licenses[1].(map[string]any)["name"] != "Public Domain" || beta.Licenses[2] != "MIT" || beta.DevDependencies["a"] != "1" || beta.OptionalDependencies["b"] != "2" {
		t.Fatalf("%+v", beta)
	}
}
