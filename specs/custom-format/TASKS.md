# Implementation Tasks: Custom Format Loading (F-003)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. Existing `target/` contains partial later-stage code; reuse it rather than recreating packages. Test first; never execute the source.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 11 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 9 |
| Validation | 0 |
| Polish / cross-cutting | 0 |
| Executable wiring and behavior | 2 |
| Parallel opportunities | 2 |
| MVP scope (P1 stories) | 5 |

All checklist tasks have sequential IDs, exact paths, `Depends:`, concrete test cases and `Acceptance:`. Signatures below are decomposition targets; adapt names only to existing types without weakening contracts. Test cases reference SPEC source predicates before derived stronger examples. The legacy `customfmt.LoadFormat` accepts only objects and returns Go errors; the scan uses the newer loader instead. `Object.Set` treats `__proto__` specially; JSON object construction must instead create an own data property.

## Phase 1 — Setup

No tasks: the module and command already exist.

## Phase 2 — Foundation

No tasks: F-002 owns the shared packages; F-003 extensions are assigned to the stories below.

## Phase 3 — Story: Load a custom format (Priority: P1)

- [x] T001 [US1] Extend `func (o *Object) DefineOwn(key string, v Value)` in `target/internal/jsvalue/object.go`, with tests in `target/internal/jsvalue/object_test.go`, for JSON data-property insertion without changing ordinary `Set`.
  Depends: none; existing F-002 `Object`, `Get` and `OwnKeys`.
  Test: define `a=1`, `b=2`, `a=3` → keys `["a","b"]`, values `3,2`; define `__proto__=4` → own keys `["__proto__"]`, `Get("__proto__")` → `4`; define keys `["10","2","a"]` → `["2","10","a"]`.
  Acceptance: SPEC FR-002, FR-007; PLAN WP2; ordinary assignment retains existing prototype behavior.

- [x] T002 [US1] Implement `func decodeNumber(s string) Value` in `target/internal/jsvalue/json.go`, with tests in `target/internal/jsvalue/json_test.go`.
  Depends: none; existing `NewValue`.
  Test: `"42"` → number `42`; `"9007199254740993"` → number `9007199254740992`; `"1e400"` → positive Infinity; `"-0"` → negative-zero number.
  Acceptance: SPEC FR-002, FR-007; PLAN WP2 JS number semantics.

- [x] T003 [US1] Implement `func decodeToken(d *json.Decoder) (Value, error)` in `target/internal/jsvalue/json.go`, with tests in `target/internal/jsvalue/json_test.go`; its private single-use recursive helpers belong here.
  Depends: T001, T002.
  Test: TC-002 correct fixture bytes at SPEC § Exact source fixture bytes → ordered keys `["name","version","description","licenses","licenseFile","licenseText","licenseModified"]`, respective values `["","","","","none","none","no"]`; `{"a":1,"b":2,"a":3}` → `{a:3,b:2}`; `["x",false,null]` → array with those values.
  Acceptance: SPEC FR-002, FR-007; PLAN WP2; preserve nested object ordering and all roots.

- [x] T004 [US1] Implement `func New(readFile ReadFile) *Loader` in `target/internal/customfmt/load.go`, with tests in `target/internal/customfmt/load_test.go`, retaining the injected function without performing I/O.
  Depends: none.
  Test: `New(reader)` → non-nil loader and reader call count `0`; subsequent loader calls use that same reader.
  Acceptance: PLAN WP3; architecture §3 injection and synchronous I/O.

## Phase 4 — Story: Preserve failures and JSON values (Priority: P2)

- [x] T005 [US2] Implement `func NewErrorValue(kind, message string) Value` in `target/internal/jsvalue/error.go`, with tests in `target/internal/jsvalue/error_test.go`; represent native error metadata on the same reference-identity value using existing object access.
  Depends: none; existing `NewValue`, `Truthy`, `Get`, `Set`, `OwnKeys`.
  Test: TC-005 `NewErrorValue("Error","did not specify a path")` → truthy Error, message exactly `"did not specify a path"`, enumerable keys `[]`; two calls → distinct identity; `NewErrorValue("SyntaxError","x")` → kind `SyntaxError`, message `"x"`, keys `[]`.
  Acceptance: SPEC FR-001, FR-003, FR-008; PLAN WP1; message and stack not injected as enumerable defaults.

- [x] T006 [US2] Extend `func MapReadError(path string, err error) Value` in `target/internal/jsvalue/error.go`, with tests in `target/internal/jsvalue/error_test.go`, using `errors.Is`/`errors.As` to preserve numeric errno and the complete available symbolic POSIX errno mapping on the target Darwin profile, not a selected-code whitelist.
  Depends: T005.
  Test: TC-004 `path="./NotExitingFile.json"`, `&os.PathError{Op:"open",Path:"./NotExitingFile.json",Err:syscall.ENOENT}` → truthy Error with `code:"ENOENT"`, `syscall:"open"`, `path:"./NotExitingFile.json"`, numeric `errno:-2` on Darwin; wrapped same error → same metadata; permission-denied path → Error with `code:"EACCES"` and supplied path; Darwin `&os.PathError{Op:"open",Path:"long",Err:syscall.ENAMETOOLONG}` → enumerable `code:"ENAMETOOLONG"`, `syscall:"open"`, `path:"long"`, `errno:-63`; wrapped same error → same metadata. Create `loop` as a symlink to itself in `t.TempDir`, invoke `os.ReadFile(loop)` and map its error → enumerable `code:"ELOOP"`, `syscall:"open"`, `path:loop`, `errno:-62` on Darwin; stdout/stderr remain empty. A table over all symbolic errno values available to the target verifies each maps to its matching symbolic code and native numeric errno rather than dropping unlisted codes.
  Acceptance: SPEC FR-003, FR-008 and TC-004; PLAN WP1; preserve available native error metadata for downstream enumeration, including real symlink failures; do not print Go wrapping prefixes or invent pinned runtime message text.

- [x] T007 [US2] Implement `func DecodeJSONValue(data []byte) Value` in `target/internal/jsvalue/json.go`, with tests in `target/internal/jsvalue/json_test.go`; use the ordered token decoder and return SyntaxError as data.
  Depends: T003, T005.
  Test: TC-002 exact 143-byte fixture → ordered seven-field value from T003; TC-003 exact 116-byte broken fixture → SyntaxError, first invalid single quote offset `16`; `false` → false; `42` → 42; `null` → null; `{"a":1} x` → SyntaxError; `EF BB BF` followed by the exact TC-002 bytes → SyntaxError for leading U+FEFF, not the object; canonical bytes without BOM → the seven-field object.
  Acceptance: SPEC FR-002, FR-007–008 and Native-JSON profile; PLAN WP2; require complete input, no BOM strip, no output or exit.

- [x] T008 [US2] Implement `func (l *Loader) ParseJSON(path jsvalue.Value) jsvalue.Value` in `target/internal/customfmt/load.go`, with tests in `target/internal/customfmt/load_test.go`.
  Depends: T004, T006, T007.
  Test: TC-002 exact correct bytes → `licenseModified:"no"` and truthy `licenseText:"none"`; TC-003 broken bytes → Error of kind SyntaxError; TC-004 missing `./NotExitingFile.json` → Error `code:"ENOENT"`; TC-005 null → fresh Error `"did not specify a path"` and reader calls `0`; direct `""` → reader receives `""`; reader returns four-field SPEC fixture → exact ordered object; `["x",false]`, `42`, `"x"`, `false`, `null` → unchanged matching roots; two invalid-argument calls → distinct errors; all calls stdout/stderr `""`.
  Acceptance: SPEC US2 scenarios 1–7, FR-001–003, FR-005; PLAN WP3; no throw, print, exit or fallback.

## Phase 4b — Story: Load a custom format, selection (Priority: P1)

- [x] T009 [US1] Implement `func (l *Loader) SelectFormat(options *jsvalue.Object) (jsvalue.Value, bool)` in `target/internal/customfmt/load.go`, with tests in `target/internal/customfmt/load_test.go`; return selected property and its presence, preserving object identity.
  Depends: T008; existing `Truthy`, `Get`, `Set`.
  Test: TC-001 initialization portion: path to SPEC four-field fixture plus `{audit:"old"}` → `{description:"n/a",audit:"unset",licenseModified:"no",publisher:false}` in that order, same value in options and return; empty path plus `{audit:"old"}` → unchanged, reader calls `0`; absent path and format → `(undefined,false)` and no read; truthy path containing `null` → `(null,true)`.
  Acceptance: SPEC US1 scenarios 1–3, FR-004; PLAN WP4; no callback error or copy.

## Phase 5 — Validation

Unit and command checks are attached to their functions. `go test ./...` and binary checks are included in the last task.

## Phase 6 — Polish & Cross-Cutting

No independent documentation or cleanup tasks.

## Phase 7 — Executable wiring and behavior

- [x] T010 Implement `func loadFormat(options *jsvalue.Object, readFile customfmt.ReadFile) (jsvalue.Value, bool)` in `target/cmd/license-checker/main.go`, replacing the object-only `LoadFormat` branch in `target/cmd/license-checker/normal.go` at the actual initialization point; tests in `target/cmd/license-checker/normal_test.go` must exercise the same stage called by `runNormal`.
  Depends: T009, T008; existing F-002 `parseInvocation` and F-001 `earlyExit`; existing `runNormal`, records and graph consumers.
  Test: TC-001 initialization with real four-field fixture and prior `{audit:"old"}` → options and returned selected value exactly `{description:"n/a",audit:"unset",licenseModified:"no",publisher:false}` with matching reference, stdout/stderr `""`; missing path → `ENOENT` Error stored as data, not callback error or immediate loader diagnostic; help with custom path → no format read; selected `null` → actual null, not old object.
  Acceptance: SPEC FR-004–005, US1 scenario 2; PLAN WP5; load after preflight insertion point and before graph read, preserve actual value for consumers rather than coercing it to an object.

- [x] T011 Add `func TestCustomFormatExecutable(t *testing.T)` in `target/cmd/license-checker/realistic_test.go` to build the actual `target/cmd/license-checker` executable and run complete-stream/status checks using real temporary input files.
  Depends: T010; existing F-001 help output and F-005/F-006 scan/record consumers.
  Test: create the complete real `/scan` fixture from `specs/ANALYSIS.md` § Realistic fixture under `t.TempDir`, including implied directories, `theta/LICENSE` directory and all file bytes, replacing `format.json` with `null\n`; execute `--start <fixture> --json --no-color --customPath <fixture>/format.json` under the SPEC modern-V8 diagnostic profile → stdout `""`, stderr exactly `"TypeError: Cannot read properties of null (reading 'repository')\n"` excluding runtime-owned stack/excerpts/banner, exit `1`; also write the SPEC four-field format file and run `--help --customPath <file>` → stdout `""`, stderr exactly existing F-001 `helpText`, exit `0`; run `cd target && go test ./...` → exit `0`.
  Acceptance: SPEC US2 scenario 8 and controlled null-root example; PLAN WP5; architecture §5 actual executable, no simulated output and no source execution.

## Implementation Strategy

- **Recommended start**: T001, T002, T004 and T005 can start independently; preserve the task dependency notes.
- **Risk areas**: `JSON.parse` object `__proto__`, numeric overflow, error-as-data identity and filesystem error metadata. Existing downstream projection remains partial; see `BUILD.md` residual risks.
- **Integration status**: `BUILD.md` records that T009–T011 now pass the selected value through the real command and verify the realistic null-root executable example. Full historical TC-001 still lacks a fixed runner and graph; preserve its original predicates at the controlled boundary rather than inventing historical output.
- **Per-story tasks**: US1 5 (T001–T004, T009); US2 4 (T005–T008). Wiring and executable: 2 (T010–T011).
- **MVP**: T001–T004 and T009 plus their required error/decoder prerequisites T005–T008, then wiring T010; it is not an end-to-end scan claim.
- **Handoff**: complete reopened T006 and its test, rerun affected tests and executable validation, and update Builder-owned `BUILD.md` evidence.
