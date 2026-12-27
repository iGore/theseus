# Implementation Plan: Flag parsing and defaults (F-002)

**Date**: 2026-12-27 | **Spec**: [SPEC.md](SPEC.md)  
**Input**: F-002; [architecture](../ARCHITECTURE.md); [F-001 plan](../cli-invocation/PLAN.md).

## Summary

Implement the fixed-descriptor nopt/abbrev-compatible parser, metadata, defaults, color capability and parser diagnostics. Replace F-001's temporary literal adapter before its existing `earlyExit`; do not implement scanning or fabricate a normal-path result.

## Progress Checklist

- [x] Scope confirmed against SPEC and predecessor plan
- [x] Technical context and package decisions recorded
- [x] Bottom-up work packages, dependencies and validation documented
- [ ] Implement and verify work packages test-first

## Decision Log

- [x] Reuse F-001's `run`, `main`, `earlyExit`, help/version text and command boundary; replace only `literalEarlyFlags`.
- [x] Port only reachable fixed-descriptor dependency behavior, with ordered JS values and injectable process inputs; no Go CLI framework or JS runtime.
- [x] Keep `Infinity` numeric, absent distinct from undefined, capability as its original value, and metadata out of parsed options.
- [x] Source TC-001 and TC-010 are the same cross-stage test; do not strengthen its assertions or invent historical runner inputs.

## Open Questions

- [ ] **Blocked: TC-001/TC-010 whole-test verification** requires F-003 initialization, later record stages and an appropriate historical graph/runner environment. Verify F-002's deterministic `/fixture` parse reconstruction now; do not claim the whole source test passed or infer historical argv, cwd or capability.

## Technical Context

**Language/Version**: Go 1.27, module `theseus/license-checker`.  
**Primary Dependencies**: standard library; reimplement nopt 4.0.3, abbrev 1.1.1, osenv/os-homedir and reachable Chalk/supports-color behavior as assigned by architecture.  
**Storage**: invocation data in memory; no report or file writes.  
**Testing**: `testing`, captured streams, controlled cwd/home/env/TTY and `os/exec`; no original system execution or automated source comparison.  
**Target Platform**: Darwin arm64, Unix paths; named Node console profile is a controlled formatting test, not a Node execution requirement.  
**Project Type**: CLI and internal libraries.  
**Performance Goals**: none specified.  
**Constraints**: exact ordered parsing, stream and diagnostic contracts; no early scans; no cross-platform gate beyond target platform.  
**Scale/Scope**: fixed application descriptors, unknown options and parser helper APIs; no generic nopt descriptor APIs.

## Project Structure

```text
specs/flag-parsing/{SPEC.md,PLAN.md,TASKS.md}  # TASKS.md later
target/
├── cmd/license-checker/{main.go,main_test.go} # F-001, amended here
└── internal/
    ├── jsvalue/  # ordered JS-compatible values and operations
    ├── diag/     # console formatting and injected streams
    ├── ansi/     # capability snapshot and styling
    └── argv/     # parser and helper operations
```

**Structure Decision**: Use the architecture's concrete internal packages and F-001 composition root. Consumers receive their own option structs and narrow styling capability, not a parser dependency. Package-internal helper names below define the intended decomposition; keep functions small and tests adjacent.

## Work Packages

Write tests before each function. All references to worked traces and acceptance scenarios are in F-002 SPEC; TC labels below are source tests, not names invented for derived tests.

### WP1 — Value and object primitives

- [ ] Implement `NewValue`, `Truthy`, `ToString`, `Get`, `Set`, `Delete`, `OwnKeys`, and `CompareUTF16` in `jsvalue`; model undefined/absent, null, booleans, numbers including Infinity, strings, arrays, ordered objects, identity and applicable prototype/special-property behavior. Preserve JS index-key ordering and overwrite/delete semantics.
- Functions depend on no other F-002 work package; split tests by primitive, including coercion and ordering.
- Tests: FR-001/004 and cleanup/default contract; **TC-002–TC-009** value semantics.

Depends: none

### WP2 — Abbreviations and lexical helpers

- [ ] Implement `BuildAbbreviations`, `SplitEquals`, `IsTerminator`, `StripNegations`, and `ResolveShorthand` in `argv`, including prefix ambiguity, exact-name priority, composed `h`/`v` and `hadEq` reset after expansion. Use fixed descriptor names and case rules from SPEC.
- Functions: lexical helpers are leaves; shorthand uses abbreviation table. Test all shortest prefixes and ambiguous `p`, `cs`, `excludeP`, plus `-hv=false`, `--no-v` and casing.
- Tests: FR-001–002, raw traces; **TC-001–TC-010: not directly applicable**.

Depends: none

### WP3 — Capability and diagnostics primitives

- [ ] Implement `HasFlag`, `DetectLevel`, `New` and reached styling operations in `ansi`, including ordered raw-argv/env/TTY capability detection and independent capability versus option gates. Implement Darwin TTY adapter at the command boundary; use injectable terminal inputs in tests. Preserve nested style reopening for later consumers.
- [ ] Implement `NewConsole`, `Format` and `Error` in `diag` with specified console argument formatting and injectable writers/profile; implement parser debug activation snapshot for truthy `DEBUG_NOPT`/`NOPT_DEBUG`, including `"0"`.
- Functions: capability detection builds on `HasFlag`; console emission builds on `Format`. Use architecture and ANALYSIS Chalk/console contracts, including enabled capability object and named shallow-console exact bytes.
- Tests: FR-004/007, US3 scenario 6; **TC-002–TC-003** capability equality.

Depends: WP1

### WP4 — Validation and path conversion

- [ ] Implement `Home`, `ResolvePath`, `ValidateString`, `ValidateBoolean`, `ValidatePath`, `ValidateCustomFormat`, and `CleanValues`. Use injected cwd and memoized native home/fallback; preserve source cleanup order, trimming, literal conversion, rejection and original array shape. Implement unknown types, actual null versus string, path true rejection and JS coercion; use diagnostic calls in the specified order.
- Functions: validators depend on `ResolvePath`/`Home` and value operations; `CleanValues` invokes validators and console debug.
- Tests: FR-001/005/007; SPEC raw traces for paths, repeated unknowns, invalid final path, `customFormat`, consumed values and equals; **TC-001/TC-010** parsed customPath portion.

Depends: WP1, WP3

### WP5 — Token pass and raw metadata

- [ ] Implement and test `NewParser(cwd, homeLookup, capability, parserDebug)` in `argv`: retain the supplied invocation dependencies for raw parsing, defaults and diagnostics without reading the filesystem, emitting output or parsing arguments during construction. Verify separate parser instances retain their own injected inputs and debug snapshot.
- [ ] Implement `ParseTokens`, `Raw`, and `ArgvString`: ignore two prefix slots, retain original/cooked/remain, handle positionals, terminators, aliases, negations, repeated known versus unknown names and all lookahead branches; attach enumerable metadata and nonenumerable `toString` behavior. Use `CleanValues` after token pass and preserve parser debug call sequence.
- Functions: `NewParser` captures WP3/WP4 dependencies; `ParseTokens` uses WP2 and value helpers; `Raw` invokes token pass and cleanup; `ArgvString` quotes original tokens as specified.
- Tests: FR-001–003/007; every worked raw trace, including `--out --json`, `--x=--`, `-hv=false`, `--json=0` and case-sensitive unknown keys; **TC-001/TC-010** deterministic runner-tail reconstruction.

Depends: WP1, WP2, WP3, WP4

### WP6 — Wrappers, presence and defaults

- [ ] Implement `Clean`, `Has`, `Defaults`, and `Parse`. `Has` always inspects process argv cooked tokens even when consumed or after terminator; `Defaults(undefined)` first cleans process argv, while supplied objects mutate in place. Apply color, format overrides, start, relative path and direct rules in exact order.
- Functions: `Clean`/`Has` use `Raw`; `Defaults` uses `Clean` when undefined, JS truthiness and capability; `Parse` composes `Clean` and `Defaults`.
- Tests: **TC-002–TC-009** exactly as stated, plus stronger independent SPEC scenarios for JSON/Markdown/CSV versus summary; **TC-001/TC-010** deterministic parse portion. Test process argv versus explicit empty vector, insertion order, absence, Infinity and `has` consumed/negated/abbreviated cases.

Depends: WP1, WP3, WP5

### WP7 — Command wiring and executable verification

- [ ] Implement `parseInvocation` in `target/cmd/license-checker/main.go`; construct `ansi.New`, `diag.NewConsole`, and `argv.NewParser` from injected cwd, home, env, streams and TTY, map Go argv to `["go-runtime", executable, os.Args[1:]...]`, then call `Parse` before F-001 `earlyExit`. Replace `literalEarlyFlags`, retain help-before-version and insertion point for later real stages. No scan or fake success report.
- [ ] Test wired parsed options directly in command tests, including SPEC `/scan` realistic vector and `--no-json false`; verify debug-off silence and named debug-on profile. Test help/version aliases, negation, consumed tokens and terminator behavior against F-001 guard.
- [ ] Run `cd target && go test ./...` and build `./cmd/license-checker` to a temporary path. Execute the built target with the SPEC US3 worked raw vector `-hv=false pos --- --json`: assert F-001 exact help stderr, empty stdout and status 0; this exercises shorthand, explicit false and terminator without needing downstream stages. Also verify `--no-h --version` yields F-001 version stderr and status 1. Do not execute the source.
- Functions: `parseInvocation`, updated `run`/`main`; use F-001 `earlyExit`, WP3 capability/console and WP6 `Parse`.
- Tests: FR-001–007, US1–US3, SC-001–002; **TC-001/TC-010 whole-test blocked** as above; **TC-002–TC-009** verified in WP6.

Depends: WP3, WP6

## Validation and Gates

- [ ] Every raw trace, all five defaults, metadata/toString, exact named debug profile and source test assertions covered; test-first and no source installation/run.
- [ ] Preserve architecture's no-probe/no-fake-downstream rule; executable early exit proves real wiring, command tests inspect stage outputs until actual downstream stages exist.
- [x] Constitution `/memory/constitution.md` and `.specify/extensions.yml` absent; no plan hooks. No `.specify/scripts` setup or context-update scripts found; F-001's repository check also identified none. No setup script run.
- [x] Post-design gate: no separate design artifact needed for this bounded internal interface; F-002 contract and architecture define it. The historical cross-stage test blocker remains explicitly recorded, not guessed.
