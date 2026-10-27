# Implementation Tasks: Diagnostics, Debug Logging and Error Boundaries (F-008)

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)  
**Architecture**: [../ARCHITECTURE.md](../ARCHITECTURE.md) (mandatory)  
**Scope**: Full F-008; no implementation of other slices' algorithms or competing composition roots.

Acceptance is **static-compat-v1**: exact committed fixed diagnostic bytes/statuses plus structural runtime checks. No historical parity/authenticated-capture claim, source installation/execution, fixture creation/regeneration, or target-derived expectations. This decomposition creates only this TASKS.md; paths in tasks are future Builder outputs.

## Task Summary

| Metric | Count |
|--------|-------|
| Total tasks | 32 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 4 |
| Story phases | 3 phases / 20 tasks |
| Validation | 4 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 11 |
| MVP scope (P1 stories) | 13 story tasks |

| Story | Priority | Tasks |
|-------|----------|-------|
| US1 — Receive scan errors without discarding available results | P1 | T007–T011 (5) |
| US2 — Distinguish warnings, policy termination and fatal failures | P1 | T012–T019 (8) |
| US3 — Select debug namespaces and preserve their distinct streams | P2 | T020–T026 (7) |

## Dependency Graph

```text
External: F-001 early module bootstrap -> F-002 model foundation
T001 -> T002 -> T003 -> T004 -> {T005[P], T006[P]}
Foundation phase join -> T007 -> T008 -> {T009[P], T010[P], T011[P]}
US1 join -> T012 -> T013 -> {T014[P], T015[P], T016[P], T017[P]}
                          T018 (T004,T013) -> T019 (T014–T018)
US2 join -> T020 -> T021 -> T022 -> T023 -> {T024[P], T025[P]} -> T026
T026 -> T027 -> T028 -> T029 -> T030 -> T031 -> T032

External integration joins:
F-003 scan + F-005 selector + F-009 loader -> T009–T011,T014,T015,T017,T026
F-006 renderer + F-007 deliverer -> T016,T017,T028
F-001 App/production + F-003 Checker construction -> T019,T027–T030
```

Phase entry requires all preceding phases complete; graph edges also show within-phase ordering. External joins are readiness gates, not instructions to duplicate owners' implementations. Publish T004 contracts immediately so consumer owners can integrate while F-008 develops leaf tests.

## Parallelism Guidance

- Tasks marked `[P]` may execute concurrently with sibling tasks in the same phase, after their listed predecessors and external seams exist.
- Tasks with explicit `Depends:` fields must wait for all listed predecessors.
- Builder may reorder within a phase when dependencies allow, but must not skip phases.
- Distinct test filenames avoid concurrent edits. F-001 alone edits module/main/cli files; F-003 alone edits coordinator/Checker/result files; F-005/F-007 own policy/export decisions. F-008 supplies its sink, contracts and tests; request consumer-owner fixes when a seam test fails.

## Task Format Rules

Every task uses `- [ ] Tnnn [P] [USn] Description with exact file path`, with optional `[P]` and story labels only in story phases. Every task has `Depends:` and `Acceptance:` immediately below it. IDs are sequential. References to WP/FR/OC/SC mean PLAN.md work packages and SPEC.md requirements/output contracts/success criteria.

## Phase 1 — Setup

- [x] T001 Establish F-008 dependency readiness and acceptance evidence headings in specs/diagnostics-debug-errors/BUILD.md without editing target/go.mod or restoring deleted legacy code.
  Depends: none; require F-001 early module bootstrap and F-002 Value/Object/Environment foundation before compilation.
  Acceptance: PLAN Technical Context, WP-01/WP-05; ARCHITECTURE §§2–3 bootstrap/carrier ownership. Record actual toolchain, static-compat-v1 limits, consumer owners and no source run/install; absence of consumer implementations is a scheduling dependency, not permission for replacement stubs in production.

- [x] T002 Create isolated diagnostic test helpers in target/test/integration/diagnostic_helpers_test.go with injected environment snapshots, writers, clock, TTY, resolver/stage spies and one shared ordered event recorder.
  Depends: T001; F-002 model foundation.
  Acceptance: PLAN WP-04/WP-05; SPEC Algorithm Fidelity and FR-009. Helpers observe completion/render/delivery reachability and stream writes without global env/chdir mutation or asserting OS stdout/stderr interleaving; expected literals are independent of target formatting.

## Phase 2 — Foundation

- [x] T003 Implement typed Fault and PolicyExit boundaries in target/model/errors.go, retaining Kind Type/Parse/IO/Cancelled/Policy, Stage, Operation, Path, Message, Cause and Unwrap.
  Depends: T002.
  Acceptance: PLAN WP-01; SPEC FR-003–006; ARCHITECTURE Options/outcomes. PolicyExit carries Code=1/Emitted=true after successful policy emission; terminal returns remain separate from F-003 CallbackErr and F-009 ErrorValue. Preserve causes with wrapping; no process exit or panic for expected errors.

- [x] T004 Define typed fixed-event identities/payloads in target/internal/diagnostic/events.go and implement ConfigFrom/New, injected streams/clock/TTY/environment and DebugLog/DebugError/Emit/InspectError contracts in target/internal/diagnostic/diagnostic.go.
  Depends: T003; F-002 snapshots/coercion; F-006 styler support contract.
  Acceptance: PLAN WP-01 and Architecture API table; SPEC FR-001/006–008. Payloads retain original model.Value/error fields, not preformatted fmt strings; consumers use their own minimal interfaces. Publish concrete signatures to F-001/F-003/F-005/F-007. Writes are synchronous and failures propagate terminally; no default logger, globals, recursive logging, queue, root-facade import or extra module.

- [x] T005 [P] Add wrapped typed-error tests in target/model/errors_test.go covering errors.Is/As, context cancellation, IO causes and emitted PolicyExit through multiple wrappers.
  Depends: T003, T004.
  Acceptance: PLAN WP-01; SPEC FR-006/SC-002. Message equality/direct assertions cannot substitute for chain traversal; category/stage/operation/path/cause survive wrapping.

- [x] T006 [P] Add configuration isolation and synchronous stream-failure tests in target/internal/diagnostic/diagnostic_test.go.
  Depends: T004.
  Acceptance: PLAN WP-01; SPEC FR-006/007. Captured snapshots resist later caller map changes; independent instances do not share mutable presentation state. Failing/short writers return terminal failures without recursion, retry, callback conversion or later writes; stderr failure need not preserve unavailable detail.

## Phase 3 — Story: Receive scan errors without discarding available results (Priority: P1)

- [x] T007 [US1] Implement compatible error/value inspection in target/internal/diagnostic/inspect.go preserving message, category, available operation/path/cause and enumerable properties.
  Depends: T005, T006; F-002 ordered values/coercion.
  Acceptance: PLAN WP-02; SPEC US1.2, OC-03/08 and FR-006. Preserve embedded newlines and add one console LF at emission; do not treat Error() or fmt %+v alone as Node inspection, fabricate Node frames or impose arbitrary depth/size caps. Keep hidden-property metadata available for US3 controls.

- [x] T008 [US1] Implement callback-prefix emission and error inspection writes in target/internal/diagnostic/diagnostic.go with structural inspection tests in target/internal/diagnostic/inspect_test.go.
  Depends: T007.
  Acceptance: PLAN WP-02; SPEC US1.2, OC-03. Fixed prefix is exactly Found error plus LF before compatible inspection plus final LF; no generic prefixes. Sink only formats requested events and never decides callback status, policy selection or completion.

- [x] T009 [P] [US1] Add callable-versus-CLI recoverable-error tests in target/test/integration/diagnostic_callback_test.go using resolver E with usable nonempty records and nil-error controls.
  Depends: T008; F-003 ScanResult/Scanner and F-001 injectable App seams.
  Acceptance: SPEC US1.1–2, FR-003/004; PLAN WP-04. Callable result retains E and restricted data without CLI prefix; CLI writes prefix then inspection, still renders/delivers and returns 0 on later success. Nil error emits neither callback diagnostic nor error-debug event.

- [x] T010 [P] [US1] Add pending-error replacement and empty-after-filter timing tests in target/test/integration/diagnostic_empty_test.go.
  Depends: T008; F-003 coordinator and F-005 selection seams.
  Acceptance: SPEC US1.3–4, FR-003; PLAN WP-04. After flatten and PrepareExclude, sorted NormalizeRecord/KeepUnknown precede empty check; zero records there replace E with No packages found in this path.. before restrictions. Later filters removing all records alone create no error; record event order and returned data.

- [x] T011 [P] [US1] Add configuration error-as-value boundary tests in target/test/integration/diagnostic_config_value_test.go.
  Depends: T008; F-009 loader and F-003 coordinator seams.
  Acceptance: SPEC Edge Cases/Algorithm Fidelity 3–4; PLAN WP-04. Scan debug attempt precedes custom config load then PreparePolicies then resolver; invalid ParseJSON stays ErrorValue rather than automatically becoming CallbackErr/terminal. If a later actual type operation fails, assert its real stage and suppressed completion without rewriting F-009 loading semantics.

## Phase 4 — Story: Distinguish warnings, policy termination and fatal failures (Priority: P1)

- [x] T012 [US2] Implement all fixed OC-01–06 templates in target/internal/diagnostic/events.go using F-002 ToString for variable substitutions.
  Depends: T009, T010, T011.
  Acceptance: PLAN WP-02; SPEC FR-001/002/005, OC-01–06. Preserve delimeters, quotes/spaces, exact selected flag names and one LF; arrays substitute ISC,BSD, not JSON/fmt slices. No policy matching, aggregation or status decisions move into the sink.

- [x] T013 [US2] Add independent byte assertions for both comma warnings, callback prefix, p@1 policy/export messages and array-license substitution in target/internal/diagnostic/events_test.go.
  Depends: T012.
  Acceptance: PLAN WP-02/WP-05; SPEC SC-001, OC-01–06. Assert exact literals from SPEC, not target recordings or report-fixture stderr; preserve unescaped variable contents and no added decoration.

- [x] T014 [P] [US2] Test CLI conflict/warning precedence and original-option retention in target/test/integration/diagnostic_preflight_test.go.
  Depends: T013; F-001 early dispatch and F-005 Preflight.
  Acceptance: SPEC US2.1–2, FR-001/002; PLAN WP-04. Help beats version, both beat conflict/warning/init; conflict status 1 prevents scanning and comma warning. Each selected-policy warning continues without comma-to-semicolon rewrite; help status 0 and version status 1.

- [x] T015 [P] [US2] Test terminal policy decisions and wrapped emitted-policy deduplication in target/test/integration/diagnostic_policy_test.go.
  Depends: T013; F-005 PreparePolicies/Enforce and F-003/F-001 error mapping.
  Acceptance: SPEC US2.3–4, FR-005/006; PLAN WP-04/WP-05. Callable both-policy selection gives failOn priority, unlike CLI conflict; first violating restricted record emits once and returns PolicyExit/code 1 without terminating embedding process. Pending resolver E cannot reach error-debug/completion/report after policy stop; wrapped emitted exits are recognized by errors.As and not inspected/reprinted.

- [x] T016 [P] [US2] Test ordered missing-export warnings and continuation in target/test/integration/diagnostic_export_test.go.
  Depends: T013; F-007 deliverer and F-006 renderer seams.
  Acceptance: SPEC US2.5, FR-005, OC-06; PLAN WP-04/WP-05. Formatting precedes export warnings; missing/nonexistent file warns on stderr in supplied key order and later records still export, with status 0 if successful. Never append diagnostics to report files or aggregate warnings.

- [x] T017 [P] [US2] Add fatal-boundary and partial-effect cases in target/test/integration/diagnostic_fatal_test.go for invalid graphs, malformed exclude, normalization/type, render, mkdir/read/write failures.
  Depends: T013; F-003/F-005/F-006/F-007 seams.
  Acceptance: SPEC US2.6–7, FR-006/SC-002; PLAN WP-04. Flatten still runs despite pending E; invalid graph fails before callback. Empty graph plus exclude="x" fails Type after flatten but before normalization/empty-error creation/error-debug/completion/report. Each fatal stops immediately, retains prior writes/warnings/debug, emits available category/message/context on stderr, produces nonzero CLI status and fabricates no Found error; an earlier genuine callback prefix may remain before later delivery failure.

- [x] T018 [US2] Verify failed diagnostic writes propagate terminally through consumer seams in target/test/integration/diagnostic_writer_failure_test.go.
  Depends: T004, T013; F-001/F-003/F-005/F-007 consuming interfaces.
  Acceptance: PLAN WP-01/WP-04; SPEC FR-006. Fixed warning, policy, inspection or enabled debug writer failure prevents later work rather than successful warning continuation/callback completion. Failed stderr does not trigger recursive inspection; nonzero status and no later effects remain required without guaranteed detail.

- [x] T019 [US2] Verify concrete logger composition and CLI-only exit mapping in target/test/integration/diagnostic_composition_test.go without editing other slices' production files.
  Depends: T014, T015, T016, T017, T018; F-001 production/App and F-003 Checker constructors.
  Acceptance: PLAN WP-04; ARCHITECTURE Composition Root. Real recipe creates styler then diagnostic.ConfigFrom/New before selector/scanner/deliverer; callable New uses same services without CLI defaults/preflight. Only main calls os.Exit; ordinary fatal maps to status 1, emitted policy to its code and successful callback-with-data flow to 0. Return failing owner seam checks to its owner rather than creating alternate wiring.

## Phase 5 — Story: Select debug namespaces and preserve their distinct streams (Priority: P2)

- [x] T020 [US3] Implement debug namespace selection and format/value handling in target/internal/diagnostic/debug.go.
  Depends: T019.
  Acceptance: PLAN WP-03; SPEC US3.1–4, FR-007/008. Support comma/space selectors, wildcard inclusion and overriding - exclusions; log namespace is license-checker:log/stdout, error namespace license-checker:error/stderr. Implement selected debug@3.1.0 formatting including scanning %s, pass original model values, and suppress formatting/inspection entirely for disabled namespaces.

- [x] T021 [US3] Implement named and generic DEBUG_* option parsing into an instance-owned inspection-options bag in target/internal/diagnostic/debug_options.go.
  Depends: T020.
  Acceptance: PLAN WP-03; SPEC FR-008. Follow selected documented name/value conversion, retaining generic inputs rather than silently dropping unknown inspection options; DEBUG_HIDE_DATE, DEBUG_COLORS, DEBUG_DEPTH and DEBUG_SHOW_HIDDEN are consumed. Read pinned debug@3.1.0 assets statically if needed, never execute/install; unavailable required rules block implementation rather than narrow functionality.

- [x] T022 [US3] Apply selected inspection-option semantics to errors and model values in target/internal/diagnostic/inspect.go.
  Depends: T021.
  Acceptance: PLAN WP-03; SPEC OC-03/07/08, FR-008. Depth truncation, hidden fields and color overrides affect representative values; generic option semantics remain available where consumed by the selected inspector. Preserve message/available cause/operation/path/enumerable fields as controls permit, handle references safely, and add no arbitrary runtime cap beyond selected controls.

- [x] T023 [US3] Implement per-namespace elapsed state and TTY/non-TTY presentation in target/internal/diagnostic/debug.go using injected stream TTY and clock.
  Depends: T022; F-006 styler support.
  Acceptance: PLAN WP-03; SPEC US3.4/FR-008. TTY presentation has compatible color/elapsed behavior, non-TTY date behavior; named overrides change it and each emitted event has final console LF. No process-global clock/env mutation or fabricated Node stack; independent Checker/logger instances isolate state and repeated use follows the architecture's per-invocation lifetime recipe.

- [x] T024 [P] [US3] Add selector, substitution, routing and disabled-fast-path tests in target/internal/diagnostic/debug_test.go.
  Depends: T023.
  Acceptance: SPEC US3.1–4/SC-003; PLAN WP-03/WP-05. Cover unset, log-only, error-only, comma, space, wildcard and exclusion precedence; inspect namespace/payload/stream structurally. Prove suppressed events never inspect values, and normal warnings remain active independently of DEBUG.

- [x] T025 [P] [US3] Add control/presentation/instance-isolation tests in target/internal/diagnostic/debug_options_test.go.
  Depends: T023.
  Acceptance: SPEC FR-008/SC-003; PLAN WP-03. Cover explicit TTY/non-TTY on both streams, each named option, generic key/value conversion and consumed controls on nested/hidden/error values; clock changes exercise elapsed/date controls and independent instances. Assert effects/fields/final LF, not historical exact timestamps, durations, ANSI or stack bytes.

- [x] T026 [US3] Test resolver log forwarding and error-debug-before-completion using a shared recorder in target/test/integration/diagnostic_debug_order_test.go.
  Depends: T024, T025; F-003 ResolveOptions.Log/coordinator, F-001 callback seam.
  Acceptance: SPEC US3.2–3, FR-003/007; PLAN WP-04/WP-05. scanning /project precedes config/resolution, actual resolver events use the same log namespace without invented text, surviving E logs on stderr before normal ScanResult/completion and CLI prefix. Exclusions suppress only selected namespaces; policy/fatal stops cannot dispatch pending E.

## Phase 6 — Validation

- [x] T027 Compare all six immutable diagnostic manifest stdout/stderr pairs and expectedStatus in target/test/integration/diagnostic_fixtures_test.go, referencing F-001's existing help/version fixture cases rather than duplicating them.
  Depends: T026; F-001 shared fixture harness/early executable acceptance, F-005 policy and F-007 export seams.
  Acceptance: PLAN WP-05; SPEC US2.8/SC-004. Read specs/fixtures/source-derived/diagnostics/D-conflict/manifest.json, D-failOn/manifest.json, D-onlyAllow/manifest.json, D-missing-export/manifest.json, D-help/manifest.json and D-version/manifest.json and their declared streams directly, including empty files; statuses are respectively 1,1,1,0,0,1. Inject declared alpha@1.0.0 MIT/no-licenseFile records at policy/export seams, substitute only documented <DEST>, and never claim these fixtures prove resolution. Six cases must be demonstrably covered once across F-001/F-008.

- [x] T028 Add all-mode/all-destination structural routing coverage in target/test/integration/diagnostic_routing_test.go.
  Depends: T027; F-006 five-mode renderer and F-007 stdout/out/files delivery.
  Acceptance: PLAN WP-05; SPEC Conformance Matrix/FR-007/SC-003. Exercise Tree, Summary, JSON, CSV, Markdown and stdout/out/files with representative pairwise combinations; assert ordinary diagnostics/error-debug stderr, log-debug stdout and clean diagnostic-free output files. Logs may precede/coexist with machine-readable stdout even when reports go elsewhere; do not claim full Cartesian coverage or infer diagnostic coverage from report fixtures.

- [x] T029 Add target-only CLI subprocess fatal/status smoke cases in target/test/integration/diagnostics_test.go and connect F-008 cases to F-001 integrated executable acceptance.
  Depends: T028; F-001 target binary and production wiring.
  Acceptance: PLAN WP-05; SPEC SC-001–004. Use real target executable for early statuses, policy/fatal nonzero outcomes and successful warning/callback continuation where injectable seams permit; retain seam tests for synthetic resolver/writer failures rather than adding test-only production flags. Capture streams separately and distinguish exact fixed bytes from structural runtime assertions; no source process or live differential gate.

- [x] T030 Run target verification and record commands, toolchain, results and failure evidence in specs/diagnostics-debug-errors/BUILD.md.
  Depends: T029 and all previous tasks; integrated consumer-owner fixes landed.
  Acceptance: PLAN WP-05; ARCHITECTURE §2. From target/ run go test ./..., go test -race ./..., go vet ./..., go build ./cmd/license-checker; execute only target. Record failures honestly and block handoff until required checks pass; no historical parity or authenticated-capture statement.

## Phase 7 — Polish & Cross-Cutting

- [x] T031 Record selected debug-rule provenance, exact static asset URLs/hashes and notices in specs/diagnostics-debug-errors/BUILD.md and retain applicable attribution in target/NOTICE.
  Depends: T030.
  Acceptance: PLAN Planning Research/WP-03/WP-05; ARCHITECTURE §4. Credit any ported upstream rules/data and record retrieved versioned evidence; no JS runtime, downloaded code execution, runtime network or new logger/framework dependency. Reuse the shared notice file through serialized owner coordination, not concurrent overwrite.

- [x] T032 Reconcile F-008 task completion and exact-versus-structural acceptance evidence in specs/diagnostics-debug-errors/BUILD.md, updating execution checkboxes in specs/diagnostics-debug-errors/TASKS.md only for verified work.
  Depends: T031 and all prior tasks.
  Acceptance: PLAN WP-01–05 and F-001 acceptance handoff; SPEC SC-001–004. Map each task to tests/results and six fixture cases, list compatible runtime limits separately, and notify Planner of WP evidence without editing Planner-owned PLAN.md. No unresolved blocker, fabricated PASS or manual live-differential automated gate.

## Implementation Strategy

### Bounded Builder progress (2026-10-26)

Leaf tasks T001,T003–008,T012–013,T020–025,T031 are implemented and tested.
Per explicit bounded assignment and PLAN execution-order allowance, independent
leaf/debug work proceeded before absent owner-stage integration joins; this is
not a claim those joins passed. T002, T009–011, T014–019, T026–030 and T032 remain
unchecked. T027 has four exact fixed-emission fixture byte cases only; actual
producer statuses and help/version/executable cases are not yet covered.
BUILD.md records commands, the two existing F-002 test failures, API handoff,
static evidence and remaining acceptance. No source/fixture/git changes.

- **Recommended start**: T001–T004. Module bootstrap is F-001's early task, not a dependency on its finished CLI. F-002 model contracts and F-006 styler contract permit leaf work before complete scans.
- **Critical path**: T001 → T004 → foundation join → T007–T008 → US1 join → T012–T019 → T020–T026 → T027–T032. Integration joins wait for owning slices, not replacement implementations.
- **MVP scope**: T007–T019 are the 13 P1 story tasks, supported by T001–T006 and fixed/status validation. They provide recoverable data/error handling and warning/policy/fatal distinctions; full F-008 acceptance still requires P2 debug controls and T027–T032.
- **Risk areas**: Complete selected debug inspection semantics (T020–T025), synchronous writer-failure propagation (T018), malformed-exclude ordering (T017), and owner wiring (T019/T029). Return owner defects to F-001/F-003/F-005/F-007/F-009 rather than redefining APIs.
- **Handoff checklist**:
  - All P1 story tasks complete.
  - P2 full debug contract and validation tasks pass.
  - BUILD.md contains actual technical evidence, not prospective results.
  - No unresolved NEEDS CLARIFICATION items.
  - Builder receives this file, SPEC.md, PLAN.md and mandatory shared ARCHITECTURE.md; F-001 receives integrated acceptance references.

## Context, Gates and Format Validation

- Repository checks found no .specify/extensions.yml, executable before_tasks/after_tasks hooks, setup/agent-context-update scripts, /memory/constitution.md or repository memory/constitution.md. No hook/script was run. Optional research.md, data-model.md, contracts/ and quickstart.md were absent. PLAN's inline research remains supporting context.
- Context7 queried /golang/go/go1.26.7 during decomposition for errors.Is/As and Unwrap chain traversal; returned API documentation supports T003/T005/T015's wrapping-aware matching. No framework/API architecture change is proposed.
- Mandatory SPEC/PLAN/shared architecture, fixture coverage limitations and repository ownership constraints rechecked. Staged legacy deletions remain untouched; target is currently empty. External implementation dependencies are explicit scheduling gates, not unresolved specification questions.
- **Format validation**: 32 sequential unchecked tasks, each with exact file path, Depends and Acceptance. Only T007–T026 carry story labels; all match SPEC US1/US2/US3. [P] tasks: T005–T006, T009–T011, T014–T017, T024–T025.
- **Parallel count**: eleven [P] tasks total: 2 foundation + 3 US1 + 4 US2 + 2 US3. These are sibling-safe files, not permission to skip phase joins.
- **Unresolved items**: none. If required static documentation retrieval or an external seam fails, record the concrete blocker and withhold completion rather than guessing. Major newly exposed coverage/API ambiguity requires a read-only consistency pass over SPEC.md, PLAN.md and TASKS.md before implementation proceeds.
