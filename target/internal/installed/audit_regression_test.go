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

// Expectations are read from the pinned read-json.js/fixer.js algorithms,
// independently of target output. No JavaScript execution is used as an oracle.
func TestPinnedExtraAndWarningAuditRegressions(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       []string
	}{
		{"private-bin", `{"private":true,"bin":{"p":"missing"}}`, []string{"No bin file found at missing"}},
		{"bundle-order", `{"private":false,"description":"ok","repository":"https://example.com/u/p","readme":"ok","bundleDependencies":["new",false]}`, []string{"Non-dependency in bundleDependencies: new", "Invalid bundleDependencies member: false"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := t.TempDir()
			pkg(t, d, "", tt.body)
			n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
			var warnings []string
			_, err := n.ReadWithWarnings(context.Background(), filepath.Join(d, "package.json"), func(s string) { warnings = append(warnings, s) })
			if err != nil || !reflect.DeepEqual(warnings, tt.want) {
				t.Fatalf("warnings %q want %q: %v", warnings, tt.want, err)
			}
		})
	}
	d := t.TempDir()
	pkg(t, d, "", `{"scripts":{"start":"node_modules/xbin/run"}}`)
	n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
	v, err := n.Read(context.Background(), filepath.Join(d, "package.json"))
	if err != nil || obj(v.Object(), "scripts").Get("start").String() != "run" {
		t.Fatal("selected wildcard .bin prefix", v, err)
	}
	// JS trim includes BOM, but does not remove U+0085. Go TrimSpace differs.
	if err = os.WriteFile(filepath.Join(d, "AUTHORS"), []byte("\ufeffA\ufeff\n\u0085B\u0085\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err = n.Read(context.Background(), filepath.Join(d, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := v.Object().Get("contributors").Array()
	if len(a.Elements) != 2 || a.Elements[0].Object().Get("name").String() != "A" || a.Elements[1].Object().Get("name").String() != "\u0085B\u0085" {
		t.Fatal("ECMAScript whitespace", a)
	}
}

func TestHostedEscapedShortcutAndInvalidEncodingAudit(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"gitlab:user/group/project#feature%2Fbranch", "git+https://gitlab.com/user/group%2Fproject.git#feature/branch"},
		{"https://github.com/u/p?query", "git+https://github.com/u/p%3Fquery.git"},
	} {
		d := t.TempDir()
		pkg(t, d, "", `{"repository":"`+tt.input+`"}`)
		n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
		v, err := n.Read(context.Background(), filepath.Join(d, "package.json"))
		if err != nil || obj(v.Object(), "repository").Get("url").String() != tt.want {
			t.Fatalf("%s: %q %v", tt.input, obj(v.Object(), "repository").Get("url").String(), err)
		}
	}
	for _, input := range []string{"github:u/p#bad%zz", "github:u/p#%FF"} {
		d := t.TempDir()
		pkg(t, d, "", `{"repository":"`+input+`"}`)
		n := NewNormalizer(fileio.OS{CWD: d}, orderedjson.DecodeJSON, npmsemver.New())
		if _, err := n.Read(context.Background(), filepath.Join(d, "package.json")); err == nil {
			t.Fatalf("decodeURIComponent failure swallowed: %s", input)
		}
	}
}
