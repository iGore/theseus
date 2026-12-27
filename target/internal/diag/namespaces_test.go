package diag

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestOrderedDebugOptions(t *testing.T) {
	for _, tc := range []struct {
		env  []string
		want bool
	}{
		{[]string{"DEBUG_COLORS=true", "debug_colors=false"}, false},
		{[]string{"debug_colors=false", "DEBUG_COLORS=true"}, true},
		{[]string{"DEBUG_COLORS=true"}, true},
	} {
		for i := 0; i < 100; i++ {
			n := NewNamespacesOrdered(tc.env, NewConsole(io.Discard, io.Discard, Profile{}))
			if got := n.option("colors"); got != tc.want {
				t.Fatalf("%v: %v", tc.env, got)
			}
		}
	}
}

func TestNewNamespaces(t *testing.T) {
	var out, errout bytes.Buffer
	n := NewNamespaces(Env{"DEBUG": "license-checker:log", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "0"}, NewConsole(&out, &errout, Profile{}))
	n.Scan("/scan")
	if out.String() != "license-checker:log scanning /scan\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	NewNamespaces(Env{}, NewConsole(&out, &errout, Profile{})).Scan("/scan")
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
}

func TestNamespaceErrorDateAndColor(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, tc := range []struct {
		env            Env
		prefix, suffix string
	}{
		{Env{"DEBUG": "license-checker:error", "DEBUG_HIDE_DATE": "off", "DEBUG_COLORS": "0"}, "2026-01-02T03:04:05.000Z license-checker:error ", "\n"},
		{Env{"DEBUG": "license-checker:error", "DEBUG_COLORS": "1"}, "  \x1b[34;1mlicense-checker:error \x1b[0m", " \x1b[34m+0ms\x1b[0m\n"},
	} {
		var out, stderr bytes.Buffer
		n := NewNamespaces(tc.env, NewConsole(&out, &stderr, Profile{}))
		n.clock = func() time.Time { return now }
		n.Error(errors.New("broken"))
		if out.Len() != 0 || !strings.HasPrefix(stderr.String(), tc.prefix) || !strings.HasSuffix(stderr.String(), tc.suffix) {
			t.Fatalf("stdout=%q stderr=%q", out.String(), stderr.String())
		}
	}
}

func TestNamespaceErrorElapsedAndMultiline(t *testing.T) {
	var out, stderr bytes.Buffer
	n := NewNamespaces(Env{"DEBUG": "license-checker:error", "DEBUG_COLORS": "1"}, NewConsole(&out, &stderr, Profile{}))
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	n.clock = func() time.Time { return now }
	n.Error(errors.New("first"))
	stderr.Reset()
	now = now.Add(1500 * time.Millisecond)
	n.Error(errors.New("one\ntwo"))
	prefix := "  \x1b[34;1mlicense-checker:error \x1b[0m"
	if got := stderr.String(); !strings.HasPrefix(got, prefix) || !strings.Contains(got, "\n"+prefix+"two") || !strings.HasSuffix(got, " \x1b[34m+2s\x1b[0m\n") {
		t.Fatal(got)
	}
}

func TestNamespacesScan(t *testing.T) {
	var out bytes.Buffer
	n := NewNamespaces(Env{"DEBUG": "license-checker:*", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "0"}, NewConsole(&out, &out, Profile{}))
	n.Scan("/scan")
	if out.String() != "license-checker:log scanning /scan\n" {
		t.Fatal(out.String())
	}
}

func TestNamespaceIndependentEnablement(t *testing.T) {
	for _, c := range []struct {
		debug        string
		log, failure bool
	}{
		{"license-checker:error", false, true}, {"license-checker:log", true, false}, {"license-checker:*,-license-checker:error", true, false}, {"-license-checker:error,license-checker:*", true, false},
		{"unused\flicense-checker:error", false, true}, {"unused\ufefflicense-checker:error", false, true}, {"unused\u0085license-checker:error", false, false},
	} {
		n := NewNamespaces(Env{"DEBUG": c.debug}, NewConsole(io.Discard, io.Discard, Profile{}))
		if n.enabled != c.log || n.errorEnabled != c.failure {
			t.Errorf("%q: log=%v error=%v", c.debug, n.enabled, n.errorEnabled)
		}
	}
}

func TestNamespaceError(t *testing.T) {
	for _, c := range []struct{ debug, want string }{{"license-checker:error", "license-checker:error Error: broken\n"}, {"license-checker:log", ""}, {"license-checker:*,-license-checker:error", ""}} {
		var stdout, stderr bytes.Buffer
		n := NewNamespaces(Env{"DEBUG": c.debug, "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "0"}, NewConsole(&stdout, &stderr, Profile{}))
		n.Error(errors.New("broken"))
		if stdout.String() != "" || stderr.String() != c.want {
			t.Errorf("%q: stdout %q stderr %q", c.debug, stdout.String(), stderr.String())
		}
	}
}

func TestNamespaceErrorExactHeading(t *testing.T) {
	for _, tc := range []struct {
		env  Env
		want string
	}{
		{Env{"DEBUG": "license-checker:error", "DEBUG_HIDE_DATE": "1", "DEBUG_COLORS": "0"}, "license-checker:error Error: broken\n"},
		{Env{"DEBUG": "license-checker:error", "DEBUG_COLORS": "0"}, "2026-01-02T03:04:05.000Z license-checker:error Error: broken\n"},
		{Env{"DEBUG": "license-checker:error", "DEBUG_COLORS": "1"}, "  \x1b[34;1mlicense-checker:error \x1b[0mError: broken \x1b[34m+0ms\x1b[0m\n"},
	} {
		var out, stderr bytes.Buffer
		n := NewNamespaces(tc.env, NewConsole(&out, &stderr, Profile{}))
		n.clock = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
		n.Error(errors.New("broken"))
		if out.Len() != 0 || stderr.String() != tc.want {
			t.Fatalf("%q %q", out.String(), stderr.String())
		}
	}
}

func TestNamespaceColorsTTYFallback(t *testing.T) {
	for _, tc := range []struct {
		env       Env
		tty, want bool
	}{
		{Env{}, true, true}, {Env{}, false, false}, {Env{"DEBUG_COLORS": "0"}, true, false}, {Env{"DEBUG_COLORS": "1"}, false, true},
	} {
		n := NewNamespaces(tc.env, NewConsole(io.Discard, io.Discard, Profile{}), tc.tty)
		if got := n.option("colors"); got != tc.want {
			t.Fatalf("%v %v => %v", tc.env, tc.tty, got)
		}
	}
}
