# Implementation Tasks: License Policy and Early Failure (F-008)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. One task list covers all three stories.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 25 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 15 |
| Validation | 1 |
| Polish / cross-cutting | 9 |
| Parallel opportunities | 7 |
| MVP scope (P1 stories) | 10 |

## Task Format Rules

Each task is test-first: implement the named function only after its named test. `Depends` identifies earlier tasks and existing predecessor interfaces; `Test` states concrete inputs and expected results. Story labels apply only within story phases. The final cross-cutting tasks wire and exercise the real executable.

## Carryover and unresolved items

- **NEEDS CLARIFICATION — T008, T009, T015, T025:** Historical installed graph and runner for TC-001–TC-009 are unavailable. Preserve their stated assertions using explicitly synthetic records; do not claim historical replay, infer historical offenders, or equate stubbed `process.exit` with termination. SPEC § Open Questions; PLAN WP5–WP6.
- Carry forward F-005 malformed `/scan` root full-output qualification; F-006 extraction table mislabeled post-selection; F-007 residual SPDX fallback coverage, integer-key and both-flags regression coverage, and OS callback-error producer limitation (see `specs/ARCHITECTURE.md` §6 and `specs/record-selection/BUILD.md` § Residual Risks). Do not infer missing behavior or introduce early normalization.

## Phase 1 — Setup

No shared setup is assigned to F-008.

## Phase 2 — Foundation

No shared foundation is assigned to F-008; reuse existing `jsvalue`, `diag`, `records` and `selection` packages.

## Phase 3 — Story: Reject forbidden licenses (Priority: P1)

- [x] T001 [US1] Implement `SplitPolicyTokens(value jsvalue.Value) ([]string, error)` in `target/internal/policy/tokens.go`.
  Depends: existing `target/internal/jsvalue/value.go` and F-007 ECMAScript whitespace behavior in `target/internal/selection/exclude.go`.
  Test: `target/internal/policy/tokens_test.go`: TC-002 and TC-008 inputs `"MIT; ISC"` → `["MIT","ISC"]`; `" ; MIT ; ; ISC "` → `["MIT","ISC"]`; `"MIT,ISC"` → `["MIT,ISC"]`; `" ; "` → `[]`; `42` → categorized TypeError with operation `checker.split` and message `checker.split is not a function`; U+FEFF around `MIT` is trimmed and U+0085 retained.
  Acceptance: PLAN WP1; SPEC FR-003 and algorithm steps 4–5.

- [x] T002 [US1] Implement `DenyMatches(licenses jsvalue.Value, token string) bool` in `target/internal/policy/match.go`.
  Depends: existing `target/internal/jsvalue/value.go`.
  Test: `target/internal/policy/match_test.go`: TC-007 input `"Apache License, Version 2.0"`, identical token → `true`; TC-009 `"ISC"`, `"ISC"` → `true`; `"MIT OR ISC"`, `"MIT"` → `false`; `["MIT"]`, `"MIT"` → `false`.
  Acceptance: PLAN WP1; SPEC FR-004.

- [x] T003 [US1] Implement `DenyDiagnostic(licenses jsvalue.Value) string` in `target/internal/policy/diagnostic.go`.
  Depends: existing `jsvalue.ToString`.
  Test: `target/internal/policy/diagnostic_test.go`: `"MIT"` → `"Found license defined by the --failOn flag: \"MIT\". Exiting.\n"`; `["MIT","ISC"]` → `"Found license defined by the --failOn flag: \"MIT,ISC\". Exiting.\n"`; `"a\"b"` → `"Found license defined by the --failOn flag: \"a\"b\". Exiting.\n"`.
  Acceptance: PLAN WP2; SPEC Output Contract.

- [x] T004 [US1] Implement `Prepare(onlyAllow, failOn jsvalue.Value) (Prepared, error)` and its `Prepared` value type in `target/internal/policy/prepare.go`.
  Depends: T001; existing `jsvalue.Truthy`.
  Test: `target/internal/policy/prepare_test.go`: TC-002 `failOn="MIT;ISC"` → deny `["MIT","ISC"]`, allow `[]`; TC-004 `onlyAllow="MIT; ISC"` → allow `["MIT","ISC"]`; both `onlyAllow="ISC", failOn=" ; "` → both `[]`; `onlyAllow="MIT", failOn="MIT"` → deny `["MIT"]`, allow `[]`; `failOn=42` → TypeError `checker.split is not a function`.
  Acceptance: PLAN WP4; SPEC FR-003, FR-007.

- [x] T005 [US1] Implement `AllowDiagnostic(id string, licenses jsvalue.Value) string` in `target/internal/policy/diagnostic.go`.
  Depends: existing `jsvalue.ToString`.
  Test: `target/internal/policy/diagnostic_test.go`: `id="a@1", licenses=["MIT","ISC"]` → `"Package \"a@1\" is licensed under \"MIT,ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"`; `id="a@1", licenses="MIT OR ISC"` → `"Package \"a@1\" is licensed under \"MIT OR ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"`.
  Acceptance: PLAN WP2; SPEC FR-005 and Output Contract.

- [x] T006 [US1] Implement `AllowMatches(licenses jsvalue.Value, token string) (bool, error)` in `target/internal/policy/match.go`.
  Depends: existing `target/internal/jsvalue/value.go`.
  Test: `target/internal/policy/match_test.go`: `"MIT OR ISC","IT"` → `(true,nil)`; `["MIT","ISC"],"IT"` → `(false,nil)`; `["MIT","ISC"],"MIT"` → `(true,nil)`; `"MIT OR ISC","BSD"` → `(false,nil)`; `null,"MIT"` → categorized TypeError for indexOf.
  Acceptance: PLAN WP1; SPEC FR-005; no SPDX satisfaction.

- [x] T007 [US1] Implement `LicenseValue(record records.Record) jsvalue.Value` in `target/internal/policy/record.go` to retrieve the existing `licenses` field without altering field order or value identity.
  Depends: existing `records.Record`, `jsvalue.NewValue`.
  Test: `target/internal/policy/record_test.go`: fields `[{licenses:"MIT"},{path:"/scan"}]` → string `"MIT"`; fields `[{licenses:["MIT","ISC"]}]` → array `["MIT","ISC"]`; missing licenses → `undefined`.
  Acceptance: PLAN WP5; SPEC FR-004–006.

- [x] T008 [US1] Implement `FirstAllowFailure(table *records.Table, tokens []string) (*Rejection, error)` and its intentional-rejection value type in `target/internal/policy/allow.go`.
  Depends: T005, T006, T007.
  Test: `target/internal/policy/allow_test.go`: TC-004 synthetic `a@1="MIT", b@1="BSD"` with `["MIT","ISC"]` → reject `b@1`; TC-005 synthetic `a@1="MIT"` with `["ISC"]` → reject `a@1`; TC-006 synthetic `a@1="MIT", b@1="ISC"` with SPEC COMPLETE tokens → no rejection, recorded stub exit remains `0`; `a@1=["MIT","ISC"]` and `["IT"]` → exact T005 array diagnostic; empty tokens → no rejection.
  Acceptance: PLAN WP5; SPEC FR-005, FR-007; synthetic TC checks do not assert historical offender or terminate a stubbed exit.

- [x] T009 [US1] Implement `Enforce(selected selection.Outcome, prepared Prepared) (selection.Outcome, *Rejection, error)` in `target/internal/policy/enforce.go`.
  Depends: T002, T003, T004, T007, T008; existing `records.Table`, `selection.Outcome`.
  Test: `target/internal/policy/enforce_test.go`: synthetic TC-001/002/007–009 records with `MIT`, `ISC`, `Apache License, Version 2.0` and corresponding SPEC strings → rejection status `1`; ordered `a@1=["MIT","ISC"], b@1="MIT"` with deny `MIT` → first rejection `"Found license defined by the --failOn flag: \"MIT\". Exiting.\n"`; empty table → unchanged outcome and no rejection; no callback or output is produced by this function.
  Acceptance: PLAN WP5; SPEC FR-004, FR-007; no domain `os.Exit`.

- [x] T010 [US1] Implement `CompletePolicy(out selection.Outcome, debug func(error), callback func(error, *records.Table))` in `target/internal/policy/complete.go`.
  Depends: T009; existing `selection.Outcome`.
  Test: `target/internal/policy/complete_test.go`: outcome `(nil,{a@1:{licenses:"MIT"}})` → callback exactly once `(nil,same table)`, debug calls `0`; outcome `(error("broken"), same table)` → debug `broken` then callback with same error and table; rejection is not passed to completion.
  Acceptance: PLAN WP5; SPEC FR-006 and algorithm step 8.

## Phase 4 — Story: Permit specified licenses (Priority: P2)

- [x] T011 [US2] Implement `TestAllowControlledExamples` in `target/internal/policy/allow_test.go` to verify the existing allow enforcement boundary.
  Depends: T009, T008.
  Test: `a@1="MIT OR ISC"` with `IT` → pass unchanged; same record with `BSD` → `Package "a@1" is licensed under "MIT OR ISC" which is not permitted by the --onlyAllow flag. Exiting.\n`; `a@1="MIT"` with `ISC` → `Package "a@1" is licensed under "MIT" which is not permitted by the --onlyAllow flag. Exiting.\n`; empty selection → pass unchanged.
  Acceptance: PLAN WP5; SPEC US2 and FR-005.

## Phase 5 — Story: Validate policy invocation (Priority: P3)

- [x] T012 [US3] Implement `ConflictDiagnostic() string` in `target/internal/policy/diagnostic.go`.
  Depends: none.
  Test: `target/internal/policy/diagnostic_test.go`: `ConflictDiagnostic()` → `"--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n"`.
  Acceptance: PLAN WP2; SPEC FR-001 and Output Contract.

- [x] T013 [US3] Implement `CommaWarning(flag string) string` in `target/internal/policy/diagnostic.go`.
  Depends: none.
  Test: `target/internal/policy/diagnostic_test.go`: TC-003 `"failOn"` → `"Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"`; `"onlyAllow"` → same text with `--onlyAllow`.
  Acceptance: PLAN WP2; SPEC FR-002.

- [x] T014 [US3] Implement `New(console *diag.Console) *Policy` and its `Policy` type in `target/internal/policy/policy.go`.
  Depends: existing `diag.NewConsole`.
  Test: `target/internal/policy/policy_test.go`: construct with captured stdout/stderr → both `""`, non-nil policy retaining supplied console.
  Acceptance: PLAN WP3; architecture § Composition Root, side-effect-free construction.

- [x] T015 [US3] Implement `(p *Policy) Preflight(failOn, onlyAllow jsvalue.Value) *Rejection` in `target/internal/policy/preflight.go`.
  Depends: T012, T013, T014; existing `jsvalue.Truthy` and diagnostic console.
  Test: `target/internal/policy/preflight_test.go`: TC-003 `failOn="MIT,ISC", onlyAllow=""` → no rejection and exact T013 warning; `failOn="MIT", onlyAllow="ISC"` → rejection status `1`, exact T012 stderr, no warning; `failOn="", onlyAllow="MIT"` → no rejection and stderr `""`; `onlyAllow="MIT,ISC"` → onlyAllow warning once.
  Acceptance: PLAN WP3; SPEC FR-001–002, FR-007.

## Phase 6 — Validation

- [x] T016 Implement `TestPolicyRealisticSelection` in `target/cmd/license-checker/fixture_f008_test.go`, reusing the existing real-file F-007 fixture construction in `target/cmd/license-checker/fixture_f007_test.go`.
  Depends: T001–T015; existing F-007 scan/selection fixture and `target/cmd/license-checker/normal.go`.
  Test: realistic 13-record selected table + deny `MIT` → alpha `MIT OR ISC` passes, app rejects with exact SPEC deny line; allow `MIT` → deep rejects with exact SPEC allow line; filtered app + deny `MIT,ISC` → unchanged app table; deny `not-a-license` → all 13 full records unchanged; callback error `broken` on success → debug before callback with same error; fatal selection error → no enforcement or callback. Run `cd target && go test ./...` → exit `0`.
  Acceptance: PLAN WP5–WP6 and SPEC SC-002–003. No source installation, execution, or generated source golden.

## Phase 7 — Polish & Cross-Cutting

- [x] T017 Implement `preflightPolicy(options *jsvalue.Object, console *diag.Console) *policy.Rejection` in `target/cmd/license-checker/main.go`.
  Depends: T015.
  Test: `target/cmd/license-checker/main_test.go`: failOn `MIT`, onlyAllow `ISC` → status `1`, exact T012 diagnostic on stderr, stdout `""`; failOn `MIT,ISC`, onlyAllow `""` → no rejection, exact T013 warning.
  Acceptance: PLAN WP6; SPEC FR-001–002.

- [x] T018 Implement `preparePolicy(options *jsvalue.Object) (policy.Prepared, error)` in `target/cmd/license-checker/main.go`.
  Depends: T004.
  Test: `target/cmd/license-checker/main_test.go`: onlyAllow `ISC`, failOn ` ; ` → both lists empty, no error; failOn `42` → TypeError `checker.split is not a function`.
  Acceptance: PLAN WP6; SPEC FR-003.

- [x] T019 Implement `enforcePolicy(selected selection.Outcome, prepared policy.Prepared) (selection.Outcome, *policy.Rejection, error)` in `target/cmd/license-checker/main.go`.
  Depends: T009.
  Test: `target/cmd/license-checker/main_test.go`: selected `a@1` with `MIT` and deny `MIT` → status `1` and exact T003 diagnostic; deny `ISC` → same selected table, no rejection.
  Acceptance: PLAN WP6; SPEC FR-004–006.

- [x] T020 Update `NewNamespaces(env Env, console *Console) *Namespaces` in `target/internal/diag/namespaces.go` to enable `license-checker:error` independently from `license-checker:log` while retaining existing log behavior and skip precedence; split `DEBUG` using JavaScript whitespace and commas, including form feed.
  Depends: existing `target/internal/diag/namespaces.go`.
  Test: `target/internal/diag/namespaces_test.go`: `DEBUG=license-checker:error` → error enabled, log disabled; `DEBUG=license-checker:log` → log enabled, error disabled; `DEBUG=license-checker:*,-license-checker:error` → log enabled, error disabled; `DEBUG=unused\flicense-checker:error` → error enabled, log disabled.
  Acceptance: PLAN WP5–WP6; SPEC FR-006; `specs/ANALYSIS.md` debug 3.2.7 contract.

- [ ] T021 Update `(n *Namespaces) Error(err error)` in `target/internal/diag/namespaces.go` for the callback-error namespace and stderr sink; port reachable debug 3.2.7 formatting including error class heading, inspected environment options, color and elapsed suffix.
  Blocked: Existing `TestNamespaceError` requires the old unheaded output, while this task requires `Error: broken`; SPEC.md FR-006 does not state the new exact diagnostic, and existing expected values may only be changed when SPEC.md states the new value.
  Depends: T020; existing `diag.Console`.
  Test: `target/internal/diag/namespaces_test.go`: `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=0`, error `broken` → stderr `"license-checker:error Error: broken\n"`, stdout `""`; `DEBUG=license-checker:log` with same error → stderr `""`, stdout `""`; `DEBUG_HIDE_DATE=off`, `DEBUG_COLORS=0` and injected UTC clock `2026-01-02T03:04:05.000Z` → stderr `"2026-01-02T03:04:05.000Z license-checker:error Error: broken\n"`; `DEBUG_COLORS=1`, first call and injected zero elapsed → stderr `"  \u001b[34;1mlicense-checker:error \u001b[0mError: broken \u001b[34m+0ms\u001b[0m\n"`, stdout `""`. Preserve multiline prefix handling and debug's elapsed formatting.
  Acceptance: PLAN WP5; SPEC FR-006; architecture § Composition Root step 7 and debug 3.2.7 dependency decision. Source-runtime stack frames remain excluded.

- [ ] T022 Update `runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/normal.go` to use the `license-checker:error` debug method for callback errors, not `logger.Log`.
  Blocked: The existing `TestF008CallbackErrorDebug` requires the old unheaded diagnostic, whereas this task requires the new heading; SPEC.md FR-006 does not state the new exact diagnostic.
  Depends: T010, T018, T019, T021; existing `scanInstalled` and delivery.
  Test: `target/cmd/license-checker/normal_test.go`: inject callback error `broken` with one valid selected `MIT` record and `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=0` → stderr begins `"license-checker:error Error: broken\nFound error\nError: broken\n"`, no debug text on stdout, callback and report still run; `DEBUG=license-checker:log` → no `license-checker:log Error: broken` on stdout or stderr. Fatal or policy rejection → no callback-error debug.
  Acceptance: PLAN WP5–WP6; SPEC FR-006; preserve separate fatal and rejection lanes.

- [x] T023 Update `runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go` to call preflight after help/version.
  Depends: T017; existing parser and `earlyExit`.
  Test: `target/cmd/license-checker/main_test.go`: `--failOn MIT --onlyAllow ISC` → stdout `""`, exact T012 stderr, exit `1`, zero resolver calls; `--help --failOn MIT --onlyAllow ISC` → stdout `""`, stderr `helpText`, exit `0`, no policy diagnostic.
  Acceptance: PLAN WP6; SPEC FR-001 and US3 scenario 4.

- [ ] T024 Update `TestF008EmptyDirectoryExecutable` in `target/cmd/license-checker/fixture_f008_test.go` using a built executable and a real empty temporary directory.
  Blocked: Its existing exact stderr expectation lacks the required `Error:` heading; SPEC.md FR-006 does not state the replacement exact diagnostic, so that expectation cannot be changed under the test-preservation rule.
  Depends: T022, T023; existing JSON renderer and stdout delivery.
  Test: `--start <empty-dir> --json --failOn MIT` with `DEBUG=""`, color off → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit `0`; with `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=0` → stdout `"{}\n\n"`, stderr `"license-checker:error Error: No packages found in this path..\nFound error\nError: No packages found in this path..\n"`, exit `0`. With `DEBUG=unused\flicense-checker:error` and same remaining settings → exactly the same output. With `DEBUG_HIDE_DATE=off`, `DEBUG_COLORS=0` → stderr matches `^` + ISO UTC millisecond timestamp + ` license-checker:error Error: No packages found in this path..\nFound error\nError: No packages found in this path..\n` + `$`, stdout `"{}\n\n"`, exit `0`; timestamp is bounded by test start/end. With `DEBUG_COLORS=1` → stderr starts `"  \u001b[34;1mlicense-checker:error \u001b[0mError: No packages found in this path.. \u001b[34m+"`, followed by the debug 3.2.7 humanized nonnegative elapsed duration, `"\u001b[0m\nFound error\nError: No packages found in this path..\n"`; stdout `"{}\n\n"`, exit `0`. Match elapsed using its allowed format rather than assuming runtime duration. Use controlled env, disable nopt debug, capture streams separately.
  Acceptance: SPEC FR-006 and edge case for empty selection; `specs/record-selection/SPEC.md` empty-root callback behavior; architecture error namespace and executable boundary.

- [x] T025 Complete `TestF008ExecutableExamples` in `target/cmd/license-checker/fixture_f008_test.go`: build `./cmd/license-checker`, create the SPEC realistic fixture as actual temporary input files, and execute the built binary.
  Depends: T022–T024; existing `target/internal/report/json.go` and `target/internal/delivery/stdout.go`.
  Test: all use SPEC § Complete Examples with `/scan` replaced by the temporary absolute fixture path in both inputs and expected path field: conflict → stdout `""`, stderr exact conflict line, exit `1`; `--failOn MIT` → stdout `""`, exact deny line, `1`; `--onlyAllow MIT` → stdout `""`, exact deep rejection line, `1`; `--onlyAllow MIT,ISC` → stdout `""`, exact warning then alpha rejection lines, `1`; `--packages app@1.0.0 --failOn MIT,ISC` → exact SPEC app JSON including temporary path and two trailing LF, exact failOn warning, `0`; `--packages app@1.0.0 --onlyAllow ' ; '` → same JSON, stderr `""`, `0`; replacing allow with `ISC` → stdout `""`, exact app rejection, `1`; `--help --failOn MIT --onlyAllow ISC` → stdout `""`, stderr `helpText`, `0`. Compare complete stdout/stderr/status, no source run.
  Acceptance: PLAN WP6; SPEC complete examples and SC-002; real executable and real input files. Existing successful JSON cases have already been verified in `specs/license-policy/BUILD.md`; rerun after the debug fix.

## Implementation Strategy

- **Recommended start**: T001–T004 and T005–T008 are leaf-first policy work. Execute T005–T008 before T009; do not recreate predecessor packages.
- **Critical path**: token preparation and matching precede ordered enforcement, completion, validation, wiring and executable verification.
- **Risk areas**: JS strict equality vs array/string indexOf, JS whitespace and coercion, callback vs fatal vs intentional rejection, existing provisional rendering, and unavailable historical fixture.
- **Handoff checklist**: all P1 tasks pass; all validation and binary cases pass or unresolved items are retained; Builder starts `BUILD.md` evidence; no unacknowledged NEEDS CLARIFICATION items.
- **Per-story counts**: US1 10, US2 1, US3 4. MVP: T001–T010 plus their explicit dependencies and final integration/verification.
