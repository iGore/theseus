# F-005 Current Integration Audit — 2026-10-27

Current evidence supersedes all earlier missing-integration prose below.
Acceptance is static-compat-v1; no historical parity or workflow completion claim.

## 1. Implementation Scope

Real policy methods are wired separately into scan and CLI. Added
integration/selection_acceptance_test.go: real NormalizeRecord/KeepUnknown/
ApplyRestrictions produces all seven M maps before 35 mode byte comparisons.
Added policy_state_test.go: repeated same/new Checker scans prove callable failOn
priority, later-empty without fabricated CallbackErr and no leaked prepared state.
Consolidated distribution notices and added full upstream Apache-2.0 license
(11358 bytes, SHA256 cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30),
protected by TestDistributionLicenseAndNoticeIntegrity. No fixture edits.

## 2. Build Steps

Read actual correction/comparison/satisfaction and selector tests, full selected
inventories, scan timing/error contracts and CLI wiring; inspect fixture manifests;
add missing producer-to-render/delivery and public-state tests; complete license
distribution; rerun targeted/canonical checks and bounded target-only fuzzing.

## 3. Test Evidence / Algorithm Traceability

| SPEC algorithm rows | Tests / actual boundary |
|---|---|
| 0–1 preflight/preparation | TestPoliciesAndPreflightBytes; executable policy diagnostic goldens; TestPublicPolicyStateNeverLeaksBetweenScans |
| 2–6 flatten/tokenize/sorted normalize/unknown/empty | scan.TestCoordinatorExactOrderAndUTF16, TestCoordinatorErrorAndEmptyChannels, TestRealTokenizerNormalizationPolicyAndConfig |
| 7–8 correction partition/exclude/fallback | TestExclusion, TestExclusionTraceAndInternalStar, TestTokenize, FuzzExcludeTokenizer |
| 9–11 whitelist/blacklist/private | TestUnknownAndRestrictions, TestRestrictionOrderAndState; producing M fixtures; actual P-006 private normalization |
| 12–13 enforcement/callback/terminal | TestPolicyFailureAndLiteralColor, scan real seams, cli lifecycle/wrapped-policy/write-failure and diagnostic routing tests |
| full selected SPDX profile, not nine examples alone | TestOrderedCorrectionInventory, TestCompleteRangeInventory, TestCorrectionProfile, TestSatisfactionProfile, parser/data/notice tests |

All 22 transforms, 24 transpositions, 27 fixed/42 sole-version last-resort families,
35 complete range groups, every rank/alias relation and both-plus family are
covered by the inventory tests; all 342 active/21 deprecated/27 exception IDs
are retained. No tiny allowlist or new parser was substituted. Prior exact static
algorithm/table URL/hash inventory below remains valid.

Executed targeted policy/SPDX tests; full uncached test/race/vet/build and binary
help/version checks pass (exact commands/toolchain/pins: F001 current BUILD).
Bounded fuzz -run='^$' -parallel=2 -fuzztime=2s: FuzzExcludeTokenizer 165673 and
FuzzPolicySPDX 379 executions, no failures. These samples do not prove arbitrary
Unicode/runtime identity. Per-scan state remains local and data is immutable.

## 3a. Golden-Output Parity Evidence

| Flags | Fixture producer → five modes | Result |
|---|---|---|
| onlyunknown | M-onlyunknown | identical map + 5 report/stdout/stderr cells |
| unknown | M-unknown | identical map + 5 cells |
| exclude | M-exclude | identical map + 5 cells |
| packages | M-whitelist | identical map + 5 cells |
| packages/excludePackages | M-blacklist-replaces | identical map + 5 cells |
| excludePrivatePackages | M-private-filter | identical map + 5 cells |
| packages / later empty | M-empty-after-filter | identical map + 5 cells |
| failOn/onlyAllow/conflict | D-failOn/D-onlyAllow/D-conflict, actual policy and executable tests | identical fixed streams/status 1 |

TestProducingSelectionFixtures compares complete typed ordered maps, not rendered
echoes; TestSelectionProducing35ModeCells then composes actual results. Original
manifest report hashes/lengths are verified. Normalization allowlist for these M/D
comparisons: none (no volatile path token occurs). No ANSI/CRLF stripping, trimming,
key sorting or target-generated oracle. These are static expectations, not source
captures; renderer-only M fixtures elsewhere are not selection evidence.

## 4. Residual Risks

No remaining F005 execution tasks. F003 full selected raw-normalizer/profile and
envelope tests now pass independently, not by inference from selector fixtures.
F001's final all-nine audit records uncached/race/reference-toolchain validation,
25 installed cells/50 stdout-out invocations, fixture integrity and pending
commit/independent verification; this evidence is not a Verifier PASS.
Ranges' conflicting MIT/CC-BY-3.0 metadata is explicitly retained with both
attributions and license link; runtime Unicode/inspection remain compatible.
No source system was run/installed; maintainer differential remains out of flow.

## 5. Handoff

T024/025: real coordinator plus instrumented stage/error suites. T026/027:
seven real typed maps and new 35-cell downstream matrix. T028: independent policy
manifests plus actual CLI. T029: inventory/state/color/projected-private seams.
T030: consolidated notice and full license. T031: commands and living checklists.
No final application/phase completion decision is made by this handoff.

---
## Archived implementation checkpoints (not current status)

# F-005 Build — bounded leaf handoff

2026-10-27. **Leaf implementation available; full use case / CLI integration NOT
complete.** Acceptance profile is static-compat-v1. B-001 remains waived, not
proved/resolved; selected dependency versions are not a recovered lockfile.
No source installation/execution, Node/JS execution, fixture modification, Git
operation, staged-deletion touch, module edit, sibling code edit or delegation.

## 1. Implementation Scope

F005-owned generated files:

- `target/internal/policy/{policy,prepare,tokenize,restrictions}.go`
- `target/internal/policy/{policy,exclude,structural,selection_fixture}_test.go`
- `target/internal/spdxcompat/{correct,compare,satisfies}.go`
- `target/internal/spdxcompat/correct_test.go`
- `target/internal/spdxcompat/policydata/NOTICE.txt`

Only this use case's BUILD/TASKS/PLAN documentation was updated. Shared F004
parser, AST, constructor and `data/` remain untouched. The user permitted
policy-owned complete rule tables: all 35 range/equivalence families are in
`compare.go`; provenance is under `policydata/`. No competing parser or tiny
license whitelist was introduced. No new module dependency.

FR-001/003/004/005/007 are implemented at leaf boundaries. FR-002 consumes real
F004 `NormalizeRecord` in fixture tests. FR-006 has the required separate APIs
and terminal preparation failures, **not yet real coordinator timing proof**.
FR-008 has all seven actual producing-stage ordered-map tests; 35 composed
rendered-mode cells and real CLI termination tests remain pending.

### Exact API for F003

```go
type PreparedPolicies struct { FailOn, OnlyAllow []string }
type PreparedExclude struct { Enabled bool; Tokens []string }
type PolicyOptions struct {
    OnlyUnknown, Exclude, Packages, ExcludePackages model.Value
    ExcludePrivatePackages, FailOn, OnlyAllow model.Value
}
func OptionsFrom(*model.Object) PolicyOptions
func New(SPDX, Diagnostics) *Selector
// SPDX: Correct(model.Value)(model.Value,error), Satisfies(string,string)(bool,error)
// Diagnostics: Emit(diagnostic.Event) error
func (*Selector) Preflight(*model.Object) error
func (*Selector) PreparePolicies(*model.Object) (PreparedPolicies, error)
func (*Selector) PrepareExclude(model.Value) (PreparedExclude, error)
func (*Selector) KeepUnknown(*model.Object, model.Value) (bool, error)
func (*Selector) ApplyRestrictions(*model.Object, PreparedExclude, PolicyOptions) (*model.Object, error)
func (*Selector) Enforce(*model.Object, PreparedPolicies) error
```

Prepared slices are per-invocation, never selector state. Dependencies are
`spdxcompat.New(spdxcompat.BaselineData())` and the F008 logger. `Correct` returns
Null for uncorrectable input and a terminal Fault for invalid arguments; it does
not conflate those outcomes. Fatal policies return `*model.PolicyExit{Code:1,
Emitted:true}` only after successful emission; sink failures propagate unchanged.
No leaf receives pending resolver errors or performs callback/host process exit.

**F003 required ordering:** load/custom format → PreparePolicies → resolve →
flatten → PrepareExclude **before sort / normalize / onlyunknown / empty** →
JS-sorted keys, each NormalizeRecord immediately followed by KeepUnknown →
initial-empty error replacement → ApplyRestrictions (including partition even
with zero records) → Enforce → debug pending error → normal callback result.
Comma-only exclusion returns Type/null.map at preparation; truthy nonstring
returns Type/match. Neither can become CallbackErr. ApplyRestrictions does not
introduce another empty error. CLI Preflight belongs after early help/version;
callable construction bypasses it. F003 owns the actual coordinator; none was
duplicated here. F001 owns the eventual runnable `cmd/license-checker/main.go`.

## 2. Build Steps

1. Read mandatory SPEC/PLAN/TASKS, shared architecture, latest F003 BUILD and
   current F004/F002/F008 target APIs. Published prepared types/dependency
   interfaces first, as requested, then separately timed methods.
2. Read exact selected upstream algorithm/data assets over HTTP, never install
   or execute them. Port complete correction, comparison and satisfaction using
   the shared parser. Preserve legacy suffix predicate and GPL replacement bug.
3. Implement UTF-16 tokenizer's unusual negated class (excludes backslash, `]`,
   `[`, `^`, comma), escaped commas, JS trim and null-match failure. Partition
   remains deferred; valid/invalid are independent Correct passes. Exclusion
   retains early UNKNOWN insertion, trims last character for an internal star,
   calls Correct twice before Satisfies, and never rewrites retained licenses.
4. Implement exact package/private/onlyunknown and policy branches; test ordered
   maps, record identity, error categories, call traces, bytes and full tables.
   A first fixture-test run failed due to an incorrect relative root; corrected
   only the test path, not fixtures. Plus-only correction's terminal failure was
   identified in static source review and retained.
5. Run canonical checks and bounded Go fuzzing. No historical/live differential.

Context7 `/websites/go_dev_doc` consulted for race-detector usage (official
go.dev race detector docs). CGC `find_code(PrepareExclude,/workspace)` found no
indexed target symbol; actual target contracts were read directly. External
HTTP assets are documentary evidence, not live source execution.

### Complete dependency inventory / provenance

All URLs below use `https://unpkg.com/`. Retrieved on 2026-10-27:

| Asset | Bytes | SHA256 |
|---|---:|---|
| spdx-correct@3.0.0/index.js | 8322 | f768ea4832979241b5725b395d2bf6717c86559140a251bc3bf064d17a5bfe11 |
| spdx-satisfies@4.0.0/index.js | 2939 | e1827c2b3b8d38fbb57878449f8fd39146d22f5462dc27ed14874e657e6fdf10 |
| spdx-compare@1.0.0/index.js | 1661 | ba657aaf93a414d816286a136fb4efaa02842680d2ed59af326b66780f92b7ca |
| spdx-ranges@2.0.0/index.json | 3032 | e73cd08e3b24f3d6a699724205370c0d38e3be339a7f0c7f544421d3becf5128 |
| spdx-expression-parse@3.0.0/index.js | 143 | 108d9f96d7901b70f3cf4ea369ee2c7b3c47e28d23b9bb67a69a559831d245bf |
| same /scan.js | 2750 | d65a92ef088c04d4fba3fabe4cba7e60daa8fe0e1b802966aee56cf5bcaca52c |
| same /parse.js | 2897 | 729722ad415cdaf1048fa54e7f379bde22107d28934a58f3ad69b8e2f177b9b3 |
| spdx-license-ids@3.0.0/index.json (342 IDs) | 4853 | 48cefea0687aa6142877b567dd1ba2d93b51ad4614a54f7551de1a7aafd3300c |
| same /deprecated.json (21 IDs) | 421 | cd564167570f54997be571c2452392424f9d909754e9b7054e80041723e888c7 |
| spdx-exceptions@2.1.0/index.json (27 exceptions) | 687 | 32201c006949b5c1f5e61304ba16f9be0f6a57e8dd8eac2930e5cb89183291bd |

Independent normalized inventory hashes asserted by tests:

- 35 range families, scalar ranks wrapped as singleton arrays:
  `1faa506e3823b5065c8d66aed03faae8897b6d938a11513a00c354e741411070`.
- 24 ordered transpositions (duplicate GLP preserved):
  `9b791cda5137139245049127ace848c84c2f1c84fd0e6a42e123525b4534ffe2`.
- 27 fixed last resorts:
  `94605b19cd8449774913ccfa952e8a6e78a8d1d59ce4ed56da5a9bee41848b04`.
- 42 sole-version families from the entire 342-ID active list:
  `83de00e54f99e21ca5292462a4be2728cd429d2968f4e694cd1c01fb311695e1`.
- All 22 transforms have individual source-derived expected-output assertions.
  Every active ID is corrected; every pair/rank/equivalent alias in each family
  is compared under lt/gt/eq; all families exercise both-plus satisfaction.

Package metadata hashes (correct/satisfies/compare/ranges respectively):
`520248cb6e0a86d4f67eb74fe329fd6f829fbc369309ad2994385644c8ff6be2`,
`5a35b07cac959688f9b2a983b1e2a5f240502d8496bfdc52a9dfaf433156296d`,
`fae7c126be6196a4a5991a718312ad35b08ba2148fc41ba6c701f386eea788f7`,
`9e363fa1f8dbe05d256be2e2f7a2cf54ff885d33a3fd31a844843e26527196e0`.
Copyright Kyle E. Mitchell; correct Apache-2.0 (LICENSE hash
`cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`).
Satisfies/compare/ranges LICENSE.md share MIT text/hash
`c5ca60a739543ef97683dfa0a94773b214c86c826c76a27b8f8e6eb38148cbce`.
Ranges metadata additionally says CC-BY-3.0 / The Linux Foundation: conflicting
labels and both attributions are explicitly retained in the owned notice.
Shared distribution notice consolidation/full Apache license delivery remains
T030, not silently declared closed.

## 3. Test Evidence

Actual toolchain `go1.27.3 darwin/arm64`; canonical target module, no alternate
modfile. Module list: Masterminds/semver/v3 v3.5.0, x/sys v0.49.0, x/term v0.47.0.

| Command from target/ | Observed result |
|---|---|
| go test ./internal/spdxcompat ./internal/policy | pass |
| go test ./... | pass, all current packages |
| go test -race ./... | pass, including parallel shared-engine leaf tests |
| go vet ./... | pass, no output |
| go build ./... | pass, current library packages only |
| go build ./cmd/license-checker | **fails: directory not found**; F001 integration open |
| go test ./internal/policy ./internal/spdxcompat -cover | pass; 94.8% / 95.3% statements |
| go test ./internal/policy -run='^$' -fuzz=FuzzExcludeTokenizer -fuzztime=2s | pass; 135555 executions |
| go test ./internal/spdxcompat -run='^$' -fuzz=FuzzPolicySPDX -fuzztime=2s | pass; 42703 executions |

Named structural inventory:

| Tests | Contract |
|---|---|
| TestTokenize, FuzzExcludeTokenizer | exact non-CSV class, escapes, JS whitespace, disabled, match/null.map failures |
| TestUnknownAndRestrictions | string vs array indexOf; literal package whitespace, blacklist resurrection, private truthiness, opaque record identity |
| TestExclusion | UNKNOWN+matching array insertion, star, BSD, invalid exact, null/correction/satisfaction failures |
| TestExclusionTraceAndInternalStar | both partition passes, double Correct, M*IT→M*I, zero-record partition fault |
| TestPreparationTerminalBeforeNormalization | terminal Type/null.map producer; real coordinator assertion pending |
| TestPoliciesAndPreflightBytes | strict fail vs array, any substring/member allow, empty policies, callable priority, conflict/warning literals |
| TestPolicyFailureAndLiteralColor | literal ANSI, first violation, private-before-policy, type/sink failures |
| TestRestrictionOrderAndState, TestConcurrentIndependentPreparedState | integer-key enumeration, fresh state, parallel immutable engine |
| TestCorrectionProfile, TestOrderedCorrectionInventory | complete ordered rules, transforms/upgrades/last-resort/transposition/null/error paths |
| TestCompleteRangeInventory, TestSatisfactionProfile, FuzzPolicySPDX | full families/equivalences, nine SPEC pairs plus compound/range/exception/reference/deprecated/invalid branches |

Coverage is not exhaustive proof of arbitrary Unicode/runtime identity. Uncovered
defensive/terminal paths and remaining whole-pipeline assertions are not waived.

## 3a. Golden / Static-Output Evidence

Committed fixtures are **source-derived static expectations, not authenticated
goldens**. No fixture was copied from target output or altered. Tests load the
existing committed files in place. `TestSelectionFixtureIntegrity` reads profile,
README/coverage and verifies all manifest-listed lengths/hashes for the seven
M-case output sets. This is fixture-integrity checking, NOT renderer execution.

`TestProducingSelectionFixtures` table-loads actual selection-input/options,
calls real F004 normalization + F005 leaves, and recursively compares complete
typed values, every ordered key/field and presence against input-records.json.
`TestFixedDiagnosticFixtures` uses actual manifest argv and the manifest's stated
alpha/MIT record seam, real F008 diagnostics, terminal status/emitted checks and
**bytes.Equal** against committed stdout/stderr. No fake success stderr oracle.

| Flags / fixture row | Producer result | tree/json/csv/markdown/summary CLI bytes |
|---|---|---|
| onlyunknown / M-onlyunknown | identical ordered static map: guess,void | pending F003/F001/F006/F007 integration |
| unknown / M-unknown | identical map; real ISC*→UNKNOWN seam | pending, all five |
| exclude / M-exclude | identical map: alpha,private,void | pending, all five |
| packages / M-whitelist | identical map: alpha | pending, all five |
| packages+excludePackages / M-blacklist-replaces | identical map: alpha,private,void | pending, all five |
| excludePrivatePackages / M-private-filter | identical map: alpha,guess,void | pending, all five |
| packages / M-empty-after-filter | identical empty map | pending, all five |
| failOn / D-failOn | identical stderr/stdout fixture bytes; emitted status1 | real CLI subprocess pending |
| onlyAllow / D-onlyAllow | identical stderr/stdout fixture bytes; emitted status1 | real CLI subprocess pending |
| failOn+onlyAllow / D-conflict | identical stderr/stdout fixture bytes; emitted status1 | actual no-scan CLI proof pending |
| comma warnings | exact fixed literals including delimeters + LF | real CLI continuation pending |

**Normalization allowlist applied: none.** No ANSI stripping, trimming, field
sorting, path replacement or line-ending conversion on compared expectations.
Tests are retained in target test tree and use the repository's immutable fixture
tree; no target binary or new golden captures exist in this bounded handoff.
Historical conformance remains **compatible**, as declared by SPEC; no complete
byte-parity or phase PASS is claimed.

## 4. Residual Risks / Owner Handoffs

- F003 must add the actual coordinator and prove resolver-error replacement vs
  preservation, flatten-before-tokenize and tokenization-before-normalization,
  including zero/nonzero flattened records with comma exclusion. Leaf APIs are
  ready; those global timing tests were deliberately not faked here.
- F001 must publish executable construction/early help/version/preflight and
  callback/terminal control. Build of libraries is not executable acceptance.
- F006/F007 mode composition and CLI stream/status suppression remain open;
  TASKS T024–T031 stay unchecked despite successful leaf fixtures.
- T030 shared notice consolidation/full Apache license distribution review and
  ranges' metadata/license discrepancy remain explicitly open.
- **F004 corrections needed: none found in the consumed parser/data APIs.** No
  shared assets were changed. If shared ranges are later desired, coordinate a
  single owner migration from F005's complete hashed table; do not duplicate it.
  Correct's derived families deliberately use the selected full BaselineData
  active list; arbitrary custom-data correction profiles are not certified.
- Unicode casing/runtime exception text and historical transitive identity remain
  compatible under SPEC, not authenticated historical parity. Maintainer live
  comparison remains manual/out-of-flow and was not attempted.

## 5. Traceability

| SPEC / architecture | Implementation / evidence |
|---|---|
| FR001, algorithm 5/9–11 | restrictions.go; unknown/restriction/order tests |
| FR002, normalization seam | selection_fixture_test.go calls real derive.NormalizeRecord |
| FR003/007, full selected SPDX profile | correct/compare/satisfies.go; complete inventory hashes and family tests |
| FR004/005, algorithm 0–1/12 | prepare.go; exact diagnostic fixture/structural tests |
| FR006, separate stage seams | policy.go/tokenize.go; deferred partition trace; F003 integration remains open |
| FR008 / SC003 | seven producing maps + three fixed diagnostics; 35 renderer/CLI cells remain open |
| architecture per-scan ownership, ordered dynamic model | prepared types, model.Value/Object/IndexOf/Truthy/StrictEqual/JSString, race/state tests |

Bounded leaf handoff only; TASKS and PLAN preserve all unresolved integration gates.
