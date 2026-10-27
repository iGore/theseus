package installed

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

func TestRemainingRawReadAndFixerCategories(t *testing.T) {
	for _, x := range []struct {
		name, body, operation string
		terminal              bool
	}{
		{"name-type", `{"name":true}`, "", true},
		{"readme-type", `{"readme":true}`, "readme.trim", true},
		{"repository-url-type", `{"repository":{"url":true}}`, "repository.url.match", true},
		{"bin-value-type", `{"bin":{"tool":true}}`, "bin.path", true},
		{"bin-join-type", `{"bin":["x"],"directories":{"bin":true}}`, "bin join", true},
		{"string-declarations", `{"dependencies":"a@1, b@2\nc","readme":"# Only heading","author":true,"bugs":{"url":"https://x","email":"a@b.com"}}`, "", false},
		{"hosted-declaration", `{"dependencies":{"a":"github:user/project"},"readme":"ERROR: No README data found!"}`, "", false},
	} {
		t.Run(x.name, func(t *testing.T) {
			d := t.TempDir()
			pkg(t, d, "", x.body)
			n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
			v, err := n.Read(context.Background(), filepath.Join(d, "package.json"))
			if (err != nil) != x.terminal {
				t.Fatal(err)
			}
			if x.operation != "" {
				var f *model.Fault
				if !errors.As(err, &f) || f.Operation != x.operation {
					t.Fatal(err)
				}
			}
			if x.name == "string-declarations" {
				o := v.Object()
				if obj(o, "dependencies").Get("b").String() != "2" || obj(o, "dependencies").Get("c").String() != "" || len(obj(o, "author").Keys()) != 0 || obj(o, "bugs").Get("email").String() != "a@b.com" || o.Get("description").String() != "" {
					t.Fatal("normalization categories")
				}
			}
			if x.name == "hosted-declaration" {
				o := v.Object()
				if obj(o, "dependencies").Get("a").String() != "github:user/project" {
					t.Fatal("shortcut representation")
				}
				if _, ok := o.Lookup("description"); ok {
					t.Fatal("sentinel description")
				}
			}
		})
	}
	d := t.TempDir()
	f := fileio.OS{CWD: d}
	n := NewNormalizer(f, orderedjson.DecodeJSON, npmsemver.New())
	for _, content := range []string{"not a package comment", "/**package\n{}"} {
		if _, err := n.fallback([]byte(content)); err == nil {
			t.Fatal("malformed fallback accepted")
		}
		if err := os.WriteFile(filepath.Join(d, "package.json"), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := n.Read(context.Background(), filepath.Join(d, "package.json")); err == nil {
			t.Fatal("invalid package accepted")
		}
	}
	if err := os.Remove(filepath.Join(d, "package.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "index.js"), []byte("not executable; static data only"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Read(context.Background(), filepath.Join(d, "package.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("original missing package error", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := n.Read(ctx, filepath.Join(d, "package.json")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if description("ERROR: No README data found!") != "" || description("# Header\n# second") != "" {
		t.Fatal("description terminal paragraphs")
	}
}

func TestRawNormalizedProjectionRetainsMutableView(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"name":"p","version":"1.0.0","readme":"original","author":"A <a@b> (https://x)","customString":"keep","customObject":{"nested":[false,null,17]},"license":false}`)
	norm := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	v, err := norm.Read(context.Background(), filepath.Join(d, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	n := model.NewNode(v.Object())
	n.Path = d
	n.Root = true
	n.Sync()
	shared := n.Manifest.Get("customObject")
	n.Manifest.Set("readme", model.String("changed by downstream"))
	format := model.NewObject()
	format.Set("customString", model.String("default"))
	format.Set("customObject", model.String("not copied"))
	format.Set("license", model.Null())
	format.Set("readme", model.String("default"))
	r := model.NewObject()
	if err := (customformat.Projector{}).Project(model.ObjectValue(format), n.Manifest, r); err != nil {
		t.Fatal(err)
	}
	if r.Get("customString").String() != "keep" || r.Get("readme").String() != "changed by downstream" || r.Get("license").Kind() != model.NullKind || r.Get("customObject").Kind() != model.UndefinedKind {
		t.Fatal("projection precedence/type")
	}
	if !model.StrictEqual(n.Manifest.Get("customObject"), shared) || shared.Object().Get("nested").Array().Elements[0].Kind() != model.BoolKind || obj(n.Manifest, "author").Get("url").String() != "https://x" {
		t.Fatal("raw metadata view copied or normalized away")
	}
}

func TestExtrasFailureTimingMatrix(t *testing.T) {
	d := t.TempDir()
	sentinel := errors.New("injected glob IO")
	for _, x := range []struct {
		name, body, faildir string
		files               map[string]string
		primitive           bool
	}{
		{"gyp", `{}`, d, nil, false},
		{"start", `{"scripts":{"install":"keep"}}`, d, nil, false},
		{"readme", `{"scripts":{"install":"keep","start":"keep"}}`, d, nil, false},
		{"man", `{"scripts":{"install":"keep","start":"keep"},"readme":"keep","directories":{"man":"man"}}`, filepath.Join(d, "man"), nil, false},
		{"bin", `{"scripts":{"install":"keep","start":"keep"},"readme":"keep","directories":{"bin":"bin"}}`, filepath.Join(d, "bin"), nil, false},
		{"primitive-gyp-script", `{"scripts":true}`, "", map[string]string{"x.gyp": ""}, true},
		{"primitive-start-script", `{"scripts":true}`, "", map[string]string{"server.js": ""}, true},
	} {
		t.Run(x.name, func(t *testing.T) {
			root := t.TempDir()
			fail := strings.Replace(x.faildir, d, root, 1)
			for name, body := range x.files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			f := listFS{FS: fileio.OS{CWD: root}, fail: map[string]error{fail: sentinel}}
			n := NewNormalizer(f, orderedjson.DecodeJSON, npmsemver.New())
			v, err := orderedjson.DecodeJSON([]byte(x.body))
			if err != nil {
				t.Fatal(err)
			}
			err = n.extras(context.Background(), root, v.Object())
			if x.primitive {
				// Selected non-strict boxed primitive writes are no-ops here;
				// the later fixer owns the nonobject-scripts failure.
				if err != nil || v.Object().Get("scripts").Kind() != model.BoolKind {
					t.Fatal("primitive extras changed timing", err)
				}
			} else if !errors.Is(err, sentinel) {
				t.Fatal(err)
			}
		})
	}
}
