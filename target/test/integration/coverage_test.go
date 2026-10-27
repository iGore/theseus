package integration

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// This ledger checks accounting and keeps audited owner-test links live. It is
// not a substitute for executing those tests, nor proof of arbitrary JS parity.
// coverage.json's historical runtime limitations remain compatible obligations.
func TestAcceptanceSeamAccounting(t *testing.T) {
	_, m := loadFixtureManifest(t)
	selection := map[string]bool{
		"M-onlyunknown": true, "M-unknown": true, "M-exclude": true,
		"M-whitelist": true, "M-blacklist-replaces": true,
		"M-private-filter": true, "M-empty-after-filter": true,
	}
	counts := map[string]int{}
	for _, c := range m.Cases {
		seam := "render"
		switch {
		case strings.HasPrefix(c.ID, "P-"):
			seam = "normalized-node producer"
			if c.NormalizedNode == "" || c.TreeManifest == "" {
				t.Fatalf("%s lacks producing inputs", c.ID)
			}
		case c.InstalledTree != "":
			seam = "installed CLI"
		case selection[c.ID]:
			seam = "selection producer"
			if c.SelectionInputRecords == "" {
				t.Fatalf("%s lacks selection input", c.ID)
			}
		}
		for _, mode := range []string{"tree", "json", "csv", "markdown", "summary"} {
			if _, ok := c.Files[mode+".report"]; ok {
				counts[seam]++
				t.Logf("%s/%s: %s -> cases/%s/expected/%s.{report,stdout,stderr}", c.ID, mode, seam, c.ID, mode)
			} else {
				counts["structural"]++
			}
		}
	}
	for seam, want := range map[string]int{
		"normalized-node producer": 75, "installed CLI": 25,
		"selection producer": 35, "render": 44, "structural": 6,
	} {
		if counts[seam] != want {
			t.Errorf("%s = %d, want %d", seam, counts[seam], want)
		}
	}
}

func TestCoverageLimitationsOwnerLinks(t *testing.T) {
	root := fixtureRoot(t)
	var coverage struct {
		Flags map[string]struct {
			Fixtures    string `json:"fixtures"`
			Limitation  string `json:"limitationsOrAdditionalAssertions"`
			Conformance string `json:"conformance"`
		} `json:"flags"`
		RuntimeLimitations []string `json:"runtimeLimitations"`
	}
	readFixtureJSON(t, root, "coverage.json", &coverage)
	if len(coverage.Flags) != 25 || len(coverage.RuntimeLimitations) != 3 {
		t.Fatal("coverage inventory changed; audit required")
	}
	for name, f := range coverage.Flags {
		if f.Fixtures == "" || f.Limitation == "" || f.Conformance != "compatible" {
			t.Errorf("%s lost fixture/limitation/conformance declaration", name)
		}
	}
	// Full selected profiles supplement compact fixtures. Links intentionally
	// include raw manifest envelopes, complete data inventories and lifetime/Stack.
	links := map[string][]string{
		"test/integration/callable_matrix_test.go":      {"TestCallableProducingAndRenderDeliveryMatrix"},
		"test/integration/invocation_test.go":           {"TestExecutableInstalled25GoldenCells", "TestExecutableInvocationGoldens"},
		"test/integration/selection_acceptance_test.go": {"TestSelectionProducing35ModeCells"},
		"internal/render/manifest_test.go":              {"TestManifest179"},
		"internal/render/structural_test.go":            {"TestSixStructuralCells"},
		"internal/args/inputs_test.go":                  {"TestInputsAllSchemaAndIdentity"},
		"internal/args/compatibility_test.go":           {"TestEveryBooleanExplicitLiterals", "TestIsolationAndCookedExactHas"},
		"internal/installed/assets_test.go":             {"TestFullProfileAssetCertification"},
		"internal/installed/certification_test.go":      {"TestRemainingRawReadAndFixerCategories", "TestExtrasFailureTimingMatrix"},
		"internal/installed/full_profile_test.go":       {"TestFullProfileDependencyContainersAndWarnings", "TestFullProfileWarningSerializationAndBoxedProperties"},
		"internal/installed/envelope_test.go":           {"TestRawManifestEnvelopes", "TestManifestCopyObjectPropertiesAndSparseArrays", "TestRawChildEnvelopeAndFailedChildArray"},
		"internal/installed/logical_test.go":            {"TestHoistedSharedCycle", "TestOptionalPeerDevAndRepeated"},
		"internal/installed/coverage_test.go":           {"TestNormalizerWarningProductionCoverage"},
		"internal/npmsemver/grammar_test.go":            {"TestGrammarProductionBoundaries"},
		"internal/spdxcompat/parse_test.go":             {"TestEverySelectedIdentifier", "TestSelectedGrammar"},
		"internal/spdxcompat/correct_test.go":           {"TestOrderedCorrectionInventory", "TestCompleteRangeInventory", "TestSatisfactionProfile"},
		"internal/spdxcompat/notice_test.go":            {"TestDistributionLicenseAndNoticeIntegrity"},
		"internal/customformat/config_test.go":          {"TestLoadAnyJSONAndErrorValues", "TestProjectionTypesIdentityAndOrder"},
		"internal/orderedjson/decode_test.go":           {"TestDecodeUTF16AndInvalidUTF8"},
		"internal/render/render_test.go":                {"TestTreeIdentity", "TestSummaryOrdinaryObjects"},
		"internal/style/detect_test.go":                 {"TestDetectionPrecedenceAndPlatform"},
		"internal/deliver/structural_test.go":           {"TestPartialReportEffectsAndTypedErrors"},
		"internal/diagnostic/debug_test.go":             {"TestDebugSelectorsAndRouting", "TestTTYDefaultsAndBothStreams"},
		"internal/legacy/stack_test.go":                 {"TestDeferredDoneOriginalArgsResultsAndRepeatedCallback", "TestSparseRepeatedAndTerminal"},
		"checker_test.go":                               {"TestPublicLinkLifecycleAndSnapshot", "TestPublicStackSparseAndRepeated"},
	}
	target := filepath.Clean(filepath.Join(root, "../../../target"))
	for file, names := range links {
		t.Run(file, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(target, file), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			found := map[string]bool{}
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
					found[fn.Name.Name] = true
				}
			}
			for _, name := range names {
				if !found[name] {
					t.Errorf("audited owner test %s missing", name)
				}
			}
		})
	}
}
