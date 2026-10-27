# Implementation Plan: Diagnostics, Debug Logging and Error Boundaries (F-008)

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md)  
**Input**: `specs/diagnostics-debug-errors/SPEC.md`; mandatory shared [ARCHITECTURE.md](../ARCHITECTURE.md), §§2–4 and Composition Root.

## Summary

Implement the Go diagnostic sink, error inspection and complete selected debug-control port, preserving warning, callback-with-data, policy-stop and fatal boundaries. The sink owns fixed formatting; the existing stage owners own decisions and timing. Acceptance is **static-compat-v1**, not historical parity: immutable source-derived diagnostic fixtures are exact byte/status oracles at declared seams; variable runtime presentation is structurally compatible. No source installation or execution, new fixture authoring, or expectation generation from target output.

## Progress Checklist

- [x] Scope confirmed against F-008 FR-001–009, OC-01–08 and SC-001–004.
- [x] Technical context and acceptance profile fixed by shared architecture.
- [x] Work packages, dependencies, stage ownership and validation defined below.
- [x] Repository gates and planning documentation checked.
- [x] WP-01 typed failures and diagnostic contracts implemented.
- [x] WP-02 fixed events and error inspection implemented (owning-stage continuation/deduplication verification remains WP-04).
- [x] WP-03 debug selectors, presentation and controls implemented.
- [x] WP-04 owning-stage integration and timing verified.
- [x] WP-05 exact fixtures and structural matrix passing.
- [x] F-001 integrated executable acceptance and technical evidence complete for F008; independent F003 profile obligations remain open.

Planning checkmarks record decisions only, not implementation/test PASS.

Bounded Builder update 2026-10-26: WP-01–03 leaf implementation/test evidence is
in BUILD.md. WP-04/05 and integrated executable acceptance remain incomplete;
no CLI/coordinator/policy/delivery replacement was introduced. Repository-wide
test/race runs expose two existing F-002 args test failures; vet/build pass.

## Decision Log

- [x] Use `target/internal/diagnostic` (singular), not deleted legacy diagnostics packages. F-008 owns `target/model/errors.go` and diagnostic contracts; never restore staged target deletions.
- [x] Use stdlib errors/io/context and consumer-owned interfaces. Expected IO/type failures return typed terminal errors, not panics or recoverable callback replacements.
- [x] `PolicyExit{Code:1, Emitted:true}` maps source process termination to a Go terminal return for callable consumers. Only F-001 main calls `os.Exit`; CLI does not duplicate policy output.
- [x] F-003 alone owns pending resolver error, empty-map replacement and completion; F-005 owns policy decisions and preparation; F-007 owns export continuation/partial effects; F-001 owns CLI composition and final exit mapping.
- [x] Debug log stdout remains active with JSON and file/export destinations. Ordinary/error/debug-error diagnostics remain stderr; no report-file diagnostic appending.
- [x] Implement full documented `debug@3.1.0` selector/control behavior internally, without Node or a Go logging framework. Do not substitute Go default logger or pretend to reproduce Node stacks.
- [x] All planning evidence is inline here; user permits only this PLAN.md, not research/data-model/quickstart/contracts files.

## Open Questions

None blocking. B-001 authentication is expressly waived, not resolved; B-002 selects a profile, not recovered historical provenance. If required selected-rule documentation cannot be retrieved during implementation, report that implementation blocker instead of narrowing functionality or inventing byte expectations.

## Technical Context

**Language/Version**: Go; module `theseus.local/licensechecker`, `go 1.26.0`, reference toolchain go1.26.7. Builder records actual toolchain.  
**Primary Dependencies**: stdlib `errors`, `fmt`, `io`, `context`, `time`, `testing`; internal shared model/style. F-001/style provide architecture-pinned `golang.org/x/term v0.47.0` TTY detection; F-008 adds no external module.  
**Storage**: in-memory event/inspection state, injected writers; immutable fixture reads only for tests.  
**Testing**: table-driven unit tests, injected clocks/TTY/environment/writers, stage spies, subprocess target CLI tests and exact manifest comparisons.  
**Target Platform**: POSIX Darwin/Linux, UTF-8/LF; default non-TTY, color false and debug disabled.  
**Project Type**: offline callable library plus CLI.  
**Performance Goals**: no numeric throughput/SLA specified; sequential synchronous emission, no worker or queue. Disabled debug must not format/inspect suppressed events.  
**Constraints**: no runtime network, JS VM, source install/run, process-global environment/chdir mutation, catch-all error conversion, rollback, fabricated stack, generic logger prefixes or target-derived expectations.  
**Scale/Scope**: F-008 only; full named and generic DEBUG_* input surface and all five report modes/destinations for routing. Resolver, parser, policy matching, config decoding and report schemas are not reimplemented here.

## Constitution Check

- [x] No `/memory/constitution.md` or repository `memory/constitution.md` found; AGENTS.md and explicit user constraints apply.
- [x] `.specify/extensions.yml` absent: no executable before_plan/after_plan hooks to surface or execute.
- [x] No setup or agent-context update scripts found in `.specify`, `.opencode`, or repository-root depth-three script discovery (excluding source/.git); no script outputs to capture.
- [x] Mandatory SPEC and shared architecture read; fixture coverage and all six diagnostic manifests inspected read-only.
- [x] Go code remains planned under target/; only this stage-owned plan is written. No source execution/install or changes to other agents' artifacts.
- [x] Post-design recheck: inline contracts preserve architecture ownership/order and static acceptance; no gate violation or unresolved clarification.

## Planning Research (inline)

Context7 consulted on 2026-10-26: resolve `Go` → `/golang/go`, query `/golang/go/go1.26.7` for typed wrapping, `errors.As`, `errors.Is` and `Unwrap`. Retrieved API documentation confirms matching through wrapped chains and cause traversal. Consequently implement `Fault.Unwrap`, preserve causes with `%w`, and identify emitted PolicyExit through `errors.As`, not message matching or a direct type assertion that loses wrapped errors. This supports WP-01 before formatting and integration. Debug semantics come from SPEC D-005 and architecture's selected static port, not generic Go error-formatting conventions. Future static documentation reads may use pinned `debug@3.1.0` assets; never execute them, and record provenance/notices in the Builder-owned evidence.

## Project Structure

### Documentation

```text
specs/diagnostics-debug-errors/
  SPEC.md          # input, Spec-Writer owned
  PLAN.md          # sole output of this task
  TASKS.md         # future Task Decomposer output
  BUILD.md         # future Builder evidence
```

### Planned Source Code

```text
target/
  model/errors.go                       # F-008 Fault/PolicyExit/contracts
  model/errors_test.go
  internal/diagnostic/
    diagnostic.go                       # ConfigFrom/New and event sink
    events.go                           # fixed OC literals/templates
    inspect.go                          # compatible error/value presentation
    debug.go                            # namespace selection/formatting/state
    *_test.go
  test/integration/diagnostics_test.go   # F-008 scoped integration cases
  internal/cli/                         # F-001 wiring/Run, not F-008 owned
  internal/scan/                        # F-003 coordinator, not F-008 owned
  internal/policy/                      # F-005 decisions, not F-008 owned
  internal/deliver/                     # F-007 continuation, not F-008 owned
```

**Structure Decision**: follow shared architecture's public model plus internal leaf package; no new facade, service, configuration decoder or dependency cycle. Exact new leaf filenames can be decomposed without changing package/API ownership.

## Architecture API and Integration Ownership

| Boundary | Required contract | Writer/integration owner |
|---|---|---|
| Typed failures | `model.Fault`: Kind Type/Parse/IO/Cancelled/Policy, Stage, Operation, Path, Message, Cause, Unwrap; PolicyExit Code=1/Emitted=true | F-008; producers annotate real stage context |
| Logger | `diagnostic.New(diagnostic.ConfigFrom(env,styler))`; DebugLog, DebugError, Emit(event), InspectError; injected streams/clock/TTY/env | F-008 |
| Resolver log hook | `ResolveOptions.Log func(string,...model.Value)` forwards actual resolver events into same log namespace | F-003 |
| Completion | `Scan(ctx, ScanOptions)(ScanResult,error)`; normal result has Records, CallbackErr and CustomFormat; second return is terminal | F-003; no replacement envelope |
| Policy sink | `policy.New(spdx,logger)`; Preflight and Enforce produce fixed events once, then terminal PolicyExit where appropriate | F-005 calls F-008 sink |
| Export sink | `deliver.New(fs,stdout,logger,cwd)`; missing file emits warning, proceeds; actual IO errors stop | F-007 |
| CLI errors | Inspect callback error after exact prefix and continue; inspect other fatal once/status 1; recognize emitted policy through wrapped chain | F-001 calls F-008 sink |

Event payloads carry original model values/error fields, not preformatted Go strings. Fixed event templates apply F-002 `ToString` so arrays concatenate `ISC,BSD`, not JSON or fmt slice syntax. F-008 defines shared event payload/inspection contracts in its owned files; consumers define the small method subsets they use. Follow architecture method names and constructor order; F-001 reconciles concrete signatures, not a second competing API. Sink writes are synchronous: any writer failure propagates terminally without recursive logging, callback conversion or duplicated retries; when stderr itself fails, detail cannot be guaranteed but nonzero termination and no later work remain required.

## Work Packages and Dependencies

### WP-01 — Establish typed boundary and sink contracts

**Depends**: F-002 shared Value/Object/Environment contracts; architecture API decisions. Foundation work can begin from the documented contracts without waiting on whole scans.  
**Traceability**: FR-003–006; OC-03–05/08; SC-002; architecture Options/outcomes and stage seams.

- [x] Add Fault and PolicyExit with error/Unwrap support; test errors.Is/As through wrapping and context/IO causes.
- [x] Define event identities/payloads and logger configuration using snapshots, injected stdout/stderr/clock/TTY; preserve available cause, operation and path fields.
- [x] Keep CallbackErr separate from terminal error and config ErrorValue; document consumers' method subsets.
- [x] No package-level os.Exit, mutable global env, stderr globals, panics for expected malformed inputs, or internal import of root facade.

### WP-02 — Fixed diagnostics and compatible inspection

**Depends**: WP-01; F-002 ToString/ordered values.  
**Traceability**: FR-001/002/004–006/009; OC-01–06/08; SC-001/002.

- [x] Implement all OC-01–06 exact literals/templates, including `delimeters`, one LF and no prefixes; centralize formatting without taking policy decisions from F-005.
- [x] Inspect error message plus available category/cause/operation/path/enumerable fields; preserve embedded newlines and add final console LF. Do not claim Error() or fmt `%+v` alone emulates Node inspection.
- [x] Add both comma-warning names, array-license substitution, conflict-before-warning and no diagnostic aggregation tests.
- [x] Test callback prefix then inspection, warning continuation and emitted policy deduplication; fatal inspection must not invent `Found error`.

### WP-03 — Full selected debug-control port

**Depends**: WP-01/02; F-006 styler support contract and F-002 Environment snapshots.  
**Traceability**: FR-007/008/009; OC-07/08; User Story 3; SC-003.

- [x] Implement comma/space selectors, wildcard matching and overriding `-` exclusions for `license-checker:log` and `license-checker:error`.
- [x] Implement DebugLog format/value handling including `scanning %s`; forward resolver events without synthesizing undocumented resolver text (actual resolver hookup remains WP-04).
- [x] Route log stdout/error stderr independently of output mode/destination and ordinary diagnostics; disabled namespaces do not inspect/emit.
- [x] Implement TTY color/elapsed versus non-TTY date using injected clock, namespace elapsed state and stream TTY; DEBUG_HIDE_DATE, DEBUG_COLORS, DEBUG_DEPTH and DEBUG_SHOW_HIDDEN affect presentation/inspection.
- [x] Map generic DEBUG_* names/values into the inspection-options bag per selected debug rules and exercise consumed controls; preserve option semantics rather than silently dropping unknown inspection inputs. Tests include depth truncation, hidden fields and color override effects on representative values.
- [x] Use structural checks for namespace/payload/fields/control effects/final LF; no exact timestamp, elapsed, ANSI or Node stack oracle. Isolate repeated Checker/logger state and clock inputs; do not add arbitrary runtime depth/size limits beyond requested inspection controls.

### WP-04 — Integrate through owning stages, proving failure timing

**Depends**: WP-01–03; F-003 coordinator, F-005 separate selector seams, F-007 deliverer, F-009 loader, F-006 renderer and F-001 App seams. Unit spies can precede full executable wiring.  
**Traceability**: FR-001–007; ordered algorithm steps 1–8; SC-001/002/003; architecture execution stages 1–10.

- [x] Give F-001 logger after styler, before selector/scanner/deliverer in constructor wiring; root Checker construction follows same recipe under F-003 without CLI defaults/preflight.
- [x] Verify help → version → CLI conflict → selected comma warning; only then scan debug → custom config load → PreparePolicies → resolver. Help/version are F-001 owned and callable Scan bypasses CLI preflight.
- [x] F-003 retains resolver err while flattening; flatten failure is fatal. Then PrepareExclude runs even empty, before sorted NormalizeRecord/KeepUnknown loop and empty-map replacement.
- [x] Malformed `exclude="x"` on empty flattened data fails Type-category before normalization, empty-error creation, error debug, completion or report; no invented empty-map diagnostic.
- [x] Before restrictions only, empty sorted map replaces pending error with `No packages found in this path..`; empty-after-filter alone creates no error. Policy Enforce follows restrictions, before any pending-error dispatch.
- [x] Policy stop emits once/status 1 and prevents completion/render/delivery even if resolver err is pending. Callable return remains terminal but does not kill embedding process.
- [x] Surviving pending error triggers DebugError before normal ScanResult; CLI emits callback prefix/inspection then renders/delivers, status 0 if subsequent work succeeds. Nil error completion emits neither.
- [x] Test fatal invalid graph, normalization/type, render, mkdir/read/write failures: stop at failing stage, no fabricated callback, nonzero CLI, preserve prior writes/debug/warnings without rollback. An earlier callback prefix may remain if delivery later fails.
- [x] Keep ParseJSON error-as-value distinct until actual later operation fails; F-009 retains loading semantics.

### WP-05 — Acceptance matrix and handoff

**Depends**: WP-02/03 for leaf coverage, WP-04 plus F-001 production wiring for end-to-end cases. F-001 owns final executable acceptance; F-008 supplies diagnostics-specific tests and evidence.  
**Traceability**: FR-009, SC-001–004, SPEC Conformance Matrix, coverage.json limitations.

- [x] Read each immutable diagnostics manifest and stream files directly from `specs/fixtures/source-derived/diagnostics/`: D-conflict(1), D-failOn(1), D-onlyAllow(1), D-missing-export(0), D-help(0), D-version(1). Compare stdout/stderr bytes including empty streams and status exactly. Help/version shared cases are implemented once by F-001, with F-008 acceptance referencing them.
- [x] Inject declared alpha@1.0.0 MIT/no-licenseFile records for policy/export seams; substitute only documented `<DEST>`. Do not assert resolution from these seam fixtures or treat report stderr fixtures as diagnostic coverage.
- [x] Add independent literal assertions for both OC-02 warnings, OC-03 prefix, p@1 OC-04/05 and arrays; expectations come from SPEC, never target recordings.
- [x] Cover recoverable E+records, nil error, empty replacement overriding E, empty-after-filter success, invalid-graph-before-callback and malformed-exclude-before-empty-error with event/reachability spies.
- [x] Cover callable both-policy failOn priority, CLI conflict precedence, first policy violation order, export warning order/continuation, fatal partial output and wrapped emitted-policy deduplication.
- [x] Test DEBUG unset/log-only/error-only/comma/space/wildcard/exclusions; explicit TTY/non-TTY and every named control plus generic option mapping. Assert error-debug before completion/prefix using a common test event recorder, not OS stream interleaving assumptions.
- [x] Across Tree/Summary/JSON/CSV/Markdown and stdout/out/files, verify ordinary stderr, log stdout and error stderr; logs may precede/coexist with machine-readable stdout, never leak into output files. Pairwise routing cases supplement all-mode/all-destination coverage without claiming full Cartesian runtime coverage.
- [x] From target/, run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; record actual commands/toolchain/results in Builder-owned BUILD.md. Execute target only, never source.
- [x] Report exact fixture compliance separately from structural runtime compatibility; no historical parity statement, authenticated-capture claim or manual live differential gate.

**Execution order**: F-002 foundation → WP-01 → WP-02 → WP-03 → WP-04 → WP-05 integrated acceptance. WP-05 leaf tests develop alongside WP-02/03. F-003/F-005/F-007 consume WP-01 contracts in parallel; their production integrations join at WP-04 under F-001. No circular requirement to finish the entire CLI before diagnostic leaf tests can run.

## Conformance and Runtime Limits

| Surface | Acceptance | Limit / verification |
|---|---|---|
| Six manifest seams, fixed OC literals and explicit statuses | Identical to committed compatibility bytes/status | Source-derived, not authenticated historic captures |
| Callback/data, stage order, policy reachability, stream routing and partial effects | Reconstructed behavior preserved | Instrument order and forbidden later effects, not only final output |
| Debug selectors/payloads/controls and inspection fields | Structurally compatible static-compat-v1 | Full functionality required; exact historical date/duration/color/inspection layout unknown |
| Fatal error detail | Category/message/available operation/path/cause, stderr, status 1 | No invented Node frames; native errno/stack spelling not byte-guaranteed |
| Overall historic runtime identity | Not claimed | B-001 waived; B-002 selected profile; manual differential is out of flow |

No diagnostics functionality is declared out of scope. This plan introduces no numeric scan cap or inspection truncation beyond selected documented controls. There is no total order assertion across independently captured OS streams. Exact default Node runtime/transitive versions remain unknown and are not needed to implement the accepted structural surfaces.
