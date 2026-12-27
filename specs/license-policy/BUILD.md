# Build: License Policy (F-008)

## Implementation Scope

- Implemented T001–T008 in `target/internal/policy`: token splitting, exact deny matching, allow indexOf matching, policy preparation, diagnostics, license field lookup and ordered allow rejection.
- Covers SPEC FR-003–005 primitives and preparation precedence.
- Implemented T009–T015 ordered enforcement, completion, diagnostics and preflight, and T016 realistic-fixture stage tests. Preflight writes the conflict diagnostic itself and returns the rejection; command wiring must not print it twice.
- The command wires preflight after help/version, preparation after scan logging and custom loading but before stage construction and resolution, and enforcement between selection and completion in `cmd/license-checker`.
- T020–T022 independently enable `license-checker:error`, write callback debug to stderr, and wire it before callback error presentation; T024–T025 verify both empty-directory and realistic executable scenarios.

## Build Steps

- Added each task's tests before its implementation, checked the initial test failure, implemented the task, ran the full Go suite and checked off the task before proceeding.
- Kept synthetic historical test inputs distinct from the unavailable historical installed graph.

## Test Evidence

- Added `tokens_test.go`, `match_test.go`, `diagnostic_test.go`, `prepare_test.go`, `record_test.go` and `allow_test.go`.
- Ran `go test ./...` from `target/` after each of T001–T008: all passed.
- Ran `go build ./...` from `target/` after T008: passed.
- Added enforcement, completion, preflight and realistic fixture tests; ran `go test ./...` after each of T009–T016 and `go build ./...` after T016: passed. T011 and T016 exercise already implemented behavior, so their initial tests passed without an implementation change.
- Added `TestF008PolicyWiring` and `TestF008ExecutableExamples`. The wiring test initially failed before implementation; after wiring, `go test ./...` passed. The executable test builds the command and verifies all eight SPEC cases byte-for-byte, including both successful JSON examples; `go test ./...` and final `go build ./...` passed.
- Added independent namespace, callback error routing and empty-directory binary tests. T020–T022 tests failed before their implementation changes; `go test ./...` passed after each of T020, T021, T022 and T024. The T024 test passed immediately with the corrected wiring. T025 reused the existing executable test and passed after the debug fix.
- Ran `go test ./cmd/license-checker -run 'TestF008(ExecutableExamples|EmptyDirectoryExecutable)$' -count=1`: passed without cached results; final `go build ./...`: passed.

## Residual Risks

- Reopened T021, T022 and T024 remain blocked: their new `Error:`-headed diagnostics conflict with existing tests' exact unheaded expectations. SPEC.md FR-006 requires the debug sink but does not state the new exact value; the builder rule permits changing existing expectations only when SPEC.md states that value. Frozen artifacts were not edited.
- Reattempt: the error heading remains blocked by the same test-preservation rule, despite the request to change existing expectations. The independent portions of T021 now support explicitly configured color, first/subsequent elapsed display, multiline color prefixes, and `DEBUG_HIDE_DATE=off`; tests cover the requested date and first-call color prefix/suffix without asserting the still-unfixed heading. Full debug parity, including automatic stderr TTY color selection and extended palettes, remains unverified.
- T025's executable examples passed after the T020 whitespace fix, but must be rerun after the outstanding debug formatting changes.
- T016 verifies the fatal selection result at the scan boundary. T022 tests fatal resolver and policy rejection paths suppress callback debug and delivery; a dedicated injected-spy assertion for fatal selection remains absent.
- Historical TC-001–TC-009 installed graph is unavailable; the T008 COMPLETE-list case uses explicit synthetic records.
- Policy `TypeError` retains operation and message and is mapped to the specified TypeError diagnostic at the command boundary.

## Traceability

- T001/T004: SPEC FR-003 and algorithm steps 4–5; architecture policy preparation.
- T002/T003: SPEC FR-004 and output contract; T005/T006/T008: FR-005 and output contract.
- T007: SPEC FR-004–006 preserves the selected record's existing license value.
- T009–T011: FR-004–006 ordered rejection, unchanged success and callback/debug ordering.
- T012–T015: FR-001–002 exact conflict and comma warning; architecture preflight boundary.
- T016: SPEC complete examples exercised against the real-file F-007 selection fixture at the individual stage boundaries.
- T017–T023: architecture F-008 composition order and SPEC FR-006 callback-error namespace and stream.
- T024–T025: SPEC empty-selection continuation and complete executable examples, including exact stdout, stderr and status.
- Reopened T020: debug's `/[\s,]+/` split, including form feed and ECMAScript whitespace, per `ANALYSIS.md` debug 3.2.7 contract; targeted pre-fix test failed and `go test ./...` passed after implementation.
- Reopened T025: `go test ./cmd/license-checker -run 'TestF008(ExecutableExamples|EmptyDirectoryExecutable)$' -count=1` and `go build ./...` passed against the current implementation.
- Reattempt: `TestNamespaceErrorDateAndColor` first failed to compile before implementation; date/color, multiline and elapsed tests were added. `go test ./...`, uncached real-binary debug-format and existing executable tests, and `go build ./...` passed. The added binary test checks date bounds, form-feed selection and color prefix/suffix independently of the still-unfixed heading. No existing expected values were changed.
- Consulted indexed `debug/src/{node,common,index}.js` and `ms/index.js` through CodeGraphContext; no source system was run.
