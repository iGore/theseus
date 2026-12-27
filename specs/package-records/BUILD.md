# Build: Package Records (F-006)

## 1. Implementation Scope

- T001–T008: ordered record table and constructors, JS ID coercion and field inclusion, repository normalization, and evidence path/text/copyright primitives under `target/internal/records`.
- T009–T016: notice selection predicate, declaration/README helpers, injectable evidence filesystem port, and metadata/custom/path projection helpers.
- T017–T024: evidence enrichment, node assembly, graph traversal and extractor boundary; checked existing resolver root handling with real temporary fixtures.
- T025–T037 (current numbering): reader and synthetic-root boundaries, integer-key ordering, evidence errors, realistic and synthetic extraction, actual CLI stage bindings and executable tests.

## 2. Build Steps

- Implemented or verified primitives in task order, adding task-specific tests alongside them.
- Existing evidence helpers already passed the requested T006–T008 examples and were retained.

## 3. Test Evidence

### Historical execution notes

The following notes retain the task IDs used when each run was performed. T025–T037 were subsequently renumbered and clarified; these historical IDs are not claims about the current checklist.

- Ran `go test ./...` from `target/` after each of T001–T008; all packages passed each run.
- After `gofmt`, ran `go test ./...` and `go build ./...` from `target/`; both passed.
- Tests cover stable overwrite order, undefined ID coercion, null format error, private field truthiness, URL replacements, paths, CSV text, and copyright filtering.
- Tests and implementation for new functions were added in the same edit; no separate failing test run was captured.
- Ran `go test ./...` from `target/` after each of T009–T016; all packages passed each run. Tests and implementations were added together, so no separate red run was captured.
- After formatting the T009–T016 changes, `go test ./...` and `go build ./...` both passed; README mutation was also checked against graph own fields.
- Ran `go test ./...` after each of T017–T024, including resolver-to-extractor temporary fixtures; all passed. Tests and implementations were added together, without a separate failing run.
- After formatting the T017–T024 changes, `go test ./...` and `go build ./...` both passed.
- T025: real manifest `p@1` read and synthetic-root resolver tests pass; existing reader test separately requires an error for a missing file.
- T026–T029: `go test ./...` passed after each task. The complete realistic fixture asserts all 13 ordered pre-selection records for both explicitly supplied dependency orders; the synthetic fixtures cover locale, abbrev and 71 records.
- T030: the first full test run exposed loss of a non-string README in the graph; fixed graph-field preservation. `go test ./...` then passed, including built-binary help and all five controlled errors and the existing full realistic JSON example.
- Final `gofmt`, `go test ./...`, and `go build ./...` completed successfully in `target/`. The executable fixture tests build and invoke the target binary; no source system was run.
- Current T025–T032: `go test ./...` passed at each completed step. T027 adds integer-index order and overwrite assertions; T028 injects `EACCES` and verifies `PathError` operation/path and unchanged license; T029 verifies EACCES, ENOTDIR and TypeError diagnostics. T030–T032 re-run existing realistic, synthetic and manifest-path fixtures.
- After final formatting, `go test ./...` and `go build ./...` both passed.
- **Historical T026 contradiction, resolved in the current checklist:** the earlier task expected a child `p@1` from invalid version `"1"`. The indexed `normalize-package-data/lib/fixer.js` `fixVersionField` calls `semver.valid` and throws on invalid versions; indexed `semver/semver.js` loose main-version regex requires three components. Current T026 explicitly expects that child to be absent and separately tests successful `p@1.0.0`; no source was executed.
- T033–T036: `go test ./...` passed after each task. Direct extractor tests assert the complete locale record and null TypeError; scan tests assert actual root-relative alpha evidence and distinguish fatal from callback errors. Injected EACCES and null-format tests verify status 1, empty stdout and exact diagnostic stderr without `Found error`.
- `go test ./cmd/license-checker -run '^TestExecutableF006Examples$' -v` passed all five controlled errors and the mode-000 unreadable-license subtest (not skipped). The existing executable realistic fixture compares complete JSON output; the executable test also verifies exact help output.
- Final `gofmt`, `go test ./...` and `go build ./...` succeeded in `target/`.
### Current checklist evidence

- T029/T030: `go test ./...` passed after each change. The injected EACCES cases assert distinct `open` and `scandir` diagnostics; `OSEvidenceFS.ReadDir` retains errno and path with the `scandir` operation.
- Current T031: each real fixture uses the resolver's injected scheduler to release filesystem jobs in the two specified completion orders, checks returned dependency order and compares all 13 extracted records. `go test ./internal/records -run '^TestRealisticExtraction$' -count=10` passed.
- Current T034–T037: stage-binding and fatal-lane tests passed; the command test injects both file and directory EACCES. Verbose mode-000 tests for `ReadDir` and the executable's unreadable file and directory all passed without skips.
- After final formatting, `go test ./...` and `go build ./...` passed in `target/`.
- Reopened T037: the null-format executable case now builds the complete realistic fixture and changes only `format.json` to `null\n`; the root manifest and all other fixture bytes remain untouched. `go test ./...` passed, including the built-binary test and exact semantic TypeError line.
- After final `gofmt`, `go test ./...` and `go build ./...` passed from `target/`.

## 4. Residual Risks

- T025 was clarified: a missing `package.json` remains an `os.IsNotExist` reader error; synthetic-root construction belongs to the resolver.
- F-005 `bugs.web` producer contract conflict and malformed-root complete-output gap remain as documented in TASKS and architecture; historical fixture bytes remain unavailable.
- The prior realistic extraction test's post-resolution ordering workaround has been replaced by controlled resolver scheduling; no graph is modified after resolution.
- Native diagnostic text outside the named profile is OS-dependent; the mode-000 executable test asserts error class, operation and path rather than a platform-specific line.

## 5. Traceability

- T001, T002, T004 → SPEC FR-001 and PLAN WP1; `root.go` / `root_test.go`.
- T003 → SPEC FR-002/008 and PLAN WP1; `project.go` / `project_test.go`.
- T005 → SPEC FR-002 and PLAN WP2; `project.go` / `project_test.go`.
- T006–T008 → SPEC FR-004 and TC-009–011, PLAN WP4; `evidence.go` / `evidence_test.go`.
- T009 → SPEC FR-004, PLAN WP4; `notice.go` / `notice_test.go`.
- T010–T013 → SPEC FR-003/004/008, PLAN WP5–6; `license.go` / `license_test.go`.
- T014–T016 → SPEC FR-002/005/008, PLAN WP2–3; `project.go` / `project_test.go`.
- T017–T019 → SPEC FR-004/005, PLAN WP6–7; `evidence.go`, `notice.go` and corresponding tests.
- T020–T023 → SPEC FR-001–005, PLAN WP8–9; `project.go`, `extract.go` and corresponding tests.
- T024 → SPEC FR-001/005, PLAN WP9/10; existing resolver met the tested cases without repair; `resolve_test.go` and `extract_test.go`.
- T025–T026 → SPEC FR-001/005 and F-005 invalid-version rules; `manifest_test.go`, `resolve_test.go`, `extract_test.go`.
- T027 → SPEC output own-key enumeration and FR-002; `license.go`, `project_test.go`.
- T028–T030 → SPEC FR-004/008 native error boundaries; `evidence.go`, `evidence_test.go`, `normal.go`, `normal_test.go`.
- T031–T033 → SPEC SC-001–003 and FR-005; `realistic_f006_test.go`, `realistic_test.go`.
- T034–T037 → SPEC FR-004/005/008, PLAN WP10 and architecture composition root step 5; `main.go`, `normal_test.go`, `main_test.go`.
