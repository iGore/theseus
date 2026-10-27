package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"theseus.local/licensechecker/internal/orderedjson"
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

func loadCases(t *testing.T) []fixtureCase {
	t.Helper()
	coverage, err := os.ReadFile(filepath.Join(fixtureRoot, "coverage.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cov struct {
		Flags map[string]struct{ Conformance string }
	}
	if err = json.Unmarshal(coverage, &cov); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"json", "csv", "markdown", "summary", "color", "customFormat", "csvComponentPrefix", "out"} {
		if cov.Flags[flag].Conformance != "compatible" {
			t.Fatalf("unapproved conformance for %s", flag)
		}
	}
	b, e := os.ReadFile(filepath.Join(fixtureRoot, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var m struct{ Cases []fixtureCase }
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	if len(m.Cases) != 37 {
		t.Fatalf("cases=%d", len(m.Cases))
	}
	return m.Cases
}
func decodeFixture(t *testing.T, path, root string) model.Value {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(fixtureRoot, path))
	if e != nil {
		t.Fatal(e)
	}
	v, e := orderedjson.DecodeJSON(bytes.ReplaceAll(b, []byte("<ROOT>"), []byte(root)))
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func caseInput(t *testing.T, c fixtureCase, root string) (*model.Object, RenderOptions) {
	t.Helper()
	records := decodeFixture(t, c.InputRecords, root).Object()
	v := decodeFixture(t, c.Options, root).Object()
	o := RenderOptions{Color: v.Get("color"), Out: v.Get("out"), CustomFormat: v.Get("customFormat"), CSVComponentPrefix: v.Get("csvComponentPrefix")}
	if c.CustomFormat != "" {
		o.CustomFormat = decodeFixture(t, c.CustomFormat, root)
	}
	return records, o
}
func setMode(o *RenderOptions, mode string) {
	o.JSON = model.Bool(mode == "json")
	o.CSV = model.Bool(mode == "csv")
	o.Markdown = model.Bool(mode == "markdown")
	o.Summary = model.Bool(mode == "summary")
}
func TestManifest179(t *testing.T) {
	counts := map[string]int{}
	root := filepath.ToSlash(t.TempDir())
	for _, c := range loadCases(t) {
		for cell, f := range c.Files {
			if !strings.HasSuffix(cell, ".report") {
				continue
			}
			mode := strings.TrimSuffix(cell, ".report")
			counts[mode]++
			t.Run(c.ID+"/"+mode, func(t *testing.T) {
				records, o := caseInput(t, c, root)
				setMode(&o, mode)
				got, e := New(nil).Format(records, o)
				if e != nil {
					t.Fatal(e)
				}
				if c.ExpectedStatus != 0 {
					t.Fatalf("unexpected seam status %d", c.ExpectedStatus)
				}
				for _, ch := range []string{"report", "stdout", "stderr"} {
					ff, ok := c.Files[mode+"."+ch]
					if !ok {
						t.Fatal("missing channel", ch)
					}
					b, e := os.ReadFile(filepath.Join(fixtureRoot, ff.Path))
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.Sum256(b)
					if len(b) != ff.Bytes || hex.EncodeToString(sum[:]) != ff.SHA256 {
						t.Fatal("fixture integrity", ff.Path)
					}
					want := bytes.ReplaceAll(b, []byte("<ROOT>"), []byte(root))
					actual := got
					if ch == "stdout" {
						actual += "\n"
					}
					if ch == "stderr" {
						actual = ""
					}
					if !bytes.Equal([]byte(actual), want) {
						t.Errorf("%s %s\ngot  %q\nwant %q", f.Path, ch, actual, want)
					}
				}
			})
		}
	}
	for mode, n := range map[string]int{"tree": 33, "json": 37, "csv": 37, "markdown": 37, "summary": 35} {
		if counts[mode] != n {
			t.Errorf("%s cells=%d want=%d", mode, counts[mode], n)
		}
	}
}
