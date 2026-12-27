# Build: flag parsing

## 1. Implementation Scope

- T001–T008: `target/internal/jsvalue/{value,object}.go` and corresponding tests implement tagged primitive values, truthiness, basic string conversion, UTF-16 ordering, object construction, assignment, lookup and deletion.
- T009–T016: JS own-key ordering, abbrev and nopt lexical helpers, has-flag and supports-color detection in `internal/jsvalue`, `internal/argv`, and `internal/ansi`, with adjacent tests.
- T017–T024: Chalk capability and styling, diagnostic console, parser debug switch, Darwin TTY adapter and memoized home lookup, with adjacent tests.
- T025–T032: path resolution, validators, cleanup, parser construction and token pass in `internal/argv`, with worked-trace tests.
- T033–T040: raw metadata, wrappers, ordered defaults and `parseInvocation` wiring in `cmd/license-checker/main.go`; the runnable command parses real flags before early exits and passes parsed `start` to the existing normal branch.
- Added validation tasks T039–T046 (IDs reused by the revised task list): corrected metadata mutation and cleanup diagnostics, added canonical ordered custom-format loading and evidence helpers, and extended record projection for the canonical alpha/app examples. The earlier T039–T040 descriptions above refer to the prior task list.
- T047–T051 propagate actual projection options through extraction, render ordered JSON, pass the parsed object through `run` and `runNormal`, and exercise the real executable on the realistic JSON and early-exit cases.
- Latest revised T033, T039–T041 and T050–T053 add full raw-trace coverage, receiver-aware metadata, verified debug calls, and effective-UID native home lookup. The latest T050–T051 IDs supersede the earlier task numbering above.
- Latest T050–T053 revision changes native home precedence: nonempty invocation `HOME` is used first; an absent or empty `HOME` uses effective-UID account lookup. `parseInvocation` injects this adapter, and `run` continues to pass the real parsed options to the normal pipeline.

## 2. Build Steps

- Implemented T001–T008 in task order, writing each test and observing its failure before implementing the corresponding function.
- Implemented T009–T016 in task order, with each test failing for its missing function before implementation.
- Implemented T017–T024 in task order, with each test failing before implementation.
- Implemented T025–T032 in order; each initial test failed to compile on the missing function before implementation.
- Implemented T033–T039 test-first in order. T040 is a validation-only test of the already-wired executable, so its first run passed rather than demonstrating a failing implementation.
- Revised T039 was already implemented as the indexed library specifies; added absent-native fallback cases and preserved the existing native-error test. Revised T040–T046 tests were added and observed failing before the respective changes.
- T047–T050 tests were added in order and initially failed before implementation; T051 extends an existing executable validation test and passed immediately after T050 wiring. The existing normal-stage tests were updated only to pass the new options object, without changing their expected outputs.
- Latest T033, T039, T041, T052 and T053 were verification tasks over existing code and their added or existing tests passed immediately; T040, T050 and T051 were tested with failing tests before implementation. Existing metadata tests were adapted to the explicit receiver call without changing expected output.
- For the latest T050–T053 revision, wrote failing T050 and T051 tests first, then implemented HOME-first resolution and injectable account lookup. T052 and T053 verify the existing wiring and executable behavior, respectively; no expected output of an existing test was changed.
- Checked off each task after its implementation and the full existing test suite passed.

## 3. Test Evidence

- Added `value_test.go` and `object_test.go` with the T001–T008 cases, plus prototype lookup and NaN truthiness.
- Ran `go test ./internal/jsvalue` before each implementation; each failed on the missing function.
- Ran `go test ./...` after each implementation; all packages passed. Ran `gofmt -w internal/jsvalue/*.go`, `go test ./...`, and `go build ./...` after T008; both commands passed.
- Did not run the source system.
- For T009–T016, ran the relevant package test before each implementation (compile failure on the missing function), `go test ./...` after each, and `go build ./...` after T016; all final commands passed. Read indexed `abbrev/abbrev.js`, `nopt/lib/nopt.js`, `has-flag/index.js`, and `supports-color/index.js` via CodeGraphContext.
- For T017–T024, ran the relevant package test before each implementation and `go test ./...` after each; final `go build ./...` passed. Indexed library evidence read via CodeGraphContext: `chalk/index.js`, `ansi-styles/index.js`, `osenv/osenv.js`, and `os-homedir/index.js`.
- For T025–T032, read indexed `nopt/lib/nopt.js` via CodeGraphContext, ran each package test before implementation, `go test ./...` after each, then `go build ./...`; final suite and build pass. Added `TestTokenWorkedTraces` for the worked data/remain examples, `TestTokenDebugCalls`, validator tests, and the realistic input's raw fields.
- For T033–T040, re-read indexed nopt code via CodeGraphContext. Each T033–T039 package test first failed on its missing implementation; `go test ./...` passed after each, and final `go build ./...` passed. Added controlled raw/default/wrapper tests, TC-002–TC-009 tests, realistic ordered option checks and exact named-profile debug bytes. Added `TestParsedExecutable` in `cmd/license-checker/parse_test.go` (separate file from the task's suggested file): it creates the realistic fixture, builds the target executable, and asserts exact stdout, stderr and status for `-hv=false pos --- --json` and `--no-h --version`.
- For revised T039–T046, re-read indexed `os-homedir/index.js`, `osenv/osenv.js`, and `nopt/lib/nopt.js` via CodeGraphContext. Ran targeted failing tests for T040–T046, `go test ./...` after each, and `go build ./...` once after T046; all final commands passed. T039's added absent-native cases passed immediately because that behavior already existed.
- T047–T051: added extraction and JSON unit tests and exact realistic `runNormal`, `run`, and subprocess checks. The subprocess test builds `./cmd/license-checker` from the target module root, creates the complete fixture, and verifies all bytes, streams, and exit statuses for canonical JSON and both early exits. The expected JSON is read from the frozen report-rendering SPEC's realistic example, with `/scan` replaced by the fixture path and the specified extra stdout LF. `go test ./...` and `go build ./...` pass; no source system was run.
- Latest T033 table-tests all 13 worked raw traces through `Raw`, including full data and original/cooked/remain metadata; T040 tests an alternate receiver, mutations and escaped tokens; T041 tests ordered calls, arguments and exact final diagnostic. T050–T051 test injected UID lookup independent of `HOME`. T053 builds and runs the target executable with `HOME` absent, testing both absolute and native-home-relative `customPath` against the full canonical JSON and both exact early exits. `go test ./...`, `go vet ./...` and `go build ./...` pass. Fixed unkeyed `records.Field` test literals flagged by vet.
- Latest T050–T053: unit tests verify nonempty HOME suppresses account lookup, empty/absent HOME selects the effective UID, and lookup errors propagate without `USER` fallback. The real target executable was built and run twice with debug enabled and `--customPath ~/format.json --help`: once with a temporary HOME and once with HOME absent. In each, the validated-path diagnostic and exact help suffix matched, stdout was empty, and exit status was 0. Canonical realistic JSON and both early-exit cases also pass. Final `go test ./...`, `go vet ./...`, and `go build ./...` passed; the source system was not run.

## 4. Residual Risks

- Realistic parsed option order/values and both executable early-exit cases are verified; the source was not run. TC-001/TC-010 whole-test historical environment and downstream behavior remain unverified as noted in the plan.
- Cleanup debug now models String/Boolean/Array constructor values and tests ordered custom-format and rejected-path calls. Path-module descriptor presentation and complete nonempty-debug output remain incompletely modeled and verified.
- Indexed nopt's final cleanup call is `debug("k=%s val=%j", k, val, data[k])`, with the temporary array and final value as separate arguments; SPEC diagnostics describes only the final value. The port follows indexed nopt and passes both arguments.
- Prototype/special-property behavior and JavaScript numeric-string coercion beyond the tested cases remain incompletely modeled; Go map-based descriptor lookup cannot reproduce all inherited-function and shadowed-method failure behavior.
- Earlier T039 / T024 contradiction: an earlier native-error fallback expectation conflicted with indexed `os-homedir/index.js` and `osenv/osenv.js`. They call native `os.homedir` without catching errors; fallback applies only if the native function is absent. Latest T039 now explicitly expects the source-faithful behavior, which is verified. In the existing `func() string` interface a native error propagates as a panic.
- Console formatting tests cover the named shallow profile and selected nopt placeholders, not the complete sequence of token and validation debug calls. Go-map inspection beyond the empty/shallow cases and cyclic JSON formatting are not established by this slice.
- The named empty-argv shallow debug profile is verified through `Parse` and `parseInvocation`; the full debug sequence for all nonempty inputs and parser-construction environment snapshot are still not comprehensively verified. Metadata `toString` accepts an explicit receiver and observes that receiver's current original array.
- **T041 acceptance decision:** at the user's direction, indexed nopt's `debug("k=%s val=%j", k, val, data[k])` is authoritative: the temporary array and final value are both supplied, yielding `k=customFormat val=[] undefined\n`. This supersedes the contradictory frozen SPEC example for acceptance without modifying the frozen SPEC. The argument list and resulting console line are tested.
- T042 deliberately supplies only the assigned canonical object loader, not F-003's full arbitrary-root/error-as-data contract; T046 supplies the named custom projection cases, not the complete F-006 algorithm. The complete realistic executable JSON report now matches the SPEC byte for byte.
- Normal-stage wiring now passes the actual parsed options object, consumes canonical `start`, `customPath`, `relativeLicensePath`, `csv`, and `json`, and preserves the existing tree path. Other flag consumers and complete error-as-data handling remain outside these assigned tasks; the retained F-001 literal adapter exists only as a test helper.
- The new JSON emitter covers the assigned canonical values, ordering, escaping and undefined-array cases; full JavaScript JSON behavior for arbitrary values, cycles, and all Unicode/number spellings remains unverified. The realistic acceptance test reads its expected example from the repository SPEC and therefore requires that artifact to remain available when the test runs.
- Abbreviation prefixes that end inside a UTF-16 surrogate pair cannot be represented losslessly in a Go string; the fixed ASCII option descriptor names do not exercise this case.
- Prototype support is limited to the assigned primitive tests: the default `__proto__` value and prototype-cycle handling are not fully modeled. Further parser integration should verify special-property cases, including inherited-property ownership.
- Number-to-string conversion uses Go's fixed formatting; JavaScript exponential-format thresholds and all non-assigned coercion cases remain unverified.

## 5. Traceability

- T001–T003: SPEC FR-004, cleanup conversion and default truthiness.
- T004–T008: architecture §3 ordered values, UTF-16 comparison, property mutation and prototype lookup; SPEC token pass and cleanup.
- T009–T014: architecture §3, SPEC token steps 1–4, WP1–WP2.
- T015–T016: architecture §4 supports-color and SPEC FR-004, WP3.
- T017–T023: WP3, SPEC FR-004/007 and diagnostics; T024: WP4 and SPEC FR-005, subject to the indexed-library contradiction above.
- T025–T030: WP4, SPEC FR-001/005/007 path and validation rules; T031–T032: WP5, SPEC token steps and worked raw traces.
- T033–T040: WP5–WP7, SPEC FR-001–007 and the command composition root; ordered realistic options, exact shallow debug profile, and both F-001 early-exit byte examples tested.
- Revised T039–T041: SPEC FR-005, FR-003 and FR-007, subject to the source-code contradictions above. T042–T046: canonical custom-format and record evidence/projection cases in the added tasks and package-records SPEC.
- T047–T051: package-records projection propagation, report-rendering canonical JSON, architecture composition root and F-002 realistic executable acceptance.
- Latest T033, T039–T041 and T050–T053: F-002 raw traces, native-home resolution, cleanup debug acceptance decision, command wiring and executable fixture; `go vet` literal repair.
- Latest T050–T053: HOME-first native adapter, effective-UID fallback and error propagation per revised task instructions; parser injection, existing pipeline wiring and both real executable environment cases.
