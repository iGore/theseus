package installed

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func TestFixerTypesWarningsAndDeclarations(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"http","version":"1.0.0","description":42,"repositories":["gitlab:user/project"],"modules":true,"scripts":{"tests":"command","bad":42},"files":[null,"",2,"keep"],"bin":"tool.js","man":"manual.1","bugs":{"web":"not-url","email":"bad"},"keywords":[1,"", "key"],"homepage":"example.com","dependencies":["a@^1","b >=2"],"devDependencies":{"bad":true},"optionalDependencies":{"a":"^2"},"bundledDependencies":["c",false],"author":{"name":"Person","mail":"a@b","web":"https://x","other":"discarded"},"maintainers":["M <m@b>"],"dependancies":{},"custom":false}`)
	n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	warnings := []string{}
	v, e := n.ReadWithWarnings(context.Background(), filepath.Join(d, "package.json"), func(s string) { warnings = append(warnings, s) })
	if e != nil {
		t.Fatal(e)
	}
	o := v.Object()
	if obj(o, "dependencies").Get("a").String() != "^2" || obj(o, "dependencies").Get("b").String() != ">=2" || obj(o, "dependencies").Get("c").String() != "*" {
		t.Fatal("declaration normalization")
	}
	for _, k := range []string{"modules", "bugs", "bundledDependencies"} {
		if _, ok := o.Lookup(k); ok {
			t.Error("not deleted", k)
		}
	}
	if len(o.Get("files").Array().Elements) != 1 || len(o.Get("keywords").Array().Elements) != 1 || len(o.Get("bundleDependencies").Array().Elements) != 1 {
		t.Fatal("array filtering")
	}
	if o.Get("homepage").String() != "http://example.com" || obj(o, "author").Get("email").String() != "a@b" || len(obj(o, "author").Keys()) != 3 {
		t.Fatal("people/homepage")
	}
	if obj(o, "bin").Get("http").String() != "tool.js" || len(o.Get("man").Array().Elements) != 1 {
		t.Fatal("bin/man")
	}
	joined := strings.Join(warnings, "\n")
	for _, s := range []string{"node core module", "description", "repositories", "modules", "scripts['tests']", "Invalid filename", "bugs['web']", "bugs.url", "bugs.email", "empty object", "keywords", "No README", "protocol", "as array", "Non-dependency", "Invalid bundleDependencies", "Invalid dependency", "dependancies", "No bin file found"} {
		if !strings.Contains(joined, s) {
			t.Errorf("missing warning %q in %s", s, joined)
		}
	}
	warnings = nil
	_, e = n.ReadWithWarnings(context.Background(), filepath.Join(d, "package.json"), func(s string) { warnings = append(warnings, s) })
	if e != nil || len(warnings) == 0 {
		t.Fatal("warning state leaked across reads")
	}
}

func TestNormalizerMalformedAndPrimitiveCells(t *testing.T) {
	for _, x := range []struct {
		name, body string
		terminal   bool
		check      func(*testing.T, *model.Object)
	}{
		{"script-array", `{"scripts":["./node_modules/.bin/run"]}`, false, func(t *testing.T, o *model.Object) {
			if o.Get("scripts").Array().Elements[0].String() != "run" {
				t.Fatal("array scripts changed kind")
			}
		}},
		{"script-primitive", `{"scripts":"bad"}`, true, nil},
		{"bin-primitive-element", `{"bin":[1]}`, true, nil},
		{"bin-empty", `{"bin":[]}`, false, func(t *testing.T, o *model.Object) {
			if obj(o, "bin") == nil || len(obj(o, "bin").Keys()) != 0 {
				t.Fatal("empty bin array not reduced")
			}
		}},
		{"man-path-type", `{"directories":{"man":true}}`, true, nil},
		{"bin-path-type", `{"directories":{"bin":true}}`, true, nil},
		{"person-null", `{"contributors":[null]}`, true, nil},
		{"falsy-arbitrary", `{"custom":false,"dependencies":0,"homepage":false,"description":false,"files":false}`, false, func(t *testing.T, o *model.Object) {
			if o.Get("custom").Kind() != model.BoolKind || o.Get("homepage").Kind() != model.BoolKind || o.Get("files").Kind() != model.BoolKind {
				t.Fatal("over-sanitized falsy metadata")
			}
		}},
		{"invalid-arrays", `{"files":{},"keywords":{},"bundleDependencies":{},"dependencies":true,"devDependencies":null}`, false, func(t *testing.T, o *model.Object) {
			for _, k := range []string{"files", "keywords", "bundleDependencies", "dependencies", "devDependencies"} {
				if _, ok := o.Lookup(k); ok {
					t.Error("invalid field remains", k)
				}
			}
		}},
		{"bugs-email", `{"bugs":"person@example.com","homepage":12}`, false, func(t *testing.T, o *model.Object) {
			if obj(o, "bugs").Get("email").String() != "person@example.com" {
				t.Fatal("bugs email")
			}
			if _, ok := o.Lookup("homepage"); ok {
				t.Fatal("homepage type")
			}
		}},
		{"bugs-url", `{"bugs":"https://example.com"}`, false, func(t *testing.T, o *model.Object) {
			if obj(o, "bugs").Get("url").String() != "https://example.com" {
				t.Fatal("bugs url")
			}
		}},
		{"bugs-invalid", `{"bugs":"bad"}`, false, func(t *testing.T, o *model.Object) {
			if _, ok := o.Lookup("bugs"); ok {
				t.Fatal("bugs string")
			}
		}},
	} {
		t.Run(x.name, func(t *testing.T) {
			d := t.TempDir()
			pkg(t, d, "", x.body)
			n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
			v, e := n.Read(context.Background(), filepath.Join(d, "package.json"))
			if (e != nil) != x.terminal {
				t.Fatal(e)
			}
			if e == nil && x.check != nil {
				x.check(t, v.Object())
			}
		})
	}
}

func TestReadmeGlobGitDetachedAndPrivateWarnings(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"p","version":"1.0.0","private":true}`)
	for _, dir := range []string{"README.md", ".git"} {
		if e := os.MkdirAll(filepath.Join(d, dir), 0755); e != nil {
			t.Fatal(e)
		}
	}
	for p, b := range map[string]string{"README": "chosen", "README.txt": "other", ".README.md": "hidden", ".git/HEAD": "abcdef\n"} {
		if e := os.WriteFile(filepath.Join(d, p), []byte(b), 0644); e != nil {
			t.Fatal(e)
		}
	}
	n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	warnings := 0
	v, e := n.ReadWithWarnings(context.Background(), filepath.Join(d, "package.json"), func(string) { warnings++ })
	if e != nil {
		t.Fatal(e)
	}
	if v.Object().Get("readmeFilename").String() != "README" || v.Object().Get("gitHead").String() != "abcdef" || warnings != 0 {
		t.Fatal("README preference/private/detached git")
	}
}
