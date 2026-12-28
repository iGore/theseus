# Implementation Tasks: Render or copy results

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 29 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 24 |
| Validation | 3 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 5 |
| MVP scope (P1 stories) | 12 |

Every numbered task is test-first; signatures below define implementation seams and may use existing types. Tests use synthetic, assertion-preserving equivalents for TC-001–014, not recovered historical bytes. Paths are repository-relative. No source execution or source-generated goldens. Each task carries Depends, Test and Acceptance notes.

## Phase 1 — Setup

No shared setup assigned to this use case.

## Phase 2 — Foundation

No shared foundation assigned to this use case. Existing `jsvalue`, `records`, `termstyle`, `localfs`, `selection`, `policy`, `layout`, `console` and CLI packages are reused.

## Phase 3 — Story: Render a report (Priority: P1)

- [x] T001 [US1] Implement `Stringify(v Value) (string, error)` in `target/internal/jsvalue/stringify.go`, including its private recursive encoding helpers, JS escaping, numbers, ordered keys, undefined omission/array nulls and cycle errors.
  Depends: existing `target/internal/jsvalue/value.go` and `target/internal/jsvalue/object.go`
  Test: `target/internal/jsvalue/stringify_test.go`: `{b:undefined,a:[undefined,null]}` → `"{\n  \"a\": [\n    null,\n    null\n  ]\n}"`; `{}` → `"{}"`; integer keys inserted `10,2` → `"2"` before `"10"`.
  Acceptance: PLAN WP01; SPEC FR-002 and Output Contract.

- [x] T002 [US1] Implement `AsCSV(rows *records.Set, schema jsvalue.Value, prefix string) string` in `target/internal/report/csv.go` using existing JS conversion and schema enumeration.
  Depends: existing `target/internal/records/set.go`, `target/internal/jsvalue/value.go`, `target/internal/layout`
  Test: `target/internal/report/csv_test.go`: TC-003/005/006 assertion-preserving abbrev record yields the exact headers and first rows in SPEC § Source Test Cases; TC-010 `{foo:{licenses:"MIT",repository:"/path/to/foo"}}` → `"\"module name\",\"license\",\"repository\"\n\"foo\",\"MIT\",\"/path/to/foo\""`; TC-011 `{foo:{}}` → `"\"module name\",\"license\",\"repository\"\n\"foo\",\"\",\"\""`.
  Acceptance: PLAN WP03; SPEC FR-002, FR-009, numeric schema ordering and unescaped fields.

- [x] T003 [US1] Implement `AsMarkdown(rows *records.Set, schema jsvalue.Value) string` in `target/internal/report/markdown.go`, preserving embedded CRLF and leaving the CLI terminator to the caller.
  Depends: existing `target/internal/records/set.go`, `target/internal/jsvalue/value.go`, `target/internal/layout`
  Test: `target/internal/report/markdown_test.go`: TC-004/007 abbrev equivalent → the exact default and custom first lines in SPEC; TC-012 `{foo:{licenses:"MIT",repository:"/path/to/foo"}}` → `"[foo](/path/to/foo) - MIT"`; empty rows → `""`; custom `tail:"end\r\n"` retains `end\r\n`.
  Acceptance: PLAN WP03; SPEC FR-002 and Markdown helper examples.

- [x] T004 [US1] Port treeify 1.1.0 indexed traversal as `AsTree(v jsvalue.Value) (string, error)` in `target/internal/report/tree.go`, with private traversal helpers, identity/circular handling, own-key semantics and typed shadowing errors.
  Depends: existing `target/internal/jsvalue/object.go`, `target/internal/jsvalue/value.go`
  Test: `target/internal/report/tree_test.go`: TC-009 `[{}]` → `"└─ 0\n"`; `{foo:[1,2],bar:null}` → `"├─ foo\n│  ├─ 0: 1\n│  └─ 1: 2\n└─ bar\n"`; `{}` → `""`; own string `hasOwnProperty` → `TypeError: obj.hasOwnProperty is not a function`; cover circular and empty-key prefixes.
  Acceptance: PLAN WP04; SPEC FR-003 and Story 1 scenario 3.

- [x] T005 [US1] Implement `CountLicenses(rows *records.Set) *jsvalue.Object` in `target/internal/report/summary.go`, using truthiness, JS property-key conversion and stable descending counts.
  Depends: existing `target/internal/records/set.go`, `target/internal/jsvalue/value.go`
  Test: `target/internal/report/summary_test.go`: licenses `["MIT","ISC"]`, `"ISC"`, `"ISC"` → ordered counts `{"ISC":2,"MIT,ISC":1}`; no truthy licenses → empty object; numeric keys enumerate before other keys.
  Acceptance: PLAN WP05; SPEC Output Contract summary.

- [x] T006 [US1] Implement `AsSummary(rows *records.Set) (string, error)` in `target/internal/report/summary.go`.
  Depends: T004, T005
  Test: `target/internal/report/summary_test.go`: TC-013 `{foo:{licenses:"MIT",repository:"/path/to/foo"}}` → `"└─ MIT: 1\n"`; empty rows → `""`; realistic fixture → exact SPEC Summary raw string.
  Acceptance: PLAN WP05; SPEC FR-002 and TC-013.

- [x] T007 [US1] Implement `Renderer.RewriteKeys(rows *records.Set, opts Options)` in `target/internal/report/rewrite.go`, reusing `termstyle.State.Wrap` for the chalk 2.4.2 / ansi-styles 3.2.1 blue/dim/green styles already present, and snapshot/assign/delete semantics.
  Depends: existing `target/internal/termstyle/style.go`, `target/internal/records/set.go`
  Test: `target/internal/report/rewrite_test.go`: enabled `foo@1` → `"\x1b[34mfoo\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1\x1b[39m"`; disabled style with color gate true → `foo@1` deleted; color false → unchanged; `out` present → unchanged; scoped version 1 ISC then version 2 MIT → sole `@team/a` with MIT.
  Acceptance: PLAN WP02/WP06; SPEC FR-001/007 and scoped-key collision.

- [x] T008 [US1] Implement `AsJSON(rows *records.Set) (string, error)` in `target/internal/report/json.go` by adapting ordered records to existing JS values and appending one LF.
  Depends: T001, existing `target/internal/records/set.go`
  Test: `target/internal/report/json_test.go`: empty set → `"{}\n"`; realistic twelve-record set → exact decoded SPEC JSON raw text, including field order.
  Acceptance: PLAN WP07; SPEC FR-002 and JSON fixture.

- [x] T009 [US1] Implement `Renderer.Render(rows *records.Set, opts Options, schema jsvalue.Value) (string, error)` in `target/internal/report/render.go`, rewrite first and select JSON > CSV > Markdown > summary > tree.
  Depends: T002, T003, T004, T006, T007, T008
  Test: `target/internal/report/render_test.go`: empty JSON+CSV → `"{}\n"`; empty CSV+Markdown → `"\"module name\",\"license\",\"repository\""`; empty Markdown → `"\n"`; empty tree and summary → `""`; realistic fixture for all five formats → exact corresponding SPEC raw strings.
  Acceptance: PLAN WP07; SPEC FR-001/002/005 and complete realistic fixture outputs.

- [x] T010 [US1] Implement `Print(v jsvalue.Value, log func(string)) error` in `target/internal/report/print.go` using the tree port.
  Depends: T004
  Test: `target/internal/report/print_test.go`: TC-002 function is callable; TC-008 `[{}]` → single logged string `"└─ 0\n"`; empty object → single logged string `""`.
  Acceptance: PLAN WP10; SPEC TC-002/008.

- [x] T011 [US1] Extend `State.Wrap(style, text string) string` only where needed in `target/internal/termstyle/style.go` to preserve chalk 2.4.2 close reopening and newline behavior for blue, dim and green.
  Depends: existing `target/internal/termstyle/state.go`
  Test: `target/internal/termstyle/style_test.go`: enabled blue `"a\nb"` → `"\x1b[34ma\x1b[39m\n\x1b[34mb\x1b[39m"`; disabled blue `"foo"` → `"foo"`; enabled green `""` → `""`.
  Acceptance: PLAN WP02; SPEC FR-007. Reuse existing implementation; do not duplicate it.

- [x] T012 [US1] Verify `Renderer.RewriteKeys` integration with cached style in `target/internal/report/rewrite_test.go`, adding any correction to that same function if the test fails.
  Depends: T007, T011
  Test: `target/internal/report/rewrite_test.go`: disabled Chalk plus `@team/a@1.0.0` ISC and `@team/a@2.0.0` MIT → exact sole-record tree and stdout shown in SPEC Scoped-key collision; stderr `""`, status 0.
  Acceptance: PLAN WP06; SPEC Story 3 scenario 3.

## Phase 4 — Story: Save output or copy licenses (Priority: P2)

- [x] T013 [US2] Verify and complete `func (OS) Mkdir(path string, mode os.FileMode) error` in `target/internal/localfs/os.go`, reusing the existing adapter.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: create `<temp>/a` with mode `0777` → nil and directory exists; create the same path again → `errors.Is(err, syscall.EEXIST)` is true.
  Acceptance: PLAN WP08; SPEC FR-010.

- [x] T014 [US2] Verify and complete `func (OS) Stat(path string) (os.FileInfo, error)` in `target/internal/localfs/os.go`, following symlinks.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: symlink `<temp>/link` to directory `<temp>/a` → `IsDir()` true; stat `<temp>/missing` → `errors.Is(err, syscall.ENOENT)` true.
  Acceptance: PLAN WP08; SPEC FR-010.

- [x] T015 [US2] Verify and complete `func (OS) WriteFile(path string, data []byte, mode os.FileMode) error` in `target/internal/localfs/os.go` with truncating overwrite.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: existing file bytes `"long"` then write `"x"` → nil and bytes `"x"`; writing directory `<temp>/dir` → `errors.Is(err, syscall.EISDIR)` true.
  Acceptance: PLAN WP08; SPEC FR-005/008.

- [x] T016 [US2] Verify and complete `func (e *FSError) Error() string` in `target/internal/report/mkdirp.go`.
  Depends: none
  Test: `target/internal/report/mkdirp_test.go`: `FSError{Op:"mkdir",Path:"/audit/occupied",Code:"EEXIST",Description:"file already exists"}` → `"Error: EEXIST: file already exists, mkdir '/audit/occupied'"`; `FSError{Op:"read",Code:"EISDIR",Description:"illegal operation on a directory"}` → `"Error: EISDIR: illegal operation on a directory, read"`.
  Acceptance: PLAN WP08; SPEC FR-008/010.

- [x] T017 [US2] Verify and complete `func (e *FSError) Unwrap() error` in `target/internal/report/mkdirp.go`.
  Depends: none
  Test: `target/internal/report/mkdirp_test.go`: `FSError{Cause:syscall.EACCES}` → `errors.Is(err, syscall.EACCES)` true.
  Acceptance: PLAN WP08; SPEC FR-008.

- [x] T018 [US2] Verify and complete `func fsError(op, path string, err error) error` in `target/internal/report/mkdirp.go`, preserving the underlying error and mapping POSIX errno.
  Depends: T016, T017
  Test: `target/internal/report/mkdirp_test.go`: `fsError("open","/audit/d",syscall.ENOENT)` → `"Error: ENOENT: no such file or directory, open '/audit/d'"`; `fsError("open","/audit/d",syscall.EACCES)` → `"Error: EACCES: permission denied, open '/audit/d'"`; both retain `errors.Is` identity.
  Acceptance: PLAN WP08; SPEC filesystem failure vectors.

- [x] T019 [US2] Verify and complete `func mkdirpWith(fs mkdirpFS, path string) error` and its private recursive `mkdirpAbs` helper in `target/internal/report/mkdirp.go` as the mkdirp 0.5.6 sync port.
  Depends: T013, T014, T018
  Test: `target/internal/report/mkdirp_test.go`: absent `/audit/a/b` → parent and child created; existing directory → nil; regular `/audit/occupied` → `"Error: EEXIST: file already exists, mkdir '/audit/occupied'"`; stat failure retains original mkdir error.
  Acceptance: PLAN WP08; SPEC FR-010.

- [x] T020 [US2] Verify and complete `func Mkdirp(path string) error` in `target/internal/report/mkdirp.go` by binding the real `localfs.OS`.
  Depends: T019
  Test: `target/internal/report/mkdirp_test.go`: `<temp>/a/b` absent → nil and directory exists; existing regular `<temp>/occupied` → error code EEXIST and operation mkdir.
  Acceptance: PLAN WP08; SPEC FR-010.

- [x] T021 [US2] Implement `Sink.AsFiles(rows *records.Set, dir string) error` in `target/internal/report/files.go`, copying raw bytes in record order with cwd-relative sources, mkdirp, warnings and first-error partial progress.
  Depends: T015, T019, T020, existing `target/internal/records/set.go`, `target/internal/localfs/os.go`
  Test: `target/internal/report/files_test.go`: TC-014 equivalent `foo` with license and missing `bar` → filename `foo-LICENSE.txt`, warning `"no license file found for: bar\n"`; fixture → d bytes `"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"`, g bytes `"ISC\n"`, ten exact SPEC warnings; empty map creates base; directory source → `"Error: EISDIR: illegal operation on a directory, read"`; g destination directory preserves d copy and prior warnings.
  Acceptance: PLAN WP09; SPEC FR-004/008 and partial-progress vectors; EISDIR wording is the stated uncertain baseline.

- [x] T022 [US2] Implement `Sink.WriteReport(path, text string) error` in `target/internal/report/sink.go` using mkdirp and overwrite without extra LF.
  Depends: T015, T020
  Test: `target/internal/report/sink_test.go`: path `/audit/report` and text `"{}\n"` → file bytes `"{}\n"`, no stdout; occupied parent → `Error: EEXIST: file already exists, mkdir '/audit/occupied'`; output directory → `Error: EISDIR: illegal operation on a directory, open '/audit/desk'`.
  Acceptance: PLAN WP10; SPEC FR-005/008/010.

- [x] T023 [US2] Implement `Sink.Emit(rows *records.Set, text string, opts Options) error` in `target/internal/report/sink.go` with files > out > stdout precedence.
  Depends: T021, T022, existing `target/internal/console`
  Test: `target/internal/report/sink_test.go`: empty rows, files `/audit/copies`, out `/audit/report`, text `"{}\n"` → copies directory exists, report absent, stdout `""`; no sink flags and text `"{}\n"` → stdout `"{}\n\n"`.
  Acceptance: PLAN WP10; SPEC FR-001/005.

## Phase 5 — Story: Diagnose callback error and coloring (Priority: P3)

- [x] T024 [US3] Implement `Callback(pending error, rows *records.Set) error` as the report callback seam in `target/internal/report/callback.go`, writing callback diagnostics separately, rendering before selecting a sink, and returning typed failures.
  Depends: T009, T023, existing `target/internal/selection`
  Test: `target/internal/report/callback_test.go`: pending `Error("No packages found in this path..")`, empty rows, JSON → two stderr writes `"Found error\n"` and `"Error: No packages found in this path..\n"`, stdout `"{}\n\n"`, nil fatal; shadowed `hasOwnProperty` with both sinks → `TypeError: obj.hasOwnProperty is not a function`, neither destination created.
  Acceptance: PLAN WP10; SPEC FR-006/008 and paired pre-sink examples.

## Phase 6 — Validation

- [x] T025 Verify the existing `Callback` wiring across render and sink in `target/internal/report/integration_test.go`, without introducing a second implementation.
  Depends: T024
  Test: `target/internal/report/integration_test.go`: empty selected rows with Markdown and file sink → file `"\n"`, stdout `""`; same rows with stdout sink → stdout `"\n\n"`, stderr `""`; bad-layout tree with both sinks → `TypeError: obj.hasOwnProperty is not a function`, neither sink exists.
  Acceptance: PLAN WP10 and Validation; SPEC FR-001/005/008.

- [x] T026 Add deterministic real-subprocess filesystem-race coverage of `Sink.AsFiles` in `target/internal/report/files_subprocess_test.go`, using only a test-binary child and test-only filesystem wrapper that delegates to the real OS.
  Depends: T021, T024
  Test: `target/internal/report/files_subprocess_test.go`: in the child, let the real existence check for d succeed, then synchronously remove the real source before delegating the real `ReadFile` → stdout `""`, stderr exactly the three SPEC warnings for `@team/a@1.0.0`, `b@1.0.0`, `c@1.0.0` followed by `"Error: ENOENT: no such file or directory, open '<absolute d path>'\n"`, exit 1, copy base exists and no copies; in a separate unprivileged child, after the successful real existence check, remove source read permission before the real `ReadFile` → identical warnings followed by `"Error: EACCES: permission denied, open '<absolute d path>'\n"`, exit 1, same side effects. Establish and assert the privilege precondition (drop privileges where available); do not substitute a fabricated errno or silently pass when the environment cannot enforce EACCES.
  Acceptance: PLAN WP09/WP10 and SPEC filesystem failure and partial-progress vectors. The child invokes the actual callback/sink and OS operations, with no production test flags, stand-in executable, or production fault injection.

- [ ] T027 Add externally synchronized stock-executable race verification in `target/cmd/license-checker/report_race_executable_test.go`, using real fixture files and no production hooks or test-binary child.
  Blocked: On this host, developer mode is disabled; LLDB resolved a breakpoint in the debug-built stock executable, but `run` did not launch within 25 seconds, and a separate attach to the same executable blocked on a FIFO did not complete within 15 seconds. The required source-read breakpoint and both post-existence race checks could not be reached. The unprivileged EACCES precondition was separately verified; debugger capability remains unavailable.
  Depends: T021, T024, existing `target/cmd/license-checker/main.go`
  Test: `target/cmd/license-checker/report_race_executable_test.go`: build the actual `./cmd/license-checker` executable with debug symbols; launch it unprivileged on the realistic fixture with `--no-color --json --files <copies>` and externally stop it at the real `Sink.AsFiles` source-read call after d's successful existence check, using a debugger breakpoint targeted to that call site; verify the stopped call is for the absolute d path. For ENOENT remove that file before resuming; for EACCES instead remove its read permission, prove the executable's effective identity cannot read it, then resume. Each run → stdout `""`, exit 1, stderr exactly `"no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nError: ENOENT: no such file or directory, open '<absolute d path>'\n"` or respectively the same warnings followed by `"Error: EACCES: permission denied, open '<absolute d path>'\n"`; copy base exists, no d or later copies, no later warnings. Capture debugger output separately from the executable's stdout/stderr. Assert that the breakpoint was reached after a successful real existence check; do not inject errno, replace filesystem operations, or use timing sleeps.
  Acceptance: PLAN WP11 and SPEC filesystem failure and partial-progress vectors; debugger attachment and privilege capability must be established rather than treating an unexecuted case as a pass.

## Phase 7 — Polish & Cross-Cutting

- [x] T028 Wire `runWithStages(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector, stages commandStages) cli.Result` in `target/cmd/license-checker/main.go` to the real F-007 callback after policy and existing `selection.Deliver`, propagate fatal errors and retain early exits.
  Depends: T024, T025, T026, existing F-001–F-006 command wiring
  Test: `target/cmd/license-checker/main_test.go`: policy refusal → status 1 and callback not called; pending empty scan error plus JSON → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, status 0; formatter TypeError → status 1 and no sink.
  Acceptance: PLAN WP11; architecture implementation order F-007.

- [x] T029 Build and execute the real binary in `target/cmd/license-checker/report_executable_test.go` using temporary real input files for the complete SPEC realistic fixture and adapted absolute paths.
  Depends: T028
  Test: `target/cmd/license-checker/report_executable_test.go`: build `./cmd/license-checker` → exit 0; run realistic JSON, CSV, Markdown, tree and summary separately → stdout each exact SPEC raw string plus LF, stderr `""`, exit 0; run paired baseline files+out → stdout `""`, ten exact warnings, exit 0, d/g exact bytes and no report; bad layout files+out → stdout `""`, stderr `"TypeError: obj.hasOwnProperty is not a function\n"`, exit 1, neither sink exists; directory-copy → stdout `""`, stderr `"Error: EISDIR: illegal operation on a directory, read\n"`, exit 1 and empty created base; occupied parent → stdout `""`, stderr `"Error: EEXIST: file already exists, mkdir '<adapted occupied path>'\n"`, exit 1; empty scan JSON → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0; TC-001 equivalent → exit 0. Cover each complete error example in SPEC filesystem table using real fixtures or deterministic fault seams where permissions cannot be reproduced.
  Acceptance: PLAN WP11 and Validation; SPEC full examples, SC-001–004. Do not compare against an executed source program.

## Implementation Strategy

- **Recommended start**: T001–T005 and T011 are independent once existing packages are available.
- **Risk areas**: JS ordering/coercion, treeify shadow/cycle behavior, native error wording, partial writes and formatter-before-sink ordering. Filesystem diagnostic wording is a specified uncertain baseline, not an observed source trace.
- Carry forward earlier open risks without claiming resolution: F-005 JS whitespace; F-004 NODE_DEBUG structured format/task-order; F-003 NOTICE race; F-002 ELOOP; Phase 1 debug traces. They affect upstream fixture fidelity, not permission to change frozen artifacts.
- **Unresolved items**: none identified in this use case; no `NEEDS CLARIFICATION` markers.
- **Per-story tasks**: US1 12, US2 11, US3 1. MVP is T001–T012, with existing upstream stages; executable delivery also requires T013–T029.
- **Format validation**: 29 sequential checklist tasks; each includes a concrete path, Depends, Test and Acceptance.
- **Handoff checklist**: all P1 tasks completed; validation passes; Builder starts BUILD.md evidence; no unresolved clarification.
