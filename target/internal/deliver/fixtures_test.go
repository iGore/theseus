package deliver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

const fixtureRoot = "../../../specs/fixtures/source-derived"

type fixtureFile struct {
	Path   string
	Bytes  int
	SHA256 string
}
type fixtureCase struct {
	ID, InputRecords, Options, CustomFormat string
	ExpectedStatus                          int
	Files                                   map[string]fixtureFile
}

func decode(t *testing.T, b []byte) model.Value {
	t.Helper()
	v, e := orderedjson.DecodeJSON(b)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func input(t *testing.T, p, root string) model.Value {
	t.Helper()
	return decode(t, bytes.ReplaceAll(read(t, filepath.Join(fixtureRoot, p)), []byte("<ROOT>"), []byte(root)))
}
func fixture(t *testing.T, f fixtureFile, root string) []byte {
	t.Helper()
	b := read(t, filepath.Join(fixtureRoot, f.Path))
	sum := sha256.Sum256(b)
	if len(b) != f.Bytes || hex.EncodeToString(sum[:]) != f.SHA256 {
		t.Fatal("fixture integrity", f.Path)
	}
	return bytes.ReplaceAll(b, []byte("<ROOT>"), []byte(root))
}

// Both injected-string and composed-render paths run every immutable manifest
// cell. Expected bytes are never created from the renderer under test.
func TestAllManifestDeliveryCells(t *testing.T) {
	var manifest struct{ Cases []fixtureCase }
	if e := json.Unmarshal(read(t, fixtureRoot+"/manifest.json"), &manifest); e != nil {
		t.Fatal(e)
	}
	var coverage struct {
		Flags map[string]struct{ Conformance string }
	}
	if e := json.Unmarshal(read(t, fixtureRoot+"/coverage.json"), &coverage); e != nil {
		t.Fatal(e)
	}
	for _, flag := range []string{"out", "files", "json", "csv", "markdown", "summary", "customFormat", "csvComponentPrefix"} {
		if coverage.Flags[flag].Conformance != "compatible" {
			t.Fatal("coverage contract", flag)
		}
	}
	counts := map[string]int{}
	for _, c := range manifest.Cases {
		for cell, f := range c.Files {
			if !strings.HasSuffix(cell, ".report") {
				continue
			}
			mode := strings.TrimSuffix(cell, ".report")
			counts[mode]++
			t.Run(c.ID+"/"+mode, func(t *testing.T) {
				for _, composed := range []bool{false, true} {
					w, stdout, stderr, root := setup(t)
					report := fixture(t, f, root)
					so, ok := c.Files[mode+".stdout"]
					if !ok {
						t.Fatal("missing stdout")
					}
					se, ok := c.Files[mode+".stderr"]
					if !ok {
						t.Fatal("missing stderr")
					}
					wantOut, wantErr := fixture(t, so, root), fixture(t, se, root)
					if !bytes.Equal(wantOut, append(append([]byte(nil), report...), 10)) {
						t.Fatal("console LF contract")
					}
					records := input(t, c.InputRecords, root).Object()
					formatted := string(report)
					if composed {
						v := input(t, c.Options, root).Object()
						o := render.RenderOptions{Color: v.Get("color"), Out: v.Get("out"), CustomFormat: v.Get("customFormat"), CSVComponentPrefix: v.Get("csvComponentPrefix"), JSON: model.Bool(mode == "json"), CSV: model.Bool(mode == "csv"), Markdown: model.Bool(mode == "markdown"), Summary: model.Bool(mode == "summary")}
						if c.CustomFormat != "" {
							o.CustomFormat = input(t, c.CustomFormat, root)
						}
						var e error
						formatted, e = render.New(nil).Format(records, o)
						if e != nil {
							t.Fatal(e)
						}
					}
					if e := w.Deliver(context.Background(), formatted, records, DeliveryOptions{Out: model.String("nested/report")}); e != nil {
						t.Fatal(e)
					}
					if !bytes.Equal(read(t, filepath.Join(root, "nested/report")), report) || stdout.Len() != 0 || !bytes.Equal(stderr.Bytes(), wantErr) {
						t.Fatal("file bytes", composed)
					}
					if e := w.Deliver(context.Background(), formatted, records, DeliveryOptions{}); e != nil {
						t.Fatal(e)
					}
					if !bytes.Equal(stdout.Bytes(), wantOut) || !bytes.Equal(stderr.Bytes(), wantErr) {
						t.Fatal("stdout bytes", composed)
					}
					if c.ExpectedStatus != 0 {
						t.Fatal("unexpected status declaration")
					}
				}
			})
		}
	}
	if len(manifest.Cases) != 37 {
		t.Fatal("case inventory")
	}
	for mode, n := range map[string]int{"tree": 33, "json": 37, "csv": 37, "markdown": 37, "summary": 35} {
		if counts[mode] != n {
			t.Fatal("mode inventory", mode, counts[mode])
		}
	}
	t.Logf("179 report cells × injected/composed × file/stdout: %v", counts)
}
func TestExportManifestExactTenBytes(t *testing.T) {
	w, stdout, stderr, root := setup(t)
	caseDir, e := filepath.Abs(fixtureRoot + "/exports")
	if e != nil {
		t.Fatal(e)
	}
	dest, ignored := filepath.Join(root, "licenses"), filepath.Join(root, "ignored")
	b := read(t, caseDir+"/manifest.json")
	for old, replacement := range map[string]string{"<CASE>": caseDir, "<DEST>": dest, "<IGNORED>": ignored} {
		b = bytes.ReplaceAll(b, []byte(old), []byte(replacement))
	}
	v := decode(t, b).Object()
	options := v.Get("options").Object()
	records := v.Get("records").Object()
	formatted, e := render.New(nil).Format(records, render.RenderOptions{JSON: model.Bool(true)})
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Deliver(context.Background(), formatted, records, DeliveryOptions{Files: options.Get("files"), Out: options.Get("out")}); e != nil {
		t.Fatal(e)
	}
	expected := []byte{0x22, 0x72, 0x61, 0x77, 0x22, 13, 10, 0, 255, 10}
	source := read(t, caseDir+"/input/LICENSE.bin")
	if len(source) != 10 || !bytes.Equal(source, expected) {
		t.Fatal("ten-byte input")
	}
	for _, name := range v.Get("expectedFiles").Array().Elements {
		want := read(t, filepath.Join(caseDir, "expected", name.String()))
		got := read(t, filepath.Join(dest, name.String()))
		if !bytes.Equal(got, source) || !bytes.Equal(got, want) {
			t.Fatal("export bytes")
		}
	}
	for _, p := range v.Get("expectedAbsent").Array().Elements {
		if _, e := os.Stat(p.String()); !errors.Is(e, fs.ErrNotExist) {
			t.Fatal("ignored exists", e)
		}
	}
	if stdout.String() != v.Get("expectedStdout").String() || stderr.String() != v.Get("expectedStderr").String() {
		t.Fatal("streams")
	}
}
func TestMissingManifest(t *testing.T) {
	w, stdout, stderr, _ := setup(t)
	dir := fixtureRoot + "/diagnostics/D-missing-export"
	m := decode(t, read(t, dir+"/manifest.json")).Object()
	r := model.NewObject()
	r.Set("alpha@1.0.0", model.ObjectValue(model.NewObject()))
	if e := w.AsFiles(context.Background(), r, "licenses"); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(stdout.Bytes(), read(t, filepath.Join(dir, m.Get("stdout").String()))) || !bytes.Equal(stderr.Bytes(), read(t, filepath.Join(dir, m.Get("stderr").String()))) {
		t.Fatal("missing warning fixture")
	}
}

func TestColorManifestDelivery(t *testing.T) {
	m := decode(t, read(t, fixtureRoot+"/color/manifest.json")).Object()
	for _, c := range m.Get("cases").Array().Elements {
		for _, withOut := range []bool{false, true} {
			v := c.Object()
			t.Run(v.Get("id").String()+string(rune('0'+boolint(withOut))), func(t *testing.T) {
				w, stdout, stderr, root := setup(t)
				r := v.Get("inputRecords").Object() // Decode a fresh copy for each mutation scenario.
				raw, e := render.EncodeJSON(model.ObjectValue(r), "")
				if e != nil {
					t.Fatal(e)
				}
				r = decode(t, []byte(raw)).Object()
				put(t, filepath.Join(root, "LICENSE"), []byte("raw"))
				for _, k := range r.Keys() {
					r.Get(k).Object().Set("licenseFile", model.String("LICENSE"))
				}
				o := render.RenderOptions{Color: model.Bool(true)}
				if withOut {
					o.Out = model.String("ignored")
				}
				styler := style.New(style.Profile{Enabled: model.Truthy(v.Get("globalChalkEnabled")), Level: 1})
				formatted, e := render.New(styler).Format(r, o)
				if e != nil {
					t.Fatal(e)
				}
				keys := append([]string(nil), r.Keys()...)
				if e = w.Deliver(context.Background(), formatted, r, DeliveryOptions{Files: model.String("L"), Out: o.Out}); e != nil {
					t.Fatal(e)
				}
				for _, k := range keys {
					if string(read(t, filepath.Join(root, "L", k+"-LICENSE.txt"))) != "raw" {
						t.Fatal("mutated key repaired")
					}
				}
				if stdout.Len() != 0 || stderr.Len() != 0 {
					t.Fatal("streams")
				}
				if withOut {
					if len(keys) != 1 {
						t.Fatal("out must suppress mutation")
					}
				} else if v.Get("id").String() == "disabled-global-same-key-delete" && len(keys) != 0 {
					t.Fatal("same-key deletion")
				}
			})
		}
	}
}
