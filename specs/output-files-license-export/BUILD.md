# F-007 Current Audit Evidence — 2026-10-27

This section supersedes checkpoint integration blockers below. Acceptance remains
static-compat-v1, not historical byte parity or a phase/application completion claim.

## 1. Implementation Scope

Reviewed actual deliver/{deliver,export}.go and root export.go documentation and
error contracts: cwd reads, raw bytes, unsanitized names, sequential no-rollback
effects, terminal cause/path/category, diagnostics ownership. Existing comments
are accurate; no export behavior/dependency change was needed. Callable AsFiles
and CLI formatting-before-delivery are wired to real fileio/nodepath/diagnostics.

## 2. Build Steps / 3. Test Evidence

Inspect destination/export branches and actual tests independently; reconcile
the manifest matrix with executable and partial-effect suites; rerun canonical
uncached test/race/vet/build and explicit binary help/version checks successfully
(exact commands/pins/toolchain: F001 current BUILD). No source system/JS execution,
fixture edit, Git operation or new dependency.

FR001: TestPipelineContractFiveModesFourDestinations, cli.TestRunLifecycle,
TestExecutableDelivery20Cells and export-color tests prove render before export,
files-over-out, and no delivery after render failure. FR002: TestAllManifestDeliveryCells,
TestDestinationsAndBytes and callable matrix verify raw files vs stdout extra LF.
FR003/004: TestExportManifestExactTenBytes, TestMissingManifest,
TestBinaryPathsAndWarnings, TestMissingValuesContinueAndNoFallback. FR005/006:
TestExactOperationOrderAndLaterParentFailure, TestPartialFailuresAndOrder,
TestFailuresCancellationAndStat, TestRealOverwritePermissionsAndParentConflict,
TestPartialReportEffectsAndTypedErrors, TestPublicExportRawEmptyMissingAndCancellation.
These cover relative cwd versus scan root, links/dangling/directory paths,
sandboxed escaping keys, empty export, byte fidelity, overwrite, cancellation,
failed mkdir/read/write/warnings and prior side effects retained without rollback.

## 3a. Golden-Output Parity Evidence

| Matrix / flags | Actual tests | Result |
|---|---|---|
| five modes / stdout vs out | all 179 listed report/stdout pairs + executable 20 destination cells | identical static bytes |
| files/both, scoped binary | TestExportManifestExactTenBytes; TestExecutableBinaryExportFiveModes | identical 10 bytes: 22 72 61 77 22 0D 0A 00 FF 0A |
| missing files warning | TestMissingManifest and executable D-missing-export | identical streams, status 0, no invented file |
| color/files/out precedence | color delivery and executable export-color tests | exact selected values; structural style limits |

Comparison normalization permits only ROOT-SUBSTITUTION (`<ROOT>`),
CASE-SUBSTITUTION (`<CASE>`) and DEST-SUBSTITUTION (`<DEST>`) path copies at
the respective seams; report hashes/lengths precede substitution. `<IGNORED>`
is only an input binding for the unselected Out path/absence assertion, not
an output-comparison normalization.
Binary contents are never decoded. No trimming, sorting, LF/CR rewriting or ANSI
removal. No 179 installed CLI E2E claim: report delivery consumes its declared
input seam; genuine I producers have separate executable tests.

## 4. Residual Risks / 5. Traceability

T029/T030 are verified; no F007 execution tasks remain. Native errno/inspection
and platform style bytes retain compatible status; Q4 hardening remains unapproved
and was not added. F003's full selected profile/raw-envelope tests now pass at
their own seams. F001's final all-nine BUILD records uncached/race/reference
toolchain checks, 25 installed cells/50 stdout-out invocations and pending commit/
independent verification, not an application completion claim. Previous provenance/early-carrier evidence
below is retained; its former missing facade/CLI conditions no longer apply.

---
## Archived implementation checkpoints (not current status)

# F-007 Delivery Build Evidence

**Current (2026-10-27):** see appended “Callable / executable integration checkpoint”.
AsFiles facade and actual executable lifecycle now pass; earlier missing-Checker/
CLI statements are historical. Final T029/T030 review/audit stays open.

Date: 2026-10-27. Acceptance: **static-compat-v1**, not authenticated historical source parity. Leaf delivery implementation is delivered; public Checker wiring and executable lifecycle are not declared complete.

## 1. Implementation Scope

- `target/internal/deliver/options.go`: sole `DeliveryOptions { Files, Out model.Value }` carrier, published before IO implementation, model-only import.
- `deliver.go`: context-aware constructor, narrow FS/event interfaces, typed faults, `Files > Out > stdout`, raw report writes and console LF.
- `export.go`: ordered raw-byte export, initial mkdir even for empty records, cwd-relative sources, unsanitized post-render keys, stat/missing warnings and terminal partial-effect failures.
- `options_test.go`, `deliver_test.go`, `structural_test.go`, `fixtures_test.go`, `pipeline_contract_test.go`: carrier, structural/fault/cancellation, immutable fixture, real-renderer and integration-contract tests. Tests are consolidated rather than one file per task.
- PLAN/TASKS checklists updated only for observed work; final facade/CLI gates remain open.

FR-001–006 are implemented at the delivery boundary. CLI rendering-before-delivery is the caller contract, demonstrated in a local five-mode × four-destination harness, **not a claim of production CLI wiring**. No `cmd/license-checker` directory existed at validation; F-001 owns that runnable entrypoint and lifecycle.

### Exact handoff API

```go
type DeliveryOptions struct { Files, Out model.Value }
type FileSystem interface {
    Stat(context.Context, string) (fs.FileInfo, error)
    ReadFile(context.Context, string) ([]byte, error)
    MkdirAll(context.Context, string) error
    WriteFile(context.Context, string, []byte) error
}
type Diagnostics interface { Emit(diagnostic.Event) error }
func New(FileSystem, io.Writer, Diagnostics, string) *Writer
func (*Writer) Deliver(context.Context, string, *model.Object, DeliveryOptions) error
func (*Writer) AsFiles(context.Context, *model.Object, string) error
```

Constructor order is `(fs, stdout, diagnostics, cwd)`. cwd is an absolute invocation snapshot. Current `fileio.OS` is directly compatible and owns 0777/0666 creation modes; its actual APIs do not take permission arguments. `diagnostic.Logger` directly satisfies Diagnostics; missing events use `diagnostic.MissingExport` and `Package: model.String(key)`. IO/cancellation faults have `Stage: "deliver"`, real operation/path/cause and Unwrap. Truthy nonstring destination values produce Type faults; ignored Out is never validated.

F-002 projects raw Files/Out unchanged, preserving missing Undefined. F-001 renders first (even Files), then passes the **same post-render object** to Deliver. Render options Out must still receive the raw Out value even when Files wins, since Out controls color eligibility. No render/args/cli/root import exists in production deliver code.

Public root `(*Checker).AsFiles` is **not yet implemented**: F-003-owned `target/checker.go` was absent. No competing Checker definition or guessed collaborator field was added. F-003 must provide its delivery collaborator field/handoff; the thin facade then forwards to Writer.AsFiles without rendering/scanning/defaults. T013/T017 remain unchecked. This is a real remaining gate, not a hidden claim of complete callable acceptance.

## 2. Build Steps

1. Read SPEC/PLAN/TASKS/shared architecture and current model, fileio/nodepath, render and diagnostic APIs.
2. Publish model-only carrier and raw-value tests immediately.
3. Write structural tests before production delivery implementation; implement constructor/delivery/export against the current context-aware adapters.
4. Add manifest-driven immutable byte assertions and real-renderer composition for every listed report cell, binary export and missing warning.
5. Add deterministic failure traces, partial writes, cwd/link/unsafe-name behavior, cancellation, permission retention, independent cwd snapshots, and five-mode/four-destination handoff scenarios.
6. Format and run current whole-module checks; retain external facade/CLI gates open.

Context7 actively queried `/golang/go` for os.WriteFile/MkdirAll behavior: WriteFile creates with mode before umask or truncates without chmod; mid-operation failure may leave partial data. MkdirAll recursively creates parents. No additional dependency/module edits were needed. No source install/execution, fixture edits, git/index operations or delegation occurred.

## 3. Test Evidence

Actual toolchain: `go version go1.27.3 darwin/arm64`; module directive remains architecture-owned Go 1.26.0. No toolchain/module upgrade performed by F-007; actual environment differs from documented reference go1.26.7.

Commands from `target/`:

| Command | Observed result |
|---|---|
| `gofmt -w internal/deliver` | completed |
| `go test ./...` | all current packages pass |
| `go test -race ./...` | all current packages pass |
| `go vet ./...` | exit 0 |
| `go build ./...` | exit 0, current library packages only |
| `go test ./internal/deliver -cover` | pass; 90.0% statements |
| `go build ./cmd/license-checker` | fails: directory not found; F-001 integration gate open |

Structural assertions include raw empty/CSV/CRLF/JSON report bytes, exact additional LF, all four destination combinations, absent/null/false/zero/NaN/empty-string paths, truthy wrong-type destinations, ignored invalid or parent-file-blocked Out, overwrite/truncation and retained 0600 permissions. Export covers NUL/FF/CRLF, scoped directories, live/dangling symlinks, cwd versus different project LICENSE, empty export, no licenseText/NOTICE fallback, unsafe `../escape@1` confined to temporary sandbox, canonical integer and insertion/delete/reinsert order, and exact operation sequence. Injected initial/later mkdir, read, stat, partial-file write and partial/short stdout writes test cause retention, immediate stop and prior/current partial effects. Cancellation before/between operations is typed and never becomes a missing warning. Existing-directory read is terminal. No permission-dependent failure is the sole error oracle.

### 3a. Golden-Output Parity Evidence

All expected bytes remain in committed `specs/fixtures/source-derived/`; tests read them without modifying/regenerating them. They are source-derived compatibility expectations, **not executed source captures**. Existing fixtures are reused, not duplicated. No live system was installed or executed. Tests operate at helper/composed-renderer seams; **target-binary byte/status tests remain F-001 work**, not falsely inferred from nil helper errors.

`TestAllManifestDeliveryCells` traverses manifest and coverage.json. Every report/stdout/stderr entry is checked against its original length/SHA256 before substitution. For each cell, both injected report text and real F-006 rendering flow through Deliver to Out and stdout; file/stream assertions use `bytes.Equal`, with a separate report+LF invariant. Missing inventory entries fail. Exact mode counts are asserted:

| Mode / flags represented | Fixture mapping | Cells | Outcome |
|---|---|---:|---|
| tree, default/edge records, Out and stdout | every listed `cases/<id>/expected/tree.{report,stdout,stderr}` | 33 | identical to static bytes |
| JSON, default/custom and edge records, Out and stdout | every listed `cases/<id>/expected/json.{report,stdout,stderr}` | 37 | identical to static bytes |
| CSV, default/custom/component-prefix and edge records, Out and stdout | every listed `cases/<id>/expected/csv.{report,stdout,stderr}` | 37 | identical to static bytes |
| Markdown, default/custom and edge records, Out and stdout | every listed `cases/<id>/expected/markdown.{report,stdout,stderr}` | 37 | identical to static bytes |
| summary, edge records, Out and stdout | every listed `cases/<id>/expected/summary.{report,stdout,stderr}` | 35 | identical to static bytes |
| Files + Out, scoped binary | exports/manifest.json, input/LICENSE.bin, expected/@scope/pkg@1.0.0-LICENSE.txt | 1 | identical, exactly 10 bytes `22 72 61 77 22 0D 0A 00 FF 0A`; ignored Out absent |
| Files, missing source | diagnostics/D-missing-export/{manifest.json,stdout,stderr} | 1 | identical empty stdout and exact warning bytes |
| Files, eligible Color; Files+Out suppression | color/manifest.json three selected mutation cases, composed renderer then export | 6 | compatible seam behavior, no full historical ANSI guarantee |
| Five modes × neither/Files/Out/both; render error | pipeline_contract_test.go local composition harness | 20 + failure destinations | compatible structural seam; production lifecycle unverified |

Report total: **179 cells × 2 input paths (injected/composed) × 2 destinations**. Matrix scope and historical/environment limitations follow SPEC Conformance Matrix; no claim of exhaustive flag Cartesian coverage or authenticated historical identity.

Normalization allowlist (substitution only):

1. `ROOT`: `<ROOT>` → same temporary absolute root in copied inputs and expected report/streams.
2. `CASE`: `<CASE>` → absolute committed export fixture directory.
3. `DEST`: `<DEST>` → temporary export destination.
4. `IGNORED`: `<IGNORED>` → temporary ignored-report path.

No trimming, key sorting, newline/CRLF conversion, binary decoding, blanket ANSI removal or expected-output generation is applied.

## 4. Residual Risks

- Public Checker facade/callable external tests need F-003 collaborator handoff (T013/T017).
- F-001 executable wiring/status, terminal/callback/policy lifecycle and integrated render failure ordering remain unverified (T025–T028). Local composition tests are not substituted for that evidence.
- Final API/polish/cross-slice acceptance audit stays open (T029/T030). Leaf comments/errors have been reviewed, but dependency completion is not assumed.
- Actual Go 1.27.3 differs from reference 1.26.7; release reference-toolchain validation remains available to the integrator.
- POSIX/native error text and selected styled filenames retain declared compatible limits. Unsafe names/cwd reads intentionally remain unchanged; no security hardening was authorized. Historical live differential remains manual/out of flow.

## 5. Traceability

| Spec / architecture decision | Implementation / tests |
|---|---|
| FR-001; architecture carrier ownership/stage seams | options.go, Deliver; options/pipeline/destination tests; production caller ordering handed to F-001 |
| FR-002; console LF vs raw UTF-8 | Deliver; byte tests and all 179 immutable manifest cells with real renderer |
| FR-003; raw copies/Object.Keys | AsFiles; binary fixture, overwrite/scoped/empty/export operation-order tests |
| FR-004; sole diagnostic formatter | MissingExport event; real Logger and missing fixture/value/stat tests |
| FR-005; cwd/Node join/no sanitization/post-color keys | nodepath.Resolve/Join; mismatch, symlink, sandbox escape, color-manifest tests |
| FR-006; native synchronous partial effects and cancellation | context-aware FS, typed model.Fault; deterministic spy failures, read-directory, short/partial writes and cancellation tests |
| Public API AsFiles and runnable CLI requirements | dependencies explicitly open; no fictitious facade or binary completion |
# Callable / executable integration checkpoint — 2026-10-27

Supersedes historical missing Checker/CLI statements below; **not final audit**.
No source execution/install, fixture edits, Git/index changes or delegation.

## 1. Implementation Scope

`target/export.go` now implements Checker.AsFiles using the existing c.output.
No rendering/scanning/defaults, second graph or Checker construction changes.
External export_test.go verifies constructor silence, empty directory creation,
cwd-relative binary copy, scoped destination, missing warning and cancellation.
The existing F-001 main wires real loader/scanner/renderer/delivery end-to-end.

## 2. Build Steps

Read F-003's actual output collaborator contract, added thin wrapper and public
tests; added producing/callable matrix and selected-color executable tests.
Context7 module-layout guidance confirmed root wrappers importing internal code.
Planned delivery/color integration tests are consolidated in callable_matrix_test.go,
export_color_test.go and F-001's existing delivery/lifecycle/error-flow suites.

## 3. Test Evidence

Canonical `go test -count=1 ./...`, race, vet, build-all and actual cmd build/
discovery pass on go1.27.3 darwin/arm64. Exact commands, binary path and expected
version status 1 are recorded in the current checkpoint of
`../license-metadata-file-derivation/BUILD.md`. Targeted deliver tests pass too.

### 3a. Golden-output parity evidence

Original fixture/normalization table below is retained; new
TestCallableProducingAndRenderDeliveryMatrix uses real production for 15 P rows
(75 mode cells), independently produces M-custom-false, then asserts every
179 listed report/stdout/stderr/file cell with bytes.Equal after length/hash
validation: tree 33, JSON 37, CSV 37, Markdown 37, summary 35; all identical to
static bytes. Six absent cells remain separate compatible structural tests.
ROOT and CASE substitution only in this new matrix; existing export-specific
DEST/IGNORED substitutions remain allowed. No trimming, sorting, newline repair,
ANSI removal, binary decoding or expected-output updates.

Actual binary evidence now passes: TestExecutableInstalled25GoldenCells,
TestExecutableDelivery20Cells (five modes × four destinations),
TestExecutableBinaryExportFiveModes (immutable 10-byte scoped export),
TestExecutablePolicyDiagnosticGoldens (including D-missing-export), invocation
and debug/callback/terminal tests. TestRunLifecycle verifies render-error stop
and diagnostic ordering; TestProductionGlobalStyleAndOutSuppression plus new
TestExecutableExportSelectedColorRules verify Files gets mutated records and
truthy Out suppresses mutation even when ignored for delivery. Disabled global
same-key deletion and selected normal ANSI filename pass; no expanded historical
styled-name promise. Static-compat-v1 only, live differential stays manual.

## 4. Residual Risks

T029 package/API/error review and T030 final acceptance audit remain unchecked.
No claim that passing binary tests certifies F-003's unrelated exhaustive profile
or the repository's final completion gate.

## 5. Traceability

FR-003..006→public raw export/cwd/missing/cancel tests and unchanged partial-effect
suite; FR-001/002→real producing/file/stdout matrix plus binary twenty-cell
destination tests and lifecycle stop order; FR-005→selected binary post-color
filenames. T013/T017/T025–T028 now checked against actual APIs and commands.

---
