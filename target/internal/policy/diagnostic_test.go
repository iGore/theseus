package policy

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestDenyDiagnostic(t *testing.T) {
	for _, c := range []struct {
		v    any
		want string
	}{{"MIT", "Found license defined by the --failOn flag: \"MIT\". Exiting.\n"}, {[]any{"MIT", "ISC"}, "Found license defined by the --failOn flag: \"MIT,ISC\". Exiting.\n"}, {"a\"b", "Found license defined by the --failOn flag: \"a\"b\". Exiting.\n"}} {
		if got := DenyDiagnostic(jsvalue.NewValue(c.v)); got != c.want {
			t.Fatalf("%q", got)
		}
	}
}
func TestAllowDiagnostic(t *testing.T) {
	for _, c := range []struct {
		v    any
		want string
	}{{[]any{"MIT", "ISC"}, "Package \"a@1\" is licensed under \"MIT,ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"}, {"MIT OR ISC", "Package \"a@1\" is licensed under \"MIT OR ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"}} {
		if got := AllowDiagnostic("a@1", jsvalue.NewValue(c.v)); got != c.want {
			t.Fatal(got)
		}
	}
}
func TestConflictDiagnostic(t *testing.T) {
	if got := ConflictDiagnostic(); got != "--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n" {
		t.Fatal(got)
	}
}
func TestCommaWarning(t *testing.T) {
	for _, flag := range []string{"failOn", "onlyAllow"} {
		want := "Warning: As of v17 the --" + flag + " argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"
		if got := CommaWarning(flag); got != want {
			t.Fatal(got)
		}
	}
}
