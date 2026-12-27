# Build: Report Rendering

## Implementation Scope

- T001–T008: JSON string escaping, ordered JS value emitter, treeify prefix, key filtering, coercion and traversal, and ordered record adaptation in `target/internal/jsvalue` and `target/internal/report`.
- T009–T016: CSV, Markdown, license counting, sorting and summary helpers in `target/internal/report`.
- T017–T023: shared JSON emitter integration, print, renderer dispatch, command wiring and full realistic scan and executable example tests.
- Current T024–T028: JSON string escaping and ordered debug environment compatibility.
- Current T029–T031: real `--out` report writes, render-before-write wiring, and built-executable file-output verification. Earlier evidence below refers to the historical, pre-renumbering T024–T028 bundle.

## Build Steps

Implemented and tested tasks in ID order, reusing existing tree traversal and reading indexed `node_modules/treeify/treeify.js` via CodeGraphContext. The existing realistic tree fixture test compares the complete SPEC tree, including line endings.

Added CSV header, row and table composition, Markdown record and table composition, then summary counting, sorting and rendering in task order.

Extended JSON rendering and print, added renderer selection, exercised an on-disk controlled failure fixture, then wired selection before the existing stdout sink and added real binary tests.

Added complete `/scan` fixture comparisons at the renderer, in-process command, and built-executable boundaries. Tests read the literal frozen SPEC example blocks as expected bytes, replace `/scan` with the temporary fixture root, and preserve the specified report and stdout line endings.

Added failing escape and debug precedence tests before correcting the shared JSON emitter and ordered environment adapter; added failing filesystem and CLI tests before implementing file writes and wiring them after successful rendering. Extended the real executable fixture tests for all named output files and mutated-beta paths.

Revisited T002, T007 and T009–T014 in order: added exact direct and synthetic historical cases, extended array `toJSON`, enabled direct native-array tree input, and represented a null record for summary property-access failure. Indexed treeify source was read through CodeGraphContext; no application source was read or run.

## Test Evidence

- Added JSON escaping, ordered omission, shared/circular references, BigInt, wrapper, tree prefix/key/coercion, Date, failure and nested record identity tests.
- Ran `go test ./...` from `target/` after each task: all packages passed.
- Ran `go build ./...` from `target/`: passed.
- Existing `TestTreeRealisticFixture` passed against the complete literal `/scan` tree.
- T009–T016: added focused CSV, Markdown and summary tests; `go test ./...` passed after each task, and `go build ./...` passed after T016.
- T017–T023: `go test ./...` passed after each implementation increment, including binary tests for JSON/summary precedence, controlled summary failure, absent destinations and exact help; `go build ./...` passed. Tests do not invoke the original source.
- Final validation: `go test ./...` and `go build ./...` passed from `target/`. Complete JSON, tree, summary, custom CSV and Markdown, mixed flags, mutated beta JSON/failure, default formats and prefix examples were compared; executable assertions include streams, status and destination absence on failure.
- T024–T028: targeted red tests observed for JSON escapes, ordered debug options, missing writer and missing `--out` routing. `go test ./...` passed after each task; final `go build ./...` passed. Built-executable tests verify every named `/scan` file report and mutated-beta file/stdout/error cases.
- Reconciliation T002, T007, T009–T014: added exact shared-reference, sparse array, callable `toJSON`, tree direct/cycle, CSV header/row/synthetic abbrev, Markdown missing/synthetic abbrev, and summary empty-array/null-record assertions. `go test ./...` passed after each task and `go build ./...` passed; existing realistic tree and report fixture tests remain green. Historic installed-graph replay is not claimed.
- Reconciliation T015, T016, T024, T025, T028: added exact tie-order, summary NaN and failure, escaped-versus-literal U+2028/U+2029 byte assertions, and controlled subprocess tests of both environment collision orders and full debug stderr lines. The implementations already existed and passed these new tests; no production change was needed. `go test ./...` passed after each task and `go build ./...` passed.
- Reopened T010/T012: added default/custom null-record tests at both row and table boundaries. Each targeted test failed before its fix; `go test ./...` passed after each task and `go build ./...` passed at the end.

## Residual Risks

- Additional tests are needed for JSON callable `toJSON`, sparse array properties and JS numeric extremes. The emitter does not model every possible callable or array representation; integration through `RenderJSON` is assigned to T017.
- Adapter currently cannot carry all JS prototype, nonenumerable, function or accessor metadata from `jsvalue.Object`, and native slice identity is limited. Tree key handling for inherited callable predicate overrides needs additional coverage.
- F-008 carryover debug `Error:` heading and stderr-TTY color fallback remain unaddressed. Current T026–T028 resolve only ordered debug option precedence.
- Full F-010 delivery semantics, including copy mode and detailed sink error diagnostics, are not established by these F-009 tasks; `--out` write errors currently return status 1 without a formatted diagnostic.
- The complete example tests read `specs/report-rendering/SPEC.md` at runtime; running those tests outside this repository without the specification file is not supported. Focused helper tests do not cover every example in T009–T016.
- `records.Record.IsNull` covers CSV, Markdown and summary null-record errors; JSON and tree record adapters have not been extended to honor that representation. Exotic primitive coercion, sparse arrays, symbol property identity and non-ASCII string format-key enumeration require further coverage; `concatValue` relies on the existing limited JS coercion implementation.

## Traceability

- T001–T003: SPEC FR-002/008 and architecture ordered JSON emitter.
- T004–T007: SPEC Treeify traversal, FR-003/008 and indexed treeify 1.1.0.
- T008: SPEC FR-007, retaining ordered record values for tree rendering.
- T009–T013: SPEC FR-005 and WP4/WP5 CSV and Markdown rules.
- T014–T016: SPEC FR-004/008 and WP6/WP7 summary counting, ordering and tree output.
- T017–T020: SPEC FR-001–003/008, JSON failure propagation, print and format precedence.
- T021–T023: SPEC complete realistic and controlled failure examples; wired `renderReport` before `delivery.DeliverRoot`.
- T024–T025: FR-002 JSON escaping; T026–T028: ordered debug environment compatibility.
- T029–T031: FR-008 render-before-write, SPEC complete `--out` report bytes and mutated-beta failure behavior.
