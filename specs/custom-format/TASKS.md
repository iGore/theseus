# Implementation Tasks: Load a custom format

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full F-002; historical record projection remains downstream.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 17 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 14 |
| Validation | 1 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 2 |
| MVP scope (P1 stories) | 9 |

Test first for each function. Dependencies on existing F-001 code refer to the current implementation, not a request to recreate it. The P1 parser prerequisites also support P2 and P3. Signatures below are implementation seams; keep `jsvalue.Value` as the boundary type.

## Phase 1 — Setup

No tasks: F-001 already created the module and shared packages.

## Phase 2 — Foundation

No tasks: shared extensions are ordered within the story that first needs them.

## Phase 3 — Story: Load a custom layout (Priority: P1)

- [x] T001 [US1] Implement `func NewError(message string) Value` in `target/internal/jsvalue/error.go`, with distinct Error identity and non-enumerable message/stack, inherited name, and truthiness, reusing `Object`.
  Depends: existing `target/internal/jsvalue/value.go` and `target/internal/jsvalue/object.go`
  Test: `target/internal/jsvalue/error_test.go`: TC-007, `NewError("did not specify a path")` → truthy Error, name `Error`, message `did not specify a path`, enumerable keys `[]`, distinct from `{}`.
  Acceptance: PLAN WP01; SPEC FR-002, FR-004.

- [x] T002 [US1] Implement `func NewSyntaxError(message string) Value` in `target/internal/jsvalue/error.go` preserving Error identity and SyntaxError name.
  Depends: T001
  Test: `target/internal/jsvalue/error_test.go`: `NewSyntaxError("Unexpected end of JSON input")` → truthy SyntaxError, exact message, enumerable keys `[]`.
  Acceptance: PLAN WP01; SPEC Story 2 scenario 2.

- [x] T003 [US1] Implement `func (OS) ReadFile(path string) ([]byte, error)` in `target/internal/localfs/os.go`, preserving the underlying operation, path and cause.
  Depends: existing `target/internal/localfs/os.go`
  Test: `target/internal/localfs/os_test.go`: temporary file containing `false` → bytes `false`, nil error; missing `missing.json` → nil bytes and `*os.PathError` with Op `open` and that path.
  Acceptance: PLAN WP01; SPEC FR-003–004.

- [x] T004 [US1] Implement `func JSONSyntaxError(input []byte, offset int) Value` in `target/internal/jsvalue/json.go` for the specified legacy diagnostic baseline, counting UTF-16 offsets.
  Depends: T002
  Test: `target/internal/jsvalue/json_test.go`: TC-005 exact SPEC bytes at offset 16 → SyntaxError `Unexpected token ' in JSON at position 16`, keys `[]`; `{` at end → `Unexpected end of JSON input`, keys `[]`.
  Acceptance: PLAN WP02; SPEC error fixtures and TC-005.

- [x] T005 [US1] Implement `func JSONTokens(input []byte) (tokens []JSONToken, syntax Value)` in `target/internal/jsvalue/json.go` using ordered lexical decoding, JS UTF-8/number/string semantics and complete-document validation.
  Depends: T004
  Test: `target/internal/jsvalue/json_test.go`: `["x",42,false,null]` → ordered array delimiters and scalar tokens `"x"`, `42`, `false`, `null`, no syntax error; `{} {}` → syntax Error, not two documents; TC-005 bytes → SyntaxError `Unexpected token ' in JSON at position 16`.
  Acceptance: PLAN WP02; SPEC FR-003–005.

- [x] T006 [US1] Implement `func parseJSONValue(tokens []JSONToken, pos *int) Value` in `target/internal/jsvalue/json.go`, recursively constructing ordered objects and arrays with existing `Object.Set`.
  Depends: T005
  Test: `target/internal/jsvalue/json_test.go`: tokens for `{"z":1,"2":"two","1":"one","a":false,"z":3}` → keys `["1","2","z","a"]`, values `["one","two",3,false]`; tokens for `["x","y"]` → array `["x","y"]`.
  Acceptance: PLAN WP03; SPEC FR-005 and Story 3 scenario 2.

- [x] T007 [US1] Implement `func ParseJSON(input []byte) Value` in `target/internal/jsvalue/json.go`, returning syntax errors as values.
  Depends: T005, T006
  Test: `target/internal/jsvalue/json_test.go`: TC-004 exact JSON → `licenseModified="no"` and `licenseText="none"`; `null` → null; `false` → false; `"ab"` → `ab`; `42` → number 42; `{` → SyntaxError `Unexpected end of JSON input`.
  Acceptance: PLAN WP03; SPEC FR-003–005, TC-004–005.

- [x] T008 [US1] Implement `func ReadErrorValue(err error, path string) jsvalue.Value` in `target/internal/layout/loader.go`, adapting filesystem failures without manifest-parser properties.
  Depends: T001, T003
  Test: `target/internal/layout/loader_test.go`: injected open ENOENT at `/audit/layout.json` → message `ENOENT: no such file or directory, open '/audit/layout.json'`, ordered pairs `[["errno",-2],["code","ENOENT"],["syscall","open"],["path","/audit/layout.json"]]`; injected EACCES → `EACCES: permission denied, open '/audit/layout.json'`, same ordered keys and errno -13; EPERM stays distinct.
  Acceptance: PLAN WP04; SPEC FR-004 and error fixtures; POSIX values are selected uncertain baselines.

## Phase 4 — Story: Preserve load failures as data (Priority: P2)

- [x] T009 [US2] Implement `func (l Loader) ParseJSON(path jsvalue.Value) jsvalue.Value` in `target/internal/layout/loader.go`, with `Loader` containing injected `ReadFile func(string) ([]byte,error)`.
  Depends: T003, T007, T008
  Test: `target/internal/layout/loader_test.go`: TC-004 exact fixture → `licenseModified="no"`, `licenseText="none"`; TC-005 exact bytes → SyntaxError `Unexpected token ' in JSON at position 16`, keys `[]`; TC-006 missing `./NotExitingFile.json` → Error code `ENOENT`; TC-007 null → Error `did not specify a path`, keys `[]`; direct `""` invokes reader with `""` and returns its Error; file `{` → SyntaxError `Unexpected end of JSON input`.
  Acceptance: PLAN WP04; SPEC FR-002–004 and TC-004–007.

- [x] T010 [US2] Implement `func (l Loader) Apply(path, existing jsvalue.Value) jsvalue.Value` in `target/internal/layout/loader.go`, replacing only for truthy path and retaining value identity otherwise.
  Depends: T009, existing `jsvalue.Truthy`
  Test: `target/internal/layout/loader_test.go`: empty path plus object `{"name":"old"}` → same object identity and zero reads; absent path plus undefined → undefined and zero reads; `/audit/missing.json` plus old object → ENOENT Error as data; path whose file is `null` → null.
  Acceptance: PLAN WP05; SPEC FR-001, FR-006 and Story 2.

## Phase 5 — Story: Preserve non-object JSON (Priority: P3)

- [x] T011 [US3] Extend `func (l Loader) Apply(path, existing jsvalue.Value) jsvalue.Value` in `target/internal/layout/loader.go` with its independent recording-consumer boundary tests, retaining the already implemented behavior.
  Depends: T010
  Test: `target/internal/layout/loader_test.go`: FR-006 input records `[{"name":"demo","version":"1.0.0","license":"MIT"},{"name":"abbrev","version":"1.0.9","license":"ISC","description":"Like ruby's abbrev module, but in js"}]` and file `{"name":"<<Default Name>>","description":"<<Default Description>>","pewpew":"<<Should Never be set>>"}` → consumer sees those records unchanged and schema keys `["name","description","pewpew"]` with exact values; files `null`, `["x","y"]`, `"ab"`, `42` → null, array `["x","y"]`, string `ab`, number 42.
  Acceptance: PLAN WP05; SPEC FR-005–006; TC-001–003 boundary contribution only.

## Phase 6 — Story: Load a custom layout — gate repair (Priority: P1)

- [x] T012 [US1] Repair `func JSONTokens(input []byte) ([]JSONToken, Value)` in `target/internal/jsvalue/json.go` so valid deeply nested JSON is not rejected by Go's 10,000-level `encoding/json` validation limit, while retaining full-document syntax validation.
  Depends: T005, T006, T007
  Test: `target/internal/jsvalue/json_test.go`: 10,001 `[` bytes followed by `0` and 10,001 `]` bytes → 20,003 ordered tokens, undefined syntax error; `ParseJSON` of the same input → 10,001 nested one-element arrays terminating in number 0; the same input missing its last `]` → SyntaxError, not a successful value.
  Acceptance: PLAN WP02–03; SPEC FR-003 and FR-005 require valid arbitrary JSON to survive without schema rejection.

## Phase 7 — Story: Preserve load failures as data — gate repair (Priority: P2)

- [x] T013 [US2] Repair `func ReadErrorValue(err error, path string) jsvalue.Value` in `target/internal/layout/loader.go` to preserve an EISDIR read failure instead of converting it to UNKNOWN.
  Depends: T003, T008, T009
  Test: `target/internal/layout/loader_test.go`: a real temporary directory passed through `Loader{ReadFile: (localfs.OS{}).ReadFile}.ParseJSON` → truthy Error with `code="EISDIR"`, `syscall="read"`, not `code="UNKNOWN"` and no thrown or scan error; injected `*os.PathError{Op:"read",Path:"/audit/layout.json",Err:syscall.EISDIR}` → Error with `code="EISDIR"` and `syscall="read"`.
  Acceptance: PLAN WP01 and WP04; SPEC FR-004 preserves actual file-read errors as data.

## Phase 8 — Validation

- [x] T014 Add `func TestLoaderDeniedOpen(t *testing.T)` in `target/internal/layout/loader_test.go` to exercise a real denied read as an unprivileged process, independently of injected errors.
  Depends: T003, T008, T009
  Test: `target/internal/layout/loader_test.go`: unprivileged read of a temporary file with mode `000` → Error message `EACCES: permission denied, open '<path>'` and ordered pairs `[["errno",-13],["code","EACCES"],["syscall","open"],["path","<path>"]]`, substituting the exact temporary path; if the execution environment cannot run an unprivileged reader, explicitly skip and record that verification limitation rather than treating an injected failure as evidence.
  Acceptance: PLAN validation gates; SPEC Story 2 scenario 4 and error fixtures, selected POSIX baseline.

## Phase 9 — Story: Preserve load failures as data — ENOTDIR gate repair (Priority: P2)

- [x] T015 [US2] Repair `func ReadErrorValue(err error, path string) jsvalue.Value` in `target/internal/layout/loader.go` to preserve ENOTDIR and its POSIX compatibility errno rather than mapping it to UNKNOWN.
  Depends: T003, T008, T009, T013
  Test: `target/internal/layout/loader_test.go`: create a regular temporary file `<dir>/file`, then load `<dir>/file/child` using `Loader{ReadFile: (localfs.OS{}).ReadFile}` → truthy Error with ordered enumerable pairs `[["errno",-20],["code","ENOTDIR"],["syscall","open"],["path","<dir>/file/child"]]`, substituting the real absolute temporary path; error is returned as data.
  Acceptance: PLAN WP01 and WP04; SPEC FR-004 preserves file-read errors and their enumerable properties.

## Phase 10 — Polish & Cross-Cutting

- [x] T016 Wire and verify `func run(inv cli.Invocation, stdout, stderr io.Writer) cli.Result` in `target/cmd/license-checker/main.go` to call real `layout.Loader.Apply` once after dispatch on normal scans, exposing the actual typed layout at the command handoff; preserve early dispatch and add no fake scan or output.
  Depends: T010, T011, T012, T013, T014, T015, existing `cli.Parse`, `cli.Dispatch`, `cli.CustomPath`, `cli.CustomFormat`
  Test: `target/cmd/license-checker/main_test.go`: realistic file `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}` and `--customPath` → boundary keys `["name","description","licenseModified","path","licenseText","copyright"]`, values `["none","n/a","no",false,"none","none"]`, stdout `""`, stderr `""`, status 0; `-h` with a custom path → no layout read and F-001 exact help stderr, stdout `""`, status 0.
  Acceptance: PLAN WP06; SPEC FR-001, FR-006 and realistic intermediate output; architecture composition order.

- [x] T017 Verify `func TestExecutableCustomLayout(t *testing.T)` in `target/cmd/license-checker/main_test.go` builds and executes the real binary against temporary input files, and run `go test ./...`, `go test -race ./...`, and `go build ./cmd/license-checker` from `target/`.
  Depends: T016
  Test: `target/cmd/license-checker/main_test.go`: real file containing exactly `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}` with `--customPath <absolute-file>` → complete stdout `""`, stderr `""`, exit 0; `-vh --failOn MIT --onlyAllow ISC` → stdout `""`, exact F-001 worked help stderr from `specs/cli-invocation/SPEC.md`, exit 0.
  Acceptance: PLAN WP06 and validation gates; SPEC output contract. No F-002 report or error exit example exists to fabricate.

## Implementation Strategy

- **Recommended start**: T001 and T003 can proceed independently; T004 follows T002.
- **Critical path**: Error and JSON compatibility precede loading and command composition; see each task's Depends note.
- **Risk areas**: historical V8 diagnostic wording and POSIX errno baselines are explicitly uncertain; preserve the selected examples without presenting them as host-native facts. Complete JSON semantics and actual permission verification need particular care.
- **Deferred integration**: TC-001–003 historical record assertions require F-004 and the unreconstructed historical installation fixture; T011 tests only the specified independent boundary.
- **Format validation**: all 17 task lines have sequential IDs, exact paths, Depends, Test with concrete cases, and Acceptance; story tasks carry matching labels. T012, T013 and T015 are gate repairs mapped to their respective stories.
- **Unresolved items**: none requiring clarification; the historical fixture and downstream assertions are deferred as stated in PLAN.
- **Handoff checklist**:
  - [x] All P1 story tasks complete
  - [x] Validation tests pass
  - [x] BUILD.md evidence artifact started
  - [x] No unresolved NEEDS CLARIFICATION items
