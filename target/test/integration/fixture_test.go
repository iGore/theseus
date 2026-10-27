package integration

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// These are input-integrity tests, NOT implementation/parity tests. Consumers
// must still run each producing stage and compare its output to these bytes.
type fixtureFile struct {
	Path   string `json:"path"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type fixtureCase struct {
	ID                    string                 `json:"id"`
	ExpectedStatus        int                    `json:"expectedStatus"`
	Files                 map[string]fixtureFile `json:"files"`
	Substitutions         map[string]string      `json:"substitutions"`
	InputRecords          string                 `json:"inputRecords"`
	Options               string                 `json:"options"`
	NormalizedNode        string                 `json:"normalizedNode"`
	TreeManifest          string                 `json:"treeManifest"`
	Assertions            string                 `json:"assertions"`
	CustomFormat          string                 `json:"customFormat"`
	SelectionInputRecords string                 `json:"selectionInputRecords"`
	InstalledTree         string                 `json:"installedTree"`
}

type fixtureManifest struct {
	SchemaVersion                int           `json:"schemaVersion"`
	SourceCommit                 string        `json:"sourceCommit"`
	Profile                      string        `json:"profile"`
	Provenance                   string        `json:"provenance"`
	SourceExecuted               bool          `json:"sourceExecuted"`
	TargetUsedToGenerateExpected bool          `json:"targetUsedToGenerateExpected"`
	CaseCount                    int           `json:"caseCount"`
	Cases                        []fixtureCase `json:"cases"`
}

// fixtureRoot is independent of process cwd. Never read legacy target outputs.
func fixtureRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate fixture test source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../../../specs/fixtures/source-derived"))
}

func fixturePath(t *testing.T, root, name string) string {
	t.Helper()
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		t.Fatalf("fixture path escapes root: %q", name)
	}
	return filepath.Join(root, clean)
}

func readFixture(t *testing.T, root, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(fixturePath(t, root, name))
	if err != nil {
		t.Fatalf("read immutable fixture %q: %v", name, err)
	}
	return b
}

func readFixtureJSON(t *testing.T, root, name string, out any) {
	t.Helper()
	if err := json.Unmarshal(readFixture(t, root, name), out); err != nil {
		t.Fatalf("decode immutable fixture %q: %v", name, err)
	}
}

func loadFixtureManifest(t *testing.T) (string, fixtureManifest) {
	t.Helper()
	root := fixtureRoot(t)
	var m fixtureManifest
	readFixtureJSON(t, root, "manifest.json", &m)
	if m.SchemaVersion != 1 || m.Profile != "static-compat-v1" || m.SourceCommit != "de6e9a42513aa38a58efc6b202ee5281ed61f486" || m.SourceExecuted || m.TargetUsedToGenerateExpected || !strings.Contains(m.Provenance, "NOT executed/authenticated") {
		t.Fatalf("unexpected fixture baseline/provenance: %+v", m)
	}
	return root, m
}

// verifiedFixture checks the original tokenized bytes BEFORE substitution.
func verifiedFixture(t *testing.T, root string, f fixtureFile) []byte {
	t.Helper()
	b := readFixture(t, root, f.Path)
	if len(b) != f.Bytes {
		t.Fatalf("%s: length %d, want %d", f.Path, len(b), f.Bytes)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != f.SHA256 {
		t.Fatalf("%s: SHA256 %s, want %s", f.Path, got, f.SHA256)
	}
	return b
}

// substituteFixture returns a copy; only the three documented symbolic path
// parameters are supported. No trim/order/newline/ANSI normalization occurs.
func substituteFixture(t *testing.T, original []byte, paths map[string]string) []byte {
	t.Helper()
	keys := make([]string, 0, len(paths))
	for key := range paths {
		switch key {
		case "<ROOT>", "<CASE>", "<DEST>":
		default:
			t.Fatalf("undocumented fixture substitution %q", key)
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, 2*len(keys))
	for _, key := range keys {
		pairs = append(pairs, key, paths[key])
	}
	// A single replacer avoids recursively rewriting tokens inside supplied paths.
	return []byte(strings.NewReplacer(pairs...).Replace(string(original)))
}

func TestImmutableModeFixtureIntegrity(t *testing.T) {
	root, m := loadFixtureManifest(t)
	if m.CaseCount != 37 || len(m.Cases) != 37 {
		t.Fatalf("case count %d/%d, want 37", m.CaseCount, len(m.Cases))
	}
	modes := []string{"tree", "json", "csv", "markdown", "summary"}
	wantCounts := map[string]int{"tree": 33, "json": 37, "csv": 37, "markdown": 37, "summary": 35}
	wantStructural := map[string]bool{
		"M-missing-fields/tree": true, "M-array/tree": true,
		"M-quotes-newlines/tree": true, "M-quotes-newlines/summary": true,
		"M-sanitized-text/tree": true, "M-sanitized-text/summary": true,
	}
	counts := make(map[string]int)
	seenCases := make(map[string]bool)
	seenFiles := make(map[string]bool)
	total, structural := 0, 0
	for _, c := range m.Cases {
		if seenCases[c.ID] {
			t.Fatalf("duplicate case %s", c.ID)
		}
		seenCases[c.ID] = true
		t.Run(c.ID, func(t *testing.T) {
			for _, name := range []string{c.InputRecords, c.Options, c.NormalizedNode, c.TreeManifest, c.Assertions, c.CustomFormat, c.SelectionInputRecords} {
				if name != "" {
					var value any
					readFixtureJSON(t, root, name, &value)
				}
			}
			if c.InstalledTree != "" {
				if info, err := os.Stat(fixturePath(t, root, c.InstalledTree)); err != nil || !info.IsDir() {
					t.Fatalf("installed tree %s unavailable: %v", c.InstalledTree, err)
				}
			}
			for token := range c.Substitutions {
				if token != "<ROOT>" && token != "<CASE>" && token != "<DEST>" {
					t.Errorf("undocumented token %s", token)
				}
			}
			if c.ExpectedStatus != 0 {
				t.Errorf("mode case status %d, want 0", c.ExpectedStatus)
			}
			for _, mode := range modes {
				_, exists := c.Files[mode+".report"]
				cell := c.ID + "/" + mode
				if !exists {
					if !wantStructural[cell] {
						t.Errorf("undeclared missing cell %s", cell)
					}
					structural++
					for _, suffix := range []string{"stdout", "stderr"} {
						if _, ok := c.Files[mode+"."+suffix]; ok {
							t.Errorf("partial missing cell %s", cell)
						}
					}
					continue
				}
				if wantStructural[cell] {
					t.Errorf("structural cell unexpectedly gained golden %s", cell)
				}
				counts[mode]++
				var outputs [3][]byte
				for i, suffix := range []string{"report", "stdout", "stderr"} {
					f, ok := c.Files[mode+"."+suffix]
					if !ok {
						t.Fatalf("missing %s.%s", mode, suffix)
					}
					if seenFiles[f.Path] {
						t.Fatalf("reused byte file %s", f.Path)
					}
					seenFiles[f.Path] = true
					outputs[i] = verifiedFixture(t, root, f)
					total++
				}
				if !bytes.Equal(outputs[1], append(append([]byte(nil), outputs[0]...), '\n')) {
					t.Errorf("%s stdout is not report + one LF", cell)
				}
				if len(outputs[2]) != 0 {
					t.Errorf("%s mode stderr not empty", cell)
				}
			}
		})
	}
	for mode, want := range wantCounts {
		if counts[mode] != want {
			t.Errorf("%s cells %d, want %d", mode, counts[mode], want)
		}
	}
	if total != 537 || structural != 6 {
		t.Errorf("byte files/structural cells %d/%d, want 537/6", total, structural)
	}
	if len(seenFiles) != 537 {
		t.Errorf("unique byte files %d, want 537", len(seenFiles))
	}
}

func TestIndependentFixtureDiscovery(t *testing.T) {
	root := fixtureRoot(t)
	var coverage struct {
		Flags map[string]struct {
			Conformance string `json:"conformance"`
		} `json:"flags"`
	}
	readFixtureJSON(t, root, "coverage.json", &coverage)
	if len(coverage.Flags) != 25 {
		t.Fatalf("flags %d, want 25", len(coverage.Flags))
	}
	for name, flag := range coverage.Flags {
		if flag.Conformance != "compatible" {
			t.Errorf("%s conformance %q", name, flag.Conformance)
		}
	}
	for _, name := range []string{"parser/manifest.json", "color/manifest.json", "exports/manifest.json"} {
		var value any
		readFixtureJSON(t, root, name, &value)
	}
	names, err := filepath.Glob(filepath.Join(root, "diagnostics/*/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 6 {
		t.Fatalf("diagnostic manifests %d, want 6", len(names))
	}
	for _, name := range names {
		t.Run(filepath.Base(filepath.Dir(name)), func(t *testing.T) {
			var d struct {
				ID             string `json:"id"`
				Stdout         string `json:"stdout"`
				Stderr         string `json:"stderr"`
				ExpectedStatus int    `json:"expectedStatus"`
			}
			rel, err := filepath.Rel(root, name)
			if err != nil {
				t.Fatal(err)
			}
			readFixtureJSON(t, root, rel, &d)
			if d.ID != filepath.Base(filepath.Dir(name)) {
				t.Errorf("diagnostic ID mismatch")
			}
			if d.ExpectedStatus != 0 && d.ExpectedStatus != 1 {
				t.Errorf("unexpected status %d", d.ExpectedStatus)
			}
			for _, stream := range []string{d.Stdout, d.Stderr} {
				if stream == "" {
					t.Fatal("missing stream path")
				}
				readFixture(t, filepath.Dir(name), stream)
			}
		})
	}
	b := readFixture(t, root, "exports/input/LICENSE.bin")
	if len(b) != 10 || !bytes.Contains(b, []byte{0}) || !bytes.Contains(b, []byte{255}) {
		t.Fatalf("binary fixture lost 10-byte/NUL/invalid UTF8 contract: %x", b)
	}
}

func TestSubstitutionPreservesBytes(t *testing.T) {
	in := []byte("<ROOT>\r\n<CASE>\x00<DEST>\xff\n\n")
	got := substituteFixture(t, in, map[string]string{"<ROOT>": "/root", "<CASE>": "/case", "<DEST>": "/dest"})
	want := []byte("/root\r\n/case\x00/dest\xff\n\n")
	if !bytes.Equal(got, want) {
		t.Fatalf("substitution %q, want %q", got, want)
	}
	if !bytes.Equal(in, []byte("<ROOT>\r\n<CASE>\x00<DEST>\xff\n\n")) {
		t.Fatal("mutated source bytes")
	}
	if got := string(substituteFixture(t, []byte("<ROOT>"), map[string]string{"<ROOT>": "<CASE>", "<CASE>": "/case"})); got != "<CASE>" {
		t.Fatalf("recursive substitution: %q", got)
	}
}
