# Implementation Plan: Installed npm dependency graph (F-005)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)

## Summary

Reimplement the installed graph and complete manifest producer in `internal/npmgraph`, preserving JS-compatible ordered fields, physical and logical edges, shared identity, callback completion order and error lanes. Wire scan logging before F-003 format loading and the actual resolver after it. F-006 owns flattening; F-007/F-010 own empty-result presentation.

## Progress Checklist

- [x] Scope and predecessor plans checked.
- [x] Technical context, ordering and dependencies recorded.
- [x] Source assertions, worked fixtures and verification strategy mapped.
- [ ] Implement and verify each package test-first.

## Decision Log

- [x] Reuse F-002 `jsvalue`, `argv`, `diag` and its `parseInvocation`; reuse F-004 `spdx` parsing/correction and pinned tables. Retain the F-003 format-loading stage; do not duplicate any of them.
- [x] Use pointers for graph nodes, ordered JS values for properties, distinct `ANY`, undefined, strings and decorated empty-array roots; keep physical scan location separate from projected manifest `path`.
- [x] Port the complete reachable indexed dependency behavior and data designated `reimplement` by architecture, not just examples. Builder accesses dependency source/data only via CodeGraphContext. No original application execution or source-generated goldens.
- [x] Sibling reads launch in lexical order and complete through an injected scheduler/coordinator in completion order; serialize cache/graph writes and join workers, preserving the documented uncached-alias race. No recursive worker waits for children.
- [x] The coordinator defers a scope-free listing's continuation through its own ready FIFO and drains that FIFO before receiving the next filesystem completion, implementing the reachable dezalgo/asap ordering without goroutine-based deferral.
- [x] Before downstream stages exist, command tests inspect the real wired graph; executable checks use an available early exit. No probe flags, fake records, report or synthetic successful scan.

## Open Questions and Carryover

- [ ] **Blocked: full malformed-root output acceptance.** Phase 1 story 3 scenario 6 pins only synthetic-root callback branch, installed children and absence of `app@1.0.0`, not the complete ordered graph, records, streams or bytes. Test those stated facts; keep full-output coverage open rather than infer it from null, BOM or absent-root cases. See [architecture risks](../ARCHITECTURE.md#6-risks).
- [ ] **Blocked: historical TC-002–TC-005 whole-test verification** without the historical installed graph and later record/selection/completion stages. Recreate exact assertions against an explicitly suitable controlled fixture where possible, label it as such, and do not claim historical parity or assume counts are universal. TC-001's source-facing exported API is outside the CLI architecture; verify the corresponding internal callable stage, not a Node library export.
- [x] Native TypeError wording is runtime-dependent; test category, cause, stream and status, and the specified modern-runtime text only as a named diagnostic profile. Runtime stack/excerpts are excluded.

## Technical Context

**Language/Version**: Go 1.27; module `theseus/license-checker`.  
**Primary Dependencies**: stdlib only; architecture-assigned read-installed 4.0.3, semver 5.7.3, read-package-json, normalize-package-data, hosted-git-info, glob/minimatch, scoped enumeration, slide and related reachable helpers reimplemented; shared F-004 SPDX.  
**Storage**: local installed tree read-only; in-memory graph and pinned data.  
**Testing**: `testing`, `t.TempDir`, injected filesystem errors and completion schedule, captured streams, command tests and `os/exec`; no source execution or comparison.  
**Target Platform**: Darwin arm64, local Unix filesystem.  
**Project Type**: internal graph library and CLI composition stage.  
**Performance Goals**: none specified.  
**Constraints**: exact ordered mutations, identity, node/reference and error semantics; no network, lockfile, install, general JS runtime, premature downstream output or additional platform gate.  
**Scale/Scope**: all inputs reachable at the bounded application call site, not just fixture examples; no numeric scale target specified.

## Project Structure

```text
specs/installed-graph/{SPEC.md,PLAN.md,TASKS.md}  # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── npmgraph/  # graph, filesystem/scheduling ports, manifest and npm helpers
    ├── diag/      # existing console; add namespaced logging
    ├── jsvalue/   # F-002 ordered values; F-003 ordered JSON
    ├── spdx/      # F-004 pinned parsing/correction
    └── customfmt/ # F-003 format loading
```

**Structure Decision**: Architecture's `npmgraph.NewResolver(osGraphFS, scheduler, spdxEngine, debug)` and `Resolve(ctx, ResolveOptions{Start, Depth, Dev, Log})` are the stage boundary. Test seams are consumer-owned; all function names below are decomposition targets, not new public CLI surfaces.

## Work Packages

Tests precede each function. Dependencies listed refer to this plan; predecessor stages are available in architecture order. TC references specify applicable source assertions, not claims that unavailable historical tests have already passed. Derived cases supplement those assertions.

### WP1 — Graph values and option primitives

- [ ] Implement `NewNode`, `NewArrayRoot`, `CopyManifest`, `CopyRequirements`, `NormalizeResolveOptions` and `NewAnySentinel`. Preserve pointer identity, ordered own properties, array-root properties, absent versus undefined, recursively copied snapshots, JS Boolean/coercion, nonnumeric depth → Infinity, numeric clamp including NaN, and nonfunction log → noop. Inject context and filesystem/scheduler ports without I/O during construction.
- Functions depend on F-002 `jsvalue`; no other F-005 functions. Tests: FR-001/002/010; option and object identity cases; TC-001 callable-stage prerequisite, TC-002–TC-005 not directly exercised.

Depends: none

### WP2 — Semver parsing and constraints

- [ ] Implement `ParseLooseVersion`, `CleanVersion`, `ParseRange`, `ValidRange` and `Satisfies` with the full reachable semver 5.7.3 loose grammar, prerelease and invalid-range distinctions. Tests: `/normal` clean version, `/graph` mismatch, invalid `latest`, prerelease and boundary vectors; FR-002/007/008. Source TC-001–TC-005: indirect graph prerequisites.

Depends: none

### WP3 — Hosted URLs and npm names

- [ ] Implement `ValidateName`, `ParseHosted`, `HostedRepository`, `HostedRange`, `HostedBugs` and `HostedDocs`, including indexed host-specific templates, scp/URL/shortcut rules, escaping and core-name warning behavior. Preserve unknown URLs and distinguish repository from dependency formatting. Tests: full SPEC hosted rules, invalid/scoped names, `/normal` and no-legacy counterpart; FR-007/011. Source TC-001–TC-005: indirect.

Depends: none

### WP4 — Filesystem patterns and scoped enumeration

- [ ] Implement `EnqueueReady` and `DrainReady` as coordinator-owned FIFO helpers; enqueue the scope-free continuation exactly once, return to the coordinator, and drain queued functions in order before receiving another filesystem-completion event. This implements the reachable `dezalgo`/`asap` behavior; neither inline invocation nor `go cb()` supplies the required ordering.
- [ ] Implement `MatchNpmPattern`, `GlobManifestFiles`, `ExpandScopedNames` and `ListInstalledNames`, using injected I/O and reachable glob/minimatch behavior, ordering and errors rather than `filepath.Glob`. `ListInstalledNames` uses the ready FIFO when there are no `@` entries. Include `@` entries without type gate, scope listing failure invalidating combined list, hidden final-name rules and lexical launch ordering. Implement reachable graceful-fs retries/fallbacks at this port.
- Tests: FR-002/007/008/010; with `["b","a"]` and no scope, assert the callback is not observed inside the read handler and runs once with `["a","b"]` after that handler returns. With another filesystem completion already ready, assert the deferred callback runs first; test multiple FIFO continuations in queue order. Also cover README, man/bin, `.hidden`, scope failure and directory errors. Source TC-001–TC-005: indirect.

Depends: none

### WP5 — Manifest extras leaf helpers

- [ ] Implement `FixBundleExtra`, `NormalizeBin`, `CleanScriptPaths`, `ParseAuthors`, `ChooseReadme`, and `ReadGitHead`; preserve truthiness, bin sanitization/collisions, README preference, git refs and throw versus ignored-read behavior. Use F-002 ordered values and WP4 pattern behavior.
- Tests: each SPEC extras table row, `bundleDependencies:true` object versus array, nonstring bin entry fatal, README selection and git packed ref; FR-007. Source TC-001–TC-005: indirect.

Depends: WP4

### WP6 — Manifest extras orchestration

- [ ] Implement `RunExtras`, `AddGypfile`, `AddServerJS`, `AddAuthors`, `AddReadme`, `AddMans`, `AddBins` and `AddGitHead`. Follow ordered invocation and async completion writes without imposing an invented relative completion order; propagate glob errors and preserve synchronous unchecked throws.
- Functions depend on WP4/WP5; tests cover all nine extras and collision/controlled completion schedules, no-file and error branches; FR-007/013. Source TC-001–TC-005: indirect.

Depends: WP4, WP5

### WP7 — Manifest final fixers

- [ ] Implement `FixNameVersion`, `ExtractDescription`, `FixRepository`, `FixMetadataFields`, `FixPeople`, `ObjectifyDependencies`, `MergeDependencies` and `FinalizeManifest`. Run every fixer in SPEC and ANALYSIS § F-005 complete manifest normalization decision order, including warnings-only rules, arbitrary fields, property slots and required/optional/bundled/dev/peer collisions. Use F-004 SPDX validation and WP2/WP3; retain raw license values.
- Tests: each fixer table row and dependency merge order, `/normal` exact maps/fields, no-legacy counterpart, typo and `_id` positions; FR-007/011. Source TC-001–TC-005: indirect.

Depends: WP2, WP3, WP6

### WP8 — Manifest read and fallback

- [ ] Implement `StripReaderBOM`, `StripSafeJSONBOM`, `ReadEmbeddedPackage`, `ReadManifest` and `NormalizeManifest`. Use F-003 ordered JSON machinery while applying the two one-BOM passes only here. Preserve `index.js` fallback, ENOTDIR/original read error, parse callback error versus unchecked successful-null first-extra throw, and final-normalizer errors.
- Tests: two/three BOMs, invalid JSON with/without embedded fallback, null, empty directory, `index.js` and extras/fixer errors; FR-007/012/013. Source TC-001–TC-005: indirect.

Depends: WP6, WP7

### WP9 — Physical node construction

- [ ] Implement `ReadPhysicalNode`, `AssignResolverFields`, `ValidatePhysicalRequirement` and `PrepareChildReads`. Combine manifest, installed names, lstat/realpath and cache; handle root manifest failure with object `ANY`, absent-root array, nonroot empty result, path override, parent/link and exact assignment order. Cache before descent; physical validation uses actual dependency requirement, not computed dev fallback.
- Tests: empty/missing root, malformed root with children, `/linkscan`, `/graph` renamed and wrong nodes, field order/own undefined; FR-002/008/010/013. Source TC-004 absent-path resolver portion; others indirect.

Depends: WP1, WP2, WP4, WP8

### WP10 — Scheduled installed children

- [ ] Implement `ScheduleChildren`, `CollectCompletedChildren`, `ApplyChildResult` and `ReadTree`. Launch sorted, append in callback completion order, consume empty child arrays without undefined key, preserve overwrite slots/collisions and realpath alias races. The coordinator uses WP4 `DrainReady` before each filesystem-completion receive, including when a completion is already ready; do not use `select` to establish priority. Apply cutoff inside each child mapper, including leaf beyond limit; retain required strings and remove missing optional strings.
- Tests: injected competing completions and duplicate realNames, deferred scope-free continuation versus an already-ready I/O event, cached/uncached aliases, cycle, `/graph` broken child, `/scan` direct `0`, depth leaf exception; FR-002/008/010. Source TC-002–TC-005: indirect graph prerequisites.

Depends: WP9

### WP11 — Logical inheritance, peers and closure

- [ ] Implement `FindDep`, `FindUnmet`, `ResolveInheritance`, `ResolvePeers` and `UnmarkExtraneous`. Search logical dependencies then realName through parent chain to last link, visit once, retain mismatched object and exact log arguments, apply peer rules and `_dependencies` dev/peer last-writer closure; preserve strings, self-cycle and shared identity.
- Tests: full `/graph`, `/linkscan`, `/normal` and complete `/scan` graph, `ANY`, peer mismatch/string and unresolved cases, root and link dev behavior, deterministic schedules; FR-002/006/008/010. Source TC-002/003/005: indirect scope prerequisites.

Depends: WP1, WP2, WP10

### WP12 — Namespace logging and resolver boundary

- [ ] Implement `diag.NewNamespaces`, `Scan`, resolver logging methods and `npmgraph.NewResolver`/`Resolve`, including reachable debug 3.2.7, debuglog and ms configuration as assigned by architecture. Resolve options use `Dev = !(Production || Development)`; programmatic values are not defaulted a second time. Return callback-lane result separately from fatal categorized errors; numeric path and successful null remain fatal, never panic or turn into callback errors.
- Tests: exact `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=0` `/scan` and four-line `/graph` output, disabled silence and mismatch-only logging; root forms, F-002 options, FR-001–013. Source TC-001 callable-stage analogue; TC-004 resolver side.

Depends: WP1, WP11

### WP13 — Command wiring and executable verification

- [ ] Add `resolveGraph` and namespaced logger construction to `target/cmd/license-checker/main.go`: scan log before existing F-003 `loadFormat`, real resolver read after it, using shared F-004 SPDX and injected OS adapters. Preserve insertion point for F-008 preparation. Retain actual graph and fatal branch for F-006; no extraction, no report, no placeholder success.
- [ ] Command tests exercise the wired stage with the worked `/graph` and `/scan` fixtures, asserting graph references, unresolved strings, normalized values, debug, option propagation, and fatal versus callback lanes. Rebuild F-005 TC-001–TC-005 predicates only at available boundaries and record the historical/downstream blockers above. Scope-ID and no-packages report/stream examples belong to F-006/F-007/F-010 integration, not simulated here.
- [ ] From `target/`, run `go test ./...` and `go build -o <temporary-path>/license-checker ./cmd/license-checker`; run the built executable with `--help` and assert F-001 exact stderr, empty stdout and status 0. Since the worked F-005 scan cannot be observed through the executable before its real downstream stages, verify it through command-package tests of the wired stage; defer actual executable `/scan` and nonexistent-root byte checks until those stages exist. Do not execute source.
- Functions: `resolveGraph`, updated `run` and logger construction; use WP12 and existing parser, custom format and SPDX.

Depends: WP12

## Validation and Gates

- [ ] Cover every FR and all fixture graph fields/references; test scope/traversal IDs at F-006 integration and exact empty-scan output at F-007/F-010. Do not assume asynchronous completion order.
- [ ] Track TC-001 API scope and TC-002–TC-005 historical/downstream limitations explicitly; preserve source predicates without inventing historical output.
- [ ] Preserve the malformed-root Phase 1 coverage gap above through handoff; do not silently close it.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` absent; no plan hooks. Repository `scripts/record-reference.py` is not a setup or agent-context update script; no applicable setup script run.
- [x] Post-design gate: graph and manifest contracts are specified in SPEC and ANALYSIS; no additional design artifact is needed. The explicitly identified acceptance and historical blockers remain open.
