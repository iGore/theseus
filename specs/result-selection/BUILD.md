# Build: result selection (F-005)

## Implementation Scope

- Gate repair T009/T031: exclusion matching now excludes literal `[`, `]` and `^` from ordinary tokens while preserving escaped commas; the executable test covers all four literal-class inputs.
- Gate retry T008/T020/T025/T026/T028/T030: restored single-character-class exclusion matching, verified both result-pair identities, made selection-test error reporting nil-safe, and checked all four executable fatal cases.
- T001–T008: UTF-16 ordering and contextual indexOf, record normalization and unknown filtering, pinned SPDX ranges and snapshot checks, exclusion tokenization and BSD expansion.
- T009–T016: indexed SPDX family comparison and satisfaction, exclusion compilation and license filtering, and package whitelist/blacklist restriction.
- `target/internal/jsvalue`, `target/internal/selection`, `target/internal/spdx`: implementations and accompanying tests; `ranges.json` preserves the indexed `spdx-ranges` 2.1.1 data and rank grouping.
- T017–T024: private deletion, pending-error boundary, ordered selector, fixture validation, delivery, pinned dependency vectors, and real CLI wiring. `cmd/license-checker/main.go` now calls the real selector and no-policy delivery; `cli.Result.Pending` exposes the delivered error.
- T025: process-level tests build the real executable and exercise all three specified fatal paths on temporary realistic fixtures.

## Build Steps

- Implemented tasks in numeric order and updated the execution checklist after passing tests.
- Read `spdx-compare` 1.0.0 and `spdx-satisfies` 4.0.1 source and package metadata via CodeGraphContext and ported their comparison and recursive satisfaction rules.
- Retrieved the indexed `spdx-ranges/index.json` and deprecated exception table through CodeGraphContext; copied the matching normative range block from ANALYSIS and verified its checksum. Reused existing embedded parser data and correction tables.

## Test Evidence

- T009/T031: added unit tests for the four no-match inputs and token separation, plus four actual-executable fixture subtests asserting empty stdout, exact null-map stderr and exit 1. `go test ./...` passed after each task; `go test -race ./...` and `go build ./...` passed after T031.
- Corrected retry: `go test ./...`, `go test -race ./...`, `go build ./...`, the independently requested T020/T028 tests, and `TestExecutableF005` (all four process scenarios) passed. T025/T026 verify that simulated `boom` errors are returned before accessing nil records.
- Test expectation corrections: the obsolete `M`/`MIT` pair-token expectations and `BSD → BS` assertion were replaced under T008 and SPEC Algorithm Fidelity rule 1; the `--exclude M` process expectation was corrected to the null-type error under T030, consistent with the verifier correction that `M` is a match.

- Earlier gate repair (superseded by the corrected regex): the then-new `TestSplitExclusionsPairs`, `TestResultPairIdentity`, `TestResultSelectionPairAndHelp`, and `TestExecutableF005/single_character_exclusion` pass individually. `go build ./...` passes. Repeated `go test ./...` fails: the existing multi-token exclusion expectation differs, `TestRealisticSelection` panics after a fatal result, and the BSD malformed-license subprocess returns the null-type diagnostic instead of the expected numeric-license diagnostic.
- Earlier retry (superseded by the corrected regex): reread the complete indexed `spdx-correct/index.js` 3.2.0 through CodeGraphContext. Its validation, transforms, transpositions and last-resort rules do not supply a BSD expansion for `BS`. Added `TestTwoCharacterTokensBeforeCorrection`: `SplitExclusions("BSD")` yields `["BS"]` and compilation yields valid expression `(  )`, invalid `["BS"]`. That test, both result-pair tests and the `--exclude M` subprocess case pass; another `go test ./...` still fails the pre-existing BSD and multi-token expectations. No source was run and no existing expected value was changed.
- Added unit tests for T001–T008, including UTF-16 surrogate ordering, array membership, normalization and ANSI color, ordering, snapshot checksums and data membership, and exclusion examples.
- Ran `go test ./...` from `target/` after each task: all packages passed. Ran `go build ./...` from `target/` after T008: passed.
- T009–T016 added comparison, recursive satisfaction, exclusion, filter and package restriction tests. `go test ./...` passed after each task; `go build ./...` passed after T016.
- T017–T024: `go test ./...` passed after each task; `go test -race ./...`, `go build ./cmd/license-checker`, and final `go build ./...` passed. `TestRealisticSelection` compared the complete twelve ordered records and SPEC fields byte-for-byte, and tested the exclusion vectors. `TestRunF005` exercised the real resolver, assembler, selection and delivery, while `TestF005ExecutableMalformedExclusion` built and ran the target executable on the realistic fixture and checked its complete fatal streams/status.
- T025: `TestExecutableF005` verified empty stdout, exact stderr and exit 1 for the malformed license, comma-only exclusion and invalid SPDX exclusion. `go test ./...` and `go build ./...` passed from `target/`.
- No source system was installed or run.

## Residual Risks

- The earlier reported two-character-regex conflict was based on an incorrect interpretation; the verifier corrected it to a single negated character class. The previously red full suite is now green.
- JSON report assertions TC-001–003 await F-007 report rendering.
- `diag.Loggers.Error` passes the specified enabled/disabled no-color test, but its colored debug formatting is not yet a full `debug` port.
- Resolver errors are still treated as F-004 fatal errors by the composition root; preserving a nonfatal resolver error alongside a usable root is unverified because the existing resolver exposes only its root/error pair and returns nil root on its error paths.
- Complete exclusion-regex edge-case parity beyond the specified examples remains unproven.
- Existing F-004 resolver scheduling and NODE_DEBUG trace risks remain unchanged.

## Traceability

- T009: SPEC Algorithm Fidelity rule 1, FR-003/008; T031: WP14 and SC-004 real-process regressions. Existing BSD, escaped-comma and realistic selection examples remain green.
- Gate retry: T008 → SPEC Algorithm Fidelity rule 1 and FR-003/008; T020 → WP12/FR-006; T025–T026 → WP12 test-safety; T028 → WP14 typed command seam; T030 → WP14/SC-004. Under T030, `--exclude M` produces the null-type diagnostic.
- T001–T002: SPEC FR-001/002/008; architecture shared JS value semantics.
- T003–T004: SPEC FR-001/002/006; WP08 sentinel precedence and unknown membership.
- T005–T006: SPEC FR-009; WP01 pinned data and integrity checks.
- T007–T008: SPEC FR-003/008; WP03 exclusion tokenization and BSD expansion.
- T009–T012: SPEC FR-004/010; WP04 and WP07 indexed range comparison and satisfaction, including suffix defects.
- T013–T015: SPEC FR-003/008; WP09/10 exclusion compilation, UNKNOWN retention and fatal propagation.
- T016: SPEC FR-005; WP11 exact whitelist and independently rebuilt blacklist.

- T017–T019: SPEC FR-001–006, WP08/11/12; selector ordering, normalization, filtering, pending errors and restriction composition.
- T020–T022: SPEC SC-002–004 and FR-006/008; real assembled fixture, delivery identity and fatal/empty selection paths.
- T023: SPEC FR-004/009/010 and WP01/04/07; pinned parser datasets, rank families and satisfaction vectors.
- T024: SPEC FR-001–008 and WP14; real executable wiring and exposed delivered boundary.
- T025: SPEC SC-004 and WP14; real-process fatal diagnostics and exit status.
