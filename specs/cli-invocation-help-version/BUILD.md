# F-001 Final Builder Audit / Commit Preparation — 2026-10-27

This section supersedes every older checkpoint below. **Builder evidence only:
independent Verifier approval and any commit remain pending.** No delegation,
source execution/installation, fixture edit or Git/index mutation occurred.
Acceptance is static-compat-v1: source-derived expectations, **not executed or
authenticated source captures**. Exact fixture equality does not establish
historical source parity. All nine SPEC/PLAN/TASKS/BUILD sets, shared ARCHITECTURE,
SPECS Conformance Matrix, actual implementation and test suites were audited.

## 1. Implementation Scope

The runnable `target/cmd/license-checker/main.go` snapshots process capabilities
and invokes cli.NewProduction/App.Run. Wiring is args → policy preflight →
installed/normalizer/config/derive/scan → render → deliver, using shared
style/diagnostics/SPDX. Main owns the sole os.Exit. Root Checker exposes callable
parser/configuration/derivation/render/export/scan/Stack contracts without CLI
defaults. Model imports no application package; production has no JS subprocess,
network client, global chdir or environment mutation.

Added `target/test/integration/coverage_test.go`: TestAcceptanceSeamAccounting
logs each listed case/mode's fixture path and producer boundary, asserts
75 P + 25 I + 35 selected M + 44 other M = 179 byte cells, plus six structural
cells. The 44 M cells are conservatively labelled render seams, even though
M-custom-false also has independent production assertions. TestCoverageLimitationsOwnerLinks
checks the immutable 25-flag limitations/conformance inventory and parses actual
owner test declarations so audit links cannot silently become nonexistent.
This accounting test does not replace the byte/algorithm tests it links.

F003's latest raw-envelope repair and complete selected profile tests were
inspected: real Array property receivers/copy, primitive versus null timing,
failed-child arrays, full normalizer/warning/data/hosted/semver inventory,
logical resolver/traversal and public production joins. Its earlier open-profile
status is superseded; no functionality was reclassified to close it.

## 2. Build Steps

1. Inventory actual unchecked lines (including handoffs): initially only F001
   T026/T030 and its two PLAN boxes; all other eight slices already had zero.
2. Audit owner tests beyond compact fixtures, add the seam/owner-link ledger,
   run its tests uncached, then run all quality checks after the final code edit.
3. Build/discover the actual executable, test 25 installed cells through stdout
   and --out (50 fresh processes), and independently check help/version streams.
4. Verify fixture integrity, pins/notices, immutable index, and classify every
   current target/spec/fixture path against HEAD and user-staged deletions.
5. Reconcile F001 execution/PLAN checklists and stale sibling BUILD blockers.
   T030 is documentation/handoff, **not** permission to stage or commit.

## 3. Test Evidence

Actual toolchain `go1.27.3 darwin/arm64`; module directive `go 1.26.0`.
All commands below were executed from `target/` after coverage_test.go was added:

| Command | Observed result |
|---|---|
| `go test -count=1 ./...` | PASS, all 21 tested packages; cmd package has no tests |
| `go test -race -count=1 ./...` | PASS, all 21 tested packages |
| `go vet ./...` | exit 0 |
| `go build ./...` | exit 0 |
| `go build -o <audit>/bin/license-checker ./cmd/license-checker` | exit 0, runnable executable |
| `go mod verify` | all modules verified |
| `go mod tidy -diff` | exit 0, empty diff |
| `GOTOOLCHAIN=go1.26.7 go test -count=1 ./...` | PASS, all 21 tested packages on reference toolchain |
| `go test -count=1 -v ./test/integration -run 'TestImmutableModeFixtureIntegrity\|TestIndependentFixtureDiscovery\|TestSubstitutionPreservesBytes\|TestAcceptanceSeamAccounting\|TestCoverageLimitationsOwnerLinks'` | PASS |

`<audit>` is the approved temporary directory
`/private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/f001-final-audit`.
Full command logs, installed-50.json and exact commit-inventory.json are retained
there for coordinator handoff, not shipped as generated application files.
Context7 `/golang/go/go1.26.7` was queried for uncached/race/vet/module-verification
semantics. CGC had no indexed match for the target acceptance runner; actual
target files were inspected instead. Neither test counts nor race success imply
exhaustive branch coverage or arbitrary runtime identity.

An independent Python assertion harness used a fresh disposable installed/basic
copy and subprocess-local PATH/HOME/TERM/FORCE_COLOR/DEBUG. `/bin/sh command -v`
returned exactly `<audit>/bin/license-checker`, status 0. Each of 25 I cells ran
twice: stdout and --out, **50 invocations** all status 0, exact stderr/stdout/raw
report comparisons. All 75 original I report/stdout/stderr files had length/hash
verification before ROOT substitution. Separate help/version checks returned
0/1 with stdout lengths 0/0 and stderr lengths 1451/7, equal to D-help/D-version.
The on-disk Go subprocess suite independently covers those 25 cells;
50 is the external target-only verification count, not 50 new golden cells.

## 3a. Golden-Output Parity Evidence (static expectations only)

Fixtures remain under repository `specs/fixtures/source-derived/` as explicitly
required by the architecture, not copied into target or regenerated. Tests are
on disk awaiting the coordinator's explicit commit; this subagent did not commit.

| Matrix / flags | Fixture mapping and actual byte tests | Outcome |
|---|---|---|
| tree/json/csv/markdown/summary | manifest cases/*/expected/<mode>.{report,stdout,stderr}; render.TestManifest179 and integration.TestCallableProducingAndRenderDeliveryMatrix | identical: 33/37/37/37/35 cells, 537 files |
| six unlisted tree/summary cells | M-missing-fields/tree, M-array/tree, M-quotes-newlines/{tree,summary}, M-sanitized-text/{tree,summary}; render.TestSixStructuralCells | compatible structural assertions, not extra goldens |
| P-001..013 plus P-001-unknown/P-011-csv | same mode paths, 75 cells; derive.TestSourceDerivedProducers, scan.TestNormalizedPSeamsThroughCoordinator, callable matrix | identical produced maps/report/stdout/stderr; fixed original options |
| onlyunknown/unknown/exclude/packages/excludePackages/excludePrivatePackages | seven M selection rows, 35 cells; policy.TestProducingSelectionFixtures, integration.TestSelectionProducing35ModeCells | identical real selection maps and downstream bytes |
| production/development/both/direct/default | I-{all,production,development,both,direct}, 25 cells; scan.TestInstalledProducingRecordGolden and integration.TestExecutableInstalled25GoldenCells | identical from actual installed input; external stdout/out 50 invocations |
| out/files/both/stdout, five modes | I-all reports; TestExecutableDelivery20Cells and deliver pipeline/partial-effect suites | identical report bytes; structural faults/precedence |
| binary files export | exports/input/LICENSE.bin and expected/@scope/pkg@1.0.0-LICENSE.txt; TestExportManifestExactTenBytes/TestExecutableBinaryExportFiveModes | identical 10 bytes including CR/LF/NUL/FF |
| help/version/conflict/failOn/onlyAllow/missing files | diagnostics/D-{help,version,conflict,failOn,onlyAllow,missing-export}; invocation/delivery/diagnostic suites | identical fixed streams, statuses 0/1/1/1/1/0 |
| parser/all 25 flags | parser/manifest.json; args fixture/full grammar/default/model tests, cli.TestAll25FlagCarriers, root/executable flags suites | identical selected typed values; compatible full structural contract |
| color | color/manifest.json; render.TestColorManifest, style tests, TestExecutableExportSelectedColorRules | identical selected ANSI values; detection/scoped/reset/full streams structural compatible |
| DEBUG/error channels | TestDiagnosticRoutingFiveModesThreeDestinations, cli lifecycle/write-failure and diagnostic tests | 15 structural routing cells plus terminal/callback/partial-effect assertions |

The detailed **all-25 per-flag table** in the archived composition checkpoint
below remains applicable; formerly missing callable and producer joins now exist.
The coverage ledger links full raw graph/normalizer/semver/SPDX/parser/config/
renderer/helpers/Stack/lifetime suites beyond fixtures. 179 cells do **not** mean
179 installed CLI end-to-end tests. Native diagnostic decorations, scheduling,
summary ties, POSIX paths and style limits retain SPECS/ARCHITECTURE conformance.

Comparison normalization allowlist (path copies only, after hash/length checks):
**ROOT-SUBSTITUTION** `<ROOT>` for temporary project roots;
**CASE-SUBSTITUTION** `<CASE>` for immutable case-directory absolute paths;
**DEST-SUBSTITUTION** `<DEST>` for temporary export destinations.
No other comparison normalization is allowed: no trim, ordering, CR/LF rewrite,
ANSI/date/error stripping. The export manifest's literal `<IGNORED>` is an input
binding for a deliberately unselected Out destination/absence assertion, **not**
an output comparison normalization. Binary export bytes are never decoded.

## 4. Residual Risks / Commit Preparation

No unchecked implementation/handoff/PLAN boxes remain after this audit; this is
not a Verifier PASS, release claim or completed commit. No explicit commit task
exists in the nine TASKS files; the requested commit operation remains undone.
Historical parity is waived/unproven; maintainer live differential stays manual,
out-of-flow. Source-derived fixture provenance is not upgraded by green tests.

Read-only Git audit found **208 new target paths relative to HEAD** (115 new
test files), **712 new fixture paths**, **40 new documentation paths**, and
**seven recreated target paths colliding with user-staged deletions**:

```text
target/cmd/license-checker/main.go
target/go.mod
target/internal/cli/app_test.go
target/internal/policy/policy.go
target/internal/policy/policy_test.go
target/internal/render/render.go
target/internal/render/render_test.go
```

All 99 staged target deletions remain untouched, including the 92 not recreated;
unrelated staged repository/tooling changes also remain untouched. Exact lists
(including every new test/fixture path) are in `<audit>/commit-inventory.json`.
Do not use broad add/commit, restore, unstage or assume a clean index.

**Proposed safe sequence, not executed:** obtain independent verification and
explicit owner approval resolving those seven replacement collisions and the
92 obsolete target deletions. A self-contained migration commit cannot safely
contain only new paths while silently retaining the legacy target tree in HEAD.
After approval, build an exact reviewed NUL-delimited pathspec of owned new
target/spec/fixture files plus only approved replacements/deletions; stage those
explicit paths and commit **only that same explicit pathspec**, never the entire
pre-populated index. Recheck index/diff immediately before and after. If deletion
ownership is not approved, stop the commit rather than absorb user changes.

## 5. Traceability / All-Nine Checklist Inventory

| Slice | Execution tasks | Remaining TASKS boxes incl. handoffs | Remaining PLAN boxes | Current evidence |
|---|---:|---:|---:|---|
| F001 invocation | 30 | 0 | 0 | T026 ledger; T030 this handoff; full validation above |
| F002 args | 33 | 0 | 0 | schema/parser/model/default/carrier suites; own BUILD |
| F003 graph | 65 | 0 | 0 | full profile/raw envelopes/resolver/traversal/callable/CLI; own latest BUILD |
| F004 derivation | 40 | 0 | 0 | complete classifier/SPDX/files/projection/P production; own BUILD |
| F005 policy | 31 | 0 | 0 | complete correction/range inventories, seven producing maps; own BUILD |
| F006 rendering | 33 | 0 | 0 | 179 byte + six structural/helper/color suites; own BUILD |
| F007 delivery | 30 | 0 | 0 | mode/destination/export/fault/partial effects; own BUILD |
| F008 diagnostics | 32 | 0 | 0 | six manifests, debug/callback/fatal/writer/ordering; own BUILD |
| F009 custom format | 31 | 0 | 0 | ordered decoder/loader/projection/value-channel joins; own BUILD |

Exact pins remain semver/v3 v3.5.0, x/term v0.47.0, x/sys v0.49.0 indirect;
no module/checksum change in this audit. Existing full license/notice/data hashes
are exercised by installed asset, SPDX data/distribution and schema tests.
Distribution retains target/NOTICE, THIRD_PARTY_NOTICES.md,
THIRD_PARTY_NOTICES_F006, args/LICENSE.nopt, SPDX data/NOTICE.txt and
policydata/{NOTICE.txt,LICENSE.apache-2.0}. Ship these notices with the binary.
The final notice audit also corrected THIRD_PARTY_NOTICES.md's inaccurate claim
of nopt LICENSE byte identity: the port-header/line-wrapped notice preserves ISC
terms but hashes to d0288015fa102d1ca3a2ea79aba59eab7c406d41ff0b15962a3cb9bcd78dafce,
not the recorded upstream 4ec3d4c6… hash. No license terms/files were changed.
All 712 fixture files and the entire pre-existing staged binary diff were
SHA256-compared before/after and remained unchanged (index patch SHA256
e9c783a16ce210df1744dd41afe3260989c6bbeb607213380739b434cb67982f).
No new dependency or architecture decision was introduced by this audit.

---
## Superseded final-audit checkpoint (not current status)

# F-001 Current Build Evidence — 2026-10-27 audit

This section supersedes all checkpoint status statements below. Acceptance is
**static-compat-v1**, not authenticated historical parity or a workflow gate.
All nine SPEC/PLAN/TASKS/BUILD sets and shared ARCHITECTURE were inventoried.
Initial unchecked execution tasks by F001..F009: 10,2,11,12,8,2,2,16,3.
No Git/index operation, fixture edit, source installation/execution or delegation.

## 1. Implementation Scope

Runnable `target/cmd/license-checker/main.go` snapshots the native prefix/env/TTY,
constructs cli.NewProduction and exits only after App.Run. Concrete wiring is
args → policy preflight → installed/normalizer/derive/config/scan → render →
deliver, with shared style/diagnostics/SPDX. Root Checker exposes every callable
in the architecture; model has no application-inward import. The final audit
fixed diagnostic-write reinspection in cli/app.go, added writer/routing tests,
and marked x/sys indirect without changing its pin or any checksum.

## 2. Build Steps

1. Inventory every unchecked execution and handoff line, including F001/F005/F008.
2. Inspect real code/tests at each producer seam, not only render expected maps.
3. Add failing regression tests, fix diagnostic and normalizer gaps, revalidate.
4. Audit data/notice bytes by static HTTPS reads; preserve all fixture files.
5. Reconcile living checklists; leave F003 full-profile obligations and dependent
   F001 T026/T030 open rather than declaring the application fully certified.

## 3. Test Evidence

Toolchain: go1.27.3 darwin/arm64; module directive 1.26.0. From target/:
`go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`,
`go build ./...`, `go build -o <approved-temp>/final-audit/license-checker
./cmd/license-checker`, `go mod verify`, `go mod tidy -diff`: successful final
validation. Tidy initially reported only x/sys's missing indirect annotation;
that annotation was patched and a subsequent tidy diff was empty. Exact pins:
Masterminds/semver/v3 v3.5.0, x/term v0.47.0, x/sys v0.49.0; go.sum unchanged.
Explicit built-binary --help/--version checks compare D-help/D-version bytes and
statuses 0/1; executable integration independently exercises aliases/precedence.
Observed explicit stdout/stderr lengths: help 0/1451, version 0/7 bytes. An
initial targeted Go command was accidentally invoked at the repository root and
reported no main module; it was rerun from target/ successfully. This invocation
mistake is not a target-code failure. Context7 /golang/go/go1.26.7 was explicitly
queried during this audit for bounded fuzz/race/coverage verification semantics;
coverage percentages are not treated as complete branch proofs.

Additional executed targeted tests: policy/spdxcompat/npmsemver/installed/scan/
legacy/fileio; bounded 2s fuzz commands (-run='^$', -parallel=2) for
FuzzExcludeTokenizer (165673 executions), FuzzPolicySPDX (379), FuzzAdapter
(67450). These are robustness samples, not exhaustive proofs.

## 3a. Golden-Output Parity Evidence (static expectations only)

| Matrix / flags | Actual producer and byte tests | Result |
|---|---|---|
| all five modes, 37 rows / 179 cells / 537 files | render.TestManifest179; integration.TestCallableProducingAndRenderDeliveryMatrix; TestImmutableModeFixtureIntegrity | identical fixture bytes |
| six unlisted tree/summary cells | render.TestSixStructuralCells | compatible structural assertions, not six extra goldens |
| P-001..013, unknown/csv repeats, 75 cells | derive.TestSourceDerivedProducers; integration callable matrix; scan.TestNormalizedPSeamsThroughCoordinator | identical maps/bytes; original options fixed |
| seven selection M rows, 35 cells | policy.TestProducingSelectionFixtures; integration.TestSelectionProducing35ModeCells | identical produced maps/report/stdout/stderr |
| I-all/production/development/both/direct, 25 cells | scan.TestInstalledProducingRecordGolden; integration.TestExecutableInstalled25GoldenCells | identical fixture bytes from genuine installed input |
| stdout/out/files/both, five modes | TestExecutableDelivery20Cells; deliver pipeline/partial-effect suites | identical reports/binary fixtures, structural failure checks |
| help/version/failOn/onlyAllow/conflict/missing export | invocation/delivery diagnostic fixture suites | identical fixed streams; statuses 0/1/1/1/1/0 respectively |
| DEBUG routing, five modes × stdout/out/files | TestDiagnosticRoutingFiveModesThreeDestinations | compatible stream/order/clean-file assertions |
| color/export precedence | TestExecutableExportSelectedColorRules; render/style suites | exact selected color values; compatible remaining style behavior |

All 25 flags are covered by args.TestCompleteSchema/TestInputsAllSchemaAndIdentity,
cli.TestAll25FlagCarriers, executable flags/invocation/delivery/export-color tests,
plus callable customFormat tests. Existing per-flag table in the checkpoint below
remains the detailed mapping; its formerly missing facade/producer joins now exist.
Normalization allowlist: only documented `<ROOT>`, `<CASE>`, `<DEST>`, `<IGNORED>`
input/expected path substitutions at the relevant seams, after original report
length/hash validation. No trim, sort, CR/LF, ANSI or volatile-error normalization.
179 cells are not 179 installed CLI E2E cases. M render-only rows stay render-only.

## 4. Residual Risks

F003 full raw-normalizer/transitive-profile certification remains unfinished;
see its current BUILD section for concrete gaps. Therefore F001 T026 (complete
owner-profile coverage acceptance) and T030 (final handoff) remain open. Module
maintenance and successful test execution do not resolve those profile gaps.
Native diagnostics, scheduling/lifetime, ANSI and static fixture provenance retain
the architecture's compatible status. Maintainer live differential is out of flow.

## 5. Traceability

T014 maps to external-package root parser/derivation/configuration/export/rendering/
checker tests; T015 to scan scanner/real-seam tests and cli.TestRunLifecycle;
T021–023 to P/I/selection/manifest suites above; T025 to deliver structural/native
and executable matrix tests; T027 to module tooling; T029 to this evidence. Test
filenames are consolidated by seam, not empty replicas of planned filenames.

### Final unchecked inventory for coordinator handoff

Counts include only actual checkbox lines, not prose describing task syntax.

| Folder | Execution IDs / count | All TASKS unchecked (incl. handoff) | PLAN unchecked |
|---|---|---:|---:|
| cli-invocation-help-version | T026,T030 / 2 | 2 | 2 |
| argument-parsing-defaults | none / 0 | 0 | 0 |
| installed-dependency-graph | T011,T027,T056,T057,T060,T061 / 6 | 8 | 5 |
| license-metadata-file-derivation | none / 0 | 0 | 0 |
| filtering-license-policy | none / 0 | 0 | 0 |
| report-rendering-color | none / 0 | 0 | 0 |
| output-files-license-export | none / 0 | 0 | 0 |
| diagnostics-debug-errors | none / 0 | 0 | 0 |
| custom-format-configuration | none / 0 | 0 | 0 |

Eight execution items, ten TASKS checkboxes and seven PLAN checkboxes remain.
These are unfinished implementable profile/certification work, not a dependency
retrieval impossibility, a new scope exclusion or a historical-parity gate.
Coordinator owns any later final-gate/commitment decision; none is made here.

---
## Archived implementation checkpoints (not current status)

# F-001 Build Evidence — runnable composition root

2026-10-27. Scoped implementation evidence, **not full workflow completion**.
Baseline: `static-compat-v1`; historical identity remains unproven.

## 1. Implementation Scope

- `target/internal/cli/{app,help,production}.go`: consumer-owned seams, literal
  manual help, returned statuses, one concrete graph in architecture constructor
  order. Uses actual args.Inputs, scan.DeriveAdapter, customformat loader/projector
  and DecodeJSON, installed resolver, policy, diagnostics, renderer and delivery.
  Actual package/API names match `target/checker.go`; no root import or duplicate
  traversal. The synchronous config-reader adapter matches the callable recipe.
- `target/cmd/license-checker/main.go`: cwd/environment/TTY/clock snapshot, native
  argv adaptation, context cleanup before the sole os.Exit. No stdin/subcommands,
  chdir, ambient environment mutation, source execution or runtime downloads.
- `target/internal/cli/{app,production}_test.go` and integration
  `{invocation,flags,delivery,error_flow}_test.go`: dispatch/lifecycle spies,
  carrier checks, real subprocesses, installed reports, destinations and errors.
- Existing F-001 `go.mod`, `go.sum`, immutable `fixture_test.go` retained; no
  dependency change was needed. No other owner's implementation was edited.

Run order: Parse/default once → truthy help (stderr/0) → version (stderr/1) →
Preflight → Scan → CallbackError event → Format → Deliver. Terminal errors stop;
already-emitted PolicyExit is not printed twice. CallbackErr retains usable data
and success status 0. Render.CustomFormat is refreshed from the completion result,
including ErrorValue; the original options bag is not replaced.

Requirements: F-001 FR-001–007 and SC-001–003 at the CLI seam; architecture
Composition Root and all-25-carrier propagation. Callable helper completeness
and sibling algorithm/profile audits are expressly not certified here.

## 2. Build Steps

1. Read matching SPEC/PLAN/TASKS, shared ARCHITECTURE, actual root constructor,
   args.Inputs, ScanResult, diagnostics, renderer and delivery contracts.
2. Context7 `/golang/go` queried for CommandContext/Env/Dir and cleanup-before-exit;
   bounded exec.CommandContext with separate streams adopted. No new framework.
3. Implement consumer seams and exact concrete constructor sequence. Main only
   adapts process capabilities; App owns dispatch, existing scanner owns stages.
4. Add byte-level subprocess tests against immutable fixtures before first build
   verification; add lifecycle/carrier/structural tests alongside implementation.
   Production skeleton preceded the first golden test file (not strict red-first
   TDD); no oracle was regenerated from target output.
5. Verify target only; build explicit executable in the approved temporary path.
   Update only F-001 checklists; preserve pending acceptance/audits.

## 3. Test Evidence

Observed host: `go version go1.27.3 darwin/arm64`. From `target/`:

| Command | Observed result |
|---|---|
| `go test ./...` | PASS, including real subprocess tests |
| `go test -race ./...` | PASS |
| `go vet ./...` | PASS |
| `go build ./...` | PASS, including main |
| `go build -o /private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/license-checker ./cmd/license-checker` | PASS |
| `go mod verify` | all modules verified |
| `GOTOOLCHAIN=go1.26.7 go test ./...` | PASS on reference toolchain |
| approved-temp executable `--version` | stderr `25.0.1\n`, intentional status 1 |

Subprocess tests build fresh absolute temporary binaries with a 60-second build
deadline; each invocation has 10 seconds, isolated cwd and process-local
PATH/HOME/TERM/FORCE_COLOR/DEBUG. Discovery uses `/bin/sh` command -v and verifies
the exact built path before invoking it. Source/host license-checker is never
resolved. Explicit debug tests override only child environment.

Initial verification found two **test assertion** mistakes: custom format
`name:false` excludes the projected name (changed the input to `name:true` for
the intended projection assertion); native terminal inspection exposes the Type
category as a field, not a fabricated Node TypeError name (assert category).
No committed expected output changed to resolve either failure.

### 3a. Golden-Output Parity Evidence

Expectations remain committed under `specs/fixtures/source-derived/`; no fixture
edits/copies/oracle generation or Git/index operations were performed. Test files
are written on disk, not committed by this subagent as requested. Byte equality
uses bytes.Equal, not trimming/semantic comparison.

| Mode | Real installed CLI golden fixtures | Exact outcome |
|---|---|---|
| tree | cases/I-{all,both,development,direct,production}/tree.{stdout,stderr} | identical fixture bytes, status 0 (5) |
| json | same five cases, json.{stdout,stderr} | identical fixture bytes, status 0 (5) |
| csv | same five cases, csv.{stdout,stderr} | identical fixture bytes, status 0 (5) |
| markdown | same five cases, markdown.{stdout,stderr} | identical fixture bytes, status 0 (5) |
| summary | same five cases, summary.{stdout,stderr} | identical fixture bytes, status 0 (5) |
| each of five modes × stdout/out/files/both | I-all reports/stdout; missing-file export warning structural literal | 20 destination cells; file raw bytes, stdout extra LF, files wins |
| five modes × binary export | exports/input/LICENSE.bin and expected/@scope/pkg@1.0.0-LICENSE.txt | 10 bytes identical, including CR/LF/NUL/FF; out absent |
| help/-h, version/-v, precedence/policies/paths | diagnostics/D-help,D-version | identical streams and statuses; no created destinations |
| conflict, failOn, onlyAllow, missing export | diagnostics/D-conflict,D-failOn,D-onlyAllow,D-missing-export | identical streams and statuses through actual executable |

All I cases resolve genuine `installed/basic`, not pre-rendered expected records.
The independent alpha policy/export diagnostic manifests are exercised with a
genuine disposable alpha manifest: additionally strengthens, not replaces, their
declared policy/export seam. Empty-report callback/debug behavior has structural
assertions, not invented source byte oracles.

#### Per-flag coverage mapping

Every row also has an exact sentinel-preserving args.Inputs consumer-view test
(`internal/cli.TestAll25FlagCarriers`); Scan/Options share the original bag.

| Flag | Additional fixture or structural assertion | Classification |
|---|---|---|
| production | I-production + I-both × 5 modes | identical fixtures |
| development | I-development + I-both × 5 | identical fixtures |
| json | all five I JSON cells, combined priority | identical fixtures |
| csv | all five I CSV cells, priority below JSON | identical fixtures |
| csvComponentPrefix | actual loaded-format CSV header/row literal | compatible structural |
| markdown | all five I Markdown cells, priority below CSV | identical fixtures |
| out | five I-all reports written raw, files precedence | identical fixtures |
| unknown | actual missing-license project dependencyPath assertion | compatible structural |
| onlyunknown | real installed records removed, callback still delivers empty JSON | compatible structural |
| version | D-version aliases, help/conflict precedence | identical fixtures |
| color | structured parser forces false; forced-global-support JSON; disabled global style same-key deletion; Out suppresses mutation even when Files wins | compatible structural + identical no-color fixtures |
| start | each installed invocation; empty/missing root early exits | identical fixtures |
| help | D-help, aliases, version/policy/destination precedence | identical fixtures |
| relativeLicensePath | actual LICENSE relative versus absolute path | compatible structural |
| exclude | real MIT exclusion, preserved ISC/GPL records | compatible structural |
| customPath | real JSON format loaded → derived name → refreshed CSV columns; null terminal | compatible structural |
| customFormat | full-bag/view presence, effective ErrorValue lifecycle refresh | compatible structural; unsupported CLI validation owned by args |
| files | 20 destination matrix + five binary exports | identical export bytes + structural precedence |
| summary | five I summary cells; mode priority | identical fixtures |
| failOn | D-failOn, D-conflict; comma warning continues into exact I JSON | identical fixed fixtures + literal warning |
| onlyAllow | D-onlyAllow, D-conflict, early bypass | identical fixtures |
| direct | I-direct × 5; actual parser number 0 retained without second defaults | identical fixtures + typed assertion |
| packages | real exact dep whitelist | compatible structural |
| excludePackages | real dep blacklist | compatible structural |
| excludePrivatePackages | real private root removed after scan | compatible structural |

Other argv coverage: zero/one/multiple arguments, unknown repeats, abbreviations,
negations, false Booleans, positionals and terminator. App lifecycle tests prove
parse/preflight/scan/callback/render/deliver order and terminal suppression,
including render failure forbidding delivery. Controlled callback-with-records
uses real diagnostics/render/delivery; real empty-project subprocess debug output
precedes Found error and reaches JSON delivery/status 0.

Normalization allowlist: substitute literal `<ROOT>` with actual installed-tree
absolute path **after** original length/SHA256 verification in expected copies.
Existing shared helper permits `<CASE>`/`<DEST>` for other seams; this CLI suite
uses only `<ROOT>`. No ANSI, newline, CR, key-order, timestamp or error stripping.
Debug/native error tests assert fields/order, not normalized byte goldens.

Existing immutable harness accounts for 37/179/537 and six structural-only cells.
Sibling suites implement renderer 179 cells/six structural assertions, scanner I
producer and normalized derivation seams, and selection producer cells. These
are **not** 179 installed CLI end-to-end cells; F-001 has not completed the owner
acceptance audit. Historical classifications remain compatible per Conformance
Matrix, even where fixture bytes are identical.

## 4. Residual Risks / owner handoff

- **T014 blocked:** actual root facade currently lacks Raw/Parse/Defaults/Has/
  Known/Shorts, Classify/LicenseFiles, Derive/NormalizeRecord, ParseJSON and AsFiles
  wrappers. New/Scan, rendering and Stack exist. Required action: owners provide
  wrapper-only callable handoff; do not bypass callable behavior in CLI or import
  CLI into root. No failing compile-only test or local substitute was committed.
- T015 stage-seam integration audit, T021–023 producer/full-manifest aggregation,
  T025 full failure/partial-write matrix, T026 coverage/profile audits, T027 final
  dependency acceptance and final documentation gates remain unchecked. Existing
  owner tests passing does not authorize closing their pending audits.
- Full automatic style-detection and unsafe/cwd/partial export edge profiles
  retain owner-suite obligations beyond the CLI forced-support/global-disabled
  independence and export tests. No
  functionality is declared out-of-scope because these audits remain unfinished.
- POSIX and selected static transitive profiles only; historical inspection,
  stack, async arrival, summary ties and lifetime identity remain compatible,
  not authenticated. Live maintainer differential remains manual/out-of-flow.
- No final tidy: exact pins unchanged and verified; missing facade/audit work
  precedes final dependency acceptance. No source was installed or executed.

## 5. Traceability

| Implementation | Requirements / tasks |
|---|---|
| app/help, ordered early branches | FR-002–005/007, SC-001–003; T002,T004–011 |
| production graph, args.Inputs, refreshed format | FR-005/006; architecture Composition Root; T012–013 |
| thin main and subprocess discovery | FR-001/006; T017–019 |
| installed modes, all carriers/priority, diagnostic and output tests | architecture acceptance/carrier tables; T020,T024, partial T021/T025 |
| canonical/reference checks and scoped evidence | T028; partial T029–030, no full workflow claim |

Test-file consolidation: planned parser_boundary/version tests live in
internal/cli/app_test.go and executable invocation/flags tests; planned diagnostics
tests live in invocation/delivery/error_flow tests. Coverage is by behavior and
declared seam, not by manufacturing empty files at each proposed filename.
