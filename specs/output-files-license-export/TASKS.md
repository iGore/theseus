# Implementation Tasks: Output Files and License Export (F-007)

**2026-10-27 integration checkpoint:** T013/T017/T025–T028 now verified by actual
c.output facade and public/binary tests; see latest BUILD checkpoint. Earlier
absent-Checker/CLI paragraphs below are historical, not current blockers.
Selected-color executable tests are in export_color_test.go; canonical full
QA/discovery pass. Final T029/T030 remains unchecked.

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [../ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full F-007 only; consume other slices without taking their file ownership.

Acceptance is **static-compat-v1**: exact committed source-derived fixture bytes plus complete structural behavior, not authenticated historical parity. Never install/run source or generate expectations from target output. Historical live differential testing is manual, out of flow, and not a gate. Preserve unsanitized paths, cwd reads, sequential operations and partial effects; no containment, sanitization, transactional writes or rollback.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 30 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 5 |
| Story phases | 3 (15 tasks) |
| Validation | 6 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 6 |
| MVP scope (P1 stories) | 5 story tasks; T001–T012 including prerequisites |

Per-story counts: US1/P1 = 5; US2/P2 = 6; US3/P3 = 4. Shared export mechanics belong in Foundation because US1 Files precedence invokes export; this does not defer P1 behind a P2 story phase.

## Dependency Graph

```text
External F-001 sole go.mod/go.sum bootstrap -> F-002 model foundation
  -> T001 -> T002 (publish sole DeliveryOptions carrier immediately)
       -> external F-002 late args projection (+ F-006 early render carrier)
       -> later F-001 wiring; NOT prerequisites of T003–T007
T002 + F-003 IO/path + F-008 fault/event contracts
  -> T003 -> T004 -> T005 -> T006 -> T007
  -> T008 -> T009 -> T010 -> T011 -> T012                    US1/P1
  -> T013 -> {T014[P], T015[P], T016[P]} -> T017 -> T018     US2/P2
  -> T019 -> {T020[P], T021[P], T022[P]}                    US3/P3
  -> T023 -> T024 -> T025 -> T026 -> T027 -> T028
  -> T029 -> T030
```

Additional external gates: T013 requires F-003 Checker construction; T024 requires F-006 rendering and F-009 ordered decoding; T025–T028 require F-001 integration and the composed F-002/F-003/F-006/F-008 seams. External gates are owner handoffs, not competing implementation tasks. Do not gate T002 on any of them except the model foundation and module bootstrap.

## Parallelism Guidance

- `[P]` tasks may run concurrently with sibling tasks in their phase, on the separate paths listed.
- Explicit `Depends:` notes include external prerequisites; all must be satisfied.
- Builder may reorder within a phase when dependencies allow, but must not skip phases. T002's early handoff must occur before waiting for Foundation adapters.
- F-001 alone edits module files, CLI wiring and executable integration tests; F-003 alone edits Checker construction and shared IO/path. F-008 alone defines/formats diagnostic events. Coordinate their work, do not edit their files from this slice.

## Task Format Rules

Every execution task is `- [ ] Tnnn [P] [USN] Description with exact file path`, with `[P]` only for parallel-safe tasks and `[USN]` only in story phases. Each has `Depends:` and `Acceptance:` notes. Handoff checklist items are not execution tasks.

## Phase 1 — Setup

- [x] T001 Declare only `deliver.DeliveryOptions struct { Files, Out model.Value }` in `target/internal/deliver/options.go`, importing model only, without constructors or IO.
  Depends: external F-001 early `target/go.mod`/`target/go.sum` bootstrap (module theseus.local/licensechecker, go 1.26.0 and architecture pins); external F-002 `target/model/value.go` foundation only.
  Acceptance: PLAN WP-0; SPEC FR-001; ARCHITECTURE §3 definitive bootstrap/carrier ownership. F-007 is the sole writer; no model/args duplicate or reverse imports.

- [x] T002 Add carrier-only compilation/raw-value tests in `target/internal/deliver/options_test.go` and publish the `target/internal/deliver/options.go` contract immediately to F-002 and F-001.
  Depends: T001.
  Acceptance: PLAN WP-0 exit; zero Values remain Undefined and false/null/string values unchanged; carrier compiles without IO/path, diagnostics, Checker, renderer or args projection. F-002's late `target/internal/args/inputs.go` consumes this exact type; no module edits by F-007.

## Phase 2 — Foundation

- [x] T003 Implement `deliver.New(fs,stdout,diagnostics,cwd)` and Writer state/narrow consumer interfaces in `target/internal/deliver/deliver.go` using Stat/ReadFile/MkdirAll/WriteFile and the F-008 sink contract.
  Depends: T002; external F-002 ordered model/truthiness, F-003 fileio/nodepath and F-008 model.Fault/diagnostic event contracts.
  Acceptance: PLAN WP-1; ARCHITECTURE Stage seams. Context-first IO orchestration, immutable cwd snapshot, constructor without delivery effects, no imports of args/cli/root/render/scanner. Reconcile any shared signature conflict through F-001 before proceeding.

- [x] T004 Add operation-recording filesystem, sink and writer spies with configurable stat/read/mkdir/write errors and partial/truncated writes in `target/internal/deliver/deliver_test.go` (consolidated from helpers_test.go).
  Depends: T003.
  Acceptance: PLAN WP-1; SPEC FR-006/SC-004. Spies expose operation order, paths, modes, stored bytes and effects; permission-dependent OS failures are not the sole failure oracle.

- [x] T005 Implement initial mkdir, ordered key traversal, licenseFile truthiness/stat and raw-byte export in `target/internal/deliver/export.go`.
  Depends: T004.
  Acceptance: PLAN WP-2; SPEC FR-003/005, algorithm 5–7. Mkdir outDir before obtaining keys, stat follows links; successful read occurs before destination-parent mkdir; full key plus -LICENSE.txt is joined with F-003 nodepath and resolved against snapshot cwd, never scan root.

- [x] T006 Complete missing events, terminal faults and cancellation between export operations in `target/internal/deliver/export.go`.
  Depends: T005.
  Acceptance: PLAN WP-1/2; SPEC FR-004/006, algorithm 8–9. Falsy licenseFile/every stat failure emits the F-008 missing event and continues; cancellation checked separately never becomes a warning. Read-after-stat, mkdir/write errors stop without retry/cleanup/rollback, preserve causes via model.Fault and earlier/current partial effects. No licenseText/NOTICE fallback.

- [x] T007 Add constructor isolation and fundamental export operation-trace tests in `target/internal/deliver/structural_test.go` and `deliver_test.go` (consolidated foundation tests).
  Depends: T006.
  Acceptance: PLAN WP-1/2 exits; SPEC FR-003–006. Initial mkdir failure touches no record; empty export creates outDir; read precedes destination mkdir/write; modes are 0777/0666 through spies, independent Writers do not share mutable cwd/state.

## Phase 3 — Story: Deliver the selected report (Priority: P1)

- [x] T008 [US1] Implement `(*Writer).Deliver(context.Context,string,*model.Object,DeliveryOptions) error` destination selection and report writes in `target/internal/deliver/deliver.go`.
  Depends: T007.
  Acceptance: PLAN WP-3; SPEC FR-001/002, US1.1/2/4. First model.Truthy(Files), else model.Truthy(Out), else stdout; Files calls export and ignores Out. Report parent mkdir then UTF-8 bytes unchanged; stdout adds exactly 0A and propagates write/short-write failures without rollback.

- [x] T009 [US1] Test four destination combinations and raw Value truthiness in `target/internal/deliver/deliver_test.go`.
  Depends: T008.
  Acceptance: PLAN WP-3; SPEC US1.4/FR-001. Include absent/Undefined, null, false, zero, NaN, empty string and valid truthy path options without bool-only coercion; exactly one branch, successful Files has no report stdout, ignored Out neither created nor overwritten even when invalid/unwritable.

- [x] T010 [US1] Test report byte preservation, recursive parent creation and overwrite in `target/internal/deliver/deliver_test.go` and `structural_test.go` (consolidated report byte tests).
  Depends: T009.
  Acceptance: PLAN WP-3; SPEC US1.1/2/FR-002. Empty string, embedded LF/CRLF, CSV without ending and formatted {}\n produce exact unchanged file bytes versus stdout bytes plus one LF; overwrite truncates stale tails and does not chmod existing files.

- [x] T011 [US1] Test report mkdir/write and stdout error/short-write effects in `target/internal/deliver/deliver_test.go` and `structural_test.go` (consolidated failure tests).
  Depends: T010.
  Acceptance: PLAN WP-3; SPEC FR-006/SC-004. Inject failures deterministically, preserve partial/truncated bytes and prior parents; assert Fault kind/stage/operation/path/cause and errors.Is/As, not fabricated historical errno/stack text; no fallback destination.

- [x] T012 [US1] Add delivery seam tests/scenarios for F-001 integration in `target/internal/deliver/pipeline_contract_test.go`.
  Depends: T011.
  Acceptance: PLAN WP-6; SPEC US1.3/SC-002. Handoff mandates renderer completion before Deliver, render failure before even initial mkdir/stat/export/write and terminal scan/policy before render. Keep production orchestration and `target/test/integration/delivery_test.go` edits with F-001; package tests alone do not claim executable integration.

## Phase 4 — Story: Export original license files (Priority: P2)

- [x] T013 [US2] Implement the thin Checker `AsFiles(ctx,records,outDir) error` facade in `target/export.go` forwarding to the shared export engine without scanning/rendering/defaulting.
  Depends: T012; external F-003 Checker construction/collaborator handoff.
  Acceptance: PLAN WP-4; SPEC scope/US2.4/FR-003. F-003 alone changes `target/checker.go` construction/storage as needed; no second Checker definition, root imports from internal packages or independent constructor edits.

- [x] T014 [P] [US2] Add binary copy/overwrite/scoped-name and empty-export tests in `target/internal/deliver/deliver_test.go` and `structural_test.go` (consolidated export tests).
  Depends: T013.
  Acceptance: PLAN WP-2; SPEC US2.1/2/4. Exact NUL/FF/CRLF bytes including 00 FF 0D 0A 41 survive, no UTF-8/text conversion or appended LF, old tails removed, nested @scope path created and empty export has no license writes/warnings.

- [x] T015 [P] [US2] Add cwd, symlink and sandboxed unsanitized path tests in `target/internal/deliver/deliver_test.go` and `structural_test.go` (consolidated path tests).
  Depends: T013.
  Acceptance: PLAN WP-2; SPEC US2.3/FR-005/SC-004. Different cwd/scan-root LICENSE contents prove cwd source; live symlink copies target bytes, dangling link warns. `sandbox/licenses` plus ../escape@1 writes sandbox/escape@1-LICENSE.txt; supplied post-color keys are not repaired. Existing directory no-op and parent-file conflict use temporary real FS; never chdir globally.

- [x] T016 [P] [US2] Test canonical-integer and insertion-order traversal in `target/internal/deliver/deliver_test.go` (consolidated order tests).
  Depends: T013.
  Acceptance: PLAN WP-2; SPEC FR-003/Output Contract. Object.Keys canonical integer keys enumerate numerically before ordinary keys (including 01/-0/4294967295); ordinary insertion and delete/reinsert order survive, no map iteration/new sort, full post-render keys feed destinations.

- [x] T017 [US2] Add external-package callable export tests in `target/export_test.go`.
  Depends: T014, T015, T016.
  Acceptance: PLAN WP-4; SPEC US2.1–4. External callers construct public ordered model records; AsFiles works without scan/renderer/defaults, empty records create directory, binary bytes survive and missing warnings use configured stderr; constructor itself has no export effects.

- [x] T018 [US2] Add scoped export-manifest byte acceptance in `target/internal/deliver/fixtures_test.go` (consolidated fixture tests; executable status remains T026).
  Depends: T017.
  Acceptance: PLAN WP-5; SPEC US2.5/SC-003/SA-010. Read `specs/fixtures/source-derived/exports/manifest.json` and both referenced binary files; substitute CASE/DEST/IGNORED as specified, assert length 10 and hex 22 72 61 77 22 0D 0A 00 FF 0A, destination equals input AND committed expected bytes; Files wins, ignored Out absent, streams empty. Status 0 also requires F-001 executable validation in T026.

## Phase 5 — Story: Preserve partial success and missing-file diagnostics (Priority: P3)

- [x] T019 [US3] Add sink integration assertions in `target/internal/deliver/deliver_test.go` and `structural_test.go` using the real F-008 logger and shared export engine.
  Depends: T018; external F-008 missing-event formatting.
  Acceptance: PLAN WP-2/6; SPEC US3.1/FR-004. a lacking path and b nonexistent warn exactly in enumeration order before copying c; literal formatting exists only in diagnostic, never private delivery formatter, no placeholder/licenseText/NOTICE substitution.

- [x] T020 [P] [US3] Add missing-export fixture and all stat-failure/missing-value tests in `target/internal/deliver/fixtures_test.go`, `deliver_test.go` and `structural_test.go`.
  Depends: T019.
  Acceptance: PLAN WP-2/5; SPEC US3.1/3. Traverse `specs/fixtures/source-derived/diagnostics/D-missing-export/manifest.json`, compare immutable stdout/stderr bytes without trimming; absent/falsy path, dangling symlink and injected stat errors warn/continue, no fabricated file. CLI status 0 is verified by T026, not inferred from helper success alone.

- [x] T021 [P] [US3] Add ordered later read/mkdir/write failure and partial-current-file tests in `target/internal/deliver/deliver_test.go` and `structural_test.go`.
  Depends: T019.
  Acceptance: PLAN WP-2; SPEC US3.2/FR-006/SC-004. Earlier directories/copies remain; later records untouched; successful stat then failed read (including directory as source) is terminal, never missing warning. Later parent mkdir and partial/truncating write failures retain their effects; assert exact trace and 0777/0666 modes, no retry or cleanup.

- [x] T022 [P] [US3] Add before/between-operation cancellation tests in `target/internal/deliver/deliver_test.go`.
  Depends: T019.
  Acceptance: PLAN WP-1; ARCHITECTURE §2/§3 Fault contracts. Typed Cancelled fault wraps context cause, prevents subsequent operation and preserves completed effects; cancellation is never swallowed as missing-file stat failure or converted to a warning.

## Phase 6 — Validation

- [x] T023 Implement manifest-driven immutable report-delivery tests in `target/internal/deliver/fixtures_test.go`.
  Depends: T020, T021, T022.
  Acceptance: PLAN WP-5; SPEC US1.5/SC-003. Traverse every applicable listed cell in `specs/fixtures/source-derived/manifest.json` and coverage.json, verify original tokenized lengths/SHA256, consistently substitute ROOT in copied inputs/expectations; injected .report -> Out equals whole .report, stdout equals paired .stdout and independently report+0A. Preserve default/custom/component, missing/private/file-only/uncommon-license cells. Missing paths/skipped applicable cells fail with inventory; no trim/sort/CRLF conversion/ANSI stripping/regeneration.

- [x] T024 Add composed real-renderer fixture tests in `target/internal/deliver/fixtures_test.go` (consolidated fixture tests).
  Depends: T023; external F-006 renderer and F-009 ordered decoder where fixture inputs require it.
  Acceptance: PLAN WP-5; SPEC SC-002/003. Real F-006 formatting feeds delivery against the same applicable goldens and variants; distinguish injected-string delivery checks from composed renderer evidence. Assert file endings unchanged and stdout JSON/Markdown/nonempty tree/summary two terminal LFs, CSV one, empty tree/summary one.

- [x] T025 Coordinate F-001-owned five-mode × four-destination ordering tests in `target/test/integration/delivery_test.go` using F-007 package spies/scenarios from `target/internal/deliver/pipeline_contract_test.go`.
  Depends: T024; external F-001 composition, F-002 late args views, F-003 scan outcomes, F-006 rendering and F-008 diagnostics.
  Acceptance: PLAN WP-6; SPEC FR-001/SC-002/004. F-001 writes/reconciles wiring and integration tests; verify JSON/CSV/Markdown/summary/tree × neither/Files/Out/both, renderer-before-delivery and zero delivery effects on render failure, terminal scan/policy prevents both stages. Do not omit full functionality because fixture matrix is compact.

- [x] T026 Coordinate executable byte/status and diagnostic checks with F-001 in `target/test/integration/delivery_test.go` and retain F-007 fixture assertions in `target/internal/deliver/export_fixtures_test.go`.
  Depends: T025.
  Acceptance: PLAN WP-5/6; SPEC SC-001–004. All listed report stderr/status cells, 10-byte scoped export with ignored Out absent/empty streams/status 0 and D-missing-export exact streams/status 0 pass. Delivery failure is fatal status 1 without Found error; CallbackErr diagnostics precede rendering yet successful delivery returns 0; emitted policy event not repeated; independent debug stdout is not suppressed report output.

- [x] T027 Add selected post-render key-mutation checks in `target/internal/deliver/color_contract_test.go` and hand equivalent executable assertions to F-001's `target/test/integration/delivery_test.go`.
  Depends: T026; external F-006 color/manifest.json support.
  Acceptance: PLAN WP-6; SPEC edge cases/FR-005. Export receives same mutated object; Files alone does not disable eligible mutation, truthy Out suppresses mutation even when Files wins. Consume selected `specs/fixtures/source-derived/color/manifest.json` assertions without repair/new blanket full styled-filename parity claim.

- [x] T028 Run whole-module checks from `target/go.mod` against all delivery/facade tests and F-001-owned `target/test/integration/delivery_test.go`, handing results to Builder for its later evidence record.
  Depends: T027; external F-001 completed production integration.
  Acceptance: PLAN WP-6; ARCHITECTURE §2. From target run go test ./..., go test -race ./..., go vet ./..., go build ./cmd/license-checker; record actual toolchain, commands/results and fixture inventory in Builder-owned `specs/output-files-license-export/BUILD.md` during implementation, not decomposition. Missing APIs/fixtures are blockers, not permission to narrow scope; never restore staged target deletions or execute source.

## Phase 7 — Polish & Cross-Cutting

- [x] T029 Review package/API comments and error consistency in `target/internal/deliver/deliver.go`, `target/internal/deliver/export.go` and `target/export.go` without behavior changes.
  Depends: T028.
  Acceptance: PLAN WP-1–6; SPEC Conformance Matrix. Document cwd/raw bytes/partial effects and ownership; remove accidental duplicate diagnostic formatting/import cycles or state leaks. Preserve native category/cause/path, no fake Node stack, no security hardening or new dependency.

- [x] T030 Audit F-007 acceptance coverage in `target/internal/deliver/fixtures_test.go` and `target/internal/deliver/partial_effects_test.go` and hand completed checklist/evidence to the Builder and F-001 integration owner.
  Depends: T029; all prior tasks.
  Acceptance: PLAN WP-0–6 exits; SPEC FR-001–006/SC-001–004. Re-run relevant checks after polish, account for every applicable immutable cell plus all structural cases, preserve static-compat-v1/provenance limits and early carrier ownership. Builder alone later updates PLAN/TASKS execution checkboxes and BUILD evidence; this task does not authorize Decomposer to modify another artifact.

## Implementation Strategy

### Builder execution update — 2026-10-27

Leaf delivery work is implemented and tested; tests are consolidated on the explicit paths above rather than one file per scenario. T014–T024 were exercised against `Writer.AsFiles` independently while T013/T017 await F-003 Checker construction; their earlier facade scheduling dependency is not treated as behavioral evidence. Current shared IO uses context-aware `MkdirAll(ctx,path)`/`WriteFile(ctx,path,bytes)`, with 0777/0666 owned by the fileio adapter, not extra permission parameters. Adapter permission tests remain in F-003-owned fileio tests; delivery verifies overwrite retains permissions.

T013/T017 remain open: `target/checker.go` was absent at handoff, so no second Checker or guessed field was introduced. F-003 should store `*deliver.Writer` (or an AsFiles-compatible collaborator) and expose its exact field to F-007 for the thin root method. T025–T028 remain open pending F-001 executable lifecycle; T027 has leaf color-manifest tests in fixtures_test.go, but executable assertions remain open. T029/T030 remain open as final cross-slice acceptance gates. All current module tests/race/vet/library builds pass; `go build ./cmd/license-checker` fails because F-001 has not yet created that directory. Detailed evidence and remaining scope are in BUILD.md. No fixture or git/staged state was modified.

- **Recommended start**: F-001 module bootstrap, F-002 model foundation, then T001–T002 immediately; release carrier before waiting for IO or full delivery implementation.
- **Critical path**: T001 → T002 → T003–T012 → T013 → T014/T015/T016 → T017–T019 → T020/T021/T022 → T023–T030. Late args projection/wiring never gates the export engine.
- **Risk areas**: shared contract reconciliation (T003/T013/T025), source-order/path quirks (T005/T015/T016), stat versus cancellation and nontransactional writes (T006/T021/T022), complete immutable manifest coverage (T018/T020/T023–T027).
- **MVP**: T001–T012 deliver P1's independently testable first slice, including Files-over-Out via the shared export foundation. Full P1 acceptance still requires the report fixtures and composed CLI gates T023–T028; MVP is not release completion.
- **Handoff checklist**:
  - All P1 story tasks complete.
  - Validation phase passes, including F-001-owned executable evidence.
  - Builder has started its BUILD.md evidence artifact.
  - No unresolved NEEDS CLARIFICATION items.

## Workflow Gates and Format Validation

- Inspection found no `.specify/extensions.yml`, repository `memory/constitution.md`, or `/memory/constitution.md`; no executable before_tasks/after_tasks hooks to surface. No setup/agent-context update scripts matched under `.specify/` or `.opencode/`; none ran.
- Context7 actively queried `/golang/go/go1.26.7` on 2026-10-26 for file delivery semantics; returned os.WriteFile creates with supplied permissions or truncates existing files before writing. This supports the already mandated stdlib/nontransactional choice; no architecture change or new library. Other mode/path/partial-effect requirements remain mandatory architecture contracts, not assertions inferred from unrelated documentation results.
- Format validation: 30 sequential execution IDs T001–T030, each unchecked with exact target path, Depends and Acceptance. Story phases exclusively use matching US1/US2/US3 labels. Six parallel tasks: T014–T016 and T020–T022, each on distinct files. No stage-owned output other than this TASKS.md is produced.
- Final gate recheck: architecture/spec/plan unchanged; no historical parity/source-run gate, silent scope reduction or new security policy. **Unresolved items: none.** Q4 grants no hardening; B-001 remains waived, not authenticated. Missing delivered shared contracts must stop affected tasks and route to F-001, not trigger invented replacements.
- Handoff: Builder consumes this file with SPEC.md, PLAN.md and shared ARCHITECTURE.md. If implementation reveals material inconsistencies, request a read-only SPEC/PLAN/TASKS consistency pass before changing the affected work.
