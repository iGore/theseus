# Implementation Plan: Identify license evidence

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: F-003; prior plans: [F-001](../cli-invocation/PLAN.md), [F-002](../custom-format/PLAN.md).

## Summary

Classify a single supplied normalized package's manifest, README and ordered file evidence, preserving JS value semantics, candidate indices, optional fields and fatal errors. Implement the pinned SPDX parser and its data for reuse by F-005. F-004 supplies actual packages and inclusion decisions; F-005 owns final sentinels, F-007 reports.

## Progress Checklist

- [x] Scope confirmed against all stories, FR-001–010 and architecture.
- [x] Technical context, prior plans, work packages, dependencies and verification documented.
- [ ] Decompose into test-first function tasks and implement.

## Decision Log

- [x] Reuse F-001 `jsvalue.Value`, ordered `Object`, `Truthy`, `cli.Options`, `localfs.OS` and command `run`; extend the F-002 layout handoff rather than replacing it.
- [x] `evidence.Collector` receives the normalized package, existing ordered fields, root, CSV, custom-format truthiness and injected include predicate; it returns explicit fatal errors. F-004 later supplies its bound `Collect`.
- [x] Reimplement the complete pinned SPDX scanner/parser and datasets in `internal/spdx`, retaining attribution and indexed dependency fidelity, including AST and error behavior needed by F-005. Builder accesses architecture-designated dependency files only through CodeGraphContext; no source execution.
- [x] Preserve unsorted directory order using `File.ReadDir`, original candidate index, JS array/string `indexOf`, and selected POSIX/V8 diagnostic baselines. Do not repair parser quirks or synthesize output.

## Open Questions

- [x] No planning blocker. EISDIR historical wording is uncertain; the explicit SPEC wording is the required baseline.
- [ ] TC-037 and TC-042 historical package bytes were not recovered: use the SPEC's explicitly synthetic assertion-preserving fixtures, not a claim of historical reproduction. Full `init` assertions TC-037–042 require F-004's real traversal; full CLI failure streams require downstream integration.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: standard library and F-001/F-002 shared packages; locally reimplemented `spdx-expression-parse` 3.0.1, `spdx-license-ids` 3.0.24 and `spdx-exceptions` 2.5.0.  
**Storage**: local package directories, READMEs and evidence files; no persistent output.  
**Testing**: test-first `testing`, injected filesystem/order/errors and temporary fixtures, `run` boundary tests and target-only `os/exec`; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`.  
**Target Platform**: Darwin arm64, specified POSIX and modern V8 compatibility baselines.  
**Project Type**: native Go CLI module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: no source execution, installation, generated goldens, Node process or fabricated scan/report; preserve order and errors.  
**Scale/Scope**: one already-resolved package per collection; no traversal or report rendering.

## Project Structure

```text
specs/license-evidence/
├── SPEC.md
├── PLAN.md
└── TASKS.md                       # later Task Decomposer output
target/
├── cmd/license-checker/main.go    # extend F-001/F-002 composition
└── internal/
    ├── cli/                       # existing normalized options
    ├── layout/                    # existing loader
    ├── jsvalue/                   # existing ordered values; extend if required
    ├── localfs/                   # extend filesystem primitives
    ├── spdx/                      # pinned parser and data, reused by F-005
    └── evidence/                  # classifier, selection and collector
```

**Structure Decision**: Follow architecture package ownership and earlier plans. Named functions below are implementation seams, not new public CLI features. Custom inclusion is injected; do not implement F-004 projection here.

## Work Packages

Each package is test-first; source test IDs refer to this SPEC. Dependencies outside this slice are F-001/F-002 interfaces described above.

### WP01 — Pinned SPDX data and membership

- [ ] Implement `spdx.IsLicenseID` and `spdx.IsException` over the complete pinned active/deprecated identifier and active exception datasets, retaining attribution and ordering as needed. Verify snapshot integrity and negative deprecated-exception behavior against architecture and F-005 pinned-data specification.
- Functions depended on: standard library, indexed dependency data. Source tests: TC-035–036 membership foundation; FR-001 parser contract.
Depends: none

### WP02 — Candidate lanes

- [ ] Implement `evidence.LicenseFiles` and basename/extension lane matching: first encounter per lane in fixed lane order, independent of file kind and case.
- Functions depended on: standard path and string primitives. Source tests: TC-001–009 exactly; FR-003.
Depends: none

### WP03 — Text and copyright leaves

- [ ] Implement `evidence.TransformLicenseText` and `evidence.ExtractCopyright` with exact trimming, CSV choice, newline normalization, paragraph filtering and first-paragraph duplicate rule.
- Functions depended on: standard string primitives. Source tests: TC-042 text-extraction contribution; FR-006 and Story 3, including d and repeated paragraphs.
Depends: none

### WP04 — Filesystem and JS compatibility leaves

- [ ] Extend `localfs.OS` with ordered directory enumeration, existence, `Lstat` and required reads, preserving operation/path/errno; add narrowly needed `jsvalue.IndexOf` and typed compatibility diagnostic helpers. Preserve null, undefined, object, array, truthiness and overwrite slots.
- Functions depended on: F-001 `jsvalue`/`localfs`, F-002 `ReadFile`, standard OS primitives. Source tests: TC-040–042 filesystem foundation; FR-009/010 failure and read-skip cases.
Depends: none

### WP05 — SPDX scanner

- [ ] Implement `spdx.Scan` and token recognition for the full pinned grammar, literal-space behavior, precedence of token attempts, references, identifiers and exceptions, including scanner errors and offsets.
- Functions depended on: WP01 membership. Source tests: TC-035–036; FR-001 and F-005 parser edge inputs `ORISC`, `!MIT`.
Depends: WP01

### WP06 — SPDX parser

- [ ] Implement `spdx.Parse`, atom and expression parsing with right-associative AND/OR precedence, plus/WITH constraints, AST and exact observable parser errors including trailing syntax and specified quirks.
- Functions depended on: WP05 `Scan`. Source tests: TC-035–036 exact pass-through via classifier; FR-001, parentheses, reference and rejected syntax, F-005 `(  )` error.
Depends: WP05

### WP07 — License classifier

- [ ] Implement `evidence.Classify`: catch only SPDX probe errors, preserve successful original input, remove only first LF after failed probe and apply all ordered predicates and exact null/Undefined/error outcomes.
- Functions depended on: WP06 `spdx.Parse`, F-001 JS values and WP04 compatibility diagnostics. Source tests: TC-010–036; FR-001/009, ISC/MIT collision, `MIT OR`, `MIT\\n`, numeric type failure and every predicate.
Depends: WP04, WP06

### WP08 — Manifest and README classification

- [ ] Implement `evidence.SelectManifestLicense` and `evidence.ReloadREADME`: source truthiness, array mapping and single-element collapse, object/type/name precedence, exact README fallback gate and error propagation; classify README only when no truthy manifest data.
- Functions depended on: WP07 `Classify`, WP04 filesystem/JS operations. Source tests: TC-037–039 classifier contribution; FR-002/009/010, twelve direct normalized inputs, null array member and non-string README.
Depends: WP04, WP07

### WP09 — License candidate processing

- [ ] Implement `evidence.ShouldReclassify` and `evidence.ProcessCandidates`: lstat in lane order, skip nonregular files, conditional read/reclassification, original index-zero eligibility, optional primary path and included text/copyright with falsy-cache rereads.
- Functions depended on: WP02 `LicenseFiles`, WP03 transforms, WP04 filesystem/`IndexOf`, WP07 `Classify`. Source tests: TC-037, TC-040–042 evidence contribution; FR-004/006/007/009, fixtures d/e/g, array `UNKNOWN`, empty file and symlink cases.
Depends: WP02, WP03, WP04, WP07

### WP10 — Notice processing

- [ ] Implement `evidence.IsNotice` and `evidence.ProcessNotices`: exact basename/extension operation order, lstat without read, last regular match wins irrespective of include flag and absolute/relative path choice.
- Functions depended on: WP04 filesystem and JS object updates. Source tests: none directly; FR-005/007/009 multi-NOTICE fixture, reversed order, `.bak`, directory, symlink and disappearing entry.
Depends: WP04

### WP11 — Single-package collector

- [ ] Implement `evidence.Collector.Collect`: apply README reload and manifest classification in SPEC order, enumerate only for truthy existing package path, process selected candidates then notices, preserve existing field slots/defaults and propagate acquisition/type errors without logging. Respect supplied custom truthiness, CSV and inclusion function.
- Functions depended on: WP08 manifest/README, WP09 candidates, WP10 notices. Source tests: TC-037–042 direct evidence contribution, including synthetic locale/abbrev; FR-002–010 and all twelve independently supplied normalized fixture rows.
Depends: WP08, WP09, WP10

### WP12 — Executable composition and verification

- [ ] Extend `target/cmd/license-checker/main.go` with `newEvidenceCollector` and bind real `Collect` in `run`'s normal-scan branch; carry it in the typed boundary result alongside F-001 options and F-002 layout. Command tests call that bound method with SPEC normalized inputs; no production dummy manifest, scan, report or new flag.
- [ ] Build and run the executable with a temporary custom layout and `--relativeLicensePath` as in the direct evidence example; assert successful handoff produces no fabricated report. Through the same `run` boundary exercise fixture d and assert `Apache*`, relative LICENSE/NOTICE, exact text and copyright. Also run the F-001 worked `-vh --failOn MIT --onlyAllow ISC` executable example with exact stderr, empty stdout and status 0.
- Functions depended on: WP11 `Collect`, F-001 `cli.Parse`/`Dispatch` and F-002 `Loader.Apply`. Source tests: TC-037–042 at evidence boundary; historical `init`/CLI assertions remain for F-004 and final integration.
Depends: WP11

## Validation and Gates

- [ ] Cover all stories, FR-001–010, TC-001–042 at their actual seams; retain exact historical assertions and mark synthetic replacements honestly. Test all twelve rows, both path modes, skipped first candidate, CSV/non-CSV, notice overwrite and all classifier rules.
- [ ] Inject deterministic EACCES, ENOENT and EISDIR and check exact typed diagnostics and no suppressed errors beyond the SPDX probe; additionally exercise real filesystem permissions using an unprivileged process where feasible and document if unavailable. Final command streams/status are verified after F-004 wiring.
- [ ] Verify pinned SPDX snapshot and full parser behavior against architecture and F-005's data contract, not just classifier examples. Do not execute or install source or capture source goldens.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`, then WP12 built-executable examples. Re-run TC-037–042 through F-004 traversal and complete failure streams at downstream integration.
- [x] Workflow rechecked: no `.specify/extensions.yml`, `/memory/constitution.md` or repository setup/agent-context update scripts identified; no plan hooks. No additional design artifact is needed: SPEC and architecture define data and interfaces. No `TASKS.md` or target code created.
