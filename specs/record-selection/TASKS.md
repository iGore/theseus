# Implementation Tasks: Normalize and Select Records (F-007)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. Tests are written first; existing code is extended, not recreated. No source execution or source-generated goldens.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 30 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 17 |
| Validation and repairs | 11 |
| Polish / cross-cutting | 0 |
| Final wiring and executable verification | 2 |
| Parallel opportunities | 3 |
| MVP scope (P1 stories) | 2 |

## Task Format Rules

Every checklist task has a sequential ID, exact implementation and test paths, a signature, and Depends, Test and Acceptance notes. Signatures are decomposition targets; use existing types and interfaces where already present. Tests labeled synthetic do not claim historical replay.

## Phase 1 — Setup

None: shared setup belongs to earlier use cases.

## Phase 2 — Foundation

None: reuse `jsvalue`, `records`, `ansi`, and the F-004 SPDX engine.

## Phase 3 — Story: Normalize records (Priority: P1)

- [x] T001 [US1] Extend `NormalizeRecord(r records.Record) records.Record` in `target/internal/selection/normalize.go` and `target/internal/selection/normalize_test.go` to preserve field slots and implement JS truthiness for private and missing licenses; retain existing function rather than duplicate it.
  Depends: earlier F-002 `jsvalue` and F-006 `records`
  Test: TC-010 synthetic `{licenses:"MIT",private:true}` → `{licenses:"UNLICENSED",private:true}`; `{licenses:null}` → `{licenses:"UNKNOWN"}`; `{licenses:"MIT",private:false}` → unchanged; `{licenses:"MIT",private:"yes"}` → UNLICENSED; missing `licenses` gets inserted.
  Acceptance: SPEC FR-001–002, US1; PLAN WP2.

- [x] T002 [US1] Extend `SelectRecords(rs []records.Record) []records.Record` in `target/internal/selection/select.go` and `target/internal/selection/select_test.go` to sort in UTF-16 order before normalizing without losing own-key semantics or record identity.
  Depends: T001; earlier F-002 `jsvalue` and F-006 `records`
  Test: input IDs `b@1,a@1` with `b` null license and `a` MIT → ordered `a@1:MIT,b@1:UNKNOWN`; private Apache → UNLICENSED; integer-like keys follow SPEC property enumeration.
  Acceptance: SPEC FR-001–002, US1; PLAN WP3. Preserve F-006 preselection gamma Apache-2.0 and mono null; normalization occurs here.

## Phase 4 — Story: Find uncertain licenses (Priority: P2)

- [x] T003 [US2] Implement `IsUnknownLicense(v jsvalue.Value) (bool, error)` in `target/internal/selection/unknown.go` and `target/internal/selection/unknown_test.go`, porting JS string and array `indexOf` behavior and categorized fatal errors.
  Depends: earlier F-002 `jsvalue`
  Test: TC-013/014 synthetic: `"ISC*"` → true, `"UNKNOWN"` → true, `"MIT"` → false, `["MIT*","ISC"]` → false, `["*"]` → true, `42` → TypeError at `indexOf`.
  Acceptance: SPEC FR-003, algorithm step 2; PLAN WP2.

- [x] T004 [US2] Implement `NormalizeLicense(r records.Record, unknown, color bool, styler Styler) (records.Record, error)` in `target/internal/selection/unknown.go` and `target/internal/selection/unknown_test.go`, reusing T001 and the F-002 actual bold-red capability.
  Depends: T001, T003; earlier F-002 `ansi`
  Test: `{licenses:"MIT*",private:true}`, unknown true → UNLICENSED; private false → UNKNOWN; `{licenses:"Undefined"}` → unchanged; color disabled → `UNKNOWN`; enabled capability → `\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m`; numeric 42 with unknown true → TypeError at indexOf.
  Acceptance: SPEC FR-001–003; PLAN WP2.

- [x] T005 [US2] Implement `SortAndNormalize(table *records.Table, resolverErr error, opts Options) (Outcome, error)` in `target/internal/selection/sort.go` and `target/internal/selection/sort_test.go`, reusing the existing sorted-record behavior and retaining callback/fatal separation.
  Depends: T002, T003, T004; earlier F-006 `records.Table`
  Test: TC-004/010/013/014 synthetic `a:MIT,b:ISC*` with onlyunknown → `b:ISC*`; both unknown flags on `a:["MIT*","ISC"],b:"MIT*",c:"Undefined"` → only `b:UNKNOWN`; empty input or onlyunknown on `a:MIT` → callback `No packages found in this path..`, empty table; nonempty preserves resolver error.
  Acceptance: SPEC FR-001–003, FR-006; PLAN WP3.

## Phase 5 — Story: Restrict records (Priority: P3)

- [x] T006 [US3] Implement `TokenizeExclude(v jsvalue.Value) ([]string, error)` in `target/internal/selection/exclude.go` and `target/internal/selection/exclude_test.go` with the exact JS match/replacement order.
  Depends: earlier F-002 `jsvalue`
  Test: TC-006 `Apache License\\, Version 2.0` → `["Apache License, Version 2.0"]`; `" "` → `[""]`; `","` → TypeError reading null `map`; falsy input bypasses; `"MIT,\uFEFF,BSD"` → `["MIT","","BSD"]`; `"MIT,\u0085,BSD"` → `["MIT","\u0085","BSD"]`; preserve all ECMAScript whitespace trimming and retain U+0085; exercise repeated commas and backslashes as SPEC algorithm step 1.
  Acceptance: SPEC FR-008; PLAN WP1.

- [x] T007 [US3] Implement `RangeTier(id string) (int, bool)` in `target/internal/spdx/ranges.go` and `target/internal/spdx/ranges_test.go` by porting the complete indexed `spdx-ranges` 2.1.1 data and lookup; do not replace with a live registry.
  Depends: earlier F-004 `spdx` tables
  Test: equal `GPL-2.0` inputs → same tier; a non-range `MIT` → no tier; test exact tier membership and ordering for every indexed row against the pinned table.
  Acceptance: SPEC FR-004 and ANALYSIS SPDX transformations; PLAN WP4.

- [x] T008 [US3] Implement `CompareException(a, b string) bool` in `target/internal/spdx/compare.go` and `target/internal/spdx/compare_test.go` as a port of indexed `spdx-compare` 1.0.0 exception behavior.
  Depends: earlier F-004 `spdx` parser
  Test: `("Classpath-exception-2.0","Classpath-exception-2.0")` → true; `("Classpath-exception-2.0","")` → false; `("","")` → true.
  Acceptance: SPEC FR-004; PLAN WP4.

- [x] T009 [US3] Implement `CompareLicense(a, b *Expression) bool` in `target/internal/spdx/compare.go` and `target/internal/spdx/compare_test.go`, porting indexed `spdx-compare` 1.0.0 including tier, plus and noncanonical suffix behavior.
  Depends: T007, T008; earlier F-004 `spdx` parser
  Test: parsed `MIT` versus `MIT` → true; `MIT` versus `ISC` → false; GPL tier and `+` cases reproduce the indexed range order, including suffix quirk cases in ANALYSIS SPDX transformations.
  Acceptance: SPEC FR-004; PLAN WP4.

- [x] T010 [US3] Implement `SatisfiesAST(candidate, constraint *Expression) bool` in `target/internal/spdx/satisfies.go` and `target/internal/spdx/satisfies_test.go` as a port of `spdx-satisfies` 4.0.1 recursive order and exception handling.
  Depends: T009
  Test: TC-005/007 synthetic parsed `MIT OR ISC` against `MIT OR BSD-3-Clause` → true; `ISC` against same → false; parsed `MIT` against `MIT` → true; exercise both operand orders and nested AND/OR from ANALYSIS.
  Acceptance: SPEC FR-004; PLAN WP5.

- [x] T011 [US3] Implement `(e *Engine) Satisfies(candidate, constraint string) (bool, error)` in `target/internal/spdx/satisfies.go` and `target/internal/spdx/satisfies_test.go`, reusing F-004 `Parse` and T010.
  Depends: T010; earlier F-004 `spdx.Engine.Parse`
  Test: `("MIT OR ISC","( MIT OR BSD-3-Clause )")` → true; `("ISC","( MIT OR BSD-3-Clause )")` → false; `("MIT","(  )")` → parser TypeError reading null `type`.
  Acceptance: SPEC FR-004/006; PLAN WP5.

- [x] T012 [US3] Implement `TransformBSD(s string) string` in `target/internal/selection/exclude.go` and `target/internal/selection/exclude_test.go`.
  Depends: none
  Test: TC-007 `"BSD"` → `"(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"`; `"BSD-3-Clause"` → unchanged; `"bsd"` → unchanged.
  Acceptance: SPEC algorithm step 3; PLAN WP6.

- [x] T013 [US3] Implement `ClassifyExclusions(tokens []string, engine *spdx.Engine) (Exclusions, error)` in `target/internal/selection/exclude.go` and `target/internal/selection/exclude_test.go`, using two independent correction passes and strict equality, even for an empty table.
  Depends: T012; earlier F-004 `spdx.Engine.Correct`
  Test: TC-005–008 synthetic `["MIT","BSD","Public Domain","mit"]` → valid MIT and expanded BSD, invalid Public Domain and mit; `["Public Domain"]` → excluder `(  )`; `[""]` → `Invalid argument. Expected non-empty string.`; correction regression `MTI` → MIT, `terms for CERN-OHL-P` → CERN-OHL-P-2.0, `terms for libselinux` → null, `MIT +NO-FALSE-ATTRIBS` → MITNFA, `+` → TypeError at `toUpperCase`.
  Acceptance: SPEC FR-004/008 and correction tables; PLAN WP6. Verify existing correction against complete pinned tables, not examples only.

- [x] T014 [US3] Implement `MatchExcludedMember(member jsvalue.Value, exclusions Exclusions, engine *spdx.Engine) (matched, unknown bool, err error)` in `target/internal/selection/filter.go` and `target/internal/selection/filter_test.go`, including star-anywhere final-character removal.
  Depends: T011, T012, T013
  Test: TC-006 `Apache License, Version 2.0` with same invalid token → matched; TC-009 `Custom: MY-LICENSE.md` against MIT → false; `UNKNOWN` → unknown true; undefined → TypeError at indexOf; MIT with invalid-only Public Domain → parser TypeError reading null type.
  Acceptance: SPEC FR-004/006 and algorithm step 4; PLAN WP7.

- [x] T015 [US3] Implement `FilterLicenses(table *records.Table, exclusions Exclusions, engine *spdx.Engine) (*records.Table, error)` in `target/internal/selection/filter.go` and `target/internal/selection/filter_test.go`, visiting every array member and retaining UNKNOWN insertion.
  Depends: T014; earlier F-006 `records.Table`
  Test: TC-005–009 synthetic `a:[MIT,UNKNOWN],b:MIT` exclude MIT → only `a`; `a:[ISC,undefined]` exclude MIT → TypeError at undefined `indexOf`; `Custom: MY-LICENSE.md` exclude MIT → retained; escaped comma exact match → empty.
  Acceptance: SPEC FR-004/006 algorithm step 4; PLAN WP7.

- [x] T016 [US3] Implement `FilterPackages(table *records.Table, packages, excluded string, private bool) *records.Table` in `target/internal/selection/packages.go` and `target/internal/selection/packages_test.go`, applying blacklist to the license-filtered input and private removal last.
  Depends: earlier F-006 `records.Table`
  Test: TC-001/002/003 synthetic `a,b,c`, packages `a`, excluded `b` → `a,c`; `a;b` → both; `a; b` → only `a`; scoped `@scope/a@1` → exact key; private `p` with private true → empty.
  Acceptance: SPEC FR-005 and algorithm step 5; PLAN WP8.

- [x] T017 [US3] Implement `(s *Selector) Select(table *records.Table, resolverErr error, opts Options) (Outcome, error)` in `target/internal/selection/selector.go` and `target/internal/selection/selector_test.go`; orchestrating tokenization, sorted normalization, exclusion classification and both filters.
  Depends: T005, T006, T013, T015, T016; earlier F-006 `records.Table`
  Test: TC-001/002/003 synthetic `a:MIT,b:ISC,c:MIT` with packages `a`, excludePackages `b` → `a,c`; `@scope/a@1` whitelist → exact scoped record; `a: [MIT,UNKNOWN], b:MIT` exclude MIT → `a`; onlyunknown on MIT → callback no-packages; later whitelist missing → empty with null callback; exclude comma with numeric license → null-map fatal before indexOf; beta `[ISC,undefined]` exclude MIT → undefined-indexOf fatal.
  Acceptance: SPEC FR-003–008; PLAN WP7–WP8.

## Phase 6 — Validation

- [x] T018 Add `TestSelectionRealisticFixture(t *testing.T)` in `target/internal/selection/selector_test.go` using real F-006 table input and SPEC's complete `/scan` map.
  Depends: T017; earlier F-005/F-006 fixture builders
  Test: TC-004/005/010/013/014 synthetic and SPEC realistic: no flags → all 13 ordered complete records in SPEC output table; onlyunknown → kappa, local, mono, theta; exclude `MIT, BSD` → devtool, gamma, kappa, letter, mono, shared, spare, theta; package override/private → app, beta, deep, devtool, kappa, letter, local, mono, shared, spare, theta (all IDs `@1.0.0`).
  Acceptance: SPEC SC-001–003; PLAN WP9 and validation gates.

- [x] T019 Implement `selectRecords(table *records.Table, callbackErr error, opts *jsvalue.Object, stages licenseStages) (selection.Outcome, error)` in `target/cmd/license-checker/main.go` and test in `target/cmd/license-checker/normal_test.go`; use the invocation's same SPDX engine and actual F-002 styler and propagate all seven flags and both error lanes.
  Depends: T017, T018; earlier F-002/F-004/F-005/F-006 command wiring
  Test: `/scan` fixture no flags → SPEC's exact 13-record selected map; onlyunknown → kappa, local, mono, theta; exclude comma and numeric license → fatal null-map error; empty table → callback no-packages error. Assert command options reach the real selector.
  Acceptance: SPEC output contract, FR-008; PLAN WP9; ARCHITECTURE composition root.

## Phase 7 — Verifier Gate Repairs

- [x] T020 Extend `Result` in `target/internal/npmgraph/resolve.go` with `CallbackErr error` alongside `Root *Node`; test the data type in `target/internal/npmgraph/resolve_test.go`.
  Depends: earlier F-005 resolver and graph contracts
  Test: `Result{Root: root, CallbackErr: errors.New("resolver warning")}` → same root identity and callback message `"resolver warning"`; `Result{Root: root}` → nil callback.
  Acceptance: SPEC FR-006 and algorithm step 6; PLAN WP3/WP8; ARCHITECTURE three error lanes.

- [x] T021 Define the narrow `GraphCompletionFS` interface in `target/internal/npmgraph/resolve.go` and test in `target/internal/npmgraph/resolve_test.go`, reusing the existing `GraphFS` contract.
  Depends: T020
  Test: a fixture implementing `ResolveGraphCompletion(ctx,"/scan")` → `(Result{Root:root,CallbackErr:errors.New("resolver warning")},nil)` satisfies `GraphCompletionFS`; legacy `GraphFS` without completion method does not satisfy it.
  Acceptance: SPEC FR-006; PLAN WP8; ARCHITECTURE callback/fatal separation.

- [x] T022 Extend `(r *Resolver) Resolve(ctx context.Context, opts ResolveOptions) (Result, error)` in `target/internal/npmgraph/resolve.go` and `target/internal/npmgraph/resolve_test.go` to carry completion results and fatal failures separately.
  Depends: T020, T021
  Test: injected completion root plus callback `"resolver warning"` → same root and callback, fatal nil; injected fatal `"fatal"` → fatal `"fatal"`, empty result. Preserve F-005 specified real resolver error classification, without inferring the unpinned full malformed-root result.
  Acceptance: SPEC FR-006 and algorithm step 6; PLAN WP3/WP8.

- [x] T023 Repair keyed `records.Field` literals in `TestNormalizeTruthAndMissing(t *testing.T)` in `target/internal/selection/normalize_test.go`, preserving test data and order.
  Depends: none
  Test: `go test ./internal/selection -run '^TestNormalizeTruthAndMissing$'` → exit 0; `go vet ./internal/selection` → no unkeyed diagnostic for this function.
  Acceptance: PLAN validation gates; no behavioral change.

- [x] T024 Repair keyed `records.Field` literals in `TestSelectSortNormalize(t *testing.T)` in `target/internal/selection/select_test.go`, preserving test data and order.
  Depends: none
  Test: `go test ./internal/selection -run '^TestSelectSortNormalize$'` → exit 0; `go vet ./internal/selection` → no unkeyed diagnostic for this function.
  Acceptance: PLAN validation gates; no behavioral change.

- [x] T025 Repair keyed `records.Field` literals in `TestSelectionRealisticFixture(t *testing.T)` in `target/internal/selection/selector_test.go`, preserving all 13 complete expected records and their field order.
  Depends: none
  Test: `go test ./internal/selection -run '^TestSelectionRealisticFixture$'` → exit 0; `go vet ./internal/selection` → no unkeyed diagnostic for this function.
  Acceptance: SPEC SC-002; PLAN validation gates; no behavioral change.

- [x] T026 Repair keyed `records.Field` literals in `TestSortAndNormalize(t *testing.T)` in `target/internal/selection/sort_test.go`, preserving test data and order.
  Depends: none
  Test: `go test ./internal/selection -run '^TestSortAndNormalize$'` → exit 0; `go vet ./internal/selection` → no unkeyed diagnostic for this function.
  Acceptance: PLAN validation gates; no behavioral change.

- [x] T027 Repair keyed `records.Field` literals in `TestNormalizeLicense(t *testing.T)` in `target/internal/selection/unknown_test.go`, preserving test data and order.
  Depends: none
  Test: `go test ./internal/selection -run '^TestNormalizeLicense$'` → exit 0; `go vet ./...` from `target/` → exit 0 and zero unkeyed literal diagnostics across the five repaired files.
  Acceptance: PLAN validation gates; no behavioral change.

- [x] T028 Extend `runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/normal.go` and `target/cmd/license-checker/normal_test.go` to emit the source-visible fatal correction error instead of silently returning status 1.
  Depends: T013, T017
  Test: real temporary fixture and CLI arguments `--json --no-color --exclude 'MIT, ,BSD'` → stdout `""`, stderr `"Error: Invalid argument. Expected non-empty string.\n"`, exit 1; `--exclude ','` → stdout `""`, TypeError reading null `map`, exit 1; no callback-error heading on either fatal path.
  Acceptance: SPEC FR-006/008 and correction pipeline; PLAN WP9.

## Phase 8 — Final Wiring and Executable Verification

The existing `target/cmd/license-checker/normal.go` already contains provisional selection, report and delivery paths. Keep the architecture's single `main.go` composition root and use real existing sinks for the specified executable examples; do not introduce a second engine or fake sink.

- [x] T029 Extend `scanInstalled(ctx context.Context, options *jsvalue.Object, project records.ProjectOptions, stages licenseStages, logger npmgraph.Logger) ([]records.Record, error, error)` in `target/cmd/license-checker/normal.go` and `target/cmd/license-checker/normal_test.go` to call T019 after extraction with `result.CallbackErr` rather than nil, preserving callback and fatal lanes.
  Depends: T019, T022
  Test: resolver completion with one MIT record and callback `errors.New("resolver warning")` → selected record unchanged, callback `"resolver warning"`, fatal nil; empty selected prefilter with that callback → callback `"No packages found in this path.."`; fatal selection error → fatal returned, not callback.
  Acceptance: SPEC FR-006 and algorithm step 6; PLAN WP8/WP9; ARCHITECTURE composition root.

- [x] T030 Extend `TestF007ExecutableExamples(t *testing.T)` in `target/cmd/license-checker/main_test.go` to build `target/cmd/license-checker/main.go`'s executable and run real temporary on-disk fixtures, comparing complete stdout, stderr and exit status; run `go test ./...`, `go vet ./...` and `go build ./...` in `target/`.
  Depends: T006, T023, T024, T025, T026, T027, T028, T029; earlier F-005 fixture builder and existing report/delivery code
  Test: SPEC empty `/empty` with `--json --no-color` → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0; real `/scan` with `--json --no-color --relativeLicensePath --customPath <fixture>/format.json --onlyunknown --packages missing@1.0.0` → stdout `"{}\n\n"`, stderr `""`, exit 0; prefilter-empty variant in SPEC → same stdout, no-packages stderr, exit 0; `/scan` with `--exclude ,` → stdout empty, TypeError null `map`, exit 1; `/scan` with `--exclude 'Public Domain'` → stdout empty, TypeError null `type`, exit 1; beta mutation and `--exclude MIT` → stdout empty, TypeError undefined `indexOf`, exit 1; `--exclude 'MIT, ,BSD'` → stdout empty, stderr `"Error: Invalid argument. Expected non-empty string.\n"`, exit 1. empty real fixture `--json --no-color --exclude "MIT,\uFEFF,BSD"` (actual U+FEFF in argv) → stdout `""`, stderr `"Error: Invalid argument. Expected non-empty string.\n"`, exit 1; same argv with U+0085 replacing U+FEFF → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0. Runtime-owned stack/excerpts/banner excluded, assert category and operation; API-only whitespace case is not a CLI test.
  Acceptance: SPEC controlled errors and empty-result fixture variants; PLAN WP9; ARCHITECTURE §5. No simulated reports or source execution.

## Implementation Strategy

- **Recommended start**: T001; T003, T006, T007, T008 and T012 have independent prerequisites.
- **Critical path**: dependencies are stated exclusively in task notes above.
- **Risks and unresolved gates**: Historical bytes for TC-001/002/004/005/011/013/014 are unavailable; test stated predicates with synthetic inputs, not historical replay. TC-012 Windows path is not a cross-platform gate. SPEC examples do not pin complete malformed `/scan` root output: preserve F-005 callback/synthetic-root behavior with children and no app, without inventing full output. Accepted frozen F-005 `bugs.web` canonical-vs-legacy conflict and indexed minimatch negative-extglob comment/code discrepancy remain visible; do not silently rewrite predecessors. F-006 table label mismatch is documented at T002. `en-US` collation and native diagnostic wording remain explicitly qualified.
- **Format validation**: all 30 checklist tasks have IDs, paths, Depends, Test, and Acceptance notes; phases list US1 2, US2 3, US3 12, validation/repairs 11, wiring/binary 2.
- **Handoff checklist**: all P1 tasks complete; validation and executable tests pass; Builder updates BUILD.md evidence without modifying frozen artifacts.
