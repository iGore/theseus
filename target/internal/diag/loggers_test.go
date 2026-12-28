package diag

import (
	"bytes"
	"testing"
)

func TestNewLoggers(t *testing.T) {
	var out, err bytes.Buffer
	l := NewLoggers(Config{Stdout: &out, Stderr: &err})
	if l.AppEnabled || l.RDSEnabled {
		t.Fatal("enabled")
	}
	l = NewLoggers(Config{Env: map[string]string{"DEBUG": "license-checker:log", "NODE_DEBUG": "rds"}, Stdout: &out, Stderr: &err})
	if !l.AppEnabled || !l.RDSEnabled || l.ResolverEnabled {
		t.Fatal("independent namespaces")
	}
}
func TestScanning(t *testing.T) {
	var out bytes.Buffer
	l := NewLoggers(Config{Env: map[string]string{"DEBUG": "license-checker:log", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "no"}, Stdout: &out})
	l.Scanning("/audit/desk")
	if out.String() != "license-checker:log scanning /audit/desk\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	NewLoggers(Config{Stdout: &out}).Scanning("/audit/desk")
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
}
func TestMismatch(t *testing.T) {
	var out bytes.Buffer
	l := NewLoggers(Config{Env: map[string]string{"DEBUG": "license-checker:log", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "no"}, Stdout: &out})
	l.Mismatch("/audit/desk/node_modules/@team/a", "b", "2.x", "/audit/desk/node_modules/b", "1.0.0")
	want := "license-checker:log unmet dependency /audit/desk/node_modules/@team/a requires b@'2.x' but will load\n/audit/desk/node_modules/b,\nwhich is version 1.0.0\n"
	if out.String() != want {
		t.Fatal(out.String())
	}
}
func TestResolver(t *testing.T) {
	var out bytes.Buffer
	l := NewLoggers(Config{Env: map[string]string{"NODE_DEBUG": "read-installed"}, PID: 123, Stderr: &out})
	l.Resolver("realpath(%j) = %j", "/audit/desk", "/audit/desk")
	if out.String() != "READ-INSTALLED 123: realpath(\"/audit/desk\") = \"/audit/desk\"\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	NewLoggers(Config{Stderr: &out}).Resolver("x")
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
}
func TestRDS(t *testing.T) {
	var out bytes.Buffer
	l := NewLoggers(Config{Env: map[string]string{"NODE_DEBUG": "rds"}, PID: 123, Stderr: &out})
	l.RDS("dir=%j, kids=%j", "/audit/desk/node_modules", []string{})
	l.RDS("scopes=%j", []string{})
	want := "RDS 123: dir=\"/audit/desk/node_modules\", kids=[]\nRDS 123: scopes=[]\n"
	if out.String() != want {
		t.Fatal(out.String())
	}
	out.Reset()
	NewLoggers(Config{Stderr: &out}).RDS("x")
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
}
func TestOrderedDebugOptions(t *testing.T) {
	for _, tc := range []struct {
		env    []string
		colors bool
	}{{[]string{"DEBUG_COLORS=no", "debug_colors=yes"}, true}, {[]string{"debug_colors=yes", "DEBUG_COLORS=no"}, false}} {
		for i := 0; i < 30; i++ {
			l := NewLoggers(Config{Env: map[string]string{"DEBUG_COLORS": "no", "debug_colors": "yes"}, EnvOrder: tc.env})
			if l.colors != tc.colors {
				t.Fatalf("%v: %v", tc.env, l.colors)
			}
		}
	}
}
