# Implementation Plan: Argument Parsing and Defaults (F-002)

**Builder integration update 2026-10-27:** receiver facade and real executable
validation pass; see current BUILD checkpoint and T021/T022/T025/T031. Earlier
missing-owner notes are historical; generic full-audit gates remain unchecked.

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md)  
**Mandatory baseline**: [shared ARCHITECTURE.md](../ARCHITECTURE.md), especially §§3, nopt/native compatibility, Composition Root, Implementation Order.  
**Input**: `specs/argument-parsing-defaults/SPEC.md`  
**Acceptance**: `static-compat-v1`; no historical parser/output parity claim.

## Summary

Deliver the shared Go value/options foundation first, then a complete selected nopt 4.0.1 port and ordered defaults. Preserve all 25 case-sensitive keys, only h/v explicit aliases, presence versus value, unknown properties, mutable object identity, two-prefix argv, bookkeeping and JavaScript coercion. Expose Raw/Parse/Defaults/Has/Known/Shorts through the agreed facade; clean stays internal. F-002 does not scan, decode configuration, render, enforce policy, deliver output or select help/version exits.

This plan creates no implementation. Checkboxes below separate completed planning decisions from future implementation and validation. Only this file is a Planner output; research, contracts, model design and validation walkthrough are embedded here to honor the one-file assignment. TASKS.md and BUILD.md belong to later roles.

## Progress Checklist

2026-10-27 late handoff supersedes prior projection deferral: args.Inputs and
CLIInputs are published, using actual consumer-owned types; all 25 schema rows,
unknowns, typed absence/false/null and original/effective format identity are
tested. General shared ToNumber/StringToNumber is implemented and fuzzed.
Facade construction still has no F-003 Checker to consume; no duplicate was
invented. Canonical present-package test/race/vet/build pass; executable build
fails because cmd/license-checker is absent. See latest BUILD.md addendum.

Builder early handoff: WP-01/02/03 production code and local structural tests
are released with passing current-package test/race/vet/build evidence. E008 is
published. A subsequent bounded model repair adds lossless property-key adapters
and nonenumerable fault-bearing ErrorValue data; BUILD.md records actual tests.
WP-04 late Inputs/facade and executable integration remain intentionally open.

2026-10-27 WP-01 maintenance adds sparse own-slot APIs and regressions/fuzzing;
canonical current-package test/race/vet/library-build pass after F-001 checksum
repair. BUILD.md records exact APIs and F-003 consumer-migration handoff;
F-003 branch certification and late F-002 projection/facade/CLI remain open.

- [x] Scope confirmed against SPEC FR-001..009 and SC-001..004.
- [x] Technical context and selected compatibility decisions recorded.
- [x] Work packages, dependencies, traceability and shared ownership established.
- [x] Validation and integration handoff criteria captured.
- [x] Implement foundation and parser work packages.
- [x] Execute and record target-only validation in Builder-owned BUILD.md.
- [x] F-001 completes executable integration; no phase PASS is asserted here.

## Decision Log

- [x] Follow the mandatory shared architecture, not the deleted legacy implementation or preserved old unknown-next-token override.
- [x] Use stdlib plumbing plus an internal full selected nopt port, not Go flag/Kong or a fixture-specific parser.
- [x] Model undefined/null/false/absence, UTF-16 and insertion/enumeration order explicitly; do not replace the bag with a fixed flag struct or unordered map.
- [x] Establish the foundation before sibling consumers; parser completion can proceed alongside consumers after stable shared contracts.
- [x] F-001 alone bootstraps and maintains go.mod/go.sum before WP-01; F-007/F-006 publish consumer option declarations after WP-01, before F-002's late projection, without waiting for their implementations.
- [x] Choose the architecture's last-valid known scalar, ordered unknown repetition, ambiguous-as-unknown and unsupported-customFormat warning/removal semantics.
- [x] Preserve injected color support Value exactly; F-006 owns style detection, not F-002.
- [x] B-001 authentication is waived, not resolved; B-002 is a selected documentary profile, not a recovered historical dependency lock.

## Open Questions

No unresolved design question requires user clarification under the approved profile. The following are implementation coordination prerequisites, not permission to invent replacements:

- [x] Consume F-001's early module bootstrap: F-001 alone writes/maintains `target/go.mod` and `target/go.sum`, initializing `theseus.local/licensechecker`, `go 1.26.0`, `github.com/Masterminds/semver/v3 v3.5.0`, `golang.org/x/term v0.47.0` and `golang.org/x/sys v0.49.0` with Go-tool-obtained checksums before WP-01. Ownership is settled, not a future agreement blocker. Bootstrap waits for no model, parser, Checker, harness or final CLI wiring; no early tidy removes unused pins. F-002 supplies dependency evidence, never edits module files or restores staged target deletions.
- [x] Coordinate F-008 Fault definitions before foundation operations needing typed errors land. (Published E008 consumed and validated by the bounded repair.)
- [x] Consume F-003 Checker receiver/construction for the public facade, and F-006/F-007 consumer-owned option declarations for WP-04's separate `args.CLIInputs`/`args.Inputs` projection. Neither late dependency gates WP-01 or parser grammar/defaults; do not create a second Checker or competing consumer option types.

If these agreed interfaces become incompatible, report the exact contract conflict as `NEEDS CLARIFICATION` and stop the affected package rather than changing shared architecture silently. Static source retrieval failure is an implementation blocker, not permission to reduce grammar.

## Technical Context

| Field | Concrete decision |
|---|---|
| Language/version | Go module `theseus.local/licensechecker`; directive `go 1.26.0`, reference toolchain go1.26.7; Builder records actual version |
| Primary dependencies | F-002 stdlib only; nopt 4.0.1 selected static port including abbreviation/path rules; no JS runtime/framework |
| Storage | In-memory ordered objects/values; immutable external fixture files read by tests; no database/cache |
| Testing | stdlib testing, table-driven structural tests, fuzzing, race detector, vet; immutable parser manifest expectations |
| Target platform | POSIX Darwin/Linux; absolute POSIX fixture root; default non-TTY/support false/debug off |
| Project type | Shared public Go model and callable facade plus internal parser in mixed library/CLI module |
| Performance goals | No numeric SLA in SPEC; single-pass/token-oriented processing where feasible, no invented throughput gate |
| Constraints | No source execution/install, subprocess nopt, global chdir/environment mutation, JSON serialization of internal Infinity, or fixture regeneration |
| Scale/scope | Exactly 25 schema keys, h/v aliases, complete selected grammar, arbitrary unknown/callable values; shared model is architectural scope, not a general JS VM |

## Constitution and Workflow Check

**Pre-design gate: satisfied for planning.** AGENTS.md enforces spec-first flow, one writer per artifact, Go under target/, documentation under specs/, and no agent source execution/install. Both mandatory input artifacts were read. `/memory/constitution.md` and repository `memory/constitution.md` are absent. `.specify/extensions.yml` is absent, so no executable before_plan/after_plan hooks, optional or automatic, commands or prompts exist to surface. Repository inspection found no setup/agent-context-update scripts; none were run. User-owned staged deletions remain untouched and are not evidence.

**Post-design recheck: satisfied for this plan only.** All proposed files respect ownership and dependency direction, all work maps to the bounded slice or its explicitly assigned foundation, and acceptance uses the superseding static profile. This is not an implementation/phase verification result. No complexity exception is required.

## Planning Research (embedded)

Context7 was explicitly resolved and queried during this planning run (2026-10-26): `Go` resolved to `/golang/go` and `/websites/go_dev_doc`; the latter was queried for module layout and test organization. Retrieved [Go module layout](https://go.dev/doc/modules/layout) documents importable root packages, public supporting packages, private internal packages and cmd commands. Adopt that layout and the architecture's leaf-to-composition build order: external consumers can use public model without importing internal/args, and internal packages never import the root facade. Context7 validates Go organization, not historical nopt behavior. Architectural nopt choices are binding; static algorithm inspection is a Builder work item, never runtime research.

Static port evidence: `https://unpkg.com/nopt@4.0.1/lib/nopt.js`, its package metadata and exact dependency rules for abbreviation/path handling; inspect only as text. Builder records actual URLs, dependency selections, hashes and notices in BUILD.md/target notices. Do not infer an installed historic version from ranges or download/execute JavaScript. No extra design file is needed because the shared architecture already specifies the data model and contracts below.

## Project Structure and Ownership

```text
specs/argument-parsing-defaults/
  SPEC.md                     # input, Spec-Writer-owned
  PLAN.md                     # this sole Planner output
  TASKS.md                    # future Task Decomposer output
  BUILD.md                    # future Builder evidence
target/
  go.mod, go.sum              # F-001 sole early bootstrap/pin/checksum writer
  parser.go                   # F-002 public parser facade
  model/
    value.go                  # F-002 Value/JSString/coercion
    object.go                 # F-002 ordered/reference/prototype operations
    options.go                # F-002 ParseOptions/ScanOptions/RawResult
    environment.go            # F-002 Environment snapshots
    *_test.go                 # F-002 owned foundation tests
    errors.go                 # F-008, not F-002
  internal/args/
    context.go
    schema.go
    nopt.go
    defaults.go
    inputs.go                 # F-002 late CLIInputs/Inputs projection
    parser_test.go
    defaults_test.go
    fixtures_test.go
    fuzz_test.go
  internal/render/options.go  # F-006 consumer declaration after model foundation
  internal/deliver/options.go # F-007 sole DeliveryOptions declaration after model
```

**Structure decision**: Proposed parser filenames are F-002 implementation boundaries, not a new architecture. F-003 alone owns checker.go, graph/result/derivation options and fileio/nodepath; F-008 alone owns errors/events. F-006 owns render/style and its view types; F-007 owns delivery types. F-001 owns cmd, cli, production wiring and executable acceptance. Keep helpers local where a dependency on sibling adapters would otherwise delay the foundation; do not duplicate a second public path adapter or decoder.

## Data Model and Interface Contracts (embedded)

- Value tags: Undefined zero value, Null, Boolean, Number (IEEE-754, Infinity/NaN), String (JSString UTF-16 units), Array, Object, ErrorValue and Function. Objects/arrays/functions retain reference identity. Function stores display/source text and enumerable properties without execution.
- Object operations: NewObject, Set, Get, Lookup, Delete, Keys. Get missing returns Undefined; Lookup distinguishes present Undefined. Overwrite retains position; delete/reinsert moves it. Enumerate canonical index keys 0..4294967294 numerically before insertion-ordered ordinary strings; `01`, `-0`, `4294967295` are ordinary.
- Shared operations: Truthy, StrictEqual, ToString, IndexOf, OwnKeys, Property, JSCompare and UTF-16 substring/length/trim. Preserve recursive array stringification, JS number spelling, strict identity and typed failure for unsupported receivers/access. Do not use Go fmt spelling as the compatibility contract.
- Explicit own storage plus OrdinaryGet/OrdinarySet must preserve selected inherited constructor/toString/hasOwnProperty and __proto__ accessor semantics. JSON own-data creation remains F-009's decoder job. Shared primitives do not execute arbitrary functions or emulate a general VM.
- ParseOptions and ScanOptions are separate wrappers over `Values *model.Object`; the full bag is shared, not copied into lossy fields. Environment snapshots CWD, two-prefix current Argv, copied Env, writers, TTY and clock. Mutable option bags are single-invocation owned, not safe for concurrent reuse.
- `args.New(args.Context{CWD, Argv, Home, ColorSupport, Warnings})` returns the concrete Parser. Nil argv uses current Argv; non-nil empty argv remains supplied and is sliced by two. Inputs are snapshotted without mutating caller token slices.
- Raw returns `(RawResult,error)` with Values (including equivalent argv object), Original/Cooked/Remain. Parse returns `(ParseOptions,error)` via internal clean then Defaults. Defaults takes `*Object`: nil is omitted input; supplied non-nil object mutates in place. Null Value is not the omitted-object branch.
- Has reparses only current Context.Argv and compares cooked tokens exactly to --name/--no-name. Known/Shorts return defensive ordered copies, not writable shared tables.
- F-002 owns the parser facade; F-003's Checker construction supplies its parser without importing cli. Parser receivers must use that single Checker definition. F-001 reconciles signatures and final construction.
- F-007 alone declares `deliver.DeliveryOptions struct { Files, Out model.Value }` in `target/internal/deliver/options.go` immediately after WP-01, before delivery implementation and independently of IO/path adapters, diagnostics, export, Checker or CLI. F-006 declares `render.RenderOptions` in `target/internal/render/options.go` with Value fields JSON/CSV/Markdown/Summary/Color/Out/CustomFormat/CSVComponentPrefix. Neither declaration belongs in model or cli.
- F-002 alone owns `target/internal/args/inputs.go`: `args.CLIInputs` carries Options/Help/Version/Scan and consumer-typed Render/Delivery; `args.Inputs(model.ParseOptions) CLIInputs` projects the unchanged bag, leaving missing fields Undefined. Imports run `cli -> args -> render/deliver -> model`; model imports none of these, and render/deliver never import args/cli/root. Keep this late handoff out of early model and grammar/defaults publication.

## Complete Schema and Consumer Handoff

Only explicit aliases are `h -> [--help]` and `v -> [--version]`. Schema order below is declaration order, not a parsed-object serialization promise. All absent fields remain absent after defaults except color/start/relativeLicensePath/direct.

| # | Key | Type | Carrier / consuming owner |
|---|---|---|---|
| 1 | production | Boolean | full Scan bag; F-003 dev/traversal |
| 2 | development | Boolean | full Scan bag; F-003 dev/traversal |
| 3 | json | Boolean | Render.JSON; defaults color override; F-006 |
| 4 | csv | Boolean | Render.CSV and original Scan bag; F-004 sanitation/F-006 |
| 5 | csvComponentPrefix | String | Render.CSVComponentPrefix; F-006 |
| 6 | markdown | Boolean | Render.Markdown; defaults color override; F-006 |
| 7 | out | path | Render.Out and Delivery.Out; F-006/F-007 |
| 8 | unknown | Boolean | Scan bag -> derivation/final normalization; F-003/F-004 |
| 9 | onlyunknown | Boolean | Scan bag -> sorted KeepUnknown; F-005 |
| 10 | version | Boolean | CLIInputs.Version, -v; F-001 |
| 11 | color | Boolean | Scan/Render values, never global support state; F-004/F-006 |
| 12 | start | String | Scan bag -> Resolve.Start; F-003 |
| 13 | help | Boolean | CLIInputs.Help, -h; F-001 |
| 14 | relativeLicensePath | Boolean | Scan bag -> Derive.BasePath; F-003/F-004 |
| 15 | exclude | String | Scan bag -> PrepareExclude after flatten; F-005 |
| 16 | customPath | path | Scan bag -> configuration load; F-009 |
| 17 | customFormat | literal {} schema | Scan bag -> derive/project/refreshed render; F-009/F-004/F-006 |
| 18 | files | path | Delivery.Files; F-007 |
| 19 | summary | Boolean | Render.Summary, no args color override; F-006 |
| 20 | failOn | String | Scan bag -> CLI preflight/policy; F-005 |
| 21 | onlyAllow | String | Scan bag -> CLI preflight/policy; F-005 |
| 22 | direct | Boolean | Defaults -> numeric 0/Infinity; Scan -> depth Value unchanged; F-003 |
| 23 | packages | String | Scan bag -> exact semicolon selection; F-005 |
| 24 | excludePackages | String | Scan bag -> blacklist; F-005 |
| 25 | excludePrivatePackages | Boolean | Scan bag -> private selection; F-005 |

F-002 supplies `args.CLIInputs` views (Options, Help, Version, Scan, Render, Delivery) through `args.Inputs` in `internal/args/inputs.go`, consuming F-006's `render.RenderOptions` and F-007's `deliver.DeliveryOptions` once their early declarations are published. Placement and ownership are settled; only the late projection waits for those declarations, not delivery/render implementation or final F-001 wiring. Scan retains the original entire Values pointer, including rendering fields and unknowns. F-001 calls `args.Inputs` after Parse and refreshes Render.CustomFormat from ScanResult after scan. F-002 neither splits/validates policy strings nor decodes customFormat. F-001 adapts native Go argv to `[os.Args[0], "license-checker"] + os.Args[1:]`; F-002 does not perform a second native adaptation.

## Ordered Work Packages

### WP-01 — Shared value/object/environment foundation

**Depends**: mandatory architecture; completed F-001 early module bootstrap (sole go.mod/go.sum writer and exact pins/checksums above); F-008 typed-error contract for failing operations. No consumer option declarations, Checker, CLIInputs, harness or final wiring dependency.  
**Trace**: FR-005/007/008, SC-002; architecture §§3 Shared ordered values, Options/outcomes, Implementation Order step 1.  
**Owner/output**: F-002 model/value.go, object.go, options.go, environment.go and owned tests.

- [x] Establish tags, JSString storage/adapters, identity-bearing arrays/objects/functions, numeric Infinity/NaN and error-as-value representation.
- [x] Implement ordered own storage/enumeration, ordinary prototype/accessor behavior and all listed coercion/property/string operations; cover isolated surrogates and supplementary characters. (Model tests pass with published E008.)
- [x] Implement wrappers, RawResult and environment snapshots with no scan/defaulting side effects.
- [x] Test missing versus present Undefined/null/false, integer boundaries and reinsertion, reference equality, NaN/zero truthiness, array coercion, own/inherited/prototype cases, UTF-16 indexing/comparison and typed errors.
- [x] Publish stable foundation contracts to F-003/004/005/006/007/008/009; no parallel competing Value/Object/Options implementations. (BUILD.md early-contract handoff; full current-target tests/race/vet/build pass.)

**Exit**: model tests pass and consumers can build against the public contracts without importing root/internal parser. Foundation exit is independent of complete CLI availability.

### WP-02 — Schema, parser context and full selected nopt grammar

**Depends**: WP-01; read-only static rule inspection and F-008 failure contract.  
**Trace**: FR-001/002/006/007, Story 3, SC-001/003; architecture nopt choice and dependency row.  
**Owner/output**: internal/args context/schema/nopt plus tests and later Builder provenance.

- [x] Encode all 25 schema entries in exact order and defensive h/v alias copies; test casing, no invented -j/-c/-s aliases, and literal customFormat schema. (-j is nevertheless a unique json abbreviation; -c/-s are ambiguous, pinned by added tests.)
- [x] Port full selected token cooking/short expansion, unique abbreviations, repeated no- toggles, equals/separate values, Boolean explicit false, terminator, positionals and two-token slicing.
- [x] Implement unknown equals numeric/true/false/null coercion; bare unknown never consumes adjacent value. Repeated unknown values accumulate in order; ambiguous abbreviations remain unknown. Known scalar repeats keep last valid value.
- [x] Preserve raw Values argv plus Original/Cooked/Remain sequence; tests declare detailed compatible cooked normalization rather than claim captured bytes.
- [x] Resolve out/customPath/files relative to injected cwd with HOME ~/ expansion, leaving String start/payload whitespace untouched. Test absolute/relative/dot segments and home expansion without global chdir/env mutation.
- [x] Implement invalid-known warning timing/category/stderr and removal; unsupported CLI customFormat values warn/drop, never JSON decode. Table-test malformed/missing values, repetitions and alias combinations against selected rules.
- [x] Record static rule URLs/hashes/notices and chosen edge behavior; no installation/execution and no historical lockfile claim. (BUILD.md and internal/args/LICENSE.nopt; final root notices remain T033.)

**Exit**: every schema key has positive and absence/invalid coverage appropriate to its type, all documented grammar families and architecture-selected compatible edges have structural assertions. Five fixtures alone cannot satisfy this exit.

### WP-03 — Ordered defaults and helper contracts

**Depends**: WP-01, WP-02.  
**Trace**: FR-003/004/005/008; Stories 1–2, SC-002; SPEC ordered rule table.  
**Owner/output**: internal/args/defaults.go, helper implementation and tests.

- [x] Implement clean as removal of only argv; Raw/clean never insert defaults. (Validated.)
- [x] Apply defaults sequentially: nil input -> clean current argv; color Undefined -> exact injected support; truthy json/markdown/csv -> color false; start = truthy start or cwd; relativeLicensePath = truthiness Boolean; direct = truthy ? numeric 0 : positive Infinity. Return same supplied object. (Validated.)
- [x] Implement Parse as clean then Defaults exactly once; preserve unknown/unrelated fields and no summary override. (Validated.)
- [x] Implement Has via reparsing current argv/cooked exact tokens, independent of earlier supplied argv or parsed value. (Validated.)
- [x] Cover present Undefined vs absence, explicit null/false, arbitrary callable truthy values, direct true/string 'false'/zero/NaN, repeated defaults 0 -> Infinity, support object identity and nil-versus-empty argv.
- [x] Assert no ordinary helper stdout/file effects; warnings are the only dependency stream effects. Check no automatic defaults enter ScanOptions/callable construction.

**Exit**: every ordered-table branch and helper boundary passes typed/presence/identity tests, including non-idempotent defaults.

### WP-04 — Facade and integration contracts

**Depends**: WP-03. Public facade completion additionally waits for F-003 Checker declaration/construction; the separate late projection waits only for F-006 `internal/render/options.go` and F-007 `internal/deliver/options.go` declarations published after WP-01, not their implementations. F-001 consumes these contracts for later integration; final F-001 wiring is not a prerequisite.  
**Trace**: FR-004/007/008; architecture public callable mapping, Stage seams and all-25 propagation.  
**Owner/output**: F-002 parser.go, internal/args/inputs.go and owned tests; not checker.go/main/cli, module files or consumer option declarations.

- [x] Expose agreed Raw/Parse/Defaults/Has/Known/Shorts contracts through root facade; leave clean unexported and preserve concrete parser errors/warnings.
- [x] Declare `args.CLIInputs` and implement `args.Inputs(model.ParseOptions) CLIInputs` in internal/args/inputs.go using consumer-owned `render.RenderOptions` and `deliver.DeliveryOptions{Files,Out model.Value}`; never define model/CLI duplicate delivery types. Provide full-bag projections without changing field types, presence or caller object identity; test every row above, including simultaneous modes and production+development and missing fields remaining Undefined.
- [x] Verify direct stays Value through Scan view, csv remains in original derivation bag, out enters both render/delivery, files does not remove out, and customFormat stays arbitrary Value.
- [x] Hand F-001 constructor inputs and two-prefix tests; F-001 owns native argv adapter, help/version priority/status, production composition and final all-flag executable tests. (Published in latest BUILD addendum; not executable certification.)
- [x] Hand F-003 no-default callable assertion; F-006 supplies exact support Value and owns detection/ANSI; F-009 owns customPath interpretation and ordered decode; F-008 owns fatal formatting, not nopt warning bytes. (Shared wrappers/projection tested; actual Checker construction/Scan assertion remains T025.)

**Exit**: facade and view tests pass with settled constructors and consumer-owned types; `cli -> args -> render/deliver -> model` stays acyclic with no inward model imports. No duplicate Checker, policy enforcement or output selection introduced. Projection is available to F-001 before final wiring; this exit requires no delivery implementation.

### WP-05 — Immutable fixture acceptance and target validation

**Depends**: WP-02/03 for parser acceptance, WP-04 for complete callable acceptance; F-001 executable availability only for final integrated build.  
**Trace**: FR-009; SC-001..004; architecture acceptance references and Implementation Order step 6.  
**Owner/output**: F-002 fixture/fuzz tests and Builder-owned BUILD.md; F-001 owns integrated executable evidence.

- [x] Read immutable ../fixtures/source-derived/parser/manifest.json plus README/coverage limits; check supplied hashes/lengths where provided, never invent missing integrity metadata or modify expectations.
- [x] Add two helper prefixes to manifest user argv; substitute only documented <ROOT> in input/expected copies. Decode <Infinity> solely as expected positive numeric infinity, not a CLI string/null.
- [x] Assert all five IDs: defaults, direct, structured-color, paths, repeated-defaults, exact typed fields/key presence and no argv after Parse/Defaults. Do not compare fixture indentation or JSON object order as parser output bytes.
- [x] Add structural all-schema/helper/grammar tests beyond fixtures; ensure malformed warnings assert category/stream/removal, not fabricated historical warning bytes.
- [x] Fuzz argv grammar and ordered object mutations using invariants (no unexpected panic, deterministic injected context, bookkeeping sequence, no cross-parser mutation); seed documented edges, not target-generated expectations. (Both bounded 3s sessions passed; BUILD.md.)
- [x] From target/: run go test ./model ./internal/args during development; then go test ./..., go test -race ./..., go vet ./... and go build ./cmd/license-checker when F-001 wiring exists. Record actual command results/toolchain and any cross-slice blocker rather than claim unrun success.
- [x] Audit every conformance limit and schema row; record provenance and ownership handoff in BUILD.md. Sibling report byte fixtures do not count as parser tests.

**Exit**: all F-002 structural and five typed fixture assertions pass; final combined commands have evidence or explicit outstanding integration blockers. Live source differential remains a separate manual maintainer release activity, never an agent gate.

## Dependencies and Parallel Execution

`F-001 early module bootstrap + F-008 contracts -> WP-01 -> WP-02 -> WP-03 -> WP-04 -> WP-05 final`.
The parallel carrier branch is `WP-01 -> F-006 render/options.go + F-007 deliver/options.go -> WP-04 args.CLIInputs/args.Inputs -> late F-001 wiring`. F-007 publishes `deliver.DeliveryOptions{Files,Out model.Value}` before its delivery implementation; no IO/path/diagnostic/export dependency gates that declaration. WP-04's public facade separately waits for F-003 Checker, not for final F-001 integration.

WP-05 fixture harness preparation can overlap WP-02; its parser acceptance waits for WP-03. After WP-01, siblings may implement only distinct owned files against the settled model. Early F-001 bootstrap requires no model-dependent harness or final constructors; late consumer projection and facade dependencies must not delay release of the early shared foundation or parser grammar/defaults. F-002 does not edit sibling files or module files to unblock them. F-001 alone reconciles the end-to-end graph and owns final integrated executable acceptance. Code imports remain `cli -> args -> render/deliver -> model`, never reverse edges.

## Validation Walkthrough and Conformance

1. Use an absolute disposable POSIX root with injected cwd/home/current argv/support/warnings, avoiding host terminal/environment dependence.
2. Test foundation before parser, then complete grammar/defaults/helper matrix, then the immutable five-case manifest, then facade/carrier propagation. Assert presence using Lookup, Infinity with numeric predicates, and identity via references; do not stringify values to compare them.
3. Run target-only commands in WP-05. Review schema coverage and failing-stage ownership; never refresh expectations from target output to obtain a pass.
4. Hand F-001 the native-prefix, current-versus-supplied argv, all-25 carrier and no-default Scan checks for final integrated tests. F-001's report/diagnostic byte assertions remain independent of F-002's typed tests.

| Surface | Required acceptance | Claim boundary |
|---|---|---|
| Schema/aliases/defaults/helper composition | Source-grounded structural/value/identity tests | SPEC labels application rules identical statically, not authenticated runtime parity |
| Five parser manifest cases | Exact typed fields and presence under static-compat-v1 | Source-derived expectations, not executed captures |
| Full nopt grammar, unsupported schema, bookkeeping/warnings | Documentary selected port plus structural token/type/order/category tests | Historically compatible; no invented warning/bookkeeping byte goldens |
| Shared JS model/prototype/UTF-16/coercion | Full specified structural tests supporting all consumers | Selected compatible observable contract, not JS VM ABI |
| Color support | Exact injected false/true/support object fallback/override | Automatic detection/rendering belongs to F-006; historical detection bytes unproven |
| Historical dependency/runtime identity | Explicitly waived/unproven | B-001 not authenticated/resolved; B-002 not a recovered lock |
| Scan/policy/config/render/delivery | Handoff contracts only | Implemented and verified by sibling owners |

No historic parity guarantee, source execution, implementation completion or phase PASS is implied by this plan.
