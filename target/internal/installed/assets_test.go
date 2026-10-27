package installed

import (
	"os"
	"strings"
	"testing"
)

// The independent hashes in these tests were extracted from pinned static
// upstream tables, not serialized from the target. All entries (not samples)
// participate in the ordered NUL-delimited hashes.
func TestFullProfileAssetCertification(t *testing.T) {
	t.Run("27-core-19-top-2-bugs-2-scripts-27-warnings", TestCompleteSelectedData)
	t.Run("8-defaults-15-host-overrides", TestHostedCompleteTemplateContent)
	if Profile != "static-compat-v1: read-installed@4.0.3 read-package-json@2.0.0 normalize-package-data@2.0.0 hosted-git-info@2.1.4 readdir-scoped-modules@1.0.0 glob@5.0.3 semver@5.5.0" {
		t.Fatal("profile drift")
	}
	notice, err := os.ReadFile("../../THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"BSD-2-Clause", "Meryn Stol", "Rebecca Turner", "BSD-3-Clause", "minimatch 2.0.1", "brace-expansion 1.0.0", "balanced-match 0.2.0", "concat-map 0.0.0", "fb35c1215330b02051206f071c1b5976572fc4b23abbb37159e6adf016d61ea5"} {
		if !strings.Contains(string(notice), s) {
			t.Errorf("missing attribution/provenance %s", s)
		}
	}
}
