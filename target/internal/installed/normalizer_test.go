package installed

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
)

func TestRawNormalizationExtrasAndOrder(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":" p ","version":"v01.2.3","custom":{"x":null},"custom":{"b":true},"author":"A <a@b> (https://x)","repository":"user/repo","dependencies":{"a":"1"},"optionalDependencies":{"a":"2"},"keywords":"a, b","files":[null,"x"],"directories":{"bin":"bin","man":"man"},"modules":true,"scripts":{"test":"./node_modules/.bin/tool"}}`)
	for p, b := range map[string]string{"README.txt": "fallback", "README.md": "# Heading\nDescription line\nsecond line\n\nend", "AUTHORS": "# comment\nB <b@c>\n", "binding.gyp": "", "server.js": "", "bin/tool": "", "man/a.1": "", ".git/HEAD": "ref: refs/heads/main\n", ".git/refs/heads/main": "abcdef\n"} {
		f := filepath.Join(d, p)
		if e := os.MkdirAll(filepath.Dir(f), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(f, []byte(b), 0644); e != nil {
			t.Fatal(e)
		}
	}
	n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	v, e := n.Read(context.Background(), filepath.Join(d, "package.json"))
	if e != nil {
		t.Fatal(e)
	}
	o := v.Object()
	for k, want := range map[string]string{"name": "p", "version": "1.2.3", "description": "Description line second line", "readmeFilename": "README.md", "gitHead": "abcdef", "_id": "p@1.2.3"} {
		if o.Get(k).String() != want {
			t.Errorf("%s=%q", k, o.Get(k).String())
		}
	}
	if obj(o, "author").Get("email").String() != "a@b" || obj(o, "repository").Get("url").String() != "git+https://github.com/user/repo.git" || obj(o, "dependencies").Get("a").String() != "2" {
		t.Fatal("metadata normalization")
	}
	if obj(o, "scripts").Get("test").String() != "tool" || !truth(o, "gypfile") || obj(o, "scripts").Get("start").String() != "node server.js" {
		t.Fatal("scripts extras")
	}
	if o.Get("contributors").Array().Elements[0].Object().Get("name").String() != "B" || obj(o, "bin").Get("tool").String() != "bin/tool" || len(o.Get("man").Array().Elements) != 1 {
		t.Fatal("authors/bin/man extras")
	}
	if _, ok := o.Lookup("modules"); ok {
		t.Fatal("deprecated modules retained")
	}
	if got := o.Keys()[:4]; !reflect.DeepEqual(got, []string{"name", "version", "custom", "author"}) {
		t.Fatal(got)
	}
	if !obj(o, "custom").Get("b").Bool() {
		t.Fatal("arbitrary duplicate view lost")
	}
	if o.Keys()[len(o.Keys())-1] != "_id" {
		t.Fatal("id not last")
	}
}
func TestBOMFallbackSentinelAndInvalid(t *testing.T) {
	for _, x := range []struct {
		file, body string
		wantErr    bool
	}{{"package.json", "\ufeff{\"name\":\"p\",\"version\":\"1.2.3\"}", false}, {"index.js", "/**package {\"name\":\"p\",\"version\":\"1.2.3\"} **/\n", false}, {"package.json", `{"name":"p","version":"not-semver"}`, true}, {"package.json", `{"name":".bad"}`, true}, {"package.json", `null`, true}} {
		d := t.TempDir()
		if e := os.WriteFile(filepath.Join(d, x.file), []byte(x.body), 0644); e != nil {
			t.Fatal(e)
		}
		v, e := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New()).Read(context.Background(), filepath.Join(d, "package.json"))
		if (e != nil) != x.wantErr {
			t.Fatalf("%s %s: %v", x.file, x.body, e)
		}
		if e == nil && v.Object().Get("readme").String() != "ERROR: No README data found!" {
			t.Fatal("missing sentinel")
		}
	}
}
