package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/spdx"
)

func TestExtractRecordsBoundStages(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "LICENSE")
	if err := os.WriteFile(path, []byte("Permission is hereby granted, free of charge, to any\n"), 0600); err != nil {
		t.Fatal(err)
	}
	n := &npmgraph.Node{Path: dir, Manifest: npmgraph.RootManifest{Name: "locale", Version: "0.1.0", License: "https://license.example/terms"}}
	got, err := extractRecords(n, records.Options{Format: jsvalue.Undefined}, newLicenseStages())
	want := []records.Record{{ID: "locale@0.1.0", Fields: []records.Field{{Key: "licenses", Value: "MIT*"}, {Key: "path", Value: dir}, {Key: "licenseFile", Value: path}}}}
	if err != nil || !reflect.DeepEqual(got.Records, want) {
		t.Fatalf("%+v %v", got, err)
	}
	_, err = extractRecords(n, records.Options{Format: jsvalue.NewValue(nil)}, newLicenseStages())
	if err == nil || err.Error() != "TypeError: Cannot read properties of null (reading 'repository')" {
		t.Fatal(err)
	}
}

func TestNormalOutAndRenderFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"edge","version":"1.0.0","licenses":["hasOwnProperty"]}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "nested", "report")
	var out, stderr bytes.Buffer
	code := run([]string{"--start", dir, "--no-color", "--json", "--packages", "missing@1.0.0", "--out", dest}, &out, &stderr)
	data, err := os.ReadFile(dest)
	if code != 0 || out.Len() != 0 || stderr.Len() != 0 || err != nil || string(data) != "{}\n" {
		t.Fatalf("status %d stdout %q stderr %q data %q %v", code, out.String(), stderr.String(), data, err)
	}
	dest = filepath.Join(dir, "failure", "report")
	out.Reset()
	stderr.Reset()
	code = run([]string{"--start", dir, "--no-color", "--summary", "--out", dest}, &out, &stderr)
	if code != 1 || out.Len() != 0 || stderr.String() != "TypeError: obj.hasOwnProperty is not a function\n" {
		t.Fatalf("%d %q %q", code, out.String(), stderr.String())
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination: %v", err)
	}
}

func TestNormalDeliveryWiring(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{\"name\":\"edge\",\"version\":\"1.0.0\",\"license\":\"MIT\"}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("license bytes\n"), 0600); err != nil {
		t.Fatal(err)
	}
	files := filepath.Join(dir, "copies")
	dest := filepath.Join(dir, "report")
	var out, stderr bytes.Buffer
	code := run([]string{"--start", dir, "--json", "--no-color", "--files", files, "--out", dest}, &out, &stderr)
	b, err := os.ReadFile(filepath.Join(files, "edge@1.0.0-LICENSE.txt"))
	if code != 0 || out.Len() != 0 || stderr.Len() != 0 || err != nil || string(b) != "license bytes\n" {
		t.Fatal(code, out.String(), stderr.String(), string(b), err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	out.Reset()
	stderr.Reset()
	code = run([]string{"--start", dir, "--json", "--no-color", "--out", files}, &out, &stderr)
	if code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "EISDIR") || !strings.Contains(stderr.String(), "open") || !strings.Contains(stderr.String(), files) {
		t.Fatal(code, out.String(), stderr.String())
	}
}

func TestScanInstalledActualRelativeAndNull(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "node_modules", "alpha")
	if err := os.MkdirAll(alpha, 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		filepath.Join(dir, "package.json"):   `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alpha":"1.0.0"}}`,
		filepath.Join(alpha, "package.json"): `{"name":"alpha","version":"1.0.0","license":"MIT"}`,
		filepath.Join(alpha, "LICENSE"):      "Permission is hereby granted, free of charge, to any\n",
	} {
		if err := os.WriteFile(name, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	options := jsvalue.NewObject()
	options.Set("start", jsvalue.NewValue(dir))
	options.Set("relativeLicensePath", jsvalue.NewValue(true))
	got, callback, err := scanInstalled(context.Background(), options, records.ProjectOptions{}, newLicenseStages(), nil)
	if err != nil || callback != nil {
		t.Fatal(err, callback)
	}
	var found *records.Record
	for i := range got {
		if got[i].ID == "alpha@1.0.0" {
			found = &got[i]
		}
	}
	want := []records.Field{{Key: "licenses", Value: "MIT"}, {Key: "path", Value: alpha}, {Key: "licenseFile", Value: "node_modules/alpha/LICENSE"}}
	if found == nil || !reflect.DeepEqual(found.Fields, want) {
		t.Fatalf("%v", got)
	}
	_, callback, err = scanInstalled(context.Background(), options, records.ProjectOptions{HasCustomFormat: true, CustomFormatValue: jsvalue.NewValue(nil)}, newLicenseStages(), nil)
	if err == nil || callback != nil || err.Error() != "TypeError: Cannot read properties of null (reading 'repository')" {
		t.Fatal(err, callback)
	}
}

func TestFormatExtractionError(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want string
	}{
		{&extractionFailure{cause: &os.PathError{Op: "open", Path: "/p/LICENSE", Err: syscall.EACCES}}, "Error: EACCES: permission denied, open '/p/LICENSE'\n"},
		{&extractionFailure{cause: &os.PathError{Op: "scandir", Path: "/p/locked", Err: syscall.EACCES}}, "Error: EACCES: permission denied, scandir '/p/locked'\n"},
		{&extractionFailure{cause: &os.PathError{Op: "open", Path: "/p/file", Err: syscall.ENOTDIR}}, "Error: ENOTDIR: not a directory, scandir '/p/file'\n"},
		{&extractionFailure{cause: fmt.Errorf("TypeError: Cannot read properties of null (reading 'repository')")}, "TypeError: Cannot read properties of null (reading 'repository')\n"},
	} {
		if got := formatExtractionError(tt.err); got != tt.want {
			t.Fatalf("%q != %q", got, tt.want)
		}
	}
}

type graphTestScheduler struct{ calls atomic.Int32 }

type deniedEvidenceFS struct{ info os.FileInfo }

type deniedDirectoryFS struct{}

func (deniedDirectoryFS) Exists(path string) bool { return path == "/p/locked" }
func (deniedDirectoryFS) ReadDir(path string) ([]string, error) {
	return nil, &os.PathError{Op: "scandir", Path: path, Err: syscall.EACCES}
}
func (deniedDirectoryFS) Lstat(string) (os.FileInfo, error) { return nil, syscall.ENOENT }
func (deniedDirectoryFS) ReadFile(string) ([]byte, error)   { return nil, syscall.ENOENT }

func (f deniedEvidenceFS) Exists(path string) bool           { return path == "/p" }
func (f deniedEvidenceFS) ReadDir(string) ([]string, error)  { return []string{"LICENSE"}, nil }
func (f deniedEvidenceFS) Lstat(string) (os.FileInfo, error) { return f.info, nil }
func (f deniedEvidenceFS) ReadFile(path string) ([]byte, error) {
	return nil, &os.PathError{Op: "open", Path: path, Err: syscall.EACCES}
}

func TestRunNormalExtractionFailures(t *testing.T) {
	t.Setenv("DEBUG", "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"p","version":"1.0.0","license":"https://license.example/terms","path":"/p"}`), 0600); err != nil {
		t.Fatal(err)
	}
	regular := filepath.Join(dir, "regular")
	if err := os.WriteFile(regular, nil, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(regular)
	if err != nil {
		t.Fatal(err)
	}
	options := jsvalue.NewObject()
	options.Set("start", jsvalue.NewValue(dir))
	factory := func() licenseStages {
		stages := newLicenseStages()
		stages.EvidenceFS = deniedEvidenceFS{info}
		return stages
	}
	var out, stderr bytes.Buffer
	if status := runNormalWithStages(options, &out, &stderr, factory); status != 1 || out.String() != "" || stderr.String() != "Error: EACCES: permission denied, open '/p/LICENSE'\n" {
		t.Fatalf("%d %q %q", status, out.String(), stderr.String())
	}
	out.Reset()
	stderr.Reset()
	options.Set("customFormat", jsvalue.NewValue(nil))
	if status := runNormalWithStages(options, &out, &stderr, factory); status != 1 || out.String() != "" || stderr.String() != "TypeError: Cannot read properties of null (reading 'repository')\n" {
		t.Fatalf("%d %q %q", status, out.String(), stderr.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"p","version":"1.0.0","license":"MIT","readme":"ordinary readme","path":"/p/locked"}`), 0600); err != nil {
		t.Fatal(err)
	}
	options.Delete("customFormat")
	out.Reset()
	stderr.Reset()
	dirFactory := func() licenseStages {
		stages := newLicenseStages()
		stages.EvidenceFS = deniedDirectoryFS{}
		return stages
	}
	if status := runNormalWithStages(options, &out, &stderr, dirFactory); status != 1 || out.String() != "" || stderr.String() != "Error: EACCES: permission denied, scandir '/p/locked'\n" {
		t.Fatalf("%d %q %q", status, out.String(), stderr.String())
	}
}

func TestF006BoundExtraction(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"locale","version":"0.1.0","license":"https://license.example/terms"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("Permission is hereby granted, free of charge, to any\n"), 0600); err != nil {
		t.Fatal(err)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	opts.Set("relativeLicensePath", jsvalue.NewValue(true))
	got, _, err := scanInstalled(context.Background(), opts, records.ProjectOptions{}, newLicenseStages(), nil)
	if err != nil || len(got) != 1 || got[0].Fields[0].Value != "MIT*" {
		t.Fatal(got, err)
	}
	found := false
	for _, field := range got[0].Fields {
		if field.Key == "licenseFile" && field.Value == "LICENSE" {
			found = true
		}
	}
	if !found {
		t.Fatal(got)
	}
	_, _, err = scanInstalled(context.Background(), opts, records.ProjectOptions{HasCustomFormat: true, CustomFormatValue: jsvalue.NewValue(nil)}, newLicenseStages(), nil)
	if err == nil || !strings.Contains(err.Error(), "TypeError") {
		t.Fatal(err)
	}
}

func TestDanglingRootCallbackError(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "dangling")
	if err := os.Symlink(filepath.Join(dir, "missing"), link); err != nil {
		t.Fatal(err)
	}
	options := jsvalue.NewObject()
	options.Set("start", jsvalue.NewValue(link))
	out, callback, err := scanInstalled(context.Background(), options, records.ProjectOptions{}, newLicenseStages(), nil)
	if err != nil || len(out) != 0 || callback == nil || callback.Error() != "No packages found in this path.." {
		t.Fatalf("records=%v callback=%v error=%v", out, callback, err)
	}
}

func createProjectedRootFixture(t *testing.T, dir string) string {
	t.Helper()
	scan := filepath.Join(dir, "scan")
	child := filepath.Join(scan, "node_modules", "p")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf(`{"name":"app","version":"1.0.0","license":"MIT","path":%q,"dependencies":{"p":"1.0.0"}}`, filepath.Join(dir, "projected"))
	for path, data := range map[string]string{
		filepath.Join(scan, "package.json"):  manifest,
		filepath.Join(child, "package.json"): `{"name":"p","version":"1.0.0","license":"MIT"}`,
		filepath.Join(child, "LICENSE"):      "MIT",
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return scan
}

func assertProjectedLicenseJSON(t *testing.T, output string) {
	t.Helper()
	var result map[string]map[string]any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("invalid JSON %q: %v", output, err)
	}
	if got := result["p@1.0.0"]["licenseFile"]; got != "../scan/node_modules/p/LICENSE" {
		t.Fatalf("licenseFile=%v, output=%s", got, output)
	}
}

func TestRunWithStagesProjectedLicenseAndDanglingRoot(t *testing.T) {
	t.Setenv("DEBUG", "")
	t.Setenv("DEBUG_NOPT", "")
	t.Setenv("NOPT_DEBUG", "")
	dir := t.TempDir()
	scan := createProjectedRootFixture(t, dir)
	var out, errout bytes.Buffer
	status := runWithStages([]string{"--start", scan, "--json", "--no-color", "--relativeLicensePath"}, &out, &errout, newLicenseStages)
	if status != 0 || errout.String() != "" {
		t.Fatalf("status=%d stdout=%q stderr=%q", status, out.String(), errout.String())
	}
	assertProjectedLicenseJSON(t, out.String())

	link := filepath.Join(dir, "dangling")
	if err := os.Symlink(filepath.Join(dir, "missing"), link); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errout.Reset()
	status = runWithStages([]string{"--start", link, "--json", "--no-color"}, &out, &errout, newLicenseStages)
	if status != 0 || out.String() != "{}\n\n" || errout.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatalf("status=%d stdout=%q stderr=%q", status, out.String(), errout.String())
	}
}

func TestScanInstalledRelativeLicenseUsesProjectedRoot(t *testing.T) {
	dir := t.TempDir()
	scan := createProjectedRootFixture(t, dir)
	child := filepath.Join(scan, "node_modules", "p")
	for _, relative := range []bool{false, true} {
		options := jsvalue.NewObject()
		options.Set("start", jsvalue.NewValue(scan))
		options.Set("relativeLicensePath", jsvalue.NewValue(relative))
		stages := newLicenseStages()
		project := records.ProjectOptions{Classifier: stages.Classifier, Candidates: stages.Candidates}
		got, callback, err := scanInstalled(context.Background(), options, project, stages, nil)
		if err != nil || callback != nil {
			t.Fatalf("%v %v", err, callback)
		}
		want := filepath.Join(child, "LICENSE")
		if relative {
			want = "../scan/node_modules/p/LICENSE"
		}
		found := false
		for _, record := range got {
			if record.ID != "p@1.0.0" {
				continue
			}
			for _, field := range record.Fields {
				if field.Key == "licenseFile" {
					found = true
					if field.Value != want {
						t.Fatalf("relative=%v got %v want %s", relative, field.Value, want)
					}
				}
			}
		}
		if !found {
			t.Fatal("missing p licenseFile")
		}
	}
}

func (s *graphTestScheduler) Schedule(f func()) { s.calls.Add(1); f() }

type graphTestEngine struct {
	calls  atomic.Int32
	engine *spdx.Engine
}

func (s *graphTestEngine) Parse(v string) (*spdx.Expression, error) {
	s.calls.Add(1)
	return s.engine.Parse(v)
}
func (s *graphTestEngine) Correct(v string, upgrade bool) (string, bool, error) {
	return s.engine.Correct(v, upgrade)
}

type graphTestLogger struct{ messages [][]string }

func (l *graphTestLogger) Log(parts ...string) {
	l.messages = append(l.messages, append([]string(nil), parts...))
}

func TestResolveGraphUsesInvocationDependencies(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"client":"1.0.0","wrong":"^1.0.0"}}`,
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","license":"ISC","dependencies":{"wrong":"^3.0.0"}}`,
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0","license":"MIT"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	stages := newLicenseStages()
	scheduler := &graphTestScheduler{}
	engine := &graphTestEngine{engine: spdx.New(spdx.PinnedTables())}
	stages.Scheduler, stages.Engine = scheduler, engine
	logger := &graphTestLogger{}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	if _, err := resolveGraph(context.Background(), opts, stages, logger); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"unmet dependency", filepath.Join(dir, "node_modules/client") + " requires wrong@'^3.0.0' but will load\n" + filepath.Join(dir, "node_modules/wrong") + ",\nwhich is version 2.0.0"}}
	if scheduler.calls.Load() == 0 || engine.calls.Load() == 0 || !reflect.DeepEqual(logger.messages, want) {
		t.Fatalf("scheduler=%d engine=%d logs=%v", scheduler.calls.Load(), engine.calls.Load(), logger.messages)
	}
}

// TestF005TC002Controlled uses a synthetic fixture, not the historical tree.
func TestF005TC002Controlled(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 70; i++ {
		name, version := fmt.Sprintf("pkg%02d", i), "1.0.0"
		if i == 0 {
			name, version = "abbrev", "1.0.9"
		}
		p := filepath.Join(dir, "node_modules", name, "package.json")
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(fmt.Sprintf(`{"name":%q,"version":%q,"license":"ISC"}`, name, version)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	stages := newLicenseStages()
	got, callbackErr, fatalErr := scanInstalled(context.Background(), opts, records.ProjectOptions{Classifier: stages.Classifier, Candidates: stages.Candidates}, stages, nil)
	if fatalErr != nil || callbackErr != nil || len(got) <= 70 {
		t.Fatalf("len=%d callback=%v fatal=%v", len(got), callbackErr, fatalErr)
	}
	found := false
	for _, record := range got {
		if record.ID == "abbrev@1.0.9" {
			for _, field := range record.Fields {
				if field.Key == "licenses" && field.Value == "ISC" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatal("abbrev@1.0.9 ISC not found")
	}
}

func TestF005TC003Controlled(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	opts.Set("development", jsvalue.NewValue(true))
	stages := newLicenseStages()
	_, callbackErr, fatalErr := scanInstalled(context.Background(), opts, records.ProjectOptions{Development: true, Classifier: stages.Classifier, Candidates: stages.Candidates}, stages, nil)
	if callbackErr != nil || fatalErr != nil {
		t.Fatalf("callback=%v fatal=%v", callbackErr, fatalErr)
	}
}

func TestF005TC004Controlled(t *testing.T) {
	t.Chdir(t.TempDir())
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(`C:\`))
	stages := newLicenseStages()
	_, callbackErr, fatalErr := scanInstalled(context.Background(), opts, records.ProjectOptions{Classifier: stages.Classifier, Candidates: stages.Candidates}, stages, nil)
	if fatalErr != nil || callbackErr == nil || callbackErr.Error() != "No packages found in this path.." {
		t.Fatalf("callback=%v fatal=%v", callbackErr, fatalErr)
	}
}

func TestF005TC005Controlled(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	opts.Set("production", jsvalue.NewValue(true))
	stages := newLicenseStages()
	got, callbackErr, fatalErr := scanInstalled(context.Background(), opts, records.ProjectOptions{Production: true, Classifier: stages.Classifier, Candidates: stages.Candidates}, stages, nil)
	if callbackErr != nil || fatalErr != nil || len(got) == 0 {
		t.Fatalf("records=%v callback=%v fatal=%v", got, callbackErr, fatalErr)
	}
	onlyStarsFound := true
	for _, record := range got {
		var license string
		for _, field := range record.Fields {
			if field.Key == "licenses" {
				license, _ = field.Value.(string)
			}
		}
		if license == "" || (!strings.Contains(license, "UNKNOWN") && !strings.Contains(license, "*")) {
			onlyStarsFound = false
		}
	}
	if onlyStarsFound {
		t.Fatal("onlyStarsFound unexpectedly true")
	}
}

func TestResolveGraphBoundary(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","dependencies":{"alias":"1.0.0","broken":"1.0.0","wrong":"^1.0.0"}}`,
		"node_modules/broken/package.json": "{\n",
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0"}`,
	}
	for p, body := range files {
		p = filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "node_modules", "alias")); err != nil {
		t.Fatal(err)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	result, err := resolveGraph(context.Background(), opts, newLicenseStages())
	if err != nil {
		t.Fatal(err)
	}
	root := result.Root
	if root.Children["app"] != root || root.Unmet["broken"] != "1.0.0" || !root.Children["wrong"].Invalid {
		t.Fatal("incorrect graph")
	}
	opts.Set("start", jsvalue.NewValue(42))
	if _, err = resolveGraph(context.Background(), opts, newLicenseStages()); err == nil {
		t.Fatal("expected type error")
	}
}

func TestRunWithStagesScanAndNull(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("null\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEBUG", "license-checker:log")
	t.Setenv("DEBUG_HIDE_DATE", "1")
	t.Setenv("DEBUG_COLORS", "0")
	var out, errout bytes.Buffer
	code := runWithStages([]string{"--start", dir, "--json", "--no-color"}, &out, &errout, newLicenseStages)
	if code != 1 || out.String() != "license-checker:log scanning "+dir+"\n" || errout.String() != "TypeError: Cannot read properties of null (reading 'bundledDependencies')\n" {
		t.Fatalf("%d %q %q", code, out.String(), errout.String())
	}
}

func TestRunWithStagesUsesNormalizedGraph(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"tool","version":"v1.2.3+pkg","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEBUG", "license-checker:log")
	t.Setenv("DEBUG_HIDE_DATE", "1")
	t.Setenv("DEBUG_COLORS", "0")
	var out, errout bytes.Buffer
	status := runWithStages([]string{"--start", dir, "--json", "--no-color"}, &out, &errout, newLicenseStages)
	if status != 0 || errout.Len() != 0 || !strings.HasPrefix(out.String(), "license-checker:log scanning "+dir+"\n") || !strings.Contains(out.String(), `"tool@1.2.3"`) {
		t.Fatalf("%d %q %q", status, out.String(), errout.String())
	}
}

func TestRunWithStagesLogsBeforeFormatAndFactory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"app","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	format := filepath.Join(dir, "format.json")
	if err := os.WriteFile(format, []byte(`{"audit":"unset"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEBUG", "license-checker:log")
	t.Setenv("DEBUG_HIDE_DATE", "1")
	t.Setenv("DEBUG_COLORS", "0")
	var out, errout bytes.Buffer
	factory := func() licenseStages {
		if got, want := out.String(), "license-checker:log scanning "+dir+"\n"; got != want {
			t.Errorf("before factory: %q, want %q", got, want)
		}
		return newLicenseStages()
	}
	code := runWithStages([]string{"--start", dir, "--json", "--no-color", "--customPath", format}, &out, &errout, factory)
	if code != 0 || errout.Len() != 0 || !strings.Contains(out.String(), `"audit": "unset"`) {
		t.Fatalf("%d %q %q", code, out.String(), errout.String())
	}
}

func TestRunWithStagesRealisticReadmeDescription(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "scan")
	createRealisticFixture(t, dir)
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	result, err := resolveGraph(context.Background(), opts, newLicenseStages())
	if err != nil {
		t.Fatal(err)
	}
	kappa := result.Root.Children["kappa"]
	if kappa == nil || kappa.Manifest.Fields["description"] != "Apache License" {
		t.Fatalf("kappa=%+v", kappa)
	}
	t.Setenv("DEBUG", "license-checker:log")
	t.Setenv("DEBUG_HIDE_DATE", "1")
	t.Setenv("DEBUG_COLORS", "0")
	var out, errout bytes.Buffer
	factory := func() licenseStages {
		if out.String() != "license-checker:log scanning "+dir+"\n" {
			t.Errorf("pre-factory stdout %q", out.String())
		}
		return newLicenseStages()
	}
	code := runWithStages([]string{"--start", dir, "--json", "--no-color", "--customPath", filepath.Join(dir, "format.json")}, &out, &errout, factory)
	if code != 0 || errout.Len() != 0 || !strings.HasPrefix(out.String(), "license-checker:log scanning "+dir+"\n") {
		t.Fatalf("%d %q %q", code, out.String(), errout.String())
	}
}

func TestRunWithStagesInheritedMismatchLog(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"package.json":                     `{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alias":"1.0.0","broken":"1.0.0","client":"1.0.0","wire":"1.0.0","wrong":"^1.0.0"}}`,
		"node_modules/broken/package.json": "{\n",
		"node_modules/client/package.json": `{"name":"client","version":"1.0.0","license":"ISC","dependencies":{"wrong":"^3.0.0"},"peerDependencies":{"absent":"^1.0.0"}}`,
		"node_modules/wire/package.json":   `{"name":"renamed","version":"1.0.0","license":"MIT"}`,
		"node_modules/wrong/package.json":  `{"name":"wrong","version":"2.0.0","license":"MIT"}`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "node_modules", "alias")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEBUG", "license-checker:log")
	t.Setenv("DEBUG_HIDE_DATE", "1")
	t.Setenv("DEBUG_COLORS", "0")
	var out, errout bytes.Buffer
	status := runWithStages([]string{"--start", dir, "--json", "--no-color"}, &out, &errout, newLicenseStages)
	want := "license-checker:log scanning " + dir + "\nlicense-checker:log unmet dependency " + filepath.Join(dir, "node_modules/client") + " requires wrong@'^3.0.0' but will load\n" + filepath.Join(dir, "node_modules/wrong") + ",\nwhich is version 2.0.0\n"
	if status != 0 || errout.Len() != 0 || !strings.HasPrefix(out.String(), want) || strings.Count(out.String(), "license-checker:log") != 2 {
		t.Fatalf("%d %q %q", status, out.String(), errout.String())
	}
	t.Setenv("DEBUG", "")
	out.Reset()
	errout.Reset()
	status = runWithStages([]string{"--start", dir, "--json", "--no-color"}, &out, &errout, newLicenseStages)
	if status != 0 || errout.Len() != 0 || strings.Contains(out.String(), "license-checker:log") {
		t.Fatalf("disabled: %d %q %q", status, out.String(), errout.String())
	}
}
func TestSelectRecordsWiring(t *testing.T) {
	opts := jsvalue.NewObject()
	opts.Set("onlyunknown", jsvalue.NewValue(true))
	table := &records.Table{Records: []records.Record{{ID: "a", Fields: []records.Field{{Key: "licenses", Value: "MIT"}}}, {ID: "b", Fields: []records.Field{{Key: "licenses", Value: "ISC*"}}}}}
	out, err := selectRecords(table, nil, opts, newLicenseStages())
	if err != nil || len(out.Table.Records) != 1 || out.Table.Records[0].ID != "b" {
		t.Fatal(out, err)
	}
	opts.Set("exclude", jsvalue.NewValue(","))
	_, err = selectRecords(table, nil, opts, newLicenseStages())
	if err == nil || !strings.Contains(err.Error(), "map") {
		t.Fatal(err)
	}
	out, err = selectRecords(records.NewTable(), nil, jsvalue.NewObject(), newLicenseStages())
	if err != nil || out.CallbackErr == nil {
		t.Fatal(out, err)
	}
}
func TestSelectionFatalDiagnostics(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"a","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ exclude, want string }{{"MIT, ,BSD", "Error: Invalid argument. Expected non-empty string.\n"}, {",", "TypeError: Cannot read properties of null (reading 'map')\n"}} {
		var out, errout bytes.Buffer
		code := run([]string{"--start", dir, "--json", "--no-color", "--exclude", c.exclude}, &out, &errout)
		if code != 1 || out.String() != "" || errout.String() != c.want {
			t.Fatalf("%q: %d %q %q", c.exclude, code, out.String(), errout.String())
		}
	}
}

type warningGraphFS struct {
	result npmgraph.Result
	fatal  error
}

func (f warningGraphFS) ResolveGraph(context.Context, string) (*npmgraph.Node, error) {
	return nil, errors.New("legacy callback")
}
func (f warningGraphFS) ResolveGraphCompletion(context.Context, string) (npmgraph.Result, error) {
	return f.result, f.fatal
}
func TestScanInstalledCallbackLane(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"a","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	stages := newLicenseStages()
	graph, err := resolveGraph(context.Background(), opts, stages)
	if err != nil {
		t.Fatal(err)
	}
	warning := errors.New("resolver warning")
	stages.GraphFS = warningGraphFS{result: npmgraph.Result{Root: graph.Root, CallbackErr: warning}}
	rs, callback, fatal := scanInstalled(context.Background(), opts, records.ProjectOptions{}, stages, nil)
	if fatal != nil || callback != warning || len(rs) != 1 || rs[0].ID != "a@1.0.0" {
		t.Fatal(rs, callback, fatal)
	}
	opts.Set("onlyunknown", jsvalue.NewValue(true))
	rs, callback, fatal = scanInstalled(context.Background(), opts, records.ProjectOptions{}, stages, nil)
	if fatal != nil || callback == nil || callback.Error() != "No packages found in this path.." || len(rs) != 0 {
		t.Fatal(rs, callback, fatal)
	}
	opts.Set("exclude", jsvalue.NewValue(","))
	rs, callback, fatal = scanInstalled(context.Background(), opts, records.ProjectOptions{}, stages, nil)
	if fatal == nil || callback != nil || rs != nil {
		t.Fatal(rs, callback, fatal)
	}
}

func TestF008CallbackErrorDebug(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"a","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	opts.Set("json", jsvalue.NewValue(true))
	stages := newLicenseStages()
	graph, err := resolveGraph(context.Background(), opts, stages)
	if err != nil {
		t.Fatal(err)
	}
	broken := errors.New("broken")
	factory := func() licenseStages {
		s := newLicenseStages()
		s.GraphFS = warningGraphFS{result: npmgraph.Result{Root: graph.Root, CallbackErr: broken}}
		return s
	}
	t.Setenv("DEBUG_HIDE_DATE", "1")
	t.Setenv("DEBUG_COLORS", "0")
	for _, debug := range []string{"license-checker:error", "license-checker:log"} {
		t.Run(debug, func(t *testing.T) {
			t.Setenv("DEBUG", debug)
			var out, stderr bytes.Buffer
			code := runNormalWithStages(opts, &out, &stderr, factory)
			want := "Found error\nError: broken\n"
			if debug == "license-checker:error" {
				want = "license-checker:error Error: broken\n" + want
			}
			if code != 0 || stderr.String() != want || !strings.Contains(out.String(), `"licenses": "MIT"`) || strings.Contains(out.String(), "broken") {
				t.Fatal(code, out.String(), stderr.String())
			}
		})
	}
	t.Setenv("DEBUG", "license-checker:error")
	opts.Set("failOn", jsvalue.NewValue("MIT"))
	var out, stderr bytes.Buffer
	code := runNormalWithStages(opts, &out, &stderr, factory)
	if code != 1 || out.String() != "" || stderr.String() != "Found license defined by the --failOn flag: \"MIT\". Exiting.\n" {
		t.Fatal(code, out.String(), stderr.String())
	}
	opts.Set("failOn", jsvalue.Undefined)
	out.Reset()
	stderr.Reset()
	fatalFactory := func() licenseStages {
		s := newLicenseStages()
		s.GraphFS = warningGraphFS{fatal: errors.New("fatal")}
		return s
	}
	code = runNormalWithStages(opts, &out, &stderr, fatalFactory)
	if code != 1 || out.String() != "" || strings.Contains(stderr.String(), "license-checker:error") || strings.Contains(stderr.String(), "Found error") {
		t.Fatal(code, out.String(), stderr.String())
	}
}

func TestNormalOrderedDebugEnvironment(t *testing.T) {
	if dir := os.Getenv("F009_DEBUG_FIXTURE"); dir != "" {
		opts := jsvalue.NewObject()
		opts.Set("start", jsvalue.NewValue(filepath.Join(dir, "missing")))
		opts.Set("json", jsvalue.NewValue(true))
		os.Exit(runNormalWithStages(opts, os.Stdout, os.Stderr, newLicenseStages))
	}
	dir := t.TempDir()
	for _, tc := range []struct {
		name    string
		entries []string
		debug   string
	}{
		{"false-last", []string{"DEBUG_COLORS=true", "debug_colors=false"}, "license-checker:error Error: No packages found in this path..\n"},
		{"true-last", []string{"debug_colors=false", "DEBUG_COLORS=true"}, "  \x1b[34;1mlicense-checker:error \x1b[0mError: No packages found in this path.. \x1b[34m+0ms\x1b[0m\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestNormalOrderedDebugEnvironment$")
			cmd.Env = append([]string{"F009_DEBUG_FIXTURE=" + dir, "DEBUG=license-checker:error", "DEBUG_HIDE_DATE=1"}, tc.entries...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			wantErr := tc.debug + "Found error\nError: No packages found in this path..\n"
			if err != nil || stdout.String() != "{}\n\n" || stderr.String() != wantErr {
				t.Fatalf("err %v stdout %q stderr %q want %q", err, stdout.String(), stderr.String(), wantErr)
			}
		})
	}
}
