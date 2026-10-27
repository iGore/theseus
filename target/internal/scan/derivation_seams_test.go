package scan

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

// probeFS pins the documentary listing order, independently of native directory
// insertion order; installed-tree tests separately exercise actual enumeration.
type probeFS struct {
	fileio.OS
	names []string
}

func (f probeFS) ReadDirNames(context.Context, string) ([]string, error) {
	return append([]string(nil), f.names...), nil
}

func TestNormalizedPSeamsThroughCoordinator(t *testing.T) {
	const fixtures = "../../../specs/fixtures/source-derived"
	b, err := os.ReadFile(fixtures + "/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Cases []struct{ ID, InputRecords, Options, CustomFormat, NormalizedNode, TreeManifest, Assertions string }
	}
	if err = json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, c := range manifest.Cases {
		if !strings.HasPrefix(c.ID, "P-") {
			continue
		}
		count++
		t.Run(c.ID, func(t *testing.T) {
			root := t.TempDir()
			load := func(name string) model.Value {
				t.Helper()
				b, e := os.ReadFile(filepath.Join(fixtures, name))
				if e != nil {
					t.Fatal(e)
				}
				v, e := customformat.DecodeJSON(bytes.ReplaceAll(b, []byte("<ROOT>"), []byte(root)))
				if e != nil {
					t.Fatal(e)
				}
				return v
			}
			n := model.NewNode(load(c.NormalizedNode).Object())
			o := load(c.Options).Object()
			if c.CustomFormat != "" {
				o.Set("customFormat", load(c.CustomFormat))
			}
			fs := probeFS{OS: fileio.OS{CWD: root}}
			for _, v := range load(c.TreeManifest).Object().Get("entries").Array().Elements {
				e := v.Object()
				fs.names = append(fs.names, e.Get("path").String())
				p := filepath.Join(root, e.Get("path").String())
				if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
					t.Fatal(err)
				}
				b, err := os.ReadFile(filepath.Join(fixtures, filepath.Dir(c.TreeManifest), e.Get("contentFile").String()))
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(p, b, 0644); err != nil {
					t.Fatal(err)
				}
			}
			engine := spdxcompat.New(spdxcompat.BaselineData())
			d := DeriveAdapter{derive.New(fs, derive.NewClassifier(engine), customformat.Projector{}, plain{})}
			// Check typed pre-final and mutable-descriptor assertions before the
			// coordinator's finalization pass; no raw-normalizer claim is made.
			before, err := d.Derive(context.Background(), n, DerivationOptions(o, n))
			if err != nil {
				t.Fatal(err)
			}
			if c.Assertions != "" {
				a := load(c.Assertions).Object()
				for _, k := range a.Keys() {
					for _, prefix := range []string{"record.", "preNormalizationRecord.", "preFinalRecord."} {
						if strings.HasPrefix(k, prefix) {
							got := before.Get(strings.TrimPrefix(k, prefix))
							want := a.Get(k)
							g, e := render.EncodeJSON(got, "")
							if e != nil {
								t.Fatal(e)
							}
							w, e := render.EncodeJSON(want, "")
							if e != nil {
								t.Fatal(e)
							}
							if got.Kind() != want.Kind() || g != w {
								t.Fatal(k, g, w)
							}
						}
					}
				}
			}
			logger := diagnostic.New(diagnostic.ConfigFrom(model.Environment{}, nil))
			s := New(graphResolver{root: n}, d, policy.New(engine, logger), customformat.New(fixtureReader{fs.OS}), logger)
			got, err := s.Scan(context.Background(), model.ScanOptions{Values: o})
			if err != nil || got.CallbackErr != nil {
				t.Fatal(got, err)
			}
			encoded, err := render.EncodeJSON(model.ObjectValue(got.Records), "  ")
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(fixtures, c.InputRecords))
			if err != nil {
				t.Fatal(err)
			}
			want = bytes.ReplaceAll(want, []byte("<ROOT>"), []byte(root))
			if !bytes.Equal([]byte(encoded+"\n"), want) {
				t.Fatalf("normalized-node producing bytes differ\ngot %s\nwant %s", encoded, want)
			}
			if c.Assertions != "" {
				a := load(c.Assertions).Object()
				for _, k := range a.Keys() {
					if strings.HasPrefix(k, "mutatedNode.") {
						v := n.Manifest.Get(strings.TrimPrefix(k, "mutatedNode."))
						if !model.StrictEqual(v, a.Get(k)) {
							t.Fatal(k, v, a.Get(k))
						}
					}
				}
			}
		})
	}
	if count != 15 {
		t.Fatal(count)
	}
}

func TestDeriveAdapterOriginalArgsAndRelativeBase(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("\"quoted\"\ntext\n"), 0644); err != nil {
		t.Fatal(err)
	}
	fs := fileio.OS{CWD: root}
	engine := spdxcompat.New(spdxcompat.BaselineData())
	d := DeriveAdapter{derive.New(fs, derive.NewClassifier(engine), customformat.Projector{}, plain{})}
	n := node("x", "1", true, false)
	n.Manifest.Set("path", model.String(root))
	n.Manifest.Set("license", model.String("MIT"))
	format := model.ObjectValue(model.NewObject())
	for _, x := range []struct {
		args *model.Object
		want string
	}{{nil, "'quoted' text"}, {model.NewObject(), "\"quoted\"\ntext"}} {
		r, err := d.Derive(context.Background(), n, model.DeriveOptions{CustomFormat: format, BasePath: model.String(root), OriginalArgs: x.args})
		if err != nil || r.Get("licenseFile").String() != "LICENSE" || r.Get("licenseText").String() != x.want {
			t.Fatal(r, err)
		}
	}
}
