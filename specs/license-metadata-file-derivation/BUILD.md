# F-004 Current Audit Evidence — 2026-10-27

This section supersedes old checkpoint blockers below. Static-compat-v1 only;
historical source bytes/runtime identity are not authenticated. No source was
installed/executed, no fixture was changed and no workflow gate is asserted.

## 1. Implementation Scope

derive's FS/classifier/projector/styler are narrow consumer interfaces; Options
now aliases model.DeriveOptions instead of retaining a provisional duplicate.
Root callable Derive/NormalizeRecord/Classify/LicenseFiles are wired. Added
audit_test.go: positive full CC0 text and precedence, ASCII word boundaries,
first-LF-only removal, untrimmed GPL version, CR-bounded SEE capture, real shared
style enablement/sentinel bytes. These supplement, not replace, existing tests.

## 2. Build Steps

Inspect every pending task against actual code and typed tests; verify current
public composition and fileio/nodepath use; add missing classifier/shared-style
assertions; independently retrieve complete SPDX assets and parser AUTHORS;
alias the published shared option carrier; rerun targeted/canonical validation.

## 3. Test Evidence / Requirement Audit

| FR / branch inventory | Actual tests |
|---|---|
| 001/002 initialized fields, author/repository order | TestMetadataBranchesAndUnsupportedLicenses, TestLicenseChoiceAndProjection, P-001/002/008 |
| 003/013/015 projection, integer keys, inheritance, slot/reference identity | contracts_test.go, sparse_test.go, TestProjectionTypedOrderAndLiteralPathOverwrite, root derivation tests |
| 004 classifier strict pass-through + every ordered heuristic + null/falsy/type | TestRecordedClassifierValues, TestClassifierRules, TestClassifierCompleteCC0AndBoundaryAudit, TestClassifierCatchesOnlyValidation |
| 004 full selected SPDX grammar/data | spdxcompat.TestEverySelectedIdentifier (342 active/21 deprecated/27 exceptions), TestSelectedGrammar, scanner tests, TestPinnedAssetBytes |
| 005 scalar/array/object/readme precedence and singleton/hole behavior | TestLicenseChoiceAndProjection, TestMetadataBranchesAndUnsupportedLicenses, TestLicenseMapPreservesHolesAndPresentUndefined |
| 006 README refresh without controlling flag | TestREADMERefreshAndRelativePaths, TestFaultTimingAndREADMEPartialMutation, P-003 named mutable-node seam |
| 007/008 candidate groups/index-zero/fallback guard | TestCandidates, TestFileFallbackAllGuardsAndFirstIndex, TestFileGatesReadsAndRetainedProjection |
| 009/012 paths/NOTICE/include false/types | TestREADMERefreshAndRelativePaths, TestInvalidUTF8FileAndNoticeTypes; real owner adapters in root/scan/public producer tests |
| 010/011 all text/original-args/copyright branches | TestTextCopyrightAndOriginalCSV, P-010/011/011-csv/012, TestPublicDeriveCurrentNodeAndOriginalArgs |
| 014 separate sentinels/private/missing/star/style | TestNormalizeTypedAndStyled, TestSentinelStyleGating, TestSentinelWithRealSharedStyle |
| 015 faults/mutation/cancel/UTF-8/UTF-16 | contracts/files/sparse tests, TestUTF8AndUTF16Boundary, TestInvalidUTF8FileAndNoticeTypes |

Targeted derive/installed/spdxcompat tests pass. Full uncached test/race/vet/build
and actual executable help/version pass; exact commands/pins/toolchain in F001's
current BUILD. Structural assertions are not a claim about every arbitrary input
or historical runtime byte. Existing rule and source URL/hash inventories below
remain attribution evidence, not inherited test results.

## 3a. Golden-Output Parity Evidence

TestSourceDerivedProducers produces all 15 P maps and named pre-final/README
assertions; scan.TestNormalizedPSeamsThroughCoordinator checks the actual scan
join; integration.TestCallableProducingAndRenderDeliveryMatrix runs all 75 listed
P mode cells through real callable derivation, renderer/helpers, stdout and raw
file delivery. P-001-unknown and P-011-csv are separate rows. P-011's noncsv CR/LF
stays fixed even when later rendered CSV. Nil versus empty OriginalArgs is
independently tested. Results: identical ordered static maps/report/stdout/stderr;
historical classification remains compatible. Normalization allowlist: documented
`<ROOT>` and `<CASE>` substitutions only, after original report hash/length checks.
No trim/sort/CRLF/ANSI normalization or fabricated missing-cell goldens.

## 4. Residual Risks

No remaining F004 execution tasks. F003's selected raw-normalizer/profile and
Array/primitive/null repair now have separate completed tests; normalized-node
P acceptance is explicitly not proof of that upstream behavior. Final all-nine
uncached/race/reference-toolchain evidence is in F001's current BUILD; commit and
independent Verifier approval remain pending. Native/style/runtime limits remain declared;
no license functionality is silently excluded. Maintainer differential is manual.

## 5. Attribution / Traceability

Complete embedded JSON lists were independently fetched over HTTPS and found
byte-equal (4853/421/687 bytes) with the hashes already asserted by data_test.go.
Parser AUTHORS were recovered verbatim in data/NOTICE.txt (SHA256
44ba6c2bc625f3b99bce248a62b29b088538f4f337f9e04679547c1195e634a4).
BaselineData returns copies; Engine.New copies constructor data; immutable sharing
and race tests pass. T001/003/004/015/018/024/025/028 map to the test rows above;
T033/038 to the full inventory/P producer matrix; T039 to notices/data integrity;
T040 to this evidence/checklist reconciliation. Consolidated files replace planned
filenames without deleting their acceptance obligations.

---
## Archived implementation checkpoints (not current status)

# F-004 Build Evidence

**Current (2026-10-27):** appended “Bounded callable / integration follow-through”
supersedes earlier integration blockers; public wrappers, sparse mapping repair
and actual P render/delivery tests pass. Final exhaustive audits remain open.

Date: 2026-10-27. Status: **current-object producer implemented/tested; integration incomplete**.
Baseline: static-compat-v1, not authenticated historical source parity. No source
installation, execution, fixture modification, target-generated expectation, Git
operation, dependency/module edit, or restoration of unrelated deletions occurred.

## 1. Implementation Scope

Inspected partial disk work before resuming the failed builder. Reused the
existing full SPDX data/parser and classifier rather than replacing them.
Fixed the recorded-classifier harness (the fixture is an object with `cases`,
not a top-level array), formatted the owned code, added once-only immutable
baseline loading, independently verified every data byte, and completed:

- `target/internal/derive/{derive,licenses,candidates,files,text,normalize}.go`:
  initialization, metadata/projection precedence, unconditional README mutation,
  license arrays/choice/collapse, all candidate groups, fallback classification,
  index-zero file enrichment, original-option text branches, full copyright
  paragraph rules, NOTICE iteration, and separate three-pass final normalization.
- `target/internal/derive/{derive,files,contracts,probes}_test.go` plus existing
  `classifier_test.go`: actual producers, typed/order/identity/property tests,
  injected unsorted listings and operation faults, real temporary files/symlinks,
  maximal-subpart UTF-8, surrogate-preserving metadata/projection and styling spies.
- `target/internal/spdxcompat/{engine,scan,parse,data}.go`, complete `data/` assets,
  and `{data,parse,scan}_test.go`: complete selected parser and immutable tables.
- Only this use case's BUILD/TASKS/PLAN documentation was updated.

### Exact current APIs / owner handoff

```go
spdxcompat.Data{Licenses, Deprecated, Exceptions []string}
spdxcompat.BaselineData() Data
spdxcompat.New(Data) *Engine
(*Engine).Parse(string) (*Expr, error)
// Expr: License, Exception string; Plus bool; Op string; Left, Right *Expr

derive.NewClassifier(ExpressionParser) *Classifier
(*Classifier).Classify(model.Value) (model.Value, error)
derive.LicenseFiles([]string) []string
derive.New(FS, LicenseClassifier, Projector, Styler) *Deriver
(*Deriver).DeriveObject(context.Context, *model.Object, Options) (*model.Object, error)
(*Deriver).NormalizeRecord(*model.Object, model.Value, model.Value) error
derive.LicenseText(string, *model.Object) model.Value
derive.Copyright(string) (model.Value, bool)
```

Consumer FS methods: `ReadFile(ctx,path)([]byte,error)`,
`Stat/Lstat(ctx,path)(fs.FileInfo,error)`, `ReadDirNames(ctx,path)([]string,error)`.
Projector: `Include(Value,string)(bool,error)` and
`Project(Value,*Object,*Object)error`. Real F-009 `customformat.Projector{}` is used;
the actual shared decoder is `orderedjson.DecodeJSON` (also reexported by
customformat). Styler: `BoldRed(string)string`; current tests inject support-on/off
spies or a plain styler, not a claimed real F-006 implementation.

**Provisional seam, not an architecture replacement:** F-003's `model.Node` and
`model.DeriveOptions` do not exist on disk at this checkpoint. Therefore
`derive.Options{CustomFormat,Unknown,BasePath,Color model.Value; OriginalArgs
*model.Object}` and `DeriveObject` intentionally expose the normalized property
view without inventing owner types. When F-003 publishes its types, wire
`Derive(ctx,*model.Node,model.DeriveOptions)` to this producer, then add the public
`target/derivation.go` Checker methods. No root facade/CLI is claimed present.
This is an explicit integration blocker, not a completed public contract.

FS/path owner adapters and shared UTF-8 decoder are also absent. Current-object
production has narrow context-aware FS injection, POSIX stdlib path bridges and
an isolated maximal-subpart UTF-8 bridge. Replace/reconcile those bridges with
the real owner adapters before checking off shared-adapter integration. Paths
are not rebased to the scan root implicitly. There is no hidden recursive walk,
runtime network request, callback-error conversion, or process exit.

## 2. Build Steps

1. Read SPEC, PLAN, TASKS and shared ARCHITECTURE; inspected partial implementation
   and actual model/customformat/orderedjson APIs. Shared lossless KeyString,
   JSString, Property, OrdinaryGet/Set, IndexOf and typed Fault are consumed.
2. Wrote actual P producer and structural tests **before** adding producer code;
   initial `go test ./internal/derive ./internal/spdxcompat` failed to compile
   on missing New/Options/LicenseFiles/LicenseText/Copyright, as expected.
3. Added the complete derivation algorithms, without fixture-ID branches.
   Corrected the assertion harness to evaluate `record.*` before normalization
   and `scanFinal.*` after it; notably P-013 must first be an empty string.
4. Added broader classifier/grammar/table/file/projection/fault tests, independent
   data checks, fuzzing and repository validation. One test expectation of
   `MITWITH...` was rejected by the statically inspected greedy identifier rule;
   corrected that independently designed test to `MIT WITH...`, not the parser
   or any immutable fixture.
5. Updated only verified task items; future owner integration stays unchecked.

Context7 explicitly queried `/golang/go` for File.ReadDir ordering/embed rules.
Test FS uses `File.Readdirnames(-1)` and injected listing order, never sorted
`os.ReadDir`. Loaded go-craftsman. Actual toolchain: **go1.27.3 darwin/arm64**;
module directive remains the owner's **go 1.26.0**. No toolchain/module upgrade.

## 3. Test Evidence

From `target/`, final successful validation commands:

| Command | Observed result |
|---|---|
| `go test ./internal/derive ./internal/spdxcompat` | both pass |
| `go test ./...` | all existing packages pass |
| `go test -race ./...` | all existing packages pass |
| `go vet ./...` | exit 0, no diagnostics |
| `go build ./...` | exit 0; library/package build only |
| `go test ./internal/spdxcompat -run='^$' -fuzz=FuzzParse -fuzztime=10s` | PASS; 1,455,339 executions, 128 total interesting inputs |
| `go test -cover ./internal/derive ./internal/spdxcompat` | pass; 89.4% / 96.7% statements |
| `go build ./cmd/license-checker` | **blocked/fails:** directory not found |

The CLI failure is not waived by successful package builds. F-001 owns the binary;
F-003 owns graph/scan/Checker. No scanner, renderer, delivery, callable resolver,
policy placement or executable acceptance is inferred from unit success.

### 3a. Static golden-output / producing-stage evidence

Immutable fixtures remain at `specs/fixtures/recorded/classifier-values.json` and
`specs/fixtures/source-derived/{manifest,coverage}.json`, cases P-001..013 plus
P-001-unknown/P-011-csv. They are **source-derived, never executed captures**.
They were not copied into target, edited, regenerated or created by target output.
The tests read those repository-committed originals directly. No new Git commit
was made (user prohibited Git).

`TestSourceDerivedProducers` iterates all 15 manifest P rows, materializes a fresh
temporary root even for an empty tree, preserves manifest listing order, decodes
the actual normalized node/config/original options through orderedjson, invokes
DeriveObject, evaluates all named assertions at their own seam, invokes
NormalizeRecord, and recursively compares **every typed value and ordered key**
against `input-records.json`. Unknown assertion prefixes fail rather than being
silently skipped. It is not a render of expected input records.

| Case / original flag seam | Fixture record / assertion | Producer outcome |
|---|---|---|
| P-001 / unknown absent | P-001/input-records.json; record.private and scanFinal.licenses | identical ordered typed record |
| P-001-unknown / true | repeat input-records.json; dependencyPath slot included | identical ordered typed record |
| P-002 / no flags | record.url author override | identical ordered typed record |
| P-003 / no flags | mutatedNode.readme and record.licenses | identical ordered typed record |
| P-004 / no flags | record.licenses and licenseFile | identical ordered typed record |
| P-005 / licenses:false | record.licenses/path | identical ordered typed record |
| P-006 / noticeFile:false | record.noticeFile/private; scanFinal.licenses | identical ordered typed record |
| P-007 / licenses:false | record and final MIT despite alternate ISC | identical ordered typed record |
| P-008 / projected publisher | record.publisher | identical ordered typed record |
| P-009 / licenses:false | singleton record and final MIT | identical ordered typed record |
| P-010 / projected file | record.licenseFile; retained slot before path | identical ordered typed record |
| P-011 / original noncsv | record.licenseText contains original CRLF/CR; retained slot | identical ordered typed record |
| P-011-csv / original csv:true | sanitized text from its own options, not selected renderer | identical ordered typed record |
| P-012 / projected copyright | record.copyright and retained slot | identical ordered typed record |
| P-013 / licenses:false | pre-final empty string; scanFinal UNKNOWN | identical ordered typed record |

Each row's full expected map is its own `cases/<ID>/input-records.json`, not just
the displayed field. Extra direct tests cover nil OriginalArgs versus supplied
empty object, CSV truthiness, actual literal-path overwrite, relative file paths,
arrays with Undefined slots, inherited/function/error values, UTF-16 keys/values,
all classifier/candidate groups and selected SPDX grammar/tables.

**Normalization allowlist:** none. The sole harness substitution is the fixture's
declared `<ROOT>` token, consistently replaced in inputs and expected values with
the same fresh POSIX root. No trimming, key sorting, CR/LF rewriting, path hiding,
or ANSI stripping is applied during comparison.

**Mandatory downstream byte matrix is still pending:** tree/JSON/CSV/Markdown/
summary `.report`, `.stdout`, `.stderr`, status for all 15 cases are **not tested
by this slice yet**. Real F-006/F-007/F-001 components are absent. There is no
substitute test renderer/encoder and no false byte-parity PASS. Producer equality
is typed/order equality, not evidence of CLI byte equality. SC-004, T034–T040,
public wiring and release completion remain unchecked. Do not retroactively turn
P-011 into CSV derivation merely because a later renderer is CSV.

### Complete SPDX static asset provenance

Retrieved/reverified 2026-10-27 using static HTTPS reads only. Every JSON asset
was independently fetched again from both unpkg and jsDelivr and compared byte
for byte to the existing embedded file. Full lists: **342 active, 21 deprecated,
27 exceptions**. Tests pin hashes and iterate all identifiers/exceptions.

Base `https://unpkg.com/`:

| Exact asset | SHA-256 |
|---|---|
| spdx-license-ids@3.0.0/index.json | 48cefea0687aa6142877b567dd1ba2d93b51ad4614a54f7551de1a7aafd3300c |
| spdx-license-ids@3.0.0/deprecated.json | cd564167570f54997be571c2452392424f9d909754e9b7054e80041723e888c7 |
| spdx-exceptions@2.1.0/index.json | 32201c006949b5c1f5e61304ba16f9be0f6a57e8dd8eac2930e5cb89183291bd |
| spdx-expression-parse@3.0.0/index.js | 108d9f96d7901b70f3cf4ea369ee2c7b3c47e28d23b9bb67a69a559831d245bf |
| spdx-expression-parse@3.0.0/scan.js | d65a92ef088c04d4fba3fabe4cba7e60daa8fe0e1b802966aee56cf5bcaca52c |
| spdx-expression-parse@3.0.0/parse.js | 729722ad415cdaf1048fa54e7f379bde22107d28934a58f3ad69b8e2f177b9b3 |
| spdx-expression-parse@3.0.0/LICENSE | 7edb57f7065309027de249642341292a5b21410d5773cc55bba73ff9cf01060e |
| spdx-license-ids@3.0.0/package.json | d975ac2ca31ec4a3cec523f9df2ce04f795e2fc51ebb0d3487a04566bd497687 |
| spdx-exceptions@2.1.0/package.json | 55fe44a692e80692c38e87d6591fa1d12356ffad74d1d7abadaa5b24f9720e1b |
| spdx-exceptions@2.1.0/README.md | 554b19eee11d2964e9f7b244e47944c08d52ca75539260a04f3227e6c0144513 |

Independent second-origin URLs: `https://cdn.jsdelivr.net/npm/` plus exactly
the three versioned JSON asset paths above; all hashes/content/counts identical.
Downloaded parser source was inspected as text only in the approved temporary
directory, never installed or executed. Complete scanner token order, unanchored
idstring behavior, ASCII-space/plus handling and right-recursive precedence are
ported, rather than inferred from a modern parser. AST operation is lower-case
`and`/`or`, right associative; F-005 can add its own engine extension files.

`data/NOTICE.txt` retains parser MIT license (Kyle E. Mitchell et al.), IDs CC0
attribution (Shinnosuke Watanabe), exception CC-BY-3.0/Linux Foundation attribution
and trademark disclaimer. JSON lists are unchanged. Parsed baseline is private
sync.OnceValue data; callers receive fresh slices and Engine copies lookups.
No runtime fetching, correction, mutable shared table exposure or tiny allowlist.
Selected versions are architectural compatibility choices, not recovered history.

## 4. Residual Risks / Unchecked Work

- Publish/reconcile shared F-003 model.Node/DeriveOptions and real FS/nodepath/
  decoder adapters, then add architecture-signature Derive and public Checker
  facade without reimplementing graph ownership. Provisional bridges are not a
  silently accepted architectural deviation.
- Wire real F-006 BoldRed style capability, including support/environment behavior.
  Current injected style tests prove parsed-color gating only.
- F-003 sorted scanner loop and F-005 timing, original option/reference/BasePath
  propagation from actual resolver, F-006/F-007 five-mode byte matrix and F-001
  runnable CLI remain unavailable/unverified. No release-complete claim.
- Current source-derived structural tests are broad, not 100% statement coverage
  or a full historical runtime ABI. Remaining checklist integration/fault audit
  items stay visible. Native filesystem errors and historical ANSI/stack text
  remain compatible per Conformance Matrix; actual historical parity is unproven.

## 5. Traceability

| Requirements | Implementation | Producing evidence |
|---|---|---|
| FR-001/002/003/013 | derive.go + real customformat.Projector | P-001/002/005/006/008, contracts/derive tests |
| FR-004 | classifier.go; complete spdxcompat parser/data | recorded cases, classifier rules/contracts, every selected ID/exception, scanner/AST/fuzz tests |
| FR-005/006 | licenses.go | P-003/007/009/013; license choices, README known-license refresh, partial-mutation tests |
| FR-007/008/009 | candidates.go/files.go | P-004/010; all groups, fallback arrays, symlink/directory first-index tests, relative paths |
| FR-010/011/012 | files.go/text.go | P-006/011/011-csv/012; nil/empty args, copyright duplicate/exclusions, NOTICE last-regular tests |
| FR-014 | normalize.go | P-001/repeat/006/013; typed-star arrays, faults and style gating |
| FR-015 | model operations consumed throughout | ordered full-map/identity/Undefined/surrogate/property/error/UTF-8 tests |
| SC-001..003 | complete current-object seam | actual producer matrix and broader algorithm tests; public-owner wiring pending |
| SC-004 | future real-component integration | **unchecked**, no byte-level executable golden test claimed |

Architecture §§3/4 and selected SPDX provenance decisions are retained; all
unavailable owner integration remains separate from the implemented producer.
# Bounded callable / integration follow-through — 2026-10-27

This checkpoint supersedes historical absent-Checker/CLI and sparse-map blockers
below. **Not a final completion or exhaustive audit.** No delegation, source
execution/install, fixture edits, Git/index operation, or F-003 artifact edit.
Required architecture, five slice SPEC/PLAN/TASKS/BUILD files and F-003's actual
Checker ownership contract were consulted. Context7 `/websites/go_dev_doc`
module-layout documentation confirmed public wrappers over internal packages.

## 1. Implementation Scope (current delta)

- `target/derivation.go` exposes receiver Classify/LicenseFiles/Derive/
  NormalizeRecord using c.classifier and c.deriver.Producer; no construction,
  recursion, defaults or automatic finalization. Nil Node reaches the producer's
  typed missing-view fault; nil OriginalArgs remains distinct from `{}`.
- `internal/derive/licenses.go` now maps raw arrays into a fresh equal-length
  array with LookupIndex/DeleteIndex/SetIndex. Leading/trailing holes stay absent;
  explicit Undefined stays an own slot. Input identity/presence is unchanged.
- `internal/derive/sparse_test.go`, root derivation/options-boundary tests and
  `test/integration/callable_matrix_test.go` cover public, real-resolver and
  actual normalized-P production→public helpers→real render/delivery seams.
- No edits to Checker construction, module files, normalizer or fixture oracle.
  F-001's existing main remains the runnable loader→scan→render→delivery path.

## 2. Build Steps

Sparse presence regression and parser facade tests were written first: initial
targeted run failed on absent receiver APIs and hole densification. Implemented
thin owner-local wrappers and sparse producer repair, then expanded actual
producing/configuration/parser/render/export integration tests. Existing
package-level render helpers are retained. F-003 Scanner order is certified by
its existing TestCoordinatorExactOrderAndUTF16, TestCoordinatorErrorAndEmptyChannels,
TestRealTokenizerNormalizationPolicyAndConfig; no second coordinator was added.
Planned derivation_pipeline_test.go scenarios are consolidated in
callable_matrix_test.go, root options_boundary_test.go and those scanner tests.

## 3. Test Evidence — common current validation for the five affected slices

Actual toolchain `go1.27.3 darwin/arm64`; module/toolchain pins unchanged.
Commands executed from `target/`:

| Command | Observed result |
|---|---|
| `go test -count=1 ./...` | PASS all tested packages and executable integration; cmd has no unit tests |
| `go test -race ./...` | PASS |
| `go vet ./...` | exit 0 |
| `go build ./...` | exit 0, including existing command |
| `go build -o $BIN/license-checker ./cmd/license-checker` | exit 0 |
| `PATH=$BIN:$PATH /bin/sh -c 'command -v license-checker; license-checker --version; ...'` | discovered exact binary, stdout `25.0.1\n`, expected status **1**, explicitly checked |
| `go test ./model ./internal/args ./internal/derive ./internal/spdxcompat ./internal/render ./internal/style ./internal/customformat ./internal/orderedjson ./internal/deliver` | PASS |

`BIN=/private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/bounded-integration/bin`.
An earlier chained discovery command returned 1 because --version intentionally
returns 1 (D-version manifest); the subsequent explicit expected-status check
passed. This is not a build failure or a changed exit policy.

Bounded fuzz commands were `go test ./internal/<package> -run='^$'
-fuzz=<name> -fuzztime=10s`, all PASS, no failure artifacts:

| Package / name | Executions |
|---|---:|
| spdxcompat / FuzzParse | 579650 |
| args / FuzzRawDeterminism | 809886 |
| orderedjson / FuzzDecodeJSON | 1165062 |
| render / FuzzJSONRoundtrip | 814269 |
| render / FuzzReferenceGraphs | 2550202 |
| render / FuzzUTF16Keys | 4316732 |

These bounded campaigns and named structural tests are not exhaustive proofs.

## 3a. Golden-Output Parity Evidence (current)

Immutable fixtures under `specs/fixtures/source-derived` are reused in place,
never regenerated. `TestCallableProducingAndRenderDeliveryMatrix` hashes/length
checks each listed expected file before substitution and uses bytes.Equal for
report, stdout, stderr and written Out. P-001..P-013 plus P-001-unknown and
P-011-csv are **actually derived/finalized** (15 rows, 75 report cells); pre-final,
mutated-node and final assertions run at their named seams. Full ordered produced
maps are compared to input-records.json. M-custom-false is separately produced
from loaded configuration and a normalized node. Other M/I rows at this test
remain explicitly recorded renderer inputs, not mislabeled scans.

| Mode / flags | Fixture mapping, every listed case | Count | Outcome |
|---|---|---:|---|
| tree / default, custom, edge | cases/<id>/expected/tree.{report,stdout,stderr} | 33 | identical static bytes |
| JSON / custom, edge | cases/<id>/expected/json.{report,stdout,stderr} | 37 | identical static bytes |
| CSV / custom/component, edge | cases/<id>/expected/csv.{report,stdout,stderr} | 37 | identical static bytes |
| Markdown / custom, edge | cases/<id>/expected/markdown.{report,stdout,stderr} | 37 | identical static bytes |
| summary / edge | cases/<id>/expected/summary.{report,stdout,stderr} | 35 | identical static bytes |
| six absent mode cells | internal/render.TestSixStructuralCells; unchanged coverage.json | 6 structural | compatible per Conformance Matrix, no invented byte fixture |
| installed production/development/both/direct/default | TestExecutableInstalled25GoldenCells, five I cases × five modes, paired stdout/stderr/status | 25 binary | identical static bytes |
| Files/Out/stdout/both | TestExecutableDelivery20Cells, I-all × five modes × four destinations | 20 binary | identical reports / exact warnings and suppressed output |
| scoped binary, missing license, early/policy diagnostics | existing executable export/diagnostic/invocation tests | separate | identical fixture bytes/status |

Public helper results are compared against the same reports (Markdown's CLI LF
is applied separately); Print is checked against tree stdout. Each P row's
original options remain unchanged over all render modes. P-011 remains noncsv
even when CSV is selected for rendering; P-011-csv is independently derived.
Real CLI customPath/error/null and selected color/export rules have additional
structural tests, not new/authenticated historical goldens.

Normalization allowlist for the new matrix: only **ROOT** (`<ROOT>`→temporary
absolute root) and **CASE** (`<CASE>`→committed case directory) substitution in
copied input/expected bytes. Existing export tests additionally use DEST/IGNORED
as already documented below. No trim, sort, newline conversion, ANSI stripping,
binary decoding or oracle regeneration. Static-compat-v1 only; live differential
remains manual/out-of-flow, historical byte identity remains unproven.

## 4. Residual Risks

F-004 T001/T003/T004/T015/T018/T024/T025/T028 and final audit/attribution
T033/T038–T040 remain unchecked: this bounded follow-through does not silently
certify their complete original acceptance criteria. F-003 exhaustive normalizer,
profile/provenance and global audit tasks were not changed. Integration commands
now pass, but passing binaries is not permission to mark every earlier audit done.

## 5. Traceability

FR-005/015→sparse regression and length/presence-preserving mapper;
architecture callable table→derivation.go/public tests; FR-009/010/013→real
parser/config/resolver test with root BasePath, unaltered path/dependencyPath and
csv-sensitive original bag; FR-014→existing scanner order/real policy tests;
SC-004→75 actual P report cells and 179 total render/delivery cells. T029 and
T034–T037 checked by these concrete tests/commands, not filename promises.

---
