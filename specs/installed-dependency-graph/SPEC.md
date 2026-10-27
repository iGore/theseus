# Feature Specification: Installed dependency graph and scan coordinator

**Created**: 2026-10-26  
**Status**: Draft — static-compat-v1 acceptance; authenticated-parity gate waived; Q3 requires architectural disposition  
**Input**: F-003 from `specs/USE-CASES.md`; reimplement the bounded scan contract in Go.

## Scope

Own installed logical graph resolution, normalized descriptor handoff, graph traversal, ordering and scan coordination. F-002 supplies options; callable scans MUST NOT automatically invoke its defaults. F-004 supplies per-node records and final license normalization, F-005 supplies selection/policy, F-009 supplies custom configuration. These are composition seams, not cyclic specification prerequisites. Rendering, delivery and diagnostic byte formatting belong elsewhere. No package installation, live source execution, new security policy or synthetic Stack workflow is authorized.

### Evidence references

- **[SA-301]**: [Analysis Input-Field Inventory](../ANALYSIS.md#input-field-inventory), especially identity, dependencies, extraneous/root and normalized-versus-raw metadata; E-004 `source/lib/index.js:27-53,234-259`.
- **[SA-302]**: [Analysis graph Source-Dependency Contract](../ANALYSIS.md#read-installed-403-read-package-json-and-normalization), including versioned static read-installed@4.0.3 source/docs, normalization gap B-002 and loose semver contract.
- **[SA-303]**: [Analysis Flow Map](../ANALYSIS.md#flow-map), F-003 feature-slice row and F-003 dispatch in [USE-CASES](../USE-CASES.md); E-004 `source/lib/index.js:261-309,323-339,461-468`.
- **[CGC-301]**: CodeGraphContext `find_code("flatten")`, 2026-10-26: `lib/index.js:27` duplicate/prune predicates and `init:261` resolver settings/config-before-resolution/sorting confirmed. Graph excerpts are partial; direct reads of E-004:234-275,450-468 confirm recursion, identity deletion and callback tail. CodeGraphContext and spec-quality skills used.
- **[SA-304]**: [Analysis F-005 ordering/tokenizer](../ANALYSIS.md#f-005--complete-filterpolicy-ordering), E-004 `source/lib/index.js:298-355`; CodeGraphContext `find_code("init", repo_path="/workspace")`, 2026-10-26, and direct source read confirm exclusion tokenization at 313-315 after flattening, before sorted normalization/onlyunknown at 323-351 and empty check at 353-355. F-005 owns tokenizer semantics; F-003 owns this invocation/failure precedence.
- **[SA-305]**: [Superseding user approval](../SPECS.md#superseding-user-decision--source-derived-compatibility), [Analysis compatibility handoff](../ANALYSIS.md#source-derived-compatibility-fixture-handoff), [fixture README](../fixtures/source-derived/README.md), [manifest](../fixtures/source-derived/manifest.json) and [coverage](../fixtures/source-derived/coverage.json). The approval supersedes stale strict-parity blockers; source-derived expectations are not source captures. CodeGraphContext `find_code("init", repo_path="/workspace")` rechecked option forwarding, config mutation and post-flatten tokenizer precedence on 2026-10-26; its excerpt is partial, not a resolver runtime oracle.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Scan the installed logical graph (Priority: P1)

An auditor scans already-installed packages, including dependencies shared through hoisting rather than only nested folders.

**Why this priority**: Every downstream record depends on the graph being correct.

**Independent Test**: Use a controlled filesystem/resolver fixture with root→foo,asdf; foo→bar,baz,asdf; bar→baz. Check resolved object identities and emitted identities, without installing/running the source.

**Acceptance Scenarios**:

1. **Given** that fixture, **When** logical resolution runs, **Then** `foo.dependencies.asdf` references root's asdf object and `bar.dependencies.baz` references foo's baz object, not fabricated nested packages. [SA-302]
2. **Given** two branches with `shared@1` and a back-edge to an already-recorded root, **When** flattening runs, **Then** only the first `shared@1` record/subtree is processed and the back-edge does not recurse. [SA-301][CGC-301]
3. **Given** a node with missing version and a valid child `child@1`, **When** flattening completes, **Then** the invalid node's temporary identity is removed after traversal but `child@1` remains. [SA-301]
4. **Given** the materialized `installed/basic` tree at `<ROOT>` and each I-case's options, **When** the target scans it through the applicable callable/CLI options seam, **Then** its ordered final record map equals that case's `input-records.json`, and the integrated five report modes match the manifest's committed bytes after documented `<ROOT>` substitution. A renderer fed those records directly does not satisfy this scan test. [SA-305]

### User Story 2 — Select traversal without changing defaults (Priority: P2)

An auditor requests direct, production or development traversal; a callable client passes options explicitly.

**Why this priority**: Selection must match the original resolver and application predicates, not generic dependency categories.

**Independent Test**: Capture resolver arguments and traverse injected normalized graphs under absent/production/development/both flags.

**Acceptance Scenarios**:

1. **Given** F-002-normalized `direct:0`, **When** scanning, **Then** resolver depth is `0`, root and immediate dependencies remain eligible, and deeper edges follow the resolver's `parent depth > limit` rule. **Given** callable `direct:true` without defaults, **When** passed through, **Then** the resolver's nonnumber-depth fallback is `Infinity`, not `0`. [SA-302][SA-303]
2. **Given** root→required→extraneous and root→extraneous, **When** development-only traversal runs, **Then** root and directly reachable extraneous nodes remain, but the required nonroot subtree is pruned including its extraneous descendant; resolver `dev` is `false`. [SA-301][SA-302]
3. **Given** production and development both truthy, **When** traversal runs, **Then** either prune predicate may reject a node: extraneous nodes and required nonroot nodes are rejected; root is not exempt from the production extraneous test. [SA-301][CGC-301]

### User Story 3 — Compose a callable scan (Priority: P3)

A client receives restricted records together with a recoverable input error after all nonterminating scan stages.

**Why this priority**: Preserves the callable envelope independently of CLI delivery.

**Independent Test**: Stub resolver/config/derivation/policy seams, record invocation order and inspect the callback pair.

**Acceptance Scenarios**:

1. **Given** truthy `customPath` and a direct `customFormat`, **When** scanning, **Then** F-009's parse result replaces `options.customFormat` before resolution and is forwarded to F-004; the original options are not silently defaulted. [SA-303]
2. **Given** resolver callback `(E, usableGraph)` and a nonempty selected result, **When** policy does not terminate, **Then** the scan invokes `callback(E, restrictedRecords)` after policy, rather than discarding data or returning early. [SA-303]
3. **Given** successful exclusion-tokenizer preparation and an empty sorted/onlyunknown-selected set, **When** scanning continues, **Then** the pending error is replaced with `Error('No packages found in this path..')` before exclusion application; a nonempty set removed only by later exclusion does not trigger that replacement. [SA-303][SA-304; F-005 seam]
4. **Given** completed flattening yielding an empty collection and `exclude: ','`, **When** exclusion-tokenizer preparation runs, **Then** the match result is null and the unguarded `.map` raises an uncaught TypeError before lexical sorting, final normalization, onlyunknown or the empty check; `No packages found in this path..` is not created and the scan callback is not invoked. The same precedence holds for a nonempty flattened collection. Exact runtime error text remains B-002. [SA-304]

### Edge Cases

- Unmet dependency strings have no name/version: traversal uses temporary JavaScript-coerced identity `undefined@undefined` and deletes invalid identities after descendants; do not manufacture records for missing packages. [SA-301][SA-302]
- Root read failures, unreadable node_modules, links, peer mismatches, optional strings, hoisted cycles and conflicting same-name/version paths must exercise the complete rule tables below. [SA-302]
- Resolver errors are not all fatal; synchronous derivation/config IO failures and F-005 process termination are not guaranteed callback paths. No invented universal error wrapper. [SA-303]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-301**: The Go scan MUST consume caller-supplied options without running F-002 defaults: pass `start` unchanged to resolution, `direct` unchanged as depth, debug logger as log, and `dev:true` except `dev:false` when either production or development is truthy. Missing callable values MUST NOT acquire automatic cwd/direct/color defaults here. Example: callable `direct:true` → resolver nonnumber fallback `Infinity`; normalized `direct:0` → `0`. [SA-302][SA-303][CGC-301]
- **FR-302**: Resolution MUST preserve the complete read-installed logical/normalization contract in the ordered table below, including loose semver and object sharing. A raw package.json reader or physical directory walker alone MUST NOT be treated as equivalent. Example: declared foo→asdf hoisted at root → the same root asdf object. The acceptance profile is the approved `static-compat-v1`, with read-installed@4.0.3 as documentary contract reference, not recovered historical installation. The Architect MUST document its full Go dependency/reimplementation and transitive normalizer/semver choices; this spec does not select those packages. The compact installed fixture MUST NOT narrow this functionality. [SA-302][SA-305]
- **FR-303**: Flattening MUST follow the traversal table below, deduplicating by coerced `name + '@' + version`, not path, deriving current-first and deleting invalid identity after descendants. Example: `bad` with missing version→valid `child@1` leaves only `child@1`; two `x@1` branches retain the first branch's record/subtree. [SA-301][CGC-301]
- **FR-304**: The coordinator MUST preserve the seam sequence and output envelope below, including F-009 option mutation, F-004 final normalization before F-005 onlyunknown, lexical key sorting and callback-with-data on recoverable resolver errors. Example: traversal keys `z@1,a@1` → sorted seam keys `a@1,z@1`; `(E, usableGraph)` → `(E, restrictedRecords)` unless empty selection replaces E or policy terminates. [SA-303]
- **FR-305**: Normalized descriptors MUST preserve observable arbitrary fields/types/order and shared object identity for F-004/F-009, including mutable `readme`, author/repository objects, dependencies, path, root, extraneous, license/licenses and custom fields. String author/repository/readme/declaration normalization MUST be defined and tested under the disclosed read-package-json compatibility implementation, not replaced by raw JSON parsing. Example: foo's hoisted asdf edge → same descriptor as root's asdf, not a raw-JSON copy. Historical transitive version/ordering identity is unknown (B-002); full normalization functionality remains required, using typed/ordered assertions for uncovered cells. P-case normalized nodes are downstream seam inputs, not proof of raw-manifest normalization. [SA-301][SA-302][SA-305]
- **FR-306**: The coordinator MUST invoke F-005 exclusion-tokenizer preparation immediately after flattening and before lexical sorting, F-004 final normalization, F-005 onlyunknown and the empty check, independently of collection size. It MUST NOT defer preparation until exclusion application or convert its uncaught failures into callback errors. Example: `exclude: ','` → null match → uncaught TypeError on `.map`, even with no flattened records; no empty-set error replacement or callback occurs. Falsy exclude short-circuits preparation as defined by F-005; exact runtime error text remains B-002. [SA-304]
- **FR-307**: Acceptance MUST compare actual target bytes with the committed source-derived fixtures at their documented seams, and assert typed values, shared references, order, failure categories and timing for limited cells. Expected bytes MUST NOT be regenerated from target output. Tests MUST distinguish installed-tree integration, injected graph/coordinator contracts and downstream derivation/render seams; passing one MUST NOT stand in for the others. Example: I-direct's shallow tree → same map as I-all, but a separate deeper graph assertion still tests depth behavior. This establishes `static-compat-v1` compliance, not authenticated historical byte parity. [SA-305]

### Output Contract

This slice produces in-memory graph/records, not stdout or file bytes. F-006/F-007 own serialization/whitespace. No indentation, trailing LF or stdout/file difference is added by this slice.

| Boundary | Exact contract / example | Evidence |
|---|---|---|
| Logical graph | Root descriptor; `dependencies` contains ordered names mapping to descriptor references or unmet strings; parent references can cycle. `foo.dependencies.asdf === root.dependencies.asdf`; `bar.dependencies.baz === foo.dependencies.baz`. | SA-302 documentary baseline |
| Flattened records | Keys use `name + '@' + version`; first eligible identity wins. Invalid temporary keys deleted after children. Initialized record first field `licenses: 'UNKNOWN'`; additional field order/conditions owned by F-004, not redesigned here. | SA-301; CGC-301 |
| Sorted handoff | `Object.keys(data).sort()` order; `z@1,a@1` → `a@1,z@1`. Preserve source lexical comparison, not locale/natural/version sorting; runtime edge cells use disclosed B-002 compatibility assertions. | SA-303; SA-305 |
| Final envelope | `callback(inputError, restricted)`; `inputError = null` absent pending error, otherwise error object. Exact empty error message: `No packages found in this path..`. Records are F-005's result, not resolver data. | SA-303 |
| Sentinel seam | `UNKNOWN`, `UNLICENSED` are F-004 literals; private final normalization precedes selection, regardless of removal flags. F-004 owns styling and all record fields. | SA-303; Input-Field Inventory |

**Selected golden baseline**: `../fixtures/source-derived/manifest.json`, profile `static-compat-v1`, with the following I-cases and `installed/basic` inputs. These are committed source-derived expectations, **not executed/authenticated source output**. B-001 is expressly waived as an authenticated-parity gate, not evidenced or resolved. SA-302's shared-reference example remains a documentary structural oracle; there is no authenticated serialized graph/callback capture. [SA-305]

| Installed-tree case | Options before applicable defaults | Expected identity order | Expected fields in each record |
|---|---|---|---|
| I-all | `{"start":"<ROOT>"}` | `app@1.0.0`, `dep@1.0.0`, `extra@1.0.0` | `licenses`, `path` |
| I-production | `{"start":"<ROOT>","production":true}` | `app@1.0.0`, `dep@1.0.0` | `licenses`, `path` |
| I-development | `{"start":"<ROOT>","development":true}` | `app@1.0.0`, `extra@1.0.0` | `licenses`, `path` |
| I-both | `{"start":"<ROOT>","production":true,"development":true}` | `app@1.0.0` | `licenses`, `path` |
| I-direct | `{"start":"<ROOT>","direct":true}` | `app@1.0.0`, `dep@1.0.0`, `extra@1.0.0` | `licenses`, `path` |

Exact values are `app → {"licenses":"MIT","path":"<ROOT>"}`, `dep → {"licenses":"ISC","path":"<ROOT>/node_modules/dep"}`, `extra → {"licenses":"GPL-2.0","path":"<ROOT>/node_modules/extra"}`; `cases/<I-id>/input-records.json` is the complete ordered expected scan map. Materialize the existing three package manifests, without installation: app declares dep only; extra is installed but extraneous. I-direct's Boolean goes through F-002 defaults to depth `0` for CLI integration; callable forwarding still follows FR-301. Root plus first-level packages cannot prove deeper cutoff/hoist behavior. [SA-305]

For each I-case compare `cases/<I-id>/expected/{tree,json,csv,markdown,summary}.{report,stdout,stderr}` according to manifest hashes/lengths and status `0`. `.report` is raw formattedOutput for `--out`; `.stdout` adds exactly one LF; `.stderr` is empty for these successful cases. F-006/F-007 own those bytes, not a new graph serialization. Substitute `<ROOT>` consistently in inputs/expected copies; do not trim, reorder fields or normalize line endings. F-003's own graph/callback boundary has no textual indentation/newline. [SA-305]

#### Integration and structural test seams

| Seam | Required test / evidence | Explicit limitation |
|---|---|---|
| Installed filesystem → resolver → F-004 records → F-005 → callback → F-006/F-007 | All five I-cases above; test produced ordered maps before five-mode byte comparisons | Minimal tree has no deeper, hoisted, cyclic, peer, link or optional graph; passing it is not full graph coverage |
| Injected logical graph → flatten | SA-302 hoisted/shared example plus every resolver/traversal table branch; identity/reference, invalid/extraneous/root annotations, ordering and subtree pruning assertions | No complete graph byte oracle; test logical edges, not fabricated physical children |
| Raw manifest → normalized descriptor | FR-305 complete normalization implementation; arbitrary metadata/type/order and mutable shared descriptors; full loose semver ranges, including invalid non-range URL/tag fallback | Transitive normalizer/semver history unknown; Architect documents selected implementation and tests, not a recovered lock |
| F-009 config / F-004 per-node and final normalization | P-001..013 inputs/expected maps/assertions at their normalized-node seam; retain config priority, basePath and original `_args` forwarding | P inputs do not prove upstream normalization; M-relative render data does not prove basePath calculation |
| Coordinator → F-005 / F-008 | Instrument event order; `(E,usableGraph)` callback data, exact empty message, malformed exclude with empty and nonempty data, fatal derivation/config and policy termination | Assert error category, no callback and stage timing; historic exception/stack/debug/errno bytes are compatible only |

`coverage.json` production/development/start/direct/relativeLicensePath/exclude/customPath limited cells require these additional assertions, not waived functionality. Links/path spelling, filesystem enumeration and repeated-scan state must be disclosed/tested structurally under the selected profile. POSIX, no TTY/color/debug by default; explicit enabled cases retain their own contracts. [SA-302][SA-303][SA-304][SA-305]

### Algorithm Fidelity

#### Resolver/normalizer — complete ordered contract

All rows are from SA-302's read-installed@4.0.3 static source contract, retained in full under `static-compat-v1`; actual historical dependency/runtime resolution remains unknown (B-002). No-match branches, loose range handling and normalization are not reduced to fixture examples. [SA-302][SA-305]

| Order | Rule |
|---|---|
| 1 | Shallow-copy options; nonnumber depth → `Infinity`, then `Math.max(0, depth)`; nonfunction log → no-op; Boolean-coerce dev. Per-call `realpathSeen`/`findUnmetSeen`. |
| 2 | Concurrent scoped node_modules enumeration ignores read errors and dot names. Read-package-json normalizes descriptors; root read error is ignored and synthetic root used. lstat/realpath run; errors in `next` return `callback(null, [])`. |
| 3 | Synthetic root adds dependency `ANY` per installed name. Name mismatch → invalid. Save `_dependencies`; required `ANY` → actual version; valid loose semver range incompatible with installed version → invalid. Non-range URL/tag requirements are presumed valid. |
| 4 | Default `extraneous=true`; `path=existing path || folder`; populate realPath/link, parent only for nonlink, cache before recursion and assign depth. |
| 5 | For each installed child, if parent depth `> limit`, clear parent's dependencies to `{}` and return parent as callback child; otherwise recurse with `obj.dependencies[pkg]`. Computed local dev `rv` is not passed. Do not substitute a conventional depth cutoff. |
| 6 | InstalledData replaces/appends `dependencies[dep.realName]`; remove optional dependencies only when remaining value is a string. |
| 7 | Inherit/find unmet first on children, then recurse object dependencies, then current node. Resolve string edges via current dependencies, realName self, then ancestors, stopping at links. Found object replaces string; mismatched loose range logs `unmet dependency` and marks target invalid. Unfound edges remain strings. |
| 8 | Root peers search own children; other peers search ancestor dependencies, stopping at links. Missing peer adds string; incompatible peer marks target `peerInvalid=true`. |
| 9 | Set `root=true`; unmark root extraneous; recursively unmark required `_dependencies`, root/link dev dependencies only when opts.dev, plus peers. `findDep` searches current dependencies, self, ancestors. |
| 10 | Module-global `riSeen` persists between scans in this version; retention versus deliberate change is an explicit open target decision, not silently fixed. Transitive normalizer fields and metadata ordering require a disclosed pinned profile. |

#### Application traversal — ordered rules including fallback

| Order | Predicate/action | Worked result |
|---|---|---|
| 1 | Initialize `{licenses: UNKNOWN}`, compute coerced identity; truthy private initializes private marker. | name=`x`, version=`1` → `x@1` |
| 2 | Existing truthy `data[key]` → return, skipping whole subtree. | second `x@1` with unique child → neither second record nor that child processed |
| 3 | `(production && json.extraneous) || (development && !json.extraneous && !json.root)` → return, skipping whole subtree. | production + extraneous parent → no parent/descendant records |
| 4 | Otherwise insert current record and invoke F-004/F-009 derivation before children. | root first, child second before sorting |
| 5 | Visit dependencies in `Object.keys` order; compute child identity, skip already-present identity, otherwise recurse with shared data/options/basePath/original args. | shared `x@1` → first encounter wins |
| 6 | After descendants, falsy name OR version → delete current key; otherwise retain. | missing version with child `c@1` → only `c@1` retained |

#### Coordinator seams — fixed sequence

`debug scan(start)` → F-009 truthy customPath replacement → F-005 policy-list preparation → resolver → flatten with `basePath = relativeLicensePath ? json.path : null` and original options → F-005 exclusion-tokenizer preparation (uncaught failure stops here, including on empty data) → lexical sort → F-004 private/falsy/unknown final normalization → F-005 onlyunknown → empty check (may replace resolver error) → exclusion application → packages → excludePackages → excludePrivatePackages → failOn/onlyAllow → error debug → `callback(inputError, restricted)`. [SA-303][SA-304]

F-004 owns license classification/file reads, including flag-less private/readme/url overrides; F-009 owns arbitrary ordered config projection and error-as-value parsing; F-005 owns exact filtering and process-exit policy semantics. Coordinator MUST NOT translate their semantics into defaults, validate away arbitrary config, early-return merely on resolver error, or turn source policy termination into a successful callback.

### Key Entities

- **Normalized descriptor**: ordered arbitrary metadata plus logical dependency edges and resolver annotations; may be shared/cyclic and mutable.
- **Identity-indexed record collection**: first-encounter flattened records, then lexically ordered before normalization/selection.
- **Scan result envelope**: pending error/null plus restricted records on nonterminating completion; distinct from synchronous failures and policy termination.

## Success Criteria *(mandatory)*

- **SC-301**: Tests cover every resolver/traversal table branch, with hoisted/shared/cyclic, optional/unmet/peer/link, synthetic root, invalid identity, depth and all four production/development combinations.
- **SC-302**: Instrumented composition tests demonstrate the stated seam order, no automatic callable defaults, and resolver-error-with-data/empty-selection envelope behavior.
- **SC-303**: All five I-cases produce the committed ordered scan maps and all 25 case×report-mode cells match committed compatibility bytes (report/stdout/stderr) at their documented integration boundaries; compare manifest lengths/hashes and parameter-substituted bytes without normalization. Additional P derivation seams and structural limited-cell tests above also pass. This is a source-derived static-compat-v1 baseline, **not** authenticated source/target differential parity; B-001's historical-parity gate is explicitly waived. [SA-305]
- **SC-304**: Downstream architecture/conformance records explicitly name the complete resolver/normalizer/loose-semver implementation, runtime-edge test strategy, repeated-scan state and Stack disposition. Every limited graph/coordinator cell has an assertion linked to its full rule; no physical-only resolver, partial normalizer or unrecorded approximation is accepted. [SA-302][SA-305]

## Assumptions and Open Decisions

- Source commit is `de6e9a42513aa38a58efc6b202ee5281ed61f486`, license-checker 25.0.1. Go is the target; this spec does not choose packages or approve an API design.
- **B-001 (waived authenticated-parity gate)**: Complete authenticated output/graph captures remain absent. The user explicitly approved source-derived compatibility without guaranteed historical byte parity; this supersedes earlier strict blockers in SPECS.md. Compare target to committed static expectations, never label them captures. No source execution/install is allowed; any final live differential is maintainer-only and out-of-flow. [SA-305]
- **B-002 (selected baseline, not recovered provenance)**: `static-compat-v1` is approved: POSIX, non-TTY, color/debug disabled by default, source ordered rules and versioned documentary contracts. read-installed@4.0.3 is a contract reference, not evidence of the historically installed version. No dependency lockfile/Node/transitive-normalizer provenance was recovered. Architect must disclose complete normalizer/semver/runtime implementation choices and compatible limits; no inherited architecture approval, new historical oracle or further user answer is required to proceed. [SA-302][SA-305]
- **Q3 — Stack**: `lib/stack.js` is a separately importable legacy indexed result/error aggregator; no runtime application caller. Keep its status **undecided**, not implicitly retained or discarded. Must the Go surface expose an equivalent helper, or explicitly classify it out-of-scope? Main scan/CLI remain in scope either way. No invented user journey or assumed approval.
- **Repeated-scan state**: Explicitly decide whether module-global `riSeen` lifetime is preserved or declared compatible deviation; do not silently repair it.
- Resolved graph contracts can be tested independently using controlled fixtures/stubs; F-004/F-005/F-009 are integration contracts, not requirements to finish those implementations before specifying this one.

## Conformance Matrix

| Surface | Intended classification | Current limitation |
|---|---|---|
| Application traversal, option forwarding, seam order, callback envelope | identical to specified static rules | Source-backed contract assertions; no authenticated historical parity claim |
| I-all / I-production / I-development / I-both / I-direct × five modes | identical to committed static-compat-v1 fixtures at documented seams | Ordered produced maps plus report/stdout/stderr byte tests; minimal installed tree only |
| Logical resolver/normalizer and runtime edge behavior | compatible under static-compat-v1; full functionality retained | B-002 selected documentary profile, not recovered provenance; hoist/cycle/link/peer/optional/deeper-depth and normalizer cells require structural/type/order tests |
| Historic complete mode×flag×edge byte identity | compatible baseline only; authenticated identity waived | B-001 unavailable authentication retained, not resolved |
| Legacy Stack direct-path surface | undecided | Q3; no out-of-scope decision approved |

Only the superseding source-derived compatibility approval is asserted. No verifier PASS, oracle authentication, target test result, completed phase gate or historical byte-parity claim is asserted by this draft. Spec-quality acceptance uses the explicitly approved static-fixture/structural-test replacement for its historical differential-parity criterion. [SA-305]
