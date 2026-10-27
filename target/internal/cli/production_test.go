package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"theseus.local/licensechecker/internal/args"
	"theseus.local/licensechecker/internal/deliver"
	"theseus.local/licensechecker/internal/diagnostic"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/policy"
	"theseus.local/licensechecker/internal/render"
	"theseus.local/licensechecker/internal/spdxcompat"
	"theseus.local/licensechecker/internal/style"
	"theseus.local/licensechecker/model"
)

type callbackScanner struct {
	result model.ScanResult
	log    *diagnostic.Logger
}

func (s callbackScanner) Scan(context.Context, model.ScanOptions) (model.ScanResult, error) {
	if err := s.log.DebugError(s.result.CallbackErr); err != nil {
		return model.ScanResult{}, err
	}
	return s.result, nil
}

// Controlled completion envelope, real parser/policy/diagnostic/render/delivery:
// this is explicitly not an installed resolver-error fixture.
func TestCallbackWithUsableRecordsContinuesRealConsumers(t *testing.T) {
	var out, stderr bytes.Buffer
	env := model.Environment{CWD: t.TempDir(), Argv: []string{"node", "tool", "--json"}, Env: map[string]string{"DEBUG": "license-checker:error", "DEBUG_HIDE_DATE": "true", "DEBUG_COLORS": "false"}, Stdout: &out, Stderr: &stderr}
	styler := style.New(style.Detect(env))
	logger := diagnostic.New(diagnostic.ConfigFrom(env, styler))
	fields := model.NewObject()
	fields.Set("licenses", model.String("MIT"))
	records := model.NewObject()
	records.Set("pkg@1", model.ObjectValue(fields))
	s := callbackScanner{result: model.ScanResult{Records: records, CallbackErr: errors.New("recoverable"), CustomFormat: model.Undefined()}, log: logger}
	a := New(args.New(args.Context{CWD: env.CWD, Argv: env.Argv, Warnings: &stderr}), s, policy.New(spdxcompat.New(spdxcompat.BaselineData()), logger), render.New(styler), deliver.New(fileio.OS{CWD: env.CWD}, &out, logger, env.CWD), logger, env)
	if status := a.Run(context.Background()); status != 0 {
		t.Fatalf("status=%d %s", status, stderr.String())
	}
	if out.String() != "{\n  \"pkg@1\": {\n    \"licenses\": \"MIT\"\n  }\n}\n\n" {
		t.Fatalf("report=%q", out.String())
	}
	if debug, callback := strings.Index(stderr.String(), "license-checker:error"), strings.Index(stderr.String(), "Found error\n"); debug < 0 || callback <= debug {
		t.Fatalf("stderr=%q", stderr.String())
	}
}

func TestProductionGlobalStyleAndOutSuppression(t *testing.T) {
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, "package.json"), []byte(`{"name":"pkg","version":"1.0.0","license":"MIT"}`), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "LICENSE"), []byte("raw license"), 0666); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	env := model.Environment{CWD: cwd, Argv: []string{"node", "tool", "--color", "--summary"}, Env: map[string]string{"FORCE_COLOR": "0"}, Stdout: &out, Stderr: &stderr}
	if status := NewProduction(env).Run(context.Background()); status != 0 || out.String() != "\n" || stderr.Len() != 0 {
		t.Fatalf("same-key deletion: %d %q %q", status, out.String(), stderr.String())
	}
	// Out disables key mutation even when Files wins. Explicit parsed color is
	// independent of globally disabled styling; without Out the key is deleted.
	out.Reset()
	stderr.Reset()
	env.Argv = []string{"node", "tool", "--color", "--files", "export", "--out", "ignored"}
	if status := NewProduction(env).Run(context.Background()); status != 0 || out.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("out/files: %d %q %q", status, out.String(), stderr.String())
	}
	if got, err := os.ReadFile(filepath.Join(cwd, "export/pkg@1.0.0-LICENSE.txt")); err != nil || string(got) != "raw license" {
		t.Fatalf("export %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(cwd, "ignored")); !os.IsNotExist(err) {
		t.Fatal("out did not lose to files", err)
	}
	// Structured JSON defaults turn parsed color off even with global support.
	out.Reset()
	stderr.Reset()
	env.Env["FORCE_COLOR"] = "1"
	env.Argv = []string{"node", "tool", "--json", "--color"}
	if status := NewProduction(env).Run(context.Background()); status != 0 || !strings.Contains(out.String(), "pkg@1.0.0") || strings.Contains(out.String(), `\u001b`) {
		t.Fatalf("structured %d %q %q", status, out.String(), stderr.String())
	}
}
