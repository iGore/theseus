package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/policy"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
	"time"
)

func TestPolicyRealisticSelection(t *testing.T) {
	dir := f006Fixture(t)
	opts := jsvalue.NewObject()
	opts.Set("start", jsvalue.NewValue(dir))
	opts.Set("relativeLicensePath", jsvalue.NewValue(true))
	opts.Set("customPath", jsvalue.NewValue(filepath.Join(dir, "format.json")))
	format, has := loadFormat(opts, os.ReadFile)
	project := records.ProjectOptions{CustomFormatValue: format, HasCustomFormat: has}
	stages := newLicenseStages()
	rs, callback, fatal := scanInstalled(context.Background(), opts, project, stages, nil)
	if fatal != nil || callback != nil || len(rs) != 13 {
		t.Fatalf("records=%d callback=%v fatal=%v", len(rs), callback, fatal)
	}
	table := &records.Table{Records: rs}
	if rs[0].ID != "alpha@1.0.0" || policy.LicenseValue(rs[0]).Data != "MIT OR ISC" || policy.DenyMatches(policy.LicenseValue(rs[0]), "MIT") {
		t.Fatal("alpha should pass the exact MIT deny match", rs[0])
	}
	out := selection.Outcome{Table: table}
	before := append([]records.Record(nil), rs...)
	for _, c := range []struct{ allow, deny, want string }{{"", "MIT", "Found license defined by the --failOn flag: \"MIT\". Exiting.\n"}, {"MIT", "", "Package \"deep@1.0.0\" is licensed under \"BSD-3-Clause\" which is not permitted by the --onlyAllow flag. Exiting.\n"}, {"", "not-a-license", ""}} {
		p, e := policy.Prepare(jsvalue.NewValue(c.allow), jsvalue.NewValue(c.deny))
		if e != nil {
			t.Fatal(e)
		}
		got, r, e := policy.Enforce(out, p)
		if e != nil || got.Table != table || !reflect.DeepEqual(rs, before) {
			t.Fatal(got, r, e)
		}
		if c.want == "" && r != nil || c.want != "" && (r == nil || r.Diagnostic != c.want) {
			t.Fatal(r)
		}
	}
	opts.Set("packages", jsvalue.NewValue("app@1.0.0"))
	filtered, cb, fatal := scanInstalled(context.Background(), opts, project, stages, nil)
	if fatal != nil || cb != nil || len(filtered) != 1 || filtered[0].ID != "app@1.0.0" {
		t.Fatal(filtered, cb, fatal)
	}
	ft := &records.Table{Records: filtered}
	filteredBefore := append([]records.Field(nil), filtered[0].Fields...)
	p, _ := policy.Prepare(jsvalue.Undefined, jsvalue.NewValue("MIT,ISC"))
	got, r, e := policy.Enforce(selection.Outcome{Table: ft}, p)
	if e != nil || r != nil || got.Table != ft || !reflect.DeepEqual(filtered[0].Fields, filteredBefore) {
		t.Fatal(got, r, e)
	}
	broken := errors.New("broken")
	calls := []string{}
	policy.CompletePolicy(selection.Outcome{Table: table, CallbackErr: broken}, func(e error) {
		if e != broken {
			t.Fatal(e)
		}
		calls = append(calls, "debug")
	}, func(e error, got *records.Table) {
		if e != broken || got != table {
			t.Fatal(e, got)
		}
		calls = append(calls, "callback")
	})
	if !reflect.DeepEqual(calls, []string{"debug", "callback"}) {
		t.Fatal(calls)
	}
	opts.Set("exclude", jsvalue.NewValue(","))
	_, _, fatal = scanInstalled(context.Background(), opts, project, stages, nil)
	if fatal == nil {
		t.Fatal("expected fatal selection error")
	}
}

func TestF008ExecutableDebugFormatting(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", bin, ".")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	dir := t.TempDir()
	for _, colors := range []string{"0", "1"} {
		cmd := exec.Command(bin, "--start", dir, "--json", "--failOn", "MIT", "--no-color")
		cmd.Env = append(os.Environ(), "DEBUG=unused\flicense-checker:error", "DEBUG_HIDE_DATE=off", "DEBUG_COLORS="+colors, "DEBUG_NOPT=", "NOPT_DEBUG=", "FORCE_COLOR=0")
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		before := time.Now().UTC()
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		after := time.Now().UTC()
		if out.String() != "{}\n\n" {
			t.Fatal(out.String())
		}
		got := stderr.String()
		if colors == "0" {
			if len(got) < 25 {
				t.Fatal(got)
			}
			stamp, err := time.Parse("2006-01-02T15:04:05.000Z", got[:24])
			if err != nil || stamp.Before(before.Truncate(time.Millisecond)) || stamp.After(after) || !strings.HasPrefix(got[24:], " license-checker:error ") {
				t.Fatal(got, err)
			}
		} else if !strings.HasPrefix(got, "  \x1b[34;1mlicense-checker:error \x1b[0m") || !strings.Contains(got, " \x1b[34m+0ms\x1b[0m\nFound error\n") {
			t.Fatal(got)
		}
	}
}

func TestF008ExecutableExamples(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", bin, ".")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	dir := f006Fixture(t)
	base := []string{"--start", dir, "--json", "--no-color", "--relativeLicensePath", "--customPath", filepath.Join(dir, "format.json")}
	json := "{\n  \"app@1.0.0\": {\n    \"licenses\": \"MIT\",\n    \"description\": \"Root application\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": " + strconv.Quote(dir) + "\n  }\n}\n\n"
	warning := func(flag string) string {
		return "Warning: As of v17 the --" + flag + " argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"
	}
	tests := []struct {
		args           []string
		stdout, stderr string
		status         int
	}{
		{[]string{"--failOn", "MIT", "--onlyAllow", "ISC"}, "", "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n", 1},
		{[]string{"--failOn", "MIT"}, "", "Found license defined by the --failOn flag: \"MIT\". Exiting.\n", 1},
		{[]string{"--onlyAllow", "MIT"}, "", "Package \"deep@1.0.0\" is licensed under \"BSD-3-Clause\" which is not permitted by the --onlyAllow flag. Exiting.\n", 1},
		{[]string{"--onlyAllow", "MIT,ISC"}, "", warning("onlyAllow") + "Package \"alpha@1.0.0\" is licensed under \"MIT OR ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n", 1},
		{[]string{"--packages", "app@1.0.0", "--failOn", "MIT,ISC"}, json, warning("failOn"), 0},
		{[]string{"--packages", "app@1.0.0", "--onlyAllow", " ; "}, json, "", 0},
		{[]string{"--packages", "app@1.0.0", "--onlyAllow", "ISC"}, "", "Package \"app@1.0.0\" is licensed under \"MIT\" which is not permitted by the --onlyAllow flag. Exiting.\n", 1},
		{[]string{"--help", "--failOn", "MIT", "--onlyAllow", "ISC"}, "", helpText, 0},
	}
	for _, tt := range tests {
		cmd := exec.Command(bin, append(append([]string{}, base...), tt.args...)...)
		cmd.Env = append(os.Environ(), "DEBUG=", "FORCE_COLOR=0")
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		err := cmd.Run()
		status := 0
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			status = exit.ExitCode()
		}
		if out.String() != tt.stdout || stderr.String() != tt.stderr || status != tt.status {
			t.Errorf("%v: stdout %q stderr %q status %d; want %q %q %d", tt.args, out.String(), stderr.String(), status, tt.stdout, tt.stderr, tt.status)
		}
	}
}

func TestF008EmptyDirectoryExecutable(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "license-checker")
	build := exec.Command("go", "build", "-o", bin, ".")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	dir := t.TempDir()
	for _, c := range []struct{ debug, stderr string }{{"", "Found error\nError: No packages found in this path..\n"}, {"license-checker:error", "license-checker:error Error: No packages found in this path..\nFound error\nError: No packages found in this path..\n"}} {
		cmd := exec.Command(bin, "--start", dir, "--json", "--failOn", "MIT", "--no-color")
		cmd.Env = append(os.Environ(), "DEBUG="+c.debug, "DEBUG_HIDE_DATE=1", "DEBUG_COLORS=0", "FORCE_COLOR=0")
		var out, stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil || out.String() != "{}\n\n" || stderr.String() != c.stderr {
			t.Errorf("debug=%q stdout=%q stderr=%q err=%v", c.debug, out.String(), stderr.String(), err)
		}
	}
}
