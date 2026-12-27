# Build evidence — license classification

## Implementation Scope

- T001–T008: `target/internal/spdx/{tables,engine,scan,parse}.go`, accompanying tests and embedded snapshots under `data/`.
- SPEC FR-002: pinned identifier/exception lookup, scanner, and atom parser foundation; remaining expression parsing and classifier wiring are subsequent tasks.

## Build Steps

1. Reused the three existing license data snapshots as embedded SPDX data and compared their ordered JSON content with indexed dependency files.
2. Implemented the engine, ID lookup and defensive enumeration, then ported scanner and atom parser from indexed `spdx-expression-parse` 3.0.1.
3. Checked off each assigned task after its test and full suite passed. This is a partial use-case handoff; T009–T025 remain open.

## Test Evidence

- Added `tables_test.go`, `engine_test.go`, `scan_test.go`, `parse_test.go`, covering assigned vectors and a document reference.
- Compared compact ordered JSON length / rolling-31 hash (modulo 2^32) between indexed dependency and embedded snapshots: current 10158/3192642575, deprecated 458/4038514241, exceptions 1531/1710066650. Counts 708/26/66 and zero overlaps tested.
- `go test ./...` from `target/` passed after each task; `go build ./...` passed at handoff.
- Tests and implementations were written in the same edit per build instruction; no separate red-phase run was made.

## Residual Risks

- Parenthesized atoms call the parser's expression callback, which must be bound by T009–T011; no public parser entry point exists yet. Full expression and realistic classification fixture verification belongs to those later tasks.
- T009–T025, including classifier, CLI wiring, and complete fixture verification, remain unfinished. No source system was run.
- Snapshot verification used a non-cryptographic checksum and ordered length, not a byte-for-byte comparison.

## Traceability

- T001: SPEC FR-002 and architecture dependency table — embedded pinned SPDX data.
- T002–T005: architecture composition-root engine and SPEC FR-002 — case-sensitive registry lookups and ordered current IDs.
- T006–T007: SPEC FR-002 / TC-035–036 — ordered scanner with UTF-16 cursor and unanchored ID regex behavior.
- T008: SPEC TC-035–036 — reference, license, plus, WITH and parenthesis atom parsing; binary parser binding remains for T009–T011.

## T009–T016 handoff

### Implementation Scope

- Added right-associative SPDX AND/OR parsing and the public `Engine.Parse` entry point in `target/internal/spdx/parse.go`, connecting the existing parenthesis callback.
- Added `target/internal/spdx/correct.go` and tests for the 27 transformations, the complete ordered transpositions, registry-derived fallbacks, GPL upgrades and correction orchestration. The pinned en-US fallback ordering is taken from the F-007 expanded reference table; fallback values are generated from the current registry at runtime.
- Implements F-004 FR-002 strict validation and the architecture-assigned F-007 correction vectors. Classification, candidate selection and command wiring remain for T017–T025.

### Build Steps

- Read indexed `spdx-expression-parse/parse.js` and `spdx-correct/index.js` using CodeGraphContext; did not run the source.
- Implemented and checked T009 through T016 in task order, running the full Go test suite after each; tests and implementation were written together, so no separate red-phase run was observed except the T013 contradiction below.

### Test Evidence

- `parse_test.go`: AND association, AND/OR precedence, all TC-035–036 expressions, malformed input.
- `correct_test.go`: assigned correction vectors, BSD transformations, GPL upgrades, F-007 MTI/CERN/libselinux/MITNFA vectors, empty input and plus error.
- `go test ./...` passed for each task after resolution of T013; `go build ./...` passed.
- T013's specified direct `Transpose("Apache License, Version 2.0", valid-or-transform)` expected `Apache-2.0` failed. Re-read indexed `spdx-correct/index.js`: no transposition pattern appears in that input, so it returns no result; the full `Correct` pipeline does produce `Apache-2.0` by direct fallback. F-007 SPEC §“Transposition use” and its exhaustive transposition list establish the no-match outcome; the new test expectation was corrected accordingly. The T013 task text is inconsistent with that source and reference table.

### Residual Risks

- T017–T025 remain open; the realistic classifier fixture and executable-stage wiring have not yet been verified. Earlier stated lack of a public parser is resolved by T011.
- Fallback collation is the pinned en-US reference order and only covers the supplied snapshot; a custom `Tables` set uses a lexical fallback for unlisted patterns, not a general ICU collation implementation.
- Go Unicode case mapping and whitespace matching can differ from JavaScript for uncommon Unicode input; `Transform`'s bool-only interface cannot expose the empty-string TypeError directly, though `Correct` propagates it for the source-reachable `+` case.
- The complete realistic classification fixture cannot yet be compared: classifier and output stages are outside this assigned subset. No source was run.

### Traceability

- T009–T011: F-004 FR-002, TC-035–036 and `spdx-expression-parse/parse.js`.
- T012–T016: architecture §4 and F-007 correction pipeline and complete tables; indexed `spdx-correct/index.js`.

## T017–T024 handoff

### Implementation Scope

- Added `text.go` and tests for first-LF removal, UTF-16 version length, and ordered text matching. Reused the existing evidence rules and adapted JavaScript whitespace and file-line matching.
- Refactored `classifier.go` to use the shared SPDX engine and added a tagged-value classifier; kept the old string wrapper for existing callers.
- Added candidate stem, bucket and selection APIs and retained the old wrapper. Added the normal-branch `newLicenseStages` composition root and passed its classifier and candidates through `records.ProjectOptions` into declaration and evidence processing. Help/version do not call the factory.

### Build Steps

- Implemented T017–T024 in order, updating each checklist item after the suite passed. Tests and implementations were written together as directed; separate failing runs were not observed.
- Existing output/report path was retained; no source files were read and no source system was run.

### Test Evidence

- Text tests cover TC-012–TC-033 inputs, weaker negative assertions, collision and URL precedence; classifier tests cover strict SPDX examples, realistic string/null examples, first-LF and numeric TypeError. Candidate tests cover TC-002–TC-009 and the six-bucket fixture.
- Command tests cover the bound classifier/selector, six-bucket fixture, one normal-branch construction and zero on help/version.
- `go test ./...` passed after each task; `go build ./...` passed. A built executable `--help` returned status 0, stdout 0 bytes and stderr 1451 bytes. Exact help contract is covered by the existing help tests; full realistic CLI output is not specified by F-004 and remains T025's integration concern.

### Residual Risks

- T025 remains open. Complete realistic fixture output and executable-stage integration have not been independently verified as a single byte-exact CLI example.
- The compatibility `ClassifyEvidence` wrapper lazily constructs a separate shared fallback engine for legacy callers outside the wired command path. The normal command passes its invocation-bound classifier and selector to records.
- JavaScript full Unicode uppercasing has more multi-character mappings than the explicitly handled candidate examples; uncommon Unicode filename stems can differ. The existing SPDX correction Unicode caveat remains.
- The existing resolver and selector APIs do not yet accept the invocation's SPDX engine; the current task wires the implemented classifier and candidate consumers without altering those downstream stages.

### Traceability

- T017–T020: F-004 FR-001/004, algorithm rules, TC-010–TC-036 and realistic helper inputs.
- T021–T023: F-004 FR-003, TC-001–TC-009 and the ordered six-bucket fixture.
- T024: architecture Composition Root and WP10; `main.go`, `normal.go`, and record projection/evidence adapters carry the bound stage instances.

## T025 executable integration handoff

### Implementation Scope

- Added `target/cmd/license-checker/realistic_test.go`: builds the target executable, creates the existing realistic fixture in a temporary directory, tests its help exit there, and exercises the production stage bindings against the F-004 classification and filename worked examples.
- Supplied `realisticExpected` for the pre-existing `TestParsedExecutable`, using the frozen F-009 JSON worked example with the temporary scan path substituted. No source output was generated.

### Build Steps and Test Evidence

- The first `go test ./...` failed to compile because the existing `parse_test.go` referenced the absent `realisticExpected` helper. After providing the specification-based expectation, `go test ./...` passed, including the executable help and realistic stage checks. `go build ./...` passed.
- The help test asserts exit 0, empty stdout and exact `helpText` stderr. Stage tests check every listed realistic classification result, the complete six-bucket example, and the per-package candidate selections, including theta's directory candidate.
- The existing executable test also compares the realistic JSON output byte-for-byte to the F-009 worked example. No source application was run.

### Residual Risks

- The earlier Unicode and independent legacy-engine caveats remain. F-004 itself does not specify complete CLI report bytes; the separate F-009 JSON example supplies that expectation for the existing integration test.

### Traceability

- T025: F-004 worked examples, F-001 help output, PLAN WP10, and architecture acceptance baseline; F-009 complete JSON example supports the existing parsed-executable test.

## Repair tasks T020–T022 and executable T032

### Implementation Scope

- `internal/spdx/parse.go`: preserve empty-parenthesis fallthrough and expose null-token failures as a categorized `TypeError`.
- `internal/license/classifier.go`: compile the applicable case-insensitive ASCII rule literals without Go's additional Unicode case folds.
- `internal/spdx/correct.go`: trim the ECMAScript whitespace and line-terminator set rather than Go's broader Unicode whitespace set.
- `cmd/license-checker/realistic_test.go`: run the built executable on the realistic scan and check complete F-009 JSON bytes, empty stderr, successful status and the five requested record licenses; retain help and helper-boundary checks.

### Build Steps and Test Evidence

- Read indexed `spdx-expression-parse/parse.js` and `spdx-correct/index.js` through CodeGraphContext; did not run the source. Implemented the four tasks in order, updating each checklist item after its suite passed.
- Added parser fallthrough and typed-error tests, case-folding regressions and trim whitespace vectors. Extended the real-executable test with the fixture, exact command arguments and `FORCE_COLOR=0`.
- Ran `go test ./...` from `target/` once after each task: all four runs passed. The executable test builds and runs the target for both help and the full JSON scan. Final `go build ./...` passed.
- Tests and changes were written in the same edit per the build instructions; no separate red-phase run was observed.

### Residual Risks

- Existing caveats on Unicode case conversion outside these assigned rule literals, custom fallback collation and legacy callers remain. Historical task numbers in previous handoff notes refer to the earlier checklist revision.

### Traceability

- T020: F-004 FR-002 and indexed parser fallthrough; T021: F-004 FR-001 and JavaScript regex semantics; T022: correction whitespace behavior; T032: F-004 worked examples, F-001 help and the F-009 complete JSON example.

## Reopened T019 and T030

### Implementation Scope

- Updated the classifier's pattern compilation for the CC0 rule's JavaScript non-Unicode dots: line terminators are excluded, and the dot followed by whitespace cannot consume a supplementary character as a single UTF-16 code unit. The terminal dot permits a supplementary character because matching its first surrogate already satisfies the unanchored expression.
- Added a direct `runNormalWithStages` test using an installed child package, a counting factory and actual LICENSE text, asserting JSON `MIT*`, status 0 and empty stderr.

### Build Steps and Test Evidence

- Added the T019 CR, emoji and original TC-030 cases, plus line-separator, BMP wildcard and terminal-emoji checks, alongside the matcher change. `go test ./...` passed.
- Added the T030 direct normal-branch test; `go test ./...` passed again. The suite also builds and runs the target executable on the realistic fixture. `go build ./...` passed.
- Tests and implementation for T019 were written in the same edit; no separate red-phase run was observed. No source was run.

### Residual Risks

- The dot conversion is tailored to the current classifier patterns: the nonterminal CC0 dot is followed by whitespace and the other CC0 dot is terminal. It is not a general-purpose UTF-16 regex engine.
- Earlier caveats concerning Unicode conversion outside these rules, fallback collation and legacy callers remain.

### Traceability

- T019: F-004 FR-001 and SPEC algorithm rule 12, including ordered Public Domain fallback.
- T030: architecture composition root and PLAN WP10, direct normal-branch evidence binding.
