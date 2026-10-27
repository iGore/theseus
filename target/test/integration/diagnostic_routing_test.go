package integration

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"theseus.local/licensechecker/internal/cli"
	"theseus.local/licensechecker/internal/customformat"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/derive"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/scan"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

type routingParser struct{ bag *model.Object }

func (p routingParser) Parse([]string) (model.ParseOptions, error) {
	return model.ParseOptions{Values: p.bag}, nil
}

type routingResolver struct {
	root    *model.Node
	pending error
}

func (r routingResolver) Resolve(_ context.Context, o model.ResolveOptions) (*model.Node, error) {
	o.Log("resolver event %s", model.String("forwarded"))
	return r.root, r.pending
}

// A controlled resolver yields usable data plus E, not a fabricated installed
// tree. All downstream selection, diagnostics, rendering and delivery are real.
func TestDiagnosticRoutingFiveModesThreeDestinations(t *testing.T) {
	for _, mode := range []string{"tree", "summary", "json", "csv", "markdown"} {
		for _, dest := range []string{"stdout", "out", "files"} {
			t.Run(mode+"/"+dest, func(t *testing.T) {
				dir := t.TempDir()
				var out, stderr bytes.Buffer
				env := model.Environment{CWD: dir, Stdout: &out, Stderr: &stderr, Env: map[string]string{"DEBUG": "license-checker:*", "DEBUG_HIDE_DATE": "true", "DEBUG_COLORS": "false"}}
				styler := style.New(style.Profile{})
				logger := diagnostic.New(diagnostic.ConfigFrom(env, styler))
				engine := spdxcompat.New(spdxcompat.BaselineData())
				fs := fileio.OS{CWD: dir}
				n := model.NewObject()
				for k, v := range map[string]string{"name": "p", "version": "1", "license": "MIT", "readme": "present"} {
					n.Set(k, model.String(v))
				}
				node := model.NewNode(n)
				node.Root = true
				bag := model.NewObject()
				if mode != "tree" {
					bag.Set(mode, model.Bool(true))
				}
				bag.Set("start", model.String(dir))
				path := filepath.Join(dir, "report")
				if dest != "stdout" {
					bag.Set(dest, model.String(path))
				}
				selector := policy.New(engine, logger)
				scanner := scan.New(routingResolver{node, errors.New("pending E")}, scan.DeriveAdapter{Producer: derive.New(fs, derive.NewClassifier(engine), customformat.Projector{}, styler)}, selector, nil, logger)
				app := cli.New(routingParser{bag}, scanner, selector, render.New(styler), deliver.New(fs, &out, logger, dir), logger, env)
				if status := app.Run(context.Background()); status != 0 {
					t.Fatalf("status %d stderr %q", status, stderr.String())
				}
				if !strings.Contains(out.String(), "license-checker:log scanning") || !strings.Contains(out.String(), "resolver event forwarded") {
					t.Fatalf("log routing %q", out.String())
				}
				debug := strings.Index(stderr.String(), "license-checker:error")
				callback := strings.Index(stderr.String(), "Found error\n")
				if debug < 0 || callback <= debug || !strings.Contains(stderr.String(), "pending E") {
					t.Fatalf("error order %q", stderr.String())
				}
				if strings.Contains(stderr.String(), "license-checker:log") || strings.Contains(out.String(), "Found error") || strings.Contains(out.String(), "license-checker:error") {
					t.Fatal("stream leak")
				}
				if dest == "out" {
					b, err := os.ReadFile(path)
					if err != nil || bytes.Contains(b, []byte("license-checker:")) || bytes.Contains(b, []byte("Found error")) {
						t.Fatalf("dirty report %q %v", b, err)
					}
				} else if dest == "files" {
					if !strings.HasSuffix(stderr.String(), "no license file found for: p@1\n") {
						t.Fatal("warning continuation", stderr.String())
					}
					entries, err := os.ReadDir(path)
					if err != nil || len(entries) != 0 {
						t.Fatal("empty export", entries, err)
					}
				}
			})
		}
	}
}
