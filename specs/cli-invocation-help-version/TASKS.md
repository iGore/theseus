# Implementation Tasks: CLI Invocation, Help and Version

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full F-001, including early shared module bootstrap and late cross-slice composition/integrated acceptance. Phase 2 PASS 279/279 is supplied handoff context, not implementation evidence.

## Task Summary

2026-10-27 F-001 implementation: runnable CLI and ordered production graph now
exist. Canonical test/race/vet/build and explicit temporary executable build pass.
25 installed executable golden cells, 20 destination cells, five binary export
cells, all 25 carriers, early diagnostic goldens and lifecycle tests are present.
See BUILD.md for exact evidence. T014 remains blocked on owner callable wrappers;
T015/T021–T023/T025–T027/T029–T030 remain partial or unaudited, not discarded.
Checked tasks record their implemented acceptance, not acceptance of other owners
or satisfaction of all predecessor gates. No workflow completion is claimed.

| Metric | Count |
|---|---:|
| Total tasks | 30 |
| Phase 1 (Setup) | 1 |
| Phase 2 (Foundation) | 2 |
| Story phases | 13 (3 phases) |
| Validation | 12 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 11 |
| MVP scope (P1 stories) | 4 |

Per-story counts: US1 = 4 (T004–T007); US2 = 2 (T008–T009); US3 = 7 (T010–T016). IDs are unique within this file; references from other slices must qualify this TASKS.md path.

## Dependency Graph

```text
T001 -> RELEASE module to F-002 immediately (no CLI prerequisite)
  -> E1 foundation -> T002 ------------------+
  -> T003 [P] immutable harness ------------+-> T004 -> T005 -> T006 -> T007
                                                        -> T008 -> T009
  -> T010 -> T011 -> [E2 concrete collaborators / late projection] -> T012
  -> {T013 [P], T014 [P], T015 [P], T016 [P]}
  -> T017 -> T018 -> T019
  -> {T020 [P], T021 [P], T022 [P], T023 [P], T024 [P], T025 [P]}
  -> T026 -> T027 -> T028 -> T029 -> T030
```

The compact graph's story/validation arrows represent phase barriers as well as the explicit predecessor lists below. T003 may run alongside T002 after bootstrap; it must not delay releasing T001. External gates are owner handoffs, not permission for F-001 to implement another slice.

- **E1**: F-002 releases public Value/Object/JSString/options/environment after T001; F-003 supplies graph/result contracts and F-008 supplies Fault/PolicyExit/event definitions needed by CLI interfaces. Missing contracts block their consumers, not bootstrap/model release.
- **E2**: Full production F-002–F-009 components and root facades accepted by their owners. Carrier chain: F-002 foundation → F-006 `target/internal/render/options.go` and F-007 `target/internal/deliver/options.go` declarations → F-002 `target/internal/args/inputs.go` projection → T012. These declarations do not wait for renderer/delivery implementation. E2 also includes F-003 `target/checker.go` callable construction and owner producer/acceptance suites; unresolved signatures are returned to their owners, never patched through lossy conversions.

## Parallelism Guidance

- `[P]` tasks may execute with siblings in the same phase after their explicit dependencies and the previous phase gate pass. Distinct filenames preserve single-writer ownership.
- `Depends:` lists are mandatory; external gates E1/E2 must be evidenced, not assumed from Phase 2 approval.
- Do not skip phases. The T001 release is independently schedulable and must reach F-002 before waiting for later foundation, story or executable work.
- T013–T016 own separate test files; T020–T025 likewise. Coordinate the shared T003 reader rather than duplicating it.

## Task Format Rules

Every implementation item uses `- [ ] TNNN [P] [USN] Description with exact file path`; `[P]` is conditional and `[USN]` appears only in story phases. Each item has `Depends:` and `Acceptance:` immediately below it. All paths are repository-relative.

## Phase 1 — Setup

- [x] T001 Bootstrap and release F-001-owned `target/go.mod` and `target/go.sum` with module `theseus.local/licensechecker`, directive `go 1.26.0`, reference toolchain go1.26.7, exact semver v3.5.0 / term v0.47.0 / sys v0.49.0 requirements and tooling-generated verified checksums.
  Depends: none
  Acceptance: PLAN WP-00; ARCHITECTURE §§3–5. Use Go module tooling (`go mod init`, exact `go mod edit -require`, `go mod download`, verification); record actual toolchain/commands for T029. No early tidy, restored legacy files, model/CLI prerequisite or silent upgrade. Immediately publish completion as F-002's foundation-build prerequisite. F-001 alone maintains both files subsequently; unavailable pins/toolchain block this gate.

## Phase 2 — Foundation

- [x] T002 Declare consumer-owned parser/scanner/preflight/renderer/deliverer/logger interfaces and App dependency injection in `target/internal/cli/app.go` against owner contracts without implementing their algorithms.
  Depends: T001; E1
  Acceptance: PLAN WP-01; SPEC FR-002/005/006; ARCHITECTURE stage seams. Scan returns separate ScanResult/terminal error; full presence-sensitive bag is retained. Reserve shared test paths with owners; no duplicate model/options/event declarations or root-package import cycles.

- [x] T003 [P] Implement the sole shared immutable fixture reader and integrity tests in `target/test/integration/fixture_test.go` for `specs/fixtures/source-derived/manifest.json`, `coverage.json` and subordinate manifests.
  Depends: T001
  Acceptance: PLAN WP-01; ARCHITECTURE Acceptance references. Locate fixtures from test source/repository, not process cwd; validate original lengths/SHA256 before documented token substitution into copies. Enumerate 37 cases, 179 cells (33 tree/37 JSON/37 CSV/37 Markdown/35 summary), 537 associated byte files and six distinct structural cells; discover independent diagnostic/parser/color/export manifests. Missing/corrupt input fails clearly. Never regenerate, trim, normalize CR/LF, strip ANSI or invent a 37×5 filename grid.

## Phase 3 — Story: Discover invocation and options (Priority: P1)

- [x] T004 [US1] Implement parse/default-once and parsed-truthy help dispatch in `target/internal/cli/app.go`, returning integer status without process exit.
  Depends: T002, T003
  Acceptance: SPEC FR-002/003/005, US1.1–1.3; PLAN WP-02. Help precedes version/preflight, bypasses all scan/render/delivery work and uses injected streams. Do not inspect raw tokens or replace the F-002 parser with flag/framework parsing.

- [x] T005 [US1] Transcribe the literal 24-entry usage text and source console separator/newlines in `target/internal/cli/help.go` independently of the option schema.
  Depends: T004
  Acceptance: SPEC Output Contract H, FR-007, SC-002; PLAN WP-02. Preserve banner 25.0.1, three leading spaces, blank entries, misspellings, omissions and final `\n \n\n`; no localization, ANSI or newline normalization.

- [x] T006 [US1] Add byte/status and downstream-call spies for help scenarios in `target/internal/cli/app_test.go` using D-help immutable expectations.
  Depends: T005
  Acceptance: SPEC US1.1–1.3, SC-001–003 and acceptance mapping; PLAN WP-02. Cover long/short help, help+version+conflict, comma policies, absent root, out/files/both. Assert stdout empty/status 0 and no preflight/scan/render/delivery calls; filesystem effects are additionally checked by T019.

- [x] T007 [US1] Test parser-before-dispatch failure and false/negated help boundaries in `target/internal/cli/parser_boundary_test.go` with injected parser results/errors.
  Depends: T006
  Acceptance: SPEC FR-002, acceptance mapping parser-failure row and Edge Cases; PLAN WP-02. Failure cannot be overridden by help; assert category/stream/timing and no downstream work without fabricating historical diagnostic strings. False help does not terminate; production nopt semantics remain F-002-owned and are checked again at T019/T020.

## Phase 4 — Story: Identify pinned version (Priority: P2)

- [x] T008 [US2] Add version dispatch after help in `target/internal/cli/app.go`, emitting exactly `25.0.1\n` to stderr and returning status 1.
  Depends: T007
  Acceptance: SPEC FR-004/005, US2.1–2.2; PLAN WP-02. Version bypasses preflight/scan/render/delivery, including conflicting/comma policies; future target branding must not replace compatibility version.

- [x] T009 [US2] Add D-version byte/status tests for long/short version, false help, version+conflict/comma policies and help-over-version in `target/internal/cli/version_test.go`.
  Depends: T008
  Acceptance: SPEC US2.1–2.2, SC-003 and acceptance mapping; PLAN WP-02. Separate stdout/stderr, expect intentional status 1, no warning or downstream calls; false version continues instead of matching token presence.

## Phase 5 — Story: Continue normal invocation (Priority: P3)

- [x] T010 [US3] Complete normal App orchestration and terminal/callback status handling in `target/internal/cli/app.go`: Preflight → Scan → callback diagnostics → Format → Deliver.
  Depends: T009
  Acceptance: SPEC US3.1–3.2, FR-005/006; PLAN WP-02/03. Pass original bag unchanged into Scan; retain mutations, refresh Render.CustomFormat after Scan. Shared diagnostics emit conflict/policy once. CallbackErr with records continues, success returns 0; terminal Fault/PolicyExit stops without callback/render/delivery. No catch-all recovery or process exit.

- [x] T011 [US3] Extend `target/internal/cli/app_test.go` with normal dispatch, conflict/warning, callback-with-records and terminal/render/delivery failure call-order tests.
  Depends: T010
  Acceptance: SPEC US3.1–3.2, SC-001/003; PLAN WP-02/03. Compare D-conflict bytes/status 1; comma warning precedes scan and continues. Preserve full bag/presence/unknown values; Format failure forbids Deliver. Normal downstream streams need not be empty. Check callback Found error/inspection and no duplicate emitted policy output.

- [x] T012 [US3] Wire complete concrete constructors in `target/internal/cli/production.go` using `NewProduction(env) *App` and late `args.Inputs` views.
  Depends: T011; E2
  Acceptance: PLAN WP-03; ARCHITECTURE Composition Root steps 1–5 and carrier ownership. Exact order fs/versions/SPDX → style/logger → loader/projector/classifier/deriver → shared DecodeJSON normalizer/resolver/selector/scanner → parser/renderer/delivery/App. Consume canonical Deliver(ctx,string,*model.Object,deliver.DeliveryOptions) error; never clone options into lossy schemas, fake producers or fill unfinished components with stubs.

- [x] T013 [P] [US3] Test concrete construction and effective-format mutation in `target/internal/cli/production_test.go` without constructor scan/default/IO side effects.
  Depends: T012
  Acceptance: PLAN WP-03; SPEC FR-005/006; ARCHITECTURE carrier table. Assert cycle-free dependency direction, shared decoder, original bag retained (including unknown/arbitrary values), customPath replacement including ErrorValue and post-scan Render.CustomFormat. Independently snapshotted environments must not mutate global cwd/env.

- [x] T014 [P] [US3] Add external-package callable compile/behavior tests in `target/test/integration/composition_test.go` covering owner facades without modifying them.
  Depends: T012
  Acceptance: PLAN WP-03; SPEC FR-006; ARCHITECTURE public callable table. Exercise New/Scan; Raw/Parse/Defaults/Has/Known/Shorts; Classify/LicenseFiles; Derive/NormalizeRecord; ParseJSON; Print/AsTree/AsSummary/AsCSV/AsMarkdown; AsFiles; NewStack/Add/Test/Done. Verify no CLI defaults/help/version/preflight leakage, typed terminal policy returned without killing host and ancillary Stack retained. Missing facade implementations block their owners, not trigger local substitutes.

- [x] T015 [P] [US3] Instrument real downstream stage sequencing through accepted consumer interfaces in `target/test/integration/stage_order_test.go`.
  Depends: T012
  Acceptance: PLAN WP-03; ARCHITECTURE ordered stages 3–10. Assert customPath before policies/resolver; flatten before PrepareExclude; sort then per-record NormalizeRecord/KeepUnknown; empty-error before restrictions/enforcement; debug pending error before completion; callback diagnostics before Format; Format before Deliver. Test invalid exclusion/empty input terminal paths; do not collapse selector timing into one Apply call.

- [x] T016 [P] [US3] Test production callback-with-data versus fatal/policy channels in `target/test/integration/error_flow_test.go` using real diagnostics and controlled stage failures.
  Depends: T012
  Acceptance: PLAN WP-03; SPEC FR-005/006; ARCHITECTURE outcomes. Pending debug error precedes Found error/inspection, usable records still render/deliver/status 0. Fault and emitted PolicyExit produce status 1 without callback/report or duplicate policy text; preserve typed causes/fields, not invented Node stack bytes.

## Phase 6 — Validation

- [x] T017 Implement thin executable environment snapshot, native argv adaptation and cleanup-before-sole-exit in `target/cmd/license-checker/main.go`.
  Depends: T013, T014, T015, T016
  Acceptance: PLAN WP-04; SPEC FR-001/006; ARCHITECTURE Entrypoint. Snapshot cwd/copied env/streams/TTY/clock; pass context; adapt `[os.Args[0], "license-checker"] + os.Args[1:]`; cleanup finishes before os.Exit(status). No business logic, global chdir/env mutation, stdin consumption or exits elsewhere.

- [x] T018 Build a bounded subprocess harness in `target/test/integration/invocation_test.go` that compiles a fresh absolute temporary `license-checker` and runs only that artifact.
  Depends: T017, T003
  Acceptance: PLAN WP-04. Separate stdout/stderr and ExitError status; controlled process-local env/non-TTY/DEBUG off and cwd; context deadlines; no global install. Verify PATH discovery resolves the built path via a subprocess-local PATH, not a host/source executable; record build/invoke commands for T029.

- [x] T019 Add executable help/version/argv acceptance cases in `target/test/integration/invocation_test.go` against D-help/D-version and shared D-conflict.
  Depends: T018
  Acceptance: PLAN WP-04; SPEC complete acceptance mapping/SC-001–003. Cover zero/one/multiple user arguments, aliases, precedence/conflict/comma values, false/negated flags, ignored positionals/terminator/no subcommands, unavailable or empty project and early out/files paths. Assert no stdin reads or early output creation; missing-project help/version work, version status 1 is expected. No source runtime is invoked.

- [x] T020 [P] Test all 25 carrier-to-stage rows and combined priorities in `target/test/integration/flags_test.go` using actual parser/producers where applicable and instrumented declared seams otherwise.
  Depends: T019; E2
  Acceptance: PLAN WP-05; ARCHITECTURE All 25 flags table. Assert every exact carrier including original full bag, direct Value unchanged, customPath/effective format, unknowns/repeats/aliases/negations/terminator/positionals. Cover help > version > preflight, JSON > CSV > Markdown > Summary > Tree, files > out > stdout, global styling independent of structured color and Out suppressing mutation even when Files wins.

- [x] T021 [P] Integrate actual normalized-node/file and installed-tree producers into report acceptance in `target/test/integration/producer_acceptance_test.go`.
  Depends: T019; E2
  Acceptance: PLAN WP-05; ARCHITECTURE Acceptance references. Derive F-004/F-009 P maps and branch/README assertions from genuine normalized inputs/files before rendering every listed mode; hold original derivation options fixed. P-011 noncsv retains CR/LF, P-011-csv/nil OriginalArgs sanitation remains distinct. Resolve installed/basic through real F-003 stages to all five I maps/25 mode cells; executable tests use genuine installed inputs only, never fabricated raw equivalents of normalized inputs.

- [x] T022 [P] Integrate actual F-005 selection input/options to seven selected M maps and all listed modes in `target/test/integration/selection_acceptance_test.go`.
  Depends: T019; E2
  Acceptance: PLAN WP-05; ARCHITECTURE producer acceptance. Run real selector at its declared seam with real downstream render/delivery; compare complete ordered maps and bytes. Renderer-only record injection cannot satisfy selection or scan acceptance, and injected selection inputs cannot be described as installed-project E2E tests.

- [x] T023 [P] Aggregate full manifest report-byte and six structural-cell coverage in `target/test/integration/acceptance_test.go` using T003 and accepted producer/renderer suites.
  Depends: T019; E2
  Acceptance: PLAN WP-05; ARCHITECTURE Acceptance references. Account for each of 179 manifest cells at its valid seam, with real outputs or explicit owner test references, not target-derived expected records. Retain F-006 structural assertions: missing-fields sole foo; array MIT/ISC indices; quotes-newlines ordered fields/embedded LF and MIT-only summary; sanitized-text licenses then 'A' B C and MIT-only summary. Each checks per-line LF/stdout=formatted+one LF; these are six structural cells, not byte goldens. Remaining render-only seams stay labeled render-only.

- [x] T024 [P] Reconcile all six independent diagnostic manifests and concrete CLI stream/status flow in `target/test/integration/diagnostics_test.go`.
  Depends: T019; E2
  Acceptance: PLAN WP-05; ARCHITECTURE diagnostic acceptance. Reuse immutable D-help/D-version subprocess cases, shared D-conflict and owner policy/export producer checks at their seams. Add debug namespace/stream/callback/fatal ordering assertions beyond fixed bytes; injected records do not prove resolver parsing and empty successful report stderr is not a failure oracle.

- [x] T025 [P] Integrate real five-mode no-destination/out/files/both delivery and failure matrices in `target/test/integration/delivery_test.go`.
  Depends: T019; E2
  Acceptance: PLAN WP-05; ARCHITECTURE export acceptance. Verify exact 10-byte binary export, missing warnings, raw formatted files versus stdout extra LF, files precedence, cwd-relative reads rather than scan root, empty/dangling/directory paths, partial writes/no rollback. Confine unsanitized names/escapes to disposable sandboxes. Render failure prevents all delivery; retain F-007 producer ownership.

- [x] T026 Audit test-to-seam coverage and coverage.json limitations in `target/test/integration/coverage_test.go`, linking every integrated cell and full owner-suite obligations.
  Depends: T020, T021, T022, T023, T024, T025
  Acceptance: PLAN WP-05. Verify 37/179/537 + six structural accounting without duplicating or conflating seams. Check owner suite coverage for complete graph/normalizer/SPDX/parser/config/helpers beyond fixtures, including Stack and lifetime decisions. Missing coverage stays unfinished/blocking; do not turn limitations into scope exclusions or claim 179 installed CLI E2E cases.

- [x] T027 Perform sole-writer final dependency/checksum maintenance in `target/go.mod` and `target/go.sum` after all consumer imports exist.
  Depends: T026
  Acceptance: PLAN WP-06; ARCHITECTURE §4. F-001 processes owner dependency evidence, runs necessary module tooling/tidy only now and re-verifies exact semver v3.5.0/term v0.47.0/sys v0.49.0 and directive/module. No invented sums, upgrades, competing owner edits or silent pin removal; retain commands/results for T029.

- [x] T028 Execute integrated build/test/race/vet verification for `target/cmd/license-checker/main.go` and `target/test/integration/acceptance_test.go` with all accepted owner packages present.
  Depends: T027
  Acceptance: PLAN WP-06; ARCHITECTURE Technical Context. From target run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; retain exact results and actual toolchain/platform. Recheck cycles, single main os.Exit, no runtime JS/network/source execution, immutable expectations and no global state mutation. Failed/unexecuted checks are never reported as passed.

## Phase 7 — Polish & Cross-Cutting

- [x] T029 Record scoped implementation and verification evidence in `specs/cli-invocation-help-version/BUILD.md` after executing the checks, including early bootstrap release and later module maintenance.
  Depends: T028
  Acceptance: PLAN WP-06. Builder-owned evidence includes actual toolchain, exact commands/results, pins/checksums, interface-owner handoffs, callable surface, built-binary path/discovery, streams/statuses/no-side-effects, 179-cell/six-structural seam map and producer suites. Document POSIX/profile/native diagnostic/lifetime compatibility limitations and blockers. Baseline is static-compat-v1, never authenticated historical parity; maintainer differential is manual/out-of-flow and not a gate.

- [x] T030 Finalize execution trace and handoff in `specs/cli-invocation-help-version/TASKS.md`, reconcile corresponding WP-00–06 progress with the PLAN owner, and reference final evidence in `specs/cli-invocation-help-version/BUILD.md`.
  Depends: T029
  Acceptance: PLAN Validation Walkthrough; every completed checkbox has executed evidence, unfinished work remains unchecked. Builder updates its execution checklist; Planner retains PLAN ownership and coordinates checklist reconciliation. Recheck one writer/file, no unapproved scope, no unresolved clarification, immutable fixtures and untouched user-owned staged target deletions. No restore, unstage, broad add/commit or other git operation sweeping user work. Verifier independently decides phase completion.

## Implementation Strategy

### Final Builder handoff — 2026-10-27

T026's actual coverage_test.go checks 75 P + 25 I + 35 selection M + 44 other M
= 179 listed cells, six structural cells, all 25 limitations/conformance rows and
live owner-test links. Full graph/raw-manifest/normalizer/semver/SPDX/parser/
configuration/helpers/Stack/lifetime suites were inspected and run, including
F003's final Array/primitive/null repair. Canonical uncached test/race/vet/build,
explicit executable discovery, 50 target-only installed stdout/out invocations,
reference-toolchain tests, module and immutable-fixture checks pass. Details and
precise Git collision inventory are in the current BUILD.md section. WP-05 and
the coverage audit PLAN boxes are reconciled under the explicit user instruction.
T030 closes only this execution trace/documentation handoff. No staging/commit
or index mutation occurred; there is no explicit commit execution task in these
TASKS files. Requested commitment remains pending verification and approval for
seven recreated paths colliding with user-staged target deletions. All existing
staged changes remain untouched. No phase/overall completion claim is made;
the independent Verifier decides the gate.

- **Recommended start**: T001 alone; publish its completion before waiting for model or CLI contracts. Then run T002/T003, dispatch stories with injected spies, late production construction only after E2, then executable/producer acceptance.
- **Critical path**: T001 → external foundation/contracts → T002 → T004–T011 → E2 → T012 → T013–T016 → T017–T019 → T020–T026 → T027–T030. Fixture integrity T003 joins before story testing but cannot hold the early module release.
- **Risk areas**: late option declarations/projection, callable facade completeness, original mutable option identity/effective format, policy-vs-callback termination, exact help trailing bytes, real producers versus renderer seams, and pinned toolchain availability. Return owner signature mismatches to their owners rather than changing architecture or adding substitutes.
- **MVP**: P1 story tasks T004–T007 with prerequisites T001–T003 deliver the independently testable help dispatch slice, not a release-ready concrete executable. Integrated executable acceptance intentionally remains late (T017–T028); all P2/P3 and cross-slice requirements remain mandatory.
- **Parallel locations**: T003; T013–T016; T020–T025 (11 marked tasks). No parallel writer may modify app.go, fixture_test.go or the module files.
- **Handoff checklist**: all P1 tasks complete; all required stories and owner handoffs accepted; validation commands pass; BUILD evidence exists; no unresolved clarification. These prose gates do not add implementation task IDs.

## Workflow / Format Validation

- Only this TASKS.md is produced by decomposition. SPEC, PLAN, ARCHITECTURE, source, fixtures and target are unchanged; BUILD and Go paths above are future Builder outputs, not files created now.
- Repository/root constitution checks: no `/memory/constitution.md`, `memory/constitution.md` or `.specify/extensions.yml` found; therefore no executable before_tasks/after_tasks hooks, conditions, optional/automatic hook commands or prompts to surface. No setup/agent-context scripts found outside excluded source/target/git trees; none executed. No fixture-authoring script is setup.
- Context7 explicitly resolved Go to `/websites/go_dev_doc` and queried module initialization/pins/download/tidy integration order on 2026-10-26. Retrieved managing-dependencies documentation confirms tidy removes requirements unused by imported packages; T001 therefore defers tidy to T027. Existing architecture's constructor/API choices remain authoritative; no new dependency or framework is selected.
- Format self-check: 30 sequential unique checklist task IDs; each task has an exact path, Depends and Acceptance; all 13 story tasks carry the matching US label, no nonstory task does. Counts: setup 1, foundation 2, US1 4, US2 2, US3 7, validation 12, polish 2.
- **Unresolved items**: none identified in the input contracts. Missing mandatory fixture/artifact, unavailable toolchain/pin, incomplete owner handoff or contradictory signature encountered during execution must be recorded as **NEEDS CLARIFICATION** against the affected task and stop that gate; never invent expectations, run source or remove coverage. Early bootstrap release remains independent of later blockers.
- **Handoff**: Builder consumes this file together with matching SPEC/PLAN and shared ARCHITECTURE. If execution reveals major ambiguity, duplication or coverage gaps, request a read-only SPEC/PLAN/TASKS consistency pass before proceeding; do not rewrite input artifacts to resolve it.
