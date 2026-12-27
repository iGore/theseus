# Build: Custom Format Loading

## Implementation Scope

- T001–T008: `target/internal/jsvalue/{object.go,json.go,error.go}` and `target/internal/customfmt/load.go`; companion tests in `custom_object_test.go`, `json_test.go`, `error_test.go` and `loader_test.go`.
- Ordered JSON own properties, numeric conversion, error-as-data metadata, injected synchronous reader and parsing of all JSON root types (FR-001–003, FR-007–008).
- T009–T011: `customfmt.SelectFormat`, command `loadFormat` and production `runNormal` wiring; record extraction receives the selected tagged value, and handles the specified null property failure on an eligible node. Tests in `loader_test.go`, `normal_test.go` and `realistic_test.go`.
- Reopened T006: filesystem errors expose enumerable numeric native errno, including Darwin ENOENT and ENAMETOOLONG, plus the mapped code and available operation/path; wrapped syscall errors retain their operation without outer wrapping text.
- Reopened T006 again: `internal/jsvalue/errno_darwin.go` maps all 106 distinct Darwin errno values to their canonical symbolic names; `errno_darwin_test.go` covers the complete table and a real symlink loop.

## Build Steps

Implemented the assigned tasks in ID order: own-property insertion; numbers; recursive tokens; reader construction; error values; filesystem mapping; complete JSON decoding; loader. Each task added its test and implementation together, then ran the full Go test suite before checking it off.

For T009–T011, added selection tests and observed the missing-method compile failure before implementation; added command wiring tests and observed the missing-function compile failure before implementation; then added the executable acceptance test against the wired implementation. Ran the full suite before checking off each task.

For reopened T006, added metadata regressions, observed failures for missing errno and ENAMETOOLONG, then extended mapping and added real filesystem loader checks.

For the complete Darwin mapping, added table-driven and real symlink-loop tests first, observed failures for previously unmapped codes, then implemented the platform-specific mapping.

## Test Evidence

- `cd target && go test ./...` passed after each task, including the final expanded fixture assertion.
- `cd target && go build ./...` passed.
- Tests cover the 143-byte and 116-byte specified fixtures, ordered four-field fixture, duplicates, integer keys, BOM, trailing input, number overflow, reader failures and primitive roots. No source system was run.
- T009/T010 targeted red runs failed on the not-yet-defined methods as expected; subsequent `go test ./...` passed. T011 builds the real command, creates the complete ANALYSIS fixture, and verifies the exact null diagnostic, status and streams, plus help with the four-field fixture. Final `go test ./...` and `go build ./...` passed.
- Reopened T006: `go test ./internal/jsvalue -run 'TestMapReadError' -count=1` first failed on missing metadata. After implementation, `go test ./...` passed, including Darwin real-read missing/long-path regression tests and executable validation; `go build ./...` passed.
- Complete mapping: `go test ./internal/jsvalue -run 'TestMapAllDarwinErrnos|TestMapReadErrorSymlinkLoop' -count=1` initially failed for unlisted errno values and ELOOP. Afterwards `go test ./...` and `go build ./...` passed on Darwin arm64, including the actual executable tests. The ELOOP test verifies enumerable metadata and empty captured streams.

## Residual Risks

- Historical TC-001's original runner and installed graph are not fixed; tests cover its controlled initialization boundary rather than a historical run.
- Tests do not explicitly capture stdout and stderr for loader calls; the loader has no stream writes.
- Native error messages differ from Node's runtime-dependent wording. The mapping covers the target Darwin syscall errno constants; unknown numeric values retain their numeric errno without an invented symbolic code. Darwin aliases EWOULDBLOCK/EAGAIN and ELAST/EQFULL have indistinguishable numeric values and use the canonical names EAGAIN and EQFULL.
- For the earlier T001–T008 work, no red test run was recorded: tests and implementations were added in the same edit.
- Existing downstream record projection is partial; string-format projection enumerates Go runes rather than JavaScript UTF-16 code units. No claim is made for untested downstream report variants.

## Traceability

- T001–T003 and T007 → FR-002/007/008 and architecture ordered `jsvalue`/JSON decoding.
- T004 and T008 → FR-001–003/005 and architecture injected `customfmt` reader.
- T005–T006 → FR-001/003/008 and architecture's Error-as-data lane.
- Reopened T006 → FR-003/008 and TC-004: enumerable errno, error code and available path/operation, including wrapped failures and ENAMETOOLONG.
- Complete Darwin T006 → FR-003/008: exhaustive distinct Darwin errno codes and the real self-referential-symlink ELOOP error.
- T009–T010 → FR-004/005, same-reference selection and propagation before graph reading; SPEC null failure is handled at eligible-record extraction.
- T011 → SPEC US2 scenario 8 and controlled modern-V8 diagnostic; real command and exact streams/status.
