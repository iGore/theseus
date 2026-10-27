package scan

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/installed"
	"theseus.local/licensechecker/internal/npmsemver"
	"theseus.local/licensechecker/internal/orderedjson"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

type plain struct{}

type fixtureReader struct{ fs fileio.OS }

func (r fixtureReader) ReadFile(p string) ([]byte, error) {
	return r.fs.ReadFile(context.Background(), p)
}

func (plain) BoldRed(s string) string { return s }

// encodeRecordMap is a test assertion adapter, NOT a production renderer. This
// seam has exactly string-valued fields; any unexpected kind fails the test.
func encodeRecordMap(t *testing.T, o *model.Object) []byte {
	t.Helper()
	var b strings.Builder
	b.WriteString("{\n")
	keys := SortedKeys(o)
	quote := func(s string) string { x, _ := json.Marshal(s); return string(x) }
	for i, k := range keys {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString("  " + quote(k) + ": {\n")
		r := o.Get(k).Object()
		for j, f := range r.Keys() {
			if j > 0 {
				b.WriteString(",\n")
			}
			v := r.Get(f)
			if v.Kind() != model.StringKind {
				t.Fatalf("unexpected %s.%s kind %v", k, f, v.Kind())
			}
			b.WriteString("    " + quote(f) + ": " + quote(v.String()))
		}
		b.WriteString("\n  }")
	}
	b.WriteString("\n}\n")
	return []byte(b.String())
}
func TestInstalledProducingRecordGolden(t *testing.T) {
	base := filepath.Join("..", "..", "..", "specs", "fixtures", "source-derived")
	for _, x := range []struct {
		id           string
		p, d, direct bool
	}{{"I-all", false, false, false}, {"I-production", true, false, false}, {"I-development", false, true, false}, {"I-both", true, true, false}, {"I-direct", false, false, true}} {
		t.Run(x.id, func(t *testing.T) {
			root := t.TempDir()
			src := filepath.Join(base, "installed", "basic")
			if e := filepath.WalkDir(src, func(p string, entry os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				rel, e := filepath.Rel(src, p)
				if e != nil {
					return e
				}
				dest := filepath.Join(root, rel)
				if entry.IsDir() {
					return os.MkdirAll(dest, 0755)
				}
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				return os.WriteFile(dest, b, 0644)
			}); e != nil {
				t.Fatal(e)
			}
			fs := fileio.OS{CWD: root}
			versions := npmsemver.New()
			res := installed.New(fs, installed.NewNormalizer(fs, orderedjson.DecodeJSON, versions), versions)
			o := model.NewObject()
			o.Set("start", model.String(root))
			o.Set("production", model.Bool(x.p))
			o.Set("development", model.Bool(x.d))
			if x.direct {
				o.Set("direct", model.Bool(true))
			}
			parsed, err := args.New(args.Context{CWD: root, ColorSupport: model.Bool(false)}).Defaults(o)
			if err != nil {
				t.Fatal(err)
			}
			inputs := args.Inputs(parsed)
			d := DeriveAdapter{derive.New(fs, derive.NewClassifier(spdxcompat.New(spdxcompat.BaselineData())), customformat.Projector{}, plain{})}
			logger := diagnostic.New(diagnostic.ConfigFrom(model.Environment{Stdout: io.Discard, Stderr: io.Discard}, nil))
			selector := policy.New(spdxcompat.New(spdxcompat.BaselineData()), logger)
			scanner := New(res, d, selector, customformat.New(fixtureReader{fs}), logger)
			result, e := scanner.Scan(context.Background(), inputs.Scan)
			if e != nil || result.CallbackErr != nil {
				t.Fatal(e, result.CallbackErr)
			}
			out := result.Records
			want, e := os.ReadFile(filepath.Join(base, "cases", x.id, "input-records.json"))
			if e != nil {
				t.Fatal(e)
			}
			want = bytes.ReplaceAll(want, []byte("<ROOT>"), []byte(root))
			got := encodeRecordMap(t, out)
			if !bytes.Equal(got, want) {
				t.Fatalf("produced map bytes differ\ngot %s\nwant %s", got, want)
			}
			// These are real producing-scan -> renderer -> delivery seams, not
			// binary acceptance. The absent CLI remains a separate final gate.
			for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
				t.Run(mode, func(t *testing.T) {
					opts := inputs.Render
					opts.CustomFormat = result.CustomFormat
					switch mode {
					case "json":
						opts.JSON = model.Bool(true)
					case "csv":
						opts.CSV = model.Bool(true)
					case "markdown":
						opts.Markdown = model.Bool(true)
					case "summary":
						opts.Summary = model.Bool(true)
					}
					formatted, err := render.New(nil).Format(out, opts)
					if err != nil {
						t.Fatal(err)
					}
					assert := func(ext string, got []byte) {
						t.Helper()
						want, err := os.ReadFile(filepath.Join(base, "cases", x.id, "expected", mode+"."+ext))
						if err != nil {
							t.Fatal(err)
						}
						want = bytes.ReplaceAll(want, []byte("<ROOT>"), []byte(root))
						if !bytes.Equal(got, want) {
							t.Fatalf("%s bytes differ\ngot %s\nwant %s", ext, got, want)
						}
					}
					assert("report", []byte(formatted))
					var stdout, stderr bytes.Buffer
					log := diagnostic.New(diagnostic.ConfigFrom(model.Environment{Stdout: &stdout, Stderr: &stderr}, nil))
					writer := deliver.New(fs, &stdout, log, root)
					if err = writer.Deliver(context.Background(), formatted, out, inputs.Delivery); err != nil {
						t.Fatal(err)
					}
					assert("stdout", stdout.Bytes())
					assert("stderr", stderr.Bytes())
				})
			}
		})
	}
}
