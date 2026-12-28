# Implementation Plan: Render or copy results

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: F-007; dependency plans [CLI](../cli-invocation/PLAN.md), [custom format](../custom-format/PLAN.md), [selection](../result-selection/PLAN.md), and [policy](../license-policy/PLAN.md).

## Summary

After policy passes, deliver the selected ordered records and pending callback error, rewrite eligible keys, render the selected format, then route the result to copied licenses, an output file, or stdout. Preserve JS ordering and coercion, exact newlines, byte copies, errors and partial side effects. Follow the architecture's local compatibility ports, not a Node process or a generic CSV/tree implementation.

## Progress Checklist

- [x] Scope and dependency plans reviewed.
- [x] Technical context, sequencing and validation specified.
- [ ] Decompose into test-first function tasks and implement.

## Decision Log

- [x] Reuse F-001 `cli`, `jsvalue`, `console`, `termstyle` and `localfs`; F-002 `layout`; F-004 `records.Set`; F-005 `selection.Deliver`; F-006 `policy.Lists.Check` and their existing `run` wiring. Extend shared primitives rather than recreate them.
- [x] `report.Renderer` owns rewriting and formatting; `report.Sink` owns files and stream routing. F-007 adds JS stringify to `jsvalue`. Named helpers below are implementation seams, not new public CLI surfaces.
- [x] Port architecture-designated treeify and mkdirp paths with attribution and coverage of all reachable inputs. Reuse/extend existing Chalk implementation for blue, dim and green. Return typed errors, never emulate exceptions with panics.
- [x] Historical source fixtures are incomplete: use explicitly named assertion-preserving equivalents for TC-001–014; do not claim historical installed bytes or root license contents were recovered.

## Open Questions

- [x] No unresolved planning blocker for specified behavior. Native POSIX Node diagnostic text, especially directory read EISDIR, is an explicitly uncertain SPEC baseline; test the stated baseline without claiming it was observed from source execution.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: standard library plus existing `jsvalue`, `termstyle`, `localfs`, `console`, `records`, `layout`, `selection`, `policy`; local treeify and mkdirp compatibility implementations.  
**Storage**: local filesystem reports and license copies; invocation-local ordered records.  
**Testing**: test-first `testing`, deterministic injected FS/streams/style and target-only `os/exec`; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`.  
**Target Platform**: Darwin arm64, POSIX and SPEC's modern-V8 diagnostic baseline.  
**Project Type**: native Go CLI, module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: exact applicable bytes, ordering, side effects, error type/message and status; no source execution, source installation, Node, or source-generated goldens.  
**Scale/Scope**: one selected record set and its output; no scanning, selection or policy reimplementation.

## Project Structure

```text
specs/report-output/
├── SPEC.md
├── PLAN.md
└── TASKS.md                       # later Task Decomposer output
target/
├── cmd/license-checker/main.go    # extend existing run
└── internal/
    ├── report/                    # renderer, treeify, mkdirp and sinks
    ├── jsvalue/                   # ordered typed values and JSON serialization
    ├── termstyle/                 # cached capability and Chalk-compatible styles
    ├── localfs/                   # filesystem primitives and typed errors
    ├── console/                   # stream writes
    ├── records/                   # existing ordered set
    ├── selection/                 # existing callback delivery
    └── policy/                    # existing policy gate
```

**Structure Decision**: Follow architecture and dependency plans; the layout schema remains the F-002 value, including disabled fields and JS own-key order. No separate external contract or data model is required.

## Work Packages

Each package is test-first. `TC-...` identifiers refer to this SPEC; “indirect” means the source assertion is exercised at a higher seam. Worked examples supplement the source tests.

### WP01 — JSON serialization primitives

- [ ] Implement `jsvalue.Stringify` and its string/number/value encoding helpers using ordered objects and identity-aware traversal. Match two-space indentation, JS escaping and number behavior, omission of undefined object fields and null array substitutions; do not use Go map ordering/default encoder output as the contract.
- Functions depended on: existing `jsvalue.Value`, ordered own-key enumeration and identity. Source tests: TC-001 indirectly; FR-002 and full JSON fixture, integer keys, null/undefined and empty JSON vectors.
Depends: none

### WP02 — Color style leaves

- [ ] Extend `termstyle.State` styling helpers `Blue`, `Dim`, `Green` as needed, preserving cached stdout capability independent of the parsed gate, JS stringification, embedded close reopening and newline close/reopen.
- Functions depended on: F-001 cached capability and Chalk compatibility. Source tests: TC-008–009 indirectly; FR-007 enabled/disabled, embedded escapes and CRLF vectors.
Depends: none

### WP03 — CSV and Markdown field formatting

- [ ] Implement `report.AsCSV` and `report.AsMarkdown` using JS conversion and schema enumeration, without quote/Markdown escaping. Handle prefix, missing ordinary vs custom values, disabled schema entries and exact helper terminators; CLI Markdown adds its separate LF.
- Functions depended on: F-001 JS coercion and ordered objects; F-002 layout; F-004 records. Source tests: TC-003–007, TC-010–012; FR-002 fixture, custom numeric schema keys, CRLF, and empty vectors.
Depends: none

### WP04 — Tree traversal

- [ ] Implement `report.AsTree` and recursive treeify traversal: own keys, numeric order, arrays, null, empty key prefix, circular markers, scalar coercion, glyphs and raw LF. Produce the specified typed error on a shadowed non-callable `hasOwnProperty`; do not start a sink on failure.
- Functions depended on: F-001 ordered `jsvalue` traversal and identity. Source tests: TC-008–009; FR-003 object/array/null/cycle, empty and shadowing vectors.
Depends: none

### WP05 — Summary counts

- [ ] Implement `report.CountLicenses` and `report.AsSummary`: truthy license values converted to property keys, numeric-key enumeration before other insertion order, stable descending count, then tree serialization. Preserve array comma joins and ties.
- Functions depended on: WP04 `AsTree`, F-001 truthiness, property-key conversion and ordered objects. Source tests: TC-013; FR-002 complete summary and empty vectors.
Depends: WP04

### WP06 — Key rewriting

- [ ] Implement `Renderer.RewriteKeys`: apply the parsed color/no-out/no-CSV/JSON/Markdown gate, snapshot original keys, split at `@`, style only parts 0 and 1, assign then delete. Preserve overwrite and insertion semantics, including identity deletion and scoped collision.
- Functions depended on: WP02 styles, F-001 truthiness and ordered objects, F-004 `records.Set`. Source tests: TC-008–009 indirectly; FR-001/007 and complete scoped-key collision fixture.
Depends: WP02

### WP07 — Format selection

- [ ] Implement `Renderer.Render` and `report.AsJSON`: rewrite first, then select JSON > CSV > Markdown > summary > tree; add JSON raw LF and Markdown CLI LF at the specified boundaries. Keep independent format flags intact for upstream CSV evidence transforms.
- Functions depended on: WP01 `Stringify`, WP03 `AsCSV`/`AsMarkdown`, WP04 `AsTree`, WP05 `AsSummary`, WP06 `RewriteKeys`. Source tests: TC-003–013; FR-001/002/005 full five fixtures, multiple flags and empty output.
Depends: WP01, WP03, WP04, WP05, WP06

### WP08 — Filesystem compatibility leaves

- [ ] Extend `localfs.OS` with needed mkdir, stat, exists, read and overwrite operations and typed operation/path/errno adaptation; implement `report.Mkdirp` with absolute resolution, mode 0777, recursive ENOENT retry, directory-following stat fallback and original mkdir error propagation.
- Functions depended on: existing localfs and POSIX filesystem primitives. Source tests: TC-014 indirectly; FR-010 existing directory, regular file, denied path and recursive creation vectors.
Depends: none

### WP09 — License copy sink

- [ ] Implement `Sink.AsFiles`: create base even for empty records; in order resolve relative sources against invocation cwd, check existence, warn on absent/falsy paths, read raw bytes, create destination parent and overwrite `<key>-LICENSE.txt`. Preserve completed copies and prior warnings on the first failure.
- Functions depended on: WP08 `Mkdirp` and filesystem primitives, existing `records.Set` enumeration and stderr writer. Source tests: TC-014; FR-004/008 d/g byte copies, ten warnings, cwd changes, scoped destination, directory, symlink and partial progress vectors.
Depends: WP08

### WP10 — Report sinks and callback

- [ ] Implement `Sink.WriteReport` and `Sink.Emit`: select files > out > stdout only after successful render; mkdirp and overwrite report bytes without extra LF, stdout appends one LF, copy/output success is silent.
- [ ] Implement `report.Callback` and `report.Print`: pending callback error emits `Found error` and the Error in separate stderr writes, then renders and emits; fatal formatter/I/O errors return typed errors to the command boundary. `Print` preserves the tree/log behavior under TC-002/008.
- Functions depended on: WP07 `Renderer.Render`, WP08 `Mkdirp`, WP09 `AsFiles`, F-001 console and F-005 delivery. Source tests: TC-002, TC-008, TC-014; TC-001 indirectly; FR-005/006/008, paired pre-sink failures and both empty callback cases.
Depends: WP07, WP08, WP09

### WP11 — Executable composition and verification

- [ ] Extend `target/cmd/license-checker/main.go` `run`: after F-005 selection and F-006 `Lists.Check` pass, call existing `selection.Deliver` with the F-007 callback, cached termstyle, actual cwd, layout, filesystem and streams. Stop on fatal with specified diagnostic/status 1, preserving prior output; refusal must skip callback and sinks. Preserve F-001 early exits.
- [ ] Build and run the target executable on the SPEC realistic fixture with `--no-color --json --relativeLicensePath --customPath <layout>` using adapted temporary absolute paths; compare stdout to the full JSON example plus one LF, stderr empty, exit 0. Also execute paired `--files`/`--out` baseline and shadowed-layout examples, asserting exact warnings/copies or TypeError and no sink, and verify policy short-circuit and pending error continuation.
- Functions depended on: WP10 callback and sinks, F-001 `Parse`/`Dispatch`, F-002 `Apply`, F-005 `Select`/`Deliver`, F-006 `Prepare`/`Check`. Source tests: TC-001–014 with cooperating slices and named assertion-preserving historical equivalents.
Depends: WP10

## Validation and Gates

- [ ] Rebuild all TC-001–014 at their specified assertion strength, including exported-print equivalent and tree helper tests; do not invent unavailable historical fixture bytes.
- [ ] Compare all five complete SPEC report fixtures and raw copy bytes; verify empty outputs, CSV/JSON precedence, Markdown helper/file/stdout newline distinctions, schema order, key colors and collisions.
- [ ] Verify callback writes and order, policy short-circuit, formatter-before-sink, all filesystem errors and retained partial progress. Use deterministic injected faults for races/permissions and real unprivileged permission tests where available; record any limitation.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`, then WP11's built target examples. Expected bytes come from SPEC, never source execution or parity capture.
- [x] Workflow recheck: dependency plans report no `.specify/extensions.yml`, `/memory/constitution.md`, or setup/agent-context update scripts; no hooks. Existing SPEC and architecture supply the necessary contracts; no additional design artifact is needed. No `TASKS.md` or target code created.
