package installed

import (
	"context"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/model"
)

// Expectations follow fixer.js objectifyDeps/addOptionalDepsToDeps/filter,
// make_warning.js and hosted-git-info's decode-after-pathmatch contract.
func TestFullProfileDependencyContainersAndWarnings(t *testing.T) {
	for _, tt := range []struct {
		name, body, warning string
		absent, terminal    bool
	}{
		{"truthy-box", `"dependencies":true,"optionalDependencies":{"a":"1"}`, "dependencies field must be an object", true, false},
		{"number-box-bundle", `"dependencies":7,"bundleDependencies":["a"]`, "Non-dependency in bundleDependencies: a", true, false},
		{"optional-number", `"optionalDependencies":7`, "", false, false},
		{"optional-false", `"optionalDependencies":{"a":false}`, "Invalid dependency: a false", false, false},
		{"nested-warning", `"dependencies":{"a":{"z":1,"2":true,"a":[null,2]}}`, `Invalid dependency: a {"2":true,"z":1,"a":[null,2]}`, false, false},
		{"quoted-warning", `"dependencies":{"a":["x\n",false]}`, `Invalid dependency: a ["x\n",false]`, false, false},
		{"shadowed-hasown", `"dependencies":{"hasOwnProperty":false},"bundleDependencies":["a"]`, "", false, true},
		{"trailing-version-space", `"version":"1.0.0 "`, "", false, true},
		{"array-member-skips", `"dependencies":[null,false,"a@1"]`, "specifying dependencies as array is deprecated", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := t.TempDir()
			pkg(t, d, "", `{"name":"p","version":"1.0.0","description":"ok","readme":"ok","repository":"https://example.com/p",`+tt.body+`}`)
			n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
			var warnings []string
			v, err := n.ReadWithWarnings(context.Background(), filepath.Join(d, "package.json"), func(s string) { warnings = append(warnings, s) })
			if (err != nil) != tt.terminal {
				t.Fatalf("terminal=%v: %v", tt.terminal, err)
			}
			if tt.terminal {
				return
			}
			if _, ok := v.Object().Lookup("dependencies"); ok == tt.absent {
				t.Fatalf("dependencies presence %v, want absent=%v", ok, tt.absent)
			}
			if tt.warning != "" && !strings.Contains(strings.Join(warnings, "\n"), tt.warning) {
				t.Fatalf("warnings %q, missing %q", warnings, tt.warning)
			}
		})
	}
}

func TestHostedProtocolAndRepresentationMatrix(t *testing.T) {
	for _, tt := range []struct{ r, w string }{
		{"$$", "a$b"}, {"$&", "a{x}b"}, {"$`", "aab"}, {"$'", "abb"}, {"$1", "a$1b"},
	} {
		if got := replaceTemplate("a{x}b", "{x}", tt.r); got != tt.w {
			t.Errorf("replace %q: %q want %q", tt.r, got, tt.w)
		}
	}
	for _, tt := range []struct{ input, want string }{
		{"git://github.com/u/p.git", "git://github.com/u/p.git"},
		{"git://gist.github.com/abcd.git", "git://gist.github.com/abcd.git"},
		{"http://github.com/u/p", "git+ssh://git@github.com/u/p.git"},
		{"https://user:p%25ss@github.com/u/p", "git+https://user:p%ss@github.com/u/p.git"},
		{"https://GITHUB.COM/u/p", "git+https://github.com/u/p.git"},
		{"github:u/p#a$&b", "git+https://github.com/u/p.git#a{#committish}b"},
	} {
		h, err := parseHost(tt.input)
		if err != nil || h == nil || h.value(true) != tt.want {
			t.Fatalf("%s: %v %v", tt.input, h, err)
		}
	}
	for _, s := range []string{"git://gitlab.com/u/p", "ftp://github.com/u/p", "https://github.com/u/p/extra", "https://github.com/u/.git", "https://gist.github.com/u/NotHex", "https://[invalid"} {
		h, err := parseHost(s)
		if err != nil || h != nil {
			t.Errorf("unrecognized host/protocol/path %s: %v %v", s, h, err)
		}
	}
}

func TestFullProfileWarningSerializationAndBoxedProperties(t *testing.T) {
	n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
	a := model.NewArray(model.String("unused"), model.Undefined(), model.Number(math.Inf(1)))
	a.DeleteIndex(0)
	for _, tt := range []struct {
		value model.Value
		want  string
	}{
		{model.ArrayValue(a), "[null,null,null]"},
		{model.Undefined(), "undefined"},
		{model.StringValue(model.JSStringFromUnits([]uint16{0xd800})), ""},
	} {
		o := model.NewObject()
		d := model.NewObject()
		d.Set("bad", tt.value)
		o.Set("dependencies", model.ObjectValue(d))
		got := ""
		if err := n.fix(o, func(key string, args ...any) {
			if key == "nonStringDependency" {
				got = args[1].(string)
			}
		}); err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Fatalf("serialized warning %q want %q", got, tt.want)
		}
	}
	// JSON.stringify's cycle failure is eager even for private/no-op warnings.
	cyc := model.NewObject()
	cyc.Set("self", model.ObjectValue(cyc))
	d := model.NewObject()
	d.Set("bad", model.ObjectValue(cyc))
	o := model.NewObject()
	o.Set("private", model.Bool(true))
	o.Set("dependencies", model.ObjectValue(d))
	if err := n.fix(o, func(string, ...any) {}); err == nil {
		t.Fatal("cyclic warning value did not fail eagerly")
	}
	// Assignment to __proto__ uses the ordinary accessor; no own declaration is
	// manufactured. An inherited shadowed hasOwnProperty fails before bundling.
	proto := model.NewObject()
	proto.Set("hasOwnProperty", model.Bool(false))
	optional := model.NewObject()
	optional.Set("__proto__", model.ObjectValue(proto))
	o = model.NewObject()
	o.Set("optionalDependencies", model.ObjectValue(optional))
	o.Set("bundleDependencies", model.ArrayValue(model.NewArray(model.String("new"))))
	if err := n.fix(o, func(string, ...any) {}); err == nil {
		t.Fatal("inherited method shadow ignored")
	}
	if _, own := obj(o, "dependencies").Lookup("__proto__"); own {
		t.Fatal("ordinary accessor became own dependency")
	}
}

func TestNormalizerUTF16TextConsumers(t *testing.T) {
	d := t.TempDir()
	pkg(t, d, "", `{"keywords":"\ud800, keep","author":"\ud800 <x@y>","dependencies":["\ud800@1"]}`)
	n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	v, err := n.Read(context.Background(), filepath.Join(d, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	o := v.Object()
	want := model.JSStringFromUnits([]uint16{0xd800})
	if o.Get("keywords").Array().Elements[0].JSString().Compare(want) != 0 || obj(o, "author").Get("name").JSString().Compare(want) != 0 {
		t.Fatal("normalizer replaced isolated UTF-16 units at a non-IO boundary")
	}
	if got := obj(o, "dependencies").Get(model.KeyString(want)); got.String() != "1" {
		t.Fatal("dependency identifier changed", got)
	}
}

func TestFullProfileLineTerminatorsAndURLProtocol(t *testing.T) {
	n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
	for _, line := range []string{"\r", "\n", "\u2028", "\u2029"} {
		v, err := n.fallback([]byte("ignored" + line + "/**package\n* {\"name\":\"p\"}\n**/" + line + "ignored"))
		if err != nil || v.Object().Get("name").String() != "p" {
			t.Errorf("line separator %q: %v", line, err)
		}
	}
	for _, s := range []string{"https://example.com/%zz", "custom:bad%", " HTTPS://example.com/%FF "} {
		if !protocol(s) {
			t.Errorf("legacy protocol lost for %q", s)
		}
	}
	for _, s := range []string{"https://GITHUB.com/u/p%zz", "https://bad%zz@example.com/u/p"} {
		if _, err := parseHost(s); err == nil {
			t.Errorf("terminal decode failure lost: %s", s)
		}
	}
	if h, err := parseHost("https://example.com/u/p%zz"); err != nil || h != nil {
		t.Fatal("unsupported host path was decoded", err)
	}
}

func TestFullProfileWhitespaceGrammar(t *testing.T) {
	for _, space := range []string{"\t", "\v", "\f", "\r", "\n", " ", "\u00a0", "\u1680", "\u2000", "\u200a", "\u2028", "\u2029", "\u202f", "\u205f", "\u3000", "\ufeff"} {
		t.Run(space, func(t *testing.T) {
			n := NewNormalizer(nil, orderedjson.DecodeJSON, npmsemver.New())
			o := model.NewObject()
			o.Set("dependencies", model.String(space+"a@1"+space+"b@2"+space))
			o.Set("keywords", model.String("one,"+space+"two"))
			if err := n.fix(o, func(string, ...any) {}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(obj(o, "dependencies").Keys(), []string{"a", "b"}) || len(o.Get("keywords").Array().Elements) != 2 {
				t.Fatalf("whitespace %q deps=%v keywords=%v", space, obj(o, "dependencies").Keys(), o.Get("keywords"))
			}
			v, err := n.fallback([]byte("/**package" + space + "\n" + space + "* {\"name\":\"p\"}\n**/"))
			if err != nil || v.Object().Get("name").String() != "p" {
				t.Fatalf("fallback %q: %v", space, err)
			}
		})
	}
}

func TestFullProfileNativeHostedDecodeFailures(t *testing.T) {
	for _, prefix := range []string{"https://github.com/", "git+ssh://git@gitlab.com/", "git@bitbucket.org:", "github:"} {
		for _, suffix := range []string{"u/p%zz", "u/%FF", "u/p#%zz", "u/p#%ED%A0%80", "u/p?query=%zz"} {
			for _, field := range []string{"repository", "dependency"} {
				d := t.TempDir()
				body := `{"repository":"` + prefix + suffix + `"}`
				if field == "dependency" {
					body = `{"dependencies":{"a":"` + prefix + suffix + `"}}`
				}
				pkg(t, d, "", body)
				n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
				if _, err := n.Read(context.Background(), filepath.Join(d, "package.json")); err == nil {
					t.Errorf("%s %s: swallowed decode failure", field, prefix+suffix)
				}
			}
		}
	}
}
