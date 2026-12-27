# Implementation Plan: Normalize and Select Records (F-007)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Dependencies**: [F-006 plan](../package-records/PLAN.md), [F-004 plan](../license-classification/PLAN.md).

## Summary

Select the ordered F-006 record table with the exact JavaScript-compatible normalization, exclusion and package-filter ordering in the specification. Reuse F-004's pinned SPDX parser and correction; add the indexed satisfaction/comparison behavior. Return the selected table and callback error separately from unchecked fatal errors for F-008.

## Progress Checklist

- [x] Scope, predecessor interfaces and technical context checked.
- [x] Bottom-up work packages, dependencies, source assertions and verification recorded.
- [ ] Implement each function test-first and complete the validation gates.

## Decision Log

- [x] Reuse `records.Table`, F-002 `jsvalue` and ANSI capability, and the F-004 `spdx` engine; preserve field slots, value identity and own-key enumeration.
- [x] Use categorized errors, not panic, for source-specified unchecked failures; retain the distinct callback-error lane.
- [x] Names below are decomposition targets, not new public CLI interfaces. No source installation, execution, or source-generated goldens.
- [x] Before F-009/F-010 exist, test the real wired selection stage in command tests and run the actual executable's available early exit; no fake output, probe flag, or premature sink.

## Open Questions and Carryover

- [ ] **Blocked: historical replay**: original installed graph and bytes for TC-001/002/004/005/011/013/014 are unavailable. Preserve their stated predicates with clearly synthetic fixtures; do not claim historical replay.
- [ ] **Blocked: complete executable scan verification** until F-009/F-010 implement real rendering and delivery. The F-007 worked example is verified at the wired command boundary in WP9, and the executable scan is deferred to those stages.
- [x] TC-012 is a historical Windows-path assertion, not a cross-platform target gate. Test the specified callback error behavior on the target platform.
- [x] Use the SPEC's stable `en-US` reference ordering for correction tables; source `localeCompare` has unpinned locale/ICU. Native TypeError text varies: assert category and operation, not a universal Node stack.
- [x] F-006's mislabeled table is pre-selection: gamma is Apache-2.0 and mono null. F-007 separately produces UNLICENSED and UNKNOWN.

## Technical Context

**Language/Version**: Go 1.27, module `theseus/license-checker`.  
**Primary Dependencies**: standard library; existing `internal/records`, `jsvalue`, `ansi`, and `spdx`; reimplement pinned spdx-satisfies 4.0.1, spdx-compare 1.0.0 and spdx-ranges 2.1.1.  
**Storage**: ordered in-memory records and pinned compiled SPDX tables; no network.  
**Testing**: `testing`, table and command-boundary tests, `os/exec`, explicit synthetic fixtures; no source execution or comparison.  
**Target Platform**: Darwin arm64.  
**Project Type**: internal selection stage and CLI composition.  
**Performance Goals**: none specified.  
**Constraints**: preserve JS truthiness, UTF-16 ordering, array/string `indexOf`, insertion and fatal/callback ordering; no rendering, policy, or process exit in selection.  
**Scale/Scope**: all reachable F-006 records and complete indexed SPDX data/algorithms; no numeric scale target specified.

## Project Structure

```text
specs/record-selection/{SPEC.md,PLAN.md,TASKS.md}  # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── selection/  # selection and consumer-owned styling boundary
    ├── spdx/       # existing parser/correction; add comparison/satisfaction
    ├── records/    # existing ordered Table
    ├── jsvalue/    # existing JS value and order primitives
    └── ansi/       # existing styling capability
```

**Structure Decision**: `selection.NewSelector(spdxEngine, styler)` consumes F-006's actual table and resolver error; `Select` yields an outcome carrying callback error and table, plus a separate fatal error. Construct and wire it only in the existing command composition root.

## Work Packages

Write tests before each function. `TC-...` references this SPEC; where a source case is only an integration predicate, exercise the relevant prerequisite here and the complete predicate at the available boundary. Dependencies name packages in this plan; F-001–F-006 are prerequisites.

### WP1 — Exclusion tokenization

- [ ] Implement `TokenizeExclude` with the specified JS match, escaped-comma replacement and trimming order, retaining mapped empty tokens; falsy input bypasses. Null match is a fatal `.map` TypeError before any sorting or license access.
- Tests: TC-006; escaped comma, whitespace-only, comma-only, repeated/backslash cases and numeric-license ordering collision. Depends on predecessor JS primitives only.

Depends: none

### WP2 — License normalization primitives

- [ ] Implement `NormalizeLicense` and `IsUnknownLicense`: truthy private overrides first, falsy license becomes UNKNOWN, `unknown` checks string substring or array exact element and conditionally overwrites; `onlyunknown` checks the resulting value. Use the actual injected bold-red styler only on sentinel assignments when color is active; retain field position and propagate invalid `indexOf` as fatal.
- Tests: TC-004, TC-010, TC-013/014; private/unknown collision, false private, `"Undefined"`, array versus string, numeric failure, color enabled and disabled.

Depends: none

### WP3 — Sorted preselection and callback error

- [ ] Implement `SortAndNormalize` over F-006's `records.Table`, sorting IDs by JS UTF-16 ordering, applying WP2 per record and retaining order/field identities. On empty result replace the resolver error with `No packages found in this path..`; otherwise retain it. Never repeat the empty check later.
- Tests: TC-004, TC-010–TC-014; empty input, onlyunknown empty/nonempty, resolver error preservation/replacement, integer-like keys and full 13-record `/scan` map.

Depends: WP2

### WP4 — SPDX range and identifier comparison

- [ ] Implement `RangeTier`, `CompareLicense` and `CompareException` in `internal/spdx`, using the complete indexed pinned ranges and comparison rules, plus tiers, exceptions and noncanonical suffix behavior in ANALYSIS § SPDX transformations. Reuse F-004 parser and tables; do not substitute a live registry.
- Tests: comparison prerequisites for TC-005/007; exact IDs, exception equality/inequality, ranges, plus versions and suffix quirks.

Depends: none

### WP5 — Recursive SPDX satisfaction

- [ ] Implement `SatisfiesAST` and `Satisfies` with F-004 `Parse` and WP4 comparisons. Preserve indexed recursive AND/OR evaluation order, overlap and exception semantics, including malformed-expression errors rather than false.
- Tests: TC-005/007 prerequisites; `MIT OR ISC` against MIT/BSD, reversed/nested expressions, plus tiers, exceptions and invalid `(  )`.

Depends: WP4

### WP6 — Exclusion classification

- [ ] Implement `TransformBSD` and `ClassifyExclusions`: expand exact BSD, execute valid-token pass and independently the invalid-token pass via existing `Correct`, strict equality and specified order, even for an empty sorted table; build the excluder including empty-valid `\"(  )\"`. Reuse complete F-004 correction and SPEC's reference tables without reducing them to examples.
- Tests: TC-005–TC-008 prerequisites; `mit`, BSD, Public Domain, whitespace-only fatal, empty table, and correction vectors MTI, CERN-OHL-P, libselinux, `MIT +NO-FALSE-ATTRIBS`, `+`.

Depends: none

### WP7 — License-filtered records

- [ ] Implement `MatchExcludedMember` and `FilterLicenses`: visit every concatenated member even after matches; UNKNOWN inserts immediately and is never removed, star anywhere drops the final character, invalid exact matches precede correction/satisfaction. Retain fatal undefined `.indexOf`, invalid-only parser and correction errors and insertion ordering.
- Tests: TC-005–TC-009; full `/scan` MIT/BSD and BSD/Public Domain lists, escaped comma exact match, custom retention, mixed UNKNOWN array, `MIT*x`, undefined member and malformed excluder.

Depends: WP5, WP6

### WP8 — Package restrictions and stage orchestration

- [ ] Implement `FilterPackages`, `NewSelector` and `Select`. Exact semicolon keys are untrimmed; blacklist replaces whitelist from license-filtered map, then private removal. Orchestrate WP1 before WP3, then WP6 even on empty preselection, WP7 and package restrictions; bypass exclusion only when falsy. Preserve callback versus fatal outcome and do not project fields.
- Tests: TC-001–TC-014 at stage boundary as applicable; scoped ID, whitelist whitespace, blacklist override, private removal, pre-filter versus post-filter emptiness and all SPEC controlled errors. Synthetic fixture predicates for historical cases are not historical replay.

Depends: WP1, WP3, WP6, WP7

### WP9 — Wiring and executable verification

- [ ] Add `selectRecords` after `extractRecords` in `target/cmd/license-checker/main.go`; bind the existing pinned SPDX engine and F-002 styler, propagate all seven selection options, callback error and fatal branch distinctly. Do not invent policy, renderer or sink.
- [ ] Command tests exercise the actual wired stage using the SPEC `/scan` worked example: assert the entire 13-record ordered map, gamma/mono rewrites, onlyunknown keys, MIT/BSD filter and package-blacklist override; assert fatal versus callback errors and option propagation. Functions: `selectRecords`, updated `run`, calling WP8 and predecessor extraction.
- [ ] Run `cd target && go test ./...` and build `go build -o <temporary-path>/license-checker ./cmd/license-checker`; run that executable with `--help` and assert F-001 stderr, empty stdout and status 0. **Blocked until F-009/F-010:** run the built executable on the SPEC `/scan` example and verify its real report and applicable streams/status; do not simulate a report. No source execution.

Depends: WP8

## Validation and Gates

- [ ] Cover FR-001–FR-008, TC-001–TC-014 and all worked collisions, filter ordering, empty/error and styling cases, distinguishing synthetic predicates from historical fixtures.
- [ ] Assert complete correction/parser data and satisfaction behavior from SPEC and ANALYSIS; F-004 owns correction, not a duplicate implementation. Exercise valid and invalid exclusion classification even on an empty preselection.
- [ ] Preserve resolver callback errors through selection; test source-specified fatal operations independently and defer CLI stream/status assertions to the real delivery pipeline.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` absent; no plan hooks. Predecessor setup check found no applicable setup or agent-context update scripts.
- [x] Post-design gate: existing SPEC and architecture supply the data model and internal contract; no separate design artifacts needed. Historical replay and final executable scan remain explicitly blocked as above.
