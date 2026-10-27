# Implementation Plan: Filtering and License Policy (F-005)

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [shared ARCHITECTURE.md](../ARCHITECTURE.md)
**Input**: `specs/filtering-license-policy/SPEC.md`, F-005 only.

## Summary

Implement ordered selection, exclusion tokenization, complete selected SPDX correction/satisfaction, callable policy enforcement and CLI preflight in Go. Keep the coordinator's timing seams separate: policy preparation before resolution, exclusion tokenization after flattening, per-record final normalization/onlyunknown before the empty check, then exclusion/restrictions/enforcement. Preserve dynamic values and every retained field rather than coercing licenses into a fixed schema.

Acceptance is **static-compat-v1**: exact committed source-derived maps/bytes plus structural coverage, not executed/authenticated historical parity. B-001 is **waived, not proved/resolved**. B-002 selects documentary profiles and target tables, **not a recovered installed lockfile**. Never install/run source, run Node/JS, or automate a live differential. Full functionality remains mandatory beyond the fixtures.

## Progress Checklist

- [x] Scope and FR-001–008/SC-001–004 reconciled with the matching SPEC.
- [x] Shared architecture, module selection, APIs and file ownership adopted.
- [x] Ordered work packages and cross-slice dependencies identified.
- [x] Producing-stage/static-byte and structural validation defined.
- [x] Workflow/constitution checks performed before and after planning.
- [x] Implement and validate WP-01–WP-07 below; evidence is in BUILD.md, not a workflow completion claim.

### Builder progress — 2026-10-27 bounded leaf handoff

- [x] WP-01 APIs published in `internal/policy/policy.go`; full F004 assets
  independently retrieved/verified; complete policy rule/range inventories pinned.
- [x] WP-02 full selected correction/compare/satisfaction ports and table tests.
- [x] WP-03 tokenizer, onlyunknown, prepared exclusion and package/private leaves.
- [x] WP-04 policy preparation, preflight and enforcement with typed outcomes.
- [x] WP-06 leaf portion: seven actual producing-stage map comparisons, three
  actual policy/preflight fixture stream/status comparisons, fixture-integrity
  validation and structural tests. No output normalization applied.
- [x] WP-05 real F003 coordinator/error-envelope wiring and sequence proof.
- [x] WP-06 late CLI/renderer composition: seven cases × five report modes.
- [x] WP-07 full executable acceptance and shared final attribution audit.

The detailed original work-package checklists below remain the full integration
acceptance criteria; they are not silently waived by the bounded leaf checkpoint.
TASKS T001–T023 are implemented, T024–T031 remain integration/evidence gates.
User explicitly permitted policy-owned complete tables: `compare.go` contains
all 35 selected range families; `policydata/NOTICE.txt` retains provenance. F004
`data/` is unchanged; no missing shared asset was silently redefined.
Canonical test/race/vet/library build pass; `go build ./cmd/license-checker`
fails because that owner-provided executable is not yet present. BUILD.md records
exact evidence. This is not a phase PASS or historical parity claim.

## Decision Log

- [x] Adopt architecture's complete internal ports, not a modern SPDX library, substring approximation or common-license dictionary.
- [x] Use the F-004 parser/data and F-002 JS-compatible model; no competing parser, ordered decoder, record type or tables.
- [x] Keep F-003 responsible for resolver errors, sorted normalization/onlyunknown loop, empty replacement and callback reachability.
- [x] Emit policy events only through F-008 diagnostics; return terminal errors to callers. Only F-001 main calls `os.Exit`.
- [x] Keep all planning content in this file per assignment; do not create research/data-model/quickstart/contracts files or TASKS.md.

## Open Questions

No unresolved design clarification prevents decomposition. Historical Node/transitive provenance is explicitly compatible, not an unanswered requirement to reconstruct an installation. Asset availability, hashes, notice verification and actual toolchain are implementation evidence obligations. If exact selected assets cannot be retrieved or a shared contract conflicts, stop that dependent package and report the blocker; do not substitute smaller tables or change the baseline.

## Technical Context

| Topic | Concrete decision |
|---|---|
| Language/version | `target/go.mod`: `module theseus.local/licensechecker`, `go 1.26.0`; reference toolchain go1.26.7; Builder records actual version. |
| Dependencies | F-005 adds no external Go module. Stdlib/errors/testing and full internal SPDX ports. Shared application pins Masterminds/semver/v3 v3.5.0, x/term v0.47.0, x/sys v0.49.0; these do not implement SPDX. Honor shared module ownership; no independent go.mod or upgrades. |
| Storage/runtime | Immutable embedded SPDX tables and per-scan prepared policy/token state; no database, cache, registry client, JS VM, network fetch or source execution at runtime. |
| Platform/type | Offline CLI plus callable Go library, POSIX Darwin/Linux; UTF-8/LF, non-TTY/color false/debug off baseline with explicit color cases. |
| Testing | Stdlib table-driven, fuzz, event-spy and subprocess target tests; immutable fixtures under `specs/fixtures/source-derived/`. |
| Performance | No numerical throughput/latency or package-count SLA specified. Sequential processing; preserve source membership/correction call order rather than inventing a performance-driven rewrite. |
| Scale/scope | One bounded filtering/policy slice over installed scan records; seven producing-stage M cases × five modes, three independent policy diagnostics plus structural branches and full SPDX algorithms/data. |
| Constraints | No source installation/execution or target-generated expectations; no automatic defaults at callable boundary, ANSI stripping, package trimming, field projection or sorted Go-map iteration. |

## Constitution Check

- [x] Repository AGENTS.md: spec-first, Go target, documentation under specs and generated code/data/notices under target; preserve unrelated edits and staged target deletions.
- [x] `/memory/constitution.md` and repository `memory/constitution.md` were absent on inspection; no additional constitution gates discovered.
- [x] `.specify/extensions.yml` absent: no executable before_plan/after_plan hooks, optional/automatic commands or conditional prompts to surface.
- [x] Repository search found no setup-plan, check-prerequisites or update-agent-context scripts; none executed. Continue without them.
- [x] Post-design recheck: this plan changes no architecture or other role's artifacts, adds no scope and reinstates no historical-parity gate. No new design-side artifacts required by this assignment.

## Planning Research (inline)

Context7 explicitly consulted on 2026-10-26: resolved Go to `/golang/go` and queried `/websites/go_dev_doc` for mixed public-library/cmd/internal layout and package/race testing. Retrieved [module layout](https://go.dev/doc/modules/layout), [go command](https://go.dev/doc/articles/go_command), and [race detector](https://go.dev/doc/articles/race_detector). These support one module, private internal implementation, `go test ./...` and `go test -race ./...`; they do not establish legacy SPDX equivalence. The shared architecture's SPDX package evaluation and exact selected static profiles remain authoritative. No extra investigation or library selection is needed to reopen that decision.

## Project Structure and Ownership

```text
specs/filtering-license-policy/
  SPEC.md                         # input; Spec-Writer owned
  PLAN.md                         # this sole Planner output
  TASKS.md, BUILD.md               # later roles, not created here
target/
  go.mod, go.sum                  # shared module, coordinate with F-001/F-002
  model/                          # F-002/F-003/F-008 owned contracts
  internal/
    spdxcompat/
      correct*.go, correct*_test.go       # F-005
      satisf*.go, satisf*_test.go         # F-005
      compare*.go, compare*_test.go       # F-005
      data/                       # F-004 owner; complete shared tables
    policy/
      policy.go, preflight.go, tokenize.go, restrictions.go
      policy_test.go, tokenize_test.go, restrictions_test.go
      selection_fixture_test.go
    scan/                         # F-003 owns coordinator and timing tests
    diagnostic/                   # F-008 owns fixed text/error emission
    cli/                          # F-001 owns production wiring
  test/integration/
    filtering_policy_test.go      # F-005 assertions, coordinate shared harness
  cmd/license-checker/            # F-001 owns main
```

**Structure decision**: follow architecture's existing planned single module and one-writer rule. Names within F-005-owned packages are implementation suggestions, not new facade APIs. F-005 must not edit another owner's parser/data/model/coordinator/composition files unilaterally. Request owner changes with the seam tests below; resolve constructor mismatches with F-001 before wiring. Root callable construction is F-003 owned; there is no new public filtering facade.

## Integration Contracts and Execution Order

Use `policy.New(spdx, diagnostics)` with architecture's shared engine `spdxcompat.New(spdxcompat.BaselineData())`. Engine methods: `Parse(string)(*Expr,error)`, `Correct(model.Value)(model.Value,error)`, `Satisfies(string,string)(bool,error)`. `Expr` preserves License, Exception, Plus, Op, Left/Right. `Correct` distinguishes null (uncorrectable) from terminal rejection; do not convert either to empty string.

| F-005 API | Consumer/timing and required behavior |
|---|---|
| `Preflight(*model.Object) error` | F-001 after help/version; truthy conflict before comma warning or scan. Emit conflict/status1 or warn chosen unchanged policy and continue. Callable bypasses. |
| `PreparePolicies(*model.Object)(PreparedPolicies,error)` | F-003 after custom format loading, before resolver. Select onlyAllow then truthy failOn override; split `;`, JS-trim, discard empty; no selected value means empty lists. Type failures terminal. |
| `PrepareExclude(model.Value)(PreparedExclude,error)` | F-003 only after successful flatten, even empty. Preserve disabled falsy state vs enabled prepared tokens; truthy nonstring `.match`/no-match null `.map` failures terminal here. No SPDX partition yet. |
| `KeepUnknown(*model.Object,model.Value)(bool,error)` | F-003 immediately after each F-004 NormalizeRecord in lexically JS-sorted loop; whole-element array or substring string IndexOf for `*`/`UNKNOWN`. |
| `ApplyRestrictions(*model.Object,PreparedExclude,PolicyOptions)(*model.Object,error)` | F-003 after its empty-error replacement. Partition, exclude, whitelist, rebuilding blacklist, private removal; no diagnostic or resolver error mutation. |
| `Enforce(*model.Object,PreparedPolicies) error` | F-003 visits restricted records; emits first policy violation once and returns terminal PolicyExit, otherwise nil. |

`PolicyOptions` carries Values OnlyUnknown, Exclude, Packages, ExcludePackages, ExcludePrivatePackages, FailOn, OnlyAllow; original options remain full/presence-sensitive. Use `Truthy`, `StrictEqual`, `ToString`, `IndexOf`, JS trim/UTF-16 helpers and ordered Object operations from F-002. Retain arbitrary metadata fields, presence, types, order and record references; arrays are never coerced for matching. Diagnostic interpolation alone uses JS ToString (array comma join).

F-003 sequence contract: debug/load → PreparePolicies → resolve with pending error → flatten → PrepareExclude → JS key sort → for each NormalizeRecord(private→UNLICENSED, falsy→UNKNOWN, unknown replacement), KeepUnknown → empty replaces pending error with `No packages found in this path..` → ApplyRestrictions → Enforce → DebugError if pending → normal ScanResult. Only later restriction emptiness preserves the previous error unchanged. Earlier flatten failure prevents tokenization; tokenizer failure prevents normalization/empty assignment; partition occurs even on zero selected records after the empty assignment. Terminal paths prevent callback completion, rendering and delivery.

Normal callable result is `ScanResult{Records, CallbackErr, CustomFormat}` plus nil terminal error; terminal result is the error channel, never CallbackErr. `model.Fault` preserves category/stage/operation/cause; `PolicyExit` has Code=1, Emitted=true. Main maps to status1 without duplicate text; callable does not terminate its host process.

## Ordered Work Packages

### WP-01 — Lock shared seams and complete SPDX asset inventory

**Depends**: F-002 model/coercion; F-008 Fault/PolicyExit/events; F-004 parser/data contracts. **Trace**: FR-002/006/007, SC-004; architecture §§3–4, stage seams/data provenance.

- [x] Agree exact API signatures above with F-003/F-001 and diagnostic event shapes with F-008 before parallel implementation. Define per-scan PreparedPolicies/PreparedExclude in policy, not model.
- [x] Verify F-004 supplies the complete parser 3.0.0 (`index.js`, `scan.js`, `parse.js`), full `spdx-license-ids@3.0.0/index.json` and `deprecated.json`, `spdx-exceptions@2.1.0/index.json`; share these immutable lists and AST, never overwrite them.
- [x] Statically retrieve/read `https://unpkg.com/spdx-correct@3.0.0/index.js`, `spdx-satisfies@4.0.0/index.js`, `spdx-compare@1.0.0/index.js`, `spdx-ranges@2.0.0/index.json` and corresponding metadata/notices. No installation or execution. Record actual URLs, SHA256, version, license/attribution and complete rule/table counts in Builder evidence and notices under target.
- [x] Coordinate F-004 ownership of `data/`: complete range/equivalence tables reside in compare.go with policydata/NOTICE.txt, as the recorded owner decision specifies. Verify hashes/counts/content against retrieved assets, not just example IDs. Preserve algorithm-derived tables and one-version-family derivation inputs.
- [x] Inventory every correction transformation/transposition/last-resort/upgrade and satisfaction/compare/range branch for tests. Missing assets or incompatible parser contracts block WP-02, not permission to implement a subset.

### WP-02 — Complete correction, comparison and satisfaction engine

**Depends**: WP-01; F-004 complete Parse/data. **Trace**: FR-003/007, Story 2, SC-004; SPEC source-dependency contracts; architecture complete SPDX algorithm paragraphs.

- [x] Port Correct 3.0.0 completely: nonstring/blank throws; strip one terminal plus, trim; strict parse then GPL upgrade; all **22 independent transformations**; ordered transpositions with validation/transforms; substring last resorts and one-version families from full active IDs; transposition+last-resort fallback; else null. Preserve duplicate entries, first-only replacement and exact case/order. Do not conflate parse success and unchanged correction identity.
- [x] Port compare 1.0.0/ranges 2.0.0 with complete family/equivalence groups and their ordering. No numeric suffix guesses or SPDX allowlist.
- [x] Port Satisfies 4.0.0 normalization and recursion: first AND requires both, OR either; second compound uses selected operand-swap recursion; atom equality, exact exceptions, one-plus ranks and both-plus families. Preserve legacy `indexOf(substring) === string.length - 1` endsWith predicate/GPL replacement quirks instead of modernizing to HasSuffix.
- [x] Propagate malformed operand/parser failures terminally; classifier's catch is not applied to satisfaction. Keep engine tables immutable and per-call work isolated.
- [x] Test all nine SPEC satisfaction pairs, correction examples (`mit`, `Apache 2`, uncorrectable), `GPL-2.0→GPL-2.0-only` identity change, every transformation/table family, nested AND/OR precedence, parentheses, plus, WITH match/mismatch, deprecated IDs, LicenseRef/DocumentRef and invalid `(  )`. Add corpus/inventory checks so nine passing pairs alone cannot certify the full port.

### WP-03 — Exact token preparation, onlyunknown and restrictions

**Depends**: WP-01; WP-02 for full exclusion; F-002 shared semantics. **Trace**: FR-001/002/003/006, Stories 1–2, algorithm steps 3–11.

- [x] Port the **verbatim SPEC tokenizer** `/([^\\\][^,]|\\,)+/g` behavior via a JS-compatible matcher/explicit scanner, not CSV or a guessed conventional regex. Verify JS global matching, escaping, unusual character-class behavior, whitespace trim, and escaped comma replacement. Falsy disables; truthy nonstring fails at match; no matches (e.g. `,`) fails at null.map. Fuzz target-only inputs using source-derived independent properties; never run JS as oracle.
- [x] Implement KeepUnknown with literal IndexOf semantics; absent/falsy flag passes everything. `['MIT*']` is not array element `'*'`; `['UNKNOWN']` is retained; string substring behavior differs. Do not repeat F-004 mutations.
- [x] Partition prepared tokens after empty assignment: exact BSD expands to `(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)`; independent valid/invalid passes compare `Correct(token) === token`; assemble `'( ' + valid.join(' OR ') + ' )'` including `(  )`. Preserve calls/throws even with no records.
- [x] Exclude in selected enumeration order: falsy licenses retained; concatenate one level; for each member UNKNOWN substring inserts immediately and skips correction; any star removes **last character**, not all stars; expand exact BSD; exact invalid-token membership matches, else truthy Correct then Satisfies using a second Correct call. Preserve dependency invocation order/failures. A later match suppresses final insertion but never deletes an earlier UNKNOWN insertion.
- [x] Apply literal packages semicolon membership without trimming; blacklist rebuilds from **license-filtered**, replacing whitelist; private removal iterates filtered keys and deletes restricted entries with truthy private. No new empty error, deduplication, license rewrite or field reorder.
- [x] Test all no-option/falsy/fallback branches; UNKNOWN+MIT array retention, `MIT*`, internal `M*IT→M*I`, BSD, invalid exact match, correctable vs identity-valid tokens, empty excluder throws, whitelist+blacklist resurrection, private truthiness, opaque metadata and insertion/integer-key ordering.

### WP-04 — CLI preflight and terminal policy enforcement

**Depends**: WP-01; F-008 diagnostics implementation. Can run alongside WP-02/03 after signatures settle. **Trace**: FR-004/005/006, Story 3, algorithm steps 0–1/12–13.

- [x] Implement Preflight conflict-first; choose failOn else onlyAllow for comma warning; retain unchanged commas. Warning returns nil; conflict emitted PolicyExit. No CLI guard in callable flow.
- [x] Prepare selected semicolon policies with failOn priority, JS whitespace trimming and empty-token omission. Whitespace/semicolons-only input enforces nothing; no defaults/type coercion added.
- [x] Enforce strict complete-value failOn membership (`"MIT"` fails, `["MIT"]` does not), versus onlyAllow any substring/string or exact array member. Preserve source good-state accumulation and first violating record order. Empty restricted input never fails.
- [x] Use F-008 event emission for exact SPEC literals, typo `delimeters`, JS array comma interpolation and one LF. Status1/Emitted prevents duplicate CLI emission; do not emit callback/general-debug/report events on policy failure.
- [x] Test warning continuation, both-options CLI no-scan, callable failOn priority, string/array/empty policy cases, colorized values compared literally, first violation and no-host-process-exit behavior.

### WP-05 — Timed coordinator and composition contract tests

**Depends**: WP-02/03/04; F-003 scanner, F-004 NormalizeRecord, F-008 logger; F-001 for executable wiring. **Trace**: FR-002/005/006, SC-001/002; architecture execution stages 2–8.

- [x] Deliver selector implementation plus spies/event expectations to F-003; coordinator owner wires separate methods, not a monolithic Apply or a duplicate error/normalization layer.
- [x] Assert exact stage trace for normal scan and failures: PreparePolicies before resolver; flatten before tokenizer; tokenizer before sort/finalize/onlyunknown/empty; partition after empty assignment; policy after private removal; debug before callback. Earlier failure prevents later events.
- [x] Exercise empty flattened data and nonempty MIT data with incoming resolver error, onlyunknown and `exclude=','`: Type-category failure with no normalization/empty replacement/callback/policy emission. Flatten failure means no PrepareExclude; successful tokenize followed by NormalizeRecord failure stops before partition.
- [x] Assert onlyunknown-empty replaces incoming error exactly; packages-empty returns existing error (or null) unchanged; SPDX partition can fail after empty assignment and still suppress completion. Verify normal retained records/error coexist.
- [x] With F-001 wire shared engine/selector constructors and Preflight after early help/version; callable construction bypasses it. Enforce terminal exclusion/dependency/policy errors prevent rendering/export, while CallbackErr remains usable completion.

### WP-06 — Producing-stage fixtures and composed static acceptance

**Depends**: WP-05, F-009 ordered fixture decoder, F-006 renderer, F-007 delivery, F-001 integration harness. **Trace**: FR-008, SC-002/003; SA-007 and coverage.json.

- [x] Read immutable manifest/coverage/README; verify committed lengths/hashes before documented symbolic substitutions in both inputs and expected copies. Decode ordered JSON with F-009; resolve repository paths relative to test source, not caller cwd. No re-authoring from target.
- [x] For each seven cases below load `selection-input-records.json` plus `options.json`, run real normalization/selection producer as applicable, and compare **complete ordered keys, all field order/presence/types/values** to `input-records.json`. Comparing only rendered expected maps does not count.

| Case | Required selected key order / special seam |
|---|---|
| M-onlyunknown | guess@1.0.0, void@1.0.0; array-vs-string separately asserted |
| M-unknown | alpha@1.0.0, guess@1.0.0, private@1.0.0, void@1.0.0; F-004 guess ISC*→UNKNOWN |
| M-exclude | alpha@1.0.0, private@1.0.0, void@1.0.0; guessed ISC exclusion |
| M-whitelist | alpha@1.0.0; no trim |
| M-blacklist-replaces | alpha@1.0.0, private@1.0.0, void@1.0.0; blacklist restores nonwhitelisted entries |
| M-private-filter | alpha@1.0.0, guess@1.0.0, void@1.0.0; private before enforcement |
| M-empty-after-filter | empty ordered object; no later-empty error |

- [x] Only after producer map equality, compose actual result through all five recorded modes: tree/json/csv/markdown/summary. Compare listed `.report`, `.stdout`, `.stderr` bytes and status; raw report versus stdout's extra console LF are distinct. Use manifest entries, not invented paths; no trim, CR/LF normalization, ANSI stripping or field sorting.
- [x] Execute actual policy/preflight producers for `diagnostics/D-failOn`, `D-onlyAllow`, `D-conflict`; compare independent manifests' exact argv/records, streams/status. Add no-scan/no-callback/no-report spies. Never use success empty stderr files for fatal assertions.
- [x] Complete all coverage.json structural gaps: full SPDX and malformed-input fatal order, commas, callable priority, array membership, literal package whitespace, private projected truthiness (F-004 P-006 seam), unknown dependencyPath distinction (P-001-unknown), color manifest literal comparisons. Keep synthetic policy records distinct from evidence of resolver behavior.

### WP-07 — Validation evidence and bounded handoff

**Depends**: WP-01–06 and integrated target available. **Trace**: SC-001–004; architecture implementation order/risks.

- [x] Audit every SPEC acceptance scenario and algorithm row 0–13/fallback to a named target test. Include full dependency branch/table inventories, not just statement coverage or nine SPDX samples.
- [x] From `target/` run `go test ./internal/spdxcompat ./internal/policy`, then `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`. Run bounded target-only fuzz tests for tokenizer/SPDX robustness; record failures honestly, not source results.
- [x] Verify no module-global mutable policy state: successive scans/options and independent Checker instances cannot leak prepared policies/tokens; immutable tables can be shared. Check order does not depend on Go maps.
- [x] Builder records commands/results, actual toolchain/modules, retrieved asset hashes/notices/counts, fixture cases/byte cells, structural test inventory and unresolved integration defects in its own `BUILD.md`; Task Decomposer produces its own TASKS checklist. Planner produces neither.
- [x] F-001 owns final cross-slice executable acceptance; F-003 owns callback/error timing, F-008 fixed diagnostic formatting. Handoff fails if a producer seam is missing even if rendering bytes pass.
- [x] Report only conformity to static-compat-v1. Do not claim authenticated historical equality, inherited phase PASS, restored B-001 proof or recovered B-002 lockfile. Manual maintainer live comparison remains outside all agent gates.

## Dependency Summary

`F-002 model + F-008 faults + F-004 parser/data → WP-01 → WP-02 → WP-03`; `WP-01 + F-008 diagnostics → WP-04` in parallel; `WP-02/03/04 + F-003/F-004 → WP-05`; `WP-05 + F-001/F-006/F-007/F-009 → WP-06 → WP-07`. Tokenizer/selection tests may begin with documented engine doubles, but acceptance requires the complete concrete SPDX engine. Distinct files and settled interfaces are prerequisites for parallel work; shared owners, not parallel competing definitions, resolve integration changes.

## Complexity Tracking

No constitution/workflow violation is proposed. Ordered dynamic-value adapters and complete static SPDX ports are required compatibility mechanisms, not optional framework layers.
