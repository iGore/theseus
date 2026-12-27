package records

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/spdx"
)

func TestOSEvidenceReadDirOperation(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	fs := OSEvidenceFS{}
	names, err := fs.ReadDir(dir)
	if err != nil || len(names) != 1 || names[0] != "LICENSE" {
		t.Fatal(names, err)
	}
	t.Run("mode-000", func(t *testing.T) {
		if err := os.Chmod(dir, 0000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0700) })
		f, err := os.Open(dir)
		if err == nil {
			_ = f.Close()
			t.Skip("effective privileges bypass mode 000")
		}
		if !errors.Is(err, syscall.EACCES) {
			t.Fatalf("precondition: %v", err)
		}
		names, err := fs.ReadDir(dir)
		var pe *os.PathError
		if len(names) != 0 || !errors.Is(err, syscall.EACCES) || !errors.As(err, &pe) || pe.Op != "scandir" || pe.Path != dir {
			t.Fatalf("%v %v", names, err)
		}
	})
}

type failStatFS struct{ OSEvidenceFS }

type deniedReadFS struct{ info os.FileInfo }

func (f deniedReadFS) Exists(string) bool                { return true }
func (f deniedReadFS) ReadDir(string) ([]string, error)  { return []string{"LICENSE"}, nil }
func (f deniedReadFS) Lstat(string) (os.FileInfo, error) { return f.info, nil }
func (f deniedReadFS) ReadFile(path string) ([]byte, error) {
	return nil, &os.PathError{Op: "open", Path: path, Err: syscall.EACCES}
}

func TestApplyLicenseCandidateReadDenied(t *testing.T) {
	path := filepath.Join(t.TempDir(), "regular")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRecord("p@1", jsvalue.NewValue(false))
	n := &npmgraph.Node{Path: "/p"}
	err = ApplyLicenseCandidate(&r, n, "LICENSE", 0, Options{Classifier: license.NewClassifier(spdx.New(spdx.PinnedTables()))}, deniedReadFS{info})
	var pe *os.PathError
	if !errors.As(err, &pe) || !errors.Is(err, syscall.EACCES) || pe.Op != "open" || pe.Path != "/p/LICENSE" {
		t.Fatal(err)
	}
	if len(r.Fields) != 1 || r.Fields[0].Value != "UNKNOWN" {
		t.Fatal(r.Fields)
	}
}

func (failStatFS) Lstat(string) (os.FileInfo, error) { return nil, syscall.EACCES }

func TestApplyLicenseFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "LICENSE"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "COPYING"), []byte("The ISC License\n"), 0600); err != nil {
		t.Fatal(err)
	}
	n := &npmgraph.Node{Path: dir}
	opts := Options{Classifier: license.NewClassifier(spdx.New(spdx.PinnedTables()))}
	r := NewRecord("p", jsvalue.NewValue(false))
	if err := ApplyLicenseFiles(&r, n, []string{"LICENSE", "COPYING"}, opts, OSEvidenceFS{}, license.NewCandidates()); err != nil || len(r.Fields) != 1 || r.Fields[0].Value != "ISC*" {
		t.Fatal(r, err)
	}
	if err := ApplyLicenseFiles(&r, n, []string{"LICENSE"}, opts, failStatFS{}, license.NewCandidates()); !errors.Is(err, syscall.EACCES) {
		t.Fatal(err)
	}
}

func TestApplyLicenseCandidate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "LICENSE")
	if err := os.WriteFile(path, []byte("Permission is hereby granted, free of charge, to any\n"), 0600); err != nil {
		t.Fatal(err)
	}
	n := &npmgraph.Node{Path: dir}
	opts := Options{Classifier: license.NewClassifier(spdx.New(spdx.PinnedTables()))}
	for _, tt := range []struct{ initial, want string }{{"Custom: x", "MIT*"}, {"MIT", "MIT"}} {
		r := Record{Fields: []Field{{"licenses", tt.initial}}}
		if err := ApplyLicenseCandidate(&r, n, "LICENSE", 0, opts, OSEvidenceFS{}); err != nil {
			t.Fatal(err)
		}
		if r.Fields[0].Value != tt.want || r.Fields[1].Value != path {
			t.Fatal(r.Fields)
		}
	}
	if err := os.Symlink(path, filepath.Join(dir, "LINK")); err != nil {
		t.Fatal(err)
	}
	r := NewRecord("p", jsvalue.NewValue(false))
	if err := ApplyLicenseCandidate(&r, n, "LINK", 0, opts, OSEvidenceFS{}); err != nil || len(r.Fields) != 1 {
		t.Fatal(r, err)
	}
}

func TestFormatCopyright(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"Copyright A\n\nCopyright B\n\nCopyright B", "Copyright A*"},
		{"Xopyright A", "Xopyright A"},
		{"Copyright (c) Alpha\n\nCopyright (c) Other\n", "Copyright (c) Alpha*"},
		{"no copyright\n", ""}, {"Copyright A\n\nCopyright A", "Copyright A"},
		{"Copyright notice X", ""},
	} {
		if got := FormatCopyright(tt.in); got != tt.want {
			t.Fatalf("%q != %q", got, tt.want)
		}
	}
}

func TestFormatLicenseText(t *testing.T) {
	if got := FormatLicenseText(" A\r\n\"B\"\rC ", false); got != "A\r\n\"B\"\rC" {
		t.Fatal(got)
	}
	if got := FormatLicenseText(" A\r\n\"B\"\rC ", true); got != "A 'B' C" {
		t.Fatal(got)
	}
	input := "Copyright (c) Alpha\n\nLicense \"body\"\n"
	if got := FormatLicenseText(input, false); got != "Copyright (c) Alpha\n\nLicense \"body\"" {
		t.Fatal(got)
	}
	if got := FormatLicenseText(input, true); got != "Copyright (c) Alpha  License 'body'" {
		t.Fatal(got)
	}
}

func TestRelativeEvidence(t *testing.T) {
	if got := RelativeEvidence("/scan/node_modules/a/LICENSE", "/scan"); got != "node_modules/a/LICENSE" {
		t.Fatal(got)
	}
	if got := RelativeEvidence("/p/LICENSE", ""); got != "/p/LICENSE" {
		t.Fatal(got)
	}
	if got := RelativeEvidence("/scan/node_modules/alpha/LICENSE", "/scan"); got != "node_modules/alpha/LICENSE" {
		t.Fatal(got)
	}
	if got := RelativeEvidence("/scan/node_modules/alpha/LICENSE", ""); got != "/scan/node_modules/alpha/LICENSE" {
		t.Fatal(got)
	}
}

func TestEvidence(t *testing.T) {
	theta := t.TempDir()
	if err := os.Mkdir(filepath.Join(theta, "LICENSE"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(theta, "COPYING"), []byte("The ISC License\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got := Evidence(theta)
	if got.License != "ISC*" || got.LicenseFile != "" {
		t.Fatalf("%+v", got)
	}
	local := t.TempDir()
	if err := os.WriteFile(filepath.Join(local, "LICENSE"), []byte("Permission is hereby granted, free of charge, to any\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got = Evidence(local)
	if got.License != "MIT*" || got.LicenseFile != filepath.Join(local, "LICENSE") {
		t.Fatalf("%+v", got)
	}
}
