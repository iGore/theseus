package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
)

func TestParsedExecutable(t *testing.T) {
	dir := t.TempDir()
	createRealisticFixture(t, dir)
	bin := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", bin, "./cmd/license-checker")
	build.Dir = "../.."
	if data, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, data)
	}
	home, homeErr := nativeHome(nil, os.Geteuid(), user.LookupId)
	if homeErr != nil {
		t.Fatalf("effective-UID home: %v", homeErr)
	}
	relative, relativeErr := filepath.Rel(home, filepath.Join(dir, "format.json"))
	if relativeErr != nil {
		t.Fatal(relativeErr)
	}
	for _, tt := range []struct {
		args   []string
		status int
		stderr string
		stdout string
	}{
		{[]string{"--start", dir, "--json", "--relativeLicensePath", "--customPath", dir + "/format.json"}, 0, "", realisticExpected(t, dir)},
		{[]string{"--start", dir, "--json", "--relativeLicensePath", "--customPath", "~/" + relative}, 0, "", realisticExpected(t, dir)},
		{[]string{"-hv=false", "pos", "---", "--json"}, 0, helpText, ""},
		{[]string{"--no-h", "--version"}, 1, versionText, ""},
	} {
		cmd := exec.Command(bin, tt.args...)
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0"}
		var out, errout bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errout
		err := cmd.Run()
		status := 0
		if err != nil {
			if e, ok := err.(*exec.ExitError); ok {
				status = e.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if status != tt.status || out.String() != tt.stdout || errout.String() != tt.stderr {
			t.Fatalf("%v: %d %q %q", tt.args, status, out.String(), errout.String())
		}
	}
	account, err := user.LookupId(strconv.Itoa(os.Geteuid()))
	if err != nil {
		t.Fatalf("effective account: %v", err)
	}
	tempHome := t.TempDir()
	for _, tt := range []struct {
		name, home string
		set        bool
	}{
		{"environment", tempHome, true}, {"effective-uid", account.HomeDir, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(bin, "--customPath", "~/format.json", "--help")
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "FORCE_COLOR=0", "DEBUG_NOPT=1"}
			if tt.set {
				cmd.Env = append(cmd.Env, "HOME="+tt.home)
			}
			var out, errout bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &errout
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v stderr %q", err, errout.String())
			}
			expected := filepath.Join(tt.home, "format.json")
			validated := false
			for _, line := range strings.Split(errout.String(), "\n") {
				if strings.HasPrefix(line, "validated val ") && strings.Contains(line, expected) {
					validated = true
					break
				}
			}
			if out.Len() != 0 || !strings.HasSuffix(errout.String(), helpText) || !validated {
				t.Fatalf("stdout %q stderr %q; expected path %q", out.String(), errout.String(), expected)
			}
		})
	}
}

func literalEarlyFlags(args []string) (help, version bool) {
	for _, arg := range args {
		switch arg {
		case "--help", "-h":
			help = true
		case "--version", "-v":
			version = true
		}
	}
	return
}

func TestParseInvocation(t *testing.T) {
	var out, err bytes.Buffer
	o := parseInvocation([]string{"--start", "/scan", "--json", "--relativeLicensePath", "--customPath", "/scan/format.json"}, "/scan", nil, false, &out, &err, diag.Profile{Depth: -1})
	if keys := o.OwnKeys(); !reflect.DeepEqual(keys, []string{"start", "json", "relativeLicensePath", "customPath", "color", "direct"}) {
		t.Fatalf("realistic keys %v", keys)
	}
	for _, tt := range []struct {
		k string
		v any
	}{{"start", "/scan"}, {"json", true}, {"relativeLicensePath", true}, {"customPath", "/scan/format.json"}, {"color", false}, {"direct", math.Inf(1)}} {
		v, _ := o.Get(tt.k)
		if v != jsvalue.NewValue(tt.v) {
			t.Fatalf("%s %v", tt.k, v)
		}
	}
	if out.Len() != 0 || err.Len() != 0 {
		t.Fatal("unexpected output")
	}
	o = parseInvocation([]string{"--no-json", "false", "--csvComponentPrefix=", "unbound"}, "/scan", nil, false, &out, &err, diag.Profile{Depth: -1})
	if keys := o.OwnKeys(); !reflect.DeepEqual(keys, []string{"json", "csvComponentPrefix", "color", "start", "relativeLicensePath", "direct"}) {
		t.Fatalf("keys %v", keys)
	}
	if v, _ := o.Get("json"); v != jsvalue.NewValue(true) {
		t.Fatal(v)
	}
	if v, _ := o.Get("csvComponentPrefix"); v != jsvalue.NewValue("") {
		t.Fatal(v)
	}
	err.Reset()
	parseInvocation(nil, "/scan", map[string]string{"DEBUG_NOPT": "1"}, false, &out, &err, diag.Profile{Depth: -1})
	if err.String() != "[Object] [Object] [Array] 2\nparse [] {} []\n" {
		t.Fatal(err.String())
	}
	out.Reset()
	err.Reset()
	if status := run([]string{"--no-h", "--version"}, &out, &err); status != 1 || out.Len() != 0 || err.String() != versionText {
		t.Fatalf("%d %q %q", status, out.String(), err.String())
	}
}

func TestParseInvocationNativeHome(t *testing.T) {
	var out, errout bytes.Buffer
	env := map[string]string{"HOME": "/Users/environment"}
	o := parseInvocationWithHome([]string{"--customPath", "~/format.json"}, "/scan", env, false, &out, &errout, diag.Profile{Depth: -1}, func() (string, error) { return "/Users/native", nil })
	if v, _ := o.Get("customPath"); v != jsvalue.NewValue("/Users/native/format.json") {
		t.Fatal(v)
	}
	o = parseInvocationWithHome([]string{"--json"}, "/scan", env, false, &out, &errout, diag.Profile{Depth: -1}, func() (string, error) { return "/Users/native", nil })
	if v, _ := o.Get("json"); v != jsvalue.NewValue(true) {
		t.Fatal(v)
	}
	if v, _ := o.Get("color"); v != jsvalue.NewValue(false) {
		t.Fatal(v)
	}
	if out.Len() != 0 || errout.Len() != 0 {
		t.Fatalf("%q %q", out.String(), errout.String())
	}
}

func TestParseInvocationLookupPrecedence(t *testing.T) {
	var out, errout bytes.Buffer
	calls := 0
	lookup := func(id string) (*user.User, error) {
		calls++
		if id != "501" {
			t.Fatalf("id %q", id)
		}
		return &user.User{HomeDir: "/Users/native"}, nil
	}
	parse := func(env map[string]string) *jsvalue.Object {
		return parseInvocationWithLookup([]string{"--customPath", "~/format.json"}, "/scan", env, false, &out, &errout, diag.Profile{Depth: -1}, 501, lookup)
	}
	o := parse(map[string]string{"HOME": "/Users/environment"})
	if v, _ := o.Get("customPath"); v != jsvalue.NewValue("/Users/environment/format.json") || calls != 0 {
		t.Fatalf("%v calls=%d", v, calls)
	}
	o = parse(map[string]string{})
	if v, _ := o.Get("customPath"); v != jsvalue.NewValue("/Users/native/format.json") || calls != 1 {
		t.Fatalf("%v calls=%d", v, calls)
	}
	o = parseInvocationWithLookup([]string{"--json"}, "/scan", nil, false, &out, &errout, diag.Profile{Depth: -1}, 501, lookup)
	if v, _ := o.Get("json"); v != jsvalue.NewValue(true) {
		t.Fatal(v)
	}
	if v, _ := o.Get("color"); v != jsvalue.NewValue(false) {
		t.Fatal(v)
	}
	if out.Len() != 0 || errout.Len() != 0 {
		t.Fatalf("%q %q", out.String(), errout.String())
	}
	defer func() {
		r := recover()
		if e, ok := r.(error); !ok || e.Error() != "no account" {
			t.Fatalf("expected native error, got %v", r)
		}
	}()
	parseInvocationWithLookup([]string{"--customPath", "~/format.json"}, "/scan", map[string]string{"USER": "bob"}, false, &out, &errout, diag.Profile{Depth: -1}, 501, func(string) (*user.User, error) { return nil, errors.New("no account") })
}
