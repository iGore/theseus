# Implementation Plan: CLI invocation, help and version (F-001)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md)  
**Input**: F-001; [architecture](../ARCHITECTURE.md), implementation order 1.

## Summary

Create the Go command composition root and implement the real early help/version stage. Help takes precedence and exits 0; version exits 1; both write only the specified stderr bytes before any scan or policy work. A narrow, temporary literal-spelling adapter feeds the guards until F-002 supplies the real parser. Do not simulate a scan or produce a success report for an unfinished pipeline.

## Progress Checklist

- [x] Planning scope confirmed against `SPEC.md`
- [x] Technical context filled with concrete decisions or `NEEDS CLARIFICATION`
- [x] Work packages derived from the assigned functionality scope
- [x] Dependencies and execution order documented
- [x] Validation approach captured
- [ ] Implement and verify the packages below

## Decision Log

- [x] Use `target/cmd/license-checker` for the process scaffold, adapter, `earlyExit`, `run`, and `main`; F-002 replaces the adapter, not the guard.
- [x] Test first with Go standard library, exact contract bytes and captured streams; no source installation, execution, or generated golden outputs.
- [x] The unfinished normal path is not a scanner or a success stub. Once the actual downstream pipeline exists, exercise TC-001's no-argument exit-0 predicate with a reproducible target-only fixture; this does not establish historical fixture parity.

## Open Questions

- [x] No open planning questions. Evidence limitation: the historical TC-001 installed graph is environment-specific and not specified in reproducible detail; the target-only predicate below is not a replay of that graph or a claim of historical parity.

## Technical Context

**Language/Version**: Go 1.27; module `theseus/license-checker`.  
**Primary Dependencies**: Go standard library only (`os`, `io`, `testing`, `os/exec`).  
**Storage**: no persistent writes in this stage.  
**Testing**: `go test` with table and subprocess tests; literal expected stderr bytes from the spec; controlled writers and temporary paths.  
**Target Platform**: Darwin arm64, local Unix filesystem.  
**Project Type**: CLI executable.  
**Performance Goals**: none specified; no invented threshold.  
**Constraints**: exact LF and whitespace, streams and statuses; no pre-guard scanning, policy or report writes; no source execution or automated source comparison.  
**Scale/Scope**: one command, no subcommands; F-001 guards only, full parsing and pipeline belong to later slices.

## Project Structure

### Documentation

```text
specs/cli-invocation/
├── SPEC.md
├── PLAN.md
└── TASKS.md    # later Task Decomposer output
```

### Source Code

```text
target/
├── go.mod
└── cmd/license-checker/
    ├── main.go
    └── main_test.go
```

**Structure Decision**: The architecture assigns F-001 to the command composition root. Keep its process boundary injectable for tests; `main` alone calls `os.Exit`. No public package, external dependency, temporary downstream package or fake scan.

## Work Packages

Tests precede implementation in each package. TC-001 is the only source test ID; early-exit tests are derived acceptance tests, not mislabelled source tests.

### WP1 — Literal early-output data

- [ ] Define `helpText` and `versionText` in `cmd/license-checker`, with an independent test fixture copied from SPEC's complete example, including the final `\n \n\n` and `25.0.1\n`. Test all bytes, option order and LF endings.
- Functions: constant data only; no function dependencies.
- Tests: SPEC US1/US2 and output contract; **TC-001: not applicable**.

Depends: none

### WP2 — Narrow initial input adapter

- [ ] Implement `literalEarlyFlags(args []string)` returning help/version booleans for literal `--help`, `-h`, `--version`, `-v` at the initial boundary. Test each spelling, both flag orders, options such as `--start /scan`, and a discarded positional before help. Do not implement or claim full nopt semantics; F-002 replaces this adapter and owns `--` termination and all parsing mechanics.
- Functions: `literalEarlyFlags`; calls no other function of this use case.
- Tests: SPEC US1 scenarios 1–3, US2 scenarios 1–3, US3 scenario 2 at adapter level; **TC-001: not applicable**.

Depends: none

### WP3 — Real early guard

- [ ] Implement `earlyExit` accepting parsed help/version flags and an injected stderr writer, returning whether it handled the invocation and the status. Help first emits `helpText`/0; otherwise version emits `versionText`/1; neither means continue. Test full bytes, precedence, no writes for neither, and no stdout or filesystem operations via the surrounding injected boundary. Keep output text as specified, including source spelling.
- Functions: `earlyExit`; depends on WP1 data, not the adapter; F-002 later supplies actual parsed flags.
- Tests: SPEC FR-002–005, US1/US2, SC-001; **TC-001: not applicable**.

Depends: WP1

### WP4 — Composition root and executable verification

- [ ] Create `target/go.mod`, `run` and `main` in `target/cmd/license-checker/main.go`. `run` obtains flags through `literalEarlyFlags`, calls `earlyExit` with actual stderr before any later stage, returns its status when handled, and leaves an explicit continuation insertion point for the real subsequent stages. `main` passes process arguments/streams and alone invokes `os.Exit`. No placeholder scanner, no fabricated empty result or normal-path success promise.
- [ ] Test `run` with captured stdout/stderr and side-effect sentinels, including conflicting policy flags, both guards, positional input and an `--out` path that must remain absent. Test that neither guard requests continuation without asserting a fabricated scan result. Preserve the command boundary so F-002 can replace the adapter and later owners can wire actual stages.
- [ ] Run `cd target && go test ./...` and `go build -o <temporary-path>/license-checker ./cmd/license-checker`; execute the built binary against SPEC's worked example `--start /scan --help`, asserting empty stdout, exact complete stderr including suffix, and exit 0. Also execute `--start /scan --version` and assert empty stdout, `25.0.1\n`, exit 1; exercise aliases and precedence. `/scan` contents are irrelevant to these early guards and need not be read.
- [ ] Once F-010 completes the real pipeline, run the built target with no arguments and streams discarded, cwd set to a temporary directory containing `package.json` with `{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}` and an empty `node_modules` directory. Assert exit status 0 as a reproducible target-only test of TC-001's predicate; do not represent the fixture as the historical installed graph.
- Functions: `run`, `main`; depend on `literalEarlyFlags`, `earlyExit` and OS process adapters.
- Tests: SPEC US1–US3 early-exit scenarios, FR-001–005, SC-001; TC-001 exit predicate exercised on the specified target-only fixture after F-010, with the historical replay limitation noted above.

Depends: WP2, WP3

## Validation and Gates

- [ ] Every derived early-exit acceptance scenario covers exact stderr, empty stdout, exit status, precedence and absence of report-file side effects; no filesystem reads or downstream policy/scan calls occur.
- [ ] After later parser wiring, repeat shorthand, discarded positional and `--` behavior under F-002's real parser; after later pipeline wiring, preserve early guard ordering.
- [ ] After F-010, execute the target-only no-argument TC-001 predicate fixture specified in WP4. Historical replay remains an evidence limitation, not a phase gate. No source CLI runs or source-comparison gate.
- [x] Constitution check: `/memory/constitution.md` absent. `.specify/extensions.yml` absent; no plan hooks to report. No repository-provided setup or agent-context update script found; `scripts/record-reference.py` is not such a script and is not run.
- [x] Architecture risk review: F-005 malformed-JSON full output and F-006 scenario-label discrepancy remain in architecture and are not F-001 implementation work; do not amend frozen Phase 1 artifacts.
