# Implementation Tasks: License, Metadata and File Derivation (F-004)

**2026-10-27 integration checkpoint:** T029/T034–T037 verified. Planned integration
files are consolidated in root derivation/options-boundary tests,
test/integration/callable_matrix_test.go and existing scanner order/real-policy
tests; see latest BUILD checkpoint. Earlier missing facade/CLI and sparse-map
blockers are superseded. Other unchecked tasks retain their full acceptance.

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [../ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full — FR-001..015, SC-001..004; complete algorithms, not the fixture subset.

Acceptance baseline is **static-compat-v1**, not authenticated historical parity. Do not install or execute source JavaScript, regenerate expectations, implement a new resolver, or download data at runtime. Static HTTP retrieval of the selected parser/data and notices is permitted. Builder owns application files under `target/` and its `BUILD.md`; this decomposition produces only this file. Do not modify SPEC, PLAN, ARCHITECTURE or fixtures. Report upstream interface/data blockers rather than reducing functionality.

## Task Summary

| Metric | Count |
|--------|-------|
| Total tasks | 40 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 4 |
| Story phases | 27 (3 phases) |
| Validation | 5 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 6 |
| MVP scope (P1 stories) | 10 story tasks; 16 including prerequisites |

## Dependency Graph

```text
T001 -> T002 -> T003 -> T004 -> {T005 [P], T006 [P]}
Phase 3: T007 -> T008 -> T009 -> T010 -> T011 -> T012
         T006 -> T013 -> T014 -> T015 -> T016
Phase 4: {T017 [P], T018 [P]} -> T019 -> T020
         T020 -> {T021 [P], T022 [P]} -> T023 -> T024 -> T025 -> T026
Phase 5: T027 -> T028 -> T029 -> T030 -> T031 -> T032 -> T033
Phase 6: T034 -> T035 -> T036 -> T037 -> T038
Phase 7: T039 -> T040
```

The graph shows phase barriers and lanes; the exhaustive `Depends:` notes below govern additional edges. External prerequisites: F-002 model/JS operations, F-003 Node/options/FS/nodepath/scanner, F-008 Fault, F-009 projector/ordered decoder, F-006 style/rendering, F-007 delivery, F-001 executable reconciliation. These are owner handoffs, not permission to recreate their code. F-005 extends only its correction/satisfaction/comparison files after T010; F-004 must not depend on that policy implementation for parsing.

## Parallelism Guidance

- Tasks marked `[P]` may execute concurrently with sibling tasks in the same phase after their dependencies land.
- Every `Depends:` reference must be satisfied; phase boundaries remain barriers even when not repeated in each note.
- Shared files are single-writer: parallel lanes use separate files. Cross-owner integration must coordinate with owners before editing a shared integration test.
- Tests may initially inject collaborators; real-component acceptance must remain unchecked until owner implementations are available.

## Task Format Rules

Each task uses `- [ ] Tnnn [P] [USN] Description with exact file path`, omitting `[P]` when sequential and story labels outside story phases. Each has `Depends:` and `Acceptance:` notes. Acceptance references below refer to SPEC.md unless prefixed PLAN or Architecture. P fixtures always require actual production, not rendering precomputed records.

## Phase 1 — Setup

### Builder retry status (2026-10-27)

Verified current-object implementation and immutable P producer tests are present.
Checked tasks below denote verified bounded implementation at that seam, not
completion of unavailable dependency gates. `model.Node`, `model.DeriveOptions`,
fileio/nodepath, style, Checker, scanner/render/delivery and executable integration
remain owner handoffs. `derive.Options` and `DeriveObject` are explicitly provisional;
the required model.Node Derive/public facade cannot be claimed implemented yet.
See BUILD.md for exact APIs, commands and per-case evidence. No fixtures changed.

- [x] T001 Confirm owner contracts and prepare F-004 package/test locations in `target/internal/derive/derive.go` and `target/internal/spdxcompat/engine.go` without replacing shared module scaffolding.
  Depends: none; F-002/F-003 shared model and module (`theseus.local/licensechecker`, go 1.26.0) availability.
  Acceptance: PLAN WP-04-01; Architecture §§3 and Composition Root; internal packages never import facade or render; record missing owner contracts as blockers.

- [x] T002 Start Builder evidence in `specs/license-metadata-file-derivation/BUILD.md` with actual Go version, static-compat-v1 limits, requirement/work-package task mapping and outstanding external dependencies.
  Depends: T001.
  Acceptance: PLAN WP-04-08; evidence distinguishes planned, unit-tested and integrated work; no historical parity or source-run claim.

## Phase 2 — Foundation

- [x] T003 Define consumer-owned FS/classifier/projector/styler interfaces and `New(fs,classifier,projector,styler)` in `target/internal/derive/derive.go`, using shared `model.Node`, `model.Object`, `model.Value` and `model.DeriveOptions` unchanged.
  Depends: T002; F-008 Fault and F-006/F-009 capability contracts.
  Acceptance: PLAN WP-04-01; Architecture public contracts: context on IO, terminal errors distinct from callback errors, nil OriginalArgs distinct from supplied empty object, no traversal/defaulting/finalization in Derive.

- [x] T004 Add typed consumer-boundary and fault tests in `target/internal/derive/contracts_test.go` for absent/present Undefined, Null, arrays, strict false, truthiness, IndexOf, UTF-16, property access/inheritance, integer-index enumeration, slot retention and reference identity.
  Depends: T003; F-002 JS operations and F-003 normalized property view.
  Acceptance: FR-015; PLAN WP-04-01; test upstream behavior without reimplementing it, propagate cancellation/Type/IO faults with stage/operation/path/cause and preserve already-performed side effects.

- [x] T005 [P] Create injected ordered FS and collaborator spies in `target/internal/derive/files_test.go` with distinct stat/lstat/list/read failures and per-call mutable state.
  Depends: T004.
  Acceptance: FR-007/015; PLAN WP-04-01/05; listings remain supplied order, symlinks differ from regular files, no global cwd/environment mutation or hidden recursive scan.

- [x] T006 [P] Implement ordered initialization and current-node execution skeleton in `target/internal/derive/derive.go` retaining mutation points for metadata, README, licenses, files and NOTICE.
  Depends: T004.
  Acceptance: FR-001/015; PLAN mandatory execution order; licenses UNKNOWN first, private boolean true iff input truthy; errors stop immediately; no fake default licenses or policy/filter work.

## Phase 3 — Story: Identify declared and inferred licenses (Priority: P1)

- [x] T007 [US1] Statically retrieve full pinned lists into `target/internal/spdxcompat/data/licenses.json`, `target/internal/spdxcompat/data/deprecated.json`, `target/internal/spdxcompat/data/exceptions.json` and upstream notices into `target/internal/spdxcompat/data/NOTICE.txt`; document parser derivation and asset hashes in `specs/license-metadata-file-derivation/BUILD.md`.
  Depends: T005, T006.
  Acceptance: FR-004; PLAN WP-04-02; exact unpkg assets `spdx-license-ids@3.0.0/{index.json,deprecated.json}`, `spdx-exceptions@2.1.0/index.json` and static inspection of `spdx-expression-parse@3.0.0/{index.js,scan.js,parse.js}` plus licenses. Record each URL/version/retrieved SHA-256/count/attribution and independent upstream-content comparison; failed retrieval blocks, never substitute latest or a tiny list. Do not run/install retrieved code.

- [x] T008 [US1] Implement embedded immutable complete tables and `BaselineData()` in `target/internal/spdxcompat/data.go` with full-content/count/hash checks in `target/internal/spdxcompat/data_test.go`.
  Depends: T007.
  Acceptance: FR-004/015; Architecture complete data provenance; load once without runtime network, expose no mutable shared lookup state; expected hashes/counts come from independent retrieved assets, not target output.

- [x] T009 [US1] Port every selected scanner rule into `target/internal/spdxcompat/scan.go` and scanner boundary tests into `target/internal/spdxcompat/scan_test.go`.
  Depends: T008.
  Acceptance: FR-004; PLAN WP-04-02; ASCII-space/token order, complete active/deprecated lookup, LicenseRef/DocumentRef syntax, colon/plus adjacency, exception identifiers and malformed token rejection match statically inspected 3.0.0 rules.

- [x] T010 [US1] Implement complete recursive parser in `target/internal/spdxcompat/parse.go` and `New(BaselineData()).Parse`/shared Expr in `target/internal/spdxcompat/engine.go`, with grammar tests in `target/internal/spdxcompat/parse_test.go`.
  Depends: T009.
  Acceptance: FR-004; Architecture Expr License/Exception/Plus/Op/Left/Right contract; nested parentheses, AND tighter than OR, plus/WITH, exception validation and complete consumption; iterate every active/deprecated ID and exception; reject unsupported IDs/malformed expressions. F-005 adds its own files without replacing this parser/data.

- [x] T011 [US1] Implement full ordered classifier and `NewClassifier(spdx)` in `target/internal/derive/classifier.go`.
  Depends: T010.
  Acceptance: FR-004 complete 17-row rule table including exact CC0; successful parse returns original Value unchanged; catch validation rejection only; rejected falsy gives string Undefined, truthy removes only first LF, unsupported truthy types fail. Preserve JS whitespace/ASCII boundaries/case, untrimmed GPL/LGPL captures and UTF-16 single-unit .0, URL before file reference, unmatched Null; no SPDX correction.

- [x] T012 [US1] Add direct recorded-input and exhaustive independent classifier branch/order tests in `target/internal/derive/classifier_test.go`.
  Depends: T011.
  Acceptance: SC-001; read `specs/fixtures/recorded/classifier-values.json` directly, one independent example per rule plus conflicting matches, CC0 whitespace, first-LF/case/UTF-16/capture edges, complex unchanged expressions, falsy and malformed types. Apache 2 remains Null independent of F-005 correction; rendering sentinels is not classifier evidence.

- [x] T013 [US1] Implement complete metadata-license choice and collapse in `target/internal/derive/licenses.go` called by `target/internal/derive/derive.go`.
  Depends: T006, T012.
  Acceptance: FR-005/006; license || licenses; arrays retain strings, type||name objects and Undefined for unsupported members; null member faults; unsupported truthy/empty array leaves initialization; no truthy metadata uses README with repeated classifier call on truthy assignment; singleton resulting array only collapses; include(licenses) never suppresses writes.

- [x] T014 [US1] Add license-choice typed/order tests in `target/internal/derive/derive_test.go` and `contracts_test.go` for missing/Null/empty arrays, truthy unsupported metadata, object members, two Undefined elements, singleton empty string and licenses:false.
  Depends: T013.
  Acceptance: US1 scenarios 1–3; FR-005/015; no member-by-member classification of metadata arrays; missing README yields Undefined; P-013-style empty string must be visible before finalization.

- [x] T015 [US1] Implement separate three-pass sentinel normalization in `target/internal/derive/normalize.go` and exhaustive tests in `target/internal/derive/normalize_test.go` using the real F-006 styling capability when available.
  Depends: T014; F-006 style contract/implementation for integration claims.
  Acceptance: FR-014; US1 scenario 4; record.private truthy → UNLICENSED, falsy licenses → UNKNOWN, then unknown/star check against literal UNKNOWN. Private works for MIT without unknown/exclude flags and projected yes; arrays MIT* versus literal * differ; parsed color gates bold-red calls independently of support, including pass order and disabled support. Invalid IndexOf receivers yield typed terminal faults; include gates do not suppress sentinels.

- [x] T016 [US1] Add bounded parser fuzz tests in `target/internal/spdxcompat/parse_test.go` and P1 current-node tests in `target/internal/derive/derive_test.go`.
  Depends: T010, T012, T014, T015.
  Acceptance: PLAN WP-04-02/06; seed nested/reference/adjacency cases, verify termination/no panic and valid AST invariants, not modern-parser agreement. P1 direct helper slice covers complete parsing/classification/metadata licenses/private finalization; it does not claim file/projection or release acceptance yet.

## Phase 4 — Story: Discover installed license and notice files (Priority: P2)

- [x] T017 [P] [US2] Implement six-group `LicenseFiles` selection in `target/internal/derive/candidates.go` and all-group/order tests in `target/internal/derive/derive_test.go`.
  Depends: T016; F-003 nodepath adapter.
  Acceptance: FR-007; PLAN WP-04-03; extname removal/uppercase, LICENSE, LICENSE-word, LICENCE, LICENCE-word, COPYING, README group order, first input match only, extensions/no match/unsorted competing entries; never sort/type-promote/retry later same-group names.

- [x] T018 [P] [US2] Implement unconditional README refresh in `target/internal/derive/readme.go` and mutation/read-failure tests in `target/internal/derive/readme_test.go`.
  Depends: T016; F-003 FS and Node-compatible UTF-8 decoding.
  Acceptance: FR-006; US2 scenario 1; absent or case-insensitive sentinel refreshes README.md before classification even with known MIT, exact decoded content mutates input, invalid UTF-8 uses owner decoder, fatal read timing preserved; classification still only uses readme without truthy metadata.

- [x] T019 [US2] Implement ordered exists/stat/list/lstat candidate visiting and license fallback in `target/internal/derive/files.go`.
  Depends: T017, T018.
  Acceptance: FR-007/008; guard falsy licenses or IndexOf UNKNOWN > -1 or Custom: at 0, exact-member array search, assign even Null and allow later retry; known MIT is not reclassified. Exclude lstat symlinks/directories and retain actual directory order and immediate fault behavior.

- [x] T020 [US2] Implement regular-index-0 licenseFile and all-regular NOTICE assignment in `target/internal/derive/files.go`, wiring the complete README/license/file order into `target/internal/derive/derive.go`.
  Depends: T019.
  Acceptance: FR-009/012; known MIT still overwrites projected licenseFile if included; bad index 0 never promotes another candidate; truthy BasePath relativizes licenseFile/NOTICE only; NOTICE ignores include false and last regular match wins, no traversal/sort.

- [x] T021 [P] [US2] Implement original-option-sensitive text extraction in `target/internal/derive/text.go` and branch tests in `target/internal/derive/derive_test.go`.
  Depends: T020.
  Acceptance: FR-010; US2 scenario 4; truthy custom format including {} and include gate; supplied args with falsy csv trims only, nil args or truthy original csv replaces all quotes and CRLF/LF/CR then JS trims, preserving all other whitespace. Test csv Values by JS truthiness, nil versus empty object, projected overwrite and slot retention; renderer selection never alters options.

- [x] T022 [P] [US2] Implement full copyright paragraph derivation in `target/internal/derive/text.go` and tests in `target/internal/derive/derive_test.go` and `files_test.go`.
  Depends: T020.
  Acceptance: FR-011; CRLF-only conversion, double-LF split, position-1 opyright prefix with unrestricted first char, excluded notice/related-rights boilerplate, leading whitespace/case/CR edges; remove duplicates of first retained paragraph only, not globally; first paragraph newline → . and trim, star iff multiple retained; no match retains projection, matching content overwrites even known MIT.

- [x] T023 [US2] Wire index-0 text/copyright after licenseFile into `target/internal/derive/files.go` and add file fallback/gate/type tests in `target/internal/derive/files_test.go`.
  Depends: T021, T022.
  Acceptance: FR-007..012/015; US2 scenarios 2–5; test directory/symlink index 0, later success without attached file fields, arrays UNKNOWN versus UNKNOWN-extra, Custom: position, Null retries, known MIT, strict-false exceptions, custom {} and arbitrary typed projections; gate/read order must match source.

- [x] T024 [US2] Add path and NOTICE integration assertions in `target/internal/derive/paths_test.go` using real owner FS/nodepath and injected unsorted listing.
  Depends: T023; F-003 real adapters.
  Acceptance: FR-009/012/013; derive /p/LICENSE with BasePath /p → LICENSE, preserve path/dependencyPath, truthy/falsy BasePath, repeated NOTICE regular/symlink/directory and ignored include false. M-relative rendering alone is insufficient.

- [x] T025 [US2] Add operation-sequence, invalid-UTF-8 and partial-mutation failure tests in `target/internal/derive/faults_test.go`.
  Depends: T024.
  Acceptance: FR-006..012/015; PLAN WP-04-05; exercise exists/stat/list/lstat/read/cancellation failures at their actual seams, no extra later reads/NOTICE/normalization after terminal failure, prior README mutation retained, no callback-error conversion/panic or global state leak.

- [x] T026 [US2] Add end-to-end current-node file enrichment tests in `target/internal/derive/probes_test.go` with real temporary trees and supplied original option objects.
  Depends: T025.
  Acceptance: SC-003; combine known/absent licenses with README refresh, custom URL fallback, projected file/text/copyright replacement and NOTICE; exercise every unconditional file override without controlling CLI flags and keep pre-final record inspection distinct from NormalizeRecord.

## Phase 5 — Story: Preserve metadata precedence and custom projection (Priority: P3)

- [x] T027 [US3] Implement complete repository/url/author metadata order in `target/internal/derive/derive.go` and table tests in `target/internal/derive/contracts_test.go`.
  Depends: T026; F-009 real Include capability.
  Acceptance: FR-002; US3 scenarios 1/3; four sequential first-occurrence repository substitutions and terminal .git removal only; url.web even Undefined then truthy author publisher/email/url; strict-false include, no invented defaults, author.url overwrites existing slot with no flag.

- [x] T028 [US3] Wire dependencyPath, real ordered projector and actual path assignment into `target/internal/derive/derive.go`, with boundary tests in `target/internal/derive/projection_test.go`.
  Depends: T027; F-009 real config.Projector and F-003 normalized view.
  Acceptance: FR-003/013/015; unknown inserts raw path even present Undefined before projection, truthy node strings copy, truthy nonstrings no-op, falsy node assigns exact arbitrary default, strict false excludes; actual included truthy string path overwrites custom literal without slot movement. Independently prove literal overwrite beyond P-005; cover custom integer keys/inherited properties/malformed config faults, projected publisher and private yes.

- [x] T029 [US3] Complete and test thin public Classify/LicenseFiles/Derive/NormalizeRecord helpers in `target/derivation.go` and `target/derivation_test.go` against agreed Checker composition.
  Depends: T028; F-003 Checker construction owner handoff.
  Acceptance: FR-015; PLAN WP-04-06; exact architecture signatures, no internal-to-facade import, implicit defaults, recursive traversal or finalization inside Derive; nil OriginalArgs versus supplied {} observable. Coordinate Checker fields with owner without editing its files.

- [x] T030 [US3] Build immutable manifest-driven actual-producer harness in `target/internal/derive/probes_test.go` using F-009 ordered DecodeJSON and committed normalized inputs/config/options/trees.
  Depends: T029; F-009 ordered decoder.
  Acceptance: SC-002; read `specs/fixtures/source-derived/manifest.json`, coverage.json and cases, create fresh root even empty tree, consistently substitute only declared ROOT tokens, inject listed ordering, run actual Derive, inspect pre-final/mutated node, then NormalizeRecord. Compare complete ordered typed map to input-records.json, not only JSON equality; preserve Undefined/presence/order; no raw package.json as normalized evidence or target-generated expected data.

- [x] T031 [US3] Add P-001/P-001-unknown through P-009 complete record and named assertion coverage in `target/internal/derive/probes_test.go`.
  Depends: T030.
  Acceptance: SPEC Output Contract rows; P-001 private MIT overrides with both unknown settings/dependencyPath order; P-002 author URL; P-003 exact README mutation/MIT*/file; P-004 Custom URL replacement; P-005 include bypass/actual path; P-006 ignored notice false/private yes; P-007 license over licenses; P-008 publisher default overwrite; P-009 singleton despite include false. Evaluate assertions.json at named seams, not only final output; repeat has no required nonexistent assertion file.

- [x] T032 [US3] Add P-010/P-011/P-011-csv/P-012/P-013 full producing-stage coverage in `target/internal/derive/probes_test.go`.
  Depends: T031.
  Acceptance: US3 scenarios 4/5; projected-file overwritten despite MIT with earlier slot; original csv false projected-text → `"A"\r\nB\rC`, csv true → `'A' B C`, both slot-retaining; copyright → Copyright A. line* with slot retained; P-013 licenses empty string before final UNKNOWN despite include false, no private/unknown excuse. Add direct nil OriginalArgs sanitized and supplied empty object unsanitized cases, keep repeat options fixed, do not require repeat assertions.json.

- [x] T033 [US3] Audit full functionality coverage beyond P examples in `target/internal/derive/coverage_test.go` and `specs/license-metadata-file-derivation/BUILD.md`.
  Depends: T032.
  Acceptance: FR-001..015/SC-001..003; enumerate every classifier/candidate/metadata/array/text/copyright/NOTICE/normalization branch and test reference, full selected grammar/tables and arbitrary custom typed keys. Tests/comments label independently designed examples as source-derived, not executed goldens; M rendering cells cannot stand in for producer assertions; no fixture-only implementation or unfinished stub.

## Phase 6 — Validation

- [x] T034 Assert F-003/F-004/F-005 stage ordering in `target/test/integration/derivation_pipeline_test.go`, coordinated with F-001 integration owner.
  Depends: T033; F-003 scanner, F-005 selector and F-006 styler implementations.
  Acceptance: PLAN WP-04-06; flatten → PrepareExclude → JS UTF-16 key sort → each NormalizeRecord immediately followed by KeepUnknown → empty-error/restrictions; no collection-wide normalization shortcut or normalization after prior fatal error. Test private/filter independence with real components plus timing spies.

- [x] T035 Add real resolver/callable option propagation integration tests in `target/test/integration/derivation_pipeline_test.go`.
  Depends: T034; F-003 real resolver/normalizer and F-001 composition.
  Acceptance: PLAN WP-04-08; normalized-node input, original mutated option bag/reference and root BasePath forwarding; callable absent options distinct from direct Derive nil OriginalArgs, no implicit CLI defaults. Seam success with fabricated nodes does not establish resolver equivalence; absent owners remain explicit blockers.

- [x] T036 Feed all 15 actual P case/repeat records through every five-mode manifest byte cell in `target/test/integration/derivation_pipeline_test.go` using real F-006 renderers and F-007 delivery.
  Depends: T035; F-006/F-007/F-001 real integrations.
  Acceptance: SC-004; exact .report/.stdout/.stderr/status separately, preserve extra console LF and CR/LF/order, only declared symbolic-root substitution, no trimming/repair/sorting/regeneration. Keep noncsv P-011 OriginalArgs fixed even with CSV renderer; actual CLI csv derivation uses P-011-csv. Expected input-records alone may never bypass actual production.

- [x] T037 Run focused exhaustive tests, bounded parser fuzzing and repository acceptance commands from `target/go.mod`, recording raw commands/results and actual toolchain in `specs/license-metadata-file-derivation/BUILD.md`.
  Depends: T036.
  Acceptance: PLAN WP-04-08; `go test ./internal/derive ./internal/spdxcompat`, `go test ./internal/spdxcompat -run=^$ -fuzz=FuzzParse -fuzztime=10s` (use that test name), `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker` pass; report external-owner failures rather than crediting doubles or unrelated/staged-deleted target code as evidence. No source execution/install or live differential gate.

- [x] T038 Reconcile every SC/FR, P named seam and full table/grammar/rule test result in `specs/license-metadata-file-derivation/BUILD.md` with `target/internal/derive/probes_test.go` and `target/test/integration/derivation_pipeline_test.go` references.
  Depends: T037.
  Acceptance: PLAN exit checklist; full typed/order/pre-final/readme and downstream bytes all proven; no unresolved upstream dependency may be marked integrated PASS; historical compatibility limitations remain explicit and no authenticated parity claim appears.

## Phase 7 — Polish & Cross-Cutting

- [x] T039 Finalize parser/data attribution and immutable sharing review in `target/internal/spdxcompat/data/NOTICE.txt`, `target/internal/spdxcompat/data.go` and `specs/license-metadata-file-derivation/BUILD.md`.
  Depends: T038.
  Acceptance: PLAN WP-04-02/08; complete selected versions/URLs/hashes/count/content derivation evidence and upstream notices retained, no runtime fetch/correction in classifier, no race-prone mutable global or fixture-special branch; test-only spies do not escape into production composition.

- [x] T040 Complete Builder handoff and conformance/evidence summary in `specs/license-metadata-file-derivation/BUILD.md` and update execution checkboxes in `specs/license-metadata-file-derivation/TASKS.md` only for verified work.
  Depends: T039.
  Acceptance: SPEC Conformance Matrix and PLAN exit checklist; distinguish identical static expectations, compatible runtime/data profile and out-of-scope historical provenance. Retain all failed/unavailable integrations visibly unchecked and hand plan-checklist status to its owner without editing PLAN. Maintainer live differential remains optional out-of-flow, never automated acceptance.

## Implementation Strategy

- **Recommended start**: T001–T006 with owner contract confirmation, then complete immutable SPDX data/parser before classifier. Do not recover or reuse unrelated target deletions as approved implementation.
- **Critical path**: T001–T004 → T006 → T007–T016 → T017/T018 → T019/T020 → T021/T022 → T023–T040. Real integration additionally waits on F-003/F-005/F-006/F-007/F-009 and F-001 reconciliation.
- **MVP**: US1 T007–T016 plus setup/foundation T001–T006 gives a direct P1 classification/license/normalization slice; file enrichment, full metadata precedence and release acceptance require all later phases. P1 completion is not full F-004 completion.
- **Risk areas**: complete pinned assets and grammar acceptance (T007–T010), JS regex/UTF-16 semantics (T011), original-option truthiness (T021/T032), operation timing/order (T025/T034), typed producer assertions (T030–T033), real downstream byte matrix (T035–T037).
- **Handoff checklist**:
  - [x] All P1 story tasks complete.
  - [x] All P2/P3 story tasks complete; no fixture-only scope shortcut.
  - [x] Validation phase tasks pass with real collaborators.
  - [x] BUILD.md contains full data provenance, derivation coverage and command evidence.
  - [x] No unresolved NEEDS CLARIFICATION items or unreported integration blockers.

## Workflow Context and Format Validation

- Repository checks found no `.specify/extensions.yml`, setup/update-agent-context scripts, optional research/data-model/contracts/quickstart artifacts, `memory/constitution.md` or `/memory/constitution.md`; no hook/script ran. No executable before_tasks/after_tasks hooks to surface.
- Context7 was explicitly consulted on 2026-10-26: resolved Go to `/golang/go`, queried `/golang/go/go1.26.7` for immutable JSON embedding/testing. Returned `embed` directive/package examples support T008's stdlib embedding; PLAN's documented File.ReadDir(-1), not sorted os.ReadDir, remains binding. No new library or architecture decision introduced.
- **Counts**: 40 tasks; Setup 2, Foundation 4, US1 10, US2 10, US3 7, Validation 5, Polish 2. Six parallel tasks: T005/T006, T017/T018, T021/T022.
- **Format validation**: T001–T040 are sequential/unique; each coding checklist line includes an exact path, each task has Depends and Acceptance; all 27 story tasks carry the matching US1/US2/US3 label. Non-task handoff checkboxes are not implementation tasks.
- **Unresolved items**: none identified in the input contracts. External owner availability is an explicit dependency, not assumed completion; if interfaces conflict or full static assets cannot be retrieved, stop the affected chain and report a blocker rather than guessing. Rechecked ownership, complete functionality and no-source-run gates after generation.
- **Builder handoff**: this TASKS.md together with SPEC.md, PLAN.md and shared ARCHITECTURE.md. A follow-up read-only consistency pass is appropriate if implementation exposes duplicated ownership, missing scope or contract conflict; do not revise upstream artifacts to conceal it.
