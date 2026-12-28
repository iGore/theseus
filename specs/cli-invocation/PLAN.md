# Implementation Plan: CLI invocation and argument parsing

**Date**: 2026-12-28 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Input**: F-001, the first architecture milestone.

## Summary

Reimplement the specified nopt-compatible CLI, defaults, early dispatch, debug tracing and independently cached terminal capabilities in Go. Hand ordered normalized options to the next real stage; do not fabricate scan output. The precise parsing, diagnostics and capability tables in the specification are normative.

## Progress Checklist

- [x] Planning scope confirmed against all three stories and FR-001–FR-011.
- [x] Technical context and architecture decisions recorded.
- [x] Bottom-up work packages, dependencies and source-test mapping documented.
- [x] Validation and milestone limitations documented.
- [ ] Implement and verify the packages below; task decomposition follows separately.

## Decision Log

- [x] F-001 is first: no prior use-case plan or stage dependency exists.
- [x] Use ordered JS-compatible values for unknown options and default color; represent unlimited direct depth explicitly, not as a large integer.
- [x] Capture source-shaped argv, environment presence, home, cwd, TTYs and capabilities once; parser color and Chalk state remain independent.
- [x] Port architecture-designated dependency paths through CodeGraphContext, retaining attribution and covering reachable inputs; never execute or install the source.
- [x] Preserve debug call arguments and ordering separately from host-dependent native inspection layout; the specification's exact enabled-help sample is the selected baseline.

## Open Questions

- [x] No unresolved planning blocker. The specification does not establish a full realistic enabled-debug byte trace; test structured events without claiming that evidence.
- [ ] TC-001's normal scan status and TC-002's complete scan behavior require downstream F-004–F-007; verify their source assertions at full integration, not by inserting a fake scan.

## Technical Context

**Language/Version**: Go, workspace toolchain observed 1.27.5.  
**Primary Dependencies**: Go standard library; locally reimplement architecture-assigned nopt, abbrev, osenv/os-homedir, supports-color, has-flag, Chalk and reached ANSI styles.  
**Storage**: local filesystem for process cwd/home and later stages; F-001 performs no scan I/O.  
**Testing**: test-first `testing`, command-level `run` and `os/exec`; `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker`.  
**Target Platform**: Darwin arm64, POSIX semantics, per-FD ioctl TTY.  
**Project Type**: native Go CLI, module `theseus/license-checker`.  
**Performance Goals**: none specified.  
**Constraints**: exact specified streams, statuses and ordering; no Node runtime, external CLI framework, source execution or source-generated goldens.  
**Scale/Scope**: one CLI stage; later stages own scanning and normal reports.

## Project Structure

```text
specs/cli-invocation/
├── SPEC.md
├── PLAN.md
└── TASKS.md                       # later Task Decomposer output
target/
├── go.mod
├── cmd/license-checker/main.go
└── internal/
    ├── cli/                       # options, parsing, defaults, dispatch
    ├── jsvalue/                   # ordered JS values and needed coercions
    ├── console/                   # compatible debug formatting and writes
    ├── termstyle/                 # raw-argv capability and Chalk state
    └── localfs/                   # process/POSIX adapter as needed
```

**Structure Decision**: Use the architecture's concrete package boundaries. Function names below specify implementation seams, not additional user-facing APIs. Add only F-001-required shared primitives; later slices extend them.

## Work Packages

Each package is test-first: write function tests before implementation, then preserve them while wiring. “Source tests: none” means the SPEC's numbered source tests exercise higher-level functions; verify the cited FR examples independently.

### WP01 — Ordered values and primitive coercions

- [ ] Implement `jsvalue.Value`, `Object.Set/Get/Delete/Keys`, `Truthy`, `ToString` and equality/conversion helpers needed by F-001; preserve undefined/null and insertion/enumeration order.
- Functions depended on: standard library only. Source tests: none; FR-003/004 examples for unknown values, missing vs false and ordering.
Depends: none

### WP02 — Raw flag and capability leaves

- [ ] Implement `termstyle.HasFlag`, environment-presence lookup, decimal force parsing and `ForceColor`; respect literal `--`, negative precedence and empty environment values.
- Functions depended on: standard library only. Source tests: none; FR-010 flag and FORCE_COLOR examples.
Depends: none

### WP03 — Capability and Chalk snapshot

- [ ] Implement `termstyle.Level`, `Capability` and `NewState`, independently for stdout/stderr using every ordered SPEC capability row; retain level and enabled state. Implement reached Chalk style wrapping and close/reopen primitives for consumers without changing parsed options.
- Functions depended on: WP02 `HasFlag`, `ForceColor`. Source tests: TC-003, TC-004, TC-007–TC-010 indirectly; FR-010 capability matrix including TeamCity and `---`.
Depends: WP02

### WP04 — Parser lookup and home leaves

- [ ] Implement `cli.Abbreviations`, `ResolveShorthand` and memoized `Home`/`ResolvePath`; cover sorted unique prefixes, clusters, exact known names, POSIX home fallback and path resolution.
- Functions depended on: standard library; indexed dependency paths per architecture. Source tests: none; FR-003/011 prefix, home and path cases.
Depends: none

### WP05 — Diagnostic rendering

- [ ] Implement `console.Format`, `Console.Error` and `cli.DebugEnabled`/debug event sink for the relevant JS inspection and format substitutions, undefined/function/path representations, ordered writes and full argv. Separate structured call capture from rendering.
- Functions depended on: WP01 ordered values. Source tests: none; FR-009 help trace and all documented debug sites.
Depends: WP01

### WP06 — Nopt value validation

- [ ] Implement `cli.ValidateValue` and `CleanValues`: string trimming/coercion, known Boolean and path validation, unknown literals and repeated arrays, object-descriptor rejection, deletion, and per-key ordered diagnostic events. Cover all reached nopt validator branches, not just examples.
- Functions depended on: WP01 value operations, WP04 home/path, WP05 debug sink. Source tests: none; FR-003 edge cases, FR-009 validation events.
Depends: WP01, WP04, WP05

### WP07 — Token parsing and clean boundary

- [ ] Implement `cli.ParseRaw`, token/negation handling and `cli.Clean`: split equals, short expansion, repeated case-insensitive `no-`, known/unknown consumption and repetitions, terminators, positional remainder and raw `argv` metadata including original/cooked and optional `has` seam. Remove metadata at the clean boundary; emit debug events in SPEC order.
- Functions depended on: WP04 lookup, WP05 debug, WP06 cleaning. Source tests: none; FR-001–003, FR-008/009/011 and realistic full-argv fixture.
Depends: WP04, WP05, WP06

### WP08 — Defaults and typed options

- [ ] Implement `cli.Defaults` and ordered `Options` accessors: detected capability object or false, output-format color suppression, cwd start, relative path Boolean and explicit zero/unlimited direct depth; preserve unknowns.
- Functions depended on: WP01 values, WP03 capability, WP07 clean boundary for undefined-input path. Source tests: TC-003–TC-010 exactly, plus FR-004's stronger color assertions and realistic insertion order.
Depends: WP01, WP03, WP07

### WP09 — Dispatch and early output

- [ ] Implement `cli.Dispatch`, help/version byte constants and policy warning/conflict checks: help before version before conflict before warning; unchanged policy values on continuation, no scan on terminal result.
- Functions depended on: WP01 truthiness, WP08 options, WP05 stream output. Source tests: TC-002 warning contribution; FR-005/006 exact bytes, statuses and empty-value cases.
Depends: WP01, WP05, WP08

### WP10 — Executable composition and verification

- [ ] Create `target/cmd/license-checker/main.go`, `main` and testable `run`; implement real process adapter and minimal `localfs.OS`, logical two-slot argv, startup capability snapshot, `cli.Parse`/defaults and `cli.Dispatch`. Expose the real normalized handoff to command tests; no production fake scan, invented report or placeholder stage. `main` owns exit.
- [ ] Build target executable and run SPEC worked examples: `-vh --failOn MIT --onlyAllow ISC` must yield exact help on stderr, empty stdout and status 0; also version/conflict and `DEBUG_NOPT=0 --help` with selected trace baseline. Assert realistic options and warning continuation using the `run` handoff seam, not an imaginary executable report.
- Functions depended on: WP03 state, WP07 parser, WP08 defaults, WP09 dispatch. Source tests: TC-002 warning at handoff; TC-003–TC-010 through defaults; TC-001 and complete TC-002 deferred to real full scan as above.
Depends: WP03, WP07, WP08, WP09

## Validation and Gates

- [ ] Map every FR and story to package tests, including no extra keys, unknown arrays, debug enabled/disabled, home memoization, parsed color versus cached per-stream capabilities and full capability precedence.
- [ ] Test help suffix and all early-exit streams byte-for-byte; verify warning precedes handoff, preserves input, and incurs no early scan I/O.
- [ ] From `target/`, run `go test ./...`, `go test -race ./...`, and `go build ./cmd/license-checker`; run the built Go executable as in WP10. No source-system execution or parity capture.
- [ ] Carry TC-001 and full scan continuation to the architecture's F-007 integration gate; do not claim a completed scan in F-001.
- [x] No `.specify/extensions.yml`, `/memory/constitution.md`, or repository setup/agent-context update script was found; no hooks or such scripts to run. Repository workflow gates rechecked: artifact remains under `specs/`, no target code or `TASKS.md` created.
