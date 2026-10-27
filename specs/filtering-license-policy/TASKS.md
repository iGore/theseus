# Implementation Tasks: Filtering and License Policy (F-005)

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [../ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full F-005, Go implementation; includes complete SPDX algorithms, producing-stage fixtures and structural coverage.

Acceptance is **static-compat-v1**, not authenticated historical parity. B-001 is waived, not proved/resolved; B-002 selects documentary profiles, not a recovered lockfile. Never install/run source or Node/JS, generate expectations from target output, or automate a live differential. Full functionality is mandatory beyond fixtures. This stage produces only this TASKS.md; paths below describe future Builder work.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 31 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 3 |
| Story phases | 3 (18 tasks) |
| Validation | 6 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 7 |
| MVP scope (P1 stories) | 18 story tasks, plus shared prerequisites and validation |

## Dependency Graph

```text
F-001 early module bootstrap -> F-002 values + F-008 errors/events
  -> T001 -> T002 -> T003 -> T004 -> T005
F-004 WP-04-02 parser/data ------------------^      |
  US1: T006[P] -> T007; T008[P] -> T009 <-----------+
  US2: T010[P] -> T011; T012[P] -> T013; T016[P]
       T010 + T012 -> T014 -> T015
       T008 + T010 + T014 + T016 -> T017 -> T018
  US3: T019; T020; T019 -> T021
       T019 + T021 -> T022[P]; T020 -> T023[P]
  T007/T009/T011/T013/T015/T018/T022/T023
    + F-003 coordinator + F-004 NormalizeRecord + F-008 diagnostics
    -> T024 -> T025 -> T026
    + F-001/F-006/F-007/F-009 -> T027 -> T028 -> T029 -> T030 -> T031
```

External handoffs are explicit prerequisites, not permissions to write another owner's files. F-004's parser/data release does **not** depend on F-005 policy. F-005 consumes that release before completing correction/comparison/satisfaction. T019–T023 can be developed alongside the SPDX lane after T005, but phase acceptance stays ordered.

## Parallelism Guidance

- `[P]` tasks may execute concurrently with ready sibling tasks in the same phase, on distinct files and settled contracts only.
- All `Depends:` predecessors must be satisfied; unmarked tasks can also be reordered when dependencies permit, but phases must not be skipped.
- Seven marked tasks: T006/T008 (US1), T010/T012/T016 (US2), T022/T023 (US3).
- F-001 exclusively owns `target/go.mod` and `target/go.sum`; F-004 exclusively owns parser, AST, engine construction and `target/internal/spdxcompat/data/`, including coordinated range/equivalence assets. No competing tables or module edits.

## Task Format Rules

Tasks use `- [ ] Tnnn [P] [USN] Description with exact file path`; `[P]` is conditional, `[USN]` appears only in story phases. Each task has `Depends:` and `Acceptance:`. IDs are sequential. Cross-owner implementation changes must be requested from the owner, not performed unilaterally.

## Phase 1 — Setup

### Builder checkpoint — 2026-10-27

Full leaf implementation is available; coordinator/CLI acceptance remains open.
T001 signatures are published exactly as architecture requires; F003 owns their
consumer wiring. User expressly permits complete policy-owned tables instead of
editing F004 data: ranges are encoded in F005 `compare.go`, provenance in
`internal/spdxcompat/policydata/NOTICE.txt`. Shared parser/data remain untouched.
Inventory assertions live in `correct_test.go` (including all comparison ranks,
ordered rule hashes and 42 derived families); story tests are grouped by behavior
rather than one file per suggested filename. Seven producing-stage maps and three
fixed diagnostic fixtures pass at leaf boundaries. T024–T029 remain unchecked:
leaf coverage does not prove real coordinator/CLI timing or 35 renderer cells.
See BUILD.md for exact evidence and missing executable command.

- [x] T001 Confirm fixed Selector/SPDX/error/event contracts for `target/internal/policy/policy.go` with F-001/F-003/F-004/F-008 and reserve F-005-owned files.
  Depends: none; external F-001 early `target/go.mod` bootstrap, F-002 model foundation, F-008 error/event contracts and F-004 WP-04-02 contract publication.
  Acceptance: PLAN WP-01; ARCHITECTURE §§3–4 and stage seams. Exact PreparePolicies/PrepareExclude/KeepUnknown/ApplyRestrictions/Enforce/Preflight signatures agreed; no new facade, duplicate record, ordered decoder or module. F-001 bootstrap must not wait for final integration.

- [x] T002 Establish target-only test scaffolding in `target/internal/policy/policy_test.go` using shared ordered values, dependency spies and F-008 event contracts.
  Depends: T001.
  Acceptance: PLAN WP-01/WP-03/WP-04; SPEC FR-002/006. Spies retain invocation order, distinguish terminal errors from CallbackErr, and preserve arbitrary typed metadata; no source execution or fabricated expected output.

## Phase 2 — Foundation

- [x] T003 Statically inventory full selected SPDX assets and verify F-004-owned `target/internal/spdxcompat/data/` against actual retrieved sources.
  Depends: T002; external F-004 WP-04-02 complete parser/data release.
  Acceptance: PLAN WP-01; SPEC FR-007/SC-004. Read exact unpkg parser 3.0.0 index/scan/parse sources, IDs 3.0.0 active/deprecated lists, exceptions 2.1.0, correct 3.0.0, satisfies 4.0.0, compare 1.0.0 and ranges 2.0.0 plus metadata/notices. Request F-004 to include full range/equivalence assets under its ownership. Check complete counts/content/SHA256; missing assets or incompatible APIs block dependent tasks, never justify a subset. Keep provenance evidence for T030/T031.

- [x] T004 Add completeness and shared-parser contract assertions in `target/internal/spdxcompat/compare_inventory_test.go` without editing F-004 parser or data files.
  Depends: T003.
  Acceptance: PLAN WP-01/WP-02; SPEC FR-007. Inventory all 22 transformations, ordered duplicate transpositions, last resorts/upgrades, active-ID-derived one-version families and comparison/range/equivalence groups against independently retrieved assets; pin hashes/counts/content and parser AST/throws. F-004 retains table ownership; no policy dependency is added to its parser release.

- [x] T005 Declare per-scan PreparedPolicies, PreparedExclude and Value-bearing PolicyOptions plus injected selector dependencies in `target/internal/policy/policy.go`.
  Depends: T004; external F-002 Truthy/StrictEqual/ToString/IndexOf/JS trim/UTF-16/ordered Object and F-008 Fault/PolicyExit contracts.
  Acceptance: PLAN WP-01; ARCHITECTURE stage seams. `policy.New(spdx,diagnostics)` consumes shared engine; prepared exclusion retains disabled state versus enabled tokens, without early partition. No mutable global state or callback/resolver-error ownership.

## Phase 3 — Story: Select an auditable package set (Priority: P1)

- [x] T006 [P] [US1] Implement KeepUnknown on one normalized record in `target/internal/policy/unknown.go`.
  Depends: T005.
  Acceptance: SPEC US1.1, FR-002 and algorithm 5. Falsy flag passes all; shared IndexOf distinguishes string substrings from array whole elements; unsupported receivers fail terminally. No F-004 normalization duplication.

- [x] T007 [US1] Test onlyunknown values and unchanged record identity in `target/internal/policy/unknown_test.go`.
  Depends: T006.
  Acceptance: SPEC US1.1, Edge Cases and SC-001/002. Cover MIT/MIT*/UNKNOWN, arrays `['MIT*']` versus `['UNKNOWN']`, absent/falsy flag, malformed values and opaque field presence/type/order; empty-error replacement belongs to T025/F-003.

- [x] T008 [P] [US1] Implement literal package whitelist, blacklist rebuilding and private deletion helpers in `target/internal/policy/restrictions.go`.
  Depends: T005.
  Acceptance: PLAN WP-03; SPEC US1.3–5, algorithm 9–11. Split semicolons without trimming, rebuild blacklist from license-filtered records rather than whitelist, iterate filtered keys for private truthiness deletion; preserve record references and all fields. No new empty error.

- [x] T009 [US1] Test restriction fallback, resurrection and ordering branches in `target/internal/policy/restrictions_test.go`.
  Depends: T008.
  Acceptance: SPEC US1.3–5 and FR-001/002. Cover absent/falsy options, literal whitespace, whitelist+blacklist resurrection, private truthy/falsy projected values, empty result, retained arbitrary metadata and integer-key/insertion enumeration. Callback error invariants deferred to real coordinator tests, not simulated as selector behavior.

## Phase 4 — Story: Exclude licenses faithfully (Priority: P1)

- [x] T010 [P] [US2] Port complete spdx-correct 3.0.0 algorithm in `target/internal/spdxcompat/correct.go`.
  Depends: T005.
  Acceptance: PLAN WP-02; SPEC FR-003/007. Nonstring/blank throws; strip one terminal plus, trim, strict parse then GPL upgrade; all 22 independent transforms; ordered transpositions with validation/transforms; substring last resorts and families derived from entire active table; transposition+last-resort fallback; otherwise Null. Preserve duplicate rules, first-only replacements, case/order and null-versus-error.

- [x] T011 [US2] Pin every correction branch and fallback in `target/internal/spdxcompat/correct_test.go`.
  Depends: T010.
  Acceptance: SPEC dependency contract/SC-004; PLAN WP-02. Independently source-derived assertions for mit, Apache 2, uncorrectable text, GPL-2.0 to GPL-2.0-only identity change, every transformation/transposition/upgrade/last-resort and one-version-family entry, errors and ordering collisions; passing example IDs alone is insufficient.

- [x] T012 [P] [US2] Implement compare 1.0.0 and ranges 2.0.0 behavior in `target/internal/spdxcompat/compare.go` using F-004-owned complete tables.
  Depends: T005.
  Acceptance: PLAN WP-02; ARCHITECTURE complete SPDX paragraphs. Exact complete ordered families/equivalence groups, all rank/unrelated outcomes; no numeric suffix guessing, modern SPDX substitution or competing embedded data. Any required table addition is an F-004 owner handoff from T003.

- [x] T013 [US2] Test every comparison family/equivalence boundary in `target/internal/spdxcompat/compare_test.go`.
  Depends: T012.
  Acceptance: SPEC FR-007/SC-004; PLAN WP-02. All selected groups and family boundaries, equality, order directions, unrelated IDs and immutable data verified against static inventory, not just GPL samples.

- [x] T014 [US2] Port complete satisfies 4.0.0 expression normalization and recursive satisfaction in `target/internal/spdxcompat/satisfies.go`.
  Depends: T010, T012.
  Acceptance: PLAN WP-02; SPEC source-dependency contracts. First AND requires both/OR either; second compound uses selected operand-swap recursion; atom equality, exact exceptions, one-plus rank and both-plus family handling. Preserve legacy `indexOf(substring) === string.length - 1` predicate and GPL replacement quirks, not HasSuffix. Shared parser rejection propagates terminally without classifier catch.

- [x] T015 [US2] Test full expression satisfaction/normalization branches in `target/internal/spdxcompat/satisfies_test.go`.
  Depends: T014.
  Acceptance: SPEC nine documented pairs plus FR-007/SC-004. Cover nested AND/OR in both operand positions, precedence/parentheses, plus permutations, WITH match/mismatch, deprecated IDs, LicenseRef/DocumentRef, invalid operands and `(  )`, legacy suffix/replacement quirks and all family branches. Reuse F-004 parser, never implement another expression engine.

- [x] T016 [P] [US2] Implement PrepareExclude and tokenizer/fuzz assertions in `target/internal/policy/tokenize.go` and `target/internal/policy/tokenize_test.go`.
  Depends: T005.
  Acceptance: PLAN WP-03; SPEC US2.1/6 and verbatim tokenizer. Explicitly reproduce `/([^\\\][^,]|\\,)+/g` JS global matching, unusual character class, escaped comma replacement and JS whitespace trim, not CSV or guessed Go regexp. Falsy disables; truthy nonstring fails at match; no matches such as comma fail at null.map. Target-only fuzz properties derive independently from static rules, never JS oracle execution.

- [x] T017 [US2] Implement independent partition passes and ordered license exclusion with ApplyRestrictions composition in `target/internal/policy/exclude.go`.
  Depends: T008, T010, T014, T016.
  Acceptance: SPEC algorithm 7–11/FR-003. Partition occurs only when ApplyRestrictions is called after coordinator empty assignment, including zero records; BSD expands exactly, Correct identity defines independent valid/invalid passes and `(  )` is retained. Falsy licenses survive; one-level concatenation, immediate UNKNOWN substring insertion, any star removes last character, BSD expansion, invalid exact match, then truthy Correct and second Correct before Satisfies. Preserve invocation order/throws and early insertion despite later match; run package/private helpers afterward without rewriting licenses or fields.

- [x] T018 [US2] Assert exclusion call traces, all fallbacks and malformed behavior in `target/internal/policy/exclude_test.go`.
  Depends: T011, T013, T015, T017.
  Acceptance: SPEC US2.1–6, Edge Cases, FR-001/003/007. Test UNKNOWN+MIT retention, MIT*, M*IT to M*I, exact BSD, identity-valid versus correctable tokens, invalid exact match, empty excluder throw, null/error distinction, two Correct calls, independent partition passes and empty-data partition failure. Use spies for exact calls and concrete full engine for acceptance; arrays never stringify for matching.

## Phase 5 — Story: Enforce a CI license policy (Priority: P1)

- [x] T019 [US3] Implement PreparePolicies in `target/internal/policy/prepare.go`.
  Depends: T005.
  Acceptance: PLAN WP-04; SPEC algorithm 1/US3.3. Select truthy onlyAllow then truthy failOn override, split selected string on semicolons, JS-trim/omit empty tokens; no selection yields empty lists and malformed selected types fail terminally before resolver. No callable defaults or preflight guard.

- [x] T020 [US3] Implement CLI-only Preflight in `target/internal/policy/preflight.go`.
  Depends: T005; external F-008 diagnostic sink implementation.
  Acceptance: SPEC US3.3/4 and Output Contract. Truthy conflict first; otherwise choose failOn else onlyAllow for comma warning and continue with unchanged option. Emit F-008 events, return emitted PolicyExit for conflict; no local os.Exit or duplicate text formatter.

- [x] T021 [US3] Implement first-violation policy enforcement in `target/internal/policy/enforce.go`.
  Depends: T019; external F-008 diagnostics implementation.
  Acceptance: SPEC US3.1/2/5 and algorithm 12. Strict complete-value failOn versus source onlyAllow good-state accumulation with string substring/array member IndexOf; first violating restricted key emits once, terminal PolicyExit Code=1/Emitted=true. Empty lists/input pass. JS ToString only for diagnostic interpolation; literal ANSI is retained.

- [x] T022 [P] [US3] Test policy preparation/enforcement and callable survival in `target/internal/policy/enforce_test.go`.
  Depends: T019, T021.
  Acceptance: SPEC US3.1–3/5, SC-001/002. Include string versus array membership, empty/whitespace/semicolon policies, callable failOn priority, onlyAllow accumulated good state, exact array comma interpolation, color literals, first violation, no callback/report/general-debug event and no host-process termination.

- [x] T023 [P] [US3] Test preflight fixed bytes and warning continuation in `target/internal/policy/preflight_test.go`.
  Depends: T020.
  Acceptance: SPEC US3.3/4, FR-005. Real F-008 diagnostics produce exact conflict/warning literals including `delimeters` and one LF; conflict precedes comma warning, selected flag name preserved, warning returns nil and leaves commas unchanged. CLI no-scan/help/version ordering verified with owner in T024/T028.

## Phase 6 — Validation

- [x] T024 Add real-selector coordinator sequence tests in `target/test/integration/filtering_policy_timing_test.go` and deliver required wiring expectations to F-003/F-001.
  Depends: T007, T009, T018, T022, T023; external F-003 coordinator, F-004 WP-04-06 NormalizeRecord, F-008 logger, F-001 constructors/preflight wiring.
  Acceptance: PLAN WP-05; SPEC algorithm 0–13/FR-002/006. Assert debug/load, PreparePolicies before resolve, flatten before tokenizer, JS key sort then each NormalizeRecord immediately followed by KeepUnknown, empty replacement before partition, restrictions/private before Enforce, DebugError before normal completion. Help/version precede CLI Preflight; callable construction bypasses it. Owners change their production files, not F-005.

- [x] T025 Add coordinator failure/error-envelope cases in `target/test/integration/filtering_policy_failure_test.go`.
  Depends: T024.
  Acceptance: SPEC US1.2/4, US2.6 and FR-006. Empty and MIT flattened sets plus incoming error/onlyunknown/exclude comma fail Type at tokenizer before normalize/empty/callback/policy; flatten failure prevents tokenizer; normalization failure prevents partition; partition can fail after empty replacement even empty. onlyunknown-empty replaces error exactly, later-empty preserves prior error/null, normal records coexist with CallbackErr; terminal errors suppress rendering/delivery.

- [x] T026 Implement all seven real producing-stage selection fixtures in `target/internal/policy/selection_fixture_test.go`.
  Depends: T025; external F-009 shared ordered DecodeJSON.
  Acceptance: PLAN WP-06; SPEC FR-008/SC-003. Load immutable manifest/coverage/README, verify original hashes/lengths before documented input/expected substitutions; resolve paths relative to test source. For M-onlyunknown/M-unknown/M-exclude/M-whitelist/M-blacklist-replaces/M-private-filter/M-empty-after-filter, run actual applicable F-004 normalization/F-005 producer from selection-input-records.json and options.json, compare complete ordered records to input-records.json, including all field presence/order/types/values. Renderer-input echo tests do not qualify.

- [x] T027 Compose producer-verified results through all five recorded modes in `target/test/integration/filtering_policy_test.go`.
  Depends: T026; external F-006 renderer, F-007 delivery and F-001 integration harness.
  Acceptance: SPEC SC-003 and Output Contract; PLAN WP-06. All seven cases × tree/json/csv/markdown/summary compare manifest-listed report/stdout/stderr bytes and status after record equality, distinguishing raw report from extra console LF. No trimming, line-ending normalization, ANSI stripping, field sorting, invented paths or target-authored expectations.

- [x] T028 Execute independent policy/preflight diagnostic fixtures in `target/test/integration/filtering_policy_diagnostics_test.go`.
  Depends: T027; external F-001 executable/CLI harness.
  Acceptance: SPEC diagnostics/D-failOn, D-onlyAllow, D-conflict. Use each independent manifest's actual argv/records and expected streams/status; run real policy/preflight producers, assert exact stderr/stdout/status1 and scan/callback/render/delivery suppression as applicable. Never substitute empty success stderr. Include warning continuation and conflict-before-scan via spies, with os.Exit confined to main.

- [x] T029 Close coverage gaps and per-scan-state regressions in `target/test/integration/filtering_policy_structural_test.go`.
  Depends: T028; external F-004 P-006 projected-private and P-001-unknown derivation seams.
  Acceptance: PLAN WP-06/07; SPEC SC-001/002/004 and coverage.json. Map every US scenario and algorithm 0–13/fallback to named tests; cover full SPDX inventories, malformed ordering, array membership, literal package whitespace, color manifest comparisons, P-006 truthiness/private-before-policy and P-001-unknown dependencyPath distinction. Successive scans/options and independent Checker instances cannot leak prepared state; immutable tables remain unchanged and Go-map order never controls output. Synthetic records do not prove resolver parity.

## Phase 7 — Polish & Cross-Cutting

- [x] T030 Finalize correction/satisfaction/comparison attribution in `target/THIRD_PARTY_NOTICES.md`, coordinating existing notice ownership and F-004 data entries.
  Depends: T029.
  Acceptance: PLAN WP-01/07; ARCHITECTURE data provenance. Preserve unrelated notices; record actual retrieved URLs, exact versions, SHA256, complete rule/table counts, licenses/attribution and derivation inputs. F-004 owns shared data provenance entries; F-005 supplies verification, not competing copies. Missing exact assets/notices block acceptance rather than permitting substitutions.

- [x] T031 Run bounded target validation and record traceable evidence in `specs/filtering-license-policy/BUILD.md` as Builder-owned handoff.
  Depends: T030 and all prior tasks; integrated target available.
  Acceptance: PLAN WP-07; SPEC SC-001–004. From target run `go test ./internal/spdxcompat ./internal/policy`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker` and bounded target-only tokenizer/SPDX fuzz tests using actual discovered fuzz names. Record actual toolchain/modules, commands/results/failures, asset hashes/counts/notices, seven-case/five-mode byte cells, diagnostics, named structural/branch inventory and owner seam defects. Update execution checkboxes without deleting unfinished work; coordinate living PLAN status with its owner. Claim only static-compat-v1 conformity, never inherited phase PASS, recovered lockfile or historical parity. No live-source gate.

## Implementation Strategy

- **Recommended start**: T001–T005 after early F-001 module bootstrap/F-002 foundation and F-004 WP-04-02. Never wait for final executable acceptance to publish the parser/data foundation.
- **Critical path**: T001 → T002 → T003 → T004 → T005 → T010/T012 → T014 → T017 → T018 → T024 → T025 → T026 → T027 → T028 → T029 → T030 → T031, with all sibling tests and owner handoffs required.
- **Risk areas**: complete independently inventoried SPDX data/rules (T003–T015), verbatim unusual tokenizer and double-correction invocation (T016–T018), normalization/empty/terminal timing (T024–T025), and genuine producing-stage comparisons rather than renderer echoes (T026–T028).
- **Context7**: explicitly queried `/websites/go_dev_doc` on 2026-10-26 for mixed public-library/cmd/internal layout, `go test ./...` and race testing. Returned https://go.dev/doc/modules/layout, https://go.dev/doc/articles/go_command and https://go.dev/doc/articles/race_detector. Supports existing layout and test ordering, not SPDX equivalence or historical provenance; no dependency choice changed.
- **Environment checks**: repository-root inspection found no `.specify/extensions.yml`, setup/prerequisite/agent-context shell scripts, `/memory/constitution.md` or `memory/constitution.md`; no hooks or setup commands were available to execute. No optional supporting research/data-model/contracts/quickstart artifacts were present in the assigned folder. Post-generation gates preserve artifact/one-writer ownership and static baseline; no unresolved design blocker found. Actual missing external implementations/assets remain explicit execution prerequisites, not assumed complete.
- **Handoff**: Builder receives this file plus matching SPEC/PLAN and shared ARCHITECTURE; F-001 owns executable acceptance, F-003 owns coordinator/error timing, F-004 owns parser/data/normalization and F-008 owns fixed emission. Any contract conflict or unavailable selected asset stops its dependent tasks and triggers read-only consistency analysis; do not guess or rewrite those inputs.

### Handoff checklist

- [x] All P1 story tasks T006–T023 complete, including full SPDX functionality.
- [x] Validation T024–T029 and validation commands in T031 pass.
- [x] Builder-owned BUILD.md evidence exists with provenance and static-only claims.
- [x] No unresolved NEEDS CLARIFICATION items; unresolved owner defects explicitly reported.

### Format and coverage validation

31 sequential implementation tasks; phases 2/3/4/9/5/6/2 tasks respectively. US1: 4, US2: 9, US3: 5; all are P1. Seven `[P]` tasks in distinct-file sibling lanes. MVP requires all 18 story tasks (T006–T023), foundations T001–T005 and acceptance/evidence T024–T031; a fixture-only or tiny-SPDX slice is not a viable compliant MVP. Every implementation task uses checklist/ID/exact path plus Depends and Acceptance; all 18 story tasks carry the matching US label. Handoff checkboxes above are gates, not additional coding tasks. Unresolved NEEDS CLARIFICATION: none at decomposition time. Asset and integration prerequisites remain enforced.
