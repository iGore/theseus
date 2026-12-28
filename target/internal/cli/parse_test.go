package cli

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"theseus/license-checker/internal/console"
	j "theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/termstyle"
)

func TestParseRaw(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		key    string
		val    bool
		remain int
	}{{[]string{"--json=false", "--", "out"}, "json", false, 1}, {[]string{"--NO-json"}, "json", false, 0}, {[]string{"--no-JSON"}, "JSON", false, 0}, {[]string{"-vh"}, "version", true, 0}} {
		r := ParseRaw(Invocation{Argv: append([]string{"node", "app"}, tc.args...), Cwd: "/audit/desk"})
		v, ok := r.Data.Get(tc.key)
		if !ok || v.Kind != j.BooleanKind || v.Boolean != tc.val || len(r.Remain) != tc.remain {
			t.Fatal(tc, r)
		}
	}
	r := ParseRaw(Invocation{Argv: []string{"node", "app", "--foo", "--foo"}})
	v, _ := r.Data.Get("foo")
	if v.Kind != j.ArrayKind || len(v.Array) != 2 {
		t.Fatal(v)
	}
}
func TestRawArgvMetadata(t *testing.T) {
	r := ParseRaw(Invocation{Argv: []string{"node", "app", "--json=false", "--", "out"}})
	v, ok := r.Data.Get("argv")
	if !ok || v.Kind != j.ObjectKind {
		t.Fatal(v, ok)
	}
	want := []string{"remain", "cooked", "original"}
	keys := v.Object.Keys()
	for i, k := range want {
		if keys[i] != k {
			t.Fatal(keys)
		}
	}
	orig, _ := v.Object.Get("original")
	if len(orig.Array) != 3 || orig.Array[0].Text != "--json=false" {
		t.Fatal(orig)
	}
}
func TestParseHelpDebugTrace(t *testing.T) {
	var lines []string
	ParseRaw(Invocation{Argv: []string{"node", "license-checker", "--help"}, Env: map[string]string{"DEBUG_NOPT": "0"}, Debug: func(v ...j.Value) { lines = append(lines, console.Format(v...)) }})
	got := strings.Join(lines, "\n") + "\n"
	if got != helpDebugExpected {
		t.Fatalf("trace mismatch:\n%s", got)
	}
}

const helpDebugExpected = `{
  production: [Function: Boolean],
  development: [Function: Boolean],
  json: [Function: Boolean],
  csv: [Function: Boolean],
  csvComponentPrefix: [Function: String],
  markdown: [Function: Boolean],
  out: <ref *2> {
    resolve: [Function: resolve],
    normalize: [Function: normalize],
    isAbsolute: [Function: isAbsolute],
    join: [Function: join],
    relative: [Function: relative],
    toNamespacedPath: [Function: toNamespacedPath],
    dirname: [Function: dirname],
    basename: [Function: basename],
    extname: [Function: extname],
    format: [Function: bound _format],
    parse: [Function: parse],
    matchesGlob: [Function: matchesGlob],
    sep: '/',
    delimiter: ':',
    win32: <ref *1> {
      resolve: [Function: resolve],
      normalize: [Function: normalize],
      isAbsolute: [Function: isAbsolute],
      join: [Function: join],
      relative: [Function: relative],
      toNamespacedPath: [Function: toNamespacedPath],
      dirname: [Function: dirname],
      basename: [Function: basename],
      extname: [Function: extname],
      format: [Function: bound _format],
      parse: [Function: parse],
      matchesGlob: [Function: matchesGlob],
      sep: '\\',
      delimiter: ';',
      win32: [Circular *1],
      posix: [Circular *2],
      _makeLong: [Function: toNamespacedPath]
    },
    posix: [Circular *2],
    _makeLong: [Function: toNamespacedPath]
  },
  unknown: [Function: Boolean],
  onlyunknown: [Function: Boolean],
  version: [Function: Boolean],
  color: [Function: Boolean],
  start: [Function: String],
  help: [Function: Boolean],
  relativeLicensePath: [Function: Boolean],
  exclude: [Function: String],
  customPath: <ref *2> {
    resolve: [Function: resolve],
    normalize: [Function: normalize],
    isAbsolute: [Function: isAbsolute],
    join: [Function: join],
    relative: [Function: relative],
    toNamespacedPath: [Function: toNamespacedPath],
    dirname: [Function: dirname],
    basename: [Function: basename],
    extname: [Function: extname],
    format: [Function: bound _format],
    parse: [Function: parse],
    matchesGlob: [Function: matchesGlob],
    sep: '/',
    delimiter: ':',
    win32: <ref *1> {
      resolve: [Function: resolve],
      normalize: [Function: normalize],
      isAbsolute: [Function: isAbsolute],
      join: [Function: join],
      relative: [Function: relative],
      toNamespacedPath: [Function: toNamespacedPath],
      dirname: [Function: dirname],
      basename: [Function: basename],
      extname: [Function: extname],
      format: [Function: bound _format],
      parse: [Function: parse],
      matchesGlob: [Function: matchesGlob],
      sep: '\\',
      delimiter: ';',
      win32: [Circular *1],
      posix: [Circular *2],
      _makeLong: [Function: toNamespacedPath]
    },
    posix: [Circular *2],
    _makeLong: [Function: toNamespacedPath]
  },
  customFormat: {},
  files: <ref *2> {
    resolve: [Function: resolve],
    normalize: [Function: normalize],
    isAbsolute: [Function: isAbsolute],
    join: [Function: join],
    relative: [Function: relative],
    toNamespacedPath: [Function: toNamespacedPath],
    dirname: [Function: dirname],
    basename: [Function: basename],
    extname: [Function: extname],
    format: [Function: bound _format],
    parse: [Function: parse],
    matchesGlob: [Function: matchesGlob],
    sep: '/',
    delimiter: ':',
    win32: <ref *1> {
      resolve: [Function: resolve],
      normalize: [Function: normalize],
      isAbsolute: [Function: isAbsolute],
      join: [Function: join],
      relative: [Function: relative],
      toNamespacedPath: [Function: toNamespacedPath],
      dirname: [Function: dirname],
      basename: [Function: basename],
      extname: [Function: extname],
      format: [Function: bound _format],
      parse: [Function: parse],
      matchesGlob: [Function: matchesGlob],
      sep: '\\',
      delimiter: ';',
      win32: [Circular *1],
      posix: [Circular *2],
      _makeLong: [Function: toNamespacedPath]
    },
    posix: [Circular *2],
    _makeLong: [Function: toNamespacedPath]
  },
  summary: [Function: Boolean],
  failOn: [Function: String],
  onlyAllow: [Function: String],
  direct: [Function: Boolean],
  packages: [Function: String],
  excludePackages: [Function: String],
  excludePrivatePackages: [Function: Boolean]
} { v: [ '--version' ], h: [ '--help' ] } [ 'node', 'license-checker', '--help' ] 2
parse [ '--help' ] {} []
arg --help
arg="--help" shRes=null
val=[true]
types= [ [Function: Boolean] ]
prevalidated val { help: true } true [Function: Boolean]
test type "help" true "String"
test type "help" true "Boolean"
OK? true ("help" true "Boolean")
validated val { help: true } true [Function: Boolean]
k=help val=[true] true
`

func TestRealisticRawFixtureAndArgvString(t *testing.T) {
	args := []string{"node", "license-checker", "--start", "/audit/desk", "--no-color", "--json", "--relativeLicensePath", "--customPath", "/audit/layout.json"}
	r := ParseRaw(Invocation{Argv: args, Cwd: "/audit/desk"})
	want := []string{"start", "color", "json", "relativeLicensePath", "customPath", "argv"}
	if !reflect.DeepEqual(r.Data.Keys(), want) {
		t.Fatal(r.Data.Keys())
	}
	x, _ := r.Data.Get("customPath")
	if x.Text != "/audit/layout.json" {
		t.Fatal(x)
	}
	wantArgv := `"--start" "/audit/desk" "--no-color" "--json" "--relativeLicensePath" "--customPath" "/audit/layout.json"`
	if r.ArgvString() != wantArgv {
		t.Fatal(r.ArgvString())
	}
}
func TestShorthandDebugEvents(t *testing.T) {
	var lines []string
	r := ParseRaw(Invocation{Argv: []string{"node", "app", "-vh"}, Env: map[string]string{"NOPT_DEBUG": "yes"}, Debug: func(v ...j.Value) { lines = append(lines, console.Format(v...)) }})
	if _, ok := r.Data.Get("help"); !ok {
		t.Fatal(r)
	}
	joined := strings.Join(lines, "\n")
	for _, part := range []string{"arg -vh", "shorthand singles { v: true, h: true }", `arg="-vh" shRes=["--version","--help"]`, "arg --version", "arg --help"} {
		if !strings.Contains(joined, part) {
			t.Fatalf("missing %q in %s", part, joined)
		}
	}
}
func TestArgvToStringNonEnumerable(t *testing.T) {
	r := ParseRaw(Invocation{Argv: []string{"node", "app", "a\"b", "x"}})
	v, _ := r.Data.Get("argv")
	f, ok := v.Object.Get("toString")
	if !ok || f.Kind != j.FunctionKind || f.Call == nil || f.Call().Text != `"a\"b" "x"` {
		t.Fatal(f, ok)
	}
	for _, k := range v.Object.Keys() {
		if k == "toString" {
			t.Fatal("enumerated")
		}
	}
}
func TestUnknownShorthandDebugUndefined(t *testing.T) {
	var lines []string
	ParseRaw(Invocation{Argv: []string{"node", "app", "--mystery"}, Env: map[string]string{"DEBUG_NOPT": "1"}, Debug: func(v ...j.Value) { lines = append(lines, console.Format(v...)) }})
	if !strings.Contains(strings.Join(lines, "\n"), `arg="--mystery" shRes=undefined`) {
		t.Fatal(lines)
	}
}
func TestStringFollowedByThreeDashValue(t *testing.T) {
	r := ParseRaw(Invocation{Argv: []string{"node", "app", "--start", "---abc"}})
	v, _ := r.Data.Get("start")
	if v.Text != "---abc" {
		t.Fatal(v)
	}
}
func TestCleanBoundary(t *testing.T) {
	r := ParseRaw(Invocation{Argv: []string{"node", "app", "--json=false", "--", "out"}})
	o := Clean(r)
	if got := o.Keys(); !reflect.DeepEqual(got, []string{"json"}) {
		t.Fatal(got)
	}
	v, _ := o.Get("json")
	if v.Kind != j.BooleanKind || v.Boolean {
		t.Fatal(v)
	}
}
func TestParseRealisticDefaults(t *testing.T) {
	inv := Invocation{Argv: []string{"node", "license-checker", "--start", "/audit/desk", "--no-color", "--json", "--relativeLicensePath", "--customPath", "/audit/layout.json"}, Cwd: "/audit/desk"}
	o := Parse(inv)
	if !reflect.DeepEqual(o.Keys(), []string{"start", "color", "json", "relativeLicensePath", "customPath", "direct"}) {
		t.Fatal(o.Keys())
	}
	d, _ := o.Get("direct")
	if !math.IsInf(d.Number, 1) {
		t.Fatal(d)
	}
	s := termstyle.NewState([]string{"node", "app", "--color"}, map[string]string{"FORCE_COLOR": "0"}, false, false)
	o = Parse(Invocation{Argv: []string{"node", "app", "--color"}, Env: map[string]string{"FORCE_COLOR": "0"}, State: &s})
	v, _ := o.Get("color")
	if !v.Boolean || s.Stdout.Enabled {
		t.Fatal(v, s)
	}
}
