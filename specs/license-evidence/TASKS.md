# Implementation Tasks: Identify license evidence

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full F-003, with the real executable discovery needed to reach evidence errors; report generation and final sentinel overrides remain downstream.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 43 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 12 |
| Story phases | 18 |
| Validation | 1 |
| Polish / cross-cutting | 12 |
| Parallel opportunities | 7 independent foundation tasks |
| MVP scope (P1 stories) | 9 story tasks plus prerequisites |

All tasks are test-first. Signatures below are implementation seams; `jsvalue.Value`, `jsvalue.Object`, `cli.Result`, `layout.Loader`, `localfs.OS.ReadFile`, `jsvalue.Truthy` and object slot semantics already exist. Never run or install the source. Port indexed dependencies via CodeGraphContext, retaining attribution. No source golden capture.

**Carried risk:** prior F-002 closure under the three-run rule leaves `target/internal/layout/loader.go` `ReadErrorValue` mapping ELOOP to UNKNOWN. Do not silently claim this was fixed or reopen frozen artifacts.

## Phase 1 — Setup

No setup assigned to this use case.

## Phase 2 — Foundation

- [x] T001 Verify `func decodeIDs(data []byte) []string` in `target/internal/spdx/ids.go`, shared by both pinned datasets, with a direct test of the existing implementation.
  Depends: none
  Test: `target/internal/spdx/ids_test.go`: bytes `["MIT","ISC"]` → `["MIT","ISC"]`; malformed bytes `[` → panic.
  Acceptance: PLAN WP01; SPEC FR-001; retain attributed pinned data.

- [x] T002 Implement `func IsLicenseID(id string) bool` in `target/internal/spdx/ids.go`, porting complete ordered active and deprecated `spdx-license-ids` 3.0.24 indexed data with attribution.
  Depends: T001
  Test: `target/internal/spdx/ids_test.go`: TC-035 `MIT`, `LGPL-2.0`, `Apache-2.0`, `BSD-2-Clause` → true; `bzip2-1.0.5` → true; `not-an-ID` → false; verify both datasets' counts and FNV checksums in `specs/result-selection/SPEC.md` pinned snapshot.
  Acceptance: PLAN WP01; SPEC FR-001; architecture dependency decisions.

- [x] T003 Implement `func IsException(id string) bool` in `target/internal/spdx/exceptions.go`, porting complete active `spdx-exceptions` 2.5.0 indexed data with attribution; do not load deprecated exceptions.
  Depends: T001
  Test: `target/internal/spdx/exceptions_test.go`: `LLVM-exception` → true; `Nokia-Qt-exception-1.1` → false; active table count and FNV checksum equal `specs/result-selection/SPEC.md` pinned snapshot.
  Acceptance: PLAN WP01; SPEC FR-001.

- [x] T004 Implement `func (OS) ReadDir(path string) ([]string, error)` in `target/internal/localfs/os.go` using unsorted `File.ReadDir`.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: empty temporary directory → `[]`, nil; missing `/missing-evidence-dir` → error preserving path and scandir operation.
  Acceptance: PLAN WP04; SPEC FR-009.

- [x] T005 Implement `func (OS) Exists(path string) bool` in `target/internal/localfs/os.go`.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: existing temporary directory → true; nonexistent child → false.
  Acceptance: PLAN WP04; SPEC FR-010.

- [x] T006 Implement `func (OS) Lstat(path string) (os.FileInfo, error)` in `target/internal/localfs/os.go`.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: regular file → regular; symlink to it → symlink and not regular; nonexistent child → ENOENT with lstat path.
  Acceptance: PLAN WP04; SPEC FR-004/009.

- [x] T007 Verify `func (OS) Realpath(path string) (string, error)` in `target/internal/localfs/os.go` as the real filesystem alias resolution used in discovery.
  Depends: none
  Test: `target/internal/localfs/os_test.go`: symlink `alias` to real temporary directory `pkg` → `filepath.EvalSymlinks(pkg)` and nil; nonexistent child → ENOENT.
  Acceptance: SPEC realistic fixture reachability; PLAN WP12; real discovery must avoid cyclic aliases.

- [x] T008 Implement `func IndexOf(v, needle jsvalue.Value) (int, error)` in `target/internal/jsvalue/indexof.go`, respecting JS string/array semantics and UTF-16 indices.
  Depends: none
  Test: `target/internal/jsvalue/indexof_test.go`: `("Custom: X","Custom:")` → 0; `(["UNKNOWN","MIT"],"UNKNOWN")` → 0; `(["UNKNOWN*","MIT"],"UNKNOWN")` → -1; `(7,"UNKNOWN")` → `TypeError: moduleInfo.licenses.indexOf is not a function`.
  Acceptance: PLAN WP04; SPEC algorithm step 5 and FR-009.

- [x] T009 Implement `func FSFailure(op, path string, err error) error` in `target/internal/evidence/errors.go` as a typed fatal diagnostic preserving underlying errors and specified POSIX wording.
  Depends: none
  Test: `target/internal/evidence/errors_test.go`: `(open,"/audit/desk/node_modules/d/LICENSE",EACCES)` → `Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'`; `(read,"",EISDIR)` → `Error: EISDIR: illegal operation on a directory, read`.
  Acceptance: PLAN WP04; SPEC failure output contract.

- [x] T010 Verify `func readFailure(path string, err error) error` in `target/internal/evidence/readme.go`, shared by README and candidate reads.
  Depends: T009
  Test: `target/internal/evidence/readme_test.go`: `("/audit/desk/node_modules/g/README.md",EACCES)` → `Error: EACCES: permission denied, open '/audit/desk/node_modules/g/README.md'`; same path with EISDIR → `Error: EISDIR: illegal operation on a directory, read`.
  Acceptance: PLAN WP04/WP08; SPEC FR-009 failure output contract.

- [x] T011 Implement `func TypeFailure(message string) error` in `target/internal/evidence/errors.go` as typed fatal compatibility error.
  Depends: none
  Test: `target/internal/evidence/errors_test.go`: `"str.replace is not a function"` → `TypeError: str.replace is not a function`; `"json.readme.toLowerCase is not a function"` → `TypeError: json.readme.toLowerCase is not a function`.
  Acceptance: PLAN WP04; SPEC FR-009.

- [x] T012 Verify `func jsTrim(s string) string` in `target/internal/evidence/text.go`, shared by text and copyright extraction, against ECMAScript whitespace.
  Depends: none
  Test: `target/internal/evidence/text_test.go`: `"\ufeff \tMIT\r\n"` → `"MIT"`; `" A \n B "` → `"A \n B"`; `"\u0085A\u0085"` → `"\u0085A\u0085"`.
  Acceptance: PLAN WP03; SPEC FR-006 and text/copyright transformations.

## Phase 3 — Story: Classify supplied license text (Priority: P1)

- [x] T013 [US1] Implement `func Scan(input string) ([]Token, error)` in `target/internal/spdx/scan.go`, porting `spdx-expression-parse` 3.0.1 `scan.js` and reachable scanner helpers, preserving token order, literal spaces, offsets and defects.
  Depends: T002, T003
  Test: `target/internal/spdx/scan_test.go`: TC-035 `MIT` → license token MIT; `!MIT` → `Error: Unexpected ` + "`T`" + ` at offset 3`; `MIT WITH Nokia-Qt-exception-1.1` → `Error: Unexpected ` + "`N`" + ` at offset 9`.
  Acceptance: PLAN WP05; SPEC FR-001; `specs/result-selection/SPEC.md` parser vectors.

- [x] T014 [US1] Verify `func (p *parser) token() *Token` in `target/internal/spdx/parse.go`.
  Depends: T013
  Test: `target/internal/spdx/parse_test.go`: token vector `[{Type:"LICENSE",String:"MIT"}]`, index 0 → that token; index 1 → nil without advancing.
  Acceptance: PLAN WP06; SPEC FR-001.

- [x] T015 [US1] Verify `func (p *parser) op(op string) bool` in `target/internal/spdx/parse.go`.
  Depends: T014
  Test: `target/internal/spdx/parse_test.go`: token `OPERATOR:"OR"`, index 0, `op("OR")` → true and index 1; `op("AND")` → false and index 0.
  Acceptance: PLAN WP06; SPEC FR-001.

- [x] T016 [US1] Refactor `func (p *parser) atom() (*Expression, error)` in `target/internal/spdx/parse.go` to call an injected `p.parseNested` callback for parenthesized expressions, retaining the indexed atom/reference/plus/WITH behavior; production callback is bound in T020, and test-only callbacks exercise this seam.
  Depends: T013, T014, T015
  Test: `target/internal/spdx/parse_test.go`: TC-035 `MIT` → `{license:"MIT"}`; TC-036 `GPL-2.0+ WITH Bison-exception-2.2` → `{license:"GPL-2.0",plus:true,exception:"Bison-exception-2.2"}`; tokenized `(MIT)` with test callback consuming `MIT` → `{license:"MIT"}` and closing parenthesis consumed; bare `LLVM-exception` → nil atom, nil error.
  Acceptance: PLAN WP06; SPEC FR-001.

- [x] T017 [US1] Verify `func (p *parser) binary(op string, next func() (*Expression, error)) (*Expression, error)` in `target/internal/spdx/parse.go`; the supplied `next` breaks the mutual grammar dependency.
  Depends: T015, T016
  Test: `target/internal/spdx/parse_test.go`: tokenized `MIT OR ISC OR X11`, `next=atom` → `{left:{license:"MIT"},conjunction:"or",right:{left:{license:"ISC"},conjunction:"or",right:{license:"X11"}}}`; tokenized `MIT OR )` → `Error: Expected expression`.
  Acceptance: PLAN WP06; SPEC SPDX right association and errors.

- [x] T018 [US1] Verify `func (p *parser) and() (*Expression, error)` in `target/internal/spdx/parse.go`.
  Depends: T016, T017
  Test: `target/internal/spdx/parse_test.go`: tokenized `MIT AND ISC` → `{left:{license:"MIT"},conjunction:"and",right:{license:"ISC"}}`.
  Acceptance: PLAN WP06; SPEC AND precedence.

- [x] T019 [US1] Implement `func (p *parser) expression() (*Expression, error)` in `target/internal/spdx/parse.go`, porting AND-before-OR and right-association.
  Depends: T017, T018
  Test: `target/internal/spdx/parse_test.go`: `MIT AND ISC OR BSD-2-Clause` → `{left:{left:{license:"MIT"},conjunction:"and",right:{license:"ISC"}},conjunction:"or",right:{license:"BSD-2-Clause"}}`; ` MIT ORISC ` → `{left:{license:"MIT"},conjunction:"or",right:{license:"ISC"}}`.
  Acceptance: PLAN WP06; SPEC parser contract.

- [x] T020 [US1] Implement `func Parse(input string) (*Expression, error)` in `target/internal/spdx/parse.go`, binding `p.parseNested = p.expression` before invoking the parser and porting `spdx-expression-parse` 3.0.1 `index.js` and parser completion/error behavior.
  Depends: T013, T016, T019
  Test: `target/internal/spdx/parse_test.go`: TC-036 `(GPL-2.0+ WITH Bison-exception-2.2)` → corresponding atom AST; `MIT OR` and `(  )` → `TypeError: Cannot read properties of null (reading 'type')`; each of 734 pinned IDs parses to its exact `{license:id}` and each of 66 active exceptions parses in `MIT WITH <id>`.
  Acceptance: PLAN WP06; SPEC FR-001 and F-005 pinned parser vectors.

- [x] T021 [US1] Implement `func Classify(v jsvalue.Value) (jsvalue.Value, error)` in `target/internal/evidence/classify.go`, catching only SPDX probe errors and applying the entire ordered SPEC predicate table.
  Depends: T011, T020
  Test: `target/internal/evidence/classify_test.go`: TC-011–036 exact values from SPEC, including TC-014 `prefixMIT\n` → null, TC-030 full CC0 text → `CC0-1.0*`, TC-036 expressions → unchanged; `The ISC License Permission is hereby granted, free of charge, to any` → `ISC*`; `MIT OR` → `MIT*`; `MIT\n` → `MIT*`; number 7 → `TypeError: str.replace is not a function`. TC-010 verifies callable seam.
  Acceptance: PLAN WP07; SPEC FR-001/009, Story 1, SC-002.

## Phase 4 — Story: Prefer applicable file evidence (Priority: P2)

- [x] T022 [US2] Implement `func LicenseFiles(entries []string) []string` in `target/internal/evidence/candidates.go`, with basename/extension lane matching and first encounter.
  Depends: none
  Test: `target/internal/evidence/candidates_test.go`: TC-001–009 exactly as SPEC; `["COPYING","LICENCE","LICENSE","README"]` → `["LICENSE","LICENCE","COPYING","README"]`.
  Acceptance: PLAN WP02; SPEC FR-003.

- [x] T023 [US2] Implement `func IsNotice(name string) bool` in `target/internal/evidence/notices.go`, retaining specified uppercase/basename/extension order.
  Depends: none
  Test: `target/internal/evidence/notices_test.go`: `NOTICE` → true; `NOTICE.md` → true; `notice.txt.bak` → false.
  Acceptance: PLAN WP10; SPEC FR-005.

- [x] T024 [US2] Implement `func EvidencePath(root, path string, relative bool) string` in `target/internal/evidence/path.go`.
  Depends: none
  Test: `target/internal/evidence/path_test.go`: TC-040–041 path contribution: `("/audit/desk","/audit/desk/node_modules/d/LICENSE",true)` → `node_modules/d/LICENSE`; same with false → `/audit/desk/node_modules/d/LICENSE`.
  Acceptance: PLAN WP09/10; SPEC FR-007.

- [x] T025 [US2] Implement `func ShouldReclassify(v jsvalue.Value) (bool, error)` in `target/internal/evidence/candidates.go`.
  Depends: T008, T011
  Test: `target/internal/evidence/candidates_test.go`: null → true; `"Custom: X"` → true; `"MIT*"` → false; `["UNKNOWN","MIT"]` → true; `["UNKNOWN*","MIT"]` → false; 7 → `TypeError: moduleInfo.licenses.indexOf is not a function`.
  Acceptance: PLAN WP09; SPEC FR-004/009.

- [x] T026 [US2] Implement `func ReloadREADME(fs FS, pkg *jsvalue.Object) error` in `target/internal/evidence/readme.go`, using injected filesystem and preserving fatal errors.
  Depends: T005, T009, T010, T011
  Test: `target/internal/evidence/readme_test.go`: path `/audit/desk/node_modules/g`, placeholder and exact README.md `ISC\n` → readme `ISC\n`; empty path → unchanged placeholder; readme 7 with truthy path → `TypeError: json.readme.toLowerCase is not a function`; denied README read → SPEC EACCES diagnostic.
  Acceptance: PLAN WP08; SPEC FR-009/010.

- [x] T027 [US2] Implement `func SelectManifestLicense(pkg *jsvalue.Object, current jsvalue.Value) (jsvalue.Value, error)` in `target/internal/evidence/manifest.go` with JS truthiness, array mapping, one-element collapse, object precedence and README fallback.
  Depends: T011, T021
  Test: `target/internal/evidence/manifest_test.go`: TC-038/039 inputs → `Custom: http://example.com/dummy-license` / `Custom: MY-LICENSE.md`; `{license:{type:"MIT",name:"ISC"}}` → `MIT`; `{license:["raw spelling",{name:"ISC"},3]}` → `["raw spelling","ISC",undefined]`; `licenses:[null]` → `TypeError: Cannot read properties of null (reading 'type')`; absent license and README `A report uses MIT terms.` → `MIT*`.
  Acceptance: PLAN WP08; SPEC FR-002/009.

- [x] T028 [US2] Implement `func ProcessNotices(fs FS, entries []string, pkgPath, root string, relative bool, fields *jsvalue.Object) error` in `target/internal/evidence/notices.go`.
  Depends: T006, T009, T023, T024
  Test: `target/internal/evidence/notices_test.go`: SPEC multi-NOTICE vector → `node_modules/d/notice.txt` even when include false; reverse `notice.txt`/`NOTICE.md` → `node_modules/d/NOTICE.md`; vanished NOTICE → `Error: ENOENT: no such file or directory, lstat '/audit/desk/node_modules/d/NOTICE'`; no NOTICE content reads.
  Acceptance: PLAN WP10; SPEC FR-005/007/009.

## Phase 5 — Story: Extract configured text and copyright (Priority: P3)

- [x] T029 [US3] Implement `func TransformLicenseText(content string, csv bool) string` in `target/internal/evidence/text.go`, with JS trim and newline behavior.
  Depends: T012
  Test: `target/internal/evidence/text_test.go`: `("a\n\"b\"\n",false)` → `a\n"b"`; same with true → `a 'b'`; SPEC fixture d CSV → `Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'`.
  Acceptance: PLAN WP03; SPEC FR-006 and Story 3.

- [x] T030 [US3] Implement `func ExtractCopyright(content string) (string, bool)` in `target/internal/evidence/copyright.go`, preserving source paragraph filtering and first-paragraph duplicate rule.
  Depends: T012
  Test: `target/internal/evidence/copyright_test.go`: TC-042 synthetic `"Copyright (c) Isaac Z. Schlueter and Contributors\n"` → `("Copyright (c) Isaac Z. Schlueter and Contributors",true)`; `"Copyright A\n\nCopyright B\n\nCopyright B"` → `("Copyright A*",true)`; `"Copyright notice X"` → `("",false)`.
  Acceptance: PLAN WP03; SPEC FR-006.

## Phase 6 — Validation

- [x] T031 Implement `func ProcessCandidates(fs FS, candidates []string, input Input, fields *jsvalue.Object) error` in `target/internal/evidence/candidates.go`, processing one candidate sequence and original index-zero fields; then exercise this seam alongside all prior helpers.
  Depends: T006, T009, T010, T021, T022, T024, T025, T029, T030
  Test: `target/internal/evidence/candidates_test.go`: TC-037 synthetic locale custom URL + LICENSE permission phrase → `MIT*`; d custom reference + LICENSE → `Apache*`, relative LICENSE, exact d text and `Copyright D. Second line*`; e LICENSE directory then COPYING GPL → `GPL-2.0*` with no primary fields; g existing `MIT*` + LICENSE `ISC\n` → `MIT*`, licenseText `ISC`; empty first file → `Undefined`; symlink first candidate skipped; required denied read → SPEC EACCES. Test both path modes and falsy-cache rereads.
  Acceptance: PLAN WP09, WP11 validation; SPEC FR-004/006/007/009 and TC-037/040–042 evidence contribution.

## Phase 7 — Polish & Cross-Cutting

- [x] T032 Verify `func (c Collector) Collect(input Input, fields *jsvalue.Object) error` in `target/internal/evidence/collector.go`, correcting the normalized fixture to use the exact SPEC fields while preserving collection behavior.
  Depends: T004, T005, T026, T027, T028, T031
  Test: `target/internal/evidence/collector_test.go`: all twelve independently supplied SPEC normalized rows → exact evidence projection table including d/e/g, array b, `null` i and `MIT` f; b uses `licenses:[{type:"BSD-3-Clause",name:"ignore"},"MIT"]`, c uses `licenses:[{type:"Public Domain"}]` (not singular `license`), and f sets `private:true` with `license:"MIT"`; TC-042 synthetic abbrev → exact copyright; false path → `UNKNOWN`; injected scandir EACCES → `Error: EACCES: permission denied, scandir '/audit/desk/node_modules/d'`; run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker` from `target/`.
  Acceptance: PLAN WP11 and validation gates; SPEC FR-002–010, SC-001/003/004. Historical full TC-037–042 traversal belongs to F-004.

- [x] T033 Implement `func ReadEvidenceManifest(path string, fs FS) (*jsvalue.Object, error)` in `target/internal/evidencescan/manifest.go` to read real package.json with existing ordered `jsvalue.ParseJSON`, retain manifest fields, set actual normalized path, and supply actual discovered README content or the specified missing-README placeholder; no synthetic production package.
  Depends: T032
  Test: `target/internal/evidencescan/manifest_test.go`: real `{"name":"d","licenses":[null],"private":true}` at `/audit/desk/node_modules/d/package.json` → object retaining `licenses:[null]`, `private:true`, path `/audit/desk/node_modules/d` and placeholder readme; real license `{"type":7}` → same object shape, not preclassified; g with real `Readme.md` bytes `# G\n\nA report uses MIT terms.\n` → normalized readme exactly those bytes; manifest `readme:7` remains number 7.
  Acceptance: SPEC normalized evidence inputs and failure output contract; PLAN WP12; F-004 normalization remains downstream except prerequisites needed here.

- [x] T034 Implement `func DiscoverPackageDirs(root string, fs FS) ([]string, error)` in `target/internal/evidencescan/discover.go` to discover real root and installed package directories, including scoped and nested packages, without fabricated manifests; preserve applicable filesystem order and skip missing entries.
  Depends: T004, T005, T006, T007
  Test: `target/internal/evidencescan/discover_test.go`: real root with `node_modules/d/package.json` and `node_modules/@team/a/package.json` → root plus d and scoped a directories, no nonexistent missing dependency; empty real root → root only. Test cyclic symlink → terminates without duplicate physical package.
  Acceptance: SPEC realistic fixture and failure boundary; executable reachability prerequisite; full F-004 resolver semantics remain downstream.

- [x] T035 Implement `func EvidenceInput(pkg *jsvalue.Object, root string, options cli.Options, layout jsvalue.Value) evidence.Input` in `target/internal/evidencescan/input.go`, deriving relative/CSV/custom/inclusion from actual invocation and layout without fake values.
  Depends: T033
  Test: `target/internal/evidencescan/input_test.go`: d path with `relativeLicensePath:true`, truthy six-field layout and `csv:false` → root `/audit/desk`, relative true, custom true, CSV false; `noticeFile:false` does not suppress NOTICE assignment.
  Acceptance: SPEC FR-005–007; architecture input propagation.

- [x] T036 Implement `func InitialFields(layout jsvalue.Value) *jsvalue.Object` in `target/internal/evidencescan/input.go` using existing ordered object semantics and schema defaults.
  Depends: T035
  Test: `target/internal/evidencescan/input_test.go`: six-field SPEC layout → initial `licenses:"UNKNOWN"`, `licenseText:"none"`, `copyright:"none"` in source order; absent file fields remain absent.
  Acceptance: SPEC output contract and independently supplied normalized inputs.

- [x] T037 Implement `func CollectDiscovered(root string, options cli.Options, layout jsvalue.Value, fs FS, collect func(evidence.Input,*jsvalue.Object) error) error` in `target/internal/evidencescan/scan.go`, invoking the real collector on each actual discovered manifest and returning the first fatal error without a report.
  Depends: T032, T033, T034, T035, T036
  Test: `target/internal/evidencescan/scan_test.go`: actual d package with `licenses:[null]` → `TypeError: Cannot read properties of null (reading 'type')`; actual d license `{"type":7}` → `TypeError: str.replace is not a function`; baseline twelve package real fixture → nil and real collector receives d and its actual path.
  Acceptance: SPEC failure output contract and realistic fixture; PLAN WP12, with executable gate reachability added in this phase.

- [x] T038 Implement `func newEvidenceCollector() evidence.Collector` in `target/cmd/license-checker/main.go` using real `localfs.OS`.
  Depends: T032
  Test: `target/cmd/license-checker/main_test.go`: collector against real d files → `Apache*`, relative LICENSE and NOTICE, exact d text and `Copyright D. Second line*`.
  Acceptance: PLAN WP12; architecture composition stage 3.

- [x] T039 Implement `func runWithCollector(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector) cli.Result` in `target/cmd/license-checker/main.go`, calling real discovery and the bound collector after dispatch/layout; fatal errors write only error text plus LF and return 1, early exits perform no discovery.
  Depends: T037, T038
  Test: `target/cmd/license-checker/main_test.go`: actual d manifest `licenses:[null]` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'type')\n"`, status 1; `-h` → help stderr and status 0 with no collector construction.
  Acceptance: SPEC failure output contract; PLAN WP12; F-004's full traversal and F-007 report remain downstream.

- [x] T040 Implement `func run(inv cli.Invocation, stdout, stderr io.Writer) cli.Result` in `target/cmd/license-checker/main.go` as the real adapter to `runWithCollector` and `newEvidenceCollector`.
  Depends: T038, T039
  Test: `target/cmd/license-checker/main_test.go`: `-vh --failOn MIT --onlyAllow ISC` → stdout `""`, stderr exactly existing `expectedHelp`, status 0; real `license:{type:7}` → stdout `""`, stderr `"TypeError: str.replace is not a function\n"`, status 1.
  Acceptance: PLAN WP12; SPEC failure output contract.

- [ ] T041 Implement `func TestEvidenceExecutableNoticeRace(t *testing.T)` in `target/cmd/license-checker/main_test.go` to verify the real NOTICE disappearance race in a built subprocess using actual filesystem operations and no production flag, collector replacement, or test-only executable.
  Blocked: Real subprocess LICENSE-open observation is unavailable as uid 501: `fs_usage` requires root, `dtrace` requires additional privileges, `/dev/auditpipe` is root-only, and Darwin kqueue vnode notifications expose no open event. No witnessed pre-lstat removal could be verified; the injected race does not satisfy this task.
  Depends: T040
  Test: build the real executable; create real d package with a regular LICENSE large enough to keep its required read in progress and a regular NOTICE; arrange an OS filesystem event observer before starting the process, wait for the real LICENSE open after d enumeration, then remove NOTICE while the license read is in progress. For a witnessed removal before NOTICE lstat, expect stdout `""`, stderr exactly `Error: ENOENT: no such file or directory, lstat '<fixture>/node_modules/d/NOTICE'\n`, exit 1. Bound retries and timeout; an unwitnessed schedule is not a pass and must be reported as an unresolved verification limitation. Do not claim the injected boundary case alone proves a subprocess race.
  Acceptance: SPEC failure output contract, NOTICE disappears after listing; PLAN validation gates.

- [x] T042 Wire `func main()` in `target/cmd/license-checker/main.go` to the real `run` status and actual process inputs, with no production stand-in or fabricated report.
  Depends: T040
  Test: `target/cmd/license-checker/main_test.go`: subprocess `--version` → stdout `""`, stderr `"25.0.1\n"`, exit 1; early help → stdout `""`, exact help stderr, exit 0.
  Acceptance: architecture composition root; SPEC failure boundary and PLAN WP12.

- [x] T043 Implement `func TestEvidenceExecutable(t *testing.T)` in `target/cmd/license-checker/main_test.go` building the target and exercising real discovered files plus deterministic injected OS failures at the same run/collector boundary.
  Depends: T042
  Test: with real twelve-package fixture, real layout and `--relativeLicensePath`, success → stdout `""`, stderr `""`, exit 0; mutate d manifest separately: `license:{type:7}` → stderr `"TypeError: str.replace is not a function\n"`; `licenses:[null]` → `"TypeError: Cannot read properties of null (reading 'type')\n"`; `licenses:[{type:7}]` plus regular LICENSE → `"TypeError: moduleInfo.licenses.indexOf is not a function\n"`; `readme:7,description:"Present"` → `"TypeError: json.readme.toLowerCase is not a function\n"`; all four stdout `""`, exit 1. At same real collector/run boundary inject EACCES opening g README → `"Error: EACCES: permission denied, open '/audit/desk/node_modules/g/README.md'\n"`; g README directory → `"Error: EISDIR: illegal operation on a directory, read\n"`; d scandir EACCES → `"Error: EACCES: permission denied, scandir '/audit/desk/node_modules/d'\n"`; disappearing d NOTICE → `"Error: ENOENT: no such file or directory, lstat '/audit/desk/node_modules/d/NOTICE'\n"`; d LICENSE open EACCES → `"Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'\n"`; each stdout `""`, exit 1. Use real unprivileged process for permission cases when feasible; injected operations for deterministic race/permission boundaries, never a fake production collector. Run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker` in `target/`.
  Acceptance: SPEC nine failure examples and realistic fixture; PLAN WP12, validation gates; verify no source execution or fabricated output.

## Implementation Strategy

- **Recommended start**: complete unchecked tests for existing T001–T032 before adding real package discovery.
- **Risk areas**: discovery is the minimum executable prerequisite, not a claim of full F-004 resolver parity; `readme:7` preservation must not be hidden by speculative normalization; exercise real permissions where feasible. Preserve the F-002 ELOOP open risk.
- **Handoff checklist**: all task tests pass; Builder records evidence in `BUILD.md`; exact nine failures remain covered without source execution.

Per-story tasks: US1 9, US2 7, US3 2; MVP covers T013–T021 plus prerequisites. All task lines include IDs and paths and have Depends, Test and Acceptance notes. No unresolved clarification is introduced; the broader F-004 traversal contract remains downstream.
