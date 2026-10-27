# Implementation Plan: CLI Invocation, Help and Version

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md)  
**Input**: `specs/cli-invocation-help-version/SPEC.md` (F-001 / R-001 / T-01 / UC-01) and shared [ARCHITECTURE.md](../ARCHITECTURE.md).

## Summary

Implement the `license-checker [options]` invocation boundary, literal help/version early exits, production CLI composition and integrated executable acceptance. Preserve the distinct callable Go library boundary without importing CLI dispatch or applying CLI defaults to scans. F-001 owns the early module bootstrap and all subsequent go.mod/go.sum maintenance, then late integration, not the other slices' algorithms or facades. Bootstrap releases F-002's shared foundation; final CLI wiring must not gate it.

Acceptance is **static-compat-v1**: exact equality to committed deterministic expectations, plus structural/value/order assertions. Historical byte parity is unproven and expressly waived, not established by these tests. No source installation, execution, source tests or automated live differential is allowed.

## Progress Checklist

2026-10-27 F-001 implementation: App/main and one concrete production graph are
present. Canonical test/race/vet/build and explicit temporary executable build
pass. 25 installed executable golden cells, 20 destination cells, five binary
export cells, diagnostic goldens and all-25 carrier checks are implemented.
Final Builder audit: callable helpers, full producer/profile/coverage acceptance
and F003 raw-envelope repair are inspected and tested. coverage_test.go accounts
for every byte/structural cell and keeps owner-suite links live. See current
BUILD.md for final uncached/race/reference-toolchain checks, 50 target-only
installed invocations, immutable fixtures and exact Git collision inventory.
No commit/index mutation or workflow completion is claimed; independent Verifier
approval and explicit commit/deletion ownership resolution remain pending.

- [x] Planning scope confirmed against matching SPEC and shared architecture.
- [x] Technical context and ownership recorded.
- [x] Ordered work packages and dependency gates documented.
- [x] Validation and compatible limitations captured.
- [x] WP-00: F-001-only module/bootstrap pins and checksums released before F-002 foundation.
- [x] WP-01: integration contracts and immutable fixture harness accepted.
- [x] WP-02: independently testable invocation dispatch implemented.
- [x] WP-03: production constructors and callable composition reconciled.
- [x] WP-04: executable discovery and subprocess invocation verified.
- [x] WP-05: integrated compatible acceptance and all-flag propagation verified.
- [x] WP-06: target quality checks and scoped implementation evidence recorded.

Checked planning items do not claim implementation, passing tests or a phase PASS.

## Decision Log

- [x] Use Go module `theseus.local/licensechecker`, `go 1.26.0`, reference toolchain go1.26.7; record actual toolchain during build, not a latest-version claim.
- [x] F-001 alone writes `target/go.mod` and `target/go.sum`: bootstrap before F-002 foundation, exact architecture §4 pins, tooling-generated checksums and no early tidy. Dependency owners submit requirements/evidence, never competing module edits.
- [x] Consumer options remain F-006/F-007-owned; F-002's CLIInputs projection is a late handoff, not a prerequisite for shared model release or module bootstrap.
- [x] Use consumer-owned interfaces in `internal/cli`; no CLI framework or Go `flag` substitution for F-002's nopt contract.
- [x] Keep source compatibility version `25.0.1` in help/version independently of future target release branding.
- [x] Main alone calls `os.Exit`; App returns status, callable APIs return terminal errors without killing the host. Cleanup finishes before exiting.
- [x] Preserve literal help, including omissions, misspellings, spacing and terminal `\n \n\n`; do not generate usage from the schema.
- [x] Share F-008 diagnostic emission and F-005 Preflight; do not introduce duplicate conflict/warning implementations.
- [x] Fixture seams remain distinct. Renderer-only acceptance cannot count as producer or real executable acceptance.
- [x] User explicitly requests only this PLAN; research, contracts and validation walkthrough are embedded below, not emitted as additional artifacts. TASKS belongs to Task Decomposer.

## Open Questions and Dependency Risks

- No unresolved product decision prevents this plan. The architecture settles the Go callable mapping and selected compatibility baseline; B-001/B-002 are not requests to recover or execute a historic runtime.
- [x] Confirm concrete producer signatures against architecture stage seams before wiring; mismatches must be assigned to the owning slice and resolved explicitly, not bridged by lossy option conversion.
- [x] Obtain the complete F-002/F-008 model foundation and all production collaborators before declaring executable integration complete. Early dispatch can proceed with injected spies, but stubs are not final production wiring.
- [x] Mandatory artifacts/fixtures exist; static-compat-v1 profile and absent historical authentication remain explicit. No expectations were invented or functionality dropped.
- [x] Pinned dependencies are available; module verify/tidy-diff passes without upgrades. Actual Go toolchain is recorded separately from the module directive.

## Technical Context

**Language/Version**: Go; module/toolchain selection above.  
**Primary Dependencies**: stdlib context/io/os/os/exec/testing/errors; concrete collaborator graph from architecture. Exact shared target pins: `github.com/Masterminds/semver/v3 v3.5.0`, `golang.org/x/term v0.47.0`, transitive `golang.org/x/sys v0.49.0`. F-001 alone creates and maintains module/pin/checksum files; dependency slices own their adapters and supply requirements/evidence to F-001. No new F-001 framework.  
**Storage**: local installed project inputs and output destinations through injected adapters; no database or runtime network access.  
**Testing**: stdlib table tests, stage spies, external-package callable tests, subprocess tests, immutable fixture integrity/byte comparisons; test/race/vet/build.  
**Target Platform**: POSIX Darwin/Linux; UTF-8, generated LF, non-TTY/color false/DEBUG off unless explicitly tested. Windows parity is not claimed.  
**Project Type**: offline CLI plus reusable Go library.  
**Performance Goals**: no numeric SLO specified; early exits perform no policy validation, scan, rendering or delivery. Do not invent a throughput gate.  
**Constraints**: no global chdir/environment mutation, no stdin consumption, no subcommands or consumed positional scan-root argument; sequential production orchestration, context passed to IO stages.  
**Scale/Scope**: F-001 behavior plus shared integration responsibility over all nine slices, all 25 flag carriers, 37 report cases/179 byte cells and six structural cells at their declared seams.

### Planning research (inline)

Context7 was explicitly resolved for Go and queried at `/golang/go/go1.26.7` on 2026-10-26 for main execution, deferred cleanup and subprocess testing. Retrieved Go specification documentation establishes a parameterless main and deferred cleanup on function return; Go's `os/exec` test examples demonstrate subprocess execution and environment injection. Apply this to a thin main, returned App status, explicit cleanup before exit, and bounded subprocess tests with isolated cwd/env. These references support implementation structure, not nopt or historic Node diagnostic equivalence. Architecture §§2–4 supply the chosen package layout and detailed compatibility adapters; no alternative framework selection is reopened.

Remediation research: Context7 `/websites/go_dev_doc` queried on 2026-10-26 for module initialization, exact dependency bootstrap and tidy timing. Retrieved create-module/managing-dependencies documentation confirms `go mod init` creates module metadata and `go mod tidy` removes unused dependencies based on current imports. Therefore WP-00 establishes architecture-selected pins before consumers exist, obtains checksums with Go module tooling and defers tidy; no package/framework choice is reopened.

## Constitution Check

- [x] Repository AGENTS rules read: spec-first, Go target, stage ownership, documentation only under specs and future code only under target.
- [x] No `/memory/constitution.md` or repository `memory/constitution.md` was present during planning.
- [x] `.specify/extensions.yml` absent: no executable before_plan/after_plan hooks to surface or execute; no conditions evaluated.
- [x] Repository inspection found no setup/agent-context update scripts outside excluded source, target and git trees; none run. Fixture authoring is not setup and must not be run.
- [x] Existing staged target deletions and unrelated edits remain untouched; no restore, unstage, commit or legacy-target reuse.
- [x] Post-design recheck: inline contracts below preserve ownership, fixture provenance and prohibition on source execution; no gate violation or new design artifact required.

## Project Structure

### Documentation

```text
specs/
  ARCHITECTURE.md                         # shared input, not F-001-owned
  cli-invocation-help-version/
    SPEC.md                              # input, not modified
    PLAN.md                              # only output of this run
    TASKS.md                             # later Task Decomposer output
    BUILD.md                             # later Builder evidence
  fixtures/source-derived/               # immutable acceptance inputs
```

### Planned source/test paths

```text
target/
  go.mod, go.sum                          # F-001 sole writer, early bootstrap + maintenance
  checker.go, parser.go, derivation.go, rendering.go, export.go, configuration.go
  model/                                 # owned by F-002/F-003/F-008
  cmd/license-checker/main.go             # F-001
  internal/cli/
    app.go, help.go, production.go         # F-001
    app_test.go, production_test.go        # F-001
  test/integration/
    fixture_test.go, invocation_test.go    # F-001 harness/executable acceptance
    composition_test.go, acceptance_test.go
```

**Structure Decision**: Root facade is public, model publicly constructible, algorithms internal. Source names within F-001 are proposed task boundaries, not permission to overwrite another slice's files. Existing future facade files remain their designated owners' responsibility.

## Ownership and Integration Contracts

| Owner | Required handoff / boundary | F-001 action |
|---|---|---|
| F-002 | Value/Object/JSString/options/environment foundation after WP-00; parser grammar/defaults; later args-owned CLIInputs projection after F-006/F-007 option declarations; all 25 keys and h/v | Release module first; consume full presence-sensitive bag and late views; parse/default exactly once; never raw-token help checks |
| F-003 | fileio/nodepath/npm adapter, graph/results, scanner/coordinator and `checker.go`/Stack | Wire Scanner; reconcile public New/Scan recipe without editing its facade or duplicating traversal |
| F-004 | complete SPDX data/parser/classifier, deriver/finalizer and derivation facade | Construct and integrate actual producers; never fabricate records |
| F-005 | correction/satisfaction, selector and CLI-only Preflight | Call Preflight only after help/version; emitted terminal policy exits are not printed twice |
| F-006 | styler, renderer, encoder, rendering facade; 179 renderer cells + six structural | Integrate formatting and flag precedence; retain renderer-suite ownership |
| F-007 | delivery/export and export facade | Deliver only after successful Format; preserve files > out > stdout and partial effects |
| F-008 | Fault/PolicyExit, diagnostic events/logger/debug | Route callback/fatal/policy outcomes and statuses using shared events |
| F-009 | ordered decoder/config loader/projector and configuration facade | Supply shared decoder to manifest normalizer; preserve loaded ErrorValue and effective format |
| F-001 | Sole writer of target/go.mod and target/go.sum; early module bootstrap, later main/cli/App/production constructors and integrated executable acceptance | Release WP-00 before foundation builds; maintain exact pins/checksums from owner evidence; reconcile signatures, fixture harness and cross-slice tests, with one writer per file |

Public callable mapping remains architecture §3: `New(env)` constructs without scanning/defaulting; `Scan(ctx, ScanOptions)` returns Records/CallbackErr/CustomFormat plus separate terminal error. Parser Raw/Parse/Defaults/Has/Known/Shorts, Classify/LicenseFiles, Derive/NormalizeRecord, ParseJSON, Print/AsTree/AsSummary/AsCSV/AsMarkdown, AsFiles and NewStack/Add/Test/Done remain discoverable through owner facades. No Node import ABI is promised; no API is silently omitted. External-package compile/behavior tests exercise the complete public surface, while each owning slice implements its full semantics. Callable Scan bypasses CLI preflight/help/version/defaults and terminal policy must not terminate the embedding process.

## Ordered Work Packages

### WP-00 — Bootstrap the shared Go module before the foundation

**Owner / paths**: F-001 exclusively — `target/go.mod`, `target/go.sum`, including later pin/checksum maintenance.  
**Depends**: none; module path, Go directive, reference toolchain and exact pins are preselected by architecture §§2–4 and implementation order step 0. No model, parser, Checker, contracts/harness, production constructors or executable prerequisite.  
**Traceability**: FR-001/006 target CLI/library enablement; architecture §3 Definitive bootstrap and carrier ownership, §4 exact pins, §5 step 0.

- [x] Initialize module `theseus.local/licensechecker` under `target/` with `go 1.26.0`; use reference go1.26.7 and record actual toolchain. Do not restore deleted legacy target files.
- [x] Set exact requirements `github.com/Masterminds/semver/v3 v3.5.0`, `golang.org/x/term v0.47.0` and transitive `golang.org/x/sys v0.49.0` using Go module tooling (for example `go mod edit` with exact `-require` values).
- [x] Obtain and verify checksums through `go mod download` for the exact selected versions; never invent sum entries or run early tidy that prunes pins before consumer imports exist. Record command/results for later F-001 BUILD evidence; unavailable pins/toolchain block this gate rather than permitting upgrades.
- [x] Publish the module/pin/checksum handoff to F-002 foundation and other builders. Other slices submit dependency needs/evidence to F-001; they do not edit either file. Defer any later tidy until consumers exist and recheck all architecture pins afterward.

**Exit**: Module metadata and tooling-generated checksums exist with exact selected versions, sole-writer ownership is recorded and F-002 can build its shared foundation without any CLI/callable implementation. This is not executable or acceptance completion.

### WP-01 — Lock seams and immutable acceptance harness

**Depends**: WP-00 -> F-002 shared value/options/environment definitions and F-008 error/event definitions (architecture implementation order step 1). Test harness integrity discovery may start independently and does not gate WP-00.  
**Traceability**: FR-002/006/007, SC-003; architecture §§3, Acceptance references, Implementation Order.

- [x] Agree App parser/scanner/preflight/renderer/deliverer/logger interfaces with their owners; preserve consumer-owned interfaces and separate terminal error/CallbackErr.
- [x] Own one shared integration fixture reader: locate repository fixtures relative to test source, never arbitrary subprocess cwd; verify original byte lengths and SHA256 before substituting documented `<ROOT>`, `<CASE>`, `<DEST>`, `<IGNORED>` into copies only.
- [x] Enumerate actual manifest entries, seams and coverage limitations. Assert 37 cases, 179 report cells (33 tree/37 JSON/37 CSV/37 Markdown/35 summary), 537 associated byte files; do not manufacture a 37×5 filename product.
- [x] Reserve integration test paths with other builders; no competing harness/model definitions.

**Exit**: Interfaces and immutable fixture loading usable without installing or executing source; missing inputs fail clearly.

### WP-02 — Implement ordered invocation dispatch

**Depends**: WP-01 contracts; F-005 Preflight and F-008 events may initially be injected spies, with production required in WP-03.  
**Traceability**: FR-001..005/007, Stories 1–3, SC-001..003; SPEC Output Contract and Algorithm Fidelity.

- [x] Implement App Run: parse/default once; parsed truthy help -> H/status 0; else truthy version -> `25.0.1\n` stderr/status 1; else Preflight -> Scan -> callback handling -> Format -> Deliver.
- [x] Transcribe all 24 U entries literally with exact ASCII spaces, blanks/order/omissions and source console-error separator/newlines. Compare both streams and integer status against D-help/D-version; no trim or platform newline conversion.
- [x] Table-test aliases/long flags, help+version+conflict, comma-containing policies, false/negated flags, absent root, help with out/files, and version+conflict. Early branches forbid policy/scan/render/delivery and output creation.
- [x] Assert parser failure occurs before dispatch and is not overridden by help. F-002 owns grammar/warnings; malformed native diagnostic bytes receive category/stream/timing assertions, not invented historical strings.
- [x] Normal path calls Preflight before Scan with unchanged full parsed bag. D-conflict emits once/status 1/no scan; comma warning continues. Do not require downstream streams empty on normal invocation.

**Exit**: All SPEC acceptance-mapping rows pass at the dispatch seam, with exact static diagnostic bytes where defined and side-effect/call-order spies elsewhere.

### WP-03 — Wire concrete CLI and reconcile callable construction

**Depends**: WP-02; completed F-002 parser and late `args.Inputs`/CLIInputs projection, F-003 adapters/normalizer/resolver/coordinator, F-004 data/derivation, F-005 selector, F-006 render/style, F-007 delivery, F-008 diagnostics, F-009 decoder/load/project. After F-002 foundation, F-006 publishes `target/internal/render/options.go` (`render.RenderOptions`) and F-007 publishes `target/internal/deliver/options.go` (`deliver.DeliveryOptions{Files, Out model.Value}`) without waiting for their implementations; F-002 owns `target/internal/args/inputs.go` projecting those views. Follow architecture steps 2–5; do not replace unfinished deep ports with fixtures or stubs. None of these late gates blocks WP-00 or foundation release.  
**Traceability**: FR-005/006, Story 3; architecture Composition Root, public callable mapping, stage seams and all-flag carriers.

- [x] Implement NewProduction(env) in exact constructor order: fs/versions/SPDX; style/logger; loader/projector/classifier/deriver; manifest with shared DecodeJSON/resolver/selector/scanner; parser/renderer/delivery; App.
- [x] Consume `args.Inputs(model.ParseOptions)` after Parse; retain full Options/Scan bag and consumer-owned render/delivery views without duplicate CLI/model option declarations. Use canonical `(*deliver.Writer).Deliver(context.Context, string, *model.Object, deliver.DeliveryOptions) error`.
- [x] Reconcile F-003-owned root New(env) with the same concrete recipe, without root importing cli or internal packages importing root; no scan/default/IO side effects from construction.
- [x] Preserve original mutated options through Scan; refresh Render.CustomFormat from ScanResult.CustomFormat after scan. Maintain all Value presence/truthiness, including unknown keys and arbitrary callable values.
- [x] Instrument stage order across actual collaborators: customPath load before policies/resolver; flatten then PrepareExclude; sort/per-record NormalizeRecord then KeepUnknown; empty-error before restrictions/enforcement; debug pending error before callback; callback diagnostics before render; render before delivery.
- [x] Verify CallbackErr plus usable records continues with Found error/inspection and successful status 0; terminal Fault or PolicyExit suppresses callback/render/delivery, policy emitted once/status 1. No catch-all callback recovery.
- [x] External-package callable tests cover discoverable facade contracts listed above and no CLI dispatch/default leakage, including typed terminal policy return and retained ancillary Stack.

**Exit**: Production App uses complete concrete components; callable/CLI paths are distinct and cycle-free. Owner signature changes are coordinated, not silently patched into owner files by F-001.

### WP-04 — Make the executable discoverable and test real argv

**Depends**: WP-03 concrete production composition; WP-01 fixture harness.  
**Traceability**: FR-001..004/006, Stories 1–3; architecture Entrypoint.

- [x] Implement package main/func main at `target/cmd/license-checker/main.go`: snapshot cwd/env/streams/TTY/clock, construct context/App, Run, cleanup, then sole os.Exit(status).
- [x] Adapt Go's one-prefix argv to `[os.Args[0], "license-checker"] + os.Args[1:]` before F-002's two-prefix boundary. Test zero/one/multiple user arguments to catch accidental two-argument loss.
- [x] Build target binary to a fresh absolute temp path named `license-checker`; invoke that exact built artifact from empty/unavailable-project cwd with controlled env and bounded context. Do not accidentally resolve a host/source executable.
- [x] Test discovery via a subprocess-local PATH containing the build directory and verify the resolved executable path; no global install or environment mutation. Document the build/invoke command in future BUILD evidence.
- [x] Capture stdout/stderr separately and ExitError code; version's intentional 1 is expected, not harness failure. Confirm aliases, ordering, ignored positionals/no subcommands, no stdin consumption and no destination side effects on early exits.

**Exit**: Actual built executable is independently discoverable and passes invocation tests without an installed source runtime.

### WP-05 — Integrate compatible acceptance without conflating seams

**Depends**: WP-03/04 plus producer and renderer/export acceptance from their owners; architecture implementation steps 5–6.  
**Traceability**: SC-001..003; architecture Acceptance references/25 flag carriers; FR-005/006 composition responsibilities.

- [x] Exercise all 25 exact carriers from architecture, plus aliases, negations, unknowns/repeats/terminator/positionals. Combined tests cover help > version > preflight, JSON > CSV > Markdown > Summary > Tree, files > out > stdout, structured-color override versus global style, and out suppressing mutation even when files wins.
- [x] Integrate the entire 179-cell manifest at declared seams, reusing actual producer outputs: F-004/F-009 normalized nodes/files -> P maps/branch assertions; F-003 installed/basic -> all five I maps/25 mode cells; F-005 selection input/options -> seven selection M maps/five modes. Remaining M rendering seams remain rendering tests, not fake scans.
- [x] Keep fixed original derivation options across P multi-mode rendering. P-011 noncsv CR/LF is not retroactively sanitized by renderer selection; actual CSV CLI uses P-011-csv and nil OriginalArgs callable branch sanitizes.
- [x] Retain F-006-owned six structural cells: missing-fields/tree sole foo; array/tree indexed MIT/ISC; quotes-newlines/tree ordered fields and embedded LF; quotes-newlines/summary MIT count 1 only; sanitized-text/tree licenses then `'A' B C`; sanitized-text/summary MIT count 1 only. Integrate per-line LF and stdout=formatted+one LF checks; never count these as six extra byte-golden cells.
- [x] For executable cases whose fixture inputs are genuine installed trees, run real parsing/resolution through delivery. For normalized-node/selection/render-only seams, use the declared injected collaborators with real downstream stages; do not invent equivalent raw manifests or claim 179 end-to-end installed CLI cases.
- [x] Reconcile six independent diagnostic manifests at their declared seams: F-001 owns D-help/D-version subprocess tests, shares D-conflict with F-005; policy/export owners retain producer checks and F-001 integrates their stream/status flow. Add F-008 debug/callback/fatal ordering beyond deterministic bytes.
- [x] Integrate F-007 five-mode no-destination/out/files/both matrix, binary export, missing warnings and partial failure assertions; render failure forbids delivery. Preserve cwd semantics, use disposable sandboxes for unsafe paths.
- [x] Audit coverage.json limitations and owner suites for full graph/normalizer/SPDX/parser/config/helper functionality beyond fixtures; missing coverage is unfinished work, never an implicit exclusion.

**Exit**: Every deterministic cell is byte-compared at its valid seam, all six structural cells and producers accounted for, real executable integration passes, and no historic parity claim is made.

### WP-06 — Quality checks and implementation handoff evidence

**Depends**: WP-00..05 and integrated owner test suites.  
**Traceability**: all FR/SC; architecture Technical Context/Implementation Order/Conformance Matrix.

- [x] From target run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; record actual toolchain, exact commands/results and any platform constraints in later F-001 BUILD.md.
- [x] Record fixture counts/integrity and test-to-seam coverage, callable compile tests, subprocess executable discovery, statuses and side-effect evidence; no unexecuted test command is reported passed.
- [x] Recheck one-writer ownership, module cycles, sole main os.Exit, absence of runtime JS/network/source execution and untouched source fixtures/user-owned deletions.
- [x] F-001 alone performs any final module/checksum maintenance after consumer imports exist; verify exact architecture pins remain and record tooling-generated checksum evidence. No dependency owner edits go.mod/go.sum.
- [x] Record historically compatible classifications, selected lifetime/native diagnostic limitations and unfinished blockers. Manual maintainer differential remains out-of-flow, not an automated gate.

**Exit**: Builder evidence supports the scoped acceptance claims; downstream verifier independently decides phase completion.

## Validation Walkthrough / Handoff

Execution order is **F-001 WP-00 (no implementation prerequisite) -> F-002 shared foundation / F-008 error definitions -> WP-01 -> WP-02 alongside distinct leaf-package work -> WP-03 after producer readiness -> WP-04 -> WP-05 -> WP-06**. After foundation release, F-006/F-007 publish their option declarations -> F-002 completes its late projection -> F-001 consumes it at WP-03. Model release never waits for that projection or final CLI wiring. Harness integrity can precede all target code but cannot gate bootstrap; deep implementations remain with owners. Integration is blocked by incomplete producers, not permission to implement reduced alternatives.

Task Decomposer must create an independently schedulable WP-00 bootstrap task owned by F-001 for both module files, with no model/CLI/callable prerequisites, and publish its completion as F-002's foundation-build prerequisite. Keep bootstrap separate from later model-dependent contract tasks and final production integration. Assign all subsequent module/checksum changes to F-001, accepting dependency requirements/evidence from other owners; do not leave module creation unassigned or defer it to WP-03/06. Preserve the consumer-declaration -> projection -> wiring edges above in downstream tasks.

Future Builder should build the Go target only, run dispatch tests with spies first, then constructor/callable and subprocess tests, then declared-seam matrix and complete target checks. Keep expected files immutable and compare raw streams/statuses; never normalize LF/CRLF, reorder JSON, strip ANSI or regenerate target-derived expectations. Preserve unchecked packages in TASKS until verified, and escalate unresolved architecture/fixture contradictions rather than removing them.

## Complexity Tracking

No constitution/workflow violation requiring justification. Integration breadth is explicitly assigned to F-001 by shared architecture; algorithm implementation ownership remains with the eight producing slices.
