package npmmanifest

import (
	"fmt"
	"regexp"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/spdx"
)

type Validation struct {
	ValidForOldPackages, ValidForNewPackages, SPDX, Unlicensed bool
	InFile, Suggestion                                         string
	Warnings                                                   []string
	Err                                                        error
}

const licenseWarning = `license should be a valid SPDX license expression (without "LicenseRef"), "UNLICENSED", or "SEE LICENSE IN <filename>"`

var fileLicense = regexp.MustCompile(`^SEE LICEN[CS]E IN (.+)$`)

func ValidateLicense(v jsvalue.Value) Validation {
	if v.Kind != jsvalue.StringKind {
		return Validation{Err: fmt.Errorf("TypeError: argument.trim is not a function")}
	}
	s := v.Text
	ast, e := spdx.Parse(s)
	if e != nil {
		if s == "UNLICENSED" || s == "UNLICENCED" {
			return Validation{ValidForOldPackages: true, ValidForNewPackages: true, Unlicensed: true}
		}
		if m := fileLicense.FindStringSubmatch(s); m != nil {
			return Validation{ValidForOldPackages: true, ValidForNewPackages: true, InFile: m[1]}
		}
		r := Validation{Warnings: []string{licenseWarning}}
		if strings.TrimSpace(s) != "" {
			x, ok, _ := spdx.Correct(s)
			if ok {
				r.Suggestion = x
				r.Warnings = append(r.Warnings, `license is similar to the valid expression "`+x+`"`)
			}
		}
		return r
	}
	var refs func(*spdx.Expression) bool
	refs = func(a *spdx.Expression) bool {
		if a == nil {
			return false
		}
		if a.License != "" {
			return strings.HasPrefix(a.License, "LicenseRef") || strings.HasPrefix(a.License, "DocumentRef")
		}
		return refs(a.Left) || refs(a.Right)
	}
	if refs(ast) {
		return Validation{SPDX: true, Warnings: []string{licenseWarning}}
	}
	return Validation{ValidForOldPackages: true, ValidForNewPackages: true, SPDX: true}
}
