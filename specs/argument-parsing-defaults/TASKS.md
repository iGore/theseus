# Implementation Tasks: Argument Parsing and Defaults (F-002)

**2026-10-27 integration checkpoint:** T021/T022/T025/T031 verified using real
Checker/parser/resolver and executable tests; see latest BUILD checkpoint.
Historical missing-owner notes below no longer block these items. T032/T033
remain unchecked; no whole-use-case completion claim.

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)  
**Architecture**: [shared ARCHITECTURE.md](../ARCHITECTURE.md)  
**Scope**: Full F-002, including its assigned shared model foundation; acceptance is `static-compat-v1`.

## Builder progress — bounded early handoff (2026-10-26)

T001–T019 are now validated and released for early sibling consumption. F-008's
E008 `target/model/errors.go` exists and was consumed read-only. The bounded repair
reproduced and corrected two test-oracle mistakes: NaN preservation cannot use JS
StrictEqual, and `-j` is a unique json prefix even though no explicit j alias
exists. Production semantics are unchanged; new tests also pin ambiguous -c/-s,
cooked spelling and the exact h/v alias map. Full current-target test/race/vet/build
pass, as do both bounded fuzz sessions. See BUILD.md for commands and counts.

Additional early tests cover the immutable five parser cases, expanded defaults,
grammar/isolation and fuzzing (parts of T023/T024/T026–T030); their later full
acceptance gates remain unchecked despite passing early assertions. T020–T022/T025 and root facade/projection were
deliberately not implemented in this bounded assignment. See BUILD.md for exact
contracts, test inventory, commands, selected rules and unresolved work.

## Task Summary

2026-10-27 late leaf handoff: T020 implemented and tested against actual
render/deliver types. T022's all-schema projection assertions pass, but its
combined facade dependency remains open: no target/checker.go or Checker exists.
T023/T024/T026–T030 leaf implementations and acceptance tests are now checked
based on actual existing consolidated test files (defaults_test.go, nopt_test.go,
compatibility_test.go, parser_test.go, fixtures_test.go and fuzz_test.go), not the
initially proposed per-topic filenames. They do not certify the missing facade.
General numeric conversion now lives in model/number.go with regression/fuzz
tests; nopt consumes that one grammar implementation. T021/T025/T031–T033 and
the combined T022 gate remain genuinely incomplete; BUILD.md has current evidence.

2026-10-27 bounded foundation maintenance: T003/T005/T008 strengthened with
Array.LookupIndex/SetIndex/DeleteIndex and private holes. OwnKeys/indexOf skip
holes but retain present Undefined. Dense orderedjson/coercion/identity/extras
have regression tests. Canonical current-package test/race/vet/build and five
bounded fuzz sessions pass after F-001 checksum upkeep. BUILD.md records exact
APIs/counts and required F-003 consumer migration. No future checkbox changed.

Bounded shared-model seam repair (2026-10-26): T003–T005/T008 additionally
validated by lossless key decode/projection/UTF-16 order tests, exhaustive single
UTF-16-unit key round trips, and ErrorValue cause/category/path inspection tests.
The assigned repair also changes F-008 errors.go and two minimal F-009 consumer
callsites; no diagnostic code changed. Full currently present package test/race/
vet/build pass; command build fails because cmd/license-checker is absent.
T020–T022/T025 and remaining late acceptance checkboxes stay unchecked.

| Metric | Count |
|---|---:|
| Total tasks | 33 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 14 |
| Story phases | 12 (6 P1, 3 P2, 3 P3) |
| Validation | 4 |
| Polish / cross-cutting | 1 |
| Parallel opportunities | 11 |
| MVP scope (P1 stories) | 6 story tasks; 22 tasks including setup/foundation |

## Baseline, Ownership and Preparation

- Read SPEC.md, PLAN.md and shared ARCHITECTURE.md in full. No supporting research.md, data-model.md, contracts/ or quickstart.md exists in this requirement folder. Planning research and contracts are embedded in PLAN.md.
- Root `.specify/extensions.yml`, `/memory/constitution.md` and `memory/constitution.md` are absent. There are no executable before_tasks/after_tasks hooks (automatic or optional), commands, conditions or prompts to surface. No repository setup/agent-context update scripts were found; none were run.
- Context7 was explicitly resolved to `/websites/go_dev_doc` and queried for mixed library/command/public/internal package layout on 2026-10-26. https://go.dev/doc/modules/layout supports the prescribed public `model`, private `internal/args`, root facade and separate cmd layout. This confirms organization, not nopt semantics, and does not change architecture.
- This stage produces only this TASKS.md. BUILD.md and all future code/notices are Builder outputs. Never edit SPEC.md, PLAN.md or ARCHITECTURE.md during decomposition. Builder later updates execution checkboxes and the corresponding PLAN work-package checklist without deleting unfinished work.
- No agent installs or executes source/JS/nopt. Read static rule text only. Do not restore or use staged legacy target deletions as implementation or oracle evidence. No fixture regeneration, fabricated captures, new dependency or architecture substitution.

### External dependency references (not F-002 implementation tasks)

| Reference | Required published artifact / owner |
|---|---|
| E001 | F-001 early `target/go.mod`/`target/go.sum`: module `theseus.local/licensechecker`, go 1.26.0, semver/v3 v3.5.0, x/term v0.47.0, x/sys v0.49.0; real Go-tool checksums. No early tidy; no model/Checker/final CLI prerequisite. F-002 never writes these files. |
| E008 | F-008 typed Fault contract in `target/model/errors.go`, with Kind/Stage/Operation/Path/Message/Cause/Unwrap. No duplicate errors definition. |
| E006 | F-006 `target/internal/render/options.go`: RenderOptions Value fields JSON/CSV/Markdown/Summary/Color/Out/CustomFormat/CSVComponentPrefix, published after T008 without renderer implementation dependency. |
| E007 | F-007 `target/internal/deliver/options.go`: sole `DeliveryOptions struct { Files, Out model.Value }`, published after T008 independently of IO/path, diagnostics, export, Checker and CLI. |
| E003 | F-003 single Checker definition/construction in `target/checker.go`, supplying its parser without importing cli; only public facade completion waits for this contract. |
| ECLI | F-001 final executable/wiring in `target/cmd/license-checker/main.go` and `target/internal/cli/production.go`, used only for final integrated validation. |

Missing publication is a scheduling prerequisite, not permission to duplicate a sibling type. An incompatible contract or unavailable static rule source blocks the affected task; report `NEEDS CLARIFICATION` with its ID and exact conflict rather than guess.

## Dependency Graph

```text
T001(E001,E008) -> T002 -> T003 -> T004 -> T005 -----+
                                 +----> T006 [P] -+-> T008 MODEL RELEASE
                         T003 --------> T007 [P] -+
T008 -> E006 + E007 (consumer declarations only; independent sibling work)
T008 -> T009 + T010 [P] -> T011 -> T012 -> T013 -> T014 -> T015 -> T016
T016 -> T017 -> T018 -> T019
T019 -> T020 [P](E006,E007) + T021 [P](E003) -> T022
T022 -> T023 [P] + T024 [P] + T025 [P]
T023,T024,T025 -> T026 [P] + T027 [P] + T028 [P]
T026,T027,T028 -> T029 -> T030 -> T031(ECLI) -> T032 -> T033
```

The model release T008 must not wait for T020, T021, Checker, renderer/delivery implementations or final CLI wiring. Grammar/defaults publish at T016/T019 without those dependencies. The imports remain `cli -> args -> render/deliver -> model`; model imports none of them and internal packages never import root. No cycle is introduced by the late projection.

## Parallelism Guidance

- `[P]` tasks can overlap eligible sibling work in their phase after all listed predecessors complete; markers never override dependencies.
- T006/T007 can overlap ongoing foundation work in separate files; T010 can overlap T009. T020 and T021 have separate files and external gates.
- T023–T025 and T026–T028 use distinct test files. Never let concurrent tasks rewrite the same production file. T005 and subsequent nopt.go changes remain serial.
- Builder may reorder within a phase when dependencies allow but must not skip phases. Early model/parser handoffs release siblings immediately, even though later story acceptance remains pending.

## Task Format Rules

Each implementation task uses `- [ ] T001 [P] [US1] Description with exact file path`, omitting `[P]` unless parallel-safe and `[USN]` outside story phases. Every task has Depends and Acceptance notes. External E references above are explicit dependency gates, not extra tasks.

## Phase 1 — Setup

- [x] T001 Verify the F-001 bootstrap in target/go.mod and target/go.sum and the F-008 contract in target/model/errors.go read-only; record actual toolchain and ownership gates in specs/argument-parsing-defaults/BUILD.md.
  Depends: E001, E008
  Acceptance: PLAN WP-01 prerequisites; ARCHITECTURE definitive bootstrap ownership and pinned versions; do not create or maintain module/error files.

- [x] T002 Inspect nopt 4.0.1 lib/nopt.js and package metadata as static HTTP text, resolve the selected abbreviation/path rules, and start URL/hash/license/conformance evidence in specs/argument-parsing-defaults/BUILD.md.
  Depends: T001
  Acceptance: PLAN WP-02 provenance; SPEC FR-006/009. Record actual retrieved URLs, transitive selections and hashes; never execute/install downloads. Retrieval failure blocks the port, not grammar coverage.

## Phase 2 — Foundation

Shared grammar is foundational to the P1 parser contract even though expanded dependency-grammar acceptance belongs to P3. This preserves PLAN WP-01 -> WP-02 -> WP-03 order without falsely postponing grammar implementation until after its consumers.

- [x] T003 Define model.Value tags, JSString UTF-16 storage/adapters, reference-bearing arrays/objects/functions, ErrorValue and IEEE-754 numbers in target/model/value.go.
  Depends: T002
  Acceptance: PLAN WP-01; ARCHITECTURE Shared ordered values. Undefined is zero value; preserve Null, Infinity/NaN, isolated surrogates, function display/source/properties and reference identity without executing functions.

- [x] T004 Implement NewObject/Set/Get/Lookup/Delete/Keys and ordinary get/set prototype behavior in target/model/object.go.
  Depends: T003
  Acceptance: PLAN WP-01; SPEC FR-005/007. Distinguish missing/present Undefined, preserve overwrite/reinsert slots, enumerate indices 0..4294967294 first; model inherited constructor/toString/hasOwnProperty and __proto__ accessor separately from own data storage.

- [x] T005 Implement Truthy, StrictEqual, ToString, IndexOf, OwnKeys, Property, JSCompare and UTF-16 substring/length/trim in target/model/value.go using target/model/object.go operations.
  Depends: T004, E008
  Acceptance: PLAN WP-01; ARCHITECTURE operation table. Recursive array coercion, JS numeric spelling, strict identity and UTF-16 comparison must replace Go fmt/map/rune shortcuts; unsupported receivers/access return typed Faults.

- [x] T006 [P] Define ParseOptions and ScanOptions separate full-bag wrappers and RawResult Values/Original/Cooked/Remain in target/model/options.go.
  Depends: T004
  Acceptance: PLAN WP-01 contracts; SPEC FR-002/007/008. Preserve the Values pointer, unknowns and arbitrary typed values; wrappers never parse or insert defaults and do not declare consumer view types.

- [x] T007 [P] Define snapshotted CWD/current two-prefix Argv/copied Env/writers/TTY/clock Environment in target/model/environment.go.
  Depends: T003
  Acceptance: PLAN WP-01; ARCHITECTURE Options/outcomes. Snapshot caller token/map inputs without chdir, environment mutation or automatic scan/defaults; mutable bags remain invocation-owned.

- [x] T008 Test and publish the early model contracts through target/model/value_test.go, target/model/object_test.go, target/model/options_test.go and target/model/environment_test.go.
  Depends: T005, T006, T007
  Acceptance: PLAN WP-01 exit: run go test ./model from target/. Cover all tags/truthiness/identity, NaN/zero, recursive arrays, JS number spelling, missing/Undefined/null/false, index boundaries/ordinary keys/reinsertion, own/inherited/prototype cases, UTF-16 supplementary/isolated units and typed errors. Release model to siblings now, independently of parser and CLI completion.

- [x] T009 Implement args.Context and concrete args.New parser snapshots in target/internal/args/context.go.
  Depends: T008
  Acceptance: PLAN WP-02 contracts. Inject CWD/Argv/Home/ColorSupport/Warnings; nil argv selects current while non-nil empty stays supplied; no native one-prefix adaptation or ambient cwd/env mutation.

- [x] T010 [P] Encode the complete ordered schema and defensive Known/Shorts copies in target/internal/args/schema.go.
  Depends: T008
  Acceptance: SPEC FR-001, complete 25-row schema and SC-001; exactly h/v explicit aliases, case-sensitive names, literal customFormat {} schema, no invented -j/-c/-s aliases or fixed lossy flag struct.

- [x] T011 Port token cooking, aliases/short expansion, abbreviations, equals/separate values, Boolean false, repeated no- toggles, terminator and positionals in target/internal/args/nopt.go.
  Depends: T009, T010
  Acceptance: PLAN WP-02; SPEC FR-002/006 and D-NOPT. Always slice two helper prefixes; unknown bare options never consume adjacent operands; ambiguous abbreviations remain unknown; no generic Go flag/Kong substitution or fixture switch parser.

- [x] T012 Implement known-value validation, last-valid known scalars, ordered repeated unknowns and unknown equals number/true/false/null coercion in target/internal/args/nopt.go.
  Depends: T011, E008
  Acceptance: ARCHITECTURE nopt choices; PLAN WP-02. Invalid known values warn/remove at parser timing on injected stderr; unsupported CLI customFormat warns/drops rather than JSON decoding; preserve selected repetition and malformed-value behavior structurally.

- [x] T013 Implement out/customPath/files typed POSIX path normalization and HOME ~/ expansion in target/internal/args/nopt.go.
  Depends: T012
  Acceptance: SPEC US3 scenario 4, FR-007; PLAN WP-02. Resolve relative paths against injected cwd, retain absolute paths/dot-segment rules, leave start and String payload whitespace exact; no competing public nodepath adapter or global chdir/env changes.

- [x] T014 Complete Raw and equivalent Values.argv original/cooked/remain bookkeeping in target/internal/args/nopt.go.
  Depends: T013
  Acceptance: SPEC FR-002 and Output Contract. Preserve sequence and input slice immutability; Raw inserts no defaults. Declare detailed compatible cooked normalization, not historical serialized-byte parity.

- [x] T015 Add exhaustive schema and raw grammar tables in target/internal/args/schema_test.go and target/internal/args/nopt_test.go.
  Depends: T014
  Acceptance: PLAN WP-02 exit; SPEC SC-001/003. Test all 25 positive and appropriate absence/invalid cases, aliases/casing, Boolean true/false, exact string whitespace, all three paths including HOME, repetition/ambiguity/malformed/customFormat warnings, terminator and bookkeeping; five fixtures alone are insufficient.

- [x] T016 Publish selected-rule grammar/provenance and early parser contracts in specs/argument-parsing-defaults/BUILD.md after testing target/internal/args/nopt_test.go.
  Depends: T015
  Acceptance: PLAN WP-02 exit; run go test ./model ./internal/args from target/, record actual results and full chosen compatible rules. No E003/E006/E007/ECLI wait; F-002 never edits sibling declarations to unblock progress.

## Phase 3 — Story: Select options without losing intent (Priority: P1)

- [x] T017 [US1] Implement internal clean and the complete sequential Defaults algorithm in target/internal/args/defaults.go.
  Depends: T016
  Acceptance: PLAN WP-03; SPEC FR-004/005 and ordered table steps 1–7. Clean removes only argv; nil input cleans current argv; same supplied object mutates. Color Undefined uses exact support, truthy json/markdown/csv overrides false, start uses truthiness/cwd, relativeLicensePath becomes Boolean, direct becomes numeric 0 or positive Infinity; summary never overrides color.

- [x] T018 [US1] Compose Parse exactly once and implement current-argv-only Has in target/internal/args/nopt.go using target/internal/args/defaults.go.
  Depends: T017
  Acceptance: SPEC FR-003/004 and US1 scenarios 1–4; Has reparses current cooked exact --name/--no-name tokens, not a supplied earlier argv/bag/value. Clean remains internal and unknown properties survive.

- [x] T019 [US1] Test P1 raw/clean/parse/has contracts and publish usable parser/defaults in target/internal/args/parser_test.go.
  Depends: T018
  Acceptance: SPEC US1 scenarios 1–4 and SC-002. Assert omitted/false/true, h/v without exit selection, simultaneous modes and production+development, current versus supplied argv, --colorful nonmatch, nil versus empty argv, support independence, no stdout/file effects except dependency warnings. Publish without late facade/consumer gates.

- [x] T020 [P] [US1] Declare CLIInputs and implement Inputs(model.ParseOptions) CLIInputs in target/internal/args/inputs.go consuming the published render.RenderOptions and deliver.DeliveryOptions.
  Depends: T019, E006, E007
  Acceptance: PLAN WP-04 and all-25 handoff table; ARCHITECTURE definitive carrier ownership. Options/Scan retain unchanged full Values pointer; missing view fields remain Undefined. No model/CLI duplicate DeliveryOptions, consumer redefinition, policy parsing or application mode selection.

- [x] T021 [P] [US1] Expose Raw/Parse/Defaults/Has/Known/Shorts through the single Checker facade in target/parser.go with facade tests in target/parser_test.go.
  Depends: T019, E003
  Acceptance: PLAN WP-04 and ARCHITECTURE callable mapping. Reuse F-003 Checker/parser construction, preserve errors/warnings and defensive schema copies; no second Checker, root import from internal packages, exported clean, CLI import or construction-time scan/defaults.

- [x] T022 [US1] Test every schema-row projection and handoff identity in target/internal/args/inputs_test.go.
  Depends: T020, T021
  Acceptance: PLAN WP-04 exit; SPEC FR-007/008, SC-001. All 25 fields/unknowns survive Scan; direct stays Value, csv stays in original bag, out reaches render and delivery, files never removes out, arbitrary callable customFormat retains identity, missing fields are Undefined, simultaneous modes/production+development persist. Hand native-prefix tests to F-001; do not implement its adapter, refresh-after-scan or exit policy here.

## Phase 4 — Story: Apply the same ordered defaults (Priority: P2)

- [x] T023 [P] [US2] Add every ordered default branch and repeated-call test in target/internal/args/defaults_test.go.
  Depends: T022
  Acceptance: SPEC US2 scenarios 1–4, SC-002; PLAN WP-03. Empty supplied object gains only four defaults, same identity/unrelated fields survive, summary leaves color/start untouched, omitted input parses/cleans current argv, and second defaults turns direct 0 into Infinity.

- [x] T024 [P] [US2] Exercise arbitrary typed caller values, presence and injected support identity (consolidated in target/internal/args/defaults_test.go).
  Depends: T022
  Acceptance: SPEC edge cases and ordered table; PLAN WP-03. Test present Undefined versus missing, explicit null/false, callable/array/object truthiness, direct true/string 'false'/zero/NaN, start falsy fallback and exact false/true/support-object fallback/structured override. Null Value is not the omitted object branch; never serialize Infinity as null.

- [x] T025 [P] [US2] Test non-defaulting ScanOptions/callable handoff and defaults stream boundaries in target/options_boundary_test.go.
  Depends: T022, E003
  Acceptance: SPEC FR-008 and US2 independent test; PLAN WP-03/04. Construction and wrapping an empty Scan bag insert no color/start/direct fields; helper calls produce no ordinary stdout/files. Use construction spies/contracts without requiring completed scanning; hand actual Scan no-default assertions to F-003.

## Phase 5 — Story: Retain dependency parser grammar (Priority: P3)

- [x] T026 [P] [US3] Add documentary unknown/coercion/abbreviation/terminator acceptance scenarios (consolidated in target/internal/args/nopt_test.go and parser_test.go).
  Depends: T023, T024, T025
  Acceptance: SPEC US3 scenarios 1–5, SC-003; unknown equals 1000 is numeric, adjacent 1000 stays positional, json false/-- termination and --prod expansion hold; clean removes only argv and path versus start differs exactly.

- [x] T027 [P] [US3] Test selected compatible repeat/ambiguity/malformed-value and warning behavior in target/internal/args/compatibility_test.go.
  Depends: T023, T024, T025
  Acceptance: PLAN WP-02/05; ARCHITECTURE nopt choices. Assert last valid known scalar, ordered unknown accumulation, ambiguous-as-unknown, repeated no- toggles, malformed/missing typed values, customFormat warning/drop, category/stream/removal and cooked sequence; never invent historical warning bytes.

- [x] T028 [P] [US3] Test defensive tables, independent parser contexts and immutable caller argv (consolidated in target/internal/args/schema_test.go and parser_test.go).
  Depends: T023, T024, T025
  Acceptance: SPEC FR-001/002/003, SC-003; PLAN WP-02/03. Mutating Known/Shorts copies cannot affect later calls; current/supplied argv and bookkeeping do not leak across parsers, aliases combine deterministically, no ambient terminal/env dependence.

## Phase 6 — Validation

- [x] T029 Add immutable five-case parser manifest acceptance in target/internal/args/fixtures_test.go reading specs/fixtures/source-derived/parser/manifest.json and its profile README.md/coverage.json.
  Depends: T026, T027, T028
  Acceptance: SPEC US3 scenario 6 and SC-004; PLAN WP-05. Resolve fixture paths independently of test cwd, verify provided original hashes/lengths only where supplied, add two helper prefixes to user argv, substitute only documented <ROOT> in copies, decode expected <Infinity> numerically. Assert defaults/direct/structured-color/paths/repeated-defaults exact typed fields, presence and no argv; no JSON indentation/key-order byte comparison or expectation rewriting.

- [x] T030 Add deterministic injected-context argv and ordered-object mutation fuzz targets in target/internal/args/fuzz_test.go and target/model/fuzz_test.go.
  Depends: T029
  Acceptance: PLAN WP-05; SPEC SC-002/003. Seed documented edges; assert no unexpected panic, stable token bookkeeping, presence/enumeration invariants, determinism and no cross-parser mutation. Do not invent idempotent defaults or target-generated expected fixtures. Run seed tests and bounded fuzz sessions and record actual invocation/duration.

- [x] T031 Run target-only build/test/race/vet and record commands/results/toolchain and external integration blockers in specs/argument-parsing-defaults/BUILD.md.
  Depends: T030; ECLI only for final integrated build/commands requiring executable wiring
  Acceptance: PLAN WP-05. From target/ run go test ./model ./internal/args, then go test ./..., go test -race ./..., go vet ./... and go build ./cmd/license-checker when wiring exists. Record failures or unrun commands explicitly, not success by inference; missing ECLI does not delay local parser/model tests or published contracts. Final completion waits for available integrated evidence or an explicit outstanding integration blocker, never a live differential run.

- [x] T032 Audit full schema/branch/grammar/fixture coverage and the cycle-free ownership graph in specs/argument-parsing-defaults/BUILD.md against target/internal/args/inputs_test.go and target/parser_test.go.
  Depends: T031
  Acceptance: SPEC FR-001..009, SC-001..004; PLAN WP-04/05 exits. Map each requirement/story to actual tests and results, all 25 carriers and five IDs; confirm model has no inward imports and no duplicate Checker/consumer/error/module ownership. Sibling report-byte tests are not parser evidence; unrun integrated work remains visibly outstanding.

## Phase 7 — Polish & Cross-Cutting

- [x] T033 Finalize port attribution in target/THIRD_PARTY_NOTICES and F-002 conformance/ownership handoff in specs/argument-parsing-defaults/BUILD.md.
  Depends: T032
  Acceptance: PLAN WP-02/04/05; SPEC FR-009. Preserve upstream licenses/actual static hashes and coordinate append-only notices with other owners. Disclose static-compat-v1, B-001 waived not authenticated/resolved, B-002 selected not historical lock, compatible bookkeeping/warning/model/color cells; hand F-001 native-prefix/all-25 wiring, F-003 no-default Scan, F-006 support detection and F-009 custom-format interpretation without implementing their scope. No release/parity/phase PASS assertion or automated source comparison.

## Implementation Strategy

- **Recommended start**: T001–T008; publish the shared model immediately and let F-006/F-007 declare their view types without waiting for their implementations.
- **Critical path**: E001/E008 -> T001–T008 -> T009/T010 -> T011–T019 -> T020(E006/E007) and T021(E003) -> T022 -> story acceptance -> T029–T033. Early model, grammar and defaults are independently releasable; final F-001 integration is downstream, not a bootstrap prerequisite.
- **Risk areas**: T004/T005 prototype/UTF-16/coercion semantics; T011–T014 full selected grammar/path/validation behavior beyond fixtures; T020/T021 external declarations and signatures; T029 integrity/sentinel handling. Stop only the affected work on real contract conflicts; never shrink functionality to five fixtures.
- **MVP scope**: T017–T022 (US1) plus T001–T016 prerequisites. This delivers a callable parser and carrier handoff, not a standalone scan/report executable. P1 smoke verification is T019/T021/T022; full F-002 acceptance additionally requires all P2/P3 and validation tasks.
- **Handoff checklist**:
  - All six P1 tasks complete and their dependency publications verified.
  - All remaining story and validation tasks pass, or outstanding integration blockers are explicitly reported without completion claims.
  - Builder-owned BUILD.md contains actual technical evidence, provenance and notices.
  - No unresolved NEEDS CLARIFICATION item is hidden by a guessed replacement.

## Format and Gate Recheck

33 sequential tasks: setup 2, foundation 14, US1 6, US2 3, US3 3, validation 4, polish 1. Eleven `[P]` tasks: T006, T007, T010, T020, T021, T023–T028. Every task contains an exact path and explicit Depends/Acceptance; only story tasks carry their matching US label. Dependency edges are forward executable and acyclic, with external declaration gates kept out of the early model/grammar release. Architecture, plan and specification are unchanged. No unresolved design clarification exists at decomposition time; publication prerequisites remain explicit gates. Hand this TASKS.md with SPEC.md, PLAN.md and shared ARCHITECTURE.md to Builder; if a real coverage/contract conflict emerges, request a read-only consistency pass rather than editing upstream artifacts.
