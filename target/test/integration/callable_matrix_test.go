package integration

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	checker "theseus.local/licensechecker"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/model"
)

// P records are produced from normalized nodes, real trees and loaded formats.
// Other rows deliberately retain their recorded renderer-input seam. The I
// installed producer and executable evidence are independently asserted by
// TestExecutableInstalled25GoldenCells; this test does not relabel M as scans.
func TestCallableProducingAndRenderDeliveryMatrix(t *testing.T) {
	fixtures, manifest := loadFixtureManifest(t)
	counts := map[string]int{}
	produced := 0
	for _, cell := range manifest.Cases {
		t.Run(cell.ID, func(t *testing.T) {
			root := t.TempDir()
			var stdout, stderr bytes.Buffer
			c := checker.New(checker.Environment{CWD: root, Stdout: &stdout, Stderr: &stderr})
			paths := map[string]string{"<ROOT>": root, "<CASE>": filepath.Join(fixtures, "cases", cell.ID)}
			load := func(name string) model.Value {
				t.Helper()
				// Materialize immutable input copies; no oracle is rewritten.
				p := filepath.Join(t.TempDir(), "input.json")
				if err := os.WriteFile(p, substituteFixture(t, readFixture(t, fixtures, name), paths), 0600); err != nil {
					t.Fatal(err)
				}
				v := c.ParseJSON(model.String(p))
				if v.Kind() == model.ErrorKind {
					t.Fatal("input parse", name, v)
				}
				return v
			}
			options := load(cell.Options).Object()
			originalOptions, err := render.EncodeJSON(model.ObjectValue(options), "  ")
			if err != nil {
				t.Fatal(err)
			}
			format := model.Undefined()
			if cell.CustomFormat != "" {
				format = load(cell.CustomFormat)
			}
			var records *model.Object
			if strings.HasPrefix(cell.ID, "P-") {
				produced++
				n := load(cell.NormalizedNode).Object()
				entries := load(cell.TreeManifest).Object().Get("entries").Array()
				for _, entry := range entries.Elements {
					e := entry.Object()
					if e.Get("type").String() != "regular" {
						t.Fatal("unsupported fixture entry")
					}
					p := filepath.Join(root, e.Get("path").String())
					if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(p, readFixture(t, fixtures, filepath.Join(filepath.Dir(cell.TreeManifest), e.Get("contentFile").String())), 0644); err != nil {
						t.Fatal(err)
					}
				}
				r, err := c.Derive(context.Background(), model.NewNode(n), checker.DeriveOptions{CustomFormat: format, Unknown: options.Get("unknown"), Color: options.Get("color"), OriginalArgs: options})
				if err != nil {
					t.Fatal(err)
				}
				var assertions *model.Object
				if cell.Assertions != "" {
					assertions = load(cell.Assertions).Object()
				}
				check := func(prefix string, o *model.Object) {
					if assertions == nil {
						return
					}
					for _, k := range assertions.Keys() {
						if strings.HasPrefix(k, prefix) {
							v := o.Get(strings.TrimPrefix(k, prefix))
							want := assertions.Get(k)
							if !model.StrictEqual(v, want) {
								t.Fatalf("%s: %v != %v", k, v, want)
							}
						}
					}
				}
				check("record.", r)
				check("mutatedNode.", n)
				if err = c.NormalizeRecord(r, options.Get("unknown"), options.Get("color")); err != nil {
					t.Fatal(err)
				}
				check("scanFinal.", r)
				records = model.NewObject()
				records.Set(n.Get("name").String()+"@"+n.Get("version").String(), model.ObjectValue(r))
				actual, err := render.EncodeJSON(model.ObjectValue(records), "  ")
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal([]byte(actual+"\n"), substituteFixture(t, readFixture(t, fixtures, cell.InputRecords), paths)) {
					t.Fatalf("produced map: %s", actual)
				}
			} else if cell.ID == "M-custom-false" {
				// Independent producer for the M row, not a re-rendered expected map.
				n := model.NewObject()
				n.Set("license", model.String("MIT"))
				repo := model.NewObject()
				repo.Set("url", model.String("https://must-be-excluded.example"))
				n.Set("repository", model.ObjectValue(repo))
				r, err := c.Derive(context.Background(), model.NewNode(n), checker.DeriveOptions{CustomFormat: format, OriginalArgs: options})
				if err != nil {
					t.Fatal(err)
				}
				if err = c.NormalizeRecord(r, model.Undefined(), model.Undefined()); err != nil {
					t.Fatal(err)
				}
				records = model.NewObject()
				records.Set("alpha@1.0.0", model.ObjectValue(r))
				actual, err := render.EncodeJSON(model.ObjectValue(records), "  ")
				if err != nil || !bytes.Equal([]byte(actual+"\n"), readFixture(t, fixtures, cell.InputRecords)) {
					t.Fatalf("M producer %s %v", actual, err)
				}
			} else {
				records = load(cell.InputRecords).Object()
			}
			for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
				f, ok := cell.Files[mode+".report"]
				if !ok {
					continue
				}
				counts[mode]++
				want := substituteFixture(t, verifiedFixture(t, fixtures, f), paths)
				o := render.RenderOptions{CustomFormat: format, CSVComponentPrefix: options.Get("csvComponentPrefix")}
				switch mode {
				case "json":
					o.JSON = model.Bool(true)
				case "csv":
					o.CSV = model.Bool(true)
				case "markdown":
					o.Markdown = model.Bool(true)
				case "summary":
					o.Summary = model.Bool(true)
				}
				got, err := render.New(nil).Format(records, o)
				if err != nil || !bytes.Equal([]byte(got), want) {
					t.Fatalf("%s report: %q %v", mode, got, err)
				}
				var helper string
				switch mode {
				case "tree":
					helper, err = c.AsTree(records)
				case "summary":
					helper, err = c.AsSummary(records)
				case "csv":
					helper, err = c.AsCSV(records, format, o.CSVComponentPrefix)
				case "markdown":
					helper, err = c.AsMarkdown(records, format)
					helper += "\n"
				case "json":
					helper = got
				}
				if err != nil || !bytes.Equal([]byte(helper), want) {
					t.Fatalf("%s callable: %q %v", mode, helper, err)
				}
				stdout.Reset()
				stderr.Reset()
				w := deliver.New(fileio.OS{CWD: root}, &stdout, nil, root)
				if err = w.Deliver(context.Background(), got, records, deliver.DeliveryOptions{}); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(stdout.Bytes(), substituteFixture(t, verifiedFixture(t, fixtures, cell.Files[mode+".stdout"]), paths)) || !bytes.Equal(stderr.Bytes(), verifiedFixture(t, fixtures, cell.Files[mode+".stderr"])) {
					t.Fatalf("%s streams", mode)
				}
				p := filepath.Join(root, "reports", mode)
				if err = w.Deliver(context.Background(), got, records, deliver.DeliveryOptions{Out: model.String(p)}); err != nil {
					t.Fatal(err)
				}
				b, err := os.ReadFile(p)
				if err != nil || !bytes.Equal(b, want) {
					t.Fatalf("%s file %q %v", mode, b, err)
				}
				if mode == "tree" {
					stdout.Reset()
					if err = c.Print(&stdout, records); err != nil || !bytes.Equal(stdout.Bytes(), append(append([]byte(nil), want...), '\n')) {
						t.Fatal("Print", err)
					}
				}
			}
			afterOptions, err := render.EncodeJSON(model.ObjectValue(options), "  ")
			if err != nil || afterOptions != originalOptions {
				t.Fatal("rendering changed original derivation options", err)
			}
		})
	}
	if produced != 15 {
		t.Fatalf("P rows %d", produced)
	}
	for mode, want := range map[string]int{"tree": 33, "json": 37, "csv": 37, "markdown": 37, "summary": 35} {
		if counts[mode] != want {
			t.Fatalf("%s cells %d", mode, counts[mode])
		}
	}
}
