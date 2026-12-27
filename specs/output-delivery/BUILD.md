# Build: Output Delivery

## 1. Implementation Scope

- T001–T008: `target/internal/delivery` callback diagnostics, color gate and record rekeying, recursive directory creation, file/stdout sinks, dependency constructor and copy warning.
- Covers SPEC FR-001, FR-002, portions of FR-004–007 and FR-009. The preexisting `WriteReportFile` entry point remains as a compatibility adapter using the new implementation.
- T009–T016 add license copying, ordered copy traversal, sink dispatch, preparation, debug heading and TTY option handling, sink error formatting, and renderer/delivery composition tests.
- T017 wires the real sink, actual process cwd, stderr TTY, selected table and styling capability through callback preparation, rendering and delivery in `cmd/license-checker/normal.go`. T018 exercises the built executable with the worked fixtures.

## 2. Build Steps

Implemented T001–T008 in task order with adjacent tests and full Go test runs after each task. The indexed `node_modules/mkdirp/index.js` was read through CodeGraphContext; `Mkdirp` ports its synchronous create, ENOENT recursion, retry, and original-error/stat handling for the specified interface. No source application was executed.

T009–T016 were implemented in order. Debug 3.2.7 `src/index.js`, `src/common.js`, `src/node.js` and `ms/index.js` were read through CodeGraphContext. The debug implementation coerces Error objects to their stack or message; the runtime-owned stack is excluded and the Error heading is retained. The TTY argument is available on both namespace constructors; T017 passes the actual stderr TTY.

T017 wired completion stages in order, preserving policy and renderer failures. T018 builds the Go executable into a temporary directory, creates the documented realistic and synthetic fixtures, and exercises stdout, report and copy sinks without running the source application.

Reopened T015/T018 repair: the sink formatter now identifies `ENAMETOOLONG` explicitly and uses the existing Darwin errno-name table for other recognized native errno values, while retaining specified descriptions. The executable fixture exercises a real overlong directory component through `--out`.

Current T017 restores the named F-003 executable acceptance test in `target/cmd/license-checker/realistic_test.go`; the earlier T017/T018 references in this build history refer to task IDs before the current checklist inserted this validation task.

## 3. Test Evidence

- Added tests in `stdout_test.go`, `rekey_test.go`, `mkdir_test.go`, `file_test.go`, `delivery_test.go`, and `copy_test.go`.
- `cd target && go test ./...` passed after each of T001–T008, including predecessor suites.
- `cd target && go build ./...` passed after T008.
- T018 compares all complete F-010 JSON, tree, summary, custom CSV/Markdown, mixed flags, default and prefixed CSV and default Markdown reports against SPEC bytes at stdout and `--out`. It also checks colored summary, exact three copy bytes and ten warnings, empty-result callback, copy precedence and synthetic TC-001.
- Portable executable failure tests cover mkdir-over-file, report-write-to-directory, copy-write-to-directory, copy-read-from-directory and (when not root) read permission denial; they check status, streams, operation, kind, paths where supplied and relevant prior side effects. Existing injected EACCES test covers root environments. Existing F-009 executable and F-008 successful-report tests pass in the same suite.
- Tests and implementation were added in the same edit per the one-edit instruction; a separate observed failing test run was not performed.
- T009–T016: `go test ./...` passed after each task and `go build ./...` passed after T016. T013 initially exposed one additional outdated colored debug expectation; after updating it as authorized, all tests passed.
- Tests and implementation were written in the same edit for each new task, without separate red runs; the T013 compatibility failure above was observed during the full suite.
- Updated prior unheaded target-test expectations for T013 as explicitly authorized; the indexed debug `coerce` behavior and T013 acceptance specify the `Error:` heading. No frozen specification was edited.
- T017 and T018: `cd target && go test ./...` passed, followed by `go build ./...`; the final full test rerun after adding the permission-denied executable case also passed. The executable fixture test builds and invokes the real target binary.
- For T017 the new tests and implementation were added in one edit, so no separate red test run was observed. T018 extended the already-wired executable tests.
- Reopened T015: exact complete formatter cases include EEXIST, EISDIR (open and read), EACCES, ENAMETOOLONG, and an additional EBUSY fallback; a real 256-byte component produced `ENAMETOOLONG` and the complete expected formatted string. `cd target && go test ./...` passed.
- Reopened T018: a built target executable was invoked with a writable temporary parent and a 256-byte path component; it returned status 1, empty stdout, and stderr identifying the complete path, `mkdir`, and `ENAMETOOLONG`, leaving the parent empty. The named Linux-profile exact stderr assertion is conditional and was not exercised on Darwin. The complete preexisting executable examples ran in the same full suite.
- `cd target && go test ./...`, `go build -o "${TMPDIR:-/tmp}/license-checker-f010-$$" ./cmd/license-checker`, and `go build ./...` passed. Tests and implementation for T015 were added in one edit; no separate red run was observed.
- Current T017: `TestCustomFormatExecutable` builds the target executable, uses `createRealisticFixture` including the theta LICENSE directory, and asserts exact stdout, stderr and status for `null\n` and the four-field format with `--help`. `cd target && go test ./...` and `go build ./...` passed. No source was run and no production implementation change was needed.

## 4. Residual Risks

- Historical TC-001/TC-002 installations and LICENSE bytes remain unavailable; only their asserted predicates are tested with synthetic inputs.
- The rekey representation uses `records.Table`, which has no undefined record-value representation; unusual collisions that delete a key before its snapshot turn may require further attention when integrated.
- The obsolete unheaded debug expectations were updated under explicit user authorization; the frozen task text still records the historical conflict.
- The mkdirp tests exercise actual mode subject to the process umask but do not assert the exact resulting permission bits.
- Unknown numeric or non-errno sink errors without a name in the Darwin table still use their native error text; portable native stderr wording remains profile-dependent.

## 5. Traceability

- T001: SPEC FR-001 and WP1; `stdout.go`, `stdout_test.go`.
- T002–T003: SPEC FR-002/009 and WP2; `rekey.go`, `rekey_test.go`, using ordered JS objects and ANSI capability.
- T004: SPEC FR-005/007 and WP3; `mkdir.go`, `mkdir_test.go`, indexed mkdirp 0.5.6.
- T005–T006: SPEC FR-004/005/007 and WP6; `file.go`, `stdout.go` and their tests.
- T007: architecture composition root step 8 and WP7; `delivery.go`, `delivery_test.go`.
- T008: SPEC FR-006 and WP4; `copy.go`, `copy_test.go`.
- T009–T010: SPEC FR-006/007 and WP4–WP5; `copy.go`, `copy_test.go`.
- T011–T012: SPEC FR-001–004/009 and WP7; `delivery.go`, `delivery_test.go`.
- T013–T014: debug dependency decision and WP1/WP8; `diag/namespaces.go` and namespace/command tests.
- T015: SPEC controlled sink failures and reopened ENAMETOOLONG case; `errors.go`, `errors_test.go`, and the shared Darwin errno-name lookup.
- T016: SPEC render-before-sink and callback continuation; `composition_test.go`.
- T017–T018: SPEC FR-001–009, controlled sink failures, complete examples and reopened real ENAMETOOLONG executable case; `cmd/license-checker/normal.go`, `normal_test.go`, `executable_f010_test.go`.
- Current T017: frozen F-003 T011 and SPEC US2 scenario 8; `cmd/license-checker/realistic_test.go`.
