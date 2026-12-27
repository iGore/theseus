# Build: record selection (F-007)

## Implementation Scope
- `target/internal/selection`: normalization, unknown predicates, sorted preselection and exclusion tokenization (SPEC FR-001–003, FR-006, FR-008).
- `target/internal/spdx`: pinned range tiers and exception equality prerequisites (FR-004); remaining SPDX satisfaction and selection orchestration are separate tasks.

## Build Steps
- Implemented T001 through T008 in task order using existing JS values, records, ANSI styler and SPDX errors.
- Read indexed `spdx-ranges/index.json`, `spdx-compare/index.js` and `spdx-satisfies/index.js` with CodeGraphContext. The range table is represented as Go tiers; range-family membership must also be retained by later comparison work, since a tier number alone is insufficient.

## Test Evidence
- Added unit cases beside each changed primitive; `go test ./...` passed after each task. Final `go test ./...` and `go build ./...` passed in `target/`.
- Existing tests remain green; no source execution or source-generated goldens.

## Residual Risks
- The T013 correction regression tests inherited from F-004 do not independently verify every pinned fallback ordering row.
- T002 integer-like property enumeration is implemented but lacks its explicit regression test; T005 lacks the complete both-flags case and realistic fixture. T006 lacks exhaustive backslash examples. These are coverage gaps, not claims of verified parity.
- Existing provisional report and delivery implementation remains limited to previously implemented formats and sinks; wider F-009/F-010 behavior is outside this use case. Resolver callback errors are carried from `GraphCompletionFS`; the existing OS coordinator has no non-nil callback-error producer, and its malformed-root result remains subject to the frozen F-005 qualification.
- F-006 labels its extraction fixture as post-selection; SPEC F-007 explicitly preserves gamma Apache-2.0 and mono null until selection.

## Traceability
- T001–T005: `normalize.go`, `select.go`, `unknown.go`, `sort.go`, respective tests; SPEC algorithm step 2 and architecture selection boundary.
- T006: `exclude.go` and tests; SPEC algorithm step 1.
- T007–T008: `spdx/ranges.go`, `compare.go` and tests; architecture dependency mapping for `spdx-ranges` and `spdx-compare`, with exception comparison in indexed `spdx-satisfies`.


### T007 and T009–T015 update
- Embedded the complete indexed `spdx-ranges` 2.1.1 table as `target/internal/spdx/ranges.json`, preserving each row and tier. A canonical JSON FNV-1a comparison against CodeGraphContext returned the same length (1979) and hash (2789279409); tests visit every member and tier. The data file is reformatted, not a byte-identical copy.
- Added `CompareLicense`, recursive AST satisfaction and parser-backed `Satisfies` with indexed suffix quirk, plus BSD transformation, two-pass exclusion classification and member/table filtering. Added `[]any` JS array conversion required by actual F-006 record values.
- Tests exercise range membership, overlap, malformed constraints, BSD classification, exact invalid matching, undefined array members and UNKNOWN retention. `go test ./...` passed after each task; `go build ./...` passed at the end. No source was run.
- Traceability: T007/T009–T011 implement SPEC FR-004 and indexed `spdx-ranges`, `spdx-compare`, `spdx-satisfies`; T012–T015 implement SPEC algorithm steps 3–4. T016–T020 are implemented below.


### T016–T020: selection and executable wiring
- `internal/selection/packages.go`, `selector.go`: package whitelist, blacklist override and private filtering; tokenization, sorting, normalization, classification and filters execute in SPEC order. Added options for all selection flags and injected the real shared SPDX engine and ANSI capability.
- `cmd/license-checker/main.go` and `normal.go`: the normal scan now selects extracted records through `selectRecords`, passes the invocation's engine and capability, carries the selection callback error, and stops on fatal selection errors. The runnable `cmd/license-checker` executable is used by tests.
- `selector_test.go` and `fixture_test.go`: F-006 real graph/extractor fixture produces all 13 full ordered F-007 records, plus onlyunknown, license exclusions and package/private override cases. Synthetic tests cover scoped IDs, mixed UNKNOWN arrays, error ordering, and pre/post-filter emptiness.
- `cmd/license-checker/main_test.go` and `fixture_f007_test.go`: actual built binary and temporary on-disk fixture exercised empty input, pre/post-filter empty outputs, null-map and null-type errors, and undefined-member indexOf failure, including exact stdout, stderr and status.
- `go test ./...` passed after each task and after final changes; `go build ./...` passed in `target/`. No source system was executed.
- Traceability: T016–T017 implement SPEC FR-003–008 and algorithm steps 1–5; T018 verifies the complete output contract; T019–T020 implement the architecture composition-root wiring and controlled CLI error scenarios.


### Verifier repairs T020–T024
- T020: `npmgraph.Result.CallbackErr` and optional `GraphCompletionFS` preserve independently supplied graph callback errors; a fatal completion discards the result. Existing OS graph behavior and malformed-root classification are unchanged.
- T021: replaced 51 unkeyed `records.Field` test literals with keyed literals, preserving values and order.
- T022: correction's specified invalid-empty-argument fatal error is mapped to the `Error:` diagnostic and status 1, without a callback heading.
- T023: the command passes `result.CallbackErr` into selection; tests inject a resolver completion with a real extracted record, verify callback preservation, empty-prefilter replacement, and fatal separation.
- T024: executable fixture test now also asserts the complete whitespace-token correction error, in addition to the prior empty, exclusion and undefined-member examples.
- Evidence: `go test ./...` passed after each task. Final `go test ./...`, `go vet ./...`, and `go build ./...` all passed from `target/`. No source execution.
- Traceability: SPEC FR-006/008 and algorithm step 6; architecture three error lanes and command composition root.

### Reopened T006 and T030: exclusion whitespace
- Replaced Go's `strings.TrimSpace` at the exclusion-token boundary with the ECMAScript whitespace and line-terminator set. U+FEFF is trimmed; U+0085 is retained. The regex-match and escaped-comma replacement order remains unchanged.
- Added token tests for the complete ECMAScript whitespace set, U+0085 at token edges, repeated commas, and backslashes. Before the fix, the new test failed on U+FEFF and U+0085; after it, `go test ./...` passed.
- Extended `TestF007ExecutableExamples` with real empty-directory runs carrying U+FEFF and U+0085 in argv, asserting complete stdout, stderr, and exit status. Final `go test ./...`, `go vet ./...`, and `go build ./...` passed from `target/`.
- Traceability: T006 implements SPEC FR-008 and algorithm step 1; T030 verifies selection error ordering at the executable boundary. No source system was executed.
