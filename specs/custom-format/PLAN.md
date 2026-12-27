# Implementation Plan: Custom Format Loading (F-003)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md)  
**Input**: [Architecture](../ARCHITECTURE.md), [F-002 plan](../flag-parsing/PLAN.md).

## Summary

Load a truthy custom path synchronously before graph reading, replacing the existing format with any parsed JSON value or a truthy error value. Preserve absence when no load occurs, ordered JavaScript value semantics, and the selected value for the later record and report stages. No loader output, callback error, fabricated scan result, or source execution.

## Progress Checklist

- [x] Planning scope confirmed against `SPEC.md` and F-002
- [x] Technical context and decisions recorded
- [x] Bottom-up work packages and dependencies documented
- [x] Validation and deferred cross-stage checks captured
- [ ] Implement and verify packages test-first

## Decision Log

- [x] Reuse F-002 `jsvalue` value, property, identity and truthiness operations and `argv`/command wiring; extend `jsvalue` for ordered JSON and Error values, not a second representation.
- [x] Use `encoding/json` token plumbing with explicit JS-compatible ordered insertion, number conversion, complete-input validation and UTF-8 handling; do not strip a BOM.
- [x] Inject `ReadFile` into `customfmt.New`; errors are returned as data, not through the scan callback or an ordinary fatal Go error lane.
- [x] Until later consumers exist, command tests inspect the real selected stage value; the executable test exercises an available real early exit, not a fake scan.

## Open Questions

- [ ] **Blocked: TC-001 full historical integration** requires F-006 records and the unspecified historical runner/installed graph. Test its stated predicates with a controlled graph when those stages exist; do not claim a historical run or invent its inputs.
- [ ] **Blocked: null-root end-to-end diagnostic** requires F-005/F-006 and final command completion. At their integration, verify the invariant uncaught TypeError at `repository`; only use the SPEC's modern-V8 wording as its explicitly named illustrative profile.

## Technical Context

**Language/Version**: Go 1.27, module `theseus/license-checker`.  
**Primary Dependencies**: Go standard library (`encoding/json`, `os`, `errors`); F-002 `internal/jsvalue` and existing command/parser.  
**Storage**: synchronous local file read; values in memory only.  
**Testing**: `testing`, `t.TempDir`, injected reads and captured streams, `os/exec`; no original system execution or golden comparison.  
**Target Platform**: Darwin arm64, local Unix filesystem; Native-JSON is a named diagnostic profile.  
**Project Type**: CLI and internal libraries.  
**Performance Goals**: none specified.  
**Constraints**: preserve value and error categories, native-visible metadata where applicable, own-key order, truthiness and silent loader; no report or scan simulation. Native message spelling is not pinned.  
**Scale/Scope**: one optional format file of arbitrary JSON root type; no format validation or record projection.

## Project Structure

```text
specs/custom-format/{SPEC.md,PLAN.md,TASKS.md}  # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── jsvalue/   # F-002 values; ordered JSON input and error representation here
    ├── argv/      # F-002 parsed options, reused
    ├── diag/      # F-002 diagnostic representation, reused where applicable
    └── customfmt/ # injected file reader, parse and selection
```

**Structure Decision**: Use the architecture's concrete packages and existing composition root. Keep an optional property separate from a present null or undefined value; expose selected values unchanged to future consumers. Names below are decomposition targets, not new CLI API.

## Work Packages

Write each function's tests first. TC identifiers refer to the source predicates in this SPEC; additional acceptance tests must not be presented as stronger historical assertions.

### WP1 — Error-as-value construction

- [ ] Extend `jsvalue` with `NewErrorValue` and error property access, reusing F-002 `NewValue`, `Get`, `Set`, `OwnKeys`, and `Truthy`. Preserve kind, message, identity and applicable enumerable own properties without adding enumerable message/stack defaults. Map read errors via `errors.Is`/`errors.As` to source-visible category, operation and path, including POSIX missing-file `ENOENT`, `open`, supplied path; preserve available underlying details without printing Go wrapping prefixes.
- Functions: `NewErrorValue`, `MapReadError`; depend on F-002 primitives, no F-003 functions.
- Tests: **TC-004, TC-005** predicates; fresh distinct non-string errors, truthiness, absence of injected enumerable defaults, injected filesystem failures and metadata.

Depends: none

### WP2 — Ordered JSON value decoding

- [ ] Add `DecodeJSONValue` and its token/value helpers in `jsvalue`: accept every JSON root, convert numbers to JS number semantics, preserve insertion slots on duplicate keys, enumerate integer-index keys first through F-002 `OwnKeys`, and reject trailing input and BOM. Decode bytes as Node UTF-8 text before parsing; invalid Unicode runtime handling is outside the workspace gate. Construct a SyntaxError value on malformed input, preserving relevant parse category and position without inventing a fixed Node message.
- Functions: token/number helpers are leaves over F-002 values; `DecodeJSONValue` composes them and WP1 error construction.
- Tests: **TC-002, TC-003** predicates and exact 143-byte correct and 116-byte broken fixtures; broken first offending quote offset 16; duplicate keys, integer-key order, nested values, primitives, arrays, null, trailing garbage and canonical/BOM pair under Native-JSON profile.

Depends: WP1

### WP3 — Synchronous loader

- [ ] Implement `New` and `ParseJSON` in `customfmt`. Reject every non-string argument with a fresh error without reading; pass every string including `""` unchanged to injected `ReadFile`, then decode; return read/parse errors as values. No stream writes, throw, process exit, or fallback object.
- Functions: `New`, `ParseJSON`; call `MapReadError`, `DecodeJSONValue`, and F-002 type/value helpers.
- Tests: **TC-002–TC-005** using exact fixtures and controlled absent file; successful four-field fixture, all primitive roots, `""` direct read, read failure, invalid JSON, no-read non-string and captured silent streams.

Depends: WP1, WP2

### WP4 — Select and mutate format

- [ ] Implement `SelectFormat` with optional/present `CustomPath` and `CustomFormat` values: use F-002 `Truthy`; only on a truthy path call `ParseJSON` and replace the format, including errors and null; otherwise preserve prior value and absence. Return the same selected value/reference for later flatten and rendering, not a copy or callback error.
- Functions: `SelectFormat` depends on `ParseJSON` and F-002 `Truthy`/property mutation.
- Tests: **TC-001 initialization portion**, **TC-005** for truthy non-string; collision, falsy/absent no-read, null root, arrays, error identity and unchanged pass-through; verify loading failure does not enter callback lane. Later F-006 owns projection.

Depends: WP3

### WP5 — Command wiring and executable verification

- [ ] Add `loadFormat` in `target/cmd/license-checker/main.go` at scan initialization after the preflight insertion point and before graph-reading insertion point, using `customfmt.New(os.ReadFile)` and F-002 parsed options. Retain the selected actual value for F-006/F-009; do not introduce a graph, fake consumer, probe flag, report, or callback diagnostic. F-005 later inserts its scan log before this stage.
- [ ] Command tests exercise the wired stage with the SPEC four-field file and compare the actual ordered selected value, overwritten prior value, silence and error-as-data; assert early exits happen before file reads. Verify **TC-001 initialization portion** and **TC-002–TC-005** remain covered; full TC-001 and null-root downstream behavior remain blocked as above.
- [ ] Run `cd target && go test ./...`, build `./cmd/license-checker` to a temporary path, and run the built executable with `--help --customPath <fixture>` using the SPEC four-field file: assert F-001 help stderr, empty stdout and status 0, and no scan. This verifies actual executable early-exit wiring, not execution of `loadFormat`; command tests verify that stage until real downstream stages exist. Do not execute the source.
- Functions: `loadFormat`, updated `run`/`main`; calls F-002 `parseInvocation`/F-001 `earlyExit` and WP4 `SelectFormat`.

Depends: WP4

## Validation and Gates

- [ ] Exercise all seven algorithm branches, all five source predicates at their available boundaries, exact fixture bytes, stream silence and no file writes; retain blocked full integration checks above.
- [ ] Check parse acceptance, ordered properties, error values and options mutation independently; do not infer whole scan success from stage tests.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` absent; no hooks. No `.specify/scripts` setup or context-update scripts found; predecessor plan records the repository setup-script check.
- [x] Post-design gate: no separate design artifact is needed for this bounded internal interface; SPEC and architecture specify it. The deferred cross-stage checks remain recorded without changing frozen artifacts.
