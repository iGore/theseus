# Build evidence: custom format (T001–T016)

## Implementation Scope

- `target/internal/jsvalue/{value,object,error,json}.go`: Error identity and properties, ordered JSON tokens and values, selected syntax diagnostics.
- `target/internal/localfs/os.go`: synchronous file reading.
- `target/internal/layout/loader.go`: POSIX read-error values.
- `target/internal/layout/loader.go`: injected loader, conditional assignment and Error-as-data handling.
- `target/cmd/license-checker/main.go` and `target/internal/cli/dispatch.go`: normal-scan wiring and typed layout handoff; terminal dispatch remains before file I/O.
- Package and executable tests cover the assigned boundary and process cases.

## Build Steps

Implemented T001–T008 in dependency order, adding each task's tests alongside its implementation and checking off each passing task. Formatted the modified Go files. Tests were not run separately against missing implementations before each edit, so the requested observed-red test-first evidence is unavailable.

T009–T013 were implemented sequentially. T009, T010, and T012 tests were run before implementation and failed to compile for the missing interfaces; their subsequent full test runs passed. T011 is a boundary test of the existing T010 behavior and passed without production changes. T013 adds executable and permission checks to the already wired implementation.

Gate repair T012–T016: replaced whole-document Go depth-limited validation with iterative grammar/token validation, retained ordered value construction, and adapted EISDIR errors. T012 and T013 regression tests failed before their respective repairs and passed afterward. T014 strengthened the existing real-permission test; T015–T016 verified the existing wiring and process tests.

Gate retry T015: added an actual regular-file-as-parent filesystem regression, observed it fail with UNKNOWN and errno 0, then mapped ENOTDIR to the compatibility errno -20.

## Test Evidence

- Ran `go test ./...` from `target/` after each of T001–T008 and after formatting; all passed, including earlier use-case tests.
- Ran `go build ./...` from `target/` after T008; passed.
- `TestRealisticLayout` verifies all six fixture keys, order, and typed values from SPEC; F-002 has no serialized output at this boundary.
- ENOENT, EACCES, and EPERM adaptation tests use injected errors. `go test -v ./internal/layout -run ^TestActualDeniedOpen$` passed as uid 501 with a mode-000 file, verifying actual EACCES and its adapted value.
- Gate repair: `go test ./...`, `go test -race ./...`, and `go build ./cmd/license-checker` all passed; `TestDeepJSON` verifies 10,001 nested arrays and rejects a missing close; `TestDirectoryReadError` verifies real and injected EISDIR. `TestLoaderDeniedOpen` passed on the unprivileged current account with exact message and ordered property values.
- Gate retry T015: `go test ./...` and `go build ./...` from `target/` passed after the repair, including the actual filesystem regression and earlier tests.
- `go test ./...`, `go test -race ./...`, and `go build ./cmd/license-checker` passed after wiring. Built executable fixture: status 0, stdout 0 bytes, stderr 0 bytes. The process tests also check exact help text and verify help does not open a FIFO custom path.

## Residual Risks

- Historical TC-001–003 record projection awaits F-004 and the historical installation fixture; T011 covers the independent recording-consumer boundary only.
- Legacy V8 diagnostic wording beyond the specified examples is not independently established. Go's JSON string representation cannot faithfully retain isolated UTF-16 surrogate code units; this is a compatibility limitation for such JSON strings.
- Error adaptation is verified for ENOENT, EACCES, EPERM, EISDIR and ENOTDIR; other filesystem failures have not been independently validated. The EISDIR errno and message beyond the requested code and syscall are not specified by the frozen fixture.
- No separate red-phase runs were recorded for the original T001–T008 work.

## Traceability

- T001–T003 → WP01, FR-002–004: Error properties and filesystem adapter.
- T004–T005 → WP02, FR-003–005: tokenization, validation and selected syntax errors.
- T006–T007 → WP03, FR-003–005: ordered values, duplicates, primitives and realistic fixture.
- T008 → WP04, FR-004: specified POSIX failure values and property order.
- T009 → WP04, FR-002–004: loaded JSON and error values.
- T010–T011 → WP05, FR-001 and FR-005–006: conditional assignment, identity, and recording-consumer boundary.
- Original pre-repair T012–T013 → WP06: typed handoff, real executable, early help and denied-open checks.
- Gate repair T012 → WP02–03 / FR-003, FR-005: deep valid JSON and incomplete input.
- Gate repair T013 → WP01, WP04 / FR-004: real and injected EISDIR.
- Gate repair T014 → WP04: actual denied-open baseline.
- Gate repair T015–T016 → WP06: typed handoff, early dispatch and executable fixture verification.
- Gate retry T015 → WP01 and WP04 / FR-004: real ENOTDIR failure returned as an Error with ordered properties and compatibility errno.
