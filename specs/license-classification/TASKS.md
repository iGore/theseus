# Implementation Tasks: License classification and filename candidates

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full, including architecture-assigned SPDX correction.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 32 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 14 |
| Story phases | 14 |
| Validation | 2 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 3 |
| MVP scope (P1 stories) | 10 |

## Task Format Rules

Each numbered checklist item is test-first and includes its implementation signature, test file, dependencies, concrete input/output and acceptance reference. Existing code is a migration input, not a second implementation to recreate.

## Phase 1 — Setup

No shared setup is assigned to F-004.

## Phase 2 — Foundation

- [x] T001 Port `PinnedTables() Tables` in `target/internal/spdx/tables.go` from indexed spdx-license-ids 3.0.24 and spdx-exceptions 2.5.0, reusing and verifying the existing `target/internal/license/data/` snapshots rather than fetching data.
  Depends: none
  Test: `target/internal/spdx/tables_test.go`: counts current/deprecated/exceptions → 708/26/66; pairwise overlap → 0; `MIT` current, `Bison-exception-2.2` exception → true.
  Acceptance: PLAN WP1; SPEC FR-002.

- [x] T002 Implement `New(t Tables) *Engine` in `target/internal/spdx/engine.go`, the only shared engine constructor.
  Depends: T001
  Test: `target/internal/spdx/engine_test.go`: `New(PinnedTables())` → non-nil engine holding all 708 current IDs.
  Acceptance: PLAN WP1; ARCHITECTURE §Composition Root.

- [x] T003 Implement `(e *Engine) IsLicenseID(id string) bool` in `target/internal/spdx/engine.go`.
  Depends: T002
  Test: `target/internal/spdx/engine_test.go`: `MIT` → true; `mit`, `BSD`, `UNKNOWN` → false; TC-035 `LGPL-2.0` → true.
  Acceptance: PLAN WP1; SPEC FR-002.

- [x] T004 Implement `(e *Engine) IsException(id string) bool` in `target/internal/spdx/engine.go`.
  Depends: T002
  Test: `target/internal/spdx/engine_test.go`: `Bison-exception-2.2` → true; `MIT` → false.
  Acceptance: PLAN WP1; SPEC FR-002.

- [x] T005 Implement `(e *Engine) LicenseIDs() []string` in `target/internal/spdx/engine.go`, preserving the indexed current-ID enumeration for correction.
  Depends: T002
  Test: `target/internal/spdx/engine_test.go`: `len(e.LicenseIDs())` → 708; returned slice mutation leaves a subsequent enumeration unchanged.
  Acceptance: PLAN WP1, WP4.

- [x] T006 Port the ordered token reader `nextToken(input string, cursor int, e *Engine) (Token, int, error)` in `target/internal/spdx/scan.go` from spdx-expression-parse 3.0.1, including its unanchored regex cursor and UTF-16 quirks.
  Depends: T003, T004
  Test: `target/internal/spdx/scan_test.go`: `nextToken("MIT",0,e)` → license token `MIT`, cursor 3; `nextToken("OR",0,e)` → operator `OR`, cursor 2.
  Acceptance: PLAN WP2; ANALYSIS §SPDX transformations.

- [x] T007 Port `(e *Engine) Scan(input string) ([]Token, error)` in `target/internal/spdx/scan.go` from spdx-expression-parse 3.0.1.
  Depends: T006
  Test: `target/internal/spdx/scan_test.go`: `MIT OR ISC` → license MIT, OR, license ISC; `MIT +` → error; `mit` → error.
  Acceptance: PLAN WP2; SPEC TC-035–TC-036.

- [x] T008 Port `parseAtom(p *parser) (*Expression, error)` in `target/internal/spdx/parse.go` from spdx-expression-parse 3.0.1, including references, parentheses, plus and WITH.
  Depends: T007
  Test: `target/internal/spdx/parse_test.go`: tokens for `MIT` → license AST `MIT`; tokens for `GPL-2.0+ WITH Bison-exception-2.2` → GPL-2.0, plus true, exception Bison-exception-2.2.
  Acceptance: PLAN WP3; SPEC TC-035–TC-036.

- [x] T009 Port `parseAnd(p *parser) (*Expression, error)` in `target/internal/spdx/parse.go` from spdx-expression-parse 3.0.1.
  Depends: T008
  Test: `target/internal/spdx/parse_test.go`: `MIT AND ISC AND Apache-2.0` → `AND(MIT,AND(ISC,Apache-2.0))`.
  Acceptance: PLAN WP3; ANALYSIS §SPDX transformations.

- [x] T010 Port `parseOr(p *parser) (*Expression, error)` in `target/internal/spdx/parse.go` from spdx-expression-parse 3.0.1.
  Depends: T009
  Test: `target/internal/spdx/parse_test.go`: `MIT OR ISC AND Apache-2.0` → `OR(MIT,AND(ISC,Apache-2.0))`.
  Acceptance: PLAN WP3; ANALYSIS §SPDX transformations.

- [x] T011 Port `(e *Engine) Parse(input string) (*Expression, error)` in `target/internal/spdx/parse.go` from spdx-expression-parse 3.0.1, retaining parser error categories rather than correcting.
  Depends: T007, T010
  Test: `target/internal/spdx/parse_test.go`: TC-035 `MIT`, `LGPL-2.0`, `Apache-2.0`, `BSD-2-Clause` → success; TC-036 `(GPL-2.0+ WITH Bison-exception-2.2)`, `LGPL-2.0 OR (ISC AND BSD-3-Clause+)`, `Apache-2.0 OR ISC OR MIT` → success; `mit` and empty → error.
  Acceptance: PLAN WP3; SPEC FR-002.

- [x] T012 Port `Transform(input string, valid func(string) bool) (string, bool)` in `target/internal/spdx/correct.go` from spdx-correct 3.2.0, including all 27 ordered transformations.
  Depends: T011
  Test: `target/internal/spdx/correct_test.go`: `Transform("mit", e-valid)` → `MIT`, true; `Transform("unrecognized terms", e-valid)` → `""`, false.
  Acceptance: PLAN WP4; ANALYSIS §Complete spdx-correct ordered tables.

- [x] T013 Port `Transpose(input string, accept func(string) (string, bool)) (string, bool)` in `target/internal/spdx/correct.go` from spdx-correct 3.2.0, preserving complete ordered first-occurrence replacements.
  Depends: T012
  Test: `target/internal/spdx/correct_test.go`: `Transpose("Apache License, Version 2.0", valid-or-transform)` → `""`, false; the complete `Correct` call in T016 obtains `Apache-2.0` through fallback.
  Acceptance: PLAN WP4; ANALYSIS §Complete spdx-correct ordered tables.

- [x] T014 Port `(e *Engine) Fallback(input string) (string, bool)` in `target/internal/spdx/correct.go` from spdx-correct 3.2.0, including sorted registry-derived sole-version entries.
  Depends: T005
  Test: `target/internal/spdx/correct_test.go`: `UNLICENSED` → `Unlicense`, true; `Public Domain` → `""`, false.
  Acceptance: PLAN WP4; ANALYSIS §SPDX transformations.

## Phase 3 — Story: Classify license text (Priority: P1)

- [x] T015 [US1] Port `Upgrade(input string, enabled bool) string` in `target/internal/spdx/correct.go` from spdx-correct 3.2.0.
  Depends: none
  Test: `target/internal/spdx/correct_test.go`: `("GPL-2.0",true)` → `GPL-2.0-only`; `("GPL-3.0+",true)` → `GPL-3.0-or-later`; `("GPL-2.0",false)` → `GPL-2.0`.
  Acceptance: PLAN WP4; ANALYSIS §SPDX transformations.

- [x] T016 [US1] Port `(e *Engine) Correct(input string, upgrade bool) (string, bool, error)` in `target/internal/spdx/correct.go` from spdx-correct 3.2.0, respecting parse, plus removal, transformation, transposition and fallback order.
  Depends: T011, T012, T013, T014, T015
  Test: `target/internal/spdx/correct_test.go`: `mit` → `MIT`, true, nil; `Apache License, Version 2.0` → `Apache-2.0`, true, nil; `UNLICENSED` → `Unlicense`, true, nil; `Public Domain` → `""`, false, nil; empty input → `Invalid argument. Expected non-empty string.` error.
  Acceptance: PLAN WP5; ARCHITECTURE §4.

- [x] T017 [US1] Implement `RemoveFirstLF(s string) string` in `target/internal/license/text.go`.
  Depends: none
  Test: `target/internal/license/text_test.go`: `MI\nT` → `MIT`; `MI\n\nT` → `MI\nT`; `MIT` → `MIT`.
  Acceptance: PLAN WP8; SPEC worked first-LF examples.

- [x] T018 [US1] Implement `FormatVersion(prefix, version string) string` in `target/internal/license/text.go` using JS string-length semantics and no trimming.
  Depends: none
  Test: `target/internal/license/text_test.go`: `("GPL-","1")` → `GPL-1.0*`; `("LGPL-","2.1")` → `LGPL-2.1*`; `("GPL-","1 ")` → `GPL-1 *`.
  Acceptance: PLAN WP8; SPEC TC-015 and TC-017.

- [x] T019 [US1] Implement `MatchTextRule(text string) (string, bool)` in `target/internal/license/text.go`, adapting the existing `evidenceRules` and GPL/LGPL, URL and file matching instead of duplicating them; preserve the full ordered JS regex semantics, CC0 and URL precedence, including non-Unicode JavaScript dot matching one UTF-16 code unit and excluding line terminators.
  Depends: T018
  Test: `target/internal/license/text_test.go`: TC-012–TC-033 retain every exact input/assertion in SPEC including the five `≠` assertions; `The ISC License MIT` → `ISC*`; `SEE LICENSE IN file http://example.com/a` → `Custom: http://example.com/a`; `SEE LICENSE IN file` → `Custom: file`. For the complete TC-030 input, replace only the period in `allowed by law.` by `\r` → `Public Domain`, true; replace that period by `😀` (two UTF-16 code units) → `Public Domain`, true; unmodified TC-030 → `CC0-1.0*`, true.
  Acceptance: PLAN WP8; SPEC algorithm rules 2–16.

- [x] T020 [US1] Repair `parseAtom(p *parser) (*Expression, error)` in `target/internal/spdx/parse.go` to port spdx-expression-parse 3.0.1's fallthrough after an empty parenthesized expression.
  Depends: T008, T011
  Test: `target/internal/spdx/parse_test.go`: `Parse("()MIT")` → AST license `MIT`, nil error; `Parse("(  )")` → TypeError category; `Parse("(MIT)")` → AST license `MIT`, nil error.
  Acceptance: PLAN WP3; SPEC FR-002; indexed spdx-expression-parse 3.0.1 parse.js.

- [x] T021 [US1] Repair `MatchTextRule(text string) (string, bool)` in `target/internal/license/text.go` and its rule declarations in `target/internal/license/classifier.go` to use JavaScript non-Unicode `/i` case folding rather than Go Unicode folding.
  Depends: T019
  Test: `target/internal/license/text_test.go`: `SEE LICENſE IN file` → `""`, false; `SEE LICENSE IN file` → `Custom: file`, true; `GNU GENERAL PUBLIC LICENſE Version 1,` → `""`, false.
  Acceptance: PLAN WP8; SPEC algorithm fidelity and FR-001.

- [x] T022 [US1] Repair `jsTrim(s string) string` in `target/internal/spdx/correct.go` to port spdx-correct 3.2.0 JavaScript trim whitespace exactly.
  Depends: T012
  Test: `target/internal/spdx/correct_test.go`: `jsTrim("\u0085MIT\u0085")` → `"\u0085MIT\u0085"`; `jsTrim("\ufeff MIT \u00a0")` → `"MIT"`; `jsTrim("\u0085")` → `"\u0085"`.
  Acceptance: PLAN WP4–WP5; ANALYSIS §SPDX transformations.

- [x] T023 [US1] Implement `NewClassifier(engine *spdx.Engine) *Classifier` in `target/internal/license/classifier.go`.
  Depends: T002
  Test: `target/internal/license/classifier_test.go`: `NewClassifier(engine)` → non-nil classifier retaining the supplied engine.
  Acceptance: PLAN WP9; SPEC FR-001.

- [x] T024 [US1] Implement `(c *Classifier) Classify(v jsvalue.Value) (jsvalue.Value, error)` in `target/internal/license/classifier.go`, refactoring existing `ClassifyEvidence` and preserving its existing callers until migrated; strict parse precedes text guesses, truthy non-string gives categorized TypeError.
  Depends: T011, T017, T019, T020, T021, T023; existing `target/internal/jsvalue/value.go`
  Test: `target/internal/license/classifier_test.go`: TC-010–TC-036 exact source inputs/assertions; `MIT OR ISC` → same string; `MI\nT` → `MIT*`; `MI\n\nT` → null; 42 → TypeError; undefined → `Undefined`; realistic SPEC fixture classification inputs → their listed values.
  Acceptance: PLAN WP9; SPEC FR-001, FR-004, SC-001–003.

## Phase 4 — Story: Select candidate names (Priority: P2)

- [x] T025 [US2] Implement `CandidateStem(name string) string` in `target/internal/license/candidates.go`, replacing existing inline path logic with Node Unix basename/extname semantics.
  Depends: none
  Test: `target/internal/license/candidates_test.go`: `LICENCE.txt` → `LICENCE`; `dir/README.md` → `README`; `.gitignore` → `.gitignore`; `LICENSE.tar.gz` → `LICENSE.tar`.
  Acceptance: PLAN WP6; SPEC FR-003.

- [x] T026 [US2] Implement `CandidateBucket(stem string) int` in `target/internal/license/candidates.go`, preserving JS uppercase and ASCII word semantics; use -1 for no bucket.
  Depends: T025
  Test: `target/internal/license/candidates_test.go`: `LICENSE` → 0; `license-mit` → 1; `LICENCE` → 2; `LICENCE-APACHE` → 3; `COPYING` → 4; `README` → 5; `LICENSE-A.B` → -1.
  Acceptance: PLAN WP6; SPEC six ordered patterns.

- [x] T027 [US2] Implement `NewCandidates() *Candidates` in `target/internal/license/candidates.go`.
  Depends: none
  Test: `target/internal/license/candidates_test.go`: `NewCandidates()` → non-nil selector.
  Acceptance: PLAN WP7; SPEC FR-003.

- [x] T028 [US2] Implement `(c *Candidates) Select(names []string) []string` in `target/internal/license/candidates.go`, adapting existing `CandidateNames` without filesystem access and preserving existing callers until migrated.
  Depends: T025, T026, T027
  Test: `target/internal/license/candidates_test.go`: TC-001–TC-009 exact inputs → asserted outputs; `["COPYING","LICENCE.txt","LICENSE-MIT","LICENSE","README.md","license-other.txt","LICENCE-APACHE","unrelated"]` → `["LICENSE","LICENSE-MIT","LICENCE.txt","LICENCE-APACHE","COPYING","README.md"]`; theta `["LICENSE","COPYING","package.json"]` → `["LICENSE","COPYING"]`.
  Acceptance: PLAN WP7; SPEC FR-003 and SC-001–003.

## Phase 5 — Validation

- [x] T029 Verify `newLicenseStages() licenseStages` in `target/cmd/license-checker/main.go` creates one shared engine and the concrete classifier and selector.
  Depends: T016, T022, T023, T024, T027, T028
  Test: `target/cmd/license-checker/main_test.go`: bound classifier `MIT OR ISC` → `MIT OR ISC`, `The ISC License MIT` → `ISC*`; bound selector `["COPYING","LICENSE"]` → `["LICENSE","COPYING"]`.
  Acceptance: PLAN WP10; ARCHITECTURE §Composition Root.

- [x] T030 Verify `runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/normal.go` binds the supplied classifier and selector after initialization and before the existing resolver, without disconnecting downstream behavior.
  Depends: T029; existing `target/internal/records/`
  Test: `target/cmd/license-checker/normal_test.go`: add a test invoking `runNormalWithStages` directly with a temporary installed-package fixture, a counting factory and a LICENSE containing `Permission is hereby granted, free of charge, to any` → factory count 1, status 0, emitted JSON record `licenses` value `MIT*`, stderr empty.
  Acceptance: PLAN WP10; ARCHITECTURE §Composition Root.

## Phase 6 — Polish & Cross-Cutting

- [x] T031 Verify `runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go` passes the stage factory into the normal scan and does not construct stages for early exits.
  Depends: T029, T030
  Test: `target/cmd/license-checker/main_test.go`: `--help` → factory count 0, stdout empty, stderr `helpText`, exit 0; `--version` → factory count 0, stdout empty, stderr `25.0.1\n`, exit 1; normal scan → factory count 1.
  Acceptance: PLAN WP10; ARCHITECTURE §Composition Root.

- [x] T032 Add executable integration test `TestLicenseExecutable(t *testing.T)` in `target/cmd/license-checker/realistic_test.go`, building `./cmd/license-checker` to a temporary path and creating real input files; use no probe flag.
  Depends: T020, T021, T022, T024, T028, T030, T031
  Test: `target/cmd/license-checker/realistic_test.go`: built executable `--help` in fixture directory → stdout empty, stderr exactly F-001 `helpText`, exit 0; realistic fixture with `--start <fixture> --json --relativeLicensePath --customPath <fixture>/format.json`, `FORCE_COLOR=0` → complete F-009 worked JSON via existing `realisticExpected(t, fixture)`, stderr empty, exit 0; assert reachable records include alpha `MIT OR ISC`, kappa `Apache*`, local `MIT*`, letter `Custom: MY-LICENSE.md`, theta `ISC*`. Exercise SPEC inputs not reachable unchanged through the real pipeline at the helper boundary instead; `go test ./...` → exit 0.
  Acceptance: PLAN WP10; ARCHITECTURE §Acceptance baseline; SPEC worked examples and F-009 output contract.

## Implementation Strategy

- **Recommended start**: T001; preserve existing `target/internal/license` code and consumers while replacing its partial parser with the shared engine.
- **Critical path**: Follow each task's `Depends:` notes.
- **Risk areas**: JS scanner cursor and regex semantics; pinned tables; existing normal scan already has downstream implementations, unlike the plan's assumption. Do not silently disconnect them.
- **Clarification resolved**: F-004 specifies no standalone CLI output, but the existing real scan pipeline and F-009 worked JSON provide a reachable cross-stage executable example. Helper-only outcomes remain helper tests; do not invent CLI outputs or introduce probe flags.
- **Handoff checklist**: all P1 tasks and validation pass; Builder records `BUILD.md` evidence; distinguish executable outcomes from helper-only outcomes.
