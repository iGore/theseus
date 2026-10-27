# Implementation Plan: Report Rendering and Color (F-006)

**Builder integration update 2026-10-27:** Checker receiver helpers and real
producer/render/delivery/executable tests now pass (T029/T031); latest BUILD
checkpoint records matrix/fuzz/QA. Earlier absent-owner dependencies are
historical. Full consumer/final audits are not automatically checked.

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [shared ARCHITECTURE.md](../ARCHITECTURE.md)
**Input**: `specs/report-rendering-color/SPEC.md`; shared architecture §§2–4, Dependency Decisions and Composition Root.

## Summary

Implement all five Go renderers, callable helpers and CLI mutation/formatting under **static-compat-v1**. Preserve ordered JavaScript values, coercion, ordinary-object semantics, JSON escaping, raw CSV/Markdown templates, treeify traversal, summary aggregation, ANSI styles and destructive key mutation. Acceptance is exactly **179 existing byte case/mode cells plus six structural case/mode cells**; it is not 185 byte cells, an assumed full 37×5 fixture product, or authenticated historical parity. Additional contract tests supplement this baseline without changing its counts.

Only this plan is produced at this stage. No source installation/execution, fixture creation/modification, target implementation, or other stage artifact is authorized here.

## Progress Checklist

- [x] Scope confirmed against F-006 SPEC and shared architecture.
- [x] Technical context and dependency decisions grounded in mandatory inputs.
- [x] Ordered work packages, traceability and cross-slice dependencies specified.
- [x] Byte/structural acceptance and integration validation distinguished.
- [x] Workflow gates checked before and after planning.
- [x] Implementation packages WP-01–WP-08 completed and verified downstream.

## Decision Log

- [x] Use architecture-selected Go 1.26.0 module directive/reference go1.26.7, not a toolchain upgrade.
- [x] Faithfully port complete selected treeify 1.1.0 and used chalk 2.4.1 contracts; no generic tree/color renderer substitution.
- [x] Reuse F-002's ordered `model` and JS operations; F-009 alone owns ordered decoding. F-006 owns ordered encoding, not decoding or a parallel JS model.
- [x] Separate helper output, CLI formatted output and stdout LF; formatting/key mutation precedes delivery even with files enabled.
- [x] Stable first-appearance summary ties are a selected compatibility rule; ordinary integer enumeration still applies after reinsertion.
- [x] Architecture's current dependency decisions resolve SPEC Q5 for planning: treeify/chalk faithful selected-rule ports, Node operations through explicit adapters. This is not inherited legacy approval or historical identity.
- [x] Keep research inline because user permits ONLY this file; no `research.md`, contracts, quickstart or data-model artifacts are created.

## Open Questions / Readiness

No unresolved design clarification blocks this bounded plan. Missing authenticated historical runtime/captures remain disclosed limits, not implementation blockers or permission to reduce functionality. Upstream contracts below are execution dependencies: if absent or contradictory, stop the affected package, report `NEEDS CLARIFICATION` to its owner, and do not invent replacement types or silently edit another slice's files.

## Technical Context

**Language/Version**: Go; module `theseus.local/licensechecker`, `go 1.26.0`, reference go1.26.7. Builder records actual toolchain.  
**Primary Dependencies**: stdlib `strings`, `bytes`, `io`, `sort`, `testing`, JSON plumbing behind explicit ordered/UTF-16 adapters; `golang.org/x/term v0.47.0` and indirect `golang.org/x/sys v0.49.0` for architecture-approved terminal detection. No `encoding/csv`, Markdown framework, JS VM or Node subprocess.  
**Storage**: invocation-local ordered records and strings; read-only committed fixtures; no persistence/network at runtime.  
**Testing**: stdlib table tests, byte comparisons, structural assertions, fuzz tests and consumer-seam spies; `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker` from `target/`.  
**Target Platform**: Darwin/Linux POSIX, UTF-8/LF, non-TTY/color false/debug off except explicit tests; isolated compatible terminal/platform cases.  
**Project Type**: shared Go library and CLI leaf packages.  
**Performance Goals**: no numeric throughput/latency target specified; deterministic sequential rendering, no unnecessary whole-graph copies. No invented performance gate.  
**Constraints**: immutable expected fixtures, JS UTF-16/value identity, order/presence preservation; expected errors returned, never process exit from helpers; no global environment mutation. Same records intentionally mutate in CLI coloring, so tests must supply fresh ordered inputs.  
**Scale/Scope**: five renderers; AsTree/AsSummary/AsCSV/AsMarkdown/Print; 37 manifest cases with 33 tree, 37 JSON, 37 CSV, 37 Markdown and 35 summary byte cells; four tree plus two summary structural cells; full additional dependency contracts.

### Planning research (Context7, 2026-10-26)

Actively resolved Go to `/golang/go`, then queried `/golang/go/go1.26.7` for ordered JSON constraints. Retrieved versioned Go language documentation confirms maps are unordered, string range decodes runes, and surrogate halves cannot be rune literals. Consequently ordered keys and UTF-16 storage must be available **before** renderers/encoder; do not use Go map range or rune conversion as an oracle. A follow-up `/golang/go` JSON query returned master/v2 material about HTML/JS escaping, invalid UTF-8 replacement and deterministic map sorting. That unversioned/v2 evidence is only a warning about incompatible defaults, **not** authority to adopt v2 or change the pinned toolchain. Use architecture's narrow ordered encoder and targeted escaping tests; `SetEscapeHTML(false)` alone does not establish compatibility. References: [Go specification](https://go.dev/ref/spec), [encoding/json](https://pkg.go.dev/encoding/json), architecture C7-GO/C7-TERM and chosen dependencies. No new package decision is needed.

## Constitution Check

- [x] No `.specify/extensions.yml`, repository `memory/constitution.md`, or `/memory/constitution.md` found during planning; no executable before/after plan hooks to surface or run.
- [x] No repository setup/update-agent-context scripts found by filename discovery; nothing run. Initial workspace check returned date `2026-10-26` and no optional workflow files.
- [x] Spec-first sequence and ownership retained: only `specs/report-rendering-color/PLAN.md` written; future code belongs under `target/`.
- [x] No live source install/run, target-derived expected bytes, or automated live differential gate.
- [x] Static compatibility and declared departures remain explicit; no historical parity claim.
- [x] Post-design recheck: inline seams below introduce no new scope, gate violation, unresolved clarification or extra artifact. Complexity exception not required.

## Project Structure

Documentation: existing `specs/report-rendering-color/SPEC.md`, this `PLAN.md`; `TASKS.md` and `BUILD.md` remain downstream-owned. Shared architecture/fixtures remain at `specs/ARCHITECTURE.md` and `specs/fixtures/`.

Planned F-006-owned source/test layout:

```text
target/
  rendering.go
  rendering_test.go
  internal/render/
    render.go                 # RenderOptions, Format, mode/newline boundary
    json.go                   # EncodeJSON(Value, indent)
    csv.go
    markdown.go
    tree.go
    summary.go
    *_test.go                 # helper/contract/static-baseline tests
  internal/style/
    style.go                  # support/enabled/level and application styles
    detect.go                 # injected terminal/env/argv/platform profile
    *_test.go
  test/integration/
    rendering_test.go         # rendering-facing integration assertions
```

**Structure Decision**: retain shared architecture's leaf `render`/`style` packages and root thin facade, not a service or `pkg/` hierarchy. `model/`, module files and CLI/delivery production wiring have other owners; do not duplicate or overwrite them. F-001 coordinates integration test file ownership to avoid competing writers.

## Integration Seams and Required Execution Order

| Owner / seam | Required input/output and constraint |
|---|---|
| F-002 → render/style | `model.Value`, `JSString`, `Object`, truthiness/string/property operations, own-key boxing, ordinary get/set/prototype semantics, numeric conversion for literal summary increment; reference identity and integer-index-first keys. Missing vs present Undefined must survive. Request missing primitives from F-002 rather than implement a second model. |
| F-009 → tests/render | `DecodeJSON([]byte)(Value,error)` preserves input order/surrogates/duplicate positions; effective CustomFormat is any Value including errors/strings/arrays, not just a map. Custom predicate is truthy AND nonempty OwnKeys; false inclusion values still produce columns. |
| F-004/F-005 → render | Final restricted ordered records, arbitrary field presence/types, pre-styled sentinels and derivation-specific text. Renderer never reclassifies, reorders fields, filters or sanitizes supplied text. P-011 and P-011-csv remain distinct under every renderer. |
| style → F-002/F-004/F-008/F-001 | `style.New(style.Detect(env))`, Support/Enabled/Level and blue/dim/green/bold.red operations; parsed Color never changes global enabled state. Share one injected production styler as architecture prescribes; consumer interfaces remain consumer-owned. |
| F-006 → F-001 | `render.New(styler).Format(records, RenderOptions)(string,error)`; Value fields JSON/CSV/Markdown/Summary/Color/Out/CustomFormat/CSVComponentPrefix. Do not add Files as a mutation-suppression flag. F-001 refreshes format from ScanResult after scan. |
| F-006 → F-007 | Pass formatted string and same **post-mutation** records. Files > Out > stdout is F-007's responsibility. Format runs even for Files; Out still suppresses mutation if Files wins. Raw out gets no extra LF; stdout adds exactly one LF. |
| Root callable facade | AsTree/AsSummary/AsCSV/AsMarkdown return string/error; Print(writer,records) returns write error and appends exactly one LF to AsTree. Helpers do not apply CLI defaults, color keys, scan or deliver files. F-003 owns Checker construction; coordinate additions without editing checker.go. |

Runtime order: completed scan/policy and callback diagnostics → evaluate `Color && !Out && !(CSV || JSON || Markdown)` → snapshot original keys → per key split at `@`, blue part 0 + dim `@` + green part 1, ordinary assignment then unconditional original deletion → first truthy JSON > CSV > Markdown > Summary > Tree → F-007 delivery. Summary and Files do not suppress mutation. Helpers bypass this CLI mutation stage. Fatal errors return without inventing successful status/stderr; F-001/F-008 own CLI error translation.

## Work Packages

All unchecked items are implementation work, not claims of completion. Each package includes tests and traceable exit criteria.

### WP-01 — Freeze consumer contracts and manifest harness

**Depends**: F-002 shared model/options and F-009 ordered decoder; F-008 fault contract for typed failures. **Trace**: FR-006/010, SC-001/003/004; architecture shared values/ownership.

- [x] Confirm shared operations and style consumers with owning slices; assert order, undefined/null, surrogate storage, identity and ordinary-object behavior through consumer tests.
- [x] Build read-only manifest runner from actual `files` entries, grouping channels per listed mode; validate original tokenized byte lengths/SHA256 before substitutions. Require 37 cases and exact per-mode counts totaling 179 report/stdout pairs, with listed empty stderr and status 0.
- [x] Substitute only declared tokens (`<ROOT>` in both copied input and expected bytes using fresh absolute POSIX root). Never rewrite fixtures, normalize LF, trim, field-sort or generate expected bytes from target output. Decode fixture records/options via F-009, not unordered maps.
- [x] Register precisely the six missing cells below as structural tests; reject any unexpected absent listed file rather than skip. Keep color manifest assertions separate from these counts.

### WP-02 — Ordered JSON encoder

**Depends**: WP-01 shared value readiness. **Trace**: FR-002/006/009, SC-002; architecture EncodeJSON.

- [x] Implement `EncodeJSON(Value, indent)` using Keys order, JS number/string rules and two-space CLI indentation; no HTML escaping or alphabetic map marshal. Cover U+2028/U+2029, ESC, control characters, surrogate pairs/isolated halves, negative zero/nonfinite values.
- [x] Omit undefined/function object fields; emit null for those array slots/nonfinite numbers, own ErrorValue properties only; preserve null; fail on ancestor cycles without rejecting harmless shared references.
- [x] Keep encoder output distinct from CLI JSON + LF. Assert empty `{}` encoder → `{}\n` formatted → `{}\n\n` stdout and all 37 listed JSON cells.

### WP-03 — CSV and Markdown helpers

**Depends**: WP-01. **Trace**: FR-003/004/006/009, SC-002/003; SPEC custom predicate/templates/G-002..006.

- [x] Implement default/custom CSV with truthy optional component prefix; false-valued custom keys included in OwnKeys order. Default license/repository use `value || ''`; custom fields use JS ToString (`undefined`, `null`, recursive array commas).
- [x] Use literal quoting/concatenation and comma/LF joins, never escaping embedded quotes/LF or sanitizing text. Helpers have no terminal LF.
- [x] Implement exact default/custom Markdown prefixes, missing-value coercion and unescaped templates; helper has no terminal LF, CLI adds one.
- [x] Test truthy primitive/array/error custom formats, empty/falsy formats, numeric keys, arrays/null/falsy/missing values, G-002..006 at stated fragment scope, and all 37 CSV plus 37 Markdown cells. G-001 is illustration, not current field-order oracle.

### WP-04 — Tree and summary helpers

**Depends**: WP-01 including ordinary-object/numeric conversion primitives. **Trace**: FR-005/006/009, SC-002; D-TREE/A-ALG.

- [x] Port full treeify 1.1.0 selected contract: own ordered keys, nested arrays/index nodes, null without value suffix, function/default hideFunctions behavior, blank-key `──┐`, ancestor-only identity circular marker, branch/ancestor glyphs and LF per emitted line. Empty root produces empty string; root `.` is not printed.
- [x] Implement summary's ordinary `{}` get/`||0`/increment/set operations for truthy licenses using property coercion; enumerate, stable descending count sort with no lexical tie-breaker, reinsert, then treeify. Test inherited/prototype keys and integer-index reordering, not sanitized dictionary counts.
- [x] Assert documented apples/oranges bytes, skipped falsy licenses, MIT/ISC/array grouping with stable ties, nested functions/null/blank/circular/shared nodes; pass 33 existing tree and 35 existing summary byte cells plus all six structural cells.

### WP-05 — Shared chalk-compatible style profile

**Depends**: WP-01; F-002 Environment/Support consumers and architecture-approved x/term module pin available from shared module owner. **Trace**: FR-008, SC-002/004; D-COLOR, architecture style policy.

- [x] Implement independent Support/Enabled/Level and complete application-used blue/dim/green/bold.red style composition, conflicting precedence, multiargument spacing, nested resets and newline/platform behavior.
- [x] Implement injected argv/FORCE_COLOR/TERM/TTY/platform support detection using x/term only for FD probing; tests never depend on developer terminal or mutate process-global env. Expose support object/false as required by F-002, not a lossy bool.
- [x] Assert color manifest's exact selected normal-key/sentinel bytes and disabled-global records; structurally test scoped empty segment, resets/detection/platform/full reports without claiming authenticated historical ANSI identity. Preserve preexisting ANSI and JSON ESC encoding.

### WP-06 — CLI mutation, dispatch and newline boundaries

**Depends**: WP-02–WP-05. **Trace**: FR-001/007/008/009, SC-002/003.

- [x] Implement Format and eligibility before dispatch; use original Keys snapshot, JS split and ordinary assignment then unconditional delete. Test same-key disappearance with disabled styling, scoped version loss, absent version parts, collisions and newly assigned/deleted-key effects. Do not correct keys or clone away observable mutations.
- [x] Assert all-flags truthy selects JSON and Files never skips formatting. Truthy Out/JSON/CSV/Markdown suppress mutation; Summary/Files do not. Verify input/order after mutation as well as final string. (Files integration: TestExecutableExportSelectedColorRules and TestPipelineContractFiveModesFourDestinations.)
- [x] Assert helper/format/stdout boundary table: JSON + LF; CSV unchanged; Markdown + LF; tree/summary unchanged with per-line LF; downstream stdout always + one LF. Empty records receive each mode's specific formula.

### WP-07 — Public facade and cross-slice integration

**Depends**: WP-06; F-001 production CLI, F-003 Checker construction, F-004/F-005 records, F-007 delivery, F-009 refreshed format seams. **Trace**: FR-001/006/008/009, SC-003/004.

- [x] Add rendering.go thin callable wrappers, AsTree/AsSummary/AsCSV/AsMarkdown and Print writer behavior without defaults/key coloring; propagate errors and writer failures.
- [x] Coordinate F-001's concrete renderer/shared styler wiring and stage-order spies; no edits to other owners' production files. Verify rendering occurs after completed callback diagnostics and before delivery, and is unreachable after terminal scan/policy failure.
- [x] Verify F-007 receives post-color records even when files wins, raw formatted bytes for out and one stdout LF; use consumer spies until delivery implementation exists, then actual target integration tests.
- [x] Independently render P-011 and P-011-csv in all modes from each fixed original input/options; selecting CSV alone must never apply derivation sanitation. Verify effective CustomFormat refresh after load and preservation of upstream bold.red sentinel values when key mutation is suppressed.

### WP-08 — Acceptance closure and evidence handoff

**Depends**: WP-01–WP-07 and integration peers ready. **Trace**: FR-010, SC-001–004; SPEC Conformance Matrix.

- [x] Run all 179 existing byte cells: tree 33, JSON 37, CSV 37, Markdown 37, summary 35. Compare each listed report/stdout as bytes, listed stderr empty/status 0 at successful seam. Do not infer scan/graph correctness or full executable provenance from this renderer-only acceptance.
- [x] Pass six structural cells below alongside additional limited-contract tests; structural tests never replace a listed byte comparison. Keep full renderer functionality, not fixture-specific branches.
- [x] Run targeted tests, full `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker` in target; report unavailable dependencies distinctly from passed tests. Add bounded fuzz/property checks for ordering/coercion/escaping/identity and absence of unexpected panics on supported values.
- [x] Builder records actual toolchain, commands/results, static port source URLs/hashes/notices, selected dependency profiles and compatible departures in its own BUILD.md/target notices. Task Decomposer creates TASKS.md later; neither is produced by Planner.
- [x] Recheck conformance: no authenticated source-identical claims, fixture rewrites, CSV repairs, ANSI stripping, scoped fixes, invented mode files or source execution. Maintainer live differential testing stays out-of-flow, never an automated phase gate.

Builder status 2026-10-27: leaf acceptance is implemented; shared numeric-conversion consumer audit, concrete CLI/delivery stage-order wiring and executable QA remain unchecked. See BUILD.md and TASKS T004/T029/T031/T033. Existing F009 APIs are orderedjson/customformat; rendering tests consume them rather than creating another decoder. Checked refresh/profile evidence is the concrete loaded-format consumer seam, not a finished CLI. Source snippets were read over HTTP only, not run or installed.

## Dependencies and Parallelism

Critical path: shared model/decoder → WP-01 → WP-02/03/04/05 → WP-06 → WP-07 → WP-08. WP-02, WP-03, WP-04 and WP-05 may run independently after shared contracts are available, with disjoint files. Style is an early producer for F-002 defaults, F-004 normalization and F-008 diagnostics; do not wait for those consumers' full feature completion to implement injected style tests. F-009 decoder is needed for ordered fixture loading, but no installed graph/scan run is needed for standalone renderer tests. Executable integration waits for F-001/F-007; interim spies do not count as final executable validation.

## Validation Matrix: Six Unlisted Structural Cells

Use unchanged case input/fixed options, assert structure/order/value, per-emitted-line LF and stdout = formatted + one LF. These are structural contracts, **not new byte goldens**.

| Cell | Required assertions |
|---|---|
| M-missing-fields/tree | Sole `foo` node without children; no invented license/repository/sentinel. |
| M-array/tree | `dual@1` → nested licenses array → `0: MIT`, `1: ISC` in order, not flattened commas. |
| M-quotes-newlines/tree | `a@1`, licenses MIT before description; preserve literal quote and embedded LF in `a"b\nc`. |
| M-quotes-newlines/summary | Exactly one MIT group count 1; description never groups. |
| M-sanitized-text/tree | `text@1`, licenses MIT before licenseText `'A' B C`; no re-derivation. |
| M-sanitized-text/summary | Exactly one MIT group count 1; licenseText never groups. |

**Exit criterion**: all owned work-package checklists and dependency-backed validation pass; exactly 179 existing byte cells and these six structural cells pass, plus required helper/color/limited-contract assertions. Every renderer and style surface remains **compatible** under static-compat-v1, with exact selected static bytes mandatory and historical parity expressly unproven.
