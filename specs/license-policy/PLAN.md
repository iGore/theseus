# Implementation Plan: License Policy and Early Failure (F-008)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Dependencies**: [F-002 plan](../flag-parsing/PLAN.md), [F-007 plan](../record-selection/PLAN.md).

## Summary

Implement CLI policy preflight, prepare the chosen semicolon-delimited list before resolution, and enforce it against F-007's ordered selection before callback completion. Preserve exact diagnostics, JavaScript matching and coercion, and the separate callback-error and fatal-error lanes. Do not implement reporting or delivery.

## Progress Checklist

- [x] Scope, technical context and predecessor interfaces checked.
- [x] Bottom-up work packages, dependencies and verification documented.
- [ ] Implement each function test-first and complete validation.

## Decision Log

- [x] Reuse F-002 `jsvalue` truthiness/coercion and `diag` console, F-007 selection outcome and `records.Table`, and F-005 namespaced error logger. No SPDX matching in policy.
- [x] `policy.New(console)`, `Preflight`, `Prepare`, and `Enforce` are internal boundaries; no domain function calls `os.Exit`. Return intentional rejection separately from categorized unchecked failure and callback error.
- [x] Direct `init` behavior is represented through internal stage inputs, not a Node ABI. Preserve failOn overwrite even when its resulting list is empty.
- [x] Until F-009/F-010 exist, test pass-through at the real wired command boundary; do not fabricate report output. The conflict worked example is executable now.

## Open Questions and Blockers

- [ ] **Blocked: historical replay of TC-001–TC-009**: the historic installed graph and runner are unavailable. Use explicit synthetic inputs to exercise the exact stated predicates and preserve the original policy strings, including COMPLETE; do not claim a historical replay, infer first offenders, or treat a stubbed exit as process termination.
- [ ] **Blocked: full successful executable report examples** until F-009/F-010 provide real rendering and delivery. Assert the F-008 selected callback value at the wired boundary now and complete report-byte checks when those stages exist.

## Technical Context

**Language/Version**: Go 1.27, module `theseus/license-checker`.  
**Primary Dependencies**: Go standard library; existing `internal/jsvalue`, `diag`, `records`, `selection`, and F-002 parser.  
**Storage**: ordered in-memory policy tokens and selected records; no policy-owned files.  
**Testing**: `testing`, captured streams, injected resolver/callback/debug hooks and `os/exec`; synthetic fixtures; no source installation, execution or comparison.  
**Target Platform**: Darwin arm64.  
**Project Type**: internal policy stage and CLI composition.  
**Performance Goals**: none specified.  
**Constraints**: preserve exact stderr/LF and status, stage order, JS value semantics, first violation and error lanes; no process exit inside policy, fabricated downstream report, or SPDX satisfaction.  
**Scale/Scope**: F-008 CLI preflight and direct-stage inputs; no numeric scale target specified.

## Project Structure

```text
specs/license-policy/{SPEC.md,PLAN.md,TASKS.md} # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go}
└── internal/
    ├── policy/     # preflight, preparation, enforcement
    ├── selection/  # existing outcome, separate callback and fatal errors
    ├── records/    # existing ordered Table
    ├── jsvalue/    # existing JS values, truthiness and coercion
    └── diag/       # existing console and namespaced debug
```

**Structure Decision**: Add only `internal/policy` and the three architecture-assigned wiring blocks to the existing composition root. Package helper names below define decomposition targets, not public CLI features.

## Work Packages

Write each function's tests first. TC identifiers refer to this SPEC; synthetic tests assert only the historical predicates, not unknown historical outputs. F-001–F-007 are prerequisites.

### WP1 — Token and matching primitives

- [ ] Implement `SplitPolicyTokens`, `DenyMatches`, and `AllowMatches`. Split only on semicolons, JS-trim and drop empty tokens; retain commas. Deny compares a whole value strictly to a string token; allow uses JS string substring or array exact-element `indexOf`. Reuse F-002 JS operations and preserve fatal category/operation for unsupported inputs.
- Tests: token prerequisites for **TC-002–TC-009**; `" ; MIT ; ; ISC "`, `"MIT,ISC"`, array versus string, expression substring and no SPDX interpretation.

Depends: none

### WP2 — Exact policy diagnostics

- [ ] Implement `ConflictDiagnostic`, `CommaWarning`, `DenyDiagnostic`, and `AllowDiagnostic` as side-effect-free formatting helpers. Use JS whole-value interpolation, including comma-joined arrays and literal unescaped quotes; preserve exact spelling, flag casing and one LF.
- Tests: **TC-003** warning substring; SPEC exact conflict, both warnings, rejection lines, array coercion and quote cases.

Depends: none

### WP3 — CLI preflight

- [ ] Implement `New` and `Preflight` using F-002 tagged parsed values and injected console. After F-001 help/version, reject two truthy options before any warning or scan; otherwise warn once for a comma in the selected truthy CLI string and continue without splitting it.
- Functions depend on WP2 diagnostic helpers and predecessor `jsvalue.Truthy`/console.
- Tests: **TC-003**; conflict, empty-string option, warning/no warning and help/version precedence at command boundary.

Depends: WP2

### WP4 — Chosen policy preparation

- [ ] Implement `Prepare`: initialize both lists empty, choose truthy onlyAllow then independently overwrite with truthy failOn, tokenize only the chosen value before resolver. An empty resulting list does not restore overwritten allow tokens; a truthy non-string lacking callable `split` yields a synchronous categorized TypeError with source operation/message, before resolver and callback, not a Go panic.
- Functions depend on WP1 `SplitPolicyTokens` and predecessor JS truthiness.
- Tests: **TC-002, TC-004–TC-009** preparation prerequisites; absent, empty, whitespace/semicolon, comma, collision and `failOn:42` with resolver/callback spies.

Depends: WP1

### WP5 — Ordered enforcement and completion

- [ ] Implement `Enforce` and `CompletePolicy`: traverse the F-007 ordered table, invoke WP1 matchers, stop at first rejection with WP2 diagnostic and no callback/report. On success retain the original table, fields, order and callback error; debug-log a truthy error before completion and pass `(err || null, restricted)`. Keep F-007 fatal errors distinct and never enter enforcement on them.
- Tests: **TC-001–TC-002 and TC-004–TC-009** predicates with explicitly synthetic records; include COMPLETE exactly as SPEC, stubbed-exit assertions without assuming termination, first offender, arrays, excluded/empty selection, full 13-record pass, callback error/debug and callback suppression. Additional precise controlled examples cover both deny and allow.

Depends: WP1, WP2, WP4

### WP6 — Wiring and executable verification

- [ ] Add `preflightPolicy`, `preparePolicy`, and `enforcePolicy` in `target/cmd/license-checker/main.go` and update `run`: preflight after help/version; scan log then custom format load then prepare before `resolveGraph`; enforce after `selectRecords` and before callback debug/completion. Use real parser values, policy instance, logger and F-007 outcome; map intentional rejection and categorized fatal failure to status 1 at the command boundary.
- [ ] Command tests exercise the wired `/scan` policy examples: MIT deny selects app after alpha, MIT allow fails at deep, comma warning precedes alpha failure, filtered app with literal comma passes unchanged, and callback/error/first-violation order. Assert exact policy streams, suppressed callbacks and resolver invocation ordering. Assert help/version wins over conflict.
- [ ] Run `cd target && go test ./...`, build `go build -o <temporary-path>/license-checker ./cmd/license-checker`, then run the built executable with the SPEC conflict example `--failOn MIT --onlyAllow ISC`; assert empty stdout, exact conflict stderr with one LF, status 1 and no scan. Run help with both flags and assert F-001 help precedence. No source execution.
- [ ] Once F-009/F-010 are available, verify the SPEC warning/pass and empty-allow complete executable JSON bytes, stderr and status with the realistic fixture; do not add a fake renderer or sink here.
- Functions: the three named wiring blocks and updated `run`, calling WP3–WP5 and existing stages. Tests: **TC-001–TC-009** as available with historical replay blocker above, plus all SPEC controlled scenarios.

Depends: WP3, WP4, WP5

## Validation and Gates

- [ ] Cover FR-001–FR-007, exact diagnostics and all controlled examples; verify only selected records can violate policy, no callback/report follows rejection, and successful pass-through preserves the whole table and callback error.
- [ ] Maintain clear distinction between synthetic source-test predicates and unavailable historic replay; never run the source or generate source goldens.
- [x] `/memory/constitution.md` and `.specify/extensions.yml` are absent; no plan hooks. Predecessor repository checks found no applicable setup or agent-context update scripts.
- [x] Post-design gate: SPEC and architecture define the internal data and interfaces, so no additional design artifact is needed. Historical replay and final successful report verification remain blocked as stated.
