package args

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"theseus.local/licensechecker/model"
)

// These are immutable source-derived typed expectations, NOT byte captures.
func TestStaticCompatibilityFixtures(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate fixture root")
	}
	root := filepath.Join(filepath.Dir(file), "../../../specs/fixtures/source-derived")
	for _, name := range []string{"README.md", "coverage.json"} {
		if _, err := os.ReadFile(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "parser/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Cases []struct {
			ID       string         `json:"id"`
			Argv     []string       `json:"argv"`
			Input    map[string]any `json:"inputOptions"`
			Expected map[string]any `json:"expected"`
		}
	}
	if err = json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Cases) != 5 {
		t.Fatal("fixture case count")
	}
	cwd := filepath.ToSlash(t.TempDir())
	convert := func(v any) model.Value {
		switch x := v.(type) {
		case nil:
			return model.Null()
		case bool:
			return model.Bool(x)
		case float64:
			return model.Number(x)
		case string:
			if x == "<Infinity>" {
				return model.Number(math.Inf(1))
			}
			return model.String(strings.ReplaceAll(x, "<ROOT>", cwd))
		default:
			t.Fatalf("unexpected fixture value %T", v)
			return model.Undefined()
		}
	}
	for _, c := range manifest.Cases {
		t.Run(c.ID, func(t *testing.T) {
			p := New(Context{CWD: cwd, ColorSupport: model.Bool(false)})
			var got model.ParseOptions
			var err error
			if c.Input != nil {
				o := model.NewObject()
				for k, v := range c.Input {
					o.Set(k, convert(v))
				}
				got, err = p.Defaults(o)
			} else {
				argv := []string{"node", "license-checker"}
				for _, s := range c.Argv {
					argv = append(argv, strings.ReplaceAll(s, "<ROOT>", cwd))
				}
				got, err = p.Parse(argv)
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Values.Keys()) != len(c.Expected) {
				t.Fatal("presence mismatch", got.Values.Keys())
			}
			for k, w := range c.Expected {
				v, present := got.Values.Lookup(k)
				if !present || !model.StrictEqual(v, convert(w)) {
					t.Fatalf("field %s got %#v want %#v", k, v, convert(w))
				}
			}
		})
	}
}
