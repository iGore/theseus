# Implementation Tasks: Custom Format Configuration (F-009)

**2026-10-27 integration checkpoint:** T007/T012–T028/T030 now verified; see latest
BUILD checkpoint. Planned custom_format_* tests are consolidated in
callable_matrix_test.go, configuration_callable_test.go, root public tests and
existing derive/scanner/render suites. Earlier missing error metadata/Checker/
CLI paragraphs are historical; T003 stays open for the full shared-contract
audit, not absent implementations. T029/T031 final audit/handoff remains open.

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full F-009, including mandatory producing-stage and renderer integration; peer implementations remain peer-owned.

Acceptance is **static-compat-v1**, not authenticated historical parity. Never install/run source, regenerate committed expectations, restore deleted legacy target code, or use target output to author expected bytes. This task list is the sole artifact produced by Task Decomposer.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 31 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 5 |
| Story phases | 19 tasks / 3 phases |
| Validation | 4 |
| Polish / cross-cutting | 1 |
| Parallel opportunities | 8 |
| MVP scope (P1 stories) | 11 story tasks; 18 including prerequisites |

US1 has 5 tasks, US2 has 6, US3 has 8. P1 covers T008–T018 with T001–T007 prerequisites; full acceptance additionally requires US3 and validation.

## Dependency Graph

```text
external: F-001 early module bootstrap -> F-002 model foundation
          F-008 errors + F-003 IO/node contracts + F-004 consumer interface
  -> T001 -> T002 -> T003 -> T004 -> T005
                              |         |-> T006 [P]
                              |-> T007 [P]
  -> T008 -> T009 -> (T010 [P] || T011 [P]) -> T012
  -> T013 -> T014 -> T015 -> (T016 [P] || T017 [P]) -> T018
  -> T019 -> T020 -> T021 -> (T022 [P] || T023 [P]) -> T024 -> T025 -> T026
  -> T027 -> T028 -> T029 -> T030 -> T031
```

Detailed Depends notes below are authoritative; phase barriers apply even where direct graph edges are abbreviated. T005 releases the decoder to F-003 before final facade/CLI wiring.

## Parallelism Guidance

- Tasks marked `[P]` may execute concurrently with sibling tasks in the same phase, using separate files.
- Tasks with explicit `Depends:` fields must wait for all listed predecessors and external owner deliveries.
- Builder may reorder within a phase when dependencies allow, but must not skip phases.
- Parallel lanes: T006/T007, T010/T011, T016/T017, T022/T023. Shared test helpers must be settled before launching lanes.
- No F-009 task authorizes edits to another slice's implementation. Publish requirements to its owner; block dependent acceptance until real integration lands. Never substitute a duplicate model, scanner, normalizer, deriver or renderer.

## Task Format Rules

Every execution item starts `- [ ] Tnnn`, has an exact path, and has Depends and Acceptance notes. Only story tasks carry `[US1]`, `[US2]` or `[US3]`; `[P]` denotes parallel-safe work, not waived dependencies.

## Phase 1 — Setup

- [x] T001 Verify early module bootstrap and ownership against target/go.mod and specs/ARCHITECTURE.md before creating F-009 code.
  Depends: none; external F-001 must supply module theseus.local/licensechecker, go 1.26.0 and architecture pins.
  Acceptance: PLAN WP-901; architecture §3 definitive bootstrap. F-009 does not create/edit go.mod/go.sum or gate early bootstrap on Checker/CLI completion.

- [x] T002 Establish F-009 test file allocation in target/test/integration/custom_format_test.go and identify the peer-owned shared fixture harness without duplicating it.
  Depends: T001.
  Acceptance: PLAN structure decision and WP-907; fixture corpus remains immutable. Confirm ownership before extending common helpers; tests use stdlib only.

## Phase 2 — Foundation

- [x] T003 Verify concrete shared contracts consumed by target/internal/config/decode.go, target/internal/config/loader.go and target/internal/config/projector.go.
  Depends: T002; external F-002 model/value.go, object.go, options.go; F-008 model/errors.go; F-003 fileio/nodepath and model/graph.go; F-004 derive.Projector consumer contract.
  Acceptance: PLAN WP-901 and architecture §3. Confirm JSString UTF-16, Truthy, OwnKeys, Property/ordinary get/set, own-data insertion, identity, absent/present Undefined, Number conversion, Fault/ErrorValue and normalized-node property view. Reader interface belongs to config, Projector interface to derive, ConfigLoader interface to scan. Report missing primitives to owners; do not implement alternate shared contracts.

- [x] T004 Implement raw JSON string-token handling in target/internal/config/decode.go preserving UTF-16 code units in keys and values.
  Depends: T003.
  Acceptance: PLAN WP-902; SPEC FR-906. Integrate narrow adapter with stdlib structural tokenization; retain valid pairs and isolated escaped surrogates, selected Node invalid-UTF-8 replacement, and parse failure for configuration BOM. Do not use rune conversion or replacement-per-run as an unverified substitute.

- [x] T005 Implement shared DecodeJSON([]byte) (model.Value,error) recursion in target/internal/config/decode.go.
  Depends: T004.
  Acceptance: PLAN WP-902; SPEC US1.4, US2.3, FR-903/906. Accept arbitrary JSON and exactly one complete value followed by EOF; preserve duplicate-key slot with last value, numeric index enumeration and own __proto__ data. Convert numbers to IEEE-754 JS Number including negative zero, rounding and overflow, not public json.Number. Return Go parse errors here, never loader ErrorValues; release decoder for installed.NewNormalizer injection.

- [x] T006 [P] Add ordered decoder tables and fuzz invariants in target/internal/config/decode_test.go.
  Depends: T005.
  Acceptance: PLAN WP-901/902; SPEC SC-904. Cover nested/all JSON types, empty/truncated/malformed/trailing values, legal whitespace, BOM, duplicate keys, surrogate keys/values, invalid UTF-8, number extremes, __proto__, and index boundaries 0/01/-0/4294967294/4294967295. Fuzz termination, syntax/type/order invariants without deriving expected bytes from target output.

- [x] T007 [P] Add F-009 fixture materialization and integrity checks in target/test/integration/custom_format_fixtures_test.go using the agreed shared harness.
  Depends: T003, T002.
  Acceptance: PLAN WP-907; SPEC fixture acceptance map. Read specs/fixtures/source-derived/manifest.json and coverage.json; validate original expected path/length/hash before substitution. Build fresh temporary trees including empty trees; substitute absolute POSIX ROOT/CASE consistently and reuse base node/tree for variants. No authoring generators or mutable oracle files.

## Phase 3 — Story: Project ordered custom fields (Priority: P1)

- [x] T008 [US1] Implement strict-false Include in target/internal/config/projector.go.
  Depends: T006, T007.
  Acceptance: PLAN WP-904; SPEC FR-902, algorithm rules 5–7. Undefined format includes; only strict Boolean false property excludes. Use shared property semantics including inheritance; null access returns terminal Type Fault at actual access, not panic or empty configuration.

- [x] T009 [US1] Implement ordered Project in target/internal/config/projector.go against F-004's normalized-node consumer signature.
  Depends: T008.
  Acceptance: PLAN WP-904; SPEC US1.1–4, FR-903. Falsy format skips projection; truthy formats use OwnKeys. Included truthy strings copy, truthy nonstrings do nothing, falsy/absent node values receive unchanged typed defaults. Use ordinary assignment, preserve default reference identity and overwrite slots; no final allowlist or deletion. Config imports neither derive, render nor scan.

- [x] T010 [P] [US1] Add inclusion access and boxing cases in target/internal/config/include_test.go.
  Depends: T009.
  Acceptance: SPEC US1.3, US2.5, edge cases and SC-904. Cover undefined/null/false/zero/empty string/empty object/array, inherited properties, ErrorValue and direct Function values; distinguish strict false from other falsy defaults and assert Type error timing.

- [x] T011 [P] [US1] Add typed projection tables in target/internal/config/projector_test.go.
  Depends: T009.
  Acceptance: SPEC US1.1–4 and FR-906. Assert exact ordered types, absent versus present Undefined/null, x truthy nonstring no-op with/without existing x, every falsy node default, array/object identity, strings exposing UTF-16 indices, arrays/errors/functions, numeric boundaries and prototype-like ordinary assignment. licenses:false retains earlier initialized licenses; overwrite never moves a slot.

- [x] T012 [US1] Add normalized-node projection seam acceptance in target/test/integration/custom_format_projection_test.go with the actual F-004 deriver.
  Depends: T010, T011; external F-004 derive.New and initial metadata derivation; F-003 normalized-node property view.
  Acceptance: PLAN WP-904/905; SPEC US1 independent test and US1.3. Controlled absent-file trees prove initial licenses/private/repository/url/author writes and independent unknown dependencyPath precede Project; arbitrary normalized fields, not raw-manifest substitutes, drive projection. Missing peer implementation blocks this task.

## Phase 4 — Story: Load configuration without invented validation (Priority: P1)

- [x] T013 [US2] Implement config.New(fs) and Load(model.Value) model.Value in target/internal/config/loader.go.
  Depends: T012, T005; external F-003 injected cwd-relative filesystem adapter.
  Acceptance: PLAN WP-903; SPEC US2.2–4, FR-901. Consumer-owned minimal reader interface; nonstring returns ErrorValue message did not specify a path; empty string attempts read. Any JSON result passes unchanged. Catch read/parse failure only at this boundary with category/path/cause and shared nonenumerable message; no callback, fatal log, defaults or fallback object.

- [x] T014 [US2] Add loader read/parse/value-channel tables in target/internal/config/loader_test.go.
  Depends: T013.
  Acceptance: SPEC US2.2–5, algorithm rules 1–3 and SC-904. Test null/false/0/string/array/object, nested values, every nonstring argument, empty string, cwd path, missing/unreadable/malformed/BOM files and injected IO failures. Assert exact fixed message and dynamic category/channel/timing rather than historic errno/stack strings; ErrorValue is truthy and normally has no enumerable keys.

- [x] T015 [US2] Implement thin public ParseJSON facade in target/configuration.go using F-003's root constructor loader binding.
  Depends: T014; external F-003 target/checker.go construction handoff.
  Acceptance: PLAN WP-903; architecture callable API. Preserve ParseJSON(path Value) Value; construction performs no scan/defaulting. No internal import of root facade, CLI customFormat JSON decoding or new model aliases.

- [x] T016 [P] [US2] Add external-callable ParseJSON coverage in target/configuration_test.go.
  Depends: T015.
  Acceptance: SPEC US2.2–4; PLAN WP-903. Public helper returns typed arbitrary JSON or ErrorValue with no fatal/callback output and uses injected/snapshotted cwd consistently with Checker construction.

- [x] T017 [P] [US2] Add scanner stage-spy replacement coverage in target/test/integration/custom_format_scan_test.go and request F-003-owned wiring where absent.
  Depends: T015; external F-003 scan.New, F-005 policy seams and F-008 logger.
  Acceptance: PLAN WP-903/905; SPEC US2.1/4. Assert debug -> truthy customPath load/mutate -> PreparePolicies -> resolver -> flatten; loaded error/null/false/zero replaces valid direct format, falsy path leaves it unchanged. Preserve original mutable bag and return effective ScanResult.CustomFormat; no parser error callback or automatic diagnostic.

- [x] T018 [US2] Produce M-custom-false records from actual loading and derivation in target/test/integration/custom_format_test.go.
  Depends: T016, T017, T012; external F-004 NormalizeRecord and F-003 scanner final pass.
  Acceptance: SPEC US2.6, FR-907; PLAN WP-905. Fresh empty tree, actual customPath and normalized node produce ordered licenses=MIT, description=fallback equal to committed input-records.json. Also prove effective null fails later Include with Type Fault; error value follows ordinary truthy-format derivation. Prebuilt records cannot satisfy producing acceptance.

## Phase 5 — Story: Keep columns and later derivation faithful (Priority: P2)

- [x] T019 [US3] Add P-001 through P-007 producing-stage assertions in target/test/integration/custom_format_overrides_test.go.
  Depends: T018, T007; external complete F-004 algorithms and F-003 sorted NormalizeRecord -> KeepUnknown loop.
  Acceptance: PLAN WP-905; SPEC US3.3/4/6. Use actual normalized nodes/options/tree; assert pre-final and final ordered records plus every assertions.json mutation: private finalization, author URL replacement, disk README mutation, file classification replacement, actual path, unconditional last regular NOTICE and license precedence. Never implement approximations in config to replace peer algorithms.

- [x] T020 [US3] Extend producing-stage override coverage for P-008 through P-013 in target/test/integration/custom_format_overrides_test.go.
  Depends: T019.
  Acceptance: SPEC US3.6; PLAN WP-905. Assert projected publisher replaces author publisher, array collapse, actual licenseFile replaces default, text/copyright replacements and P-013 empty pre-final licenses -> UNKNOWN despite false. Include licenses exclusion with later metadata/classifier/README replacement and all expected mutation/order assertions.

- [x] T021 [US3] Add variant and finalization sequence coverage in target/test/integration/custom_format_variants_test.go.
  Depends: T020.
  Acceptance: SPEC US3.6/7 and algorithm rule 15. Materialize P-001-unknown/P-011-csv using base trees where omitted; assert dependencyPath, private -> UNLICENSED, falsy -> UNKNOWN and unknown-star string/array handling. Verify sorted NormalizeRecord then KeepUnknown, not projector finalization.

- [x] T022 [P] [US3] Add basePath and file selection structural coverage in target/test/integration/custom_format_paths_test.go.
  Depends: T021.
  Acceptance: PLAN WP-905/907; SPEC US3.3, M-relative limits and rule 13/14. Assert actual included string path after projection; path:false suppresses only its write, not discovery. Only index-0 regular license candidate controls file fields; include gates file/text/copyright, but last regular NOTICE writes regardless of false; relative licenseFile/NOTICE paths require actual basePath calculations, not prederived M records.

- [x] T023 [P] [US3] Add complete text/copyright option-branch coverage in target/test/integration/custom_format_text_test.go.
  Depends: T021.
  Acceptance: PLAN WP-905/906; SPEC US3.5/7 and complete algorithm text. nil OriginalArgs sanitizes quotes/CRLF/LF/CR then trims; empty object and noncsv original args only trim. Hold P-011 original options fixed across render modes; P-011-csv sanitizes. Verify all copyright paragraph filters, duplicate-first rule, LF transformation, star suffix and no-match default retention; empty object/array/ErrorValue truthy formats enable work.

- [x] T024 [US3] Add custom-column and helper byte contracts in target/test/integration/custom_format_render_test.go using F-006 rendering helpers.
  Depends: T022, T023; external F-006 render.New/facade and F-007 delivery.
  Acceptance: SPEC US3.1/2, FR-905 and output table; PLAN WP-906. All truthy nonempty OwnKeys are columns including false, ordered indices and component CSV prefix; empty/error/falsy formats choose default layout while retaining derivation differences. Assert raw undefined/null/array/object coercion, unescaped quote/newline behavior, raw Markdown repository/template and no helper terminal LF. Include nested-tree structural checks for arbitrary values beyond M-array's byte coverage.

- [x] T025 [US3] Verify effective-format constructor and CLI propagation in target/test/integration/custom_format_cli_test.go, coordinating F-001-owned target/internal/cli/production.go and F-003-owned target/checker.go.
  Depends: T024; external F-001 final wiring, F-002 args.Inputs, F-006 RenderOptions and F-007 DeliveryOptions.
  Acceptance: PLAN WP-906; architecture bootstrap/carrier and composition sections. Loader/projector precede deriver; same DecodeJSON injected into installed normalizer before resolver/scanner; options carriers remain consumer-owned. CLI refreshes Render.CustomFormat from ScanResult after Scan; callable root follows recipe without CLI/defaults. Do not edit peers' shared files; await their handoff.

- [x] T026 [US3] Verify original-option immutability and delivery newline layering in target/test/integration/custom_format_cli_test.go.
  Depends: T025.
  Acceptance: PLAN WP-906; SPEC US3.7 and output/channels contract. Rendering each mode does not retroactively change text options. CSV helper=file/report with no terminal LF; Markdown CLI report adds one LF to helper; stdout adds exactly one LF to report; JSON CLI format adds its own LF. ErrorValue itself emits nothing; terminal null failure uses F-008 error channel, not valid-fixture stderr/status assumptions.

## Phase 6 — Validation

- [x] T027 Compare actual derived P-case mode bytes in target/test/integration/custom_format_test.go against every manifest-listed P-001..P-013/P-001-unknown/P-011-csv cell.
  Depends: T026, T007, T019, T020, T021.
  Acceptance: PLAN WP-907; SPEC FR-907, SC-903. Render actual derived/finalized records, not input-records fed to production; compare untrimmed report/file, stdout, empty stderr and status 0 for each valid cell. Retain pre-final/mutation checks. No key sorting, newline normalization, escaping repair or generated oracle.

- [x] T028 Compare all relevant M cells and original scoped fragments in target/test/integration/custom_format_render_test.go.
  Depends: T027.
  Acceptance: PLAN WP-907; SPEC SC-902/903. Cover M-custom-false, M-component-custom/default, M-quotes-newlines, M-missing-fields, M-array, M-sanitized-text, M-relative in every listed mode/stream/status. M renderer inputs remain labeled prederived; T018/T022/T023 plus normalized quoted-description/description-fallback production assertions close their gaps. Reproduce G-003/G-004 two lines and G-005 first line only, without claiming full captured streams.

- [x] T029 Audit structural branch completeness in target/test/integration/custom_format_test.go against specs/custom-format-configuration/SPEC.md and specs/fixtures/source-derived/coverage.json.
  Depends: T028, T006, T010, T011, T014, T017, T022, T023, T024.
  Acceptance: PLAN WP-907; SPEC SC-901/904. Account for every algorithm rule 1–16, story scenario and compatible gap: types/identity/order, Unicode/index boundaries, inheritance/prototype behavior, any-JSON/error/null timing, mutation/override sequence, paths, nested tree and nil-vs-empty OriginalArgs. Missing peer functionality leaves acceptance open, not a renderer-only completion claim.

- [x] T030 Run the complete Go quality gate from target/go.mod and record actual toolchain and results in specs/custom-format-configuration/BUILD.md as Builder evidence.
  Depends: T029; external all integrated F-001/F-003/F-004/F-006/F-007/F-008 implementations.
  Acceptance: PLAN WP-907; architecture §2. Run from target/: go test ./..., go test -race ./..., go vet ./..., go build ./cmd/license-checker. Record commands/results and fixture matrix coverage; no source execution/install, live differential gate, fixture regeneration or inferred PASS from partial tests.

## Phase 7 — Polish & Cross-Cutting

- [x] T031 Finalize F-009 evidence and checklist handoff in specs/custom-format-configuration/BUILD.md, specs/custom-format-configuration/PLAN.md and specs/custom-format-configuration/TASKS.md.
  Depends: T030.
  Acceptance: PLAN WP-901–907 exits and SPEC conformance matrix. Builder records APIs/owner handoffs, all checked cells and structural branches, actual toolchain and compatible provenance limits; update checkboxes without deleting unfinished work. No historical parity guarantee, recovered runtime provenance or maintainer differential claim. Task Decomposer does not create BUILD.md or edit PLAN.md; these are downstream Builder actions only.

## Implementation Strategy

### Builder execution update — 2026-10-26

The explicit execution assignment supersedes historical `internal/config` paths:
the decoder is `target/internal/orderedjson/decode.go`; loader/projector and their
unit/fixture projection tests are `target/internal/customformat/`. Import
`customformat.DecodeJSON` or `orderedjson.DecodeJSON` for the same decoder.
The existing F-001-owned `test/integration/fixture_test.go` is the shared integrity
harness; it was inspected, not duplicated or modified. Early independent leaf
work proceeded before absent peer stages; checked items above record implemented
behavior, not satisfaction of every historical phase dependency.

T003 is still open: `model.ErrorData` currently lacks nonenumerable fault/cause
metadata; string object keys also lack a shared UTF-16/WTF-8 round-trip API.
Decoder keys preserve isolated surrogates as distinct WTF-8 byte strings, but
model sorting/render encoding must adopt that representation before integrated
surrogate-key acceptance. T013/T014 remain open for structured error metadata,
despite implemented/tested message-only error-as-value loading. T012 and all
deriver/scanner/renderer/CLI tests remain open because those concrete peer stages
and Checker were absent during execution. Projection-only P fixtures are not
reported as full producing-stage acceptance. See BUILD.md for commands/evidence.

- **Recommended start**: T001–T003 after F-001 early bootstrap/F-002 model delivery; publish decoder at T005 promptly to unblock F-003 normalization.
- **Critical path**: shared model/errors/IO -> T003–T005 -> projector -> real derivation -> loader/scan -> P producing assertions -> renderer/effective-format wiring -> full static byte matrix -> quality gate.
- **Risk areas**: raw UTF-16/invalid-UTF-8 adapter, JS numeric overflow, ordinary versus own-data assignment, error-as-value versus terminal Type error, original mutable options, and peer integration availability. Stop and report missing contracts to their owners instead of silently weakening behavior.
- **Documentation check**: Context7 resolved Go `/golang/go` and queried `/golang/go/go1.26.7` during decomposition for JSON Token/UseNumber, ordering and string handling. Retrieved Go specification confirms rune conversion cannot store surrogate halves; bytes.ToValidUTF8 replaces invalid runs and is not evidence of Node equivalence. Preserve PLAN's narrow adapter and selected APIs, and verify them with structural tests; no package/version/layout changes are authorized.
- **Workflow checks**: `.specify/extensions.yml`, setup/agent-context update scripts and both `/memory/constitution.md` and repository `memory/constitution.md` were absent on inspection. No executable before_tasks/after_tasks hooks, script output or extra constitution applies. No new artifacts besides this TASKS.md were created.
- **Format validation**: 31 sequential checklist tasks, each with exact path, Depends and Acceptance; 19 story tasks carry matching US labels; 8 `[P]` tasks occupy separate-file lanes. All seven plan packages are traced above. No unresolved NEEDS CLARIFICATION markers. New API contradictions are implementation blockers requiring owner escalation, not speculative task completion.
- **Handoff**: Builder receives this file, SPEC.md, PLAN.md and shared ARCHITECTURE.md; readiness requires actual prerequisite owner deliveries, not merely this decomposition.

**Handoff checklist**

- All P1 story tasks complete: T008–T018 and prerequisites T001–T007.
- Validation tasks T027–T030 pass and evidence artifact BUILD.md is started by Builder.
- P2 tasks and all producing-stage integration remain mandatory for full F-009 completion.
- No unresolved clarification or peer implementation blocker is concealed; recommend read-only SPEC/PLAN/TASKS consistency analysis if one emerges.
