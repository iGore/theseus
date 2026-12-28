# Implementation Plan: Load a custom format

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Input**: F-002; dependency: [F-001 plan](../cli-invocation/PLAN.md).

## Summary

Load arbitrary ordered JSON or an Error-as-data value before traversal, replacing a direct custom format only when `customPath` is truthy. Extend F-001's JS values and filesystem adapter; expose the actual typed layout at the command handoff without inventing a report or running the source.

## Progress Checklist

- [x] Scope checked against all stories, FR-001–006 and architecture.
- [x] Technical decisions, bottom-up dependencies and test mapping recorded.
- [x] Validation and downstream integration limitations recorded.
- [ ] Decompose into test-first function tasks, implement and validate.

## Decision Log

- [x] Reuse F-001 `jsvalue.Value`, ordered `Object`, `Truthy`, `cli.Options`, `localfs.OS`, `run` and early dispatch; extend rather than duplicate them.
- [x] Use `encoding/json` lexical primitives with local ordered construction and JS compatibility, not map decoding, default error wording or the manifest parser wrapper.
- [x] `layout.Loader{ReadFile: fs.ReadFile}` returns a `jsvalue.Value`; failures are values, not Go scan errors. Preserve absence versus null and object identity for retained direct values.
- [x] Selected historical V8 and POSIX diagnostics in the spec are uncertain baseline assumptions, not claims about the current host. Explicitly translate required fixture errors rather than assuming Darwin errno numbers equal the specified baseline.
- [x] F-004 inserts scan-start logging ahead of layout later; F-002 adds no fake logging, resolver, projection or output.

## Open Questions

- [x] No unresolved planning blocker; specified error examples are selected baselines despite their documented uncertainty.
- [ ] TC-001–003 historical record assertions require F-004 and the historical installation fixture. Preserve their exact assertions for full integration when available; the FR-006 recording-consumer test is an independent boundary test, not a claim that those assertions pass.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: standard library `encoding/json`, `os`, `errors`, `syscall`, `unicode/utf16`, and F-001 compatibility packages.  
**Storage**: synchronous local filesystem reads; no persistent output.  
**Testing**: test-first `testing`, temporary fixtures, injected reader and recording consumer; command `run` and target-only `os/exec`; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`.  
**Target Platform**: Darwin arm64, POSIX semantics; specified historical diagnostics are compatibility baselines.  
**Project Type**: native Go CLI, module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: no Node/JS engine, source execution, source installation, source-generated golden files, validation schema or fabricated scan/report.  
**Scale/Scope**: one custom-layout stage; arbitrary JSON and loader errors, not traversal or report rendering.

## Project Structure

```text
specs/custom-format/
├── SPEC.md
├── PLAN.md
└── TASKS.md                    # later Task Decomposer output
target/
├── cmd/license-checker/main.go # F-001 executable; extend run
└── internal/
    ├── cli/                    # F-001 option accessors
    ├── jsvalue/                # F-001 values; ordered JSON and Error extension
    ├── localfs/                # F-001 adapter; add ReadFile
    └── layout/                 # loader and Apply
```

**Structure Decision**: Follow architecture boundaries and F-001 plan. Names below are implementation seams, not additional CLI features.

## Work Packages

Each package is test-first. Dependencies list both local packages and F-001's already planned interfaces. Source test IDs identify the historical tests exercised, or explicitly note when coverage is at a later boundary.

### WP01 — Error values and filesystem read

- [ ] Extend `jsvalue.NewError`/`NewSyntaxError` and Error property access to retain type, truthiness, non-enumerable message/stack, inherited name, and ordered enumerable pairs; distinguish errors from empty objects. Add `localfs.OS.ReadFile` preserving operation, path and underlying cause for adaptation.
- Functions depended on: F-001 `jsvalue.Value`, `Object.Set/Keys`; Go filesystem primitives. Source tests: TC-005–007 error type foundations; FR-002/004 fixtures, ENOENT versus EACCES versus EPERM.
Depends: none

### WP02 — JSON lexical and diagnostic leaves

- [ ] Implement `jsvalue.JSONTokens` and `jsvalue.JSONSyntaxError` helpers for JSON lexical decoding, JS number/string semantics and legacy-baseline diagnostics including UTF-16 offsets; require a complete document and reject malformed input. Preserve native-compatible UTF-8 read semantics without applying manifest error enhancement.
- Functions depended on: WP01 Error constructors; `encoding/json`, `unicode/utf16`. Source tests: TC-005; empty/`{` and exact TC-005 malformed bytes, plus trailing input and scalar lexical cases.
Depends: WP01

### WP03 — Ordered JSON value construction

- [ ] Implement `jsvalue.ParseJSON` and recursive value/object/array construction using the lexical helpers. Preserve null, booleans, numbers, strings, arrays, nested objects, duplicate-key overwrite slots and JS integer-index enumeration before insertion-ordered keys; return syntax Error as data on failure.
- Functions depended on: WP02 token and syntax helpers; F-001 `Object.Set/Keys` and value constructors. Source tests: TC-004–005; FR-003/005 six-field fixture, `null`, `false`, array, string, number, ordered numeric keys and falsy fields.
Depends: WP02

### WP04 — Loader and read-error adaptation

- [ ] Implement `layout.ReadErrorValue` and `layout.Loader.ParseJSON`: reject non-string inputs with the specified Error; synchronously read any string including `""`; return parsed value or compatible filesystem Error as data. Preserve specified code, syscall, path, errno and property order and never introduce manifest-parser properties.
- Functions depended on: WP01 Error and `ReadFile`, WP03 `ParseJSON`. Source tests: TC-004–007 exact fixtures; missing, denied-open, empty-path, malformed and direct null acceptance cases.
Depends: WP01, WP03

### WP05 — Conditional assignment and consumer boundary

- [ ] Implement `layout.Loader.Apply(path, existing)` using F-001 `Truthy`: truthy path replaces the prior value even with an Error or null; falsy/absent path does not read and retains existing value/absence. Test an injected recording consumer with the two unchanged FR-006 records and schema D, and direct format retention.
- Functions depended on: WP04 `Loader.ParseJSON`; F-001 `Truthy` and ordered value semantics. Source tests: TC-001–003 boundary contribution only; historical projections remain downstream. Also FR-001/006 collision, no-read and exact key order.
Depends: WP04

### WP06 — Executable composition and verification

- [ ] Extend `target/cmd/license-checker/main.go` `run` after F-001 parse/dispatch: construct the real loader with `localfs.OS.ReadFile`, call `Apply` once and return/use the actual typed boundary result. Command tests capture the same value and verify load before the future resolver, unchanged early exits and no scan I/O on terminal dispatch. Do not introduce a production fake consumer or fabricate output.
- [ ] Build and run the executable with a temporary file containing the SPEC's exact six-field `/audit/layout.json` content, passed via `--customPath`; assert no invented report or error output at this milestone. In command-level tests using the same `run`, assert its complete ordered typed layout and the FR-006 recording boundary; the executable intentionally does not print that intermediate value. Also run the F-001 worked `-vh --failOn MIT --onlyAllow ISC` example and verify exact help stderr, empty stdout and status 0.
- Functions depended on: WP05 `Apply`, F-001 `cli.Parse`, `cli.Dispatch`, `run` and process adapter. Source tests: TC-003 handoff contribution; TC-001–003 full historical record assertions deferred as above.
Depends: WP05

## Validation and Gates

- [ ] Cover every story and FR with table-driven tests; check exact values, JS key order, no-read branch, error identity/type/properties and no scan-error conversion.
- [ ] Exercise ENOENT and actual EACCES using an unprivileged process where the environment permits; if unavailable record the verification limitation, not a simulated permission test as actual evidence. Use injected read failures additionally for deterministic error adaptation.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`, then the built executable examples in WP06. Fixture paths may use temp-directory adapters; do not run the source.
- [ ] At F-004/F-007 integration, re-run the historical TC-001–003 assertions when their stated fixture exists; do not claim reconstructed historical `R` from synthetic records.
- [x] Rechecked workflow: no constitution or `.specify/extensions.yml` found; no before/after plan hooks. No repository setup or agent-context update scripts found (`scripts/record-reference.py` is not one). No additional design artifact is needed: the SPEC and architecture already specify the data and boundary; no external interface is introduced. No `TASKS.md` or target code created.
