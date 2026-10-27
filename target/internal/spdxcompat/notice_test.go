package spdxcompat

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestDistributionLicenseAndNoticeIntegrity(t *testing.T) {
	b, err := os.ReadFile("policydata/LICENSE.apache-2.0")
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30" {
		t.Fatalf("upstream Apache license bytes: %s", got)
	}
	for _, tt := range []struct {
		path    string
		markers []string
	}{
		{"data/NOTICE.txt", []string{"spdx-expression-parse 3.0.0", "spdx-license-ids 3.0.0", "spdx-exceptions 2.1.0", "CC-BY-3.0", "CC0-1.0"}},
		{"policydata/NOTICE.txt", []string{"spdx-correct@3.0.0", "spdx-satisfies@4.0.0", "spdx-compare@1.0.0", "spdx-ranges@2.0.0", "CC-BY-3.0", "MIT License"}},
	} {
		b, err := os.ReadFile(tt.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range tt.markers {
			if !strings.Contains(string(b), m) {
				t.Errorf("%s lacks %s", tt.path, m)
			}
		}
	}
}
