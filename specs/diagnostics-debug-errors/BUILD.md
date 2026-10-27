# F-008 Current Integration Audit — 2026-10-27

This section supersedes all old absent-CLI/facade/args-failure checkpoint prose
below. Acceptance is static-compat-v1, not authenticated source parity. No source
system was installed/run, no fixtures were modified, and no phase gate is asserted.

## 1. Implementation Scope

The actual logger is composed after style in cli.NewProduction and root Checker,
and consumed by selector/scanner/deliverer. Main is the only process exit site.
Added diagnostic_routing_test.go with real scan/selector/logger/render/delivery
and a controlled resolver carrying usable records plus E, across all 5 modes ×
stdout/out/files (15 structural cells). Logs stay stdout, pending-error debug
precedes callback prefix on stderr, report/export files stay diagnostic-free,
missing-export warnings continue with status 0. Added real diagnostic-writer
failure regression: before repair a preflight warning retried failed stderr via
fatal inspection (2 writes); cli.App now returns status 1 without reinspection
for diagnostic/write faults. Wrapped emitted PolicyExit suppression is tested.

## 2. Build Steps

Inspect all current pending integration tasks against scanner/App/leaf tests and
callable wrappers; add missing routing/writer assertions first; reproduce failed
write regression, repair it and rerun; audit six diagnostic manifests and actual
CLI streams/statuses; reconcile checklists using the actual consolidated suites.

## 3. Test Evidence / Task Traceability

| Tasks / contracts | Actual named suites |
|---|---|
| T002/009/010/011, callback/error-value/empty channels | scan.TestCoordinatorExactOrderAndUTF16, TestCoordinatorErrorAndEmptyChannels, TestRealTokenizerNormalizationPolicyAndConfig; cli.TestRunLifecycle; root customPath/config tests |
| T014/015 preflight/terminal policy/wrapped exit | executable invocation/policy goldens; policy preparation/enforcement tests; cli.TestDiagnosticWriterFailureStopsWithoutReinspection; TestPublicPolicyStateNeverLeaksBetweenScans |
| T016/017 warnings/fatal/partial effects | deliver structural/native tests, pipeline contract, cli lifecycle, scan terminal stages, TestExecutableDebugCallbackAndTerminalChannels |
| T018 failed diagnostics | new real preflight writer test, diagnostic short-write tests, scanner failed-debug terminal stages, deliver failed-warning tests |
| T019 composition/main-only exits | production constructors, external root tests, actual cmd main and executable statuses |
| T026 error-debug/resolve log order | scanner event recorder + real routing resolver Log forwarding + executable debug test |
| T027 six fixture pairs/status | invocation D-help/D-version, policy D-conflict/D-failOn/D-onlyAllow, export D-missing-export actual producer and binary tests |
| T028/029 routing/subprocess smoke | TestDiagnosticRoutingFiveModesThreeDestinations (15), invocation/error-flow/flags/delivery subprocess tests |
| T030/032 validation/evidence | canonical uncached test/race/vet/build, explicit help/version; this current section/checklists |

All current canonical checks pass. Exact commands/toolchain/pins in F001 current
BUILD; targeted tests also run on current packages. Timing uses injected seams
and a shared stage recorder rather than a claim about OS stream interleaving.
DEBUG selectors, exclusions, TTY/non-TTY, generic/named controls, inspection
fields/depth/hidden/color/clock and concurrent logger state remain covered by
the existing diagnostic package tests. No invented Node stack frames.

## 3a. Golden-Output Parity Evidence

| Flags | Committed fixture | Actual status / fixed streams |
|---|---|---|
| help/-h/precedence | D-help | 0 / identical |
| version/-v | D-version | 1 / identical |
| failOn + onlyAllow | D-conflict | 1 / identical |
| failOn MIT | D-failOn | 1 / identical |
| onlyAllow ISC | D-onlyAllow | 1 / identical |
| files / absent licenseFile | D-missing-export | 0 / identical |

Synthetic alpha records remain at the manifests' policy/export seam; only genuine
installed fixtures are treated as resolution evidence. Ordinary diagnostics and
DEBUG routing are structural beyond these fixed bytes. Normalization allowlist:
only documented `<DEST>` path substitution at export input; no transformation of
the six fixed expected stream bytes. No ANSI/date/stack stripping, trimming,
sorting or newline normalization. All-mode report bytes have separate 179-cell
and six-structural renderer assertions, not failure-case stderr substitutes.

## 4. Residual Risks / 5. Handoff

No F008 execution tasks remain. Native inspection/errno/time/platform bytes are
compatible, not authenticated; F003 full selected raw-normalizer profile and raw
envelope tests now pass independently, not by inference from diagnostic tests.
F001's final all-nine BUILD records uncached/race/reference-toolchain and actual
target-only executable checks; commit and independent Verifier gate remain pending.
Previous exact debug source
hashes and MIT license in target/NOTICE are retained. Current code reaches all
declared callable/CLI seams; consolidated test files satisfy behaviors without
manufacturing empty planned filenames. Maintainer live comparison stays manual.

---
## Archived implementation checkpoints (not current status)

# F-008 Build Evidence — bounded leaf implementation

Date: 2026-10-26. Acceptance: **static-compat-v1**, not historical byte parity.
Status: foundation and diagnostic/debug sink implemented; **integration incomplete**.
No source system was installed or executed. No fixtures were changed or generated.
No git/index/deletion operation was performed. No nested delegation was used.

## 1. Implementation Scope

- `target/model/errors.go`, `errors_test.go`: Fault, Terminal marker and PolicyExit;
  cause-preserving terminal returns independent of callback errors/ErrorValue.
  This resolves `model/value.go:286`'s undefined Fault build blocker.
- `target/internal/diagnostic/{diagnostic,events,inspect,debug,debug_options}.go`
  and corresponding tests: synchronous sink, fixed OC-01–06 events, compatible
  inspection, namespace selection, environment controls and local elapsed state.
- `target/test/integration/diagnostic_fixtures_test.go`: immutable fixture bytes
  for four fixed-emission seams. Does not simulate producer statuses.
- `target/NOTICE`: attribution for ported debug rules.
- Updated only F-008 PLAN/TASKS progress; no other slice's production code edited.

Coverage: leaf portions of FR-001/004–009, OC-01–08, SC-001/003. Stage timing,
callback/data coordination, selection, export and executable acceptance still
belong to their owners and remain unverified here. No CLI exists under
`target/cmd/license-checker/main.go`; this use case is **not declared complete**.
No alternative entry point or owner-stage stubs were introduced.

### Published contracts

```go
// model
type Terminal interface { error; Terminal() }
type Fault struct {
    Kind, Stage, Operation, Path, Message string
    Cause error
} // Error(), Unwrap(), Terminal(); Kind: Type/Parse/IO/Cancelled/Policy
type PolicyExit struct { Code int; Emitted bool; Cause error }
// Error(), Unwrap(), Terminal(); producers set Code:1, Emitted:true AFTER emission

// internal/diagnostic
type Styler interface { Support() model.Value }
type Config struct { Environment model.Environment; Styler Styler }
func ConfigFrom(model.Environment, Styler) Config
func New(Config) *Logger
func (*Logger) DebugLog(string, ...model.Value) error
func (*Logger) DebugError(error) error
func (*Logger) Emit(Event) error
func (*Logger) InspectError(error) error
func (*Logger) InspectionOptions() map[string]model.Value // independent copy
type EventKind string
type Event struct {
    Kind EventKind
    Flag string
    Package, Licenses model.Value
    Err error
}
```

Event identities: `PolicyConflict`, `CommaWarning` (Flag `failOn`/`onlyAllow`),
`FailOn`, `OnlyAllow`, `MissingExport`, `CallbackError`. Emit CallbackError writes
the exact prefix then inspected detail; InspectError emits fatal detail only.
Nil callback events emit nothing. No sink method chooses policy, status, empty
replacement or callback reachability. Producers use their minimal method subsets.
Fatal/write errors are Faults; failed/short writes stop without retry/recursion.

F-001: construct logger after styler; inspect callback via CallbackError then
continue render/delivery. Use errors.As for wrapped emitted PolicyExit and avoid
duplicate inspection; only main exits. F-003: keep pending resolver error separate
from terminal return, invoke DebugError before completion. Its void resolver Log
hook must capture a DebugLog write failure and propagate it terminally before
later stages; do not discard the returned error. F-005/F-007: emit fixed event
once, propagate write failure; only successful policy emission yields emitted
PolicyExit. These integrations are pending, not proved by leaf tests.

Inspection retains Fault context, fs.PathError operation/path, wrapped causes,
model.ErrorValue enumerable properties, and optional error capabilities
`DiagnosticProperties() *model.Object` / `DiagnosticHidden() *model.Object`.
No Node stack frames are fabricated. Hidden message/array length and optional
hidden error data are controlled by showHidden. Values use identity-aware cycle
detection, default inspect depth 2/maxArrayLength 100, configurable null/unlimited
depth and array length; no additional arbitrary recursion/size cap is imposed.
Generic DEBUG_* keys remain in the option bag; depth/showHidden/colors/hideDate,
maxArrayLength and breakLength are consumed by their corresponding presentation
paths. This is a compatible inspector, not a historical Node runtime emulator.

## 2. Build Steps

1. Read mandatory SPEC/PLAN/TASKS, shared architecture and current model/args APIs.
2. Write typed-error and exact-literal tests first. Initial test command fails on
   missing Fault/Terminal/PolicyExit, confirming the reported foundation blocker.
3. Implement error contracts and sink; add inspection, selector, formatting and
   option-control tests together with implementation.
4. Read pinned upstream debug assets statically; port selectors, option coercion,
   namespace hash, elapsed/date/color rules. Log override remains stdout, while
   default color detection uses **stderr TTY for both namespaces**, as upstream
   node.js does; DEBUG_COLORS overrides it. Ordinary diagnostics are independent.
5. Add four immutable fixed-emission fixture comparisons, run all available
   checks, and reconcile progress without marking absent integration complete.

Independent leaf/debug work proceeded before unavailable owner-stage joins under
the bounded assignment and PLAN's leaf-first execution allowance. No dependencies
were installed or added; Context7 queried `/golang/go/go1.26.7` for errors.As,
Unwrap and writer failure handling. Runtime environment is injected/snapshotted,
not globally read or mutated. Logger-owned state/writes are mutex-protected.

### Static rule provenance

Retrieved read-only on 2026-10-26; never executed:

| Asset | SHA-256 |
|---|---|
| https://raw.githubusercontent.com/debug-js/debug/3.1.0/src/node.js | `23a1f983515544cdb386e1c17605ec4717399ac95c1be9d8f1cb5b2c116a1494` |
| https://raw.githubusercontent.com/debug-js/debug/3.1.0/src/debug.js | `c2df5319cf8768d1bb64f99f74e7dc14188a9455b20509b9a8c4bd126a2b5e4e` |

License read at `https://raw.githubusercontent.com/debug-js/debug/3.1.0/LICENSE`;
MIT notice retained in target/NOTICE. Initial unpkg retrieval timed out; versioned
GitHub retrieval succeeded. `curl -fsSL --max-time 30 URL | shasum -a 256` recorded
the hashes; no downloaded code was run or made a runtime dependency.

## 3. Test Evidence

Actual toolchain: `go version go1.27.3 darwin/arm64` (module go directive 1.26.0).
Commands below run from `target/`:

| Command | Observed result |
|---|---|
| initial `go test ./model ./internal/diagnostic` | expected compile failure: undefined Fault, Terminal, PolicyExit |
| `go test ./model ./internal/diagnostic ./test/integration` | PASS, all three packages |
| `go test -race ./model ./internal/diagnostic ./test/integration` | PASS, all three packages |
| `go test ./...` | FAIL only existing internal/args tests listed below; model/diagnostic/integration PASS |
| `go test -race ./...` | same two args assertion failures; model/diagnostic/integration PASS, no race reported |
| `go vet ./...` | PASS |
| `go build ./...` | PASS; foundational library compilation unblocked, not executable acceptance |
| `go build ./cmd/license-checker` | not run: CLI path absent; acceptance remains blocked on F-001 |

F-002 findings (not edited):

1. `internal/args/defaults_test.go:33–34`, TestDefaultsAllBranches: the loop
   includes `model.Number(math.NaN())` at line 21, then requires StrictEqual of
   the retained extra value against itself. model.StrictEqual correctly compares
   numbers with `==` (`model/value.go:157–158`), so NaN fails even without mutation.
   This assertion cannot establish mutation for the NaN case.
2. `internal/args/nopt_test.go:31,43–44`, TestGrammar/no_invented_alias expects
   `-j` to create unknown key `j=true`. `schema.go:28–41` resolves unique prefixes;
   `nopt.go:82` resolves `j` to `json`, leaving `j` undefined. Owner must reconcile
   the assertion with abbreviation semantics; do not blindly add a j alias.

Unit evidence: errors.Is/As through nested wrappers, context cancellation/IO,
emitted PolicyExit, literal spelling/LFs/array substitutions, callback prefix and
embedded newlines, fatal/context/property detail, cyclic objects/arrays/error JSON,
unlimited-depth representative value, writer/short-write failures, snapshot and
option-copy isolation, concurrent logger writes, disabled noninspection, all
selector variants, `%s/%d/%i/%f/%j/%o/%O/%%`, TTY/non-TTY and overrides, date/hideDate,
elapsed isolation, hidden fields, depth, maxArrayLength, generic option coercion.

## 3a. Golden-Output Parity Evidence

Fixtures remain under `specs/fixtures/source-derived/diagnostics/`; the explicit
user instruction forbids fixture edits/copies and approves these source-derived
oracles. They are **not authenticated historical captures**. Table-driven
`TestDiagnosticFixedFixtureBytes` reads each manifest and compares stdout/stderr
with `bytes.Equal`, including empty files. No target-produced expectations.
No runnable target binary exists yet, so these are sink seam tests, not binary
golden tests or full F-008 completion.

| Mode/flag seam | Fixture | Stream byte result | Status/integration |
|---|---|---|---|
| conflict, `--failOn MIT --onlyAllow ISC` | D-conflict | identical | producer/CLI status 1 pending |
| failOn MIT, alpha@1.0.0 MIT | D-failOn | identical | producer status 1 pending |
| onlyAllow ISC, alpha@1.0.0 MIT | D-onlyAllow | identical | producer status 1 pending |
| files, missing licenseFile alpha@1.0.0 | D-missing-export | identical | continuation/status 0 pending |
| help | D-help | not exercised | F-001 owns byte/status 0 test |
| version | D-version | not exercised | F-001 owns byte/status 1 test |
| both comma-warning flags, callback prefix, p@1 substitutions | SPEC OC-02–06 literals | identical unit assertions | stage/status behavior pending |
| DEBUG selectors/control/routing/inspection | structural unit cases | compatible per Conformance Matrix | resolver/CLI ordering pending |
| Tree/Summary/JSON/CSV/Markdown × stdout/out/files | no F-008 report fixture claim | destination-independent sink routing tested | full pairwise stage matrix pending |

**Normalization allowlist applied: none.** No trimming, date removal, ANSI
stripping, sorting, newline rewriting or path substitution is used in these four
fixed stream comparisons. Variable debug/inspection bytes are checked separately
by structural assertions, not normalized into a false historical-byte claim.
Manifest expectedStatus is not treated as evidence of an executed status.

## 4. Residual Risks / Remaining Handoff

- T002, T009–011, T014–019, T026–030 and T032 remain unchecked. F-001/F-003/F-005/
  F-006/F-007/F-009 implementations are absent; no stage-order, policy deduplication,
  callback-with-data continuation, exclusion/empty timing, fatal partial-effects,
  export continuation or all-mode CLI routing claim is made.
- Four exact diagnostic emission byte cases do not satisfy all six manifest
  stream/status acceptance scenarios. No CLI entry point, binary golden matrix,
  help/version or process-status execution exists here.
- Two F-002 assertions prevent repository-wide green test/race results; owner
  action required. Successful vet/build alone is not a phase PASS.
- Native error text, inspection quote/layout, basic ANSI palette and elapsed/date
  bytes are compatible under the declared profile, not a recovered Node runtime.
  Generic options unsupported by this value representation remain retained for
  consumers, not silently removed; no JS custom inspector function is evaluated.
- Manual live differential verification remains a maintainer-only, out-of-flow
  step. No final parity/completion promise is made by this bounded build.

## 5. Traceability

| Changes/tests | SPEC / architecture | Tasks |
|---|---|---|
| model errors + chain tests | FR-006; architecture outcomes §§223–273 | T003/T005 |
| configuration/writes + failure/isolation tests | FR-006/007; constructor seam §293 | T004/T006 |
| fixed events + exact bytes | FR-001/004/005/009, OC-01–06 | T008/T012/T013; partial T027 |
| inspection + property/cycle/depth tests | FR-006/008, OC-03/08 | T007/T022 |
| debug/options + selector/control/format tests | FR-007/008, OC-07; static debug port | T020–025 |
| NOTICE/provenance | shared architecture dependency attribution | T031 |
| this evidence and living progress | bounded WP-01–03; no false integration gate | T001; T032 pending |

## Shared error-value carrier repair evidence (2026-10-26)

Explicitly assigned shared MODEL Builder work changed model/errors.go: ErrorData
moved from value.go into its error-contract owner, gained a private *Fault payload,
Error/Unwrap/DiagnosticProperties, and ErrorValueFromFault constructor. Existing
Fault/PolicyExit/Terminal contracts are unchanged. ErrorData does not implement
Terminal. Typed cause/category/stage/operation/path remain inspectable through
errors.As/Is but never become model enumerable fields. F-009 loader now retains
the fault instead of discarding it after extracting a message. Diagnostic code
was not edited; actual logger.InspectError(ErrorData) test confirms metadata and
cause survive via the existing Unwrap mechanism.

New model/seam_test.go regression tests exercise Type/Parse/IO loading, empty own
keys, no Terminal marker, enumerable own-message precedence, and no projection
leakage. Full currently present `go test ./...`, `go test -race ./...`,
`go vet ./...`, `go build ./...` pass; `go build ./cmd/license-checker` fails
(directory absent). Full F-008 integration is still incomplete. No fixture/source/
module/diagnostic-code edits, source run/install, Git operations or delegation.
