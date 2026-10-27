# Implementation Plan: Installed dependency graph and scan coordinator

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [shared architecture](../ARCHITECTURE.md)  
**Input**: F-003, `specs/installed-dependency-graph/SPEC.md`  
**Acceptance**: `static-compat-v1`; source-derived fixtures plus complete structural acceptance, not authenticated historical parity.

## Summary

Implement the complete installed logical resolver, selected manifest normalizer, npm-loose semver adapter, traversal, scan coordinator, callable construction and ancillary Stack helper in Go. Physical inventory is only the first resolver stage: preserve hoisted/shared references, cycles, ordering, annotations, unmet strings and source-specific depth behavior. Compose F-004/F-005/F-009 through the architecture's separate timing seams. No source install/execution, runtime JS, package installation, registry lookup or lockfile-derived replacement graph.

## Progress Checklist

- [x] Scope and FR-301–307 / SC-301–304 reviewed against SPEC and shared architecture.
- [x] Concrete target, package ownership, dependency order and acceptance profile recorded.
- [x] Architecture resolves SPEC Q3 (retain Stack) and repeated-scan lifetime explicitly.
- [x] Work packages, prerequisites, interfaces and validation mapped below.
- [x] Implement and check off WP-01–WP-09 acceptance items.
- [x] Obtain integrated five-case/five-mode evidence from F-001 without substituting renderer-only tests.

**Builder checkpoint, 2026-10-27 (latest):** the raw-envelope defect is implemented and tested, not deferred/reclassified: actual Array/Object PropertyView receivers; Array.map versus recursive object copy; primitive extras/write/final-failure timing; terminal null; typed failed-child arrays; shared projection/README and real production-selection/stream assertions. Full uncached tests/race/vet/build pass after the final edit, including unchanged five maps, 15 P seams and 25 CLI cells. The PATH-discovered installed target passed 50 stdout/out golden invocations; 75 I assets, manifest/coverage and 34 upstream source/table/license hashes match. Full static data and 27-warning inventories pass. T027/T056/T057/T061 and both handoffs are checked, with zero remaining TASKS/PLAN execution/acceptance boxes. See latest BUILD.md for evidence and the necessary concrete-*Object-to-PropertyView implementation refinement; SPEC/ARCHITECTURE are unchanged. No workflow/Verifier PASS or historical authentication is claimed.

- [x] Bounded WP-03 sparse integration: indexed script mutation uses F-002 APIs; filters/forEach skip absent slots and people map preserves sparse length, with explicit Undefined regressions.
- [x] Bounded WP-07 strengthening: Stack SetIndex assignments preserve out-of-order gaps; own-presence regression tests pass.
- [x] Bounded validation: canonical full uncached tests/race/vet/build, runnable executable and five producing maps/25 CLI golden cells rerun unchanged; full WP-09 audit now includes the repaired raw-envelope semantics and independently installed-target stdout/out verification.

## Decision Log

- [x] Follow shared architecture §§2–3, Package Decisions, npm semver adapter and Composition Root; do not reopen package selection.
- [x] Retain **complete** separately callable Stack; never route scans through it. This is the architecture's disposition of SPEC Q3, not an edit to the Spec-Writer's artifact.
- [x] Use per-scan realpath/findUnmet/riSeen and warning state; sequential scheduling preserves injected/native listing order and mutation slots. Dropping historical global cache leakage and asynchronous arrival order is a disclosed compatible choice.
- [x] Use F-002 ordered `model.Value/Object` and UTF-16 operations; F-009 `DecodeJSON` is the only ordered decoder. No map round-trip or substitute raw-only normalizer.
- [x] Preserve terminal failure versus recoverable CallbackErr. Source uncaught tokenizer failures map to terminal Type Fault, never callback completion, per architecture.
- [x] Put research/contract/data-model/quickstart information inside this plan only; user authorizes **only this file**. No TASKS, source, fixture, or other artifact changes in this stage.

## Open Questions

No unresolved planning clarification. Historical dependency/runtime provenance remains unknown by design, not an implementation blocker. Asset retrieval failure or a discovered rule/API contradiction must stop the affected work package and be reported; neither permits reducing functionality or silently choosing new versions.

## Technical Context

**Language/Version**: Go `1.26.0` directive; reference toolchain go1.26.7; module `theseus.local/licensechecker` under `target/`. Builder records actual toolchain.  
**Dependencies**: stdlib; `github.com/Masterminds/semver/v3 v3.5.0` behind `internal/npmsemver`; shared production construction also consumes architecture-selected style/diagnostic/SPDX components. No new framework.  
**Storage**: existing installed directories, manifests and normalization auxiliary files; in-memory ordered mutable descriptors/records. No persistent cache.  
**Testing**: stdlib testing, table-driven/fuzz tests, injected filesystem/graph/stage spies, disposable POSIX trees and final CLI integration.  
**Platform**: POSIX Darwin/Linux; non-TTY, debug/color off unless explicitly tested.  
**Project Type**: offline CLI plus public Go library; this slice supplies scan components and library construction.  
**Performance Goals**: no numeric throughput/latency target specified; do not invent one. Cache physical identities within a scan and terminate logical cycles without dropping required branches.  
**Constraints**: sequential scan; context-first IO/orchestration, cancellation between operations, no global chdir/env mutation; concurrent reuse of a mutable options bag unsupported. Independent Checkers share immutable tables only.  
**Scale/Scope**: full F-003 rule tables and selected normalizer/transitive data; compact installed fixtures do not narrow functionality.

## Constitution and Workflow Check

- [x] No `/memory/constitution.md` or repository `.specify/memory/constitution.md` found. AGENTS.md governs artifact ownership, Go default and specs/target separation.
- [x] `.specify/extensions.yml` absent: no executable before_plan/after_plan hooks, commands or prompts to surface.
- [x] No repository setup/agent-context shell scripts found by setup/agent-context filename search; no setup/update command executed.
- [x] Preserve unrelated working changes and staged target deletions; do not restore them or treat them as implementation/oracle evidence.
- [x] Automated acceptance uses immutable static fixtures and structural tests, not source execution. Maintainer-only final live differential is outside this workflow and not a gate.
- [x] Re-check after planning: only PLAN.md is produced; ownership, no-execution and compatibility gates still hold. No constitution violations require complexity justification.

## Planning Research (inline)

Context7 actively consulted on 2026-10-26: resolved **Masterminds semver** to `/masterminds/semver`, then queried Go v3 constraint grammar, prerelease handling and coercion globals. Retrieved NewVersion/NewConstraint and Constraints documentation confirms coercion controls are package variables, comma constraints are supported and prerelease inclusion can be broader than npm's same-tuple rule. Consequently, implement npm 5.5.0 grammar first and use version comparison primitives behind it; do not forward arbitrary constraints or change global coercion settings. Retrieved docs describe current APIs, not proof of availability in pinned v3.5.0: inspect that pinned version during implementation and do not use newer convenience flags implicitly.

The architecture's documented C7-GO and C7-NPM evidence fixes public-library/cmd/internal layout and logical-over-physical resolution. No additional architecture selection or artifact is needed. Static profile sources may be read as data; no JS evaluation or source tests run.

## Project Structure and Ownership

All paths below are planned, not created by this stage:

```text
specs/installed-dependency-graph/
  SPEC.md                    # existing, Spec-Writer-owned
  PLAN.md                    # this file only
  TASKS.md, BUILD.md          # later owners, not Planner outputs
target/
  checker.go                 # F-003 Checker construction/Scan and Stack facade
  model/
    graph.go                 # Node, ordered edges, ResolveOptions
    result.go                # ScanResult
    derivation_options.go    # DeriveOptions
  internal/
    fileio/                  # shared OS adapter + injected filesystem tests
    nodepath/                # shared POSIX/cwd-aware path operations
    npmsemver/               # full npm 5.5.0 loose grammar adapter + tests
    installed/               # complete normalizer/data, resolver + tests
    scan/                    # consumer interfaces, traversal/coordinator + tests
    legacy/                  # standalone Stack implementation + tests
  test/integration/          # F-001-owned final wiring; F-003 contributes graph tests
```

**Structure decision**: follow architecture's reusable root facade + public `model` + internal packages. No internal package imports the facade; `installed` never imports `derive`; `scan` imports installed/derive/policy/config contracts without reverse dependencies. New data/notices belong under `target/`, never under specs as generated application code. F-002 owns `model/value.go`, `object.go`, `options.go`, `environment.go`; F-008 owns `model/errors.go`; F-009 owns decoding. F-003 does not rewrite those shared files, policy/SPDX algorithms, CLI production wiring or renderer/delivery implementations. Coordinate any unavoidable go.mod/go.sum edits with the module bootstrap owner; pin, do not upgrade.

## Contracts and Integration Seams

### Data model

- `Node`: ordered Manifest, Path/RealPath/RealName, Parent pointer, Root/Extraneous/Link/Invalid/PeerInvalid, Depth, saved declarations, ordered Edges. Each edge has a name and **either** Node reference **or** unmet string Value. Reflect annotations and logical dependency references into custom projection's metadata view; no duplicate descriptor copies or desynchronized views.
- `Records`: ordered Object of ordered record Objects, initialized with `licenses: UNKNOWN`; use shared ordinary-object semantics and coercion. Object key enumeration and UTF-16 lexical sort are distinct operations.
- `ResolveOptions{Start Value; Depth Value; Dev bool; Log func(string,...Value)}`; pass Start/Depth unchanged at scan boundary. Resolver alone normalizes depth: nonnumber → Infinity, then Math.max(0,depth), including NaN semantics.
- `DeriveOptions{CustomFormat,Unknown,BasePath,Color Value; OriginalArgs *Object}`: pass original mutated scan bag, not a copy/defaulted schema. Root.path is BasePath only when relativeLicensePath truthy. Nil original args remains distinct for direct Derive callers.
- `ScanResult{Records *Object; CallbackErr error; CustomFormat Value}` and separate terminal error. A terminal return is not successful callback completion, even if partial records exist internally.

### Fixed callable/API boundaries

| Consumer / producer | Contract and ownership |
|---|---|
| Root facade | `New(Environment) *Checker`; `(*Checker).Scan(ctx,ScanOptions)(ScanResult,error)`; construct without defaulting/scanning or importing cli |
| scan → installed | `installed.New(fs,normalizer,versions)`; `Resolve(ctx,ResolveOptions)(*Node,error)` may return usable graph **and** pending error |
| installed → normalizer | `installed.NewNormalizer(fs,config.DecodeJSON,versions)`; `Read(ctx,path)(Value,error)` |
| installed → npmsemver | `npmsemver.New()`; Clean, ValidRange, Satisfies; full selected loose grammar |
| scan → derive (F-004) | `Derive(ctx,*Node,DeriveOptions)(*Object,error)`; `NormalizeRecord(record,unknown,color) error` |
| scan → config (F-009) | `Load(Value) Value`, including ErrorValue; truthy customPath replaces caller customFormat |
| scan → policy (F-005) | `PreparePolicies(*Object)(PreparedPolicies,error)` before resolver; `PrepareExclude(Value)(PreparedExclude,error)` after flatten; `KeepUnknown(*Object,Value)(bool,error)` per normalized record; `ApplyRestrictions(*Object,PreparedExclude,PolicyOptions)(*Object,error)` after empty check; `Enforce(*Object,PreparedPolicies) error` last |
| scan → diagnostics (F-008) | DebugLog, DebugError and typed terminal diagnostics; one emission owner, no policy double-print |
| scanner construction | `scan.New(resolver,deriver,selector,loader,logger)`; interfaces at consumer, producers concrete |
| Stack facade | `NewStack`, Add/Test/Done with typed Go callbacks preserving original Value arguments; legacy helper has no dependency from scan |

Use architecture's policy-owned prepared types rather than inventing another common package or collapsing policy into a single Apply. F-005 CLI-only Preflight is **not** called by callable Scan. Constructor wiring follows architecture Composition Root: filesystem/versions/SPDX → style/logger → loader/projector/classifier/deriver → manifest/resolver/selector/scanner. Other root helper facades remain their owning slices' responsibility; coordinate shared Checker fields without parallel edits to checker.go.

## Ordered Work Packages

Unchecked implementation boxes remain uncertified even where substantial code exists. `Depends` identifies real gates, not just suggested order; independent normalizer and graph tests can use stubs before full cross-slice implementation exists.

### WP-01 — Shared graph contracts and native adapters

**Depends**: F-002 ordered Values/Object/coercions/options/environment; F-008 Fault shape for error adapters; module bootstrap.  
**Traceability**: FR-301, FR-305, resolver rows 1–4; architecture shared ownership/IO choices.

- [x] Add F-003-owned model files exactly as above; test shared object reference/cyclic metadata views, annotations, saved declarations and unmet strings.
- [x] Implement consumer-required `fileio.OS` ReadFile/Lstat/Stat/ReadDirNames/Realpath/MkdirAll/WriteFile with snapshotted cwd. ReadDirNames uses open File.ReadDir(-1), not sorted os.ReadDir. Inject listing order and errors in tests.
- [x] Implement nodepath basename/extname/join/dirname/resolve/relative; same-path relative is empty string, no global chdir; follow source unsanitized joining rather than adding policy. Lexical escape tests perform no filesystem effects; all real IO tests use disposable sandboxes. Dirname intermediate spelling and Join trailing separators have additional red-first regressions.
- [x] Validate Node/Value ownership and no unordered map controls output. Preserve text replacement decoding versus raw byte reads at consumers, lstat versus stat link behavior, 0777/0666 modes with umask.

### WP-02 — Complete npm semver adapter

**Depends**: module pin; shared Value handling where needed. Can proceed parallel to WP-01.  
**Traceability**: FR-302, FR-305; resolver rows 3,7,8; architecture npm adapter.

- [x] Implement npm 5.5.0 loose Clean/ValidRange/Satisfies using pinned Masterminds comparison primitives, isolated grammar and no global mutation.
- [x] Cover exact/inequality/partial/x/*/tilde/caret/hyphen/space-AND/OR, empty range, loose prefix/spacing/version cleaning, prerelease and metadata; guard Masterminds-only `!=`, `=>`, `=<`, comma syntax according to selected npm grammar.
- [x] Enforce prerelease admission on same major.minor.patch tuple in the same OR comparator set. Tests include ^0.2.3, ~1.2.3, 1.2 - 1.4.5, 1.x, alternatives, invalid versions and ranges.
- [x] Keep tag/URL/non-range bypass at resolver call sites; semver adapter must not label them valid ranges. Record full grammar rule coverage, not just successful examples.

### WP-03 — Full selected normalizer, extras and data

**Depends**: WP-01, WP-02; F-009 shared DecodeJSON (contract/stub first, real decoder before acceptance).  
**Traceability**: FR-302, FR-305, FR-307; SC-301, SC-304; architecture full normalizer profile.

- [x] Read pinned static sources/data: read-package-json 2.0.0/read-json.js, normalize-package-data 2.0.0/lib, hosted-git-info 2.1.4/index.js/git-host.js/git-host-info.js, readdir-scoped-modules 1.0.0 and glob 5.0.3. Also read read-installed 4.0.3/read-installed.js for WP-04. Use architecture's unpkg version-pinned references; inspect transitive rule/data dependencies instead of guessing small replacements.
- [x] Builder recorded exact URLs, hashes, selected profile, table counts/content checks, attribution/licenses and retrieval results in BUILD evidence and target notices. Static HTTP reads only; no downloaded JS executed or installed, no target-authored expected output. Matching transitives and README-contained MIT terms are now included; complete data hashes and all 27 warning productions pass.
- [x] Ordered raw parsing strips manifest BOM; support static `/**package ... **/` fallback from index.js without evaluation; preserve arbitrary fields/types, duplicates/order via shared decoder.
- [x] Implement **all** extras: gypfile/install, server.js/start, scriptpath cleanup, AUTHORS contributors, preferred README/readmeFilename, man/bin expansion, gitHead/ref reads and bin reference warnings. Pin deterministic extras schedule to selected source order and test warning/error branches.
- [x] Implement full fixer order name/version/description/repository/modules/scripts/files/bin/man/bugs/keywords/readme/homepage/dependencies/people/typos then `_id`; include full description/typo/core-module and hosted templates/data.
- [x] Preserve optional declaration overrides, author/contributor name/email/url normalization, repository objects/shorthands for GitHub/Bitbucket/GitLab/gist, mutable README and missing README sentinel `ERROR: No README data found!`.
- [x] Implement every glob pattern used by this profile with selected dot/directory/mark/nocase/order/symlink rules; do not shell out or expand scope into a generic glob product.
- [x] Test every extra/fixer branch with typed, ordered metadata assertions and arbitrary custom projection. P-case normalized descriptors cannot count as evidence of upstream manifest normalization.

### WP-04 — Logical resolver and state lifecycle

**Depends**: WP-01–03. May develop logical stages against a stub normalizer, but finish with real normalization.  
**Traceability**: FR-301–302, FR-305, resolver rows 1–10; SC-301, SC-304.

- [x] Shallow-copy options, normalize depth/log/dev, allocate per-call caches; enumerate scoped node_modules ignoring read errors/dot entries; test injected order, root manifest failure synthetic ANY declarations and lstat/realpath `next` failure's null-error/unusable-graph behavior without manufacturing a valid root.
- [x] Save `_dependencies`; ANY → actual version; name/range mismatches annotate invalid; initial extraneous/path/realPath/link/nonlink parent/depth; cache before recursion. Distinguish physical realpath identity from later name@version dedup.
- [x] Implement unusual **parent depth > limit** expansion branch, dependency clearing and parent-as-child callback outcome; numeric zero, negative, Infinity, NaN, omitted and Boolean depth tests. Computed dev rv must not replace requirement passed to recursion.
- [x] Replace/append installed children by realName in declaration slots; remove optional edges only if still strings. Test malformed/missing manifests and invalid descriptors independently of missing dependencies.
- [x] Implement children-first unmet inheritance, object-edge recursion then current node, findDep current/self/ancestors with link stops; replace strings by shared Node pointers; retain unfound strings; log incompatible found ranges and mark targets invalid.
- [x] Root peers search children, other peers ancestors with link stops; missing peers strings, mismatches peerInvalid. Set root and unmark extraneous via saved required/peers and root/link dev only with Dev=true.
- [x] Test full root→foo/asdf, foo→bar/baz/asdf, bar→baz shared-reference example, scoped nodes, links, cycles, conflicting physical same-name/version nodes, optional/unmet/peer cases and deep graphs. Assert annotations and edge/property order, not just flattened records.
- [x] Test two calls on one Checker after filesystem change, independent Checkers and cancellation: no stale riSeen/realpath/findUnmet nodes or warning suppression. Public link-path/repeated-target mutation and environment snapshot tests now complement raw warning isolation; scan's normalizer warning sink is intentionally nil.

### WP-05 — Current-first traversal and derivation handoff

**Depends**: WP-01, F-004 Derive interface and F-009 projector contract; can use graph/deriver stubs independent of WP-04 completion.  
**Traceability**: FR-303, FR-305; traversal rows 1–6; SC-301–302.

- [x] Build coerced name+'@'+version, initial UNKNOWN/private state, truthy existing-record dedup and combined production/development prune before deriving/recursing. First identity skips whole later subtree.
- [x] Insert/derive current node before children, enumerate ordered dependency keys and share mutated options/basePath/original args; no graph copy or sorting before flatten. Preserve F-004/F-009 README mutations visible through shared descriptors.
- [x] Recurse unmatched child identities and delete falsy name/version only **after** descendants. Unmet strings use temporary undefined@undefined, not fabricated records; typed array/object/number identity coercion and integer edge enumeration assertions now complement the invalid/cyclic traversal tests.
- [x] Test duplicate identity with unique child, root back-edge, missing-version parent with valid child, all four production/development combinations, extraneous root under production and required subtree with extraneous descendant under development.

### WP-06 — Coordinator timing and error envelope

**Depends**: WP-05; F-004/F-005/F-008/F-009 fixed APIs; WP-04 may initially be a resolver spy.  
**Traceability**: FR-301, FR-304, FR-306–307; SC-302; coordinator sequence.

- [x] Implement exact sequence: debug scan → truthy customPath Load/replace caller customFormat → PreparePolicies → Resolve → flatten → **PrepareExclude** → JS lexical key sort → per-record NormalizeRecord then KeepUnknown → empty check → ApplyRestrictions → Enforce → DebugError if pending → normal ScanResult.
- [x] Forward original Start/Direct/Log; Dev = !(production || development). Do not invoke Defaults or CLI Preflight. Callable direct:true reaches nonnumber Infinity fallback; F-002 CLI direct:true reaches numeric 0.
- [x] Preserve graph with resolver error; empty sorted/onlyunknown result replaces pending error with exact `No packages found in this path..`. Empty only after restrictions does not create/replace this error.
- [x] PrepareExclude runs on empty **and** nonempty flatten output before sort/finalization. For `exclude: ','`, test terminal Type Fault at null.map stage, no empty-error replacement, no CallbackErr completion, no subsequent stage. Falsy exclude still calls the timing seam and follows policy's disabled result.
- [x] Instrument ordered events, not just result equality: per-record finalization immediately precedes KeepUnknown; restrictions order remains F-005-owned; policy emits once then returns terminally; config/derivation fatal errors stop without universal wrapping. Config ErrorValue remains a value until a real operation fails.
- [x] Assert customFormat replacement, relativeLicensePath root.path and original `_args` forwarding, recoverable resolver error with nonempty restricted records, empty replacement and cancellation. Preserve effective CustomFormat in successful envelope for render refresh.

### WP-07 — Legacy Stack helper

**Depends**: F-002 Values/sparse array model; independent of resolver/policy.  
**Traceability**: SC-304 and architecture Stack disposition resolving Q3.

- [x] Port source lib/stack.js statically into internal/legacy with facade. Add(fn func([]Value)(Value,error)) allocates an index and returns callback taking original Values. Public NewStack/Stack facade is now callable.
- [x] Truthy first callback argument occupies sparse error slot; increment finished, run fn with **all** args, assign indexed result, then Test. A terminal fn error stops before result assignment/Test.
- [x] Done stores callback/data then immediately Test; finished >= total triggers callback; errors are null only when sparse errors length is zero, otherwise sparse array with Undefined holes. Preserve result/index order.
- [x] Test zero total, repeated completion/Test, deferred Done, sparse errors and repeated callback invocation; no exactly-once guard or invented concurrency. Scan never imports/uses Stack.

### WP-08 — Callable composition and real-seam integration

**Depends**: WP-02–07; concrete F-004/F-005/F-008/F-009 implementations and shared style/SPDX data.  
**Traceability**: FR-301, FR-304–307; SC-302–304; architecture constructors.

- [x] Implement F-003-owned checker.go construction and Scan delegation in architecture recipe order; no CLI import, automatic Defaults or constructor scan. Use shared immutable tables, per-invocation mutable state.
- [x] Build external-consumer tests using public model options/results and ancillary Stack, ensuring caller can construct ordered values without internal imports. Preserve terminal error and CallbackErr distinction.
- [x] Exercise P-001..013 plus documented variants at **normalized-node/derivation** seam through real F-004/F-009; assert pre-final fields, mutable readme, config priority, basePath and original args. Do not claim these tests prove raw normalization.
- [x] Reconcile constructor signatures with F-001 integration owner and F-002 options without altering another slice's artifacts/files. Concrete Checker collaborator contract is published in BUILD.md for receiver-wrapper owners; CLI integration still belongs to F-001.

### WP-09 — Static fixture and structural acceptance

**Depends**: WP-08; F-001 CLI wiring, F-002 defaults, F-006 rendering and F-007 delivery for final byte acceptance.  
**Traceability**: FR-307; SC-301–304; SPEC Conformance Matrix and coverage.json limited cells.

- [x] Materialize existing `../fixtures/source-derived/installed/basic` manifests into fresh temporary trees without installation. Scan actual filesystem through resolver → derivation → policy; I-all/production/development/both/direct must produce ordered expected maps from each case's input-records.json (licenses then path).
- [x] Assert case orders: all/direct app,dep,extra; production app,dep; development app,extra; both app. CLI direct defaults separately from callable true; deeper cutoff cannot be established by shallow I-direct fixture.
- [x] With F-001, test all 25 I-case×mode cells through producing scan/CLI path. Compare report/stdout/stderr bytes, status 0, original manifest SHA256/lengths and documented `<ROOT>` substitution in expected copies. No trim, field sort, LF normalization, generated expectations or direct-render-only replacement.
- [x] Retain distinct suites for installed-tree integration, raw normalization, injected logical graph traversal, coordinator timing and P derivation seams. Map **every** resolver row 1–10, traversal row 1–6 and limited graph/coordinator coverage cell to named tests; fixture success cannot waive missing branches.
- [x] Run from target: `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; include targeted semver/normalizer/installed/scan/legacy suites and fuzz regression seeds for grammar/ordered metadata. Record actual commands/results later in Builder evidence, not presumed success here.
- [x] Report conformance honestly: exact equality to selected fixture/static application rules; logical normalizer/runtime/lifetime scheduling compatible profile; historical mode×flag×edge authentication remains waived/unproven. Do not claim historical parity or wire maintainer differential into a gate.

## Dependencies and Execution Order

```text
F-002 model + F-008 errors ──> WP-01 ─────────────┐
module pin ─────────────────> WP-02 ─────────────┼─> WP-03 ─> WP-04
F-009 DecodeJSON ────────────────────────────────┘
WP-01 + F-004/F-009 contracts ─> WP-05 ─> WP-06 (F-005/F-008 contracts)
F-002 Value model ────────────> WP-07
WP-02..07 + concrete partner seams ─> WP-08
WP-08 + F-001/F-002/F-006/F-007 ────> WP-09
```

F-003 does not block other slices' unit work on completion of a full scan. Publish the architecture-fixed graph/derivation/result contracts first; use injectable producers for parallel tests. Shared decoder and model are prerequisite production dependencies, not permission to create private substitutes. Final facade construction waits for concrete dependency implementations; final report acceptance is coordinated with F-001, which owns executable wiring.

## Validation Handoff / Quickstart (planned)

1. From repository root inspect immutable fixture manifest/coverage and selected static profiles; do not install/run source or use deleted target material.
2. Build target tables/adapters and branch tests first, then run installed, scan, legacy and public-facade tests against controlled files/stubs.
3. Run real I producing-stage maps, P derivation seams and coordinator failure-order tests; independently run integrated five-mode byte matrix once sibling implementations are ready.
4. Execute the Go command gate above from `target/`. Builder records commands/toolchain, source-data hashes/notices, branch-to-test coverage, deliberate compatible decisions and outstanding failures in its owned BUILD.md; Task Decomposer creates TASKS.md later.

No release/performance claim, completed build, verifier PASS or authenticated oracle result is made by this plan. Unfinished checklist work stays visible for task decomposition and implementation.
