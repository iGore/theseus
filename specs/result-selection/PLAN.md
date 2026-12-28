# Implementation Plan: Sort, normalize and restrict results

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: F-005; dependency [F-004 plan](../package-records/PLAN.md).

## Summary

Turn F-004's flattened records and resolver error into the ordered, normalized, restricted pre-policy pair, or a separate fatal error. Reuse F-003's SPDX parser and pinned corpus and F-004's complete shared corrector; add the specified range data, comparison and satisfaction contracts. Deliver the unchanged pair and conditionally log the pending error only after policy passes; F-006 will insert that policy check, and F-007 owns rendering.

## Progress Checklist

- [x] Scope, prior plan and architecture reviewed.
- [x] Technical context and implementation boundaries recorded.
- [x] Bottom-up work packages, dependencies and validation defined.
- [ ] Decompose into test-first function tasks and implement.

## Decision Log

- [x] Reuse F-004 `records.Set`, `diag.Loggers`, resolver error, `run` and complete `spdx.Correct`; F-001 `jsvalue` and `termstyle`; F-003 `spdx.Parse` and its data. Extend, never duplicate, those boundaries.
- [x] `selection.Selector.Select` returns `selection.Result{Records, Pending}` plus a separate fatal error; `Deliver` logs and invokes the callback only after policy passes. Until F-006 exists, wire no-policy delivery directly.
- [x] Port F-005's architecture-designated comparison, satisfaction and range data with attribution; consume F-004's complete corrector and F-003's parser and data. Do not substitute a current SPDX library or run the source. Explicit compatibility errors replace Go panics.
- [x] Preserve source assertion strength with documented synthetic fixtures when historical installed bytes are not recovered. F-007 remains responsible for report-dependent executable assertions.

## Open Questions

- [x] No unresolved planning blocker. Historical installed dependency bytes are incomplete; use the SPEC's synthetic-equivalent approach without asserting recovered bytes.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: standard library and existing `records`, `jsvalue`, `termstyle`, `diag`, `spdx`; F-004's shared SPDX corrector and F-005 local reimplementations of pinned compare, range and satisfaction.  
**Storage**: filesystem inputs from prior stages; invocation-local ordered records and embedded pinned data.  
**Testing**: test-first `testing`, deterministic injected environment and logger; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`; target-only `os/exec`.  
**Target Platform**: Darwin arm64, POSIX and SPEC's modern-V8 diagnostic baseline.  
**Project Type**: native Go CLI, module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: no source execution, source installation, Node, source-generated goldens or invented reports; preserve ordered fields, JS value semantics, errors and exact applicable diagnostics.  
**Scale/Scope**: one local scan's record set and full pinned SPDX datasets; no policy implementation or report serialization.

## Project Structure

```text
specs/result-selection/
├── SPEC.md
├── PLAN.md
└── TASKS.md                       # later Task Decomposer output
target/
├── cmd/license-checker/main.go    # extend existing run
└── internal/
    ├── selection/                 # ordered selection, result and delivery
    ├── spdx/                      # F-003 parser/data, F-004 corrector; F-005 ranges, compare, satisfaction
    ├── records/                   # F-004 ordered record set
    ├── jsvalue/                   # ordered typed values and JS compatibility
    ├── termstyle/                 # sentinel color capability
    └── diag/                      # F-004 debug error logger
```

**Structure Decision**: Follow architecture and the F-004 plan; names below are implementation seams, not new public CLI surfaces. Implement all reached dependency behavior, not just examples.

## Work Packages

Each package is test-first. `TC-...` refers to this SPEC; where marked indirect, the assertion exercises the eventual higher boundary. None directly means SPEC-derived vectors provide unit acceptance.

### WP01 — Pinned SPDX data verification

- [ ] Implement `spdx.VerifySnapshot` test support and range/data accessors; add the complete ordered range dataset from the ANALYSIS appendix, preserving attribution and nested ranks. Reuse F-003 parser datasets and F-004 correction tables and generated fallback groups. Verify all five counts and FNV-1a checksums before behavior tests, 734/66 memberships, disjointness, range coverage and 93 generated fallback pairs.
- Functions depended on: F-003 pinned data, F-004 correction data; compact JSON and FNV primitives. Source tests: none directly; FR-009 and snapshot vectors.
Depends: none

### WP02 — JS ordering and membership leaves

- [ ] Implement or extend `jsvalue.CompareUTF16` and `jsvalue.IndexOf` for exact UTF-16 lexical ordering and string-substring versus array-element equality, including fatal invalid-receiver behavior. Reuse existing truthiness and ordered objects.
- Functions depended on: F-001 `jsvalue` primitives. Source tests: TC-010, TC-012–013 indirectly; FR-001/002 array and `"Undefined"` examples.
Depends: none

### WP03 — Exclusion tokenization

- [ ] Implement `selection.SplitExclusions` and `selection.ExpandBSD`: reproduce the specified JS regex matching, escaped commas, trimming and null-map fatal diagnostic, without assuming Go regex equivalence.
- Functions depended on: standard string primitives. Source tests: TC-006–008 indirectly; FR-003/008 comma and BSD examples.
Depends: none

### WP04 — SPDX range comparison

- [ ] Implement `spdx.FindRank` and `spdx.Compare` with first match within each family, nested equal ranks, overlapping non-transitive families and simple-identifier validation.
- Functions depended on: WP01 range data and F-003 `spdx.Parse`. Source tests: TC-005–007 indirectly; FR-010 compare and MPL vectors.
Depends: WP01

### Corrector prerequisite — moved to F-004

- [ ] Prior WP05–WP06 implementation work belongs to [F-004 WP08a–WP08b](../package-records/PLAN.md), including full correction tables, transforms, fallback generation and `spdx.Correct` tests. F-005 consumes that single implementation; it must not recreate it. Verify the shared corrector vectors again as part of this slice's validation.

### WP07 — SPDX satisfaction

- [ ] Implement `spdx.SatisfiesNodes` and `spdx.Satisfies`: parse both operands, reproduce recursive AND/OR pairing, exception identity, plus rank and defective pseudo-suffix rules; propagate exact parser failures.
- Functions depended on: WP04 `Compare` and F-003 `spdx.Parse`. Source tests: TC-005–007 indirectly; FR-004/010 full satisfaction vectors including MPL overlaps.
Depends: WP04

### WP08 — Normalization and unknown filter

- [ ] Implement `selection.NormalizeRecord` and `selection.OnlyUnknown`: private before falsy before guessed replacement, configured Chalk sentinel styling, sorted record iteration and string/array membership without moving field positions. Set the pending no-packages error after this filter, replacing the resolver error only when empty.
- Functions depended on: WP02 ordering and indexOf, F-001 `termstyle`, F-004 `records.Set`. Source tests: TC-004, TC-010–013; FR-001/002/006 complete fixture, color and paired empty-boundary examples.
Depends: WP02

### WP09 — Exclusion compilation

- [ ] Implement `selection.CompileExclusions`: expand exact BSD, partition exact correction matches from invalid literals and build the parenthesized expression, including `(  )`.
- Functions depended on: WP03 tokenization/expansion and F-004 `spdx.Correct` (F-004 WP08b). Source tests: TC-005–009 indirectly; FR-003/008 valid/invalid and malformed exclusions.
Depends: WP03

### WP10 — License filtering

- [ ] Implement `selection.FilterLicenses` and its per-element matching helper: ordered iteration, sticky match, invalid literal before correction, last-character removal for any asterisk, UNKNOWN assignment without reinsertion, and continued iteration including malformed elements.
- Functions depended on: WP02 `IndexOf`, WP03 `ExpandBSD`, F-004 `spdx.Correct` (F-004 WP08b), WP07 `Satisfies`, WP09 compiled exclusions. Source tests: TC-005–009; FR-003/008 malformed-license, UNKNOWN order and empty-expression fatal vectors.
Depends: WP02, WP03, WP07, WP09

### WP11 — Package restrictions

- [ ] Implement `selection.RestrictPackages` and `selection.DeletePrivate`: exact untrimmed semicolon membership, whitelist and independently rebuilt blacklist from the filtered input, then private deletion; preserve enumeration and do not produce a final-empty error.
- Functions depended on: F-004 `records.Set` and F-001 JS truthiness/ordered object behavior. Source tests: TC-001–003; FR-005 whitelist/blacklist precedence.
Depends: none

### WP12 — Selection boundary

- [ ] Implement `Selector.Select` and `selection.Result`: compile exclusions before sorting, normalize/filter and establish pending error, then license and package restrictions; return fatal separately with no callback, log or partial result.
- Functions depended on: WP03 tokenization, WP08 normalization, WP09 compilation, WP10 license filtering, WP11 restrictions. Source tests: TC-001–013 at the available selection seam; FR-001–010 complete maps, fatal diagnostics and resolver-error preservation.
Depends: WP03, WP08, WP09, WP10, WP11

### WP13 — Pending error delivery

- [ ] Implement `selection.Deliver`: log a non-null pending error once using the existing app-error namespace, then callback once with the identical pending error and restricted set; no log for null. A future policy termination prevents invoking this function.
- Functions depended on: F-004 `diag.Loggers.Error` and WP12 `Result`. Source tests: TC-011 indirectly; FR-006 enabled/disabled controlled-stack debug, callback identity and ordering.
Depends: WP12

### WP14 — Executable composition and verification

- [ ] Extend `target/cmd/license-checker/main.go` `run`: after F-004 assembly construct the selector with cached style, F-004's existing `spdx.Correct` and F-005's `spdx.Satisfies`; pass normalized options and resolver error, stop on fatal, and call `Deliver` at the no-policy seam. Expose actual result through the existing typed command-test seam; no fake report or production fixture flag. F-006 later inserts `Check` before `Deliver`.
- [ ] Build and run the target executable on the SPEC malformed-license fixture with `--exclude BSD`, no debug/color/policy: assert empty stdout, `TypeError: license.indexOf is not a function` diagnostic and exit 1, excluding runtime-added stack. Through the same `run` wiring assert the complete realistic map, paired empty boundaries and no-policy callback/debug ordering. Preserve F-001 early exits.
- Functions depended on: WP12 `Select`, WP13 `Deliver`, F-004 `spdx.Correct` and `Resolve`/`Assemble`, F-001 `Parse`/`Dispatch`. Source tests: TC-001–013 at available seams; executable JSON assertions TC-001–003 await F-007 rendering.
Depends: WP12, WP13

## Validation and Gates

- [ ] Validate pinned counts/checksums first, enumerate all 734 license leaves and 66 loaded exceptions, verify deprecated exception rejection, and run every parser, rank, shared F-004 corrector and F-005 satisfaction vector. Test all families and equal-rank groups without merging overlapping MPL families; verify shared correction behavior rather than implementing it again.
- [ ] Assert all twelve complete ordered records and field positions, styling gates, selector precedence, both UNKNOWN array orders, malformed later element, no-guesses and restriction-to-empty boundaries, error replacement/preservation and no callback on fatal.
- [ ] Rebuild TC-001–013 at their stated assertion strength using cooperating stages and documented synthetic equivalents where needed; record report-dependent tests as pending F-007 rather than inventing output. Test enabled/disabled debug and identical callback error, including policy short-circuit when F-006 is integrated.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`, then WP14's built executable example. Do not execute or install the source or capture source golden output.
- [x] Workflow recheck: no `.specify/extensions.yml`, `/memory/constitution.md`, or setup/agent-context update scripts identified; no plan hooks. Existing SPEC and architecture supply the required data and contracts, so no additional design artifact is needed. No `TASKS.md` or target code created.
