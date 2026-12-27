package npmgraph

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMatchNpmPattern(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"README.*", "README.md", true},
		{"README.*", "LICENSE", false},
		{"**/*.[0-9]", "x.1", true},
		{"**/*.[0-9]", "a/x.1", true},
		{"*", ".hidden", false},
		{"{README,README.*}", "README.md", true},
		{"@(a|b)", "c", false},
		{"!*.js", "foo.js", false},
		{"!*.js", "foo.txt", true},
	} {
		if got := matchNpmPattern(tc.pattern, tc.name); got != tc.want {
			t.Errorf("%s %s: %v", tc.pattern, tc.name, got)
		}
	}
}

func TestParseNpmPatternSegment(t *testing.T) {
	for _, tc := range []struct {
		pattern, value string
		want           bool
	}{
		{"*.[0-9]", "man.1", true}, {"*.[0-9]", "man.x", false},
		{"@(a|b)", "a", true}, {"@(a|b)", "b", true}, {"@(a|b)", "c", false},
		{"!(a|b)", "a", false}, {"!(a|b)", "c", true},
		{`a\*b`, "a*b", true}, {"[!a]", "b", true}, {"[!a]", "a", false},
		{"*", ".hidden", false}, {".*", ".hidden", true},
		{"[z-a]", "[z-a]", true}, {"[abc", "[abc", true},
		{"?(a|b)", "", false}, {"+(a|b)", "abba", true},
		{`a\!*`, "a!x", true}, {"@(a|b|!(c))", "c", false},
		{"@(a|b|!(c))", "x", true},
		{"?", "😀", false}, {"??", "😀", true},
		{"*.!(x).!(y|z)", "a.xyz.ok", true},
		{"*(a|b)", "abba", true}, {"?(a|b)", "a", true},
	} {
		p, err := parseNpmPatternSegment(tc.pattern, matchOptions{})
		if err != nil {
			t.Fatalf("%s: %v", tc.pattern, err)
		}
		if got := p.matches(tc.value); got != tc.want {
			t.Errorf("%s %q: %v regexp=%v", tc.pattern, tc.value, got, p.regexp)
		}
	}
	p, err := parseNpmPatternSegment("K", matchOptions{nocase: true})
	if err != nil {
		t.Fatal(err)
	}
	if p.matches("K") || !p.matches("k") {
		t.Fatal("non-Unicode JavaScript case folding mismatch")
	}
	p, err = parseNpmPatternSegment("é", matchOptions{nocase: true})
	if err != nil || !p.matches("É") {
		t.Fatalf("accent case folding: %v", err)
	}
	p, err = parseNpmPatternSegment("[ß-ÿ]", matchOptions{nocase: true})
	if err != nil || p.matches("Ā") {
		t.Fatalf("Unicode case-folded range: %v", err)
	}
	p, err = parseNpmPatternSegment("[aß-ÿ]", matchOptions{nocase: true})
	if err != nil || p.matches("Ā") || !p.matches("A") || !p.matches("Ÿ") {
		t.Fatalf("compound Unicode range: %v", err)
	}
	p, err = parseNpmPatternSegment("[A-ß]", matchOptions{nocase: true})
	if err != nil || p.matches("0") || p.matches("Ā") || !p.matches("é") {
		t.Fatalf("mixed Unicode range: %v", err)
	}
	p, err = parseNpmPatternSegment("*", matchOptions{})
	if err != nil || p.matches("\r") || p.matches("\u2028") || !p.matches("x\n") {
		t.Fatalf("line terminators: %v", err)
	}
	p, err = parseNpmPatternSegment("a", matchOptions{nocase: true})
	if err != nil || p.matches("a\n") {
		t.Fatalf("end anchor: %v", err)
	}
	p, err = parseNpmPatternSegment("*", matchOptions{dot: true})
	if err != nil || !p.matches(".hidden") || p.matches(".") || p.matches("..") {
		t.Fatalf("dot option: %v", err)
	}
	p, err = parseNpmPatternSegment("@(a|b)", matchOptions{noext: true})
	if err != nil || !p.matches("@(a|b)") || p.matches("a") {
		t.Fatalf("noext option: %v", err)
	}
}

func TestIndexedNegativeExtglobRegexTrace(t *testing.T) {
	p, err := parseNpmPatternSegment("*.!(x).!(y|z)", matchOptions{})
	if err != nil || !p.matches("a.xyz.yz") {
		t.Fatalf("traced regex: %v", err)
	}
}

func TestCompileNpmPattern(t *testing.T) {
	patterns, err := compileNpmPattern("{README,README.*}", matchOptions{})
	if err != nil || len(patterns) != 2 || len(patterns[0]) != 1 || len(patterns[1]) != 1 ||
		!patterns[0][0].matches("README") || !patterns[1][0].matches("README.md") {
		t.Fatalf("%v %v", patterns, err)
	}
	patterns, err = compileNpmPattern("**/*.[0-9]", matchOptions{})
	if err != nil || len(patterns) != 1 || len(patterns[0]) != 2 || !patterns[0][0].globstar ||
		!patterns[0][1].matches("x.1") {
		t.Fatalf("%v %v", patterns, err)
	}
	patterns, err = compileNpmPattern("{a,\nb}", matchOptions{})
	if err != nil || len(patterns) != 1 || !patterns[0][0].matches("{a,\nb}") {
		t.Fatalf("%v %v", patterns, err)
	}
	if _, err := compileNpmPattern(strings.Repeat("x", 65537), matchOptions{}); err == nil {
		t.Fatal("long pattern accepted")
	}
}

func TestMatchNpmSegments(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		path    []string
		want    bool
	}{
		{"**/*.[0-9]", []string{"a", "x.1"}, true},
		{"**/*.[0-9]", []string{".hidden", "x.1"}, false},
		{"*", []string{".hidden"}, false},
		{".*", []string{".hidden"}, true},
		{"a/*", []string{"a", "b", ""}, true},
		{"**", []string{}, false},
		{"a/**/b/**/c", []string{"a", "x", "b", "y", "c"}, true},
	} {
		patterns, err := compileNpmPattern(tc.pattern, matchOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got := matchNpmSegments(patterns[0], tc.path, matchOptions{}); got != tc.want {
			t.Errorf("%s %v=%v", tc.pattern, tc.path, got)
		}
	}
}

func TestMatchNpmPatternThrowsOnLongPattern(t *testing.T) {
	defer func() {
		err := recover()
		if err == nil || !strings.Contains(fmt.Sprint(err), "TypeError: pattern is too long") {
			t.Fatalf("panic=%v", err)
		}
	}()
	matchNpmPattern(strings.Repeat("x", 65537), "x")
}

func TestGlobManifestFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"README.md", "LICENSE"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := globManifestFiles(dir, "README.*")
	if err != nil || !reflect.DeepEqual(got, []string{"README.md"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobManifestBraceExpansion(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"README.md", "README", "other"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := globManifestFiles(dir, "{README,README.*}")
	if err != nil || !reflect.DeepEqual(got, []string{"README", "README.md"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobManifestInvalidCWD(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := globManifestFiles(file, "*.gyp"); err == nil {
		t.Fatal("expected invalid glob cwd error")
	}
	missing := filepath.Join(dir, "missing")
	got, err := globManifestFiles(missing, "*.gyp")
	if err != nil || len(got) != 0 {
		t.Fatalf("missing cwd: %v %v", got, err)
	}
}

func TestGlobManPageFollowsSymlinkOneLevel(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "manual.1"), []byte("page"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	got, err := globManifestFiles(dir, "**/*.[0-9]")
	if err != nil || !reflect.DeepEqual(got, []string{"linked/manual.1"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobFollowsSymlinkedCWD(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "manual.1"), []byte("page"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "man")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	got, err := globManifestFiles(link, "**/*.[0-9]")
	if err != nil || !reflect.DeepEqual(got, []string{"manual.1"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobLiteralDoesNotReadDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "server.js"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0111); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	got, err := globManifestFiles(dir, "server.js")
	if err != nil || !reflect.DeepEqual(got, []string{"server.js"}) {
		t.Fatalf("%v %v", got, err)
	}
}

func TestGlobIgnoresSymlinkLoop(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "loop")
	if err := os.Symlink("loop", link); err != nil {
		t.Fatal(err)
	}
	got, err := globManifestFiles(link, "**/*.[0-9]")
	if err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
}
