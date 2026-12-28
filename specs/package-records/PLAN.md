# Implementation Plan: Resolve installed packages and assemble records

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: F-004; prior plans: [F-001](../cli-invocation/PLAN.md), [F-002](../custom-format/PLAN.md), [F-003](../license-evidence/PLAN.md).

## Summary

Resolve the local installed npm graph with the specified identity, asynchronous completion, normalization and error semantics, then flatten it into ordered intermediate package records with F-003 evidence. Preserve independently controlled resolver diagnostics. F-005 owns selection and final sentinel changes; F-007 owns reports and sinks.

## Progress Checklist

- [x] Scope checked against both stories, FR-001–012 and the architecture.
- [x] Prior plans and concrete technical context reviewed.
- [x] Bottom-up work packages, dependencies, source assertions and validation recorded.
- [ ] Decompose into test-first function tasks; implement and validate.

## Decision Log

- [x] Reuse F-001 `cli.Options`, `jsvalue`, `console`, `termstyle`, `localfs` and `run`; F-002 `layout.Loader.Apply` and ordered JSON; F-003 `evidence.Collector.Collect` and `spdx.Parse`. Extend rather than duplicate their interfaces.
- [x] Follow architecture's dependency decisions and port all reachable designated library paths through CodeGraphContext, retaining attribution. No source installation, execution or source-generated goldens.
- [x] Use a scan-local event coordinator for filesystem completions, realpath cache and graph mutation; allow injectable completion schedules, retain completion order and join/cancel jobs before returning. Do not sort results to choose winners.
- [x] `records.Set` uses JS property ordering and graph edges retain pointer identity. Fatal compatibility diagnostics are explicit errors, not Go panics; Error-as-layout remains data.
- [x] Native/V8 error wording and EACCES enumerable properties are selected SPEC baselines, not confirmed platform-independent facts. Diagnostic trace risk is addressed without inventing a universal async trace.
- [x] F-004 owns the complete shared `spdx.Correct`; F-003 supplies its parser and pinned IDs, and F-005 consumes the same corrector. Manifest validation can suggest a correction but never substitutes it for the raw license.

## Open Questions

- [x] No unresolved planning blocker; use the explicit SPEC assumptions and normative dependency contracts.
- [ ] Historical fixture bytes for TC-002–005 and TC-010–015 are incomplete; use documented assertion-preserving synthetic replacements, not claims of historical recovery. TC-009's final callback error requires F-005; complete report behavior requires F-007.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: standard library and prior Go packages; architecture-designated local reimplementations of spdx-correct 3.2.0, validate-npm-package-license, read-installed, semver, manifest normalization and extras, debug/debuglog, scoped discovery and asynchronous scheduling.  
**Storage**: local filesystem only; invocation-local graph and records.  
**Testing**: test-first `testing`, temporary fixture adapters, injected scheduler, clock, PID, environment and I/O; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`; target-only `os/exec`.  
**Target Platform**: Darwin arm64, specified POSIX and modern V8 compatibility baselines.  
**Project Type**: native Go CLI, module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: no npm, registry, lockfile resolution, Node runtime, source execution or fabricated report; preserve callback timing, identity, stream and field ordering.  
**Scale/Scope**: one local installed graph and unsorted intermediate record set; no selection, policy or serialization.

## Project Structure

```text
specs/package-records/
├── SPEC.md
├── PLAN.md
└── TASKS.md                       # later Task Decomposer output
target/
├── cmd/license-checker/main.go    # extend existing run
└── internal/
    ├── cli/                       # F-001 normalized options
    ├── jsvalue/                   # ordered values and Error-as-data
    ├── console/                   # formatting primitives
    ├── localfs/                   # POSIX operations and retries
    ├── layout/                    # F-002 loader
    ├── evidence/                  # F-003 collector
    ├── spdx/                      # F-003 parser and IDs; F-004 complete corrector
    ├── npmsemver/                 # npm version and range compatibility
    ├── npmmanifest/               # reader, extras and ordered fixers
    ├── diag/                      # independent application and resolver logging
    ├── installed/                 # graph resolver and scoped discovery
    └── records/                   # ordered projection and flatten
```

**Structure Decision**: Follow architecture boundaries and prior plans. Function names below are implementation seams, not additional user-facing APIs. Builder implements architecture-designated dependency paths in full, not only the listed examples.

## Work Packages

Each package is test-first. `TC-...` identifiers refer to this SPEC. “None directly” means the source assertions reach a higher boundary; cited FR examples supply unit acceptance.

### WP01 — Semver version leaves

- [ ] Implement `npmsemver.ParseVersion`, `Clean` and `Compare` for the reached semver 5.7.3 loose/strict version grammar, prerelease and precedence rules.
- Functions depended on: standard string and numeric primitives. Source tests: none directly; FR-008 valid `v1.0.0` and invalid `not-a-version`.
Depends: none

### WP02 — Range grammar

- [ ] Implement `npmsemver.ParseRange` and comparator expansion for the full reached npm range syntax, including wildcards, partial versions, hyphen, tilde and caret rules.
- Functions depended on: WP01 version parsing. Source tests: none directly; FR-008 ranges `1.x`, `2.x`, and non-range `latest`.
Depends: WP01

### WP03 — Range validity and satisfaction

- [ ] Implement `npmsemver.ValidRange` and `Satisfies`, including loose options, prerelease rules and distinction between invalid ranges and unsatisfied valid ranges.
- Functions depended on: WP01 `Compare`, WP02 `ParseRange`. Source tests: none directly; FR-008/011 physical and inherited mismatches.
Depends: WP01, WP02

### WP04 — Diagnostic namespace leaves

- [ ] Implement `diag.NamespaceEnabled`, debug environment/inspection option parsing and `diag.Elapsed` for debug 3.2.7 wildcard, exclusion and ms-format rules; snapshot NODE_DEBUG separately.
- Functions depended on: F-001 environment snapshot and standard regex/time primitives. Source tests: none directly; FR-012 enabled/disabled, excludes and colored elapsed examples.
Depends: none

### WP05 — Diagnostic writers

- [ ] Implement `diag.Loggers`, `Scanning`, `Mismatch`, resolver and RDS logging, with app stdout, app-error stderr, PID, clock, color, multiline formatting and supported Node formatting/circular inspection. Preserve structured event arguments for all event sites.
- Functions depended on: WP04 namespace and elapsed helpers, F-001 `console.Format` and stream state. Source tests: none directly; FR-012 exact paired app/RDS/realpath examples and event-site contract.
Depends: WP04

### WP06 — Manifest lexical and filesystem leaves

- [ ] Implement `npmmanifest.ParseDocument`, `ParseEmbedded` and enhanced parse-error adaptation; extend `localfs.OS` with needed `Stat`, `Lstat`, realpath, directory and graceful-fs retry primitives. Parse BOM and embedded `/**package` fallback; preserve file and error codes.
- Functions depended on: F-002 `jsvalue.ParseJSON`, F-003 filesystem primitives. Source tests: none directly; FR-011 zero-byte root/child and invalid-version error boundaries.
Depends: none

### WP07 — Manifest discovery and extras

- [ ] Implement `npmmanifest.MatchGlob`, `SelectREADME` and `ReadExtras`, including reached glob/minimatch, AUTHORS, scripts, gyp, directories, bin, bundle alias and gitHead paths with their enumeration rules.
- Functions depended on: WP06 filesystem and parse leaves. Source tests: TC-003, TC-015 indirectly; FR-008 README precedence, extras and description inputs.
Depends: WP06

### WP08 — Hosted metadata and local resolution

- [ ] Implement `npmmanifest.ParseHosted`, `HostedURLs` and `ResolveLocal` for architecture-assigned hosted-git-info and reached resolve paths; include repository, bugs, homepage and dependency templates and indexed core data.
- Functions depended on: WP06 filesystem leaves. Source tests: none directly; FR-004/008 hosted `org/desk` and non-hosted URLs.
Depends: WP06

### WP08a — Correction data and transformations

- [ ] Implement `spdx.CorrectionTables`, `CorrectionFallbacks` and `CorrectionTransforms`, porting every ordered transposition, substring fallback, standalone transform and exact upgrade from `ANALYSIS.md` § Appendix: Correction data and `spdx-correct/index.js`. Generate fallback groups from F-003's pinned **active** IDs only, excluding APL; preserve specified ordering and attribution.
- [ ] Test pinned ID snapshot integrity and all 93 generated fallback pairs; table-test every transform and transposition, ordering, exact upgrades and active-versus-deprecated membership. Source tests: none directly; F-004 FR-008 validator foundation and F-005 FR-004/009 correction contract.
- Functions depended on: F-003 `spdx.IsLicenseID` and pinned data, standard string and sorting primitives.
Depends: none

### WP08b — Complete shared corrector

- [ ] Implement `spdx.Correct`: validate nonblank input, trim, try valid original and trailing-plus removal, standalone transforms, ordered transpositions and their transforms, ordered fallback and transposed fallback, then null, including exact GPL-family upgrades. Preserve the specified invalid-input error.
- [ ] Test `Apache` → `Apache-2.0`, `Public Domain` → null, `GPL-2.0` → `GPL-2.0-only`, `GPL-2.0+` and parenthesized variants per F-005 correction vectors, `UNLICENSED` → `Unlicense`, invalid input, and all correction data paths without depending on F-005 selection.
- Functions depended on: WP08a correction tables/transforms, F-003 `spdx.Parse` and active IDs. Source tests: none directly; F-004 FR-008 and F-005 FR-004 shared corrector vectors.
Depends: WP08a

### WP08c — npm license validator

- [ ] Implement `npmmanifest.ValidateLicense` by porting the complete reached `validate-npm-package-license` wrapper: parser result and `validForNewPackages`, unlicensed spellings, file-reference and nonblank failed-parse branches, correction suggestion and invalid inputs. A suggestion does not make the original valid.
- [ ] Test `Apache` → suggestion `Apache-2.0` while original remains invalid for new packages; test valid SPDX, deprecated identifiers, both unlicensed spellings, file references, blank and invalid input, and a failed correction. Source tests: TC-002–007 indirectly; F-004 FR-008 and F-003 FR-002 raw-license behavior.
- Functions depended on: WP08b `spdx.Correct` and F-003 `spdx.Parse`.
Depends: WP08b

### WP09 — Manifest scalar fixers

- [ ] Implement `npmmanifest.FixNameVersion`, `FixDescription`, `FixPeople` and `FixLicense`: validation, loose version clean, README description, author aliases and validator invocation for nonblank strings. Check `validForNewPackages`; preserve raw license and do not turn warnings or suggestions into rejection.
- [ ] Test the fixer with raw `Apache`: validator suggests `Apache-2.0`, manifest retains `Apache` and is not rejected; also test valid, blank and file-reference licenses and invalid version/author examples.
- Functions depended on: WP01 `Clean`, WP07 README/extras and WP08c `ValidateLicense`. Source tests: TC-002–007, TC-015 indirectly; FR-004/008.
Depends: WP01, WP07, WP08c

### WP10 — Manifest structural fixers

- [ ] Implement `npmmanifest.FixRepository`, `FixDependencies` and `FixPackageFields` for hosted URLs, optional overlay, dependency arrays/strings, bundles, scripts, files, bin, man, bugs, keywords, readme, homepage, modules and typos; port reached bin normalization and other architecture-designated helpers.
- Functions depended on: WP08 hosted/local lookup, WP07 extras, WP03 npm range behavior where needed. Source tests: TC-003, TC-010–012 indirectly; FR-004/008 dependency normalization and custom-visible metadata.
Depends: WP03, WP07, WP08

### WP11 — Ordered manifest reader

- [ ] Implement `npmmanifest.Normalize` and `Reader.Read` in SPEC fixer order through `_id`, using extras and fallback handling. Return typed errors to resolver, not silently empty manifests; preserve JS ordered fields and truthy manifest path.
- Functions depended on: WP06 document parser, WP07 extras, WP09 scalar fixers, WP10 structural fixers. Source tests: TC-002–007, TC-010–015 indirectly; FR-008/011 synthetic-root and malformed-child inputs.
Depends: WP06, WP07, WP09, WP10

### WP12 — Graph identity and scheduling

- [ ] Implement `installed.Node`, typed `Edge`, `CloneOptions`, `Coordinator` and `CompleteOnce`: realpath identity, link/parent state, cloned depth/dev inputs, completion-order accumulation, callback-once and scan lifetime cleanup. Port reached slide, dezalgo/asap and shallow-copy behavior.
- Functions depended on: F-001/F-002 ordered JS values and standard synchronization primitives. Source tests: none directly; FR-008 duplicate alias and p/q schedules, depth default/clamp.
Depends: none

### WP13 — Scoped discovery

- [ ] Implement `installed.ReadScoped` and `ExpandScope`: sorted scope expansion, dot filtering, empty/missing directories and error-discard behavior, deferred callback ordering and RDS event sites.
- Functions depended on: WP06 filesystem, WP05 RDS writer, WP12 completion coordination. Source tests: none directly; FR-011 `@bad` and FR-012 exact empty-directory RDS pair.
Depends: WP05, WP06, WP12

### WP14 — Physical graph loading

- [ ] Implement `installed.LoadNode` and `LoadChildren`: realpath cache, symlinks, synthetic root, path/depth state, manifest/error swallowing, child jobs and initial mismatch handling; honor depth `>` and no-loop corner case.
- Functions depended on: WP11 `Reader.Read`, WP12 coordinator, WP13 scoped discovery, WP03 semver and WP05 resolver diagnostics. Source tests: TC-002–008, TC-012 indirectly; FR-008/011 absent/invalid roots and children, depth zero, physical mismatch and alias races.
Depends: WP03, WP05, WP11, WP12, WP13

### WP15 — Graph reconciliation

- [ ] Implement `installed.ResolveDependency` and `ResolvePeers`: self/upward search, realName, symlink parent barrier, unresolved optional deletion, nonoptional strings, peer lookup and invalid flags; emit inherited mismatch log only at its specified site.
- Functions depended on: WP14 loaded nodes, WP03 ranges, WP05 mismatch and resolver diagnostics. Source tests: TC-002–008 indirectly; FR-008/011 graph rows for optional, peer, self and inherited b mismatch.
Depends: WP03, WP05, WP14

### WP16 — Reachability and resolver boundary

- [ ] Implement `installed.MarkRequired` and `Resolver.Resolve`: identity-seen cycle guards, root/link dev and peer reachability, extraneous marking, remaining event sites and callback error/graph pair. Keep physical and reconciliation ordering intact.
- Functions depended on: WP14 loading and WP15 reconciliation. Source tests: TC-002–009 indirectly; FR-001/008/011 scopes, cycles, synthetic missing root, link dev, `C:\\` POSIX assumption.
Depends: WP14, WP15

### WP17 — Projection primitives

- [ ] Implement `records.Include`, `NormalizeRepository` and `ProjectMetadata`: undefined versus null schema behavior, first-only URL rewrites, private, url/author overwrite positions and ordered fields.
- Functions depended on: F-001 `jsvalue` operations, WP11 normalized fields. Source tests: TC-010–011 indirectly; FR-003/004 null, false and metadata collision examples.
Depends: WP11

### WP18 — Custom fields and evidence

- [ ] Implement `records.ProjectCustom` and `ProjectEvidence`: unknown dependencyPath, schema `Object.keys` order, truthy-string/falsy defaults, native path overwrite and F-003 collector invocation with inclusion callback, CSV and relative base.
- Functions depended on: WP17 `Include`, F-002 Error-as-data values, F-003 `Collector.Collect`. Source tests: TC-003–007, TC-010–015; FR-005/006/010 and EACCES schema example.
Depends: WP17

### WP19 — Flatten graph

- [ ] Implement `records.Set`, `Assembler.Flatten` and `Assembler.Assemble`: early duplicate/scope subtree pruning, ordered insertion, recursive dependency enumeration, late deletion of nameless/versionless entries and explicit undefined-graph diagnostics. Retain intermediate license sentinels.
- Functions depended on: WP16 graph, WP17 metadata projection, WP18 custom/evidence projection. Source tests: TC-002–008, TC-010–015; FR-001/002/006/009 and all twelve full records, collision winners, missing parent and both scope flags.
Depends: WP16, WP17, WP18

### WP20 — Executable composition and verification

- [ ] Extend `target/cmd/license-checker/main.go` `run`: construct loggers and call `Scanning` after dispatch but before F-002 `Apply`; construct F-003 collector, reader with the F-003 parser and F-004 corrector-backed validator, resolver and assembler; pass `Depth: Direct`, `Dev: !Production && !Development`, logger, scope, layout, unknown, relative-path and CSV options. Return the actual typed records and resolver error at the milestone handoff, propagate fatal errors through the command boundary; no fabricated report or future stage.
- [ ] Build and run the executable against the SPEC zero-installed-child worked fixture with empty `node_modules`, `NODE_DEBUG=rds`, DEBUG absent: assert exact two PID-qualified RDS stderr lines, empty stdout and status 0. Repeat without NODE_DEBUG and assert no diagnostics. Through the same `run` handoff assert the exact one-record map; also run existing-file start and null-schema fatal examples and retain F-001 early exits.
- Functions depended on: WP05 `Scanning`, WP11 reader, WP16 `Resolve`, WP19 `Assemble`, F-001 `Parse`/`Dispatch`, F-002 `Apply`, F-003 `Collect`. Source tests: TC-001–008 and TC-010–015 at actual available seams; TC-009 callback outcome awaits F-005 and complete output awaits F-007.
Depends: WP05, WP11, WP16, WP19

## Validation and Gates

- [ ] Cover every SPEC story, FR-001–012 and TC-001–015, preserving source assertion strength and recording which require F-005/F-007. Build the realistic fixture from `ANALYSIS.md` § Realistic fixture; assert all twelve complete ordered records, absent-root and zero-child complete maps, scopes and direct-depth.
- [ ] Verify the complete shared correction data and vectors before validator/fixer tests; verify the validator's Apache suggestion separately from unchanged raw manifest license. F-005 reuses this implementation rather than providing or duplicating it.
- [ ] Force both p/q completion orders and both alias winners; test nested/hoisted b, self-edge, optional and peer cases, symlink reachability, malformed/missing manifests, regular-file start, injected undefined graph, EACCES layout and null schema. Assert graph identity and field positions, not only record counts.
- [ ] Test DEBUG and NODE_DEBUG independently, including exact paired app/RDS examples and realpath line; assert all structured resolver event sites and circular formatting with controllable interleaving. No complete universal read-installed trace is asserted.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`, then WP20 built-executable examples. Never run or install the source or capture source golden output.
- [x] Rechecked workflow: no `.specify/extensions.yml`, `/memory/constitution.md` or repository setup/agent-context update scripts identified; no plan hooks. SPEC and architecture already define necessary models and boundaries, so no additional design artifact is needed. No `TASKS.md` or target code created.
