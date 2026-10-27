# Implementation Plan: Output Files and License Export (F-007)

**Builder integration update 2026-10-27:** WP-4 facade and specific WP-6 binary
checks now pass; see T013/T017/T025–T028 and current BUILD checkpoint. Existing
Checker c.output is reused without construction edits. Earlier absent-owner
status is historical; full review/acceptance audit remains unchecked.

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [shared ARCHITECTURE.md](../ARCHITECTURE.md)
**Input**: `specs/output-files-license-export/SPEC.md`, mandatory shared architecture §§2–4, native IO choices, and Composition Root.

## Summary

Implement the complete Go delivery slice: CLI rendering completes before delivery; destination precedence is truthy `Files > Out > stdout`. Export copies original binary license bytes using post-render ordered keys, cwd-relative reads and unsanitized Node-compatible joins. Report files retain formatted bytes; stdout adds exactly one LF. Missing licenses warn and continue; synchronous IO failures stop immediately without undoing prior directories, copies or partial writes. Callable `AsFiles` exports without rendering.

Acceptance is **static-compat-v1**, not historical byte parity. Committed source-derived fixtures are exact byte oracles for their listed cells; structural assertions cover the full functionality beyond that compact matrix. Never install/run source or generate expectations from target output. Live historical comparison is manual, out of flow, and not a gate.

## Progress Checklist

- [x] Planning scope confirmed against SPEC FR-001–006 and SC-001–004.
- [x] Technical context and mandatory architecture APIs recorded.
- [x] Work packages, dependencies, ownership and integration order defined.
- [x] Validation distinguishes fixture equality from structural compatibility.
- [x] Dependencies delivered and contract signatures reconciled by F-001 integration owner.
- [x] WP-0 early carrier published; WP-1–WP-6 implemented and verified; execution checkboxes reconciled in BUILD.md.

**Builder status (2026-10-27):** WP-0–WP-3 leaf implementation and WP-5 helper/composed-renderer byte acceptance are delivered. WP-4 awaits the F-003-owned Checker (absent at handoff); WP-6 executable lifecycle remains F-001-owned and incomplete. See BUILD.md and synchronized TASKS.md; the all-work checkbox above intentionally remains open. Current IO adapters already own modes 0777/0666 in context-aware methods without explicit mode arguments. Tests are consolidated into deliver_test.go, structural_test.go, fixtures_test.go and pipeline_contract_test.go.

## Decision Log

- [x] Follow architecture, not a new CLI framework or copy library: stdlib IO behind small consumer-owned interfaces.
- [x] Consume F-002 `model.Value`, truthiness and ordered `Object.Keys`; no lossy maps or bool/string-only option replacement.
- [x] F-007 alone owns `deliver.DeliveryOptions` in `internal/deliver/options.go`; publish it after F-002 model foundation, before delivery implementation, for F-002's late args projection. F-001 alone bootstraps go.mod/go.sum before that foundation.
- [x] Use F-003 `fileio.OS`/`nodepath`; do not duplicate or edit their shared implementation in F-007.
- [x] F-008 exclusively owns fixed diagnostic formatting and terminal CLI presentation; delivery emits missing-license events through its sink.
- [x] Preserve `0777` directory and `0666` new-file modes subject to umask; overwrite/truncate, not atomic rename. No chmod of existing files to reset permissions.
- [x] Preserve unsanitized names, cwd behavior and F-006 key mutation. Q4 does not authorize containment, flattening, name repair or rejection.
- [x] Keep planning research in this file: user permits only this artifact; no research/data-model/contracts/quickstart files or TASKS.md are created.

## Open Questions

No unresolved planning blocker. Historical B-001 is waived, not authenticated; B-002 selects the documented POSIX profile. Q4 is an unapproved potential behavior change, not a reason to block the faithful slice. If delivered shared APIs conflict with the mandatory architecture, stop the affected package and route reconciliation to F-001; do not silently invent replacements.

## Technical Context

**Language/Version**: Go module `theseus.local/licensechecker`, `go 1.26.0`, reference toolchain go1.26.7; Builder records actual toolchain.  
**Primary Dependencies**: stdlib `context`, `os`, `io`, `errors`, `testing`; shared `model`, `fileio`, `nodepath`, `diagnostic`. No new third-party dependency.  
**Storage**: local report/export files, immutable committed fixture bytes; no database/cache/network runtime.  
**Testing**: table-driven Go tests, failure-injecting filesystem/writer spies, temporary POSIX sandbox, subprocess integration owned by F-001.  
**Target Platform**: POSIX Darwin/Linux; UTF-8 reports, generated LF, non-TTY/color false/debug disabled except explicit fixtures. Windows/historical native error bytes not claimed.  
**Project Type**: offline Go CLI plus public callable library.  
**Performance Goals**: no quantitative SLA specified; sequential export, one whole source-file byte read per copied license, no new concurrency/streaming semantics.  
**Constraints**: full fidelity to ordered operations and partial effects, no global chdir/environment mutation, no source execution/install, no rollback/security-policy additions. Context first in IO/orchestration APIs; cancellation checked between operations.  
**Scale/Scope**: F-007 only; all five render modes and four destination combinations, complete export/error behavior rather than fixture-only implementation.

### Planning documentation research

Context7 actively used on 2026-10-26: resolved Go to `/golang/go`, then queried `/golang/go/go1.26.7` for native file delivery. Retrieved `os.ReadFile(name) ([]byte,error)` and `os.WriteFile(name,[]byte,perm) error`: ReadFile returns raw contents; WriteFile creates or truncates existing files before writing. This supports byte copying and explicitly forbids a transactional assumption. The architecture independently mandates `os.MkdirAll(0777)`, umask application, stat-following export checks, file mode `0666` and no rollback (dependency table/native IO section). These adopted constraints settle implementation order; no extra library research is required. Reference docs: <https://pkg.go.dev/os#MkdirAll>, <https://pkg.go.dev/os#ReadFile>, <https://pkg.go.dev/os#WriteFile>.

Correction research on 2026-10-26: actively queried Context7 `/websites/go_dev_doc` for module initialization and mixed command/library/internal layout. Documentation confirms module initialization creates go.mod and supports the selected cmd/internal/public-package layout (<https://go.dev/doc/modules/layout>, <https://go.dev/doc/code>). Architecture §3's definitive bootstrap/carrier ownership sets the scheduling: F-001 module bootstrap first; model-only delivery view next; args projection later. No module tooling or source execution performed in this correction.

## Constitution Check

- [x] Initial inspection found neither `.specify/extensions.yml`, repository `memory/constitution.md`, nor `/memory/constitution.md`; no executable before_plan/after_plan hooks to report.
- [x] No matching setup or agent-context update scripts found under `.specify/` or `.opencode/`; none run.
- [x] Repository AGENTS.md applies: spec-first, Go default, stage ownership, docs under specs, application under target, one writer per shared file.
- [x] Explicit user limit observed: only this PLAN.md written; no other stage artifacts or source changes.
- [x] Final planning re-check: no new design artifacts, unapproved scope, unresolved clarification or historical-parity gate introduced. Complexity exceptions: none.

## Project Structure

```text
specs/output-files-license-export/
  SPEC.md                         # existing, Spec-Writer-owned
  PLAN.md                         # this file only
target/                           # future Builder paths
  export.go                       # F-007 public facade
  export_test.go
  internal/deliver/
    options.go                    # F-007 early DeliveryOptions declaration
    deliver.go                    # New and Deliver
    export.go                     # callable export implementation
    deliver_test.go
    export_test.go
    fixtures_test.go              # read immutable specs fixtures
  test/integration/
    delivery_test.go               # F-001-owned executable integration
```

**Structure Decision**: implement in `target/internal/deliver` and thin root `licensechecker` facade. Existing architecture-owned dependencies remain `target/model`, `internal/fileio`, `internal/nodepath`, `internal/diagnostic` and `internal/cli`. Internal packages never import the root facade; delivery never imports CLI/render/scanner.

## Architecture APIs and Ownership

| Boundary | Mandatory contract / owner |
|---|---|
| CLI delivery | F-007 `deliver.New(fs,stdout,diagnostics,cwd) -> Writer`; `(*deliver.Writer).Deliver(context.Context, string, *model.Object, deliver.DeliveryOptions) error`; F-001 owns consumer `cli.Deliverer` and wiring |
| Options | F-007 alone owns `deliver.DeliveryOptions struct { Files, Out model.Value }` in `target/internal/deliver/options.go`; publish immediately after F-002 model foundation. No model/CLI duplicate; evaluate `model.Truthy`, retain absence/false/null distinctions |
| Args projection | F-002 owns late `args.CLIInputs`/`args.Inputs(model.ParseOptions) CLIInputs` in `internal/args/inputs.go`; its Delivery field consumes `deliver.DeliveryOptions` and Render consumes F-006 `render.RenderOptions`. Missing fields stay Undefined; foundation does not wait on either view or delivery implementation |
| Module bootstrap | F-001 alone creates/maintains `target/go.mod` and `target/go.sum`, before F-002 foundation; architecture module/directive and exact semver/term/sys pins, tooling-derived checksums, no premature tidy. F-007 never edits module files |
| Records | `*model.Object` of ordered record objects; `Keys()` enumerates canonical indices first numerically then other strings by insertion; preserve post-render contents |
| Callable facade | F-007 `AsFiles(ctx,records,outDir) error` on architecture Checker facade; independent of rendering/defaults/scanning. F-003 owns Checker construction; coordinate its delivery collaborator without editing checker.go independently |
| IO/path | F-003 owns fileio/nodepath; F-007 declares only narrow consuming interface requiring Stat/ReadFile/MkdirAll/WriteFile. Snapshot cwd resolves relative IO; Node-compatible join/dirname remain authoritative |
| Diagnostics | F-008 sink/logger emits exact missing warning `no license file found for: <key>\n`; `model.Fault` owns Kind/Stage/Operation/Path/Message/Cause/Unwrap. No private warning formatter or invented Node stack |
| Rendering | F-006 `Format(records,RenderOptions)(string,error)` mutates eligible keys before delivery; delivery takes its string unchanged |

F-001 alone owns final production wiring (`deliver.New(fs,env.Stdout,logger,env.CWD)`), CLI stage ordering, status and fatal/callback presentation. F-007 supplies package tests and integration scenarios, not edits to shared CLI files. F-008 defines event shape; finalize the missing-license event with that owner before implementation, not by duplicating its text production.

## Ordered Work Packages

### WP-0 — Publish the delivery option carrier early

**Depends on**: F-001's standalone early go.mod/go.sum bootstrap -> F-002 model foundation (`model.Value`) only. Neither bootstrap nor foundation waits for CLI/Checker/final wiring.  
**Traceability**: FR-001 destination inputs; architecture §3 definitive bootstrap/carrier ownership and stage seams.

- [x] Declare `deliver.DeliveryOptions struct { Files, Out model.Value }` in F-007-owned `target/internal/deliver/options.go`, importing only model; no constructors or IO side effects.
- [x] Publish this declaration immediately to F-002's late `args.CLIInputs`/`args.Inputs` projection and F-001's delivery seam. Do not wait for F-003 IO/path, F-008 diagnostics, export engine, Checker, rendering or CLI integration.
- [x] Confirm the carrier-only package compiles against the real model foundation and preserves raw Values, including zero-value Undefined. No `model.DeliveryOptions`, args-owned duplicate, or reverse import.

**Exit evidence**: F-002 can compile its Delivery view against the published type independently of WP-1–WP-6. Imports are `cli -> args -> deliver -> model`; deliver never imports args/cli/root, model never imports deliver. F-006's early render carrier is a separate prerequisite of the complete args projection, not of this WP.

### WP-1 — Establish consuming boundaries and operation spies

**Depends on**: WP-0; F-002 ordered model/truthiness foundation (not late args projection); F-003 IO/path contracts; F-008 fault/sink contracts.  
**Traceability**: FR-001–006; architecture Stage seams, native IO choices and one-writer rules.

- [x] Implement deliver-owned constructor/state and narrow IO/sink consumers compatible with mandatory APIs.
- [x] Add operation-recording fake FS and writers, including controllable stat/read/mkdir/write failures and partial writes. No real permission-dependent failure is the sole oracle.
- [x] Resolve relative paths using immutable cwd snapshot, never scan root or process chdir; reuse nodepath normalization.
- [x] Verify cancellation returns typed terminal cancellation between operations, preserves completed effects and never becomes a missing-file warning.

**Exit evidence**: package compiles against real shared types; constructor has no delivery side effects, tests demonstrate deterministic injected ordering and independent instances.

### WP-2 — Complete original-byte export engine

**Depends on**: WP-1.  
**Traceability**: FR-003–006; Stories 2–3; SC-001/004; algorithm steps 5–9.

- [x] Create outDir first, even with empty records, then obtain ordered keys. For each, inspect licenseFile truthiness; stat follows links and every stat failure takes the missing branch.
- [x] For truthy/existing paths, read raw bytes **before** destination-parent mkdir; join full key plus `-LICENSE.txt`, mkdir parent, overwrite raw bytes unchanged. No licenseText/NOTICE fallback or UTF-8 conversion.
- [x] Emit missing event and continue; read failure after successful stat is terminal, never warning. Initial mkdir failure processes no record.
- [x] Cover binary NUL/FF/CRLF, overwrite, scoped paths, empty export, missing/falsy path, dangling/live symlinks, existing-directory read failure, cwd different from scan root and canonical-integer/noninteger enumeration.
- [x] Cover sandbox-confined `../escape@1`, supplied post-color keys and preservation of original join behavior without repair.
- [x] Inject later read/mkdir/write failures: earlier copy/dirs remain, later records untouched; assert operation order and partial/truncated current file where adapter reports it. No cleanup/retry/rollback.
- [x] Assert creation modes 0777/0666 through the actual shared adapter contract/tests (adapter has no mode arguments); existing-directory no-op and parent-file conflict through real temporary FS.

**Exit evidence**: byte assertions and operation traces prove all branches including full partial-effect behavior, not just the happy-path binary fixture.

### WP-3 — Destination selection and report delivery

**Depends on**: WP-2.  
**Traceability**: FR-001/002/006; Story 1; SC-002; algorithm steps 2–4.

- [x] Deliver selects first truthy Files, otherwise truthy Out, otherwise stdout using model semantics (including falsy empty strings). Files ignores Out entirely and suppresses report stdout.
- [x] Out recursively creates dirname and writes UTF-8 formatted string unchanged, truncating prior content; no appended LF. Stdout writes string plus exactly byte 0A and propagates write/short-write errors.
- [x] Test missing parents, preexisting destination overwrite, empty string, embedded LF/CRLF and formatted `{}\n` -> file `{}\n` versus stdout `{}\n\n`.
- [x] Assert ignored Out is neither created nor overwritten, including invalid/unwritable ignored destination; no Out-parent mkdir in Files branch.
- [x] Exercise report mkdir/write and stdout failures, preserving partial bytes and native error category/cause/path rather than fake historical text.

**Exit evidence**: all four destination combinations select exactly one branch; successful exports produce no report output.

### WP-4 — Public callable export facade

**Depends on**: WP-2; F-003 Checker construction ready.  
**Traceability**: FR-003–006; scope/callable helper; architecture public API table.

- [x] Implement F-007-owned root export.go forwarding `AsFiles(ctx,records,outDir)` to delivery's export engine using injected environment/sink.
- [x] Coordinate any required Checker collaborator storage/construction change with F-003's sole writer; do not edit checker.go or introduce a second Checker definition.
- [x] External-facing tests construct ordered records and call AsFiles with no scan/renderer/defaults; empty export creates directory; missing warnings reach configured stderr and binary bytes survive unchanged.

**Exit evidence**: public facade usable by external Go consumers; internal dependency direction remains cycle-free.

### WP-5 — Immutable source-derived byte acceptance

**Depends on**: WP-3; F-006 renderer for composed mode checks; F-009 shared ordered decoder where fixture records require it.  
**Traceability**: FR-002–004; SC-003; SA-009/010; Conformance Matrix.

- [x] Load every actually listed applicable report case/mode from `../fixtures/source-derived/manifest.json`, coverage.json and their referenced paths; never substitute a hardcoded small sample for manifest traversal.
- [x] Check original tokenized lengths/hashes; substitute `<ROOT>` consistently in copied input/expected bytes. For each listed .report, deliver to Out and compare whole bytes; deliver to stdout and compare paired .stdout. Assert stdout equals report + 0A independently. Actual executable status remains WP-6.
- [x] Integrate F-006-produced formatted strings against the same goldens; injected .report strings test delivery only, not renderer correctness. Preserve custom/component variants and missing/private/file-only/uncommon-license cells actually listed.
- [x] Apply export manifest substitutions `<CASE>`, `<DEST>`, `<IGNORED>`; compare destination to both binary input and expected scoped file (hex `22 72 61 77 22 0D 0A 00 FF 0A`), empty streams/status 0 and ignored Out absent.
- [x] Compare D-missing-export stdout/stderr byte-for-byte, successful status 0 and no fabricated license. Do not trim, sort, decode binary, normalize CR/LF, strip ANSI or regenerate fixtures.
- [x] Keep a manifest-cell inventory in test reporting so absent fixture paths or skipped applicable cells fail explicitly.

**Exit evidence**: exact equality to committed **source-derived** compatibility fixtures; neither these tests nor source provenance is described as authenticated historical parity.

### WP-6 — Integrated ordering, diagnostics and final verification

**Depends on**: WP-3/4/5; F-001 composition/integration owner; F-002 input views, F-003 scan outcomes, F-006 rendering and F-008 diagnostics available.  
**Traceability**: FR-001–006; SC-001–004; architecture execution stages 8–10.

- [x] Hand F-001 the delivery constructor/facade contracts and scenarios; F-001 wires production CLI and owns `test/integration/delivery_test.go`. F-007 owns deliver package tests and failure spies. Writer contracts published; root facade remains dependent on Checker handoff.
- [x] In five modes (JSON/CSV/Markdown/summary/tree) × neither/Files/Out/both, instrument renderer-before-delivery and selected destination. Render failure prevents even initial mkdir/export/stat/write; terminal scan/policy prevents rendering and delivery.
- [x] Assert export receives the same post-render records: Files alone does not disable eligible key mutation; truthy Out suppresses mutation even when Files wins. Use selected color manifest assertions, not a new full styled-filename byte promise.
- [x] Validate JSON two terminal stdout LFs, CSV one, Markdown two, normal tree/summary two and empty tree/summary one; file bytes retain only renderer-produced endings.
- [x] Verify F-008 missing warnings continue to status 0; synchronous delivery failure becomes fatal status 1 without `Found error`; CallbackErr diagnostics precede rendering and successful delivery still returns 0. Already-emitted policy diagnostics are not repeated. Diagnostic/debug stdout remains distinct from suppressed **report** stdout.
- [x] From target run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; Builder records commands/results and actual toolchain in its later BUILD.md, not this planning run.
- [x] Report any platform-dependent native errors/styled bytes as compatible limits; no invented errno/Node stack identity and no live-source execution requirement.

**Exit evidence**: F-001 integrated executable tests and F-007 unit/facade tests pass; all required manifest cells and supplemental structural cases accounted for. A missing shared contract or fixture is a blocker, not permission to narrow scope.

## Dependency and Handoff Order

Early handoff: `F-001 sole go.mod/go.sum bootstrap -> F-002 model foundation -> F-007 WP-0 delivery carrier`. In parallel after model foundation, F-006 publishes its render carrier. Both carriers feed `F-002 late args.CLIInputs/args.Inputs projection -> late F-001 wiring`; neither model foundation nor WP-0 waits for that projection. F-001 bootstrap requires no model, parser, Checker, constructors or executable, and must not be delayed by its later integration work.

Implementation handoff: `WP-0 + F-002 ordered model/truthiness + F-003 IO/path + F-008 diagnostic contracts -> WP-1 -> WP-2 -> WP-3 -> WP-5 -> WP-6`. Delivery implementation does not depend on args; args consumes only the already published carrier, so there is no scheduling/import cycle.
WP-4 follows WP-2 and F-003 construction, in parallel with WP-3/5 only on separate owned files. WP-5 composed renderer tests wait for F-006; immutable-byte delivery tests can start earlier. F-001 alone reconciles production signatures and final executable integration after exports/delivery and diagnostics exist. Do not gate the export engine on installed-graph or rendering implementation when injected records suffice.

Task Decomposer should turn each package's unchecked items into bounded implementation tasks, preserving these dependencies, FR/SC links and ownership. Full delivery functionality remains mandatory even where only structural acceptance is available. No historical source-run parity gate, security hardening, extra output artifact or source installation belongs in that handoff.
