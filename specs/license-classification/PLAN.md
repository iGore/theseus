# Implementation Plan: License classification and filename candidates (F-004)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)

## Summary

Implement the two independent, side-effect-free F-004 helpers and the shared pinned SPDX engine in Go. Strict parsing precedes the ordered text heuristics; filename selection preserves bucket and input order. The architecture also assigns SPDX correction here for F-005 and F-007 consumers. Do not execute or install the source application.

## Progress Checklist

- [x] Planning scope confirmed against `SPEC.md` and architecture.
- [x] Technical context and work-package dependencies documented.
- [x] Source assertions and worked-example verification mapped.
- [ ] Implement and verify the packages below test-first.

## Decision Log

- [x] Use `internal/jsvalue` for JS value/truthiness boundaries, `internal/spdx` for the shared engine, and `internal/license` for classification and candidates.
- [x] Port the complete indexed dependency implementations/data designated `reimplement`, not a reduced example list or a live registry. Only Builder accesses indexed dependency code/data through CodeGraphContext.
- [x] SPDX correction belongs here by architecture even though classification itself uses strict parsing only; use F-007's correction vectors and ANALYSIS tables.
- [x] The production normal-scan path invokes `newLicenseStages` once per scan, after initialization and before the resolver slot; help/version and preflight exits do not construct it. Until consumers exist, exercise that same binding in command-package tests and run the binary for an available early exit; do not introduce a probe flag or pretend a normal scan exists.

## Open Questions

- [x] No F-004 specification clarification is open.

## Technical Context

**Language/Version**: Go 1.27; module `theseus/license-checker`.  
**Primary Dependencies**: standard library only; reimplement indexed SPDX parser 3.0.1, correction 3.2.0, ID tables 3.0.24 and exceptions 2.5.0.  
**Storage**: pinned tables compiled into target; no runtime network or evidence-file access.  
**Testing**: `testing`, table tests, command-package tests and `os/exec`; no source execution or source-generated goldens.  
**Target Platform**: Darwin arm64, local Unix filesystem.  
**Project Type**: internal Go libraries and CLI composition stage.  
**Performance Goals**: no numeric target specified.  
**Constraints**: preserve JS path, regex, value and parser semantics; TypeError as categorized error, not panic; no streams or exit from helpers.  
**Scale/Scope**: all 708 current IDs, 26 deprecated IDs and 66 exceptions, all classifier rules and six filename buckets.

## Project Structure

```text
specs/license-classification/
├── SPEC.md
├── PLAN.md
└── TASKS.md              # later Task Decomposer output
target/
├── cmd/license-checker/main.go
├── internal/jsvalue/     # existing F-002 compatibility values
├── internal/spdx/        # pinned data, scanner, parser, correction
└── internal/license/     # classifier and candidate selector
```

**Structure Decision**: Use the architecture's existing composition root and internal boundaries. Function names below are implementation targets; preserve existing earlier-stage interfaces rather than duplicating them.

## Work Packages

Each package includes tests before implementation. Dependencies refer to work packages in this plan; existing F-001–F-003 scaffold and `jsvalue` are assumed available. Source cases are mapped wherever applicable; additional tests cover contract behavior not represented by numbered source cases.

- [ ] **WP1 — Pinned SPDX data and lookup.** Implement `PinnedTables`, `New(pinnedTables) *Engine`, `IsLicenseID`, `IsException` and registry enumeration in `internal/spdx`; preserve current/deprecated/exception separation and case. This use case owns the single shared engine constructor. Import complete indexed snapshots, verify counts, membership, absence, and no overlap. Functions depend on no F-004 function. Source tests: TC-035–TC-036 (data prerequisites); test IDs including deprecated and exceptions, and reject `mit`, `BSD`, `UNKNOWN`.
  Depends: none

- [ ] **WP2 — SPDX token scanning.** Implement `Scan` and cursor/literal/regex token readers using WP1 lookups; port exact ordered tokens and unanchored regex cursor quirks, space-before-plus and malformed-input error categories. Tests: scanner cases supporting TC-035–TC-036, plus refs, whitespace, invalid tokens and error offsets from ANALYSIS §SPDX transformations.
  Depends: WP1

- [ ] **WP3 — SPDX expression parsing.** Implement `Parse`, atom/reference parsing and right-associative AND/OR parsing over `Scan`; preserve WITH, plus, precedence, AST and error/TypeError categories, including empty and dangling input. Tests: TC-035–TC-036; strict accept/reject, exception placement, grouping and AST assertions per ANALYSIS. Do not correct input here.
  Depends: WP2

- [ ] **WP4 — Correction transformations.** Implement correction's ordered `Transform`, `Transpose`, registry-derived `Fallback` and `Upgrade` primitives; use complete ordered tables in ANALYSIS §Complete spdx-correct ordered tables and indexed dependency, including ordering and `upgrade:false`. Test individual transform order, last-resort generation, upgrades and F-007 correction vectors. Source cases: TC-035–TC-036 provide registry/validity fixtures but do not exercise correction directly.
  Depends: WP1

- [ ] **WP5 — Correction orchestration.** Implement `Correct` using `Parse` and WP4 primitives: invalid input error, valid pass-through, terminal-plus removal, transforms, transpositions, fallbacks and null in specified order. Test F-007 vectors including `mit`, `Apache License, Version 2.0`, `UNLICENSED`, `Public Domain`, invalid empty input and upgrades. Source cases: TC-035–TC-036 shared strict parse fixtures.
  Depends: WP3, WP4

- [ ] **WP6 — Filename primitives.** Implement `CandidateStem` and `CandidateBucket` with Node Unix basename/extname and JS uppercase/word semantics, including dotfiles, final extension only, paths and original spelling. Tests: TC-003, TC-006–TC-009 plus punctuation, directories-as-names and extension edge cases. No filesystem reads.
  Depends: none

- [ ] **WP7 — Candidate selection.** Implement `NewCandidates` and `Select` with six ordered buckets and first input per bucket. Tests: TC-001–TC-009 and SPEC's full candidate fixture, empty list and directory candidate; verify no file-type checks.
  Depends: WP6

- [ ] **WP8 — Text matching primitives.** Implement `RemoveFirstLF`, JS-compatible `MatchTextRule`, `FormatVersion` and URL/SEE LICENSE capture helpers. Reproduce regex case, word boundaries, whitespace, captures and rule order from SPEC including CC0; do not assume Go regexp is equivalent. Tests: TC-012–TC-033, including weaker `≠` assertions as written; add first-LF, collisions, URL precedence and version whitespace examples.
  Depends: none

- [ ] **WP9 — Classifier.** Implement `NewClassifier` and `Classify`: call strict `Parse` first, swallow parser errors, return original on success; preserve JS falsy/undefined behavior, apply only the first LF replacement for truthy strings, then ordered WP8 rules and null fallback. Return categorized TypeError for truthy values without callable replace; never stringify. Tests: TC-010–TC-036, all 17 branches, valid expression passthrough, `42`, `MI\nT`, `MI\n\nT`, collisions and all realistic classification examples. No report, I/O or exit.
  Depends: WP3, WP8

- [ ] **WP10 — Composition and executable verification.** In production `target/cmd/license-checker/main.go`, implement `newLicenseStages()` to call `spdx.New(pinnedTables)` exactly once, then `license.NewClassifier(engine)` and `license.NewCandidates()`, returning concrete `licenseStages{Engine, Classifier, Candidates}`. On the normal scan branch, after initialization and before the resolver slot, `run` must actually call `newLicenseStages()` and store it as `invocation.License`; do not construct it on help/version or preflight exits. This is live executable wiring, not a test-only binding. F-005 must pass that same invocation's `Engine` to the resolver for parse/correct without constructing another engine; F-006 must pass that invocation's `Classifier` and `Candidates` to `records.NewExtractor`, which invokes them when evidence exists. No classification without evidence, speculative downstream scan, fake sink, or probe flags.

  Command-package tests exercise the same `newLicenseStages` binding used by `run` on SPEC examples: `MIT OR ISC`, `The ISC License MIT`, `["COPYING","LICENSE"]` → `["LICENSE","COPYING"]`, and the six-bucket fixture. Verify normal-branch construction and early-exit nonconstruction, and as F-005/F-006 land verify they consume the same bound objects, including `/scan` local's `LICENSE` → `MIT*`. Build `go build -o <temporary-path>/license-checker ./cmd/license-checker` from `target/`; run the built executable with `--help`, asserting the existing F-001 contract and exit status, then run `go test ./...`. Since F-004 exposes no CLI option and F-006/F-010 are not yet present, worked examples are verified through the actual wired stage in command-package tests, not invented executable arguments; ordinary executable scan verification awaits the real consumers. Source cases: TC-001–TC-036 through their stage tests.
  Depends: WP5, WP7, WP9

## Validation and Gates

- [ ] Run targeted package tests, then `go test ./...` and the built executable early-exit check in WP10.
- [ ] Confirm every source TC and SPEC worked example is represented; preserve weaker historical assertions and add independent fidelity assertions rather than silently strengthening them.
- [ ] Confirm pinned data counts and parser/correction vectors; no live data, source execution, golden comparison, report output, or filesystem evidence access in F-004.
- [x] Constitution `/memory/constitution.md` absent; `.specify/extensions.yml` absent. No repository setup or agent-context update scripts found.
