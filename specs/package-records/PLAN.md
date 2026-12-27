# Implementation Plan: Extract Package License Records (F-006)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: [F-003 plan](../custom-format/PLAN.md), [F-004 plan](../license-classification/PLAN.md), [F-005 plan](../installed-graph/PLAN.md).

## Summary

Extract the resolved graph into an insertion-ordered package-ID table of ordered JS-compatible fields. Preserve projection, declarations, physical evidence, traversal and unchecked error boundaries exactly; leave sorting, private/unknown normalization, filtering and presentation to subsequent stages. Use the actual selected format, graph, classifier and candidate selector supplied by predecessor stages.

## Progress Checklist

- [x] Planning scope confirmed against SPEC and predecessor plans.
- [x] Technical context and decisions recorded.
- [x] Bottom-up work packages, dependencies and source-test mapping recorded.
- [x] Validation approach and Phase 1 risks recorded.
- [ ] Implement and verify each function test-first.

## Decision Log

- [x] Reuse `jsvalue` ordered values and absence/undefined semantics, `customfmt` selected value, `license` classifier/candidates and `npmgraph` shared node identities; do not recreate predecessor packages.
- [x] `records.Table` is an ordered ID-to-ordered-field structure shared with later stages. Use consumer-owned evidence I/O and classifier ports. Names below are decomposition targets, not a new public CLI API.
- [x] Preserve resolver-provided path independently of physical scan path and relative evidence base. Use lstat, not stat, for evidence; no sorting of graph children or evidence listings.
- [x] Until rendering/delivery exist, command tests inspect the actual wired extraction; built executable checks a real early exit, not a simulated report.

## Open Questions and Carryover

- [ ] **Blocked: historical replay**: original installed graph and locale/abbrev bytes are unavailable. Preserve TC-001–TC-011 as stated; exercise their predicates with the explicitly synthetic fixtures, not a claim of historical parity.
- [ ] **Blocked: malformed-root complete output**: F-005 story 3 scenario 6 only specifies callback/synthetic-root branch, children and no `app@1.0.0`; full ordered graph, records, streams and bytes remain unpinned. Test stated facts only; do not infer missing output.
- [x] Phase 1 F-006 story 1 scenario 1 mislabels its table as post-selection. Assert it **pre-F-007** with gamma Apache-2.0 and mono null; F-007 separately sorts and changes them to UNLICENSED and UNKNOWN. Do not normalize early.
- [x] Native error spelling is runtime/OS dependent. Assert kind, operation, path, unchecked boundary, streams and status; exact Node/Linux wording is conditional on the named profile, not a Darwin gate. Final CLI diagnostics require later completion.

## Technical Context

**Language/Version**: Go 1.27, module `theseus/license-checker`.  
**Primary Dependencies**: standard library; existing `internal/jsvalue`, `customfmt`, `license`, `spdx`, `npmgraph`, `diag` and command wiring.  
**Storage**: read-only local evidence files; ordered in-memory graph and records.  
**Testing**: `testing`, `t.TempDir`, injected filesystem/list order and errors, command tests and `os/exec`; no source installation, execution or generated golden comparisons.  
**Target Platform**: Darwin arm64, local Unix filesystem.  
**Project Type**: internal extraction library and CLI composition stage.  
**Performance Goals**: none specified.  
**Constraints**: JS compatibility at specified boundaries, no panic for specified failures, no network, no premature rendering or normalization.  
**Scale/Scope**: all reachable graph nodes and specified evidence/format combinations; no numeric scale target specified.

## Project Structure

```text
specs/package-records/{SPEC.md,PLAN.md,TASKS.md}  # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── records/   # ordered table, extraction, evidence ports
    ├── jsvalue/   # existing ordered JS values
    ├── npmgraph/  # existing resolved graph
    ├── customfmt/ # existing selected format
    ├── license/   # existing classifier and candidate selector
    └── spdx/      # existing pinned classification support
```

**Structure Decision**: `records.NewExtractor(osEvidenceFS, classifier, candidates)` and `Extract` implement the architecture boundary. OS operations are injected; constructors have no side effects. Preserve categorized errors and never exit in the package.

## Work Packages

Write each function's tests first. `TC-...` refers to this SPEC's source assertions; synthetic fixtures exercise their predicates without reconstructing the original installation. Dependencies below are within this plan; predecessor stages must already be available.

### WP1 — Ordered records and inclusion primitives

- [ ] Implement `NewTable`, `RecordID`, `IncludeField` and `NewRecord` using predecessor JS coercion, own-key order, truthiness and ordered assignment. Initialize licenses then private; distinguish absent format from null (null property access is TypeError), and maintain overwrites in place.
- Functions depend only on predecessor `jsvalue`; tests: TC-001/006 prerequisites; integer keys, owned undefined, truthy private, falsy identities, `false` inclusion and null-format failure.

Depends: none

### WP2 — Metadata normalization

- [ ] Implement `NormalizeRepository` and `ProjectMetadata` for included repository, object URL and object author in specified order. Apply first-occurrence replacements and trailing `.git` removal; author URL overwrites web URL. Preserve non-string and absent gates.
- Functions: `NormalizeRepository` is a leaf; `ProjectMetadata` calls it and WP1 `IncludeField`. Tests: TC-002/006 projection prerequisites; repository collision, string author vs object author, missing `.web` own undefined and author override.

Depends: WP1

### WP3 — Custom projection

- [ ] Implement `ProjectCustom` and `ProjectPath`: unknown dependencyPath first, custom keys in JS enumeration order, truthy string copy, truthy non-string suppression, falsy defaults and exact false disablement, then included truthy string path. Preserve private and dependencyPath collision behavior.
- Functions depend on WP1 `IncludeField` and predecessor value operations. Tests: TC-002, TC-006–TC-008; defaults, own undefined, false, integer keys, path/private and dependencyPath collision examples.

Depends: WP1

### WP4 — Evidence text and paths

- [ ] Implement `EvidencePath`, `FormatLicenseText`, `ExtractCopyright` and `IsNoticeName`. Follow Node Unix path/basename/extname semantics and truthy base, CSV quote/newline rules, non-CSV trim, exact paragraph filtering and first-only duplicate comparison, notice first-extname-removal rule.
- Functions are leaves over standard and predecessor JS primitives. Tests: TC-009–TC-011, absolute/relative paths, CSV/non-CSV byte examples, repeated copyright, excluded notices and unusual first character.

Depends: none

### WP5 — License declaration and README

- [ ] Implement `ReadFallbackReadme`, `MapLicenseArray` and `ApplyDeclaration`. Projected readme must precede physical fallback; respect falsy path guard, exact README filename, precedence `license || licenses`, object/array handling, null member TypeError, F-004 classifier and single-element unwrap.
- Functions: `ApplyDeclaration` calls the two helpers and existing F-004 classifier; uses WP1 record assignment. Tests: TC-001, TC-003–TC-005 classification prerequisites; README collision and opposite guard, raw arrays, invalid object value, non-string readme TypeError and classifier-null branches.

Depends: WP1

### WP6 — License evidence enrichment

- [ ] Implement `EligibleForFileGuess`, `ApplyLicenseCandidate` and `ApplyLicenseFiles` using F-004 six-bucket selector and injected exists/list/lstat/read. Only regular files qualify; every eligible candidate can classify but only index zero supplies evidence fields. Preserve array `indexOf` versus string semantics, reread empty content, custom/inclusion gates and unchecked filesystem errors.
- Functions call WP4 paths/text/copyright, WP1 inclusion and predecessor classifier/candidates. Tests: TC-003–TC-005, TC-009–TC-011; URL→MIT*, declared MIT unchanged, LICENSE directory then COPYING ISC*, symlink, later candidate, false field gates, unreadable file and ENOTDIR.

Depends: WP1, WP4

### WP7 — Notice evidence

- [ ] Implement `ApplyNotices` using directory order, WP4 `IsNoticeName`/`EvidencePath` and injected lstat. Last regular notice wins, regardless of format gates; propagate native unchecked errors.
- Tests: TC-009/010 path-related prerequisites; multiple notices, symlink/nonregular entries, relative base and false format values.

Depends: WP4

### WP8 — Node assembly

- [ ] Implement `ExtractNode` to call WP2/WP3 before WP5, then list an existing path and call WP6/WP7 in specification order. Preserve existing record slots, path override unchanged, README mutation after projection and no directory read for absent path. No downstream normalization.
- Tests: TC-002–TC-011 as applicable; complete realistic fixture records including alpha, theta, kappa, local, mono and gamma, direct author/readme/dependencyPath examples, custom null and controlled failure boundaries.

Depends: WP2, WP3, WP5, WP6, WP7

### WP9 — Traversal and stage boundary

- [ ] Implement `VisitNode`, `NewExtractor` and `Extract`: insert before recursion, prune truthy duplicate IDs and production/development branches including subtrees, traverse actual dependency own-key order, delete missing-name/version record after descendants, preserve passed accumulating table and shared node identity. Unmet strings produce then delete temporary undefined ID.
- Functions call WP1 and WP8. Tests: TC-001–TC-011 at extraction boundary; cycle, duplicate subtree, missing identity with children, preexisting truthy entry, both production/development gates, two controlled completion orders and full pre-F-007 `/scan` map. Rebuild the three SPEC synthetic locale/abbrev/71-record fixtures; where TC predicates require F-007 ordering or full `init`, defer that integration rather than claiming completion.

Depends: WP1, WP8

### WP10 — Command wiring and executable verification

- [ ] Add `extractRecords` after `resolveGraph` in `target/cmd/license-checker/main.go`, binding actual F-004 classifier/candidates and OS evidence adapters. Pass the selected F-003 value unchanged, `Production`, `Development`, `Unknown`, CSV and root path iff `RelativeLicensePath`; preserve graph fatal versus callback lanes and unchecked extraction failure. Do not invent a renderer, output or probe flag.
- [ ] Command tests call the actual wired stage with the SPEC locale file override worked example, and the controlled `/scan` graph: assert ordered preselection records, options, relative evidence base and categorized failure. Cover TC-001–TC-011 at available boundaries and document deferred downstream checks.
- [ ] Run `cd target && go test ./...` and `go build -o <temporary-path>/license-checker ./cmd/license-checker`; run the built executable with `--help` and assert F-001 stderr, empty stdout and status 0. **Executable worked-example scan is blocked until F-009/F-010 provide the real report and sink**: the locale worked example is instead verified through the wired command stage above; later run the built executable on that fixture and assert its specified report when completion exists. Do not execute source.
- Functions: `extractRecords`, updated `run`/`main`; call WP9 plus existing graph, custom format and classifier wiring.

Depends: WP9

## Validation and Gates

- [ ] Cover every FR and TC predicate with stated preconditions; distinguish historical assertions from controlled synthetic checks. Cover all text, evidence, traversal and collision branches, and both resolver completion orders.
- [ ] When F-007 exists, verify separately sorted records, gamma/mono normalization and 71-record first-key predicate; when F-009/F-010 exist, verify normal executable scans and controlled errors with streams/status.
- [ ] Carry malformed-root full-output gap and unavailable historical data forward without guessing; do not turn profile-specific native wording into a universal gate.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` absent; no plan hooks. Predecessor setup check found no applicable setup or agent-context update scripts; `scripts/record-reference.py` is not one.
- [x] Post-design gate: SPEC and architecture define the internal data and interfaces; no separate design artifacts needed. Deferred integration and evidence gaps remain explicitly recorded.
