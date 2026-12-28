# Implementation Plan: Enforce license policy

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: F-006; dependencies [F-001 plan](../cli-invocation/PLAN.md) and [F-005 plan](../result-selection/PLAN.md).

## Summary

Prepare the selected semicolon-delimited policy before resolver I/O, then check F-005's ordered restricted records before callback delivery. Preserve source JS matching and coercion, first-failure diagnostics and fatal unchecked-indexOf behavior. Pass the original records and pending error unchanged when no policy terminates; reporting belongs to F-007.

## Progress Checklist

- [x] Scope confirmed against all stories, FR-001–008 and dependency plans.
- [x] Technical context and decisions recorded.
- [x] Bottom-up work packages, dependencies, test mappings and executable verification documented.
- [ ] Decompose into test-first function tasks and implement.

## Decision Log

- [x] Reuse F-001 `cli.Options`, shared `jsvalue` compatibility operations and F-005 `records.Set`, `selection.Result` and `selection.Deliver`; do not recreate parsing, selection or delivery.
- [x] `policy.Prepare(failOn, onlyAllow)` selects failOn last when both are truthy; retain separate ordered token lists. `Lists.Check` returns pass, refusal or fatal error, without performing I/O.
- [x] The composition root prepares after layout and before resolver I/O, checks after selection and before `Deliver`, and emits only the applicable source-determined fatal/refusal line.
- [x] Use documented assertion-preserving synthetic fixtures for historical R; do not claim its unknown installed bytes were recovered.

## Open Questions

- [x] No unresolved policy-rule blocker for specified inputs. Historical fixture bytes remain incomplete; TC-001–008 use assertion-preserving equivalents.
- [ ] F-007 owns subsequent successful report output; do not manufacture a report at this milestone.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: Go standard library and existing `cli`, `jsvalue`, `records`, `selection` and command wiring; no SPDX or report dependency in policy.  
**Storage**: invocation-local lists and records; prior stages own filesystem access.  
**Testing**: test-first `testing`, deterministic fixtures and command `run` seam; target-only `os/exec`; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`.  
**Target Platform**: Darwin arm64, POSIX; specified modern-V8 fatal diagnostic baseline.  
**Project Type**: native Go CLI, module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: preserve exact ordered behavior, streams and status; no Node, source execution, source installation, source-generated goldens or invented reports.  
**Scale/Scope**: one local scan's restricted record set; policy only, no successful report serialization.

## Project Structure

```text
specs/license-policy/
├── SPEC.md
├── PLAN.md
└── TASKS.md                       # later Task Decomposer output
target/
├── cmd/license-checker/main.go    # extend existing run
└── internal/
    ├── policy/                    # list preparation and check
    ├── jsvalue/                   # reuse/extend JS compatibility leaves
    ├── records/                   # F-004 ordered record set
    ├── selection/                 # F-005 result and delivery
    └── cli/                       # F-001 normalized policy options
```

**Structure Decision**: Follow architecture and dependency plans; named helpers below are implementation seams, not additional user-facing interfaces. Existing shared functions are reused and extended only where their current contracts lack required behavior.

## Work Packages

Each package is test-first; source test identifiers refer to this SPEC. “Indirect” means the source assertion is exercised at a higher seam. Worked examples supplement, rather than replace, source tests.

### WP01 — Token preparation leaves

- [ ] Implement `policy.SplitTokens` with semicolon splitting, JS-compatible trim, empty-token removal and duplicate/order preservation; commas are literal. Use the existing JS trim primitive if available, extending it if necessary.
- Functions depended on: existing `jsvalue` trim if present, otherwise standard primitives with JS whitespace semantics. Source tests: TC-002–008 indirectly; FR-001/008 examples for `" MIT ;; ISC ;MIT "`, `" ; "` and `"MIT,ISC"`.
Depends: none

### WP02 — Matching and interpolation leaves

- [ ] Reuse or extend `jsvalue.StrictEqual`, `jsvalue.IndexOf` and `jsvalue.ToString` for policy's string substring, exact array-element membership, whole-value strict equality and JS array comma-joining, retaining ANSI bytes. Invalid `licenses.indexOf` receiver must return the specified typed fatal diagnostic, not panic.
- Functions depended on: F-001 `jsvalue` primitives and F-005 `jsvalue.IndexOf`; no selection or policy orchestration. Source tests: TC-003–008 indirectly; FR-002/003/006 scalar, array, numeric and colored examples.
Depends: none

### WP03 — Policy list selection

- [ ] Implement `policy.Prepare` and `policy.Lists`: start empty, select truthy onlyAllow then overwrite selection with truthy failOn, tokenize only the selected string. Cover false/empty, whitespace-only and both-truthy direct calls.
- Functions depended on: WP01 `SplitTokens`, F-001 option values/truthiness. Source tests: TC-002–008 indirectly; FR-001/008 and algorithm rules 1–2.
Depends: WP01

### WP04 — Per-record decision

- [ ] Implement `policy.CheckRecord` and refusal diagnostic construction: check whole license value against fail tokens by strict equality; otherwise invoke `licenses.indexOf` for every allow token, even after an earlier match. Return first refusal or fatal separately; use JS coercion for diagnostic interpolation.
- Functions depended on: WP02 `StrictEqual`, `IndexOf`, `ToString`; prepared `Lists` from WP03. Source tests: TC-003–008 indirectly; FR-002–004/006, case-sensitive scalar/array, ANSI, numeric and first-failure examples.
Depends: WP02, WP03

### WP05 — Ordered policy boundary

- [ ] Implement `policy.Lists.Check`: enumerate existing restricted-set keys without re-sorting or mutating records; stop at first refusal or fatal, otherwise return pass. Empty set and empty lists do no checks. Keep callback error and record identity with the caller rather than replacing either.
- Functions depended on: WP04 `CheckRecord`, F-004 `records.Set` enumeration and F-005 `selection.Result`. Source tests: TC-003–008 using explicitly named assertion-preserving fixtures; FR-004/005/007, both fixture failures, selection restriction, pending error precedence and pass-through identity.
Depends: WP04

### WP06 — Executable composition and verification

- [ ] Extend `target/cmd/license-checker/main.go` `run`: call `policy.Prepare(options.FailOn, options.OnlyAllow)` immediately after layout and before resolver I/O; after `Select`, call `Lists.Check` before `selection.Deliver`. For refusal or fatal, write the exact LF-terminated diagnostic to stderr, exit 1, and skip delivery and sinks; preserve earlier debug/warning writes. On pass deliver the original pair once. Retain the existing typed command-test seam; no fake report or fixture flag.
- [ ] Build and run the target executable on SPEC's realistic fixture with `--no-color --json --relativeLicensePath --customPath /audit/layout.json --failOn ISC` (adapt absolute fixture paths in test setup): assert empty stdout, `Found license defined by the --failOn flag: "ISC". Exiting.\n` on stderr and exit 1. Also run `--onlyAllow ISC` and numeric `i@1.0.0` variant with `--onlyAllow MIT`, asserting exact SPEC stderr/status, no callback or output file. Use the same `run` wiring to verify passing identity and empty policy; successful report bytes await F-007.
- Functions depended on: WP03 `Prepare`, WP05 `Check`, F-001 `Parse`/`Dispatch`, F-002 `Apply`, F-004 resolver/assembler and F-005 `Select`/`Deliver`. Source tests: TC-001–002 executable with assertion-preserving fixtures; TC-003–008 at the cooperating callback seam, respecting historical stubbed-exit assertions without changing real termination.
Depends: WP03, WP05

## Validation and Gates

- [ ] Rebuild TC-001–008 at stated assertion strength using cooperating dependencies and explicitly documented fixture equivalents. Do not equate historical R with the realistic fixture or emulate stubbed `process.exit` as normal production continuation.
- [ ] Cover every story and ordered rule: duplicate/empty tokens, collision precedence, scalar/array/number, later-token evaluation, color bytes, restrictions, first record, empty map, callback error identity and earlier warnings; assert no logging/delivery on refusal or fatal.
- [ ] Check complete failure streams, exit status and absence of sink creation; preserve F-001 early exits and test preparation ordering before resolver I/O.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`, then the built target executable examples in WP06. No source-system execution or parity capture.
- [x] Workflow recheck: no `.specify/extensions.yml` or `/memory/constitution.md` found; dependency plans report no repository setup or agent-context update scripts. No hooks to surface. Existing artifacts supply the necessary contracts; no additional design artifact is needed. No `TASKS.md` or target code created.
