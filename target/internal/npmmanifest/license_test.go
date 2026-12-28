package npmmanifest

import (
	"testing"
	"theseus/license-checker/internal/jsvalue"
)

func TestValidateLicense(t *testing.T) {
	v := ValidateLicense(jsvalue.String("Apache"))
	if v.ValidForNewPackages || v.Suggestion != "Apache-2.0" {
		t.Fatal(v)
	}
	if !ValidateLicense(jsvalue.String("MIT")).ValidForNewPackages {
		t.Fatal("MIT")
	}
	if !ValidateLicense(jsvalue.String("UNLICENCED")).Unlicensed {
		t.Fatal("unlicensed")
	}
	if ValidateLicense(jsvalue.String("LicenseRef-foo")).ValidForNewPackages {
		t.Fatal("ref")
	}
}
