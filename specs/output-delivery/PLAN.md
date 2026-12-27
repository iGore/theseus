# Implementation Plan: Output Delivery and Callback Diagnostics (F-010)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Dependencies**: [F-002](../flag-parsing/PLAN.md), [F-007](../record-selection/PLAN.md), [F-008](../license-policy/PLAN.md), [F-009](../report-rendering/PLAN.md), and their architecture predecessors.

## Summary

Present callback errors without stopping, conditionally rekey the ordered selected records, request the complete F-009 report, then deliver it to the first truthy destination: files, report file, or stdout. Preserve byte output, filesystem ordering, prior side effects and distinct fatal, callback and policy error lanes.

## Progress Checklist

- [x] Scope and predecessor plans checked.
- [x] Technical context, decisions, bottom-up packages and verification captured.
- [ ] Implement each function test-first and complete validation.

## Decision Log

- [x] Reuse F-002 `jsvalue` ordered objects, `diag` console and `ansi` capability/styler; F-007 `records.Table` and selection outcome; F-008 policy completion; and F-009 `report.NewRenderer().Render`. Do not duplicate their algorithms.
- [x] `delivery.New(osSinkFS, stdout, stderr, styler, cwd)` provides `Prepare` and `Deliver` boundaries. Helper names below are decomposition targets; OS operations and streams are injected, with no `os.Exit` in the package.
- [x] Reimplement mkdirp 0.5.6 on `os.Mkdir`/`os.Stat`, not `MkdirAll`; preserve original errors. Native diagnostics retain kind, operation and path, without Go wrapping prefixes; exact Node-style bytes only under the SPEC's named profile.
- [x] Render before dispatch, including copies. `out` inhibits rekey even if `files` wins; `files` and summary alone do not. Capability is independent of the parsed color option.

## Open Questions and Blockers

- [ ] **Blocked: historical replay of TC-001 and TC-002** because the original installed graph and LICENSE bytes are unavailable. Preserve their exact assertion strengths using explicit synthetic fixtures; do not claim historical replay or invent historical bytes.
- [ ] The controlled Linux Node 22-style errno wording is profile-dependent; portable Darwin tests assert error category, operation, supplied path where applicable, streams, status and side effects instead. This is not a blocker to portable verification.

## Technical Context

**Language/Version**: Go 1.27; module `theseus/license-checker`.  
**Primary Dependencies**: standard library `os`, `io`, `path/filepath`, `errors`, `testing`, `os/exec`; existing `jsvalue`, `diag`, `ansi`, `records`, `selection`, `policy`, `report`.  
**Storage**: ordered records and completed report in memory; report or copied bytes on local filesystem.  
**Testing**: adjacent table tests, injected filesystem/streams/styler, `t.TempDir`, and target executable subprocess tests; literal SPEC examples, no source execution or source-generated goldens.  
**Target Platform**: Darwin arm64, local Unix filesystem; named Linux profile is conditional.  
**Project Type**: internal Go CLI delivery stage.  
**Performance Goals**: none specified.  
**Constraints**: preserve JS truthiness/enumeration/collisions, ANSI behavior, exact LF and bytes, error ordering and no rollback; no library exit or runtime stack parity.  
**Scale/Scope**: F-010 delivery and callback diagnostics only; no numeric scale target.

## Project Structure

```text
specs/output-delivery/{SPEC.md,PLAN.md,TASKS.md}  # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── delivery/       # preparation, mkdir, copies and sink dispatch
    ├── ansi/           # existing capability and styles
    ├── diag/           # existing console and error formatting
    ├── jsvalue/        # existing JS ordered value operations
    ├── records/        # existing ordered Table
    ├── selection/      # existing callback outcome
    ├── policy/         # existing policy completion
    └── report/         # existing complete renderer
```

**Structure Decision**: Add `internal/delivery` and the architecture-assigned completion wiring; retain the existing command and dependency interfaces. SPEC and architecture already specify the internal data and boundary contracts, so separate design artifacts are unnecessary.

## Work Packages

Tests precede each function. TC identifiers refer to this SPEC. All predecessor stages are prerequisites; `Depends:` lines identify intra-plan dependencies.

### WP1 — Callback notice

- [ ] Implement `PresentCallbackError` using existing `diag` console semantics: for a truthy callback error emit `Found error` and the error on separate stderr lines, otherwise emit neither; do not return early. Preserve error-as-data and policy debug order.
- Functions depend on predecessor truthiness and console, not other F-010 functions.
- Tests: **TC-001** completion prerequisite; exact no-packages message, falsy error, other console-formatted values and subsequent fatal failure.

Depends: none

### WP2 — Key transformation

- [ ] Implement `ShouldColorizeOutput` and `RekeyRecords`. Gate on `color && !out && !(csv || json || markdown)`; snapshot own keys, split each at `@`, style part 0 blue, `@` dim and part 1 green, then assign and delete sequentially using existing JS operations. Preserve missing-part coercion, insertion order, collisions, scoped version loss, and disabled-Chalk same-key deletion.
- Functions depend on predecessor `jsvalue` and F-002 styler, not other F-010 functions.
- Tests: **TC-001** completion prerequisite; enabled/disabled capability, all predicate branches, `files` alone, truthy `out` with `files`, scoped collision and ANSI bytes; F-007 sentinel styling remains unaffected.

Depends: none

### WP3 — Recursive destination creation

- [ ] Implement `Mkdirp`: resolve destination, attempt mkdir mode `0777` under umask, recursively retry parent on ENOENT, accept existing directories after stat and otherwise rethrow the original mkdir error. Inject operations and retain operation/path/error identity; do not use a precheck that changes EEXIST.
- Tests: **TC-002** directory prerequisite; new nested and existing directories, file at destination, failed stat/parent, umask and original-error propagation.

Depends: none

### WP4 — Individual copy and warning

- [ ] Implement `CopyLicense` and `WarnMissingLicense`: for truthy existing `licenseFile`, read source bytes relative to invocation cwd, derive `path.join(files, moduleName + \"-LICENSE.txt\")`, create its parent and write unchanged bytes replacing files. Otherwise emit the exact missing-file warning. Existence is not a readability or regular-file check; preserve original read/write failure and earlier side effects.
- Functions use WP3 and existing own-property/truthiness behavior; no library `chdir`.
- Tests: **TC-002** exact filename predicate with synthetic source bytes; relative cwd `/other` versus `/scan`, scoped destination, missing/falsy source, directory read, unreadable source, replacement and write failure.

Depends: WP3

### WP5 — Ordered copy destination

- [ ] Implement `AsFiles`: create the destination even for an empty table, snapshot/visit current JS own keys in order and call WP4 per record; stop on first exception without rollback, preserving prior warnings and writes.
- Tests: **TC-002** historical predicate only; `/scan` three exact copies and ten warnings, empty map, order, and controlled copy-read, read-denied and copy-write failures including cutoff before local.

Depends: WP3, WP4

### WP6 — Report and stdout sinks

- [ ] Implement `WriteReport` and `PrintReport`: create the output parent then write report bytes verbatim replacing an existing file; stdout writes the report plus exactly one LF. Propagate sink errors without fallback or application-authored replacement.
- Functions use WP3 for the file parent and injected stream/FS adapters.
- Tests: **TC-001** successful delivery prerequisite; empty and complete JSON/CSV/Markdown/tree/summary newline contracts, existing report replacement, mkdir-over-file and report target directory failures.

Depends: WP3

### WP7 — Prepare and dispatch

- [ ] Implement `New`, `Prepare` and `Deliver`. `Prepare` presents callback error then rekeys the actual selected table. The caller must render completely via F-009 before calling `Deliver`; dispatch first truthy `files`, else `out`, else stdout, using WP5/WP6. Return sink failure to the command without rollback.
- Tests: **TC-001–TC-002** applicable completion predicates; renderer failure prevents all sinks even with files, callback error followed by success or fatal renderer/sink error, mixed format flags, files-over-out, and colored summary with and without `out`.

Depends: WP1, WP2, WP5, WP6

### WP8 — Wiring and executable verification

- [ ] In `target/cmd/license-checker/main.go`, add `prepareDelivery` before existing `renderReport` and `deliverReport` after it; construct `delivery.New` with real OS adapters, console streams, F-002 styler and invocation cwd. Pass F-008 callback/table unchanged to preparation, all F-009 render options and the rekeyed table to rendering, and `Files`/`Out` to delivery. Update `run`/`main` to return 0 after nonfatal callback errors, status 1 for renderer/sink failures, and preserve earlier policy exits. Functions depend on WP7 and predecessor stages.
- [ ] Build `cd target && go test ./... && go build -o <temporary-path>/license-checker ./cmd/license-checker`; run the **built target** against the SPEC canonical `/scan` fixture, using an equivalent controlled fixture path and `--json --no-color --relativeLicensePath --customPath <fixture>/format.json`. Assert the complete SPEC JSON after accounting only for the chosen fixture path, stdout's extra LF, empty stderr and status 0; repeat with `--out` and compare exact report bytes and empty streams. Materialize the fixture from the documented SPEC/ANALYSIS, not by executing the source.
- [ ] Also run target executable for the SPEC copy example (`--files` plus `--out`), the fixture-backed callback error, colored summary, mixed JSON/CSV, and controlled sink failures; assert streams, status, exact copies, warnings, no report when files wins, and side effects. Run F-009's deferred `/render-error` success/failure executable checks and F-008's deferred successful report checks using their specifications.
- Tests: **TC-001–TC-002** with historical limitation above; FR-001–FR-009 and worked examples.

Depends: WP7

## Validation and Gates

- [ ] Assert all five complete report examples and default/prefixed sink variants, exact empty outputs, selection/rekey order, rendering-before-copy and callback continuation. Keep F-009 responsible for renderer algorithms.
- [ ] Portable failure tests assert category, operation/path, stdout, exit, warnings and filesystem side effects; byte-assert native stderr only under the specified profile. Test injected permission failure when actual process permissions cannot enforce it.
- [ ] Preserve the precise historical source-test predicates without claiming unavailable historical replay. Never install, run, or compare against the original application.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` are absent: no constitution gate or plan hooks. Repository `scripts/` contains only `record-reference.py`, not a setup or agent-context update script; none run.
- [x] Post-design gate: no further design artifacts required; historical replay remains blocked as recorded above.
