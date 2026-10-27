# F-003 Manifest Envelope Repair — final Builder evidence, 2026-10-27

This section supersedes the unresolved-envelope status in all checkpoints below.
The bounded defect is implemented and tested; **zero unchecked execution/handoff
boxes remain in TASKS.md and zero acceptance boxes remain in PLAN.md**. This is
Builder evidence, not a Verifier/phase PASS or authenticated historical parity.
No delegation, Git operation, source execution/installation, fixture modification,
module change or scope/conformance reclassification occurred.

## 1. Implementation Scope

- `target/model/manifest.go` and `graph.go`: `PropertyView` is implemented by the
  actual `*Object` and `*Array` receivers. `Value()` exposes the original tagged
  value/reference. Array indexed slots, length, named properties, own-presence,
  property enumeration and parent/dependency references remain typed. Manifest
  is **not** an Object wrapping an array's Properties bag. `RealNameValue` retains
  undefined versus empty string. `ReadFailure` preserves the actual empty-array
  child returned by read-installed's `next` failure, without fabricating path,
  extraneous, realName or other acquisition annotations.
- `internal/installed/{normalizer,extras,fixers,properties,resolver}.go`: remove
  premature ObjectKind rejection; use the actual reference property receiver or
  ephemeral primitive receiver. Preserve non-strict primitive write/delete no-ops,
  extras IO before final normalization, dependency `in` failure timing, late
  shadowed data.hasOwnProperty failure and falsy parseIndex rejection. Add the
  recursive read-installed copy: object for-in + ordinary assignment, versus
  array map + recursive indexed copy, holes/length and inherited indexed presence;
  **named array metadata is dropped**, not converted to object fields.
- `internal/scan/scanner.go`: preserve the uncaught extras-property terminal
  channel via the error's `Terminal() bool` marker, before flatten/empty replacement.
  Ordinary caught final-normalization errors still produce synthetic ANY roots.
- Necessary downstream signature-only generalization in
  `internal/derive/{derive,licenses,files,candidates}.go`,
  `internal/customformat/config.go` and root `derivation.go`: consume PropertyView
  rather than require Object. Existing derivation/projection algorithms and
  constructors are unchanged; they read/mutate the original Array receiver too.
- New assertions: `internal/installed/envelope_test.go`,
  `checker_f003_envelope_test.go`,
  `test/integration/manifest_envelope_test.go`. Existing fixtures and expected
  bytes are untouched. The existing runnable `cmd/license-checker/main.go` still
  wires filesystem → normalizer/resolver → derive/policy → render/delivery.

### Exact raw manifest contract (static selected profile)

| Raw input / boundary | Required behavior, now asserted |
|---|---|
| `[]`, nested JSON arrays | Extras and final fixers assign named metadata to the Array itself; name/version empty strings, `_id` `@`, missing-README sentinel when absent. No early manifest-type rejection. |
| Array → resolver copy | Fresh Array with recursively copied indexed values; map preserves holes, explicit undefined, length and inherited indexed presence. No named metadata survives. Resolver annotations are subsequently Array properties. Root realName remains Undefined, not empty-string metadata. |
| Object → resolver copy | Fresh recursive object; for-in includes inherited enumerable names, ordinary assignment follows `__proto__` setter semantics. Nested arrays keep their type and lose named extras. Copies do not alias original nested values. |
| `true`, `false`, `0`, `17`, `""`, `"abc"` | Extras run, boxed assignments disappear; missing-description/repository/README warnings occur in that order, then the first `dependencies in data` is a caught Type failure. Root recovers as synthetic ANY, child as `next`'s empty Array. |
| Direct JSON `null` | First gypfile `data.scripts` read fails outside final's catch, before extras IO/warnings; terminal through resolver/scanner/CLI. No synthetic root, CallbackErr, error-debug callback or report. |
| Falsy static index.js fallback | parseIndex's null/false/zero/empty-string results are rejected; missing-package fallback retains original ENOENT. They are not treated like direct JSON primitive input. |
| Raw Array root + installed dep, production | Array succeeds normalization/copy, so no synthetic ANY declaration; child remains extraneous and is pruned. Empty callback error is created. Under all traversal the valid child remains. |
| Primitive root + installed dep, production | Caught final-normalization failure yields synthetic ANY root; valid dep remains required and reported. |
| Shadowed top-level hasOwnProperty | Previous warnings occur before terminal typo-fixer failure; private suppresses warnings, not failure. |

## 2. Build Steps

Read the latest BUILD, SPEC, TASKS, PLAN, shared ARCHITECTURE and actual consumer
code. CGC `find_code(copy,/workspace)` returned no indexed match. Statically read
the pinned read-json extras/final/parseIndex, normalize/fixer and read-installed
copy/acquisition/inheritance bodies from the already retrieved documentary assets.
No original system was run. Context7 resolved Go to `/golang/go` and queried
interface method sets/pointer receivers; the shared interface preserves receiver
identity without a second object representation or new dependency.

Added TestRawManifestEnvelopes first and ran it: all nine input cases failed on
the old early rejection (no warnings/incorrect null timing). Implemented the
typed receiver/copy/terminal changes, then expanded independent static-contract
tests for extras, sparse/inherited copy, property shadows, child placeholders,
public selection/projection/shared README, and actual executable streams.
The new public projection test initially expected a numeric length field to be
emitted; inspection confirmed the existing F-009 truthy-nonstring omission rule.
Corrected that test to assert omission plus preserved Array length, not production.
Reran all canonical validation after the final implementation/test edit.

**Architecture implementation refinement:** the shared architecture's concrete
`Manifest *Object` spelling cannot express its own FR-305 arbitrary typed metadata
obligation. Actual API is now `Manifest model.PropertyView`,
`NewNode(model.PropertyView)`, `Sync() model.PropertyView`; `*Object` callers
remain valid. DeriveObject/Project consume the same interface; public
Checker.Derive signature is unchanged. Neither SPEC nor ARCHITECTURE was edited;
this is a necessary typed implementation refinement, not a new compatible gap.

## 3. Test Evidence

Actual `go1.27.3 darwin/arm64`; canonical module/pins unchanged. From `target/`:

| Command | Observed result after final code edit |
|---|---|
| `go test -count=1 ./...` | PASS, all 21 tested packages; executable package has no tests |
| `go test -race -count=1 ./...` | PASS, all 21 tested packages |
| `go vet ./...` | PASS, exit 0 |
| `go build ./...` | PASS, exit 0 |
| `go build -o <approved-temp>/f003-static/bin/license-checker ./cmd/license-checker` | PASS; actual runnable installed target binary |

The targeted installed/scan/public/model/integration suites also passed uncached.
An external Python assertion harness subsequently discovered `license-checker`
through a PATH containing only that installation directory and ran **50** actual
target processes: stdout and `--out` for each of 25 I cells, using a fresh copy
of installed/basic. Every status/report/stdout/stderr comparison matched; help
status 0, version status 1. It recomputed **34** existing upstream source/table/
license hashes against the pinned paths in the retained inventory and notices:
all MATCH, including read-json, normalize, fixer and read-installed. No algorithm,
table, license or module version changed. All existing full-table and 27-warning
production tests also ran in both full suites.

### Added branch-to-test mapping (extends retained complete inventories below)

| Contract | Actual assertion |
|---|---|
| All raw JSON envelope kinds, exact warning order and caught primitive failure | TestRawManifestEnvelopes |
| Array extras/normalization, typed recursive copy and Array graph annotations | TestArrayManifestExtrasAndResolverCopy |
| Object for-in/deep copy/proto assignment; sparse array map, explicit/inherited undefined | TestManifestCopyObjectPropertiesAndSparseArrays |
| Extras IO error before normalization; null before extras IO/warnings | TestRawEnvelopeWarningAndExtrasFailureOrder |
| Primitive extras IO proceeds despite discarded writes, warnings before failure | TestPrimitiveExtrasWritesAndWarningTiming |
| Falsy parseIndex rejection versus direct JSON | TestFalsyFallbackVersusDirectJSON |
| Array child versus caught primitive child's real empty-array placeholder; terminal null child | TestRawChildEnvelopeAndFailedChildArray |
| Own-method shadow and private suppression/failure order | TestTopLevelPropertyShadowWarningOrder |
| Raw root × all/production, no synthetic-array promotion, primitive ANY recovery | TestF003RawEnvelopeProductionSelection |
| Actual Array projection and parent/dependency/README shared references | TestF003ArrayViewDerivationAndSharedEdges |
| Actual executable stdout/stderr/status, warning suppression, debug-before-callback, null terminal/no report | TestExecutableManifestEnvelopeStreams |

Resolver rows 1–10, traversal rows 1–6 and limited start/direct/production/
development/relativeLicensePath/exclude/customPath cells remain mapped in the
retained coordinator and branch inventories below. Their tests, separate raw
normalizer suites, 15 P seams, five I producing maps, CLI golden matrix and static
data/warning inventories all pass. This closes the specifically missing envelope
row rather than using compact golden success to waive it.

## 3a. Golden-Output Parity Evidence

Committed table-driven golden tests remain byte-level and unchanged:
`scan.TestInstalledProducingRecordGolden` (five maps),
`integration.TestExecutableInstalled25GoldenCells` (actual CLI), plus retained
P-producing and complete-report fixture tests. They pass in both full suites.
Each table cell below asserts
`cases/<row>/expected/<column>.{report,stdout,stderr}`; external installed-target
verification additionally covers stdout **and** `--out`, statuses 0 throughout.

| Mode / flag row | tree | json | csv | markdown | summary |
|---|---|---|---|---|---|
| I-all | identical | identical | identical | identical | identical |
| I-production / production | identical | identical | identical | identical | identical |
| I-development / development | identical | identical | identical | identical | identical |
| I-both / production+development | identical | identical | identical | identical | identical |
| I-direct / Defaults direct | identical | identical | identical | identical | identical |

Only normalization: **ROOT-SUBSTITUTION**, `<ROOT>` in temporary inputs/expected
copies. No trim, reordering, newline rewriting, ANSI removal or fixture mutation.
All 75 original I report/stdout/stderr asset lengths/SHA256 were checked before
substitution. Manifest and coverage hashes remain respectively
`906f4367e008baeb4fc4a90b4078864124c10ccffdf094e4ac8f5c80ed89fe87`
and `76f3052d8a67a80d484bc97ef4f8d0deb1e6d55dc5514a4ddd8b7930507b98c7`.
Five map hashes remain those in the retained table below. New raw-envelope
assertions are typed/static-rule tests, not newly fabricated golden captures.

## 4. Residual Risks / Exact Remaining Work

**No remaining assigned implementation/task/plan boxes.** The raw-envelope defect
is not deferred or reclassified. Historical authentication remains waived and
unproven; selected sequential/per-scan/native runtime choices retain their existing
declared compatible classification. Final live differential is maintainer-only,
out-of-flow. No release, workflow-phase, independent verification or historical
byte-identity claim is made by this Builder handoff.

## 5. Traceability

FR-302/305 + WP-01/03/04 → actual Array/property receivers, recursive copy,
primitive extras/final timing and typed child error arrays; FR-303/304 + WP-05/06
→ unchanged typed traversal, marked uncaught terminal channel before flatten;
FR-305 + WP-08 → real F-004/F-009 Array projection and shared README mutations;
FR-307/SC-303 + WP-09 → five producing maps, 25 CLI cells, 50 installed-target
stdout/out invocations and immutable hash verification. SC-304/T027/T056/T057/
T061 and both handoffs now have actual branch/data/command evidence above and
in the retained inventories. All three remaining PLAN boxes are synchronized.

---

# Previous F-003 Full-Profile Audit — superseded checkpoint

This section supersedes all checkpoints below. **Not complete:** four task boxes
and two handoff boxes remain unchecked in TASKS.md (six); PLAN.md retains three
corresponding acceptance/overall boxes (nine actual checklist boxes across both).
The four previously named
defects are repaired; a newly explicit raw-envelope/model-consumer gap prevents
honest full-profile certification. No scope/conformance reclassification, source
execution/install, fixture edit, Git operation, delegation, or sibling code edit.

## 1. Implementation Scope

- `internal/jscompat/space.go`: complete 25-code-point ECMAScript whitespace
  class, trim and range-space collapse; U+FEFF included, U+0085/U+180E excluded.
- `internal/installed/{normalizer,fixers,properties,extras}.go`: fallback grammar
  and JS multiline anchors; keyword/declaration split grammar (including the
  selected `:?[@\s><=]` delimiter); optional/bundle assignments retain truthy
  primitive receivers instead of replacing them with objects; ordinary
  `__proto__` assignment and shadowed/inherited hasOwnProperty failure; eager
  JSON.stringify warning arguments, including private/no-op sinks and cycles.
- `internal/installed/{hosted,hosted_templates}.go`: raw malformed percent paths
  reach hosted pathmatch/decode instead of becoming an unknown host; query,
  auth, fragment, SCP and invalid UTF-8 coverage; protocol/host/representation
  matrix and selected String.replace replacement-string/sequential-fill rules.
- `internal/npmsemver/adapter.go`: JS whitespace throughout loose versions and
  range grammar; UTF-16 length checks; Clean's trim-before-limit versus manifest
  valid-before-clean; safe-integer prerelease display and JS Number comparison.
  Masterminds remains the main-version comparison primitive; no global changes.
- **Minimal consumer repair, not a model rewrite:** actual `model/value.go`
  already preserves isolated UTF-16 units. Normalizer people/description/keyword/
  declaration/script/homepage transforms incorrectly crossed its lossy UTF-8
  `.String()` boundary. `rawText`/`textValue` now preserve units via existing
  ToJSString/KeyString/KeyJSString APIs. The independent failing regression
  `TestNormalizerUTF16TextConsumers` is now green. No sibling model file changed.
- Warning JSON reuses F-006's existing `render.EncodeJSON` operation, narrowly
  for source JSON.stringify argument evaluation, not report generation. No
  second encoder, unordered JSON round-trip, new module or constructor change.
- Added `full_profile_test.go`, `coverage_test.go`, `assets_test.go`, semver
  whitespace/numeric tests, jscompat full-set tests and
  `checker_f003_profile_test.go` (raw installed manifests through public Scan).
  Existing root `cmd/license-checker/main.go` remains the actual executable
  wiring: native files → normalizer/resolver → derive/policy → render/delivery.

## 2. Build Steps

Read SPEC/PLAN/TASKS/shared ARCHITECTURE, latest audit and actual normalizer,
semver, graph/value/property consumers. CGC normalize lookup returned no indexed
match; local target/static sources were inspected directly. Context7 `/golang/go`
confirmed net/url rejects malformed percent escapes early and PathUnescape's
contract; the selected Node documentary algorithm requires a raw structural parse
followed by decodeURIComponent, not swallowing Go parse errors as nonmatches.

Added failing tests first: boxed true/number assignments, absent optional-number
initialization, nested warning JSON, shadowed method, VT/NBSP/BOM grammar, native
malformed URLs; then safe-integer/version-length and UTF-16/replacement regressions.
All failed for the intended wrong behaviors before their repairs. Added full
warning-production execution inventory and table/provenance integrity checks;
ran targeted, canonical and installed-target validation. No JS/source was run.

### Static transitive inventory and table certification

The original 16 algorithm/data hashes below remain valid. Additional complete
static files inspected: minimatch 2.0.1/minimatch.js, brace-expansion 1.0.0/index.js,
balanced-match 0.2.0/index.js, concat-map **0.0.0**/index.js (the exact dependency,
not 0.0.1), glob 5.0.3/sync.js, slide 1.1.3/lib/async-map.js and util-extend
1.0.1/extend.js. Exact versioned URLs/hashes/licenses are now in target notices.
Package metadata inspected for read-installed/read-package-json/normalize/hosted/
glob/minimatch/brace/balanced/concat confirms their require boundaries. Native
FS, ordered decoder, diagnostic category and sequential scheduling substitutions
are disclosed in profile.go; no hidden transitive table or runtime dependency.

brace-expansion LICENSE and LICENSE.MIT requests returned 404. Its pinned ?meta
file list confirms no LICENSE is shipped; the complete MIT terms were read in
its README (hash in notices). This retrieval is resolved, not waived. Concat's
MIT metadata and authorship are retained; no downloaded implementation shipped.
The accidental documentary fetch of concat-map 0.0.1 was **not** selected or used.
All newly recorded notice hashes were recomputed against retrieved bytes: MATCH.

`TestFullProfileAssetCertification` executes the independently source-extracted
ordered full-content hash assertions: 27 core modules, 19 top-level + 2 bugs + 2
script typos, 27 warning templates, 8 hosted defaults and 15 overrides. Every
entry participates; no sampling or target-derived expectation. The executable
`TestNormalizerWarningProductionCoverage` reaches **all 27 warning productions**,
including fixer-only warnings that extras would pre-delete. This certifies full
tables/warning-family coverage, **not** every raw-envelope rule (see §4).

## 3. Test Evidence

Actual toolchain `go1.27.3 darwin/arm64`; module and pins unchanged. Final commands
after the last code edit, from `target/`, canonical go.mod/go.sum, no isolated modfile:

| Command | Observed result |
|---|---|
| `go test -count=1 ./...` | PASS all 21 tested packages; cmd has no tests |
| `go test -race -count=1 ./...` | PASS all 21 tested packages |
| `go vet ./...` | PASS, exit 0 |
| `go build ./...` | PASS, exit 0 |
| `go build ./cmd/license-checker` | PASS, exit 0; actual binary installed to approved temp `f003-static/bin/license-checker`, only newly built repo binary removed |
| targeted installed/npmsemver/root suites | PASS, including raw producing regressions and complete warning/data inventories |
| `go test ./internal/npmsemver -run '^$' -fuzz=FuzzAdapter -fuzztime=2s -parallel=2` | PASS, 23,688 executions; not an exhaustive fuzz proof |

Additional explicit verbose producing-map/15-P-seam/25-executable-cell/integrity
run passed. Installed target binary was then invoked **50 times** against a fresh
copy of the immutable installed tree: stdout and `--out` for all 25 cells;
report/stdout/stderr exact, both statuses 0. All 75 original asset SHA256/lengths
verified **before** ROOT-only expected-copy substitution. Help status 0; version
status 1. No source process participated.

### Branch-to-test additions (earlier complete graph/coordinator inventory below retained)

| Contract family | Executed assertion |
|---|---|
| 25 JS spaces and nonspaces | TestCompleteECMAScriptSpaceSet; TestFullProfileWhitespaceGrammar; TestECMAScriptWhitespaceGrammar |
| Raw fallback line anchors; legacy URL protocol before path decoding | TestFullProfileLineTerminatorsAndURLProtocol |
| Boxed optional/bundle assignment, warning evaluation and ordering, own/inherited method shadow, ordinary proto assignment | TestFullProfileDependencyContainersAndWarnings; TestFullProfileWarningSerializationAndBoxedProperties |
| Native/SCP/shortcut malformed percent, invalid UTF-8, fragment/query in repository and dependencies | TestFullProfileNativeHostedDecodeFailures |
| Supported/unsupported hosted protocol/path and auth plus raw replacement tokens | TestHostedProtocolAndRepresentationMatrix; TestHostedForms; TestHostedCompleteTemplateContent |
| Every warning/template/core/typo content | TestNormalizerWarningProductionCoverage; TestFullProfileAssetCertification |
| Version length/trim/large identifiers and prerelease comparison | TestPinnedNumericIdentifierAndLengthBoundaries; TestGrammarProductionBoundaries |
| UTF-16 transform consumers, not a fabricated model defect | TestNormalizerUTF16TextConsumers |
| Real producing scope after boxed assignments; raw range grammar; hosted-read recovery | TestF003FullProfileProducingRegressions |

## 3a. Golden-Output Parity Evidence

For each cell below the fixture is
`specs/fixtures/source-derived/cases/<row>/expected/<column>.{report,stdout,stderr}`.
Every cell asserts byte equality and status 0 through the producing target CLI;
`internal/scan.TestInstalledProducingRecordGolden` separately asserts the five
ordered produced `cases/<row>/input-records.json` maps and callable reports.

| Case / flags | tree | json | csv | markdown | summary |
|---|---|---|---|---|---|
| I-all | identical | identical | identical | identical | identical |
| I-production / production | identical | identical | identical | identical | identical |
| I-development / development | identical | identical | identical | identical | identical |
| I-both / production+development | identical | identical | identical | identical | identical |
| I-direct / direct via Defaults | identical | identical | identical | identical | identical |

Only normalization: **ROOT-SUBSTITUTION**, `<ROOT>` in temporary input and expected
copies. No trim, line-ending conversion, reordering, color removal or source
fixture mutation. P normalized-node fixtures remain separate, not raw-normalizer
evidence. Original manifest: 139328 bytes,
`906f4367e008baeb4fc4a90b4078864124c10ccffdf094e4ac8f5c80ed89fe87`;
coverage.json: 6008 bytes,
`76f3052d8a67a80d484bc97ef4f8d0deb1e6d55dc5514a4ddd8b7930507b98c7`.

| Map fixture row | Original bytes | SHA256 |
|---|---:|---|
| I-all | 243 | 614f39cae423583272cad9914236a1538fa8feb8f27ed3046153b633aab9bc1d |
| I-production | 152 | 020a5e9c10fd5a4654d03a72b40ad5f40dd4fa9e09663fef6577cb9f5a5217bc |
| I-development | 160 | d08fedcb5ce382f3566565fdded8e3b26dc31efe1ed5a6da4d0d1bf5f84125d1 |
| I-both | 69 | 67ca1daf4695fe1aaca37348fa6238e6e98a61757150d5955d844dc7c361904b |
| I-direct | 243 | 614f39cae423583272cad9914236a1538fa8feb8f27ed3046153b633aab9bc1d |

## 4. Residual Risks / Exact Unchecked Count

**Six unchecked boxes: T027, T056, T057, T061 and both completion handoffs.**
PLAN.md additionally retains WP-03 branch acceptance, WP-09 complete mapping and
the overall WP completion box: three plan boxes, **nine across PLAN + TASKS**.
T011 static inventory and T060 attribution/scheduling comments are completed by
the evidence above. Passing tables and matrices does not discharge the following:

- **Concrete unresolved raw-envelope branch:** `ReadWithWarnings` rejects every
  non-ObjectKind value before extras. Pinned read-json extras/normalize/fixer are
  non-strict and accept an array with named metadata properties. Further,
  read-installed.js:400–406 `copy` maps arrays recursively, **dropping their
  named metadata properties**, unlike its object copy. Current normalizer's
  early Type return instead triggers synthetic-root recovery, changing graph
  selection. Example raw `[]` plus an installed dep under production: source
  array normalization/copy must not become a synthetic ANY-required root.
- A correct fix needs real Array-valued manifest metadata and resolver copy/
  annotation handling with typed integration assertions. `model.Value/Array`
  already represents this; `Node.Manifest *Object`/normalizer consumer assumptions
  are the limitation. **Do not invent a model bug, convert arrays to plain objects,
  or copy only their Properties bag**: each loses source-observable type/copy/
  reference behavior. No such fake consumer bridge was committed here.
- T027 remains open for this envelope branch and complete raw type/error-timing
  certification (including primitive extras timing); T056 remains open because
  that raw branch cannot be mapped to a passing correct assertion. T057's data/
  attribution portions are certified, but its full-rule correspondence and
  T056 prerequisite remain unsatisfied. T061 and both handoffs depend on those.

These are **unapproved implementation gaps**, not compatible/out-of-scope rows,
not historical-provenance blockers and not missing CLI/module/sibling work. The
four previously listed defects are no longer reasons to leave tasks unchecked.
Historical authentication remains waived/unproven; maintainer live differential
remains outside this flow. No phase/use-case completion is claimed.

## 5. Traceability

FR-302/305, WP-02/03 → whitespace/semver/dependency/host/warning/UTF-16 repairs;
FR-307/SC-303, WP-09 → unchanged five producing maps, 25 real CLI cells and fixture
hash verification; T011/T016/T028 data requirements → full tables and transitive
source/license inventory; SC-304/T056/T057 → explicit residual array-envelope
contract above, rather than concealing it behind fixture success. SPEC and
ARCHITECTURE are unchanged; only F-003 PLAN/TASKS/BUILD progress is updated.

---

# Previous F-003 Audit Evidence — superseded checkpoint

This section supersedes checkpoint status prose below. Full-profile certification
is **still unfinished**; passing fixture matrices does not certify every pinned
normalizer branch. No historical parity/workflow completion is claimed.

## 1. Implementation Scope

Actual fileio/nodepath/npmsemver/installed/scan/legacy and root Checker code/tests
were inspected. Current code includes the real coordinator and runnable CLI, all
callable facades, per-scan state, repeated linked scans, shared references and
Stack. Former missing-package/checksum/CLI blockers in old checkpoints are resolved.

Substantive regression-first repairs in installed/{extras,normalizer,fixers,hosted}.go:
- Restore read-json's deliberately wildcard `.bin` prefix, not literal `\.bin`.
- Bin-reference warnings run outside private normalizeData-warning suppression.
- Bundle filtering emits new-dependency/invalid-member warnings in per-item order.
- Use ECMAScript trim (BOM included, U+0085 excluded) for AUTHORS/person/name/
  description/gitHead sites covered by the audit.
- Hosted shortcuts preserve nested project components; query is part of selected
  native URL path matching; invalid ref encoding/UTF-8 propagates terminally.
New audit_regression_test.go failed first for the incorrect behaviors and passes
after repairs. Raw assets were read statically, never installed or evaluated.

## 2. Build Steps

Inventory every open line; read architecture full-profile rules and current raw
normalizer/resolver tests; reread read-json/fixer/hosted algorithms and licenses;
add independent failing examples; repair code; rerun targeted/canonical checks;
retain unfinished full-profile tasks rather than relabel their gaps compatible.

## 3. Test Evidence

All actual package tests and committed fuzz seeds pass; full uncached test/race,
vet, build and explicit binary help/version checks pass. Exact commands/toolchain/
pins are in F001's current BUILD section. Targeted command:
`go test ./internal/policy ./internal/spdxcompat ./internal/npmsemver
./internal/installed ./internal/scan ./internal/legacy ./internal/fileio -count=1`.
Bounded FuzzAdapter: 67450 executions with -fuzztime=2s -parallel=2, no failure.

Named inventory beyond compact fixtures: runtime_test (native faults/shared
realpaths/glob patterns/cancellation), lifecycle_test (scoped/physical/hoisted
faults), logical/branches_test (all graph/depth categories), certification_test
(raw failure categories/mutable projection), sparse_test (holes/presence),
profile/hosted_test (complete data), scan scanner/real-seams/traversal/options/
derivation tests (timing and forwarding), legacy sparse/stack tests, external
root checker tests (repeated modified files/link targets and independent instances).

## 3a. Golden-Output Parity Evidence

| Producing rows / flags | Byte coverage | Outcome |
|---|---|---|
| I-all, production, development, both, direct | scan.TestInstalledProducingRecordGolden maps + TestExecutableInstalled25GoldenCells, all five modes | identical static maps/report/stdout/stderr, status 0 |
| P normalized-node forwarding, 15 rows | TestNormalizedPSeamsThroughCoordinator; callable 75-mode matrix | identical; not raw-normalizer evidence |
| full report manifest | TestManifest179 / TestImmutableModeFixtureIntegrity, six structural cells separately | identical existing byte cells; structural compatible cells |

Allowlist: only documented `<ROOT>`/`<CASE>` input and expected-copy substitutions
at these seams; original report SHA256/lengths verified first. No trim, reordering,
ANSI removal or CR/LF rewriting. Deep cutoff/hoists/cycles/peers/links are structural
tests, not inferred from the shallow I-direct fixture. All fixtures remain unchanged.

## 4. Residual Risks / Exact Remaining Work

T027/T056 and therefore T061 are not certified. Concrete code-review gaps inside
the normative profile still need independent regression tests and repairs:
- Go regexp `\s` remains at raw fallback/dependency/keyword grammar sites, unlike
  JS whitespace (e.g. BOM); correcting AUTHORS trim alone does not fix these.
- Native hosted malformed percent escapes can fail in net/url parsing as an
  unrecognized host instead of the selected decodeURIComponent terminal failure.
- Optional/bundle dependency assignment into truthy primitive/array containers
  still uses object-only ensure in some branches rather than every selected boxed
  property operation; malformed warning-value serialization also needs auditing.
These are unfinished implementation/certification work, **not** newly approved
compatible departures, historical-provenance blockers or scope cuts. No failing
golden exists; the matrices do not cover these raw-normalizer cases. Their full
branch/transitive correspondence audit T057 remains open with T011/T060 until the
complete profile/data/attribution handoff is certified. Existing graph/coordinator
tests remain valid; do not reopen settled CLI/facade/checksum work.

## 5. Attribution / Traceability

T006: fileio native tests plus injected installed/deliver failure suites. T028:
TestCompleteSelectedData, TestHostedCompleteTemplateContent and
TestRawNormalizedProjectionRetainsMutableView. T055: real 25-cell executable
matrix. T058/T059: commands above. Stack's source/LICENSE BSD-3-Clause terms and
source application notice now appear in THIRD_PARTY_NOTICES.md. Seven upstream
normalizer/resolver/host/glob/semver licenses were independently retrieved and
hashed there. Full prior static algorithm/table URL/hash inventory is retained
below; reread read-json/fixer/hosted files matched those hashes. Complete tables:
27 core names, 19 top-level/2 bugs/2 script typos, 27 warnings, 8 host defaults/
15 overrides; all content hash tests pass. That data completeness is not a claim
that every algorithm branch has been implemented/certified.

---
## Archived implementation checkpoints (not current status)

# F-003 Build Evidence

## Latest coordinator / callable handoff — 2026-10-27

This section supersedes missing-policy/coordinator/Checker statements in the
historical checkpoint retained below. **F-003 is not declared complete**: the
CLI/binary final gate and the explicitly unchecked exhaustive normalizer/asset
certification criteria remain open. No delegation, source execution/install,
fixture/oracle mutation, Git/staged operation, or sibling-owned implementation
change was performed. SPEC and ARCHITECTURE were read, not edited.

### 1. Implementation Scope

- Added `target/checker.go`: public `New`, `Checker.Scan`, aliases and retained
  standalone `NewStack`/`Stack`; real construction uses filesystem/semver/SPDX →
  style/diagnostics → loader/projector/classifier/deriver → normalizer/resolver/
  selector/scanner plus parser/renderer/output. No internal package imports root,
  no CLI import, constructor scan, automatic defaults, or preflight in Scan.
- Added `internal/scan/scanner.go`; published Selector/Logger in contracts.go
  against actual **policy-owned** PreparedPolicies/PreparedExclude/PolicyOptions.
  Resolver error remains pending while usable graph is flattened. PrepareExclude
  runs immediately after flatten, even empty/falsy, before UTF-16 sorting and
  NormalizeRecord→KeepUnknown. Empty replacement precedes restrictions/enforcement.
  Every terminal path returns a zero ScanResult, never CallbackErr completion.
- `scan/options.go` now uses ordinary property access for unchanged option views.
  Options are the caller's original mutable object, not a normalized copy.
- A bounded F-003 path audit found `path.Dir` cleaned intermediate spelling and
  `path.Join` dropped trailing separators, unlike the specified Node operations.
  `TestLexicalSpellingAndTrailingSeparators` first failed six assertions; the
  owned nodepath adapter now preserves lexical dirname components/repeated slashes
  and join trailing slash (Resolve still removes it). Context7 Node.js path docs
  (`/websites/nodejs_api`, dirname/normalize/join) confirmed the distinct contracts.
  No source runtime or model semantics were changed. All producing bytes remain
  unchanged; native escape tests remain confined to temporary trees.
- Actual leaf APIs are `customformat`/`orderedjson`, not the architecture's
  provisional `config` package spelling, and `scan.DeriveAdapter` bridges
  `Deriver.DeriveObject` without changing F-004 behavior. The synchronous config
  Reader adapter uses Background for its one read; Scan checks cancellation on
  both sides. No context is retained by Checker.
- Existing producing I test now uses the **complete concrete scanner/selector**,
  then real renderer/delivery for 25 callable report cells. Added 15 normalized
  P producing cases/variants, typed pre-final checks, mutable README assertions,
  and direct adapter nil-args/relative-base variants.
- Added coordinator event/error/order tests, external-public construction/Scan/
  Stack tests, native operation cancellation/text tests, npm grammar-production
  boundaries, and resolver root/next faults/shared-realpath links/installed
  optional/link-dev/glob pattern tests. These are structural contracts independent
  of compact golden trees; no fixture-ID switch exists in production.

### Exact Checker contract for F-001/F-002/F-004/F-006/F-007/F-009

```go
// Root aliases (model remains publicly importable):
type Environment = model.Environment
type ScanOptions = model.ScanOptions
type ScanResult = model.ScanResult
type ParseOptions = model.ParseOptions
type DeriveOptions = model.DeriveOptions
type Node = model.Node
func New(Environment) *Checker
func (*Checker) Scan(context.Context, ScanOptions) (ScanResult, error)
type Stack = legacy.Stack
func NewStack() *Stack
// Add(func([]model.Value)(model.Value,error)) func(...model.Value) error
// Test(); Done(func(model.Value,*model.Array,model.Value),model.Value)
```

Other root receiver-wrapper owners must reuse these **already constructed private
fields**, not construct duplicates or edit checker.go concurrently:

| Owner | Checker collaborator |
|---|---|
| F-002 | `c.parser *args.Parser`; captured `c.env model.Environment` |
| F-004 | `c.classifier *derive.Classifier`; `c.deriver scan.DeriveAdapter` with `Derive(ctx,*model.Node,model.DeriveOptions)` and `NormalizeRecord`; raw producer available as `c.deriver.Producer` |
| F-006 | `c.renderer *render.Renderer` (existing package-level helpers are unchanged) |
| F-007 | `c.output *deliver.Writer` |
| F-009 | `c.loader *customformat.Loader` (`Load(Value) Value`) |
| F-001 | `scan.New(resolver,deriver,selector,loader,logger)` implements Scan; CLI may follow architecture's own composition recipe. F-002 `args.Inputs` is available; refresh Render.CustomFormat from ScanResult before rendering. |

`c.scanner`, `c.selector`, `c.logger` are also the concrete constructed components.
There is no public service locator or injectable facade constructor. Injected
resolver-with-data/error tests use consumer interfaces in scan; public external
tests use only root/model and actual filesystem. Environment snapshots copy argv/
env; New performs no reads/writes. Resolver/normalizer/selection state remains
invocation-local, including repeated Scan on one Checker. Caller mutation of a
shared options bag concurrently is unsupported. Stack is retained separately and
never used by Scan.

### 2. Build Steps

1. Read required SPEC/PLAN/TASKS/ARCHITECTURE and actual F-002/004/005/006/007/008/009
   contracts. Context7 `/websites/go_dev_doc` was explicitly queried for Go
   internal/public construction, context and error boundaries; no new dependency.
2. Implement distinct coordinator timing and terminal/pending channels, then
   concrete Checker composition with the existing adapter/loader seams.
3. Extend existing golden-producing tests (unchanged expectations), add public,
   instrumented, real-policy and normalized-P tests; run targeted tests while
   expanding runtime/grammar/native structural assertions. Coordinator tests were
   added alongside implementation, **not claimed as a red-first history**. The
   committed I/P expectations predate this work and were never regenerated.
4. Synchronize owned task/plan checklists by proven acceptance, retaining open
   full normalizer/provenance and CLI gates. Actual files consolidate planned
   splits: semver lives in adapter.go + grammar_test.go; resolver/unmet/peers in
   resolver.go; glob in extras.go + runtime_test.go; coordinator order/tokenizer/
   error/configuration cases in scanner_test.go + real_seams_test.go; producing
   installed tests in internal/scan/installed_fixtures_test.go; public lifecycle
   in checker_test.go. Planned filenames are not additional missing implementations.

### 3. Test Evidence

Canonical commands, from `target/`, actual go1.27.3 darwin/arm64 (module unchanged):

| Command | Result |
|---|---|
| `go test ./...` and final `go test -count=1 ./...` | PASS all 19 present packages |
| `go test -race ./...` | PASS all present packages |
| `go vet ./...` | PASS |
| `go build ./...` | PASS, library build only |
| `go build ./cmd/license-checker` | FAIL: directory absent; retained final gate, F-001 owner |

Final rerun after the last owned edit: the four successful commands above were
executed canonically, with no isolated modfile; `go build ./cmd/license-checker`
still failed with `directory not found`. No live-source run was used. Unchecked
T055/T059 are not satisfied by these callable/library results.

#### Branch-to-test certification / remaining limits

| Normative branch | Named assertion(s) |
|---|---|
| Resolver 1: depth types, forwarding, dev, per-call state | TestDepthRule; TestCallableVersusDefaultsAndDevForwarding; TestPublicConstructionScanStateAndOptions |
| Resolver 2: scoped/dot inventory, ignored errors, synthetic root; lstat/realpath next faults | TestScopedInventoryAndFaults; TestSyntheticRootCancellationAndMissingPath; TestResolverNextFaultsAndRootFailures |
| Resolver 3–4: ANY, name/range/tag, saved declarations/annotations/physical cache | TestLinkStopScopedAndInvalid; TestDevScopeAndPhysicalConflicts; TestResolverNextFaultsAndRootFailures; TestResolverSharedRealpathAndInstalledOptional; TestResolverInvalidChildrenSlotOrderAndRootPeers |
| Resolver 5–6: parent-depth self-child, installed slot replacement, optional strings vs installed object | TestDepthRule; TestOptionalPeerDevAndRepeated; TestResolverSharedRealpathAndInstalledOptional |
| Resolver 7: children-first inherited/shared/cyclic logical edges, mismatch logs, unmet/link stops | TestHoistedSharedCycle; TestHoistedMismatchLogsAndMissingPeers; TestLinkStopScopedAndInvalid |
| Resolver 8–9: root/nonroot peer/missing/invalid; required/dev/root/link extraneous | TestOptionalPeerDevAndRepeated; TestHoistedMismatchLogsAndMissingPeers; TestDevScopeAndPhysicalConflicts; TestResolverSharedRealpathAndInstalledOptional |
| Resolver 10: per-scan lifetime, change/cancel/retry and independent Checkers | TestOptionalPeerDevAndRepeated; TestSyntheticRootCancellationAndMissingPath; TestResolverMidReadCancellationAndRetry; TestPublicConstructionScanStateAndOptions; TestPublicLinkLifecycleAndSnapshot |
| Traversal 1–2/4–6: identity, current-first, dedup/subtree, shared mutation, integer key enumeration, invalid postorder, unmet | TestFirstIdentityCycleInvalidPostorder; TestTraversalCoercionIntegerOrderAndOrdinaryIdentity |
| Traversal 3: four prune combinations and extraneous root | TestPruningMatrix |
| Coordinator exact order, UTF-16 surrogate-pair before BMP, per-record adjacency | TestCoordinatorExactOrderAndUTF16 |
| All terminal seams vs pending resolver error, empty before/after restrictions | TestCoordinatorErrorAndEmptyChannels; TestCoordinatorExcludeBeforeEmptyEvenFalsy |
| Real null.map timing empty/nonempty, normalization→onlyunknown, private→policy emit once, ErrorValue vs null failure | TestRealTokenizerNormalizationPolicyAndConfig; TestPublicCustomPathMutationAndTerminal |
| P normalized-node/full derivation vs upstream raw normalization | TestNormalizedPSeamsThroughCoordinator (15); TestDeriveAdapterOriginalArgsAndRelativeBase |
| Complete used glob patterns, dot/mark/nocase/symlink depth, permission/cancel | TestGlobProfilePatternMatrixAndFaults; TestScopedInventoryAndFaults |
| Raw BOM/fallback/duplicate/type/order; every fixer family/extras; sparse consumers | TestRawNormalizationExtrasAndOrder; TestBOMFallbackSentinelAndInvalid; TestFixerTypesWarningsAndDeclarations; TestNormalizerMalformedAndPrimitiveCells; TestReadmeGlobGitDetachedAndPrivateWarnings; sparse_test.go suites |
| Additional raw malformed fallback/cancel/bin/name/readme/repository types, string/hosted declarations, sentinel descriptions and glob-stage IO precedence | TestRemainingRawReadAndFixerCategories; TestExtrasFailureTimingMatrix (primitive extras writes remain no-ops; later fixer owns failure) |
| Raw normalized arbitrary metadata→real projector, identity/type retention, later mutable README | TestRawNormalizedProjectionRetainsMutableView |
| npm grammar families, invalid nonrange/tag/URL, same-OR prerelease tuples, loose hyphen identifier | TestGrammarProductionBoundaries; TestGrammar; FuzzAdapter seed corpus |
| Native byte/truncate/path/link/cancel and Node replacement decoding | TestSnapshotLinksTruncateCancel; TestAllNativeCancellationAndFailureOperations; TestNodeReplacementDecoding; TestPOSIX; TestLexicalSpellingAndTrailingSeparators |
| Retained public sparse/repeated Stack and all original args | TestPublicStackSparseAndRepeated; TestOutOfOrderOwnSlots; TestSparseRepeatedAndTerminal |

This certifies the named structural rows, not every adversarial normalizer/
hosted URL/native-error branch. Exhaustive raw-normalizer/asset audit (T027/028,
T056/057) remain unchecked. Public warning/link lifetime T054 is now covered:
read-installed uses a nil warning sink, while raw ReadWithWarnings verifies
per-call suppression isolation independently.
No statement-coverage percentage is substituted for those criteria.

### 3a. Golden-output evidence — current producing seams

Immutable fixtures remain at `specs/fixtures/source-derived`, read directly by
table-driven tests. Actual F-002 Defaults → Inputs supplies Scan/Render/Delivery
views once; callable Scan itself does not default. Five I maps use byte equality after actual installed
filesystem → normalizer → resolver → derive → policy coordinator. Each row's
five report modes then use actual render/deliver; `.report`, `.stdout`, `.stderr`
are all compared with `bytes.Equal`. These **are not binary invocations**.

| Case/flags | Map fixture | Each mode fixture under `cases/<id>/expected/` | Outcome |
|---|---|---|---|
| I-all | cases/I-all/input-records.json | tree/json/csv/markdown/summary × .report/.stdout/.stderr | identical |
| I-production production=true | cases/I-production/input-records.json | tree/json/csv/markdown/summary × .report/.stdout/.stderr | identical |
| I-development development=true | cases/I-development/input-records.json | tree/json/csv/markdown/summary × .report/.stdout/.stderr | identical |
| I-both both=true | cases/I-both/input-records.json | tree/json/csv/markdown/summary × .report/.stdout/.stderr | identical |
| I-direct direct=0 | cases/I-direct/input-records.json | tree/json/csv/markdown/summary × .report/.stdout/.stderr | identical |

P rows (each `cases/<id>/input-records.json`) are asserted by
TestNormalizedPSeamsThroughCoordinator: P-001, P-002, P-003, P-004, P-005, P-006,
P-007, P-008, P-009, P-010, P-011, P-012, P-013, P-001-unknown and P-011-csv:
**all identical** at their normalized-node producing seam. Typed pre-final fields
and mutatedNode assertions are also checked, not just final serialization.
They do not prove raw manifest normalization.

Explicit normalization allowlist: **only `<ROOT>` substitution** in temporary
input/expected copies; no trimming, ANSI stripping, reordering, or newline repair.
Record maps are serialized in committed JSON layout (two spaces plus file LF),
not normalized after comparison. Committed expectations were not edited or
generated from target output. Historical authentication remains waived/unproven.

### 4. Residual Risks / owner handoff

1. **F-004 sparse license-array bug remains owner-local**, not a model change:
   `internal/derive/licenses.go` iterates raw `v.Array().Elements` and appends one
   output item per backing slot (currently lines 61–82); no LookupIndex/map hole
   preservation. For input length 2 with absent index 0 and present index 1 MIT,
   source Array.map leaves output 0 absent, while this loop appends own Undefined
   at 0. A present Undefined must remain present; a hole must remain absent. A
   length-preserving fresh Array with LookupIndex + DeleteIndex/SetIndex fixes
   this in the producer; no coercion/model/scan-adapter change is justified.
   Analysis license-array mapper table (index:125–133) and F-002 sparse contract
   supply exact evidence. No sibling file was edited and no buggy behavior was
   silently accepted as parity.
2. Final CLI/main wiring and 25 **binary** golden cells remain F-001's gate;
   `go build ./...` is not an executable substitute.
3. Full exhaustive normalizer/transitive-license/asset certification remains
   explicitly unchecked. Structural coverage is
   substantially extended, not claimed as a proof over all runtime inputs.
4. Configuration loading's fixed context-free producer can only observe scan
   cancellation before/after its synchronous read. Debug writer errors are
   terminal; resolver's void log seam retains its first diagnostic failure and
   stops before derivation. Native scheduling/per-scan riSeen remain declared
   compatible choices, not historical runtime identity.

### 5. Traceability

FR-301 → unchanged ResolverOptions plus real defaults comparison/deep public test;
FR-302/305 → resolver/normalizer structural tests and concrete installed producing
maps; FR-303 → traversal coercion/order/dedup/postorder tests; FR-304/306 → Scanner
event/error matrix and real policy/config tests; FR-307 → five I maps, 25 callable
mode cells and 15 P producing bytes, with binary gate still open. WP-06/07/08
coordinator/facade work is implemented; WP-09 final CLI/audit is not complete.

---

## Historical earlier checkpoint (superseded where noted above)

2026-10-27 — **partial implementation; NOT complete or release-ready**.
Profile: static-compat-v1. Expectations are committed source-derived contracts,
not authenticated source captures. No source installation/execution, JavaScript
runtime, Git operation, fixture modification, staged-deletion operation, sibling
implementation edit, module-file edit or nested delegation was performed.

## 1. Implementation Scope

### Bounded sparse-array integration repair (2026-10-27)

This checkpoint supersedes the old checksum and sparse-representation blockers
below. F-001 fixed the canonical module checksum; F-002 published
`Array.LookupIndex/SetIndex/DeleteIndex`. Changed only F-003-owned
`internal/installed/{properties,extras,fixers}.go`, `internal/legacy/stack.go`,
new `sparse_test.go` in both packages, and this use case's progress documents.
No model semantics, resolver algorithm, fixture, module, source or sibling code
changed. No delegation, source execution/installation or Git operation.

Implementation sequence was test-first: new presence/filter/map/script/Stack
regressions failed against the old implementation (deleted slots still present,
hole-generated warnings/person faults, dense Stack gaps); migrated indexed
mutation and loops, then reran targeted and full canonical checks.
CGC `find_code(setProperty,/workspace)` had no indexed match, so the actual target
was inspected. Context7 `/golang/go` confirmed ParseUint's syntax/range behavior;
canonical spelling additionally requires FormatUint equality and excludes 2^32-1.

- Normalizer indexed writes now return/propagate SetIndex errors, extend with
  absent gaps, and restore own presence for explicit Undefined. Deletion uses
  DeleteIndex and preserves length. Only canonical decimal 0..4294967294 is an
  index; `01`, `-0`, `+1`, `1.0`, `4294967295` etc. stay ordinary extras.
- Filters compact only present indexed items. Deprecated dependency forEach
  skips holes; bin forEach skips holes and still ignores falsy present Undefined.
  People map preserves both leading/trailing gaps and original length, ignores
  extras, and still raises Type/person.name for **present** Undefined/null.
- Stack out-of-order error/result assignments create absent gaps, not present
  Undefined fillers; an explicit Undefined result remains an own slot. Callback
  timing, repeated completion, error-array length and terminal fn behavior remain.

#### Complete F-003 array/graph-loop audit

| Loop/site | Required presence behavior / evidence |
|---|---|
| extras script cleanup; fixer scripts | OwnKeys skips holes, visits present Undefined then deletes it; retained string slots/extras remain in place; TestScriptCleanupLeavesHoles |
| files/keywords/bundleDependencies filter | LookupIndex skips holes without warning, present Undefined warns/removes; dense compact result; TestSparseNormalizerFiltersAndPeopleMap, TestPresentUndefinedFilterWarning |
| deprecated dependencies/dev/optional forEach | LookupIndex skips holes; existing nonstring guard still ignores explicit Undefined; exact resulting declaration keys asserted by TestSparseNormalizerFiltersAndPeopleMap |
| bundle dependency insertion forEach | LookupIndex; input already compacted by filter; no densification of source holes |
| maintainers/contributors map | LookupIndex plus DeleteIndex/SetIndex on fresh length-preserving result; TestSparseNormalizerFiltersAndPeopleMap, TestPeopleMapTrailingHolesAndExtras |
| bin extra expansion forEach | LookupIndex, original truthiness/type rules; TestSparseBinForEach |
| AUTHORS, man glob, keyword split, declaration split output construction | Newly constructed dense arrays, direct append intentionally retained; no sparse input/reslice |
| normalizer bin warnings/clone; resolver declaration/optional/peer/dev loops | Ordered Object.Keys on normalized object bags, not Array.Elements; unchanged |
| resolver inventory/children/inheritance/unmet/unmark; Node Sync/Dependency/SetEdge/DeleteEdge; scan Flatten | Native dense name/edge slices plus Object.Keys; a missing edge is deletion, never an Undefined array filler; no sparse-array iteration or change required |
| Stack | SetIndex for both indexed stores, Elements length only for error-null decision; TestOutOfOrderOwnSlots plus TestSparseRepeatedAndTerminal |

Tests also assert index-name boundaries without allocating a huge array and
delete/restore/extend/OwnKeys/LookupIndex behavior (TestArrayIndexNames,
TestArrayPropertyMutationPresence). Normalizer/Stack consumers use no direct
indexed writes. New tests apply **no normalization** and modify no fixtures.
This closes the assigned sparse-loop audit, not every normalizer/runtime branch.
Sibling F-004 `derive/licenses.go` still ranges raw Elements and appends mapped
values; sparse license-map semantics need that owner's audit, not a local model
change. This bounded repair makes no claim that sibling arrays are certified.

#### Canonical validation, current checkout

Actual toolchain: go1.27.3 darwin/arm64. From `target/`, without isolated modfile:

| Command | Observed result |
|---|---|
| `go test ./internal/installed ./internal/legacy ./internal/scan` | PASS after repair |
| `go test ./...` | PASS all 14 present packages |
| `go test -race ./...` | PASS all 14 present packages |
| `go vet ./...` | PASS exit 0 |
| `go build ./...` | PASS exit 0; libraries, not executable acceptance |
| `go test -count=1 -run TestInstalledProducingRecordGolden -v ./internal/scan` | PASS all five unchanged I-all/production/development/both/direct producing-map byte comparisons |
| `go build ./cmd/license-checker` | FAIL directory absent; F-001 late wiring still required |

Section 3a's five golden fixture/flag rows and ROOT-only allowlist still apply:
actual normalizer/resolver/Flatten/F-004 producer, exact ordered record-map bytes,
not renderer-injected records. No five-mode binary claims or historical parity
promotion. Full F-003 coordinator/facade/25-report-cell gates remain unchecked.

#### Stable handoff to the F-005 filter builder / coordinator dependency

`internal/policy` does not yet exist. Publish **policy-owned** PreparedPolicies,
PreparedExclude and PolicyOptions first; no dependency on Scanner/Checker/CLI.
Keep the architecture's separate methods exactly:

```go
PreparePolicies(*model.Object) (policy.PreparedPolicies, error)
PrepareExclude(model.Value) (policy.PreparedExclude, error)
KeepUnknown(*model.Object, model.Value) (bool, error)
ApplyRestrictions(*model.Object, policy.PreparedExclude, policy.PolicyOptions) (*model.Object, error)
Enforce(*model.Object, policy.PreparedPolicies) error
```

PolicyOptions keeps Value-valued OnlyUnknown/Exclude/Packages/ExcludePackages/
ExcludePrivatePackages/FailOn/OnlyAllow. These signatures describe the future
scan.Selector interface (do not prefix types with policy inside package policy).
CLI-only Preflight stays outside callable scan. F-005 may now consume unchanged
ordered model values, shared record objects, actual F-004 NormalizeRecord, and
the complete F-003 graph/traversal API listed below without waiting for a facade.
Array policy loops must distinguish absent slots via LookupIndex from present
Undefined; use OwnKeys for Object.keys semantics, never infer presence by Kind.

Once declarations land, F-003 can publish Selector and implement Scanner with
injected early contracts, preserving PreparePolicies before Resolve and
PrepareExclude **after Flatten even empty, before sort/finalization/empty error**.
NormalizeRecord then KeepUnknown runs per sorted record; pending resolver error
belongs only to coordinator, never policy. Restrictions/Enforce follow empty
replacement; terminal policy/tokenizer failures never become CallbackErr.
No collapsed Apply or locally invented prepared types are supplied. Concrete
policy implementation then unlocks real-seam tests, Checker and later F-001
executable/25 report-mode producing acceptance. Config's current loader needs the
previously documented FS composition adapter as well.

- `target/model/{graph,result,derivation_options}.go`: public ordered graph edges,
  cyclic/shared manifest views, annotations, saved declarations, un-defaulted
  resolver/derivation options and callback-result carrier. `Node.Sync()` reflects
  annotations and edge references without copying descriptors. Later F-004 README
  writes remain visible through all logical references. Existing truthy manifest
  `path` values retain their type; internal Path is a filesystem spelling.
- `target/internal/fileio/`: cwd-bound IO, native unsorted directory enumeration,
  link-aware stat/lstat/realpath, truncate writes, cancellation and shared
  maximal-subpart `DecodeUTF8`. `nodepath/`: POSIX lexical operations.
- `target/internal/npmsemver/adapter.go`: npm-loose lexing, comparator expansion,
  partial/x/star/tilde/caret/hyphen/AND/OR, loose comparator filtering, same-tuple
  prerelease admission; pinned Masterminds is used only for comparison. No global
  coercion flags or Masterminds constraint grammar is used.
- `target/internal/installed/`: raw ordered manifest/BOM/static-comment reads,
  extras and normalization fixers, complete core/typo/warning/template tables,
  per-call logical resolver, hoist/cycle/link/depth/peer/optional/dev/extraneous
  stages. This is a general logical resolver, not a fixture-ID switch or a
  physical-only walker. **Every normalization/runtime edge has not yet been
  certified**; see residual work instead of treating the small fixture as proof.
- `target/internal/scan/`: consumer contracts, current-first traversal, original
  option forwarding and F-004 adapter. No coordinator or selector substitute.
- `target/internal/legacy/`: separately callable indexed Stack, never a scan
  dependency. `target/THIRD_PARTY_NOTICES.md` records current port attribution.
- Named tests alongside all these packages; original immutable I fixtures are
  consumed directly from specs, not regenerated or changed.

### Exact exported handoff

```go
model.Edge{Name string; Node *Node; Unmet Value}
model.Node{Manifest *Object; Path,RealPath,RealName string; Parent *Node;
  Root,Extraneous,Link,Invalid,PeerInvalid bool; Depth int;
  Declarations *Object; Edges []Edge}
model.NewNode(*Object) *Node
(*Node).Dependency(string) (Edge,bool)
(*Node).SetEdge(Edge); (*Node).DeleteEdge(string); (*Node).Sync() *Object
model.ResolveOptions{Start,Depth Value; Dev bool; Log func(string,...Value)}
model.DeriveOptions{CustomFormat,Unknown,BasePath,Color Value; OriginalArgs *Object}
model.ScanResult{Records *Object; CallbackErr error; CustomFormat Value}

fileio.OS{CWD string} // context-first ReadFile/Stat/Lstat/ReadDirNames/Realpath/
                     // MkdirAll/WriteFile, matching actual F-004 FS methods
fileio.DecodeUTF8([]byte) string
nodepath.Basename/Dirname/Extname/Join/Resolve/Relative
npmsemver.New() *Adapter // Clean(string) string; ValidRange(string) bool;
                        // Satisfies(version,range string) bool
installed.NewNormalizer(FS,Decoder,Versions) *Normalizer
(*Normalizer).Read(context.Context,string) (model.Value,error)
(*Normalizer).ReadWithWarnings(context.Context,string,func(string)) (model.Value,error)
installed.New(FS,ManifestReader,Versions) *Resolver
(*Resolver).Resolve(context.Context,model.ResolveOptions) (*model.Node,error)
scan.DeriveAdapter{Producer *derive.Deriver} // Derive + NormalizeRecord
scan.ResolverOptions(*model.Object,func(string,...model.Value)) model.ResolveOptions
scan.DerivationOptions(*model.Object,*model.Node) model.DeriveOptions
scan.Flatten(context.Context,*model.Node,*model.Object,scan.Deriver) (*model.Object,error)
scan.SortedKeys(*model.Object) []string
legacy.NewStack() *Stack // Add/Test/Done, original Value arguments and sparse errors
```

F-004 producer remains untouched: adapter maps the exact model.DeriveOptions above
to `derive.Options` and calls `DeriveObject(ctx,node.Manifest,options)`. It delegates
NormalizeRecord separately; it does not rewrite license/file/projection semantics.
Actual F-009 dependencies are `orderedjson.DecodeJSON` and
`customformat.Projector{}`, not the architecture's provisional package spelling.
Its loader still takes context-free Reader; a future composition adapter is needed
to bridge fileio.OS without rewriting that owner's implementation.

## 2. Build Steps

1. Read current SPEC/PLAN/TASKS, shared architecture and F-004 BUILD/API handoff.
   Loaded go-craftsman; queried Context7 `/masterminds/semver` for Compare versus
   Constraints, prerelease and metadata behavior. Inspected actual cached v3.5.0
   API use through compilation. CodeGraphContext `find_code("flatten")` confirmed
   prune/dedup/normalization timing; no live source was run.
2. Retrieved selected version-pinned source/data over static HTTPS into approved
   external temporary storage. Read resolver, extras, fixer, normalization order,
   description, host implementations and tables as documentary contracts.
3. Published model and adapters. Added semver/logical tests before implementation;
   initial `go test ./internal/npmsemver ./internal/installed` failed on missing
   New/production packages, then implemented generic algorithms.
4. Added raw-manifest, structural, traversal, lifecycle, native IO, Stack and
   actual installed-tree-to-F-004 fixture assertions. No expected records are
   injected into production and no fixture-ID branches exist.
5. Initial full run caught an unused import and Darwin `/var` versus `/private/var`
   canonical realpath test assumption; corrected the owned tests to compare
   canonical paths. Fixed the symlink-mode mask to use fs.ModeSymlink.
6. Ran validation below, preserving the module owner's missing-checksum blocker.

### Static source provenance

All paths below are prefixed `https://unpkg.com/`; SHA256 is of retrieved bytes.
Full data-content checks in TestCompleteSelectedData independently hash the
original JSON tables' ordered NUL-delimited entries: 27 core names, 19 top-level
typos, 2 bug typos, 2 script typos and 27 warning messages. Hosted templates retain
8 defaults and 15 host overrides, all four hosts, with selected protocol handling.
`TestHostedCompleteTemplateContent` additionally checks every template against
independently extracted source-table hashes, not target-generated expectations.
Native listings remain unsorted at the FS adapter. Scoped expansion applies
readdir-scoped-modules' explicit UTF-16 lexical sort; an unreadable scope discards
the complete inventory. Glob extras select deterministic UTF-16 collation
(case-folded for README) rather than claiming a recovered localeCompare locale;
this runtime collation choice is compatible under the F-003 Conformance Matrix.

| Pinned path | SHA256 |
|---|---|
| read-installed@4.0.3/read-installed.js | f62eca24213d7ad4d9f2d35c15057728ceebb8ce9e3fdb3e63e2bfda096da022 |
| read-package-json@2.0.0/read-json.js | b7640824b7319203daf995cda827c538cd4ac58323e343366576f14c11cc99bf |
| normalize-package-data@2.0.0/lib/normalize.js | 928418bc0cce82e3f6b0477e614ab839131c38e1eda58d2782d7854347e22558 |
| normalize-package-data@2.0.0/lib/fixer.js | 8a8a783a1501c6e030342fe3a5e82112b8e57448b9902875365218d993b6fe80 |
| normalize-package-data@2.0.0/lib/extract_description.js | 8a8bba0482629190433219f2540cefafafb2f1148033040538b31351d7ff269a |
| normalize-package-data@2.0.0/lib/typos.json | 672d15eae8959780be904b585e7bb9981d6f0fc4e1f07509e30a13f5396d9316 |
| normalize-package-data@2.0.0/lib/warning_messages.json | cdbbbbad658934c1e3fb3b4bf2d30c0e5d193d4d257526ad0c7725d2471a0400 |
| normalize-package-data@2.0.0/lib/core_module_names.json | 7bb865352d334a792c44a8de0cfbb83e9a5500272b3a986caf457ee39341415a |
| normalize-package-data@2.0.0/lib/make_warning.js | 01285826f6a54eb166d88ef8d5e56526363a0873dcafe72b40addce472c012b6 |
| hosted-git-info@2.1.4/index.js | 0a9d94c9e192073462ea44d5a08f739196fb8af9114b5b2a5948174d914a6a94 |
| hosted-git-info@2.1.4/git-host.js | f0f59b0ee862918c9b4744a3b01a650b4bebc239a5b182f743407c1a48b197c2 |
| hosted-git-info@2.1.4/git-host-info.js | 8bb5fc803217929e191701f3c09e27710d6794c7f1899db3d1da7c15582b0bed |
| readdir-scoped-modules@1.0.0/readdir.js | 171d36c1d0c65785ac6bc532845182e815ad3cbcab0556a37f1dc2879370dc27 |
| semver@5.5.0/semver.js | dc5132fd953060d858e937eb9c102e6670ee2bb1b2941562f70dc0ab6a99a25b |
| glob@5.0.3/glob.js | b9206f4c340ad9d83eed7d9022bbf4681bb7b37736d11067d0ab9a9f8106824d |
| glob@5.0.3/common.js | ac930bc79e571eb3df5ce1671646bab540577cf6d3b588458a1a0417886bc491 |

## 3. Test Evidence

Toolchain: `go version go1.27.3 darwin/arm64`; unchanged module directive 1.26.0.

**Historical initial checkpoint (superseded by the repair above): canonical validation was BLOCKED**, not passed: `go test ./...`,
`go test -race ./...`, `go vet ./...` and `go build ./...` all report the missing
Masterminds module-content checksum. `go build ./cmd/license-checker` reports that
the CLI directory is absent. Module owner F-001 must add the genuine downloaded
checksum below through Go tooling; F-003 did not edit go.mod/go.sum:

```
github.com/Masterminds/semver/v3 v3.5.0 h1:kQceYJfbupGfZOKZQg0kou0DgAKhzDg2NZPAwZ/2OOE=
```

For independent validation, copied module files to approved temporary storage,
ran `go mod download -modfile=$M github.com/Masterminds/semver/v3`, then:

- `go test -modfile=$M ./...`: all current packages passed.
- `go test -modfile=$M -race ./...`: all current packages passed.
- `go vet -modfile=$M ./...`: exit 0.
- `go build -modfile=$M ./...`: exit 0 (libraries only; NOT CLI acceptance).

`M=/private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/f003-static/check.mod`.
No different dependency version or replacement source is used by this copy.

Latest measured `-cover` run: npmsemver 89.7%, installed 88.9%, scan 90.7%,
legacy 100%, fileio 44.1%, nodepath 76.5%. These are statement metrics, **not proof
of every normative branch**. The final full test/race/vet/library-build sequence
was rerun successfully after the last code changes using the isolated module copy.
`go test -modfile=$M ./internal/npmsemver -run='^$' -fuzz=FuzzAdapter -fuzztime=3s`
also passed: 196,505 executions, no failure (not a comprehensive fuzz campaign).

### Named structural coverage

| Contract | Tests / asserted seam |
|---|---|
| Shared hoists, self/root cycle, parent and metadata references | TestHoistedSharedCycle, TestLogicalViewIdentity |
| Required/peer/optional/unmet, repeated graph after file change | TestOptionalPeerDevAndRepeated |
| Numeric/negative/NaN/Infinity/omitted/Boolean depth; parent-as-child | TestDepthRule |
| Scoped inventory, links/link-stop, invalid ranges versus tags | TestLinkStopScopedAndInvalid |
| Synthetic root ANY, unusable missing folder, cancelled then retry | TestSyntheticRootCancellationAndMissingPath |
| Raw manifest extras, duplicate fields, arbitrary type/order, mutable metadata | TestRawNormalizationExtrasAndOrder |
| BOM, static fallback, invalid name/version/type, missing README sentinel | TestBOMFallbackSentinelAndInvalid |
| Complete table content and all four hosted repositories | TestCompleteSelectedData, TestHostedForms |
| All hosted template bytes, source-extracted counts/hashes | TestHostedCompleteTemplateContent |
| Fixer types, warnings, private suppression and per-read isolation | TestFixerTypesWarningsAndDeclarations, TestNormalizerMalformedAndPrimitiveCells, TestReadmeGlobGitDetachedAndPrivateWarnings |
| Injected unsorted/scoped/error inventory, root-only dev scope, physical conflicts, mismatch logs | TestScopedInventoryAndFaults, TestDevScopeAndPhysicalConflicts, TestHoistedMismatchLogsAndMissingPeers |
| Current-first identity dedup, skipped later subtree, root cycle, invalid postorder | TestFirstIdentityCycleInvalidPostorder |
| All four production/development combinations, subtree/root pruning | TestPruningMatrix |
| Un-defaulted options, original bag/basePath, terminal Derive | TestForwardingAndTerminal, TestFirstIdentityCycleInvalidPostorder |
| npm grammar families/prerelease tuple/metadata/invalid tokens | TestGrammar, FuzzAdapter committed seeds |
| Native bytes/truncate/links/cancellation and lexical paths | TestSnapshotLinksTruncateCancel, TestPOSIX |
| Stack zero/repeated completion, sparse errors, terminal fn | TestSparseRepeatedAndTerminal |

## 3a. Golden-Output Parity Evidence

`scan.TestInstalledProducingRecordGolden` is table-driven and runs real temporary
copies of immutable `specs/fixtures/source-derived/installed/basic` through
installed.Normalizer → Resolver → scan.Flatten → actual F-004 DeriveAdapter →
NormalizeRecord. It compares produced **ordered record-map bytes** to committed
`cases/<id>/input-records.json` with `bytes.Equal`. Its explicit test-only serializer
rejects nonstring field kinds; it is not a production report renderer. F-005 is
absent; these options need no restrictions but this does NOT certify the missing
coordinator/policy seam. Expectations are never generated from target output.

| Case/flags | Committed fixture | Observed map outcome |
|---|---|---|
| I-all | cases/I-all/input-records.json | identical |
| I-production / production=true | cases/I-production/input-records.json | identical |
| I-development / development=true | cases/I-development/input-records.json | identical |
| I-both / both=true | cases/I-both/input-records.json | identical |
| I-direct / normalized direct=0 | cases/I-direct/input-records.json | identical |

Normalization allowlist: **only `<ROOT>` substitution** in expected copies to the
temporary installed root. No whitespace/line-ending/field-order trimming or ANSI
stripping. Original fixture files are unchanged and remain the committed oracle.
**The 25 case×report-mode binary golden tests do not exist in this slice yet**;
no CLI byte-parity or completed F-003 golden gate is claimed. No historical
authentication or maintainer-only live differential was performed.

## 4. Residual Risks / Required Follow-up

1. F-001 checksum bootstrap is now resolved; F-005 prepared types/concrete
   selection remain missing. Publish Selector against owner types when available; implement exact
   coordinator timing/error envelope, real policy/config integration, Checker and
   CLI wiring only after these seams exist. No invented local prepared types.
2. Complete normalizer/runtime branch certification is unfinished. In particular,
   remaining odd primitive extra interactions, filesystem error and
   glob symlink/permission branches, all hosted escaped URL forms, warning timing
   and metadata order need expanded independent assertions and any necessary
   fixes. Current wide generic implementation must NOT be called fully faithful
   merely because basic manifests work. String scripts with gyp defaults now
   retain the source terminal category; array-valued scripts and malformed bin/
   directory/person types have explicit tests. F-002's sparse model enhancement
   and this checkpoint's F-003 consumer repair resolve the hole-representation
   blocker; they do not certify all remaining FR-305 branches.
3. Full npm 5.5 loose grammar boundary/Unicode/large identifier audit and fuzz
   campaigns remain; family examples and seed tests are not a full grammar proof.
4. Need injected unsorted/failing FS matrices, shared-realpath multiple links,
   remaining IO fault branches and repeated public Checker tests. Injected scoped
   ordering/faults, physical same-name/version conflicts, missing peers, mismatch
   logging and root-only dev scope now have independent tests. These establish
   core reference semantics but
   not every resolver table branch. Native scheduling and per-call caches are
   deliberate compatible architecture choices, not recovered runtime identity.
5. Complete notice/licensing/transitive asset audit remains. Hosted-template
   full-content hash assertions now pass. Stack redistribution attribution needs the
   separately referenced original BSD license verified.
6. No runnable CLI, public Checker/Stack facade, late P seam integration, actual
   F-005 orchestration, 25-mode byte matrix or final branch-to-test audit. Keep
   those tasks unchecked. No phase/overall completion promise is made.

## 5. Traceability

- FR-301: model.ResolveOptions, scan/options.go, resolver depth tests.
- FR-302/305: installed normalizer/extras/fixers/data/host templates and logical
  resolver; architectural per-scan caches; completeness caveats above retained.
- FR-303: scan/traversal.go, model graph references and structural tests.
- FR-304/306: **pending F-005/coordinator**, not implied by Flatten.
- FR-307: five actual producing-map byte tests; remaining CLI/report and branch
  gates explicitly pending. No spec/architecture conformance was weakened.
- WP-01/02/03/04/05/07 have implementation and tests; only individually proven
  task criteria are checked. WP-06/08/09 late gates remain incomplete.
