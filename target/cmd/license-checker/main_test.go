package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"theseus/license-checker/internal/cli"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/installed"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/layout"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/policy"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
	"time"
)

func TestCommandStages(t *testing.T) {
	var zero commandStages
	if zero.layout != nil || zero.prepare != nil || zero.resolve != nil || zero.afterSelect != nil || zero.logError != nil || zero.callback != nil {
		t.Fatal("zero-value stages must be nil")
	}
	stages := commandStages{prepare: func(fail, allow string) policy.Lists { return policy.Prepare(fail, allow) }}
	got := stages.prepare("ISC", "")
	if !reflect.DeepEqual(got.Fail, []string{"ISC"}) || !reflect.DeepEqual(got.Allow, []string{}) {
		t.Fatal(got)
	}
}

func TestRunWithStagesDefaults(t *testing.T) {
	root := makeRealisticFixture(t)
	var out, errout bytes.Buffer
	collectorCalls := 0
	collector := func() evidence.Collector { collectorCalls++; return newEvidenceCollector() }
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--help"}, Cwd: root}
	result := runWithStages(inv, &out, &errout, collector, commandStages{})
	if result.Status != 0 || !result.Terminal || out.String() != "" || errout.String() != cli.HelpText() || collectorCalls != 0 {
		t.Fatalf("help: status=%d terminal=%t stdout=%q stderr=%q collector=%d", result.Status, result.Terminal, out.String(), errout.String(), collectorCalls)
	}
	out.Reset()
	errout.Reset()
	inv.Argv = []string{"node", "license-checker", "--start", root, "--no-color", "--failOn", "ISC"}
	result = runWithStages(inv, &out, &errout, collector, commandStages{})
	if result.Status != 1 || out.String() != "" || errout.String() != "Found license defined by the --failOn flag: \"ISC\". Exiting.\n" || collectorCalls != 1 {
		t.Fatalf("policy: status=%d stdout=%q stderr=%q collector=%d", result.Status, out.String(), errout.String(), collectorCalls)
	}
}

func TestRunWithCollectorPolicy(t *testing.T) {
	root := makeRealisticFixture(t)
	layoutPath := filepath.Join(filepath.Dir(root), "layout.json")
	for _, c := range []struct {
		value, stderr string
		status        int
	}{
		{"ISC", "Found license defined by the --failOn flag: \"ISC\". Exiting.\n", 1},
		{"NOT-IN-FIXTURE", "", 0},
	} {
		t.Run(c.value, func(t *testing.T) {
			inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layoutPath, "--failOn", c.value}, Cwd: root}
			var out, errout bytes.Buffer
			result := runWithCollector(inv, &out, &errout, newEvidenceCollector)
			if result.Status != c.status || (c.status == 0 && out.String() != specJSON+"\n") || (c.status != 0 && out.String() != "") || errout.String() != c.stderr {
				t.Fatalf("status=%d stdout=%q stderr=%q", result.Status, out.String(), errout.String())
			}
			if c.status == 0 && (result.Records == nil || len(result.Records.Keys()) != 12 || result.Pending != nil) {
				t.Fatal("expected 12 selected records and no pending error", result)
			}
		})
	}
}

func TestRunPolicyPreparationOrder(t *testing.T) {
	root := makeRealisticFixture(t)
	for _, help := range []bool{false, true} {
		t.Run(fmt.Sprintf("help=%t", help), func(t *testing.T) {
			events := []string{}
			stages := commandStages{
				layout: func(path, existing jsvalue.Value) jsvalue.Value {
					events = append(events, "layout")
					return (layout.Loader{ReadFile: (localfs.OS{}).ReadFile}).Apply(path, existing)
				},
				prepare: func(fail, allow string) policy.Lists {
					events = append(events, "prepare:"+fail+":"+allow)
					return policy.Prepare(fail, allow)
				},
				resolve: func(r *installed.Resolver, start string, options installed.Options) (*installed.Node, error) {
					events = append(events, "resolve")
					return r.Resolve(start, options)
				},
			}
			args := []string{"node", "license-checker", "--start", root, "--no-color", "--failOn", "ISC"}
			if help {
				args = append(args, "--help")
			}
			var out, errout bytes.Buffer
			result := runWithStages(cli.Invocation{Argv: args, Cwd: root}, &out, &errout, newEvidenceCollector, stages)
			want := []string{"layout", "prepare:ISC:", "resolve"}
			if help {
				want = []string{}
				if result.Status != 0 || !result.Terminal {
					t.Fatal(result)
				}
			}
			if !reflect.DeepEqual(events, want) {
				t.Fatalf("events=%q want=%q", events, want)
			}
		})
	}
}

func TestRunPolicyPendingSuppression(t *testing.T) {
	root := makeRealisticFixture(t)
	pending := errors.New("pending")
	for _, c := range []struct {
		name, flag, value, diagnostic string
		license                       jsvalue.Value
		status, calls                 int
	}{
		{"refusal", "--failOn", "ISC", "Found license defined by the --failOn flag: \"ISC\". Exiting.\n", jsvalue.String("ISC"), 1, 0},
		{"pass", "--failOn", "MIT", "", jsvalue.String("ISC"), 0, 1},
		{"fatal", "--onlyAllow", "MIT", "TypeError: restricted[item].licenses.indexOf is not a function\n", jsvalue.Number(7), 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			rows := records.NewSet()
			row := jsvalue.NewObject()
			row.Set("licenses", c.license)
			rows.Set("x@1", row)
			logs, callbacks := 0, 0
			stages := commandStages{
				afterSelect: func(selection.Result) selection.Result { return selection.Result{Records: rows, Pending: pending} },
				logError: func(err error) {
					logs++
					if err != pending {
						t.Fatal("wrong logged error", err)
					}
				},
				callback: func(err error, got *records.Set) {
					callbacks++
					if err != pending || got != rows {
						t.Fatal("wrong delivery identity")
					}
				},
			}
			var out, errout bytes.Buffer
			inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root, "--no-color", c.flag, c.value}, Cwd: root}
			result := runWithStages(inv, &out, &errout, newEvidenceCollector, stages)
			if result.Status != c.status || out.String() != "" || errout.String() != c.diagnostic || logs != c.calls || callbacks != c.calls {
				t.Fatalf("status=%d stdout=%q stderr=%q logs=%d callbacks=%d", result.Status, out.String(), errout.String(), logs, callbacks)
			}
		})
	}
}

func TestRun(t *testing.T) {
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", "/audit/desk", "--no-color", "--json", "--relativeLicensePath", "--customPath", "/audit/layout.json"}, Cwd: "/audit/desk"}
	var out, err bytes.Buffer
	r := run(inv, &out, &err)
	if r.Terminal || r.Options == nil || !reflect.DeepEqual(r.Options.Keys(), []string{"start", "color", "json", "relativeLicensePath", "customPath", "direct"}) || out.String() != "{}\n\n" || err.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatal(r, out.String(), err.String())
	}
	inv.Argv = []string{"node", "license-checker", "--failOn", "MIT,ISC"}
	err.Reset()
	r = run(inv, &out, &err)
	v, _ := r.Options.Get("failOn")
	if r.Terminal || v.Text != "MIT,ISC" || !strings.Contains(err.String(), "--failOn argument takes semicolons") {
		t.Fatal(r, err.String())
	}
	inv.Argv = []string{"node", "license-checker", "-vh", "--failOn", "MIT", "--onlyAllow", "ISC"}
	err.Reset()
	r = run(inv, &out, &err)
	if !r.Terminal || r.Status != 0 || r.Options != nil || err.String() != cli.HelpText() {
		t.Fatal(r, err.String())
	}
}
func TestRunPolicy(t *testing.T) {
	root := makeRealisticFixture(t)
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	base := []string{"node", "license-checker", "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout}
	for _, c := range []struct {
		flag, value, want string
		status            int
	}{
		{"--failOn", "ISC", "Found license defined by the --failOn flag: \"ISC\". Exiting.\n", 1},
		{"--onlyAllow", "ISC", "Package \"b@1.0.0\" is licensed under \"BSD-3-Clause,MIT\" which is not permitted by the --onlyAllow flag. Exiting.\n", 1},
		{"--failOn", "NOT-IN-FIXTURE", "", 0},
		{"--failOn", "MIT,ISC;ISC", "Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\nFound license defined by the --failOn flag: \"ISC\". Exiting.\n", 1},
	} {
		var out, errout bytes.Buffer
		args := append(append([]string{}, base...), c.flag, c.value)
		r := run(cli.Invocation{Argv: args, Cwd: root}, &out, &errout)
		if r.Status != c.status || (c.status == 0 && out.String() != specJSON+"\n") || (c.status != 0 && out.Len() != 0) || errout.String() != c.want {
			t.Fatalf("%s: %d %q %q", c.flag, r.Status, out.String(), errout.String())
		}
		if c.status == 0 && (r.Records == nil || len(r.Records.Keys()) != 12 || r.Pending != nil) {
			t.Fatal("missing selected records", r)
		}
		if c.status == 1 && (r.Records != nil || r.Pending != nil) {
			t.Fatal("delivered after refusal", r)
		}
	}
}
func TestExecutableExamples(t *testing.T) {
	dir := makeRealisticFixture(t)
	binary := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", out, err)
	}
	for _, tc := range []struct {
		name   string
		args   []string
		debug  bool
		stderr string
		status int
	}{{"help", []string{"-vh", "--failOn", "MIT", "--onlyAllow", "ISC"}, false, expectedHelp, 0}, {"version", []string{"--version", "--failOn", "MIT", "--onlyAllow", "ISC"}, false, "25.0.1\n", 1}, {"conflict", []string{"--failOn", "MIT", "--onlyAllow", "ISC"}, false, "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n", 1}, {"debug", []string{"--help"}, true, expectedDebug + expectedHelp, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Args[0] = "license-checker"
			cmd.Dir = dir
			cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH")}
			if tc.debug {
				cmd.Env = append(cmd.Env, "DEBUG_NOPT=0")
			}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			status := 0
			if err != nil {
				if e, ok := err.(*exec.ExitError); ok {
					status = e.ExitCode()
				} else {
					t.Fatal(err)
				}
			}
			if status != tc.status || stdout.Len() != 0 || stderr.String() != tc.stderr {
				t.Fatalf("status=%d stdout=%q stderr=%q want=%q", status, stdout.String(), stderr.String(), tc.stderr)
			}
		})
	}
}

const expectedHelp = `license-checker@25.0.1

   --production only show production dependencies.
   --development only show development dependencies.
   --unknown report guessed licenses as unknown licenses.
   --start [path of the initial json to look for]
   --onlyunknown only list packages with unknown or guessed licenses.
   --json output in json format.
   --csv output in csv format.
   --csvComponentPrefix column prefix for components in csv file
   --out [filepath] write the data to a specific file.
   --customPath to add a custom Format file in JSON
   --exclude [list] exclude modules which licenses are in the comma-separated list from the output
   --relativeLicensePath output the location of the license files as relative paths
   --summary output a summary of the license usage
   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list
   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list
   --direct look for direct dependencies only
   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list
   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list
   --excludePrivatePackages restrict output to not include any package marked as private

   --version The current version
   --help  The text you are reading right now :)
 

`
const expectedDebug = `{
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

func TestRealisticHandoffValues(t *testing.T) {
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", "/audit/desk", "--no-color", "--json", "--relativeLicensePath", "--customPath", "/audit/layout.json"}, Cwd: "/audit/desk"}
	var out, err bytes.Buffer
	r := run(inv, &out, &err)
	var parts []string
	for _, k := range r.Options.Keys() {
		v, _ := r.Options.Get(k)
		parts = append(parts, k+":"+jsvalue.ToString(v))
	}
	got := strings.Join(parts, "\n") + "\n"
	want := "start:/audit/desk\ncolor:false\njson:true\nrelativeLicensePath:true\ncustomPath:/audit/layout.json\ndirect:Infinity\n"
	if got != want || out.String() != "{}\n\n" || err.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatalf("%q %q %q", got, out.String(), err.String())
	}
}
func TestRealisticFixture(t *testing.T) {
	dir := makeRealisticFixture(t)
	if !filepath.IsAbs(dir) {
		t.Fatal(dir)
	}
	for _, name := range []string{"package.json", "../layout.json"} {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !json.Valid(content) {
			t.Fatalf("%s: %q %v", name, content, err)
		}
	}
}
func makeRealisticFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"desk/package.json":                      "{\"name\":\"desk\",\"version\":\"v1.0.0\",\"repository\":\"org/desk\",\"author\":\"Ada <ada@example.org> (https://ada.example)\",\"url\":{\"web\":\"https://desk.example\"},\"license\":\"MIT OR ISC\",\"dependencies\":{\"@team/a\":\"1.x\",\"b\":\"1.x\",\"c\":\"1.x\",\"d\":\"1.x\",\"e\":\"1.x\",\"f\":\"1.x\",\"g\":\"1.x\",\"h\":\"1.x\",\"i\":\"1.x\",\"missing\":\"1.x\"},\"devDependencies\":{\"dev\":\"1.x\"},\"optionalDependencies\":{\"opt\":\"1.x\"}}",
		"desk/node_modules/@team/a/package.json": "{\"name\":\"@team/a\",\"version\":\"1.0.0\",\"license\":{\"name\":\"ISC\"},\"url\":{\"web\":\"https://a.example\"},\"dependencies\":{\"b\":\"1.x\"}}",
		"desk/node_modules/b/package.json":       "{\"name\":\"b\",\"version\":\"1.0.0\",\"licenses\":[{\"type\":\"BSD-3-Clause\",\"name\":\"ignore\"}, \"MIT\"],\"description\":\"B data\"}",
		"desk/node_modules/c/package.json":       "{\"name\":\"c\",\"version\":\"1.0.0\",\"licenses\":[{\"type\":\"Public Domain\"}]}",
		"desk/node_modules/d/package.json":       "{\"name\":\"d\",\"version\":\"1.0.0\",\"license\":\"See license in NOT-A-CANDIDATE.txt\"}",
		"desk/node_modules/d/LICENSE":            "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n",
		"desk/node_modules/d/NOTICE":             "notice\n",
		"desk/node_modules/e/package.json":       "{\"name\":\"e\",\"version\":\"1.0.0\",\"license\":\"unmatched text\"}",
		"desk/node_modules/e/COPYING":            "GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n",
		"desk/node_modules/f/package.json":       "{\"name\":\"f\",\"version\":\"1.0.0\",\"private\":true,\"license\":\"MIT\"}",
		"desk/node_modules/g/package.json":       "{\"name\":\"g\",\"version\":\"1.0.0\"}",
		"desk/node_modules/g/Readme.md":          "# G\n\nA report uses MIT terms.\n",
		"desk/node_modules/g/LICENSE":            "ISC\n",
		"desk/node_modules/h/package.json":       "{\"name\":\"h\",\"version\":\"1.0.0\",\"license\":\"https://example.org/terms\"}",
		"desk/node_modules/i/package.json":       "{\"name\":\"i\",\"version\":\"1.0.0\",\"license\":\"unmatched\"}",
		"desk/node_modules/dev/package.json":     "{\"name\":\"dev\",\"version\":\"1.0.0\",\"license\":\"ISC\",\"author\":{\"mail\":\"dev@example.org\",\"web\":\"https://dev.example\"}}",
		"desk/node_modules/extra/package.json":   "{\"name\":\"extra\",\"version\":\"1.0.0\",\"license\":\"BSD-2-Clause\"}",
		"layout.json":                            "{\"name\":\"none\",\"description\":\"n/a\",\"licenseModified\":\"no\",\"path\":false,\"licenseText\":\"none\",\"copyright\":\"none\"}",
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, "desk")
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "e", "LICENSE"), 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}
func TestMainProcessVersion(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "license-checker")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", out, err)
	}
	cmd := exec.Command(binary, "--version")
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH")}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != "25.0.1\n" {
		t.Fatalf("stdout=%q stderr=%q error=%v", stdout.String(), stderr.String(), err)
	}
}

func TestRealisticFixtureHandoff(t *testing.T) {
	dir := makeRealisticFixture(t)
	layout := filepath.Join(filepath.Dir(dir), "layout.json")
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", dir, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout}, Cwd: dir}
	var stdout, stderr bytes.Buffer
	r := run(inv, &stdout, &stderr)
	if r.Terminal || r.Options == nil {
		t.Fatal(r)
	}
	want := []string{"start", "color", "json", "relativeLicensePath", "customPath", "direct"}
	if !reflect.DeepEqual(r.Options.Keys(), want) {
		t.Fatal(r.Options.Keys())
	}
	for _, tc := range []struct{ key, want string }{{"start", dir}, {"color", "false"}, {"json", "true"}, {"relativeLicensePath", "true"}, {"customPath", layout}, {"direct", "Infinity"}} {
		v, _ := r.Options.Get(tc.key)
		if got := jsvalue.ToString(v); got != tc.want {
			t.Fatalf("%s: %q != %q", tc.key, got, tc.want)
		}
	}
	if stdout.String() != specJSON+"\n" || stderr.Len() != 0 {
		t.Fatal(stdout.String(), stderr.String())
	}
}

func TestRealisticFixtureComplete(t *testing.T) {
	dir := makeRealisticFixture(t)
	root := filepath.Dir(dir)
	if filepath.Base(dir) != "desk" {
		t.Fatal(dir)
	}
	want := map[string]string{
		"desk/package.json":                      "{\"name\":\"desk\",\"version\":\"v1.0.0\",\"repository\":\"org/desk\",\"author\":\"Ada <ada@example.org> (https://ada.example)\",\"url\":{\"web\":\"https://desk.example\"},\"license\":\"MIT OR ISC\",\"dependencies\":{\"@team/a\":\"1.x\",\"b\":\"1.x\",\"c\":\"1.x\",\"d\":\"1.x\",\"e\":\"1.x\",\"f\":\"1.x\",\"g\":\"1.x\",\"h\":\"1.x\",\"i\":\"1.x\",\"missing\":\"1.x\"},\"devDependencies\":{\"dev\":\"1.x\"},\"optionalDependencies\":{\"opt\":\"1.x\"}}",
		"desk/node_modules/@team/a/package.json": "{\"name\":\"@team/a\",\"version\":\"1.0.0\",\"license\":{\"name\":\"ISC\"},\"url\":{\"web\":\"https://a.example\"},\"dependencies\":{\"b\":\"1.x\"}}",
		"desk/node_modules/b/package.json":       "{\"name\":\"b\",\"version\":\"1.0.0\",\"licenses\":[{\"type\":\"BSD-3-Clause\",\"name\":\"ignore\"}, \"MIT\"],\"description\":\"B data\"}",
		"desk/node_modules/c/package.json":       "{\"name\":\"c\",\"version\":\"1.0.0\",\"licenses\":[{\"type\":\"Public Domain\"}]}",
		"desk/node_modules/d/package.json":       "{\"name\":\"d\",\"version\":\"1.0.0\",\"license\":\"See license in NOT-A-CANDIDATE.txt\"}",
		"desk/node_modules/d/LICENSE":            "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n",
		"desk/node_modules/d/NOTICE":             "notice\n",
		"desk/node_modules/e/package.json":       "{\"name\":\"e\",\"version\":\"1.0.0\",\"license\":\"unmatched text\"}",
		"desk/node_modules/e/COPYING":            "GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n",
		"desk/node_modules/f/package.json":       "{\"name\":\"f\",\"version\":\"1.0.0\",\"private\":true,\"license\":\"MIT\"}",
		"desk/node_modules/g/package.json":       "{\"name\":\"g\",\"version\":\"1.0.0\"}",
		"desk/node_modules/g/Readme.md":          "# G\n\nA report uses MIT terms.\n",
		"desk/node_modules/g/LICENSE":            "ISC\n",
		"desk/node_modules/h/package.json":       "{\"name\":\"h\",\"version\":\"1.0.0\",\"license\":\"https://example.org/terms\"}",
		"desk/node_modules/i/package.json":       "{\"name\":\"i\",\"version\":\"1.0.0\",\"license\":\"unmatched\"}",
		"desk/node_modules/dev/package.json":     "{\"name\":\"dev\",\"version\":\"1.0.0\",\"license\":\"ISC\",\"author\":{\"mail\":\"dev@example.org\",\"web\":\"https://dev.example\"}}",
		"desk/node_modules/extra/package.json":   "{\"name\":\"extra\",\"version\":\"1.0.0\",\"license\":\"BSD-2-Clause\"}",
		"layout.json":                            "{\"name\":\"none\",\"description\":\"n/a\",\"licenseModified\":\"no\",\"path\":false,\"licenseText\":\"none\",\"copyright\":\"none\"}",
	}
	got := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			t.Fatalf("nonregular %s", path)
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		got[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 18 || !reflect.DeepEqual(got, want) {
		t.Fatalf("fixture differs: got %#v", got)
	}
	contents, err := os.ReadDir(filepath.Join(dir, "node_modules", "e", "LICENSE"))
	if err != nil || len(contents) != 0 {
		t.Fatalf("license directory: %v %v", contents, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "node_modules", "missing")); !os.IsNotExist(err) {
		t.Fatalf("missing dependency: %v", err)
	}
}

func TestRunCustomLayout(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "layout.json")
	data := `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`
	if e := os.WriteFile(p, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--customPath", p}, Cwd: dir}
	var stdout, stderr bytes.Buffer
	r := run(inv, &stdout, &stderr)
	keys := []string{"name", "description", "licenseModified", "path", "licenseText", "copyright"}
	values := []jsvalue.Value{jsvalue.String("none"), jsvalue.String("n/a"), jsvalue.String("no"), jsvalue.Bool(false), jsvalue.String("none"), jsvalue.String("none")}
	if r.Status != 0 || r.Terminal || r.Layout.Kind != jsvalue.ObjectKind || !reflect.DeepEqual(r.Layout.Object.Keys(), keys) || stdout.String() != "\n" || stderr.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatal(r, stdout.String(), stderr.String())
	}
	for i, k := range keys {
		v, _ := r.Layout.Object.Get(k)
		if !reflect.DeepEqual(v, values[i]) {
			t.Fatal(k, v)
		}
	}
	stdout.Reset()
	stderr.Reset()
	inv.Argv = []string{"node", "license-checker", "-h", "--customPath", p}
	r = run(inv, &stdout, &stderr)
	if !r.Terminal || r.Status != 0 || r.Layout.Kind != jsvalue.UndefinedKind || stdout.Len() != 0 || stderr.String() != expectedHelp {
		t.Fatal(r, stdout.String(), stderr.String())
	}
}

func TestExecutableCustomLayout(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "license-checker")
	if out, e := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); e != nil {
		t.Fatalf("build: %s %v", out, e)
	}
	p := filepath.Join(dir, "layout.json")
	if e := os.WriteFile(p, []byte(`{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`), 0600); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name   string
		args   []string
		err    string
		stdout string
	}{{"layout", []string{"--customPath", p}, "Found error\nError: No packages found in this path..\n", "\n"}, {"help", []string{"-vh", "--failOn", "MIT", "--onlyAllow", "ISC"}, expectedHelp, ""}} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH")}
			var out, stderr bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &stderr
			if e := cmd.Run(); e != nil || out.String() != tc.stdout || stderr.String() != tc.err {
				t.Fatalf("error %v stdout %q stderr %q", e, out.String(), stderr.String())
			}
		})
	}
	fifo := filepath.Join(dir, "fifo")
	if e := syscall.Mkfifo(fifo, 0600); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-h", "--customPath", fifo)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if e := cmd.Run(); e != nil || stdout.Len() != 0 || stderr.String() != expectedHelp {
		t.Fatalf("help must not open FIFO: %v %q %q", e, stdout.String(), stderr.String())
	}
}

func TestRunBindsEvidenceCollector(t *testing.T) {
	root := makeRealisticFixture(t)
	var out, stderr bytes.Buffer
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--customPath", filepath.Join(filepath.Dir(root), "layout.json"), "--relativeLicensePath"}, Cwd: root}
	r := run(inv, &out, &stderr)
	if r.Terminal || r.Collect == nil || out.String() != specTree+"\n" || stderr.Len() != 0 {
		t.Fatal(r, out.String(), stderr.String())
	}
	pkg := jsvalue.NewObject()
	pkg.Set("path", jsvalue.String(filepath.Join(root, "node_modules", "d")))
	pkg.Set("license", jsvalue.String("See license in NOT-A-CANDIDATE.txt"))
	pkg.Set("readme", jsvalue.String("ERROR: No README data found!"))
	fields := jsvalue.NewObject()
	fields.Set("licenses", jsvalue.String("UNKNOWN"))
	fields.Set("licenseText", jsvalue.String("none"))
	fields.Set("copyright", jsvalue.String("none"))
	if err := r.Collect(evidence.Input{Package: pkg, Root: root, Relative: true, Custom: true}, fields); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ key, want string }{{"licenses", "Apache*"}, {"licenseFile", "node_modules/d/LICENSE"}, {"noticeFile", "node_modules/d/NOTICE"}, {"licenseText", "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\""}, {"copyright", "Copyright D. Second line*"}} {
		v, ok := fields.Get(c.key)
		if !ok || v.Kind != jsvalue.StringKind || v.Text != c.want {
			t.Fatalf("%s: %#v want %q", c.key, v, c.want)
		}
	}
	called := false
	inv.Argv = []string{"node", "license-checker", "--help"}
	out.Reset()
	stderr.Reset()
	r = runWithCollector(inv, &out, &stderr, func() evidence.Collector { called = true; return evidence.Collector{FS: localfs.OS{}} })
	if !r.Terminal || called || r.Collect != nil || out.Len() != 0 || stderr.String() != expectedHelp {
		t.Fatal(r, called, out.String(), stderr.String())
	}
}

func TestEvidenceExecutable(t *testing.T) {
	root := makeRealisticFixture(t)
	binary := filepath.Join(t.TempDir(), "license-checker")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", output, err)
	}
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	for _, tc := range []struct {
		name   string
		args   []string
		stderr string
		stdout string
	}{
		{"layout and evidence fixture", []string{"--customPath", layout, "--relativeLicensePath"}, "", specTree + "\n"},
		{"help before policy", []string{"-vh", "--failOn", "MIT", "--onlyAllow", "ISC"}, expectedHelp, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Dir = root
			cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			if err != nil || stdout.String() != tc.stdout || stderr.String() != tc.stderr {
				t.Fatalf("error %v stdout %q stderr %q", err, stdout.String(), stderr.String())
			}
		})
	}
	testEvidenceManifestFailures(t, binary)
	testEvidenceInjectedFailures(t)
	testEvidenceRealPermissions(t, binary)
}

func TestNewEvidenceCollector(t *testing.T) {
	root := makeRealisticFixture(t)
	pkg := jsvalue.NewObject()
	pkg.Set("path", jsvalue.String(filepath.Join(root, "node_modules", "d")))
	pkg.Set("license", jsvalue.String("See license in NOT-A-CANDIDATE.txt"))
	pkg.Set("readme", jsvalue.String("ERROR: No README data found!"))
	fields := jsvalue.NewObject()
	fields.Set("licenses", jsvalue.String("UNKNOWN"))
	c := newEvidenceCollector()
	if err := c.Collect(evidence.Input{Package: pkg, Root: root, Relative: true, Custom: true}, fields); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ k, w string }{{"licenses", "Apache*"}, {"licenseFile", "node_modules/d/LICENSE"}, {"noticeFile", "node_modules/d/NOTICE"}, {"licenseText", "Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\""}, {"copyright", "Copyright D. Second line*"}} {
		v, ok := fields.Get(tc.k)
		if !ok || v.Text != tc.w {
			t.Fatal(tc.k, v)
		}
	}
}
func TestRunWithCollectorDiscoversFatal(t *testing.T) {
	root := makeRealisticFixture(t)
	d := filepath.Join(root, "node_modules", "d", "package.json")
	if err := os.WriteFile(d, []byte(`{"name":"d","licenses":[null]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root}, Cwd: root}
	r := runWithCollector(inv, &stdout, &stderr, newEvidenceCollector)
	if r.Status != 1 || stdout.Len() != 0 || stderr.String() != "TypeError: Cannot read properties of null (reading 'type')\n" {
		t.Fatal(r, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	called := false
	inv.Argv = []string{"node", "license-checker", "-h"}
	r = runWithCollector(inv, &stdout, &stderr, func() evidence.Collector { called = true; return evidence.Collector{FS: localfs.OS{}} })
	if r.Status != 0 || !r.Terminal || called || stdout.Len() != 0 || stderr.String() != expectedHelp {
		t.Fatal(r, called, stdout.String(), stderr.String())
	}
}
func TestRunDiscoversTypedLicenseFailure(t *testing.T) {
	root := makeRealisticFixture(t)
	manifest := filepath.Join(root, "node_modules", "d", "package.json")
	if err := os.WriteFile(manifest, []byte(`{"name":"d","license":{"type":7}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root}, Cwd: root}
	r := run(inv, &stdout, &stderr)
	if r.Status != 1 || stdout.Len() != 0 || stderr.String() != "TypeError: str.replace is not a function\n" {
		t.Fatal(r, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	inv.Argv = []string{"node", "license-checker", "-vh", "--failOn", "MIT", "--onlyAllow", "ISC"}
	r = run(inv, &stdout, &stderr)
	if r.Status != 0 || !r.Terminal || stdout.Len() != 0 || stderr.String() != expectedHelp {
		t.Fatal(r, stdout.String(), stderr.String())
	}
}
func TestMainEarlyExitProcesses(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "license-checker")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", output, err)
	}
	for _, tc := range []struct {
		name string
		args []string
		want string
		code int
	}{{"version", []string{"--version"}, "25.0.1\n", 1}, {"help", []string{"-h"}, expectedHelp, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Dir = dir
			cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH")}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			code := 0
			if err != nil {
				exit, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatal(err)
				}
				code = exit.ExitCode()
			}
			if code != tc.code || stdout.Len() != 0 || stderr.String() != tc.want {
				t.Fatal(code, stdout.String(), stderr.String())
			}
		})
	}
}

func testEvidenceManifestFailures(t *testing.T, binary string) {
	t.Helper()
	for _, tc := range []struct{ name, manifest, want string }{
		{"numeric object license", `{"name":"d","license":{"type":7}}`, "TypeError: str.replace is not a function\n"},
		{"null license array", `{"name":"d","licenses":[null]}`, "TypeError: Cannot read properties of null (reading 'type')\n"},
		{"numeric array license", `{"name":"d","licenses":[{"type":7}]}`, "TypeError: moduleInfo.licenses.indexOf is not a function\n"},
		{"numeric readme", `{"name":"d","readme":7,"description":"Present"}`, "TypeError: json.readme.toLowerCase is not a function\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := makeRealisticFixture(t)
			if err := os.WriteFile(filepath.Join(root, "node_modules", "d", "package.json"), []byte(tc.manifest), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "--customPath", filepath.Join(filepath.Dir(root), "layout.json"), "--relativeLicensePath")
			cmd.Dir = root
			cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != tc.want {
				t.Fatalf("err=%v stdout=%q stderr=%q want=%q", err, stdout.String(), stderr.String(), tc.want)
			}
		})
	}
}

type evidenceFaultFS struct {
	localfs.OS
	root, mode string
}

const virtualRoot = "/audit/desk"

func (f evidenceFaultFS) physical(path string) string {
	rel, err := filepath.Rel(virtualRoot, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return path
	}
	return filepath.Join(f.root, rel)
}
func (f evidenceFaultFS) Exists(path string) bool { return f.OS.Exists(f.physical(path)) }
func (f evidenceFaultFS) ReadFile(path string) ([]byte, error) {
	if f.mode == "readme-denied" && path == virtualRoot+"/node_modules/g/README.md" {
		return nil, syscall.EACCES
	}
	if f.mode == "license-denied" && path == virtualRoot+"/node_modules/d/LICENSE" {
		return nil, syscall.EACCES
	}
	return f.OS.ReadFile(f.physical(path))
}
func (f evidenceFaultFS) ReadDir(path string) ([]string, error) {
	if f.mode == "scandir-denied" && path == virtualRoot+"/node_modules/d" {
		return nil, syscall.EACCES
	}
	return f.OS.ReadDir(f.physical(path))
}
func (f evidenceFaultFS) Lstat(path string) (os.FileInfo, error) {
	if f.mode == "notice-vanished" && path == virtualRoot+"/node_modules/d/NOTICE" {
		return nil, syscall.ENOENT
	}
	return f.OS.Lstat(f.physical(path))
}
func (f evidenceFaultFS) Realpath(path string) (string, error) {
	p, err := f.OS.Realpath(f.physical(path))
	if err != nil {
		return "", err
	}
	base, err := f.OS.Realpath(f.root)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, p)
	if err != nil {
		return "", err
	}
	return filepath.Join(virtualRoot, rel), nil
}

func testEvidenceInjectedFailures(t *testing.T) {
	t.Helper()
	for _, tc := range []struct{ mode, want string }{
		{"readme-denied", "Error: EACCES: permission denied, open '/audit/desk/node_modules/g/README.md'\n"},
		{"readme-directory", "Error: EISDIR: illegal operation on a directory, read\n"},
		{"scandir-denied", "Error: EACCES: permission denied, scandir '/audit/desk/node_modules/d'\n"},
		{"notice-vanished", "Error: ENOENT: no such file or directory, lstat '/audit/desk/node_modules/d/NOTICE'\n"},
		{"license-denied", "Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'\n"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			root := makeRealisticFixture(t)
			if strings.HasPrefix(tc.mode, "readme-") {
				g := filepath.Join(root, "node_modules", "g")
				if err := os.Remove(filepath.Join(g, "Readme.md")); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(g, "package.json"), []byte(`{"name":"g","readme":"ERROR: No README data found!"}`), 0600); err != nil {
					t.Fatal(err)
				}
				readme := filepath.Join(g, "README.md")
				if tc.mode == "readme-directory" {
					if err := os.Mkdir(readme, 0700); err != nil {
						t.Fatal(err)
					}
				} else if err := os.WriteFile(readme, []byte("ISC\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			filesystem := evidenceFaultFS{root: root, mode: tc.mode}
			var stdout, stderr bytes.Buffer
			inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", virtualRoot, "--customPath", filepath.Join(filepath.Dir(root), "layout.json"), "--relativeLicensePath"}, Cwd: virtualRoot}
			r := runWithCollector(inv, &stdout, &stderr, func() evidence.Collector { return evidence.Collector{FS: filesystem} })
			if r.Status != 1 || stdout.Len() != 0 || stderr.String() != tc.want {
				t.Fatalf("status=%d stdout=%q stderr=%q want=%q", r.Status, stdout.String(), stderr.String(), tc.want)
			}
		})
	}
}

func testEvidenceRealPermissions(t *testing.T, binary string) {
	t.Helper()
	t.Run("real denied README", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can bypass mode permissions")
		}
		root := makeRealisticFixture(t)
		g := filepath.Join(root, "node_modules", "g")
		if err := os.Remove(filepath.Join(g, "Readme.md")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(g, "package.json"), []byte(`{"name":"g","readme":"ERROR: No README data found!"}`), 0600); err != nil {
			t.Fatal(err)
		}
		readme := filepath.Join(g, "README.md")
		if err := os.WriteFile(readme, []byte("ISC\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(readme, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(readme, 0600)
		cmd := exec.Command(binary, "--customPath", filepath.Join(filepath.Dir(root), "layout.json"), "--relativeLicensePath")
		cmd.Dir = root
		cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		canonicalRoot, resolveErr := filepath.EvalSymlinks(root)
		if resolveErr != nil {
			t.Fatal(resolveErr)
		}
		want := "Error: EACCES: permission denied, open '" + filepath.Join(canonicalRoot, "node_modules", "g", "README.md") + "'\n"
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != want {
			t.Fatalf("err=%v stdout=%q stderr=%q want=%q", err, stdout.String(), stderr.String(), want)
		}
	})
	t.Run("real denied LICENSE", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can bypass mode permissions")
		}
		root := makeRealisticFixture(t)
		license := filepath.Join(root, "node_modules", "d", "LICENSE")
		if err := os.Chmod(license, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(license, 0600)
		cmd := exec.Command(binary, "--customPath", filepath.Join(filepath.Dir(root), "layout.json"), "--relativeLicensePath")
		cmd.Dir = root
		cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		canonicalRoot, resolveErr := filepath.EvalSymlinks(root)
		if resolveErr != nil {
			t.Fatal(resolveErr)
		}
		want := "Error: EACCES: permission denied, open '" + filepath.Join(canonicalRoot, "node_modules", "d", "LICENSE") + "'\n"
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || stderr.String() != want {
			t.Fatalf("err=%v stdout=%q stderr=%q want=%q", err, stdout.String(), stderr.String(), want)
		}
	})
}

// deskJSON extracts the selected desk row from the full SPEC JSON fixture.
func deskJSON(t *testing.T) string {
	t.Helper()
	parsed := jsvalue.ParseJSON([]byte(specJSON))
	value, _ := parsed.Object.Get("desk@1.0.0")
	obj := jsvalue.NewObject()
	obj.Set("desk@1.0.0", value)
	s, e := jsvalue.Stringify(jsvalue.ObjectValue(obj))
	if e != nil {
		t.Fatal(e)
	}
	return s + "\n\n"
}

func TestRunF004(t *testing.T) {
	root := makeRealisticFixture(t)
	if err := os.RemoveAll(filepath.Join(root, "node_modules")); err != nil {
		t.Fatal(err)
	}
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout}, Cwd: root}
	var out, stderr bytes.Buffer
	r := run(inv, &out, &stderr)
	if r.Status != 0 || r.Records == nil || !reflect.DeepEqual(r.Records.Keys(), []string{"desk@1.0.0"}) || out.String() != deskJSON(t) || stderr.Len() != 0 {
		t.Fatal(r, out.String(), stderr.String())
	}
	row, _ := r.Records.Get("desk@1.0.0")
	want := []struct{ k, v string }{{"licenses", "MIT OR ISC"}, {"repository", "https://github.com/org/desk"}, {"url", "https://ada.example"}, {"publisher", "Ada"}, {"email", "ada@example.org"}, {"name", "desk"}, {"description", "n/a"}, {"licenseModified", "no"}, {"licenseText", "none"}, {"copyright", "none"}}
	if len(row.Keys()) != len(want) {
		t.Fatal(row.Keys())
	}
	for i, x := range want {
		v, _ := row.Get(x.k)
		if row.Keys()[i] != x.k || v.Text != x.v {
			t.Fatal(row.Keys(), x, v)
		}
	}
	out.Reset()
	stderr.Reset()
	inv.Argv = []string{"node", "license-checker", "--start", filepath.Join(root, "package.json"), "--no-color", "--json"}
	r = run(inv, &out, &stderr)
	wantErr := "Error: ENOTDIR: not a directory, scandir '" + filepath.Join(root, "package.json") + "'\n"
	if r.Status != 1 || out.Len() != 0 || stderr.String() != wantErr {
		t.Fatal(r.Status, out.String(), stderr.String())
	}
	if err := os.WriteFile(layout, []byte("null"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	stderr.Reset()
	inv.Argv = []string{"node", "license-checker", "--start", root, "--customPath", layout}
	r = run(inv, &out, &stderr)
	if r.Status != 1 || out.Len() != 0 || stderr.String() != "TypeError: Cannot read properties of null (reading 'repository')\n" {
		t.Fatal(r.Status, out.String(), stderr.String())
	}
}
func TestExecutableF004(t *testing.T) {
	root := makeRealisticFixture(t)
	modules := filepath.Join(root, "node_modules")
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	binary := filepath.Join(t.TempDir(), "license-checker")
	if out, e := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); e != nil {
		t.Fatalf("build: %s %v", out, e)
	}
	t.Run("full-fixture-resolver-debug", func(t *testing.T) {
		canonicalRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout)
		cmd.Dir = root
		cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "NODE_DEBUG=read-installed"}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		pid := cmd.Process.Pid
		if err := cmd.Wait(); err != nil {
			t.Fatalf("process: %v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
		if stdout.String() != specJSON+"\n" {
			t.Fatalf("unexpected stdout %q", stdout.String())
		}
		prefix := fmt.Sprintf("READ-INSTALLED %d: ", pid)
		realpath := fmt.Sprintf("%srealpath(%q) = %q\n", prefix, root, canonicalRoot)
		if !strings.Contains(stderr.String(), realpath) {
			t.Fatalf("missing exact realpath call %q in %q", realpath, stderr.String())
		}
		for _, event := range []string{"next ", "find unmet parent=", "finding dep ", "unmet dep! ", "not extraneous "} {
			if !strings.Contains(stderr.String(), prefix+event) {
				t.Errorf("missing PID-qualified event %q", event)
			}
		}
		if strings.Contains(stderr.String(), "RDS ") {
			t.Fatalf("read-installed enabled RDS: %q", stderr.String())
		}
	})
	if e := os.RemoveAll(modules); e != nil {
		t.Fatal(e)
	}
	if e := os.MkdirAll(modules, 0755); e != nil {
		t.Fatal(e)
	}
	t.Run("ordered-debug-options", func(t *testing.T) {
		for i := 0; i < 10; i++ {
			cmd := exec.Command(binary, "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout)
			cmd.Dir = root
			cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "DEBUG=license-checker:log", "DEBUG_HIDE_DATE=1", "DEBUG_COLORS=yes", "debug_colors=no"}
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			want := "license-checker:log scanning " + root + "\n" + deskJSON(t)
			if err != nil || stdout.String() != want || stderr.Len() != 0 {
				t.Fatalf("run %d: err=%v stdout=%q stderr=%q want=%q", i, err, stdout.String(), stderr.String(), want)
			}
		}
	})
	t.Run("empty-resolver-structured-lines", func(t *testing.T) {
		canonicalRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "--start", canonicalRoot, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout)
		cmd.Dir = canonicalRoot
		cmd.Env = []string{"HOME=" + canonicalRoot, "PATH=" + os.Getenv("PATH"), "NODE_DEBUG=read-installed"}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		pid := cmd.Process.Pid
		err = cmd.Wait()
		if err != nil || stdout.String() != deskJSON(t) {
			t.Fatalf("err=%v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
		wantNext := fmt.Sprintf("READ-INSTALLED %d: next [] object null %s\n", pid, canonicalRoot)
		wantRealpath := fmt.Sprintf("READ-INSTALLED %d: realpath(%q) = %q\n", pid, canonicalRoot, canonicalRoot)
		for _, line := range []string{wantNext, wantRealpath} {
			if !strings.Contains(stderr.String(), line) {
				t.Errorf("missing exact line %q in %q", line, stderr.String())
			}
		}
	})
	t.Run("scoped-key-inspection", func(t *testing.T) {
		original := t.TempDir()
		dir, err := filepath.EvalSymlinks(original)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0755); err != nil {
			t.Fatal(err)
		}
		manifest := `{"name":"desk","version":"1.0.0","dependencies":{"@team/a":"1.x"}}`
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "--start", dir, "--no-color", "--json", "--out", filepath.Join(t.TempDir(), "report"))
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH"), "NODE_DEBUG=read-installed"}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		pid := cmd.Process.Pid
		err = cmd.Wait()
		want := fmt.Sprintf("READ-INSTALLED %d: { '@team/a': '1.x' }\n", pid)
		if err != nil || stdout.Len() != 0 || !strings.Contains(stderr.String(), want) {
			t.Fatalf("err=%v stdout=%q stderr=%q missing=%q", err, stdout.String(), stderr.String(), want)
		}
	})
	for _, tc := range []struct {
		name, start string
		debug, null bool
		status      int
	}{{"rds", root, true, false, 0}, {"quiet", root, false, false, 0}, {"regular-file", filepath.Join(root, "package.json"), false, false, 1}, {"null-layout", root, false, true, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.null {
				if e := os.WriteFile(layout, []byte("null"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			cmd := exec.Command(binary, "--start", tc.start, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout)
			cmd.Dir = root
			cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
			if tc.debug {
				cmd.Env = append(cmd.Env, "NODE_DEBUG=rds")
			}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if e := cmd.Start(); e != nil {
				t.Fatal(e)
			}
			pid := cmd.Process.Pid
			err := cmd.Wait()
			code := 0
			if err != nil {
				e, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatal(err)
				}
				code = e.ExitCode()
			}
			want := ""
			if tc.debug {
				want = fmt.Sprintf("RDS %d: dir=%q, kids=[]\nRDS %d: scopes=[]\n", pid, modules, pid)
			} else if tc.name == "regular-file" {
				want = "Error: ENOTDIR: not a directory, scandir '" + tc.start + "'\n"
			} else if tc.null {
				want = "TypeError: Cannot read properties of null (reading 'repository')\n"
			}
			wantOut := ""
			if tc.status == 0 {
				wantOut = deskJSON(t)
			}
			if code != tc.status || stdout.String() != wantOut || stderr.String() != want {
				t.Fatalf("code=%d stdout=%q stderr=%q want=%q", code, stdout.String(), stderr.String(), want)
			}
		})
	}
}
func TestNoEvidenceScanOrphan(t *testing.T) {
	cmd := exec.Command("go", "list", "./...")
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err, string(out))
	}
	if strings.Contains(string(out), "theseus/license-checker/internal/evidencescan") {
		t.Fatal(string(out))
	}
}
func TestEnvironmentOrder(t *testing.T) {
	for _, entries := range [][]string{{"DEBUG_COLORS=no", "debug_colors=yes"}, {"debug_colors=yes", "DEBUG_COLORS=no"}} {
		env, order := captureEnvironment(entries)
		if !reflect.DeepEqual(order, entries) || env["DEBUG_COLORS"] != "no" || env["debug_colors"] != "yes" {
			t.Fatal(env, order)
		}
	}
}
func TestRunOrderedDebugOptions(t *testing.T) {
	root := makeRealisticFixture(t)
	if err := os.RemoveAll(filepath.Join(root, "node_modules")); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	env := map[string]string{"DEBUG": "license-checker:log", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "yes", "debug_colors": "no"}
	order := []string{"DEBUG=license-checker:log", "DEBUG_HIDE_DATE=1", "DEBUG_COLORS=yes", "debug_colors=no"}
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root, "--out", filepath.Join(t.TempDir(), "report")}, Cwd: root, Env: env, EnvOrder: order}
	r := run(inv, &out, &stderr)
	if r.Status != 0 || out.String() != "license-checker:log scanning "+root+"\n" || stderr.Len() != 0 {
		t.Fatal(r.Status, out.String(), stderr.String())
	}
	out.Reset()
	stderr.Reset()
	inv.EnvOrder = []string{"DEBUG=license-checker:log", "DEBUG_HIDE_DATE=1", "debug_colors=no", "DEBUG_COLORS=yes"}
	r = run(inv, &out, &stderr)
	if r.Status != 0 || !strings.Contains(out.String(), "\x1b[") || stderr.Len() != 0 {
		t.Fatal(r.Status, out.String(), stderr.String())
	}
}
func TestResolverDebugRealistic(t *testing.T) {
	root := makeRealisticFixture(t)
	env := map[string]string{"NODE_DEBUG": "read-installed"}
	inv := cli.Invocation{Argv: []string{"node", "license-checker", "--start", root, "--out", filepath.Join(t.TempDir(), "report")}, Cwd: root, Env: env, PID: 123}
	var out, err bytes.Buffer
	r := run(inv, &out, &err)
	if r.Status != 0 || out.Len() != 0 {
		t.Fatal(r.Status, out.String(), err.String())
	}
	for _, event := range []string{"realpath(", "next ", "find unmet parent=", "finding dep ", "unmet dep! ", "not extraneous "} {
		if !strings.Contains(err.String(), event) {
			t.Errorf("missing event %q", event)
		}
	}
}
func TestExecutableOrderedDebugPrecedence(t *testing.T) {
	root := makeRealisticFixture(t)
	if err := os.RemoveAll(filepath.Join(root, "node_modules")); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "license-checker")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatal(string(output), err)
	}
	for i := 0; i < 5; i++ {
		cmd := exec.Command(binary, "--start", root, "--out", filepath.Join(t.TempDir(), "report"))
		cmd.Dir = root
		cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "DEBUG=license-checker:log", "DEBUG_HIDE_DATE=1", "DEBUG_COLORS=yes", "debug_colors=no"}
		var out, errout bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errout
		if err := cmd.Run(); err != nil || out.String() != "license-checker:log scanning "+root+"\n" || errout.Len() != 0 {
			t.Fatal(err, out.String(), errout.String())
		}
	}
}

func selectionFixtureJSON(v jsvalue.Value) string {
	switch v.Kind {
	case jsvalue.ObjectKind:
		p := []string{}
		for _, k := range v.Object.Keys() {
			x, _ := v.Object.Get(k)
			if x.Kind == jsvalue.UndefinedKind {
				continue
			}
			q, _ := json.Marshal(k)
			p = append(p, string(q)+":"+selectionFixtureJSON(x))
		}
		return "{" + strings.Join(p, ",") + "}"
	case jsvalue.ArrayKind:
		p := []string{}
		for _, x := range v.Array {
			p = append(p, selectionFixtureJSON(x))
		}
		return "[" + strings.Join(p, ",") + "]"
	case jsvalue.StringKind:
		q, _ := json.Marshal(v.Text)
		return string(q)
	case jsvalue.BooleanKind:
		if v.Boolean {
			return "true"
		}
		return "false"
	case jsvalue.NumberKind:
		return jsvalue.ToString(v)
	default:
		return "null"
	}
}

func TestRunF005(t *testing.T) {
	root := makeRealisticFixture(t)
	layout := filepath.Join(filepath.Dir(root), "layout.json")
	base := []string{"node", "license-checker", "--start", root, "--no-color", "--json", "--relativeLicensePath", "--customPath", layout}
	runCase := func(extra ...string) (cli.Result, string, string) {
		var out, err bytes.Buffer
		args := append(append([]string{}, base...), extra...)
		r := run(cli.Invocation{Argv: args, Cwd: root}, &out, &err)
		return r, out.String(), err.String()
	}
	r, out, err := runCase()
	if r.Status != 0 || r.Pending != nil || out != specJSON+"\n" || err != "" {
		t.Fatalf("%+v %q %q", r, out, err)
	}
	var lines []string
	for _, k := range r.Records.Keys() {
		o, _ := r.Records.Get(k)
		lines = append(lines, k+" "+selectionFixtureJSON(jsvalue.ObjectValue(o)))
	}
	want := `@team/a@1.0.0 {"licenses":"ISC","url":"https://a.example","name":"@team/a","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
b@1.0.0 {"licenses":["BSD-3-Clause","MIT"],"name":"b","description":"B data","licenseModified":"no","licenseText":"none","copyright":"none"}
c@1.0.0 {"licenses":"Public Domain","name":"c","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
d@1.0.0 {"licenses":"Apache*","name":"d","description":"n/a","licenseModified":"no","licenseText":"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"","copyright":"Copyright D. Second line*","licenseFile":"node_modules/d/LICENSE","noticeFile":"node_modules/d/NOTICE"}
desk@1.0.0 {"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","name":"desk","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
dev@1.0.0 {"licenses":"ISC","email":"dev@example.org","url":"https://dev.example","name":"dev","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
e@1.0.0 {"licenses":"GPL-2.0*","name":"e","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
extra@1.0.0 {"licenses":"BSD-2-Clause","name":"extra","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
f@1.0.0 {"licenses":"UNLICENSED","private":true,"name":"f","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
g@1.0.0 {"licenses":"MIT*","name":"g","description":"A report uses MIT terms.","licenseModified":"no","licenseText":"ISC","copyright":"none","licenseFile":"node_modules/g/LICENSE"}
h@1.0.0 {"licenses":"Custom: https://example.org/terms","name":"h","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
i@1.0.0 {"licenses":"UNKNOWN","name":"i","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}`
	if strings.Join(lines, "\n") != want {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(lines, "\n"), want)
	}
	r, out, err = runCase("--packages", "not-installed@1.0.0")
	if r.Status != 0 || r.Pending != nil || len(r.Records.Keys()) != 0 || out != "{}\n\n" || err != "" {
		t.Fatal(r, out, err)
	}
	r, out, err = runCase("--exclude", ",")
	if r.Status != 1 || out != "" || err != "TypeError: Cannot read properties of null (reading 'map')\n" {
		t.Fatal(r.Status, out, err)
	}
	for _, name := range []string{"d", "e", "g", "i"} {
		p := filepath.Join(root, "node_modules", name, "package.json")
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		var obj map[string]any
		if e = json.Unmarshal(data, &obj); e != nil {
			t.Fatal(e)
		}
		obj["license"] = "MIT"
		data, e = json.Marshal(obj)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(p, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	r, out, err = runCase("--onlyunknown")
	if r.Status != 0 || r.Pending == nil || r.Pending.Error() != "Error: No packages found in this path.." || len(r.Records.Keys()) != 0 || out != "{}\n\n" || err != "Found error\nError: No packages found in this path..\n" {
		t.Fatal(r, out, err)
	}
}
func TestF005ExecutableMalformedExclusion(t *testing.T) {
	root := makeRealisticFixture(t)
	bin := filepath.Join(t.TempDir(), "license-checker")
	if output, e := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); e != nil {
		t.Fatalf("build: %s %v", output, e)
	}
	cmd := exec.Command(bin, "--json", "--exclude", ",")
	cmd.Dir = root
	cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	e := cmd.Run()
	if exit, ok := e.(*exec.ExitError); !ok || exit.ExitCode() != 1 || stdout.String() != "" || stderr.String() != "TypeError: Cannot read properties of null (reading 'map')\n" {
		t.Fatalf("%v %q %q", e, stdout.String(), stderr.String())
	}
}

func TestExecutableF005(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s: %v", output, err)
	}

	for _, tc := range []struct {
		name      string
		args      []string
		malformed bool
		stderr    string
	}{
		{"malformed license", []string{"--no-color", "--exclude", "BSD"}, true, "TypeError: license.indexOf is not a function\n"},
		{"empty exclusion", []string{"--no-color", "--json", "--exclude", ","}, false, "TypeError: Cannot read properties of null (reading 'map')\n"},
		{"invalid exclusion", []string{"--no-color", "--json", "--exclude", "Public Domain"}, false, "TypeError: Cannot read properties of null (reading 'type')\n"},
		{"single character exclusion", []string{"--no-color", "--json", "--exclude", "M"}, false, "TypeError: Cannot read properties of null (reading 'type')\n"},
		{"left bracket exclusion", []string{"--no-color", "--json", "--exclude", "["}, false, "TypeError: Cannot read properties of null (reading 'map')\n"},
		{"right bracket exclusion", []string{"--no-color", "--json", "--exclude", "]"}, false, "TypeError: Cannot read properties of null (reading 'map')\n"},
		{"caret exclusion", []string{"--no-color", "--json", "--exclude", "^"}, false, "TypeError: Cannot read properties of null (reading 'map')\n"},
		{"combined class exclusions", []string{"--no-color", "--json", "--exclude", "[]^"}, false, "TypeError: Cannot read properties of null (reading 'map')\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := makeRealisticFixture(t)
			if tc.malformed {
				manifest := `{"name":"b","version":"1.0.0","licenses":["UNKNOWN",{"type":7}],"description":"B data"}`
				if err := os.WriteFile(filepath.Join(root, "node_modules", "b", "package.json"), []byte(manifest), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(binary, tc.args...)
			cmd.Dir = root
			cmd.Env = []string{"HOME=" + root, "PATH=" + os.Getenv("PATH")}
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || stdout.String() != "" || stderr.String() != tc.stderr {
				t.Fatalf("error=%v stdout=%q stderr=%q; want exit 1, empty stdout, stderr=%q", err, stdout.String(), stderr.String(), tc.stderr)
			}
		})
	}
}

func TestReportCallbackWiring(t *testing.T) {
	root := makeRealisticFixture(t)
	var out, stderr bytes.Buffer
	pending := errors.New("Error: No packages found in this path..")
	stages := commandStages{afterSelect: func(s selection.Result) selection.Result {
		return selection.Result{Records: records.NewSet(), Pending: pending}
	}}
	args := []string{"node", "license-checker", "--start", root, "--no-color", "--json"}
	r := runWithStages(cli.Invocation{Argv: args, Cwd: root}, &out, &stderr, newEvidenceCollector, stages)
	if r.Status != 0 || out.String() != "{}\n\n" || stderr.String() != "Found error\nError: No packages found in this path..\n" {
		t.Fatalf("status %d stdout %q stderr %q", r.Status, out.String(), stderr.String())
	}
	out.Reset()
	stderr.Reset()
	dir := t.TempDir()
	stages.afterSelect = func(s selection.Result) selection.Result {
		o := jsvalue.NewObject()
		o.Set("hasOwnProperty", jsvalue.String("value"))
		rows := records.NewSet()
		rows.Set("foo", o)
		return selection.Result{Records: rows}
	}
	args = []string{"node", "license-checker", "--start", root, "--no-color", "--files", filepath.Join(dir, "copies"), "--out", filepath.Join(dir, "report")}
	r = runWithStages(cli.Invocation{Argv: args, Cwd: root}, &out, &stderr, newEvidenceCollector, stages)
	if r.Status != 1 || out.Len() != 0 || stderr.String() != "TypeError: obj.hasOwnProperty is not a function\n" {
		t.Fatalf("status %d out %q err %q", r.Status, out.String(), stderr.String())
	}
	for _, name := range []string{"copies", "report"} {
		if _, e := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(e) {
			t.Fatal(name, e)
		}
	}
}
