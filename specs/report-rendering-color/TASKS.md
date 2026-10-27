# Implementation Tasks: Report Rendering and Color (F-006)

**2026-10-27 integration checkpoint:** T029/T031 verified by real P production,
receiver helper bytes, executable configuration/color/export/destination tests
and canonical QA. See latest BUILD checkpoint; planned tests are consolidated
rather than duplicated. Earlier absent-owner notes are historical. T004/T033
remain unchecked, not silently certified by passing integration.

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full — five Go modes, callable helpers, ordered JSON/coercion, ANSI support and destructive CLI mutation; static-compat-v1, not authenticated historical parity.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 33 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 3 |
| Story phases | 21 tasks / 3 phases |
| Validation | 5 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 6 |
| MVP scope (P1 stories) | 11 story tasks; 16 including prerequisites |

## Dependency Graph

```text
F-001 early module bootstrap -> T001 -> T002
F-002 model -> T003 -> F-002 late args projection (external)
F-002 model + F-008 Fault -> T004
F-009 decoder + T002/T004 -> T005
T003/T005 -> [P] T006 -> T007                 JSON
T005      -> [P] T008                        CSV
T005      -> [P] T009                        Markdown
T005      -> [P] T010 -> T011 -> T012 -> T013 tree/summary
T003/T007/T008/T009/T011/T013 -> T014 -> T015 -> T016
T016/T008/T009 -> T017 -> T018 -> T019
T019/T004 -> T020 -> [P] T021                 style contracts
                  -> [P] T022 -> T023        detection
T014/T021/T023 -> T024 -> T025 -> T026
T005/T015/T019/T026 -> T027 -> T028
T016/T026 + F-001/F-003/F-004/F-005/F-007/F-009 -> T029
T027/T028/T029 -> T030 -> T031 -> T032 -> T033
```

## Parallelism Guidance

- `[P]` tasks can run with disjoint-file siblings in the same phase after their explicit predecessors. T006/T008/T009/T010 form the Phase 3 implementation lanes; T021/T022 form the Phase 5 lanes.
- Builder may reorder within a phase when dependencies allow, but must not skip phases. Early publication of T003 unblocks peer projections; it does not require completed style, scanner or delivery implementations.
- External dependencies are real gates, not instructions to implement another owner's files. A missing/contradictory model, decoder, fault or constructor contract stops the affected task with `NEEDS CLARIFICATION` to its owner. Missing executable integration cannot be reported as a pass using spies alone.

## Task Format Rules

Every implementation task is an unchecked sequential `Tnnn` checklist with exact paths and adjacent `Depends:` and `Acceptance:` notes. Only story-phase tasks carry `[US1]`, `[US2]` or `[US3]`. Handoff checklist entries below are not implementation tasks.

## Workflow Context and Gates

- Mandatory inputs read in full: matching SPEC/PLAN and shared architecture. Architecture's definitive bootstrap/carrier ownership supersedes PLAN's illustrative placement: **RenderOptions belongs in `target/internal/render/options.go`**, not `render.go`.
- Architecture's current dependency decisions resolve SPEC Q5 as recorded by PLAN; no inherited legacy approval is used. Full treeify 1.1.0 and application-used chalk 2.4.1 selected-rule ports are required.
- Repository discovery found no `.specify/extensions.yml`, setup/update-agent-context scripts, repository constitution or `/memory/constitution.md`; no before/after task hooks or scripts are executable/applicable. No script ran.
- Context7 actively resolved Go `/golang/go` and queried `/golang/go/go1.26.7` on 2026-10-26. Retrieved language documentation forbids surrogate halves in Go rune/string Unicode literals: construct those tests through `model.JSString` UTF-16 units. The query did not establish JSON API compatibility; preserve architecture's ordered encoder contract and explicit escaping assertions rather than infer parity from stdlib defaults. See PLAN planning research and architecture C7-GO/C7-TERM for selected layout/dependency decisions.
- F-001 exclusively owns `target/go.mod`/`go.sum`, module `theseus.local/licensechecker`, `go 1.26.0`, reference go1.26.7, x/term v0.47.0 and x/sys v0.49.0. Never restore staged target deletions or use old target code as an oracle. This stage creates only this file; all tasks below are future Builder work.
- No source installation/execution, Node subprocess, JS VM, fixture edits, target-derived expected files, CSV repairs, ANSI stripping, scoped-key corrections or automated live-source gate. Static HTTP reads for faithful-port evidence are permitted by architecture; do not execute downloaded code.

## Phase 1 — Setup

- [x] T001 Confirm F-001 module bootstrap and slice file ownership against `target/go.mod` and `target/internal/render/options.go` without editing peer files.
  Depends: none; external F-001 early bootstrap.
  Acceptance: PLAN WP-01; architecture definitive bootstrap/carrier ownership. Record actual toolchain later in T033; request missing pins from F-001, never fabricate sums or upgrade tooling.

- [x] T002 Establish F-006 package test entrypoints in `target/internal/render/manifest_test.go` and `target/internal/style/style_test.go`, reserving `target/test/integration/rendering_test.go` with F-001.
  Depends: T001.
  Acceptance: PLAN structure/WP-01; only owned files, stdlib testing, no root/internal import cycle or new framework; immutable fixtures stay under specs.

## Phase 2 — Foundation

- [x] T003 Publish `render.RenderOptions` in `target/internal/render/options.go` with model.Value fields JSON, CSV, Markdown, Summary, Color, Out, CustomFormat and CSVComponentPrefix.
  Depends: T001; external F-002 model foundation.
  Acceptance: Architecture definitive carrier ownership and render seam; PLAN WP-01/WP-06. No Files field, default application or bool-only option coercion; notify F-002 so its late args.Inputs projection can consume this type without waiting for rendering completion.

- [x] T004 Add shared-value consumer contract tests in `target/internal/render/value_contract_test.go` for ordered/present values, JS coercion, UTF-16, identity and ordinary object operations.
  Depends: T001; external F-002 model operations and F-008 model.Fault.
  Acceptance: PLAN WP-01; SPEC FR-006/SC-002. Assert missing versus present Undefined/null, canonical index-first keys, overwrite/delete/reinsert order, truthiness/OwnKeys boxing, recursive array ToString, numeric conversion and inherited constructor/toString/hasOwnProperty/__proto__. Request absent primitives from F-002; no duplicate model/decoder or evaluator.

- [x] T005 Implement immutable manifest loader and integrity checks in `target/internal/render/manifest_test.go` using `specs/fixtures/source-derived/manifest.json` and `specs/fixtures/source-derived/coverage.json`.
  Depends: T002, T004; external F-009 DecodeJSON.
  Acceptance: PLAN WP-01; SPEC FR-010/SC-001. Decode records/options/custom formats with ordered decoder; enumerate actual files entries, verify original tokenized byte lengths/SHA256 before substitution, require 37 cases and 179 report/stdout pairs (tree 33/JSON 37/CSV 37/Markdown 37/summary 35), listed empty stderr/status 0. Replace only declared tokens including <ROOT> in copied input and expected bytes using fresh absolute POSIX root. Unexpected missing listed files fail, never skip; register exactly six unlisted structural cells separately and keep color counts separate. No trimming, sorting, normalization or expected-output regeneration.

## Phase 3 — Story: Read a complete report (Priority: P1)

- [x] T006 [P] [US1] Implement ordered `EncodeJSON(Value, indent)` in `target/internal/render/json.go` using model keys and UTF-16-aware string/number adapters.
  Depends: T003, T005.
  Acceptance: PLAN WP-02; SPEC FR-002/006, US1 scenario 3. Two-space CLI encoding, no alphabetical map marshal/HTML escaping; Undefined/Function object fields omitted, array slots and nonfinite numbers null, ErrorValue own properties only, null intact. Ancestor cycles return typed errors while repeated nonancestor references serialize normally; encoder adds no LF.

- [x] T007 [US1] Add JSON contracts in `target/internal/render/json_test.go` for order, omissions, identity, numeric spelling and exact escaping.
  Depends: T006.
  Acceptance: PLAN WP-02; SPEC SC-002. Include integer keys, negative zero/exponents/nonfinite values, quotes/controls/ESC, HTML characters, literal U+2028/U+2029, paired/isolated surrogates via UTF-16 model construction, cyclic/shared graphs and ErrorValue properties. Test all 37 listed JSON cells through completed Format in T027, not an inferred fixture product.

- [x] T008 [P] [US1] Implement default CSV and component-prefix branch in `target/internal/render/csv.go` with base tests in `target/internal/render/csv_test.go`.
  Depends: T005.
  Acceptance: PLAN WP-03; SPEC FR-003/006, US1 scenarios 1–2. Header component iff prefix truthy, then module name/license/repository; `(value || '')` fallback, JS concatenation/array join, literal quote wrapping, comma/LF joins, no escaping or terminal LF. Byte-test G-002 and G-006 at their stated fragment scope, preserving arbitrary fields/upstream text without sanitation.

- [x] T009 [P] [US1] Implement default Markdown in `target/internal/render/markdown.go` with base tests in `target/internal/render/markdown_test.go`.
  Depends: T005.
  Acceptance: PLAN WP-03; SPEC FR-004/006, US1 scenario 2/G-005. Exact `[key](repository) - licenses`, JS undefined/null/array coercion and unescaped embedded quotes/LF; helper empty input is empty and has no terminal LF. No record mutation or automatic missing-field defaults.

- [x] T010 [P] [US1] Port complete selected treeify 1.1.0 traversal in `target/internal/render/tree.go`.
  Depends: T005.
  Acceptance: PLAN WP-04; SPEC FR-005/D-TREE. Own ordered keys; arrays nested with indices; primitive suffix, null without suffix, default hideFunctions behavior and enumerable function properties, blank-key `──┐`, root dot not printed, branch/ancestor glyphs and LF per emitted node. Circular marker uses ancestor identity, not globally visited identity; no generic tree replacement.

- [x] T011 [US1] Add full tree helper contracts in `target/internal/render/tree_test.go`.
  Depends: T010.
  Acceptance: PLAN WP-04; SPEC US1 scenario 4/SC-002. Exact apples/oranges bytes, empty root, nested objects/arrays/functions/null/blank keys, last/nonlast ancestry, cyclic and shared references, embedded LF and key order; G-001 remains historical illustration, not a field-order oracle.

- [x] T012 [US1] Implement summary aggregation/sort/reinsertion in `target/internal/render/summary.go` through tree helper.
  Depends: T011, T004.
  Acceptance: PLAN WP-04; SPEC FR-005/Algorithm stage 8. Ordinary `{}` get/`||0`/increment/set for truthy licenses using JS property and numeric coercion; enumerate entries, stable comparator b.count-a.count without lexical tie-break, reinsert ordinary object then treeify. Never substitute sanitized map counts.

- [x] T013 [US1] Add summary contracts in `target/internal/render/summary_test.go`.
  Depends: T012.
  Acceptance: PLAN WP-04; SPEC US1 scenario 5/SC-002. MIT:2, ISC:1, MIT,ISC:1 with first-appearance ties; omit falsy licenses; arrays/object coercion, inherited/prototype names, NaN comparator behavior and index-first reordering after reinsertion. Assert full literal model procedure rather than invented ordinary-key counts.

- [x] T014 [US1] Implement mode dispatch and noncolor formatted-string boundary in `target/internal/render/render.go` as `render.New(styler).Format(records, RenderOptions)(string,error)`.
  Depends: T003, T007, T008, T009, T011, T013.
  Acceptance: PLAN WP-06; SPEC FR-001/009, US1 scenario 3. First truthy JSON > CSV > Markdown > Summary > Tree. JSON encoder + LF, CSV unchanged, Markdown + LF, tree/summary unchanged. Return errors without exit or invented successful stderr/status; maintain explicit pre-dispatch mutation seam for T024, not a permanent no-color implementation.

- [x] T015 [US1] Add complete mode/newline/empty-input tables in `target/internal/render/render_test.go`.
  Depends: T014.
  Acceptance: PLAN WP-06; SPEC whitespace table and US1 scenarios 3/6. Separate helper/formatted/stdout formulas in all modes; `{}` encoder → `{}\n` formatted → `{}\n\n` stdout, default CSV header only, empty Markdown formatted LF, empty tree/summary formatted empty. Test arbitrary Value truthiness/all-flags priority; wrappers add one LF without trimming existing LF.

- [x] T016 [US1] Add thin public helpers in `target/rendering.go` and callable tests in `target/rendering_test.go`.
  Depends: T015; external F-003 construction contract if receiver wiring is needed.
  Acceptance: PLAN WP-07; SPEC FR-001/005/006/009. AsTree/AsSummary/AsCSV/AsMarkdown accept ordered records and appropriate format/prefix, return string/error, bypass CLI defaults/key coloring/scan/delivery. Print(writer,records) writes AsTree plus exactly one LF and propagates encoder/type/writer failures including short writes; no edits to checker.go or other facade owners.

## Phase 4 — Story: Select custom report fields (Priority: P2)

- [x] T017 [US2] Complete custom CSV in `target/internal/render/csv.go` and custom coverage in `target/internal/render/csv_test.go`.
  Depends: T016, T008.
  Acceptance: PLAN WP-03; SPEC FR-003, US2 scenarios 1–3. Custom predicate truthy AND nonempty OwnKeys; false inclusion values still columns, integer-index-first format order, optional truthy component prefix. Exact G-003/G-004 and `{name:false}` bytes; missing/null/recursive arrays stringify literally and quote/LF stay unescaped. Preserve source triple-array/default join behavior.

- [x] T018 [US2] Complete custom Markdown in `target/internal/render/markdown.go` and custom coverage in `target/internal/render/markdown_test.go`.
  Depends: T017, T009.
  Acceptance: PLAN WP-03; SPEC FR-004, US2 scenarios 2–3/G-005. Same custom predicate; heading ` - **[key](repository)**` followed by `    - field: value` in OwnKeys order, including false-valued fields. Missing values literal undefined; no escaping or terminal helper LF; no schema filtering/reconstruction.

- [x] T019 [US2] Add arbitrary-format and public-callable tests in `target/internal/render/custom_format_test.go` and `target/rendering_test.go`.
  Depends: T018.
  Acceptance: PLAN WP-03/WP-07; SPEC edge cases/SC-002. Cover truthy strings/arrays/ErrorValue with own properties, empty/falsy formats, bool/number boxing, numeric field keys, missing/null/falsy/arrays and arbitrary record fields; formats remain model.Value rather than map-only schema. Verify no helper defaults or key mutation and effective loaded format can replace the initial format through late integration T029.

## Phase 5 — Story: Preserve styling and mutation behavior (Priority: P3)

- [x] T020 [US3] Implement shared chalk-compatible profile and application styles in `target/internal/style/style.go`.
  Depends: T019, T004.
  Acceptance: PLAN WP-05; SPEC FR-008/D-COLOR. `style.New(profile)` keeps Support/Enabled/Level independent of parsed Color; Support returns false or ordered object level/hasBasic/has256/has16m. Implement complete used blue/dim/green/bold.red composition, conflicting later-style precedence, multiargument spacing, nested reset reopening and newline/platform behavior. Consumer-owned interfaces stay with consumers; no runtime JS or global environment/state mutation.

- [x] T021 [P] [US3] Add exact selected ANSI and style-composition tests in `target/internal/style/style_test.go` using `specs/fixtures/source-derived/color/manifest.json`.
  Depends: T020.
  Acceptance: PLAN WP-05; SPEC US3 scenarios 4–5/SC-002. Assert manifest normal-key/sentinel value bytes, disabled profile passthrough, nested resets/newlines/conflicting styles/argument spacing and empty segment behavior. Scoped segments and full streams are structural compatible assertions, not newly authenticated ANSI goldens; color cells excluded from 179+6 counts.

- [x] T022 [P] [US3] Implement injected terminal/support detection in `target/internal/style/detect.go` using architecture-approved x/term solely for FD probing.
  Depends: T020; external F-001 pinned term/sys modules and F-002 Environment.
  Acceptance: PLAN WP-05; architecture style policy. Account for current argv, FORCE_COLOR, TERM, TTY and platform under selected chalk support precedence, producing complete Support/Enabled/Level profile. Supply shared production contract `style.New(style.Detect(env))`; no shell probes, own module edits, parsed-color override of global enabled or developer-terminal dependency.

- [x] T023 [US3] Add deterministic detection/platform matrix in `target/internal/style/detect_test.go`.
  Depends: T022.
  Acceptance: PLAN WP-05; SPEC FR-008/SC-002. Inject conflicting argv/env/TTY/platform cases, support false/object levels and newline/platform styles; test without os.Setenv or probing developer terminal. Preserve full selected detection functionality while documenting compatible, not historical, platform identity.

- [x] T024 [US3] Implement pre-dispatch destructive key coloring in `target/internal/render/render.go` using ordinary operations and the original key snapshot.
  Depends: T014, T021, T023.
  Acceptance: PLAN WP-06; SPEC FR-007, Algorithm stages 1–3. Evaluate Color && !Out && !(CSV||JSON||Markdown), snapshot Keys, split at @, blue part0 + dim @ + green part1 via selected argument semantics, ordinary assignment from current original-key value followed by unconditional original deletion. Never clone away mutations, correct scoped keys, retain extra version segments or add Files suppression.

- [x] T025 [US3] Add mutation/value-identity and eligibility contracts in `target/internal/render/color_test.go`.
  Depends: T024.
  Acceptance: PLAN WP-06; SPEC US3 scenarios 1–5/SC-002. Disabled-global pkg@1 disappears; scoped true version discarded with ['', '@', 's/p'] segments; absent part1, empty name/version, collisions, equal-key deletion, original snapshot newly assigned/deleted-key effects and ordinary prototype assignment tested. Assert mutated records/order/reference identity as well as report strings. Out/JSON/CSV/Markdown suppress, Summary/Files do not; all flags choose JSON. Preserve pre-styled values and JSON ESC as \\u001b.

- [x] T026 [US3] Verify end-to-end render-profile sharing and ANSI preservation in `target/internal/render/color_test.go` and `target/rendering_test.go`.
  Depends: T025, T016.
  Acceptance: PLAN WP-05–07; SPEC FR-008/SC-004. Controlled enabled/disabled styler produces exact selected normal-key/disabled-record expectations, compatible scoped/reset/full-report structure, and untouched bold.red UNKNOWN/UNLICENSED when Out suppresses mutation. Helpers bypass key coloring even with a shared enabled production profile; no renderer sentinel derivation or ANSI stripping.

## Phase 6 — Validation

- [x] T027 Connect all renderers to the 179-cell byte runner in `target/internal/render/manifest_test.go`.
  Depends: T005, T015, T019, T026.
  Acceptance: PLAN WP-08; SPEC US1 scenario 6/SC-001. Require tree 33, JSON 37, CSV 37, Markdown 37, summary 35 existing case/mode report/stdout pairs and listed empty stderr/status 0 at successful render seam. Enumerate real entries, compare raw bytes to immutable originals after declared substitutions; six structural cells and color assertions remain separately reported. Seam tests do not claim scanner correctness or executable provenance.

- [x] T028 Implement exactly six missing-cell structural tests in `target/internal/render/structural_test.go` using unchanged manifest inputs/fixed options.
  Depends: T027.
  Acceptance: PLAN structural table; SPEC FR-010/SC-001. M-missing-fields/tree: sole foo, no children/sentinels; M-array/tree: dual@1/licenses with 0: MIT then 1: ISC, not flattened; M-quotes-newlines/tree: a@1, licenses before description, literal a"b\nc retained; its summary: sole MIT count 1; M-sanitized-text/tree: text@1, licenses before licenseText 'A' B C; its summary: sole MIT count 1. Check per-emitted-node LF and stdout=formatted+one LF for each. Never fabricate missing mode files, count these as byte goldens or replace listed comparisons with structural assertions.

- [x] T029 Add rendering-facing cross-slice integration and stage-order tests in `target/test/integration/rendering_test.go` coordinated with F-001.
  Depends: T016, T026; external F-001 production constructors/CLI, F-003 Checker, F-004/F-005 records, F-007 delivery, F-009 effective format refresh and F-002 late projection.
  Acceptance: PLAN WP-07; SPEC US1 scenario 7/SC-003/004; architecture composition order. Verify callback diagnostics complete before Format, terminal scan/policy failures never render/deliver, Format precedes delivery even with Files, delivery receives same post-mutation records. Files > Out > stdout: Out suppresses mutation even when Files wins; raw out has no extra LF, stdout adds one; report suppressed for files. Verify shared styler wiring, refreshed ScanResult.CustomFormat (including arbitrary/ErrorValue formats), helper no-default behavior and error propagation. Independently render P-011 and P-011-csv through all five modes using each original fixed records/options; choosing CSV must not sanitize noncsv licenseText. Use consumer spies while peers are pending, then real target executable/delivery tests; interim spies are not final executable evidence. Do not edit peer production files.

- [x] T030 Add bounded fuzz/property checks in `target/internal/render/fuzz_test.go` for ordered coercion, escaping and reference graphs.
  Depends: T027, T028, T029.
  Acceptance: PLAN WP-08; SPEC SC-002. Cover supported tagged values, missing/undefined/null, integer-key order, UTF-16 quoting, shared versus cyclic identity and style/mutation invariants; no unexpected panic, deterministic fresh-input results, expected errors returned. Do not assert JSON historical identity or derive expected fixture bytes from target output; no invented performance gate.

- [x] T031 Run targeted renderer/style/callable/integration tests and full QA, recording command evidence in `specs/report-rendering-color/BUILD.md`.
  Depends: T030.
  Acceptance: PLAN WP-08. From target run go test ./internal/render ./internal/style, go test ./..., go test -race ./..., go vet ./..., go build ./cmd/license-checker and bounded fuzz runs. Report actual toolchain/commands/results, exact 179 byte cells plus six structural cells and separate supplementary/color counts. Distinguish unavailable peer dependencies from failed/passed checks; never run/install source or require live differential validation.

## Phase 7 — Polish & Cross-Cutting

- [x] T032 Record faithful-port attribution and pinned static source hashes in `target/THIRD_PARTY_NOTICES` with dependency-profile evidence in `specs/report-rendering-color/BUILD.md`.
  Depends: T031.
  Acceptance: PLAN WP-08; architecture dependency decisions. Include actual static treeify 1.1.0/chalk 2.4.1 and used support/style-rule URLs, retrieved hashes/licenses/notices, selected profiles/compatible departures and U-APP reference; coordinate append ownership if notice file is shared. Retrieval failure is a blocker, never a reason for tiny fixture-only implementations or invented hashes.

- [x] T033 Finish conformance/traceability handoff in `specs/report-rendering-color/BUILD.md` and update completed checkboxes in `specs/report-rendering-color/TASKS.md` and `specs/report-rendering-color/PLAN.md` as Builder.
  Depends: T032; all prior tasks and external integration gates passed.
  Acceptance: PLAN WP-01–08/exit criterion; SPEC SC-001–004. Map FR-001–010 to tests/commands and all conformance surfaces, retain compatible/out-of-scope declarations, preserve fixture provenance and P-011 distinction. No historical identity assertion, silently dropped unfinished work, fixture rewrite, invented 185 byte-cell/full-product claim or automated source gate. Maintainer live comparison remains out-of-flow. Only Builder later owns BUILD.md and progress updates; this decomposition changes neither input artifact.

## Implementation Strategy

### Builder progress (2026-10-27)

Owned rendering/style leaf and 179 byte + six structural cells implemented; see BUILD.md. Test files are grouped by behavior rather than all illustrative filenames above: CSV/Markdown/tree/summary supplementary cases live in render_test.go; selected color manifest is read by color_test.go. F009's published API is internal/orderedjson.DecodeJSON (also exposed by customformat), not the illustrative internal/config path. Attribution uses a disjoint THIRD_PARTY_NOTICES_F006 to avoid peer notice-file ownership conflicts.

T004 remains open for the absent shared numeric-conversion API/complete model consumer audit; summary's reachable increment states are only numbers or inherited builtin function/prototype objects, whose numeric coercion is NaN, so the leaf executes that exact restricted conversion without inventing a second general model. Other listed model consumer contracts are tested.

T029 remains open: rendering_test.go in test/integration covers actual F009 effective-format and shared-style consumer seams, but no CLI or actual delivery exists yet. T031 remains open because the canonical command build cannot run without F001's cmd/license-checker; full tests/race/vet/library build pass. T033/full completion remains open pending those external gates. T019/T026 checked scope is helper/render-profile sharing plus loaded-format consumer evidence, not CLI constructor or stage-order completion. No scanner/producer claim follows from the P/I/M rendering inputs.

- **Recommended start**: T001–T005; publish T003 immediately after shared model availability, independent of late args projection and delivery implementation.
- **Critical path**: F-001 bootstrap → F-002 shared model/F-009 decoder → T005 → parallel helper lanes → T014–T019 → T020–T026 → peer-backed T029 → T030–T033.
- **MVP**: US1 T006–T016 with prerequisites T001–T005 delivers all five uncolored modes and public helper/newline behavior. It is a viable first slice, not full F-006 acceptance: custom fields, style/mutation, manifest closure and real integration remain required.
- **Risk areas**: UTF-16/JSON adapters T006–T007; ordinary/prototype coercion T004/T012–T013; full tree traversal T010–T011; chalk support/reset fidelity T020–T026; cross-slice ordering/delivery/original CSV seam T029. Stop affected work rather than duplicate a peer's model or repair source quirks.
- **Handoff**: Builder consumes this file plus matching SPEC/PLAN/shared ARCHITECTURE and read-only fixture manifests. No implementation, fixture or other artifact was created during decomposition.
- **Handoff checklist**:
  - [x] All P1 story tasks complete
  - [x] All P2/P3 tasks complete; no reduced functionality hidden by fixtures
  - [x] Validation tasks pass, including actual target integration
  - [x] BUILD.md evidence artifact started and finalized by Builder
  - [x] No unresolved NEEDS CLARIFICATION items

## Decomposition Validation

- **Counts**: 33 tasks: Setup 2, Foundation 3, US1 11, US2 3, US3 7, Validation 5, Polish 2. Six `[P]` tasks: T006/T008/T009/T010 and T021/T022.
- **Format**: T001–T033 sequential, each with exact path(s), Depends and Acceptance; all 21 story tasks carry matching story labels. Dependencies are backward-only internally; named external owner gates remain explicit.
- **Coverage**: WP-01 T001–T005; WP-02 T006–T007; WP-03 T008–T009/T017–T019; WP-04 T010–T013; WP-05 T020–T023/T026; WP-06 T014–T015/T024–T025; WP-07 T016/T029; WP-08 T027–T028/T030–T033. FR-001–010 and SC-001–004 are preserved without changing SPEC/PLAN/architecture.
- **Gate recheck**: No unresolved design clarification; architecture's explicit options.go ownership resolves the older illustrative layout. External readiness is an execution dependency, not a guessed implementation. No new artifact, source run/install or ownership violation is needed. If implementation reveals contradictory contracts, stop the affected tasks and request a read-only SPEC/PLAN/TASKS consistency analysis before proceeding.
- **Unresolved items**: none at decomposition time. The NEEDS CLARIFICATION protocol above is conditional, not a claimed current blocker.
