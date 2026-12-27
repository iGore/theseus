# Implementation Plan: Report Rendering (F-009)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Predecessors**: [F-002](../flag-parsing/PLAN.md), [F-003](../custom-format/PLAN.md), [F-007](../record-selection/PLAN.md); F-008 precedes this stage in the architecture.

## Summary

Render the selected ordered records to a complete JSON, CSV, Markdown, summary or tree report, respecting JavaScript ordering, coercion, failures and exact report newlines. Use the existing value and record representations; rendering has no sink side effects. F-010 owns rekeying, callback presentation and delivery.

## Progress Checklist

- [x] Scope and predecessor interfaces checked against SPEC and architecture.
- [x] Technical context, decisions, dependencies and verification documented.
- [ ] Implement work packages test-first and run validation.

## Decision Log

- [x] Reuse F-002 `jsvalue` operations, F-003's unchanged selected format value, and F-007's ordered `records.Table` and distinct fatal/callback lanes. Do not recalculate selection or transform license text in the renderer.
- [x] Extend `internal/jsvalue` with an ordered JSON emitter; reimplement treeify 1.1.0 in `internal/report`. No `encoding/csv`, Go-map serialization, JS runtime, source execution or source-generated goldens.
- [x] Return categorized errors rather than panic for specified renderer failures; preserve operation and source-visible category/message. No partial report or sink action on failure.
- [x] Work-package function names are decomposition targets; use `report.NewRenderer().Render(table, RenderOptions{JSON, CSV, Markdown, Summary, CSVComponentPrefix, CustomFormat})` as the composition boundary.

## Open Questions and Blockers

- [ ] **Blocked: complete executable scan/output verification until F-010 delivery exists.** F-009 command tests must exercise the actual wired render stage and complete bytes; run an available built-executable early exit now. F-010 must run the worked scan and verify real stdout/files, error status and absence of destinations. Do not create a provisional sink or fake report.
- [ ] **Blocked: historical installed-graph replay for TC-002–TC-006 and TC-013.** Use explicit synthetic inputs to assert exactly their stated predicates, not an invented complete historical graph; do not claim historical replay.

## Technical Context

**Language/Version**: Go 1.27, module `theseus/license-checker`.  
**Primary Dependencies**: Go standard library, existing `internal/jsvalue`, `records`, `argv`, `customfmt` and `selection`; reimplement indexed treeify 1.1.0.  
**Storage**: ordered values and complete report in memory; no filesystem writes.  
**Testing**: `testing`, adjacent table tests, command-boundary tests and `os/exec`; literal SPEC examples and synthetic historical fixtures, no original execution or automated source comparison.  
**Target Platform**: Darwin arm64.  
**Project Type**: internal CLI rendering stage.  
**Performance Goals**: none specified.  
**Constraints**: exact report bytes and order; rendering completes before any delivery; propagate fatal errors separately from callback errors. Runtime stack, source excerpts, banners and invalid-Unicode handling are outside the gate.  
**Scale/Scope**: five render modes and documented direct helper boundaries, including dynamic JS values; no numeric scale target.

## Project Structure

```text
specs/report-rendering/
├── SPEC.md
├── PLAN.md
└── TASKS.md                   # later, Task Decomposer
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── jsvalue/               # existing ordered values; add JSON output
    ├── records/               # existing ordered Table
    └── report/                # renderers and selection
```

**Structure Decision**: Keep rendering and its helper tests in `internal/report`, ordered serialization in `internal/jsvalue`, and stage composition in the existing command. `TASKS.md` is not produced by Planner; the specification and architecture already provide the internal data and boundary contracts, so separate design artifacts are unnecessary.

## Work Packages

Write a test before each function. TC numbers refer to this SPEC. Dependencies below are intra-plan; F-002, F-003, F-007 and preceding architecture stages are prerequisites. Include SPEC's derived examples as independent tests, not as claims of source execution.

### WP1 — Ordered JSON emission

- [ ] Implement `JSONStringify`, `EmitJSONValue` and string/number emission helpers in `jsvalue`, using existing own-key enumeration and identity. Preserve two-space indentation, JS number/string semantics, `<>&` unescaped, omission of undefined object members, null array slots, callable `toJSON`, path-local cycle detection and BigInt/conversion failures. Shared acyclic references serialize normally; append no report LF in this helper.
- Functions depend on predecessor `jsvalue` primitives, not other F-009 functions.
- Tests: FR-002/008, nested undefined/holes, integer keys, escaping, toJSON, shared references, cycles and BigInt; **TC-013** JSON parse/order prerequisite.

Depends: none

### WP2 — Tree prefix and key collection

- [ ] Implement `MakePrefix` and `FilterKeys` in `report`: synthetic root contributes no indent; select empty-key glyph, last-child glyph and ancestor guides exactly. Enumerate `for...in` order then dynamically invoke the object's `hasOwnProperty` for each candidate; filter inherited keys, respect callable shadows, and return a TypeError for absent/noncallable predicates when enumeration reaches a key. Preserve arrays' holes, custom properties and null's no-key behavior.
- Functions depend on existing `jsvalue` identity, enumeration and property access.
- Tests: FR-003/008, empty and numeric keys, inherited/nonenumerable properties, null prototype empty/nonempty and callable/noncallable shadows; **TC-008** prerequisite.

Depends: none

### WP3 — Tree traversal and print

- [ ] Implement `GrowBranch`, `AsTree` and `Print`: traverse filtered keys in order, use path-local identity including synthetic root, scalar/Date concatenation and line LF exactly; recursively descend object/Date children, not functions. Propagate conversion and enumeration failures without returning partial output; `Print` invokes its injected console only after successful `AsTree`.
- Functions: `GrowBranch` uses WP2 and predecessor coercion; `AsTree` initializes the synthetic root; `Print` calls `AsTree`.
- Tests: **TC-001, TC-007, TC-008**; all Treeify traversal worked cases, root scalar/null, multiline values, sparse arrays, shared versus ancestor cycles, invalid Date, symbol/conversion failure and no console call on failure.

Depends: WP2

### WP4 — CSV construction

- [ ] Implement `CSVHeader`, `CSVRow` and `AsCSV` using predecessor own-key enumeration, property lookup, truthiness and JS concatenation. Custom mode requires a truthy format with nonempty own keys; include false-valued format keys. Implement truthy prefix, default falsy field fallback, custom missing `undefined`, and literal quoting without escaping or terminal LF.
- Functions: header/row use existing value operations; `AsCSV` obtains ordered keys and composes them. Propagate null-record, null-map and conversion failures.
- Tests: **TC-002, TC-004, TC-005, TC-009, TC-010** exact predicates; complete default/custom/prefixed `/scan` examples, empty header, arrays, false fields, quotes and error cases.

Depends: none

### WP5 — Markdown construction

- [ ] Implement `MarkdownRecord` and `AsMarkDown`: same custom-mode rule as CSV, repository and custom field lookup in SPEC order, JS concatenation and no escaping. Join records by LF without helper terminal LF; propagate errors without partial return.
- Functions use predecessor value operations; `AsMarkDown` calls `MarkdownRecord`.
- Tests: **TC-003, TC-006, TC-011** exact predicates; full default/custom `/scan`, empty input, absent values, false custom keys, arrays, symbols and null map/record.

Depends: none

### WP6 — Summary count and ordering

- [ ] Implement `CountLicenses` and `SortCounts`: count truthy license values using JS property-key coercion and ordinary-object inherited/setter semantics; retain symbol omission, `__proto__`, inherited-function NaN, integer index enumeration, stable descending numeric comparison and final object reenumeration. Preserve fatal property access and coercion errors.
- Functions use predecessor `jsvalue` operations; `SortCounts` consumes `CountLicenses` results. Do not replace ordinary objects with clean Go maps.
- Tests: **TC-012** counting prerequisite; SPEC complete summary and all special-key cases, array grouping, tie order, numeric keys, null records and symbol keys.

Depends: none

### WP7 — Summary rendering

- [ ] Implement `AsSummary` by passing WP6's sorted ordinary object to WP3 `AsTree`, preserving the dynamic `hasOwnProperty` failure and no partial result.
- Tests: **TC-012** exact predicate; SPEC complete summary, `MIT/ISC` stable ties, empty-string glyph, inherited `constructor`/`toString` NaNs, `__proto__` omission and `hasOwnProperty` TypeError.

Depends: WP3, WP6

### WP8 — Renderer selection

- [ ] Implement `NewRenderer` and `Render`: first truthy JSON → CSV → Markdown → summary → tree. Add one report LF to JSON and Markdown only; retain helper newlines for other modes. Pass the original selected table, format and prefix unchanged; do not suppress upstream CSV license-text effects when JSON wins. Return complete bytes or a fatal error, never a partial report.
- Functions: `Render` calls WP1 `JSONStringify`, WP3 `AsTree`, WP4 `AsCSV`, WP5 `AsMarkDown` and WP7 `AsSummary`.
- Tests: **TC-013** ordered JSON predicate on explicit synthetic records; all precedence branches, false flags, empty records and complete five-format `/scan` bytes, mixed JSON+CSV alpha and kappa values, and renderer failures.

Depends: WP1, WP3, WP4, WP5, WP7

### WP9 — Command wiring and executable verification

- [ ] Add `renderReport` in `target/cmd/license-checker/main.go` completion tail after the F-010 callback/rekey insertion point, using actual selected/policy-approved records and `RenderOptions` from F-002/F-003. Propagate renderer fatal result without `Found error`; retain callback lane for F-010. Do not dispatch a sink, create output paths, or simulate delivery.
- [ ] Command tests exercise the wired stage on the SPEC `/scan` worked example, all five complete report strings, precedence and mixed CSV text; cover `/render-error` and mutated beta failure versus JSON success, preserving fatal versus callback results. Test `Print` and direct helpers independently; F-010 owns stream and destination side effects.
- [ ] Run `cd target && go test ./...`, build `go build -o <temporary-path>/license-checker ./cmd/license-checker`, then run the built executable with `--help` and assert F-001 help stderr, empty stdout and status 0. This verifies the actual executable's available early exit, not the renderer. **Blocked until F-010**: run the built executable on SPEC's `/render-error --json --summary --no-color` worked example and assert its exact stdout, stderr and status; also test summary failure with absent `--out` and `--files` destinations. No source execution.
- Functions: `renderReport`, updated `run`/`main`; uses WP8 and existing parsing, format loading, selection and policy stages.
- Tests: FR-001–008, **TC-001–TC-013** at their applicable boundaries; historical replay remains blocked as above.

Depends: WP8

## Validation and Gates

- [ ] Verify every source predicate using its stated strength, all complete SPEC examples and newline counts; synthetic historical inputs are not historical replay.
- [ ] Test renderer error category/trigger and no partial return; F-010 verifies actual stderr, exit, stdout and absence of output/copy paths after render failure. Native wording is asserted exactly only for the named controlled profile.
- [ ] Verify F-007 ordering and F-003 values pass unchanged and F-006's CSV flag remains independent of selected output mode; do not duplicate those stages.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` absent, so no hooks; repository `scripts/` contains only `record-reference.py`, not a setup or agent-context update script. No setup script run.
- [x] Post-design gate: no further design artifacts required; blocked delivery and historical verification remain explicit above.
