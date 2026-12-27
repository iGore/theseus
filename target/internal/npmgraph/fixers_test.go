package npmgraph

import (
	"reflect"
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

func TestFixName(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("name", jsvalue.NewValue(" tool "))
	if err := fixName(m); err != nil {
		t.Fatal(err)
	}
	name, _ := m.Get("name")
	if name.Data != "tool" {
		t.Fatal(name)
	}
	m.Set("name", jsvalue.NewValue(2))
	if err := fixName(m); err == nil || err.Error() != "name field must be a string." {
		t.Fatal(err)
	}
}

func TestFixVersion(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("version", jsvalue.NewValue("v1.2.3+pkg"))
	if err := fixVersion(m); err != nil {
		t.Fatal(err)
	}
	v, _ := m.Get("version")
	if v.Data != "1.2.3" {
		t.Fatal(v)
	}
	m.Set("version", jsvalue.NewValue("bad"))
	if err := fixVersion(m); err == nil || err.Error() != `Invalid version: "bad"` {
		t.Fatal(err)
	}
}

func TestExtractDescription(t *testing.T) {
	got := extractDescription("# Title\n\nFirst line.\nSecond line.\n\nOther")
	if got != "First line. Second line." {
		t.Fatal(got)
	}
}

func TestFixRepository(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("repository", jsvalue.NewValue("old"))
	m.Set("repositories", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("github:team/tool")}))
	fixRepository(m)
	repo, _ := m.Get("repository")
	url, _ := repo.Data.(*jsvalue.Object).Get("url")
	if url.Data != "git+https://github.com/team/tool.git" {
		t.Fatal(url)
	}
}

func TestFixScripts(t *testing.T) {
	m, scripts := jsvalue.NewObject(), jsvalue.NewObject()
	scripts.Set("test", jsvalue.NewValue("ok"))
	scripts.Set("bad", jsvalue.NewValue(2))
	m.Set("scripts", jsvalue.NewValue(scripts))
	fixScripts(m)
	if !reflect.DeepEqual(scripts.OwnKeys(), []string{"test"}) {
		t.Fatal(scripts.OwnKeys())
	}
}

func TestFixFiles(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("files", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("a"), jsvalue.NewValue(2), jsvalue.NewValue(""), jsvalue.NewValue("b")}))
	fixFiles(m)
	v, _ := m.Get("files")
	if !reflect.DeepEqual(v.Data, []jsvalue.Value{jsvalue.NewValue("a"), jsvalue.NewValue("b")}) {
		t.Fatal(v)
	}
}

func TestFixMan(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("man", jsvalue.NewValue("a.1"))
	fixMan(m)
	v, _ := m.Get("man")
	if !reflect.DeepEqual(v.Data, []jsvalue.Value{jsvalue.NewValue("a.1")}) {
		t.Fatal(v)
	}
}

func TestFixBugs(t *testing.T) {
	m, repo := jsvalue.NewObject(), jsvalue.NewObject()
	repo.Set("url", jsvalue.NewValue("github:team/tool"))
	m.Set("repository", jsvalue.NewValue(repo))
	fixBugs(m)
	v, _ := m.Get("bugs")
	u, _ := v.Data.(*jsvalue.Object).Get("url")
	if u.Data != "https://github.com/team/tool/issues" {
		t.Fatal(u)
	}
	old := jsvalue.NewObject()
	old.Set("url", jsvalue.NewValue("https://old.example"))
	old.Set("web", jsvalue.NewValue("https://new.example"))
	m.Set("bugs", jsvalue.NewValue(old))
	fixBugs(m)
	v, _ = m.Get("bugs")
	u, _ = v.Data.(*jsvalue.Object).Get("url")
	if u.Data != "https://new.example" {
		t.Fatal(u)
	}
}

func TestFixBugsIndexedLegacyOverridesCanonical(t *testing.T) {
	m, bugs := jsvalue.NewObject(), jsvalue.NewObject()
	bugs.Set("url", jsvalue.NewValue("https://canonical.example"))
	bugs.Set("web", jsvalue.NewValue("https://legacy.example"))
	m.Set("bugs", jsvalue.NewValue(bugs))
	fixBugs(m)
	v, _ := m.Get("bugs")
	obj := v.Data.(*jsvalue.Object)
	url, _ := obj.Get("url")
	if url.Data != "https://legacy.example" || !reflect.DeepEqual(obj.OwnKeys(), []string{"url"}) {
		t.Fatal(url, obj.OwnKeys())
	}
}

func TestFixKeywords(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("keywords", jsvalue.NewValue("a, b,c"))
	fixKeywords(m)
	v, _ := m.Get("keywords")
	if !reflect.DeepEqual(v.Data, []jsvalue.Value{jsvalue.NewValue("a"), jsvalue.NewValue("b,c")}) {
		t.Fatal(v)
	}
}

func TestFixReadme(t *testing.T) {
	m := jsvalue.NewObject()
	fixReadme(m)
	v, _ := m.Get("readme")
	if v.Data != "ERROR: No README data found!" {
		t.Fatal(v)
	}
}

func TestFixHomepage(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("homepage", jsvalue.NewValue("example.test"))
	fixHomepage(m)
	v, _ := m.Get("homepage")
	if v.Data != "http://example.test" {
		t.Fatal(v)
	}
}

func TestFixLicense(t *testing.T) {
	m, license := jsvalue.NewObject(), jsvalue.NewObject()
	license.Set("type", jsvalue.NewValue("MIT"))
	m.Set("license", jsvalue.NewValue(license))
	engine := spdx.New(spdx.PinnedTables())
	if err := fixLicense(m, engine); err != nil {
		t.Fatal(err)
	}
	got, _ := m.Get("license")
	if got.Data != license {
		t.Fatal(got)
	}
}

func TestFixPeople(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("author", jsvalue.NewValue("A. Dev <a@example.org> (https://author.example)"))
	if err := fixPeople(m); err != nil {
		t.Fatal(err)
	}
	a, _ := m.Get("author")
	obj := a.Data.(*jsvalue.Object)
	name, _ := obj.Get("name")
	email, _ := obj.Get("email")
	url, _ := obj.Get("url")
	if name.Data != "A. Dev" || email.Data != "a@example.org" || url.Data != "https://author.example" {
		t.Fatal(a)
	}
}

func TestObjectifyDependencies(t *testing.T) {
	v := objectifyDependencies(jsvalue.NewValue("@scope/name@1"))
	obj := v.Data.(*jsvalue.Object)
	got, _ := obj.Get("")
	if got.Data != "scope/name@1" {
		t.Fatal(got)
	}
}

func TestMergeDependencies(t *testing.T) {
	m, deps, optional := jsvalue.NewObject(), jsvalue.NewObject(), jsvalue.NewObject()
	deps.Set("a", jsvalue.NewValue("1"))
	optional.Set("a", jsvalue.NewValue("2"))
	m.Set("dependencies", jsvalue.NewValue(deps))
	m.Set("optionalDependencies", jsvalue.NewValue(optional))
	m.Set("bundleDependencies", jsvalue.NewValue([]jsvalue.Value{jsvalue.NewValue("a"), jsvalue.NewValue("b")}))
	mergeDependencies(m)
	a, _ := deps.Get("a")
	b, _ := deps.Get("b")
	if a.Data != "2" || b.Data != "*" {
		t.Fatalf("%v %v", a, b)
	}
}

func TestFinalizeManifest(t *testing.T) {
	m := jsvalue.NewObject()
	m.Set("name", jsvalue.NewValue("tool"))
	m.Set("version", jsvalue.NewValue("v1.2.3+pkg"))
	if err := finalizeManifest(m); err != nil {
		t.Fatal(err)
	}
	id, _ := m.Get("_id")
	version, _ := m.Get("version")
	if id.Data != "tool@1.2.3" || version.Data != "1.2.3" {
		t.Fatalf("%v %v", id, version)
	}
}
