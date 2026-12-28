package diag

import "testing"

func TestNamespaceEnabled(t *testing.T) {
	if NamespaceEnabled("license-checker:*,-license-checker:log", "license-checker:log") || !NamespaceEnabled("license-checker:*", "license-checker:log") {
		t.Fatal("wrong namespace")
	}
}
