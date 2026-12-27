# Implementation Tasks: Output Delivery and Callback Diagnostics

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. Historical TC-001/TC-002 installations and original LICENSE are unavailable; preserve only their asserted predicates with explicitly synthetic inputs, not historical replay (PLAN open question). No source execution.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 19 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 15 |
| Validation | 2 |
| Polish / cross-cutting | 0 |
| Final wiring and executable verification | 2 |
| Parallel opportunities | 4 |
| MVP scope (P1 stories) | 7 |

## Task Format Rules

Each task is test-first, one function or constructor with its test; `Depends`, `Test`, and `Acceptance` are mandatory. Existing predecessor types and functions are reused, not recreated. Signatures below are implementation targets; use the existing concrete types and narrow injected ports. Dependencies on earlier use cases refer to code, not to edits of their frozen task lists.

## Phase 1 — Setup

No tasks: shared setup belongs to earlier use cases.

## Phase 2 — Foundation

No tasks: shared packages belong to earlier use cases.

## Phase 3 — Story: Deliver a report (Priority: P1)

- [x] T001 [US1] Update `PresentCallbackError(w io.Writer, err error)` in `target/internal/delivery/stdout.go` to use existing `diag` console error semantics without treating callback errors as fatal.
  Depends: existing `target/internal/diag/console.go`.
  Test: `target/internal/delivery/stdout_test.go`: nil → `""`; error `No packages found in this path..` → `"Found error\nError: No packages found in this path..\n"`; error `broken` → `"Found error\nError: broken\n"`.
  Acceptance: PLAN WP1; SPEC FR-001 and US1 scenario 3.

- [x] T002 [US1] Implement `ShouldColorizeOutput(color, out, csv, json, markdown jsvalue.Value) bool` in `target/internal/delivery/rekey.go` using JS truthiness.
  Depends: existing `target/internal/jsvalue/value.go`.
  Test: `target/internal/delivery/rekey_test.go`: `(true,"",false,false,false)` → true; replacing `out` with `"report"` → false; independently setting each of csv/json/markdown true → false; color false → false. `files` and summary are not arguments.
  Acceptance: PLAN WP2; SPEC FR-002, algorithm step 2.

- [x] T003 [US1] Implement `RekeyRecords(table *records.Table, styler ansi.Capability)` in `target/internal/delivery/rekey.go` with ordered JS assignment then deletion over a snapshot.
  Depends: T002; existing `records.Table`, `jsvalue` enumeration and `ansi.Capability.Style`.
  Test: `target/internal/delivery/rekey_test.go`: enabled level 1 `alpha@1.0.0` → `"\x1b[34malpha\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1.0.0\x1b[39m"`; disabled `a@1` → empty table; enabled `@scope/pkg@1`, `@scope/pkg@2` → single `"\x1b[2m@\x1b[22m\x1b[32mscope/pkg\x1b[39m"` containing second record; test missing part as JS undefined and integer-key ordering.
  Acceptance: PLAN WP2; SPEC FR-002/009 and collision examples; preserve sentinel values.

- [x] T004 [US1] Implement `Mkdirp(fs SinkFS, cwd, path string) error` in `target/internal/delivery/mkdir.go` as a port of indexed mkdirp 0.5.6, using injected mkdir/stat and preserving the original mkdir error.
  Depends: existing OS primitives; TC-002 directory prerequisite.
  Test: `target/internal/delivery/mkdir_test.go`: absent `a/b` → create resolved parent then child with mode 0777 subject to umask; existing directory → nil; existing file `/export` → original mkdir `EEXIST` for `/export`; injected stat failure → original mkdir error; injected parent failure → that failure.
  Acceptance: PLAN WP3; SPEC FR-005/007; do not use `MkdirAll`.

- [x] T005 [US1] Replace `WriteReportFile(path string, report string) error` in `target/internal/delivery/file.go` with `WriteReport(fs SinkFS, cwd, path, report string) error` using T004 and injected writes.
  Depends: T004; existing `target/internal/delivery/file_test.go`.
  Test: `target/internal/delivery/file_test.go`: `report="{}\n"` → file exact `"{}\n"`; existing file `old` → replaced; target directory → EISDIR/open and unchanged; parent regular file → EEXIST/mkdir and no write.
  Acceptance: PLAN WP6; SPEC FR-004/005/007.

- [x] T006 [US1] Update `DeliverRoot(w io.Writer, report string) error` in `target/internal/delivery/stdout.go` as the stdout report sink.
  Depends: existing `target/internal/delivery/stdout.go`.
  Test: `target/internal/delivery/stdout_test.go`: `"{}\n"` → `"{}\n\n"`; `"\"module name\",\"license\",\"repository\""` → same plus `"\n"`; `""` → `"\n"`; injected write failure → same error.
  Acceptance: PLAN WP6; SPEC Output Contract.

- [x] T007 [US1] Implement `New(fs SinkFS, stdout, stderr io.Writer, styler ansi.Capability, cwd string) *Delivery` in `target/internal/delivery/delivery.go`, storing injected dependencies without performing I/O.
  Depends: T001–T006; existing `ansi.Capability`.
  Test: `target/internal/delivery/delivery_test.go`: new instance with empty recording FS and buffers → zero operations, stdout `""`, stderr `""`, stored cwd `"/scan"`.
  Acceptance: PLAN WP7; architecture § Composition Root steps 8–10.

## Phase 4 — Story: Gather license files (Priority: P2)

- [x] T008 [US2] Implement `WarnMissingLicense(w io.Writer, moduleName string)` in `target/internal/delivery/copy.go`.
  Depends: none.
  Test: `target/internal/delivery/copy_test.go`: `alpha@1.0.0` → stderr `"no license file found for: alpha@1.0.0\n"`; `@scope/pkg@1.0.0` → `"no license file found for: @scope/pkg@1.0.0\n"`.
  Acceptance: PLAN WP4; SPEC FR-006.

- [x] T009 [US2] Implement `CopyLicense(fs SinkFS, stderr io.Writer, cwd, files string, record records.Record) error` in `target/internal/delivery/copy.go` with cwd-relative reads, existing-source check, parent creation and byte-preserving write.
  Depends: T004, T008; existing `records.Record`.
  Test: `target/internal/delivery/copy_test.go`: TC-002 synthetic `foo` with readable source and `bar` missing → first created filename `foo-LICENSE.txt`, warning `"no license file found for: bar\n"`; `/scan` cwd and relative source containing `"alpha\n"` → destination bytes `"alpha\n"`; `/other` cwd without source → warning and no copy; scoped name → `/export/@scope/pkg@1.0.0-LICENSE.txt`; existing target `old` → replaced by source; directory read → EISDIR/read and no copy; injected EACCES/open preserves relative source path.
  Acceptance: PLAN WP4; SPEC FR-006/007, US2 scenarios 2–3; do not invent historical LICENSE bytes.

- [x] T010 [US2] Implement `AsFiles(fs SinkFS, stderr io.Writer, cwd, files string, table *records.Table) error` in `target/internal/delivery/copy.go` to create the destination then visit current JS own keys in order.
  Depends: T004, T009.
  Test: `target/internal/delivery/copy_test.go`: TC-002 synthetic foo/bar → first filename `foo-LICENSE.txt`; empty table → directory exists, stderr `""`; alpha then missing app then unreadable kappa then local → alpha bytes retained, stderr `"no license file found for: app@1.0.0\n"`, error at kappa, local not visited.
  Acceptance: PLAN WP5; SPEC FR-006/007 and controlled copy failures; no rollback.

- [x] T011 [US2] Implement `(d *Delivery) Deliver(table *records.Table, report string, files, out jsvalue.Value) error` in `target/internal/delivery/delivery.go` with files > out > stdout dispatch.
  Depends: T005–T007, T010.
  Test: `target/internal/delivery/delivery_test.go`: empty table, report `"{}\n"`, files `/export`, out `/export/report` → `/export` exists, report absent, stdout `""`; no files, out `/export/report` → exact file `"{}\n"`, stdout `""`; neither → stdout `"{}\n\n"`; sink error → same error and no fallback.
  Acceptance: PLAN WP7; SPEC FR-003/004 and US2 scenario 1.

## Phase 5 — Story: Preserve color and failure semantics (Priority: P3)

- [x] T012 [US3] Implement `(d *Delivery) Prepare(callbackErr error, table *records.Table, color, out, csv, json, markdown jsvalue.Value) *records.Table` in `target/internal/delivery/delivery.go` to present error and conditionally rekey the actual table.
  Depends: T001–T003, T007.
  Test: `target/internal/delivery/delivery_test.go`: error `No packages found in this path..`, empty table, JSON true → stderr `"Found error\nError: No packages found in this path..\n"`, table empty; enabled color with `alpha@1.0.0` → T003 ANSI key; truthy out → original key; disabled styler with color true and no out → empty table.
  Acceptance: PLAN WP7; SPEC FR-001/002/009 and US3 scenarios 1–2.

- [x] T013 [US3] Update `(n *Namespaces) Error(err error)` in `target/internal/diag/namespaces.go` to port reachable debug 3.2.7 error-heading formatting while preserving namespace, multiline and elapsed behavior.
  Depends: existing `target/internal/diag/namespaces.go` and `diag.Console`.
  Test: `target/internal/diag/namespaces_test.go`: `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=0`, error `broken` → stderr `"license-checker:error Error: broken\n"`, stdout `""`; fixed clock 2026-01-02T03:04:05Z, hide date off → `"2026-01-02T03:04:05.000Z license-checker:error Error: broken\n"`; colors on first call → `"  \x1b[34;1mlicense-checker:error \x1b[0mError: broken \x1b[34m+0ms\x1b[0m\n"`.
  Acceptance: PLAN WP1/8; architecture debug 3.2.7 and F-008 carryover T021. The headed debug behavior is resolved; preserve the completed implementation and updated expectations without editing frozen artifacts.

- [x] T014 [US3] Update `(n *Namespaces) option(name string) bool` in `target/internal/diag/namespaces.go` to default debug colors to the injected stderr TTY only when `DEBUG_COLORS` is absent, independently of Chalk.
  Depends: T013; existing stderr TTY probing in `target/cmd/license-checker/tty_darwin.go`.
  Test: `target/internal/diag/namespaces_test.go`: absent `DEBUG_COLORS`, stderr TTY true → colors true; absent and stderr TTY false → false; `DEBUG_COLORS=0`, TTY true → false; `DEBUG_COLORS=1`, TTY false → true.
  Acceptance: architecture § Composition Root and debug 3.2.7 dependency decision; F-008 carryover stderr TTY fallback.

- [x] T015 [US3] Implement `FormatSinkError(err error) string` in `target/internal/delivery/errors.go` preserving native error kind, operation and supplied path without Go wrapping prefixes, including ENAMETOOLONG.
  Depends: T004, T005, T009; existing `target/internal/jsvalue/errno_darwin.go` where applicable.
  Test: `target/internal/delivery/errors_test.go`: compare the complete returned string, without a terminal LF: `&os.PathError{Op:"mkdir",Path:"/export",Err:syscall.EEXIST}` → `"Error: EEXIST: file already exists, mkdir '/export'"`; `&os.PathError{Op:"open",Path:"/export/report.json",Err:syscall.EISDIR}` → `"Error: EISDIR: illegal operation on a directory, open '/export/report.json'"`; `&os.PathError{Op:"read",Path:"",Err:syscall.EISDIR}` → `"Error: EISDIR: illegal operation on a directory, read"`; `&os.PathError{Op:"open",Path:"node_modules/kappa/README.md",Err:syscall.EACCES}` → `"Error: EACCES: permission denied, open 'node_modules/kappa/README.md'"`; `&os.PathError{Op:"mkdir",Path:"/export/"+strings.Repeat("a",256),Err:syscall.ENAMETOOLONG}` → `"Error: ENAMETOOLONG: name too long, mkdir '/export/"+strings.Repeat("a",256)+"'"`. Exercise a real `os.Mkdir` with a 256-byte ASCII component under `t.TempDir()`: the returned error satisfies `errors.Is(err, syscall.ENAMETOOLONG)` and formatting yields exactly `"Error: ENAMETOOLONG: name too long, mkdir '"+path+"'"`. These are formatter unit tests with explicit inputs, not assertions about native stderr on every platform.
  Acceptance: PLAN WP3–WP6; SPEC controlled sink failures; no runtime stack/banner parity.

## Phase 6 — Validation

- [x] T016 Add `TestDeliveryComposition` in `target/internal/delivery/composition_test.go` using the existing F-009 renderer between preparation and delivery.
  Depends: T011–T012, T015; existing `target/internal/report/renderer.go`.
  Test: selected empty map and callback error `No packages found in this path..`, JSON → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, nil error; renderer throwing `TypeError: obj.hasOwnProperty is not a function` with files `/export` → same error, `/export` absent, stdout `""`; files and out both truthy → files wins and out inhibits rekey.
  Acceptance: PLAN WP7 and validation; SPEC FR-001–004 and render-before-sink edge case.

- [x] T017 Add `TestCustomFormatExecutable(t *testing.T)` in `target/cmd/license-checker/realistic_test.go` to restore the missing named executable test required by frozen F-003 T011.
  Depends: T016; existing `createRealisticFixture`, `helpText`, F-003 format loader and current executable pipeline.
  Test: `target/cmd/license-checker/realistic_test.go`: build `./cmd/license-checker`; create the complete real `/scan` fixture from `specs/ANALYSIS.md` § Realistic fixture under `t.TempDir`, including `theta/LICENSE` as a directory; replace `format.json` with `null\n`; run `--start <fixture> --json --no-color --customPath <fixture>/format.json` under the F-003 modern-V8 diagnostic profile → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'repository')\n"`, exit 1. Replace the format file with the F-003 four-field fixture and run `--help --customPath <file>` → stdout `""`, stderr exactly existing `helpText`, exit 0. `cd target && go test ./...` → exit 0. Use real files and the built Go executable; never run source.
  Acceptance: frozen `specs/custom-format/TASKS.md` T011 and `specs/custom-format/SPEC.md` US2 scenario 8 and controlled null-root example; no edits to closed F-003 artifacts.

## Phase 7 — Final Wiring and Executable Verification

- [x] T018 Wire `prepareDelivery` and `deliverReport` into `runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go` and `target/cmd/license-checker/normal.go`, replacing provisional sinks and passing actual cwd, stderr TTY, selected table and error through policy → preparation → rendering → dispatch.
  Depends: T011–T017; existing `renderReport`, `policy.CompletePolicy`, OS adapters and parser; F-008 carryover T022.
  Test: `target/cmd/license-checker/normal_test.go`: callback error with empty table and JSON → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0; `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=0` → stderr begins `"license-checker:error Error: No packages found in this path..\nFound error\nError: No packages found in this path..\n"`; failed renderer with files → exit 1 and no destination; failed sink → exit 1 with sink diagnostic and no stdout fallback.
  Acceptance: PLAN WP8; architecture F-010 composition root; preserve preflight/rejection exits and F-007 sentinel color. The headed debug behavior is resolved; leave frozen F-008 artifacts unchanged.

- [x] T019 Add `TestF010ExecutableExamples(t *testing.T)` in `target/cmd/license-checker/executable_f010_test.go`, building the target executable and running real temporary input files.
  Depends: T018; existing `target/cmd/license-checker/fixture_f009_test.go` realistic fixture helpers and F-009 executable tests.
  Test: `target/cmd/license-checker/executable_f010_test.go`: use actual canonical `/scan` fixture with absolute paths replaced by temp root only; compare complete stdout/stderr/status to SPEC complete JSON, CSV, Markdown, tree and summary blocks and default/prefixed CSV/Markdown, mixed flags and colored summary, each stdout and `--out` sink; compare all exact file/report bytes and terminal LFs. `--files` plus `--out` → three exact copies and ten warnings from SPEC License copy example, report absent, stdout `""`, exit 0. Empty-result fixture → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0; `--out` → file `"{}\n"`, stdout `""`, same stderr/exit. Exercise SPEC controlled mkdir, report-write, copy-read, copy-write and read-denied errors: stdout `""`, exit 1, exact prior warnings and side effects, kind/operation/path; byte-assert native stderr only on named profile. Additionally use a real writable temporary parent and `--out <parent>/<256 ASCII a characters>/report.json`: stdout `""`, exit 1, stderr identifies ENAMETOOLONG, mkdir, and the complete supplied long parent path, and no report is created; on the named profile assert complete stderr `"Error: ENAMETOOLONG: name too long, mkdir '<parent>/<256 ASCII a characters>'\n"`. Run F-009 `/render-error` success/failure including files and F-008 successful-report examples. TC-001 synthetic installed root → exit 0 with stdio ignored; TC-002 synthetic predicate covered by T009/T010. `go test ./...` and `go build -o <temporary-path>/license-checker ./cmd/license-checker` succeed; never run source.
  Acceptance: PLAN WP8 and validation; SPEC SC-001–003, complete examples and FR-001–009; actual built binary and realistic fixture required.

## Implementation Strategy

- **Recommended start**: T001–T004; independent pure/leaf functions can be worked in parallel without overlapping files.
- **Risk areas**: JS rekey collisions, `mkdirp` original errors, cwd-relative copy reads, renderer-before-sink order, platform-specific diagnostics and closed F-008 debug carryover.
- **Per-story task counts**: US1 7; US2 4; US3 4. MVP: T001–T007 plus required later integration T010–T012, T015–T019; P1 is not executable before the final wiring.
- **Format validation**: all 19 task entries have sequential IDs, exact paths, `Depends`, concrete `Test`, and `Acceptance` notes. The final executable test aggregates independent format/error cases so the required executable verification remains the final task.
- **Unresolved items**: no NEEDS CLARIFICATION markers. Historical TC-001/TC-002 input replay is unavailable (PLAN); synthetic predicate tests remain actionable. Portable native errno wording is profile-dependent, not a blocker.
- **Handoff**: T015 and T019 verifier repairs are marked complete; Builder records implementation and executable verification evidence in its own BUILD.md. The F-008 debug implementation is resolved; its frozen T021, T022 and T024 retain historical blocker entries and must not be edited.
