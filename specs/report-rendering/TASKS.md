# Implementation Tasks: Report Rendering (F-009)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. Tests are target-only; never execute the source.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 31 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 18 |
| Validation | 3 |
| Polish / cross-cutting | 6 |
| Executable wiring and verification | 4 |
| Parallel opportunities | 4 |
| MVP scope (P1 stories) | 13 |

## Task Format Rules

Each checklist entry has a sequential ID, exact implementation and test paths, a signature, dependencies, concrete test cases and acceptance reference. Tests are written first. Existing `Tree`, `treePrefix`, `treeKeys`, `treeString`, `RenderRecords`, `RenderJSON`, `records.Table`, and `delivery.DeliverRoot` already exist: extend or reuse them rather than creating duplicate implementations. Proposed new signatures may use existing types and explicit error returns; adjust only where necessary to preserve their contracts.

## Phase 1 — Setup

No tasks: shared setup belongs to earlier use cases.

## Phase 2 — Foundation

No tasks: shared packages already exist; F-009's JSON-output extension is story work.

## Phase 3 — Story: Render records (Priority: P1)

- [x] T001 [US1] Extend `func jsonString(s string) string` in `target/internal/report/json.go` and test in `target/internal/report/json_test.go` for JS JSON string escaping, retaining existing function rather than duplicating it.
  Depends: none
  Test: `jsonString("<>&\n\"")` → `"\"<>&\\n\\\"\""`; U+2028 remains literal.
  Acceptance: WP1, FR-002.
- [x] T002 [US1] Implement `func EmitJSONValue(v jsvalue.Value, depth int) (string, error)` in `target/internal/jsvalue/json_emit.go` with its private recursive helpers and tests in `target/internal/jsvalue/json_emit_test.go`; preserve own-key order, omission, array holes, callable toJSON, identity/cycles and JS number semantics.
  Depends: T001; existing `jsvalue.Value`, `Object.OwnKeys`.
  Test: `{x:undefined,y:[undefined]}` at depth 0 → `"{\n  \"y\": [\n    null\n  ]\n}"`; shared acyclic references serialize twice; cyclic reference → TypeError `Converting circular structure to JSON`; BigInt → TypeError `Do not know how to serialize a BigInt`.
  Acceptance: WP1, FR-002/008; native object and array representation gaps require explicit compatible extensions, not Go-map serialization.
- [x] T003 [US1] Implement `func JSONStringify(v jsvalue.Value) (string, error)` in `target/internal/jsvalue/json_emit.go` with tests in `target/internal/jsvalue/json_emit_test.go`, delegating to the emitter without a report suffix.
  Depends: T002
  Test: `{}` → `"{}"`; `{a:{x:undefined,y:[undefined]}}` → `"{\n  \"a\": {\n    \"y\": [\n      null\n    ]\n  }\n}"`.
  Acceptance: WP1, FR-002.
- [x] T004 [US1] Extend `func treePrefix(key string, last bool) string` in `target/internal/report/tree.go` and tests in `target/internal/report/tree_test.go` as the prefix leaf of the treeify 1.1.0 indexed-code port.
  Depends: none
  Test: `("foo",false)` → `"├─ foo"`; `("",true)` → `"└──┐"`.
  Acceptance: WP2, FR-003.
- [x] T005 [US1] Extend `func treeKeys(obj *TreeObject) ([]TreeProperty, error)` in `target/internal/report/tree.go` and `target/internal/report/tree_extra_test.go` to port treeify 1.1.0 dynamic `hasOwnProperty` filtering, inherited enumeration and sparse own-key order.
  Depends: none
  Test: own keys inserted `10,2,x` → `2,10,x`; empty null-prototype object → `[]`; null-prototype object with `x:1` → `TypeError: obj.hasOwnProperty is not a function`; callable shadow returning false → `[]`.
  Acceptance: WP2, SPEC Treeify traversal.
- [x] T006 [US1] Extend `func treeString(v any) (string,error)` in `target/internal/report/tree.go` and `target/internal/report/tree_extra_test.go` to use JS scalar coercion and typed conversion errors.
  Depends: none
  Test: `Undefined{}` → `"undefined"`; `TreeSymbol{}` → `TypeError: Cannot convert a Symbol value to a string`; `false` → `"false"`.
  Acceptance: WP3, FR-003/008.
- [x] T007 [US1] Extend `func Tree(value any) (string, error)` in `target/internal/report/tree.go` and `target/internal/report/tree_test.go`, porting treeify 1.1.0 path-local cycle traversal, Date children and no partial return.
  Depends: T004, T005, T006
  Test: TC-008 `[{}]` → `"└─ 0\n"`; `{foo:{licenses:"MIT"}}` → `"└─ foo\n   └─ licenses: MIT\n"`; `r.self=r` → `"└─ self (circular ref.)\n"`; shared non-ancestor references each expand; `{a:{hasOwnProperty:"shadow",x:1}}` → TypeError and `""`.
  Acceptance: WP3, SPEC Treeify traversal including all worked examples.
- [x] T008 [US1] Extend `func RenderRecords(rs []records.Record) (string, error)` in `target/internal/report/tree.go` and `target/internal/report/tree_test.go` to adapt actual ordered records and nested JS values to `Tree` without losing identity, missing values or enumeration.
  Depends: T007; existing `records.Table`.
  Test: record `foo` with field `licenses=MIT` → `"└─ foo\n   └─ licenses: MIT\n"`; empty slice → `""`.
  Acceptance: WP3, FR-007.
- [x] T009 [US1] Implement `func CSVHeader(format jsvalue.Value, prefix jsvalue.Value) (string, error)` in `target/internal/report/csv.go` and test in `target/internal/report/csv_test.go`.
  Depends: none
  Test: TC-002 no format → `"\"module name\",\"license\",\"repository\""`; TC-005 format keys `name,description,pewpew`, prefix `main-module` → `"\"component\",\"module name\",\"name\",\"description\",\"pewpew\""`; `{x:false}` → `"\"module name\",\"x\""`.
  Acceptance: WP4, FR-005.
- [x] T010 [US1] Extend `func CSVRow(record records.Record, format jsvalue.Value, prefix jsvalue.Value) (string, error)` in `target/internal/report/csv.go` to honor `records.Record.IsNull`, and test in `target/internal/report/csv_test.go`.
  Depends: none
  Test: TC-009 `foo,MIT,/path/to/foo` → `"\"foo\",\"MIT\",\"/path/to/foo\""`; TC-010 `foo,{}` → `"\"foo\",\"\",\"\""`; custom `{x:false}` with absent x → `"\"foo\",\"undefined\""`; `x='a"b'` → `"\"foo\",\"a\"b\""`; `Record{ID:"foo", IsNull:true}` in default mode → `""` and `TypeError: Cannot read properties of null (reading 'licenses')`; same record with custom `{x:false}` → `""` and `TypeError: Cannot read properties of null (reading 'x')`. Through `AsCSV`, each null-record error returns `""` without the internally prepared header.
  Acceptance: WP4, FR-005/008 and SPEC Renderer failures; no CSV escaping or partial report.
- [x] T011 [US1] Implement `func AsCSV(table *records.Table, format, prefix jsvalue.Value) (string, error)` in `target/internal/report/csv.go` and test in `target/internal/report/csv_test.go`.
  Depends: T009, T010
  Test: TC-009 `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` → `"\"module name\",\"license\",\"repository\"\n\"foo\",\"MIT\",\"/path/to/foo\""`; TC-004/005 synthetic abbrev row must match SPEC's exact first two lines; empty map → header only; nil map → TypeError.
  Acceptance: WP4, TC-002/004/005/009/010; complete custom/default/prefix fixture examples, no terminal LF.
- [x] T012 [US1] Extend `func MarkdownRecord(record records.Record, format jsvalue.Value) (string, error)` in `target/internal/report/markdown.go` to honor `records.Record.IsNull`, and test in `target/internal/report/markdown_test.go`.
  Depends: none
  Test: TC-011 `foo,MIT,/path/to/foo` → `"[foo](/path/to/foo) - MIT"`; `{foo:{}}` → `"[foo](undefined) - undefined"`; custom `{x:false}` with repository `/x` → `" - **[foo](/x)**\n    - x: undefined"`; `Record{ID:"foo", IsNull:true}` in default and custom `{x:false}` modes → `""` and `TypeError: Cannot read properties of null (reading 'repository')`. Through `AsMarkDown`, a preceding valid record followed by this null record → `""` and the same error, not a partial report.
  Acceptance: WP5, FR-005/008 and SPEC Renderer failures.
- [x] T013 [US1] Implement `func AsMarkDown(table *records.Table, format jsvalue.Value) (string, error)` in `target/internal/report/markdown.go` and test in `target/internal/report/markdown_test.go`.
  Depends: T012
  Test: TC-003 synthetic abbrev → `"[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC"`; TC-006 custom first line → `" - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**"`; empty map → `""`; nil map → TypeError.
  Acceptance: WP5, TC-003/006/011 and complete default/custom examples.

## Phase 4 — Story: Summarize licenses (Priority: P2)

- [x] T014 [US2] Implement `func CountLicenses(table *records.Table) (*jsvalue.Object, error)` in `target/internal/report/summary.go` and test in `target/internal/report/summary_test.go`, using ordinary-object inherited/setter semantics rather than a clean dictionary.
  Depends: none; existing `jsvalue.Object` and `records.Table`.
  Test: `a:MIT,b:ISC,c:MIT` → own counts `MIT=2,ISC=1`; `__proto__` → no own key; `constructor` → own NaN; `[]` → own empty-string key with count 1; null record → TypeError.
  Acceptance: WP6, SPEC Summary special keys.
- [x] T015 [US2] Implement `func SortCounts(counts *jsvalue.Object) *jsvalue.Object` in `target/internal/report/summary.go` and test in `target/internal/report/summary_test.go`; stable descending numeric sort, followed by ordinary JS key enumeration.
  Depends: T014
  Test: counts inserted `10:1,2:1,MIT:2` → final own keys `["2","10","MIT"]`; `MIT:1,ISC:1` → `["MIT","ISC"]`.
  Acceptance: WP6, FR-004.
- [x] T016 [US2] Implement `func AsSummary(table *records.Table) (string, error)` in `target/internal/report/summary.go` and test in `target/internal/report/summary_test.go`.
  Depends: T007, T014, T015
  Test: TC-012 `{foo:{licenses:'MIT'}}` → `"└─ MIT: 1\n"`; `MIT,ISC,MIT` → `"├─ MIT: 2\n└─ ISC: 1\n"`; `constructor,toString` → `"├─ constructor: NaN\n└─ toString: NaN\n"`; `hasOwnProperty` → TypeError with empty return.
  Acceptance: WP7, FR-004/008 and complete realistic summary.

## Phase 5 — Story: Preserve renderer failures (Priority: P2)

- [x] T017 [US4] Extend `func RenderJSON(rs []records.Record) (string, error)` in `target/internal/report/json.go` and `target/internal/report/json_test.go` to adapt ordered records through the shared JSON emitter, retain its existing report LF, and propagate errors without partial output.
  Depends: T003; existing `records.Table`.
  Test: empty records → `"{}\n"`; one record `edge@1.0.0` with `licenses=hasOwnProperty,path=/render-error` → `"{\n  \"edge@1.0.0\": {\n    \"licenses\": \"hasOwnProperty\",\n    \"path\": \"/render-error\"\n  }\n}\n"`; cyclic field → TypeError and `""`.
  Acceptance: WP1/8, FR-002/008 and controlled JSON example.

## Phase 6 — Story: Preserve helper behavior (Priority: P3)

- [x] T018 [US3] Implement `func Print(value any, log func(string)) error` in `target/internal/report/print.go` and test in `target/internal/report/print_test.go`; invoke log only after `Tree` succeeds.
  Depends: T007
  Test: TC-001 function is callable; TC-007 `[{}]` → log called once with `"└─ 0\n"` (console adds its own LF); shadowed predicate → TypeError and zero log calls.
  Acceptance: WP3, TC-001/007 and FR-008.

## Phase 7 — Validation

- [x] T019 Implement `func NewRenderer() *Renderer` in `target/internal/report/renderer.go` and test in `target/internal/report/renderer_test.go`.
  Depends: none
  Test: `NewRenderer()` → non-nil renderer with no filesystem or stream side effects.
  Acceptance: WP8, architecture composition boundary.
- [x] T020 Implement `func (r *Renderer) Render(table *records.Table, opts RenderOptions) (string, error)` in `target/internal/report/renderer.go` and test in `target/internal/report/renderer_test.go`.
  Depends: T008, T011, T013, T016, T017, T019
  Test: TC-013 synthetic selected IDs `[readable-stream@1.1.14,y18n@3.2.1]` → JSON parses to those keys in that order; JSON+CSV on empty table → `"{}\n"`; CSV alone → `"\"module name\",\"license\",\"repository\""`; Markdown empty → `"\n"`; summary/tree empty → `""`; summary hasOwnProperty → TypeError and `""`.
  Acceptance: WP8, FR-001–008; test complete five SPEC fixture reports, mixed flags including both transformed license texts, and every precedence branch.
- [x] T021 Implement `func TestRenderCompleteScanF009(t *testing.T)` in `target/cmd/license-checker/realistic_f009_test.go` to exercise the actual scan, selected-table and renderer boundaries using real fixture files and literal SPEC expected bytes.
  Depends: T020; F-005/F-006/F-007/F-008 existing stages.
  Test: `/scan` fixture with custom format, JSON/tree/summary/CSV/Markdown → each complete corresponding SPEC report, including specified final LF; JSON+CSV → collision JSON with both changed `licenseText` values; beta mutation summary → TypeError and empty report, JSON → complete mutated JSON plus one report LF.
  Acceptance: WP9, SC-002/003; replace `/scan` path in expected strings with fixture root consistently, preserving relative paths.

## Phase 8 — Polish & Cross-Cutting

Verifier repair tasks are appended after the previously completed T023 so completed task IDs and evidence remain stable. Their wiring and binary verification remain the final two tasks.

## Phase 9 — Executable wiring and verification

- [x] T022 Implement `func renderReport(table *records.Table, options *jsvalue.Object, format jsvalue.Value) (string, error)` in `target/cmd/license-checker/main.go` and wire it into the existing completion tail in `target/cmd/license-checker/normal.go`, replacing direct renderer selection while preserving policy, callback and existing actual stdout delivery.
  Depends: T020, T021; existing `delivery.DeliverRoot` and `delivery.PresentCallbackError`.
  Test: in `target/cmd/license-checker/realistic_f009_test.go` (`TestRenderReportSelection`), selected `edge@1.0.0` with JSON+summary → exact JSON report from T017; summary alone → `TypeError: obj.hasOwnProperty is not a function`, no report and no `Found error` caused by renderer.
  Acceptance: WP9, architecture stages 8–10; retain preexisting sink, never add a fake sink; wire renderer before any output/copy destination creation and preserve fatal category/message.
- [x] T023 Implement `func TestExecutableReportExamples(t *testing.T)` in `target/cmd/license-checker/executable_f009_test.go`, building `./cmd/license-checker` and running real temporary input files; compare complete stdout, stderr and status.
  Depends: T022; existing `delivery.DeliverRoot`.
  Test: `/render-error` fixture `--json --summary --no-color` → T017 JSON plus one LF, stderr `""`, status 0; `--summary --no-color` → stdout `""`, stderr `"TypeError: obj.hasOwnProperty is not a function\n"`, status 1; with absent `--out` and `--files`, both destinations remain absent. Real `/scan` fixture: run each of JSON, tree, summary, CSV and Markdown, mixed JSON+CSV and default/custom prefix variants; stdout equals its complete SPEC report plus one LF, stderr `""`, status 0; replace absolute `/scan` consistently with temporary root. Also build and invoke `--help`: stdout `""`, exact F-001 help stderr, status 0; run `go test ./...`.
  Acceptance: WP9, all complete executable examples and controlled error; no original-system execution or generated source goldens.

## Phase 10 — Verifier repairs

- [x] T024 Correct `func QuoteJSONString(s string) string` in `target/internal/jsvalue/json_emit.go`, tested through `JSONStringify` in `target/internal/jsvalue/json_emit_test.go`, so an escaped U+2028/U+2029 is not confused with literal backslash-u text.
  Depends: T002
  Test: six ASCII bytes `\u2028` → JSON bytes `"\\u2028"` and decoding restores the original; actual U+2028 → quoted literal U+2028; repeat for U+2029.
  Acceptance: SPEC FR-002; `TestJSONStringEscapedSeparators` checks round-trip and literal separator output.
- [x] T025 Correct `func jsonString(s string) string` in `target/internal/report/json.go` to delegate to `jsvalue.QuoteJSONString`, tested in `target/internal/report/json_test.go`.
  Depends: T024
  Test: six ASCII bytes `\u2028` → JSON bytes `"\\u2028"`, decoding restores the six bytes; actual U+2028 → quoted literal U+2028; repeat for U+2029.
  Acceptance: SPEC FR-002; `TestJSONStringLiteralEscapes` checks round-trip and literal separator output.
- [x] T026 Implement `func NewNamespacesOrdered(entries []string, console *Console) *Namespaces` in `target/internal/diag/namespaces.go` and test in `target/internal/diag/namespaces_test.go`, preserving entry order when normalizing differently cased DEBUG option keys.
  Depends: none; existing `diag.NewNamespaces`.
  Test: ordered entries `["DEBUG_COLORS=true","debug_colors=false"]` → normalized colors option false; reversed entries → true; each repeated 100 times yields the same value.
  Acceptance: architecture debug 3.2.7 compatibility; `TestOrderedDebugOptions` exercises constructor together with lookup.
- [x] T027 Correct `func (n *Namespaces) option(name string) bool` in `target/internal/diag/namespaces.go` and test in `target/internal/diag/namespaces_test.go` to use the normalized deterministic options rather than Go map iteration.
  Depends: T026
  Test: `NewNamespacesOrdered(["DEBUG_COLORS=true"], console).option("colors")` → true; ordered collisions true then false → false, reversed → true, each over 100 repetitions.
  Acceptance: architecture debug 3.2.7 compatibility; `TestOrderedDebugOptions` covers option behavior.
- [x] T028 Extend `func runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/normal.go` to pass ordered `os.Environ()` entries to `diag.NewNamespacesOrdered`, with a targeted test in `target/cmd/license-checker/normal_test.go`.
  Depends: T026, T027
  Test: controlled process environment ordered `DEBUG=license-checker:error`, `DEBUG_COLORS=true`, `debug_colors=false`, `DEBUG_HIDE_DATE=1`, with a callback error → debug stderr has no ANSI escape; reverse the colliding entries → debug stderr contains the ANSI color prefix. Assert full controlled debug line and its destination independently of callback presentation.
  Acceptance: F-008 carryover deterministic DEBUG_COLORS casing; `TestNormalOrderedDebugEnvironment` in `target/cmd/license-checker/normal_test.go` covers both ordered collision cases at the command boundary.
- [x] T029 Implement `func WriteReportFile(path string, report string) error` in `target/internal/delivery/file.go` and test in `target/internal/delivery/file_test.go` with real filesystem writes and parent creation.
  Depends: none; existing `delivery.DeliverRoot`.
  Test: absent nested destination with `"{}\n"` → file `"{}\n"`; overwrite with `"csv"` → `"csv"`; regular-file parent → non-nil error.
  Acceptance: SPEC `--out` contract; `TestWriteReportFile` covers these cases; Builder records current T029 traceability and test evidence in `specs/report-rendering/BUILD.md`.

## Phase 11 — Repair wiring and binary verification

- [x] T030 Extend `func runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/normal.go` and test in `target/cmd/license-checker/normal_test.go` to route a successfully rendered report to `delivery.WriteReportFile` when `--out` is set.
  Depends: T022, T028, T029
  Test: empty selected JSON with absent nested `--out` → file `"{}\n"`, stdout `""`, stderr `""`, status 0; summary `hasOwnProperty` with absent output → stdout `""`, stderr `"TypeError: obj.hasOwnProperty is not a function\n"`, status 1 and no destination.
  Acceptance: SPEC FR-008; `TestNormalOutAndRenderFailure` covers both cases; only render before writes; Builder records current T030 traceability and test evidence in `specs/report-rendering/BUILD.md`.
- [x] T031 Extend `func TestExecutableReportExamples(t *testing.T)` in `target/cmd/license-checker/executable_f009_test.go` to build the actual executable and run canonical and mutated-beta realistic fixtures as real files, checking complete stdout, stderr, status, output file bytes and destination absence.
  Depends: T021, T024, T025, T030
  Test: canonical `/scan` fixture with JSON, tree, summary, custom CSV, custom Markdown, mixed JSON+CSV, default CSV/Markdown and both CSV prefix examples, each with absent nested `--out` → exact corresponding complete SPEC report file bytes, stdout `""`, stderr `""`, status 0. Mutate beta manifest to `{"name":"beta","version":"1.0.0","url":{"web":"https://beta.example"},"licenses":["hasOwnProperty"]}\n`: `--summary --no-color --out <absent>` → stdout `""`, stderr `"TypeError: obj.hasOwnProperty is not a function\n"`, status 1, destination absent; `--json` → exact complete 13-record mutated JSON plus two LF on stdout, stderr `""`, status 0; with `--out` → same JSON plus one LF in file, stdout and stderr `""`, status 0. Substitute temporary fixture root consistently for `/scan` in the literal expected outputs.
  Acceptance: SPEC complete examples and realistic fixture renderer error and JSON success, FR-001/002/008; executable test is present; no source execution; Builder records current T031 traceability and test evidence in `specs/report-rendering/BUILD.md`.

## Implementation Strategy

- **Evidence reconciliation**: previously bundled T024–T028 were split and renumbered T024–T031; earlier `BUILD.md` references use historical IDs. Reconciliation tests cover the earlier gaps, including T028's `TestNormalOrderedDebugEnvironment`. T010 and T012 are complete and verified for null-record behavior.
- **Recommended start**: T001–T006 are independent except T002's dependency; reuse existing implementations and extend their tests first.
- **Risk areas**: JS exotic values and `toJSON` need representations beyond existing tagged values; preserve identity and callable behavior without a general interpreter. Historic installed graph is unavailable: TC-002–006 and TC-013 use exact synthetic predicates, not a claim of historical replay.
- **Carryover risks**: F-008 T021/T022/T024 were left open: missing debug `Error:` heading, stderr-TTY color fallback, and nondeterministic `DEBUG_COLORS` casing. T026–T028 address the casing risk; do not claim the other two fixed without evidence. Do not edit frozen F-008 artifacts.
- **Handoff checklist**: all P1 tasks complete; all runnable validation passes; Builder updates `specs/report-rendering/BUILD.md` with explicit current-ID traceability and test evidence for T029 (file writer), T030 (`--out` wiring) and T031 (executable fixture verification), distinguishing older historical IDs. Checklist counts: US1 13, US2 3, US3 1, US4 1; total story tasks 18. Setup 0, foundation 0, validation 3, polish 6, wiring and executable verification 4, total 31. MVP US1 T001–T013 (13 tasks), plus integration and executable dependencies.
