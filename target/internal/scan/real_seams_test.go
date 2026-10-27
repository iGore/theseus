package scan

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/model"
)

type graphResolver struct {
	root *model.Node
	err  error
}

func (r graphResolver) Resolve(context.Context, model.ResolveOptions) (*model.Node, error) {
	return r.root, r.err
}

func TestRealTokenizerNormalizationPolicyAndConfig(t *testing.T) {
	for _, empty := range []bool{true, false} {
		t.Run(map[bool]string{true: "empty", false: "nonempty"}[empty], func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			logger := diagnostic.New(diagnostic.ConfigFrom(model.Environment{Stdout: &stdout, Stderr: &stderr}, nil))
			engine := spdxcompat.New(spdxcompat.BaselineData())
			fs := fileio.OS{CWD: t.TempDir()}
			d := DeriveAdapter{derive.New(fs, derive.NewClassifier(engine), customformat.Projector{}, plain{})}
			r := node("x", "1", true, false)
			r.Manifest.Set("license", model.String("MIT"))
			r.Manifest.Set("path", model.String(fs.CWD))
			if empty {
				r.Manifest.Set("version", model.Undefined())
			}
			o := model.NewObject()
			o.Set("exclude", model.String(","))
			s := New(graphResolver{r, errors.New("pending")}, d, policy.New(engine, logger), customformat.New(fixtureReader{fs}), logger)
			got, err := s.Scan(context.Background(), model.ScanOptions{Values: o})
			var f *model.Fault
			if !errors.As(err, &f) || f.Kind != "Type" || f.Operation != "null.map" || got.CallbackErr != nil || got.Records != nil {
				t.Fatal(got, err)
			}
			if stdout.Len() != 0 || stderr.Len() != 0 {
				t.Fatal("terminal callback debug/emission")
			}
			if empty {
				return
			}
			o.Delete("exclude")
			o.Set("onlyunknown", model.Bool(true))
			got, err = s.Scan(context.Background(), model.ScanOptions{Values: o})
			if err != nil || got.CallbackErr == nil || got.CallbackErr.Error() != "No packages found in this path.." {
				t.Fatal(got, err)
			}
			r.Manifest.Set("private", model.Bool(true))
			o.Delete("onlyunknown")
			o.Set("failOn", model.String("UNLICENSED"))
			got, err = s.Scan(context.Background(), model.ScanOptions{Values: o})
			var exit *model.PolicyExit
			if !errors.As(err, &exit) || !exit.Emitted || got.Records != nil || bytes.Count(stderr.Bytes(), []byte("UNLICENSED")) != 1 {
				t.Fatal(got, err, stderr.String())
			}
			o.Delete("failOn")
			o.Set("customPath", model.String("absent"))
			got, err = s.Scan(context.Background(), model.ScanOptions{Values: o})
			if err != nil || got.CustomFormat.Kind() != model.ErrorKind || o.Get("customFormat").Kind() != model.ErrorKind {
				t.Fatal(got, err)
			}
			if err := os.WriteFile(filepath.Join(fs.CWD, "null.json"), []byte("null"), 0644); err != nil {
				t.Fatal(err)
			}
			o.Set("customPath", model.String("null.json"))
			got, err = s.Scan(context.Background(), model.ScanOptions{Values: o})
			if !errors.As(err, &f) || f.Kind != "Type" || got.Records != nil || got.CallbackErr != nil || o.Get("customFormat").Kind() != model.NullKind {
				t.Fatal(got, err)
			}
		})
	}
}
