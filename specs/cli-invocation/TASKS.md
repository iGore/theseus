# Implementation Tasks: CLI Invocation, Help and Version

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full F-001, including real traversal of installed dependencies and report continuation for the realistic fixture. Later use cases extend this implementation. No fabricated scanner, hard-coded success, source execution, or claim of historical fixture parity.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 42 |
| Phase 1 (Setup) | 1 |
| Phase 2 (Foundation) | 0 |
| Story phases | 37 tasks |
| Validation | 0 |
| Final wiring and executable validation | 4 |
| Parallel opportunities | 2 |
| MVP scope (P1 stories) | 2 story tasks, plus dependencies and final wiring |

## Task Format Rules

Each numbered task includes a test file, concrete input and expected output, dependency and acceptance. Expected help bytes are the entire independent SPEC Complete output example followed by exactly `\n \n\n`. Checked boxes below reflect existing code and tests verified with `go test ./...`; new or materially expanded behavior remains unchecked.

## Phase 1 — Setup

- [x] T001 Implement `func TestModule(t *testing.T)` in `target/cmd/license-checker/main_test.go` for the existing `target/go.mod`.
  Depends: none
  Test: `func TestModule(t *testing.T)` in `target/cmd/license-checker/main_test.go`: `go list -m` from `target/` → `theseus/license-checker\n`, exit 0.
  Acceptance: PLAN WP4; ARCHITECTURE §2–3.

## Phase 2 — Foundation

No separate shared foundation package is assigned to F-001.

## Phase 3 — Story: Discover usage (Priority: P1)

- [x] T002 [US1] Implement `func TestHelpText(t *testing.T)` in `target/cmd/license-checker/main_test.go` for `helpText` in `target/cmd/license-checker/main.go`.
  Depends: T001
  Test: `func TestHelpText(t *testing.T)` in `target/cmd/license-checker/main_test.go`: `helpText` → the complete independent SPEC help bytes, including final `\n \n\n`.
  Acceptance: PLAN WP1; SPEC US1 and Output Contract.

- [x] T003 [US1] Implement `func literalEarlyFlags(args []string) (help, version bool)` in `target/cmd/license-checker/main.go`.
  Depends: T001
  Test: `func TestLiteralEarlyFlags(t *testing.T)` in `target/cmd/license-checker/main_test.go`: `["--start","/scan","--help"]` → `(true,false)`; `["ignored","-h"]` → `(true,false)`; `["--version"]` and `["-v"]` → `(false,true)`; `["--help","--version"]` and `["-v","-h"]` → `(true,true)`; `[]` → `(false,false)`.
  Acceptance: PLAN WP2; SPEC US1 and US3 scenario 2. F-002 owns complete parser semantics.

## Phase 4 — Story: Identify version (Priority: P2)

- [x] T004 [US2] Implement `func TestVersionText(t *testing.T)` in `target/cmd/license-checker/main_test.go` for `versionText` in `target/cmd/license-checker/main.go`.
  Depends: T001
  Test: `func TestVersionText(t *testing.T)` in `target/cmd/license-checker/main_test.go`: `versionText` → `25.0.1\n`.
  Acceptance: PLAN WP1; SPEC US2.

- [x] T005 [US2] Implement `func earlyExit(help, version bool, stderr io.Writer) (bool, int)` in `target/cmd/license-checker/main.go`.
  Depends: T002, T004
  Test: `func TestEarlyExit(t *testing.T)` in `target/cmd/license-checker/main_test.go`: `(true,true)` and `(true,false)` → `(true,0)`, complete SPEC help bytes; `(false,true)` → `(true,1)`, `25.0.1\n`; `(false,false)` → `(false,0)`, empty stderr.
  Acceptance: PLAN WP3; SPEC FR-002–003.

## Phase 5 — Story: Invoke the scanner (Priority: P3)

T006–T013 record the existing initial implementation, not completion of dependency scanning. T014–T029 replace its root-only path with actual file-derived graph, records, selection and report processing. Later use cases extend the covered behaviors.

- [x] T006 [US3] Implement `func decodeRootManifest(data []byte) (RootManifest, error)` and its `RootManifest` data type in `target/internal/npmgraph/manifest.go`.
  Depends: T001
  Test: `func TestDecodeRootManifest(t *testing.T)` in `target/internal/npmgraph/manifest_test.go`: `{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}` → name `fixture`, version `1.0.0`, license `MIT`, empty dependencies, nil error; `{` → non-nil parse error.
  Acceptance: PLAN WP4 target-only fixture; installed-graph SPEC FR-007; ARCHITECTURE assigns manifest reading to `internal/npmgraph`. This initial decoder is extended by F-005.

- [x] T007 [US3] Implement `func ReadRootManifest(dir string) (RootManifest, error)` in `target/internal/npmgraph/manifest.go`.
  Depends: T006
  Test: `func TestReadRootManifest(t *testing.T)` in `target/internal/npmgraph/manifest_test.go`: temporary `package.json` containing the T006 fixture → its exact decoded fields and nil error; absent `package.json` → non-nil error.
  Acceptance: SPEC FR-004; PLAN WP4 target-only fixture; read the actual file and propagate errors.

- [x] T008 [US3] Implement `func RootRecord(m npmgraph.RootManifest, path string) Record` and its `Record` data type in `target/internal/records/root.go`.
  Depends: T006
  Test: `func TestRootRecord(t *testing.T)` in `target/internal/records/root_test.go`: manifest `{name:"fixture",version:"1.0.0",license:"MIT"}`, path `/scan` → ID `fixture@1.0.0`, ordered fields `licenses:"MIT"`, `path:"/scan"`.
  Acceptance: package-records SPEC field-order contract and root path rule; ARCHITECTURE `internal/records`.

- [x] T009 [US3] Implement `func SelectRoot(r records.Record) records.Record` in `target/internal/selection/root.go`.
  Depends: T008
  Test: `func TestSelectRoot(t *testing.T)` in `target/internal/selection/root_test.go`: ID `fixture@1.0.0` with `licenses:"MIT", path:"/scan"` → identical ID and fields.
  Acceptance: record-selection SPEC normalization boundary; ARCHITECTURE `internal/selection`. This is the actual selection operation for the stated unfiltered record, not a stand-in for other options.

- [x] T010 [US3] Implement `func RenderRoot(r records.Record) string` in `target/internal/report/tree.go`, using the existing `Tree` traversal.
  Depends: T009
  Test: `func TestRenderRoot(t *testing.T)` in `target/internal/report/tree_test.go`: ID `fixture@1.0.0`, fields `licenses:"MIT", path:"/scan"` → `└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: /scan\n`; the tree string itself has no extra console LF.
  Acceptance: report-rendering SPEC FR-003, single-record case. Existing `Tree` is the treeify 1.1.0 port; T027 connects it to multiple records.

- [x] T011 [US3] Implement `func DeliverRoot(w io.Writer, report string) error` in `target/internal/delivery/stdout.go`.
  Depends: T010
  Test: `func TestDeliverRoot(t *testing.T)` in `target/internal/delivery/stdout_test.go`: input `└─ foo\n   └─ licenses: MIT\n` → writer bytes `└─ foo\n   └─ licenses: MIT\n\n`, nil error; a writer returning `io.ErrClosedPipe` → `io.ErrClosedPipe`.
  Acceptance: output-delivery SPEC stdout console newline; report-rendering SPEC FR-003.

- [x] T012 [US3] Implement `func runNormal(cwd string, stdout, stderr io.Writer) int` in `target/cmd/license-checker/normal.go`, connecting actual root-file read, projection, selection, tree rendering and delivery for the no-argument fixture.
  Depends: T007, T008, T009, T010, T011
  Test: `func TestRunNormal(t *testing.T)` in `target/cmd/license-checker/normal_test.go`: temporary cwd with `package.json` exactly `{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}` and empty `node_modules` → exit 0, stderr `""`, stdout `└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: <cwd>\n\n` with `<cwd>` replaced by the actual temporary directory.
  Acceptance: SPEC FR-004, TC-001 status predicate; PLAN WP4 target-only fixture. Read actual cwd and files and use computed values; the full scanner is extended by later owners.

- [x] T013 [US3] Extend `func run(args []string, stdout, stderr io.Writer) int` in `target/cmd/license-checker/main.go` to call the real T012 normal continuation after `earlyExit`.
  Depends: T003, T005, T012
  Test: `func TestRun(t *testing.T)` in `target/cmd/license-checker/main_test.go`: `["--help","--version","--failOn","MIT","--onlyAllow","ISC"]` → status 0, stdout `""`, stderr complete SPEC help; `["--version","--failOn","MIT","--onlyAllow","ISC"]` → status 1, stdout `""`, stderr `25.0.1\n`; no args with the T012 cwd fixture → status 0 and T012's complete output. `--out <absent-path> --help` leaves that path absent.
  Acceptance: PLAN WP4; SPEC FR-001–004; no reads or downstream operations before early exits. Adapt the existing tested guard code rather than recreating it.

## Phase 6 — Story: Installed dependencies and report continuation (Priority: P3)

- [x] T014 [US3] Extend `func decodeRootManifest(data []byte) (RootManifest, error)` in `target/internal/npmgraph/manifest.go` to retain the realistic fixture's license objects and arrays, dev/optional dependencies and arbitrary fields.
  Depends: T006
  Test: `target/internal/npmgraph/manifest_test.go`: `{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"}}` → name `deep`, version `1.0.0`, license object name `BSD-3-Clause`; beta fixture JSON → three ordered license entries BSD-3-Clause, Public Domain, MIT.
  Acceptance: installed-graph SPEC FR-007; package-records SPEC realistic extraction.

- [x] T015 [US3] Implement `func InstalledNames(dir string) ([]string, error)` in `target/internal/npmgraph/list.go`.
  Depends: T007
  Test: `target/internal/npmgraph/list_test.go`: `node_modules` with directories `b`, `a` → `["a","b"]`; empty `node_modules` → `[]`; absent `node_modules` → `[]`.
  Acceptance: installed-graph SPEC FR-008; installed but undeclared packages are not skipped.

- [x] T016 [US3] Implement `func ResolveInstalled(start, name string) (string, bool)` in `target/internal/npmgraph/resolve.go`.
  Depends: T015
  Test: `target/internal/npmgraph/resolve_test.go`: with `/scan/node_modules/shared` present and `/scan/node_modules/alpha/node_modules/shared` absent, `("/scan/node_modules/alpha","shared")` → `("/scan/node_modules/shared",true)`; missing `ghost` → `("",false)`.
  Acceptance: installed-graph SPEC US1 scenario 2 and US1 scenario 1.

- [x] T017 [US3] Implement `func ReadNode(dir string) (*Node, error)` and `Node` data in `target/internal/npmgraph/node.go`.
  Depends: T014, T015
  Test: `target/internal/npmgraph/node_test.go`: real `/scan/node_modules/deep/package.json` with `{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"}}` and no children → node ID `deep@1.0.0`, matching physical path, empty children, nil error.
  Acceptance: installed-graph SPEC FR-003, FR-007; read actual files.

- [x] T018 [US3] Implement `func ResolveGraph(root string) (*Node, error)` in `target/internal/npmgraph/graph.go` by recursively visiting installed directories, resolving declared edges and retaining node identity.
  Depends: T016, T017
  Test: `target/internal/npmgraph/graph_test.go`: ANALYSIS realistic fixture → sorted IDs `alpha@1.0.0, app@1.0.0, beta@1.0.0, deep@1.0.0, devtool@1.0.0, gamma@1.0.0, kappa@1.0.0, letter@1.0.0, local@1.0.0, mono@1.0.0, shared@1.0.0, spare@1.0.0, theta@1.0.0`; alpha self-edge points to the same alpha node, `shared` is hoisted and `unmet` has no installed node.
  Acceptance: installed-graph SPEC US1 scenarios 1–2 only. The complete `/scan` graph contract is not established by this test: normalized fields, peers, ranges and completion order remain covered by T033–T040. See BUILD.md residual risks.

- [x] T019 [US3] Implement `func Declaration(m npmgraph.RootManifest) any` in `target/internal/records/license.go`.
  Depends: T014
  Test: `target/internal/records/license_test.go`: `license:"MIT OR ISC", licenses:["BSD-3-Clause"]` → `"MIT OR ISC"`; `license:{name:"BSD-3-Clause"}` → `"BSD-3-Clause"`; beta fixture licenses → `["BSD-3-Clause","Public Domain","MIT"]`.
  Acceptance: package-records SPEC US1 scenario 2 and realistic extraction table.

- [x] T020 [US3] Implement `func CandidateNames(names []string) []string` in `target/internal/license/candidates.go`.
  Depends: T001
  Test: `target/internal/license/candidates_test.go`: `["COPYING","LICENSE"]` → `["LICENSE","COPYING"]`; `["README.md","package.json"]` → `["README.md"]`.
  Acceptance: license-classification SPEC candidate selection; ARCHITECTURE F-004 binding.

- [x] T021 [US3] Implement `func ClassifyEvidence(text string) string` in `target/internal/license/classifier.go`, using the ordered classifier table in the license-classification SPEC.
  Depends: T020
  Test: `target/internal/license/classifier_test.go`: `Apache License\n\nAutomatic detection.\n` → `Apache*`; `Permission is hereby granted, free of charge, to any\n` → `MIT*`; `The ISC License\n` → `ISC*`.
  Acceptance: license-classification SPEC and package-records realistic kappa, local, theta. Use the specified classifier table rather than fixture-specific checks.

- [x] T022 [US3] Implement `func Evidence(dir string) EvidenceResult` in `target/internal/records/evidence.go`.
  Depends: T020, T021
  Test: `target/internal/records/evidence_test.go`: theta directory with `LICENSE` as a directory and `COPYING` containing `The ISC License\n` → license `ISC*`, no licenseFile; local with regular `LICENSE` containing `Permission is hereby granted, free of charge, to any\n` → license `MIT*`, licenseFile `<dir>/LICENSE`.
  Acceptance: package-records SPEC US2 scenario 3 and realistic local record.

- [x] T023 [US3] Implement `func ProjectNode(n *npmgraph.Node) Record` in `target/internal/records/project.go`.
  Depends: T018, T019, T022
  Test: `target/internal/records/project_test.go`: app node from realistic `/scan` → ID `app@1.0.0`, license `MIT`, path `/scan`; theta → ID `theta@1.0.0`, license `ISC*`, no licenseFile; gamma → private field `true`.
  Acceptance: package-records SPEC realistic extraction and field order; use node values, not path or package-name special cases.

- [x] T024 [US3] Implement `func ExtractGraph(root *npmgraph.Node) []Record` in `target/internal/records/extract.go`.
  Depends: T023
  Test: `target/internal/records/extract_test.go`: realistic `/scan` graph → exactly the 13 IDs of T018, each once despite alpha's cycle and shared node; app license `MIT`, theta license `ISC*`.
  Acceptance: package-records SPEC FR-001 and installed-graph SPEC US1; preserve graph identity.

- [x] T025 [US3] Implement `func NormalizeRecord(r records.Record) records.Record` in `target/internal/selection/normalize.go`.
  Depends: T023
  Test: `target/internal/selection/normalize_test.go`: gamma with `private:true, licenses:"Apache-2.0"` → `private:true, licenses:"UNLICENSED"`; mono with null license → `"UNKNOWN"`; app with `"MIT"` → `"MIT"`.
  Acceptance: record-selection SPEC realistic post-selection map.

- [x] T026 [US3] Implement `func SelectRecords(rs []records.Record) []records.Record` in `target/internal/selection/select.go`.
  Depends: T024, T025
  Test: `target/internal/selection/select_test.go`: records `[theta@1.0.0, app@1.0.0]` → `[app@1.0.0, theta@1.0.0]` with their normalized fields; empty input → `[]`.
  Acceptance: record-selection SPEC sorting and normalization; replace the single-record `SelectRoot` continuation.

- [x] T027 [US3] Implement `func RenderRecords(rs []records.Record) (string, error)` in `target/internal/report/tree.go` using the existing `Tree` port of treeify 1.1.0.
  Depends: T010, T026
  Test: `target/internal/report/tree_test.go`: two records `a` with `licenses:MIT` and `b` with `licenses:ISC` → `├─ a\n│  └─ licenses: MIT\n└─ b\n   └─ licenses: ISC\n`.
  Acceptance: report-rendering SPEC FR-003; propagate tree errors instead of discarding them.

- [x] T028 [US3] Implement `func parseStart(args []string, cwd string) string` in `target/cmd/license-checker/normal.go`.
  Depends: T003
  Test: `target/cmd/license-checker/normal_test.go`: `([], "/scan")` → `"/scan"`; `(["--start","/other"],"/scan")` → `"/other"`.
  Acceptance: installed-graph SPEC realistic invocation; F-002 owns replacement with complete parser.

- [x] T029 [US3] Extend `func runNormal(cwd string, stdout, stderr io.Writer) int` in `target/cmd/license-checker/normal.go` to use `ResolveGraph`, `ExtractGraph`, `SelectRecords`, `RenderRecords` and `DeliverRoot` in that order.
  Depends: T018, T024, T026, T027, T011, T028
  Test: `target/cmd/license-checker/normal_test.go`: real temporary fixture root `fixture@1.0.0` and installed child `child@1.0.0` with licenses MIT and ISC → status 0, stderr `""`, stdout `├─ child@1.0.0\n│  ├─ licenses: ISC\n│  └─ path: <cwd>/node_modules/child\n└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: <cwd>\n\n` with actual cwd substituted.
  Acceptance: SPEC FR-004 and installed-graph SPEC US1; no root-only success substitute.

- [x] T030 [US3] Extend `func run(args []string, stdout, stderr io.Writer) int` in `target/cmd/license-checker/main.go` to pass `parseStart(args, cwd)` to the graph-backed `runNormal` after the early guards.
  Depends: T013, T028, T029
  Test: `target/cmd/license-checker/main_test.go`: `["--version","--start","/missing"]` → stdout `""`, stderr `25.0.1\n`, status 1; `["--start",<real fixture directory>]` → status 0 and the actual graph-derived report for that directory.
  Acceptance: SPEC FR-002–004; help and version still precede all scans.

## Phase 7 — Validation

Function-level validation is included above; the last task performs process-level validation.

## Phase 8 — Final executable wiring and validation

- [x] T031 Wire `func main()` in `target/cmd/license-checker/main.go` to the extended `run` and process streams.
  Depends: T030
  Test: `func TestMainWiring(t *testing.T)` in `target/cmd/license-checker/main_test.go`: built executable with `--version` → stdout `""`, stderr `25.0.1\n`, exit 1; with no arguments in the T012 fixture → exit 0.
  Acceptance: PLAN WP4; ARCHITECTURE composition root; `main` alone calls `os.Exit`.

- [x] T032 Extend `func TestExecutableInvocation(t *testing.T)` in `target/cmd/license-checker/main_test.go`, retaining the existing early-exit and no-argument tests and running a realistic scan.
  Depends: T031
  Test: Build `go build -o <temp>/license-checker ./cmd/license-checker`. Construct all real files and directories in ANALYSIS § Realistic fixture; `--start <temp-scan> --help` → stdout `""`, complete SPEC help bytes on stderr, exit 0; `--start <temp-scan> --version` → stdout `""`, stderr `25.0.1\n`, exit 1; aliases and help precedence have the same respective tuples. Separately set cwd to a temporary directory with `package.json` exactly `{"name":"fixture","version":"1.0.0","license":"MIT","dependencies":{}}` and an empty `node_modules`; no args → stdout `└─ fixture@1.0.0\n   ├─ licenses: MIT\n   └─ path: <cwd>\n\n` with actual cwd substituted, stderr `""`, exit 0. `go test ./...` from `target/` → exit 0.
  Test: Additionally construct the complete ANALYSIS realistic fixture as real files and run with cwd `<temp-scan>` and no arguments → exit 0, stderr `""`; stdout contains each of the 13 T018 IDs exactly once in T026 sorted order, including alpha, app, beta, deep, devtool, gamma, kappa, letter, local, mono, shared, spare and theta, and contains `licenses: UNLICENSED` for gamma and `licenses: ISC*` for theta. Compare complete stdout against independently reconstructed default tree only if its full contract is available; these assertions do not claim byte-exact default tree parity.
  Acceptance: SPEC US1–US3, SC-001; TC-001's status predicate is tested on PLAN WP4's reproducible target-only fixture, not represented as the historical installed graph. No source CLI runs or generated source goldens.

## Phase 9 — Story: Complete realistic scan continuation (Priority: P3)

T018 remains checked for its narrower tested ID and reference behavior; it is not evidence for the complete graph contract. T001–T042 are checked in the current checklist.

- [x] T033 [US3] Implement `func NormalizePerson(value any) Person` in `target/internal/npmgraph/person.go`.
  Depends: T014
  Test: `target/internal/npmgraph/person_test.go`: `A. Dev <a@example.org> (https://author.example)` → `{name:"A. Dev",email:"a@example.org",url:"https://author.example"}`; empty string → empty person.
  Acceptance: installed-graph SPEC realistic `@alpha` normalized author; port the reached person-normalization behavior from indexed `normalize-package-data` 2.5.0.

- [x] T034 [US3] Implement `func NormalizeRepository(value any) string` in `target/internal/npmgraph/repository.go`.
  Depends: T014
  Test: `target/internal/npmgraph/repository_test.go`: `{type:"git",url:"https://code.example/alpha.git"}` → `https://code.example/alpha`; `git+https://github.com/isaacs/abbrev-js.git` → `https://github.com/isaacs/abbrev-js`.
  Acceptance: package-records SPEC realistic alpha and Source Test Cases abbrev example; use indexed `normalize-package-data` 2.5.0 and `hosted-git-info` 2.8.9 reached behavior.

- [x] T035 [US3] Implement `func NoticeFile(dir string) string` in `target/internal/records/notice.go`.
  Depends: T022
  Test: `target/internal/records/notice_test.go`: real `/scan/node_modules/alpha/NOTICE.txt` containing `Alpha notices\n` → `/scan/node_modules/alpha/NOTICE.txt`; directory with no notice → `""`.
  Acceptance: package-records SPEC realistic alpha `noticeFile` and final-regular-notice rule.

- [x] T036 [US3] Extend `func ProjectNode(n *npmgraph.Node) Record` in `target/internal/records/project.go` to project normalized repository, author publisher/email/url and notice in the specified field order.
  Depends: T023, T033, T034, T035
  Test: `target/internal/records/project_test.go`: realistic alpha → ordered fields `licenses:"MIT OR ISC", repository:"https://code.example/alpha", url:"https://author.example", publisher:"A. Dev", email:"a@example.org", path:"/scan/node_modules/alpha", licenseFile:"/scan/node_modules/alpha/LICENSE", noticeFile:"/scan/node_modules/alpha/NOTICE.txt"`; realistic beta → `licenses:["BSD-3-Clause","Public Domain","MIT"], url:"https://beta.example", path:"/scan/node_modules/beta"`.
  Acceptance: package-records SPEC own-key insertion schedule, realistic fixture and default format; derive fields from input, not package IDs.

- [x] T037 [US3] Implement `func ApplyPeerRequirements(node *Node)` in `target/internal/npmgraph/peers.go`.
  Depends: T018
  Test: `target/internal/npmgraph/peers_test.go`: `/graph` client with peer `absent:"^1.0.0"` and no ancestor providing it → local dependencies and `_dependencies` each contain `absent:"^1.0.0"`; a peer satisfied by an ancestor does not create a local edge.
  Acceptance: installed-graph SPEC algorithm step 7 and `/graph` node C; port reached `read-installed` 4.0.3 peer logic.

- [x] T038 [US3] Implement `func RangeSatisfied(version, requirement string) bool` in `target/internal/npmgraph/semver.go`, porting reached loose `semver` 5.7.3 range behavior.
  Depends: T018
  Test: `target/internal/npmgraph/semver_test.go`: `("2.0.0","^1.0.0")` → `false`; `("1.0.0","^1.0.0")` → `true`.
  Acceptance: installed-graph SPEC `/graph` node V and ARCHITECTURE semver 5.7.3 decision.

- [x] T039 [US3] Implement `func CollectCompletions(launched []string, completed <-chan Completion) []Completion` in `target/internal/npmgraph/scheduler.go`, preserving completion arrival order instead of launch order.
  Depends: T018
  Test: `target/internal/npmgraph/scheduler_test.go`: launch `[devtool,shared,spare]`, post completions `[spare,devtool,shared]` → `[spare,devtool,shared]`.
  Acceptance: installed-graph SPEC FR-010 and ARCHITECTURE §2 FIFO/worker coordination; port reached `read-installed` 4.0.3 / `slide` callback ordering.

- [x] T040 [US3] Extend `func ResolveGraph(root string) (*Node, error)` in `target/internal/npmgraph/graph.go` to incorporate normalized manifest state, peer/range results and the completion coordinator.
  Depends: T018, T033, T034, T037, T038, T039
  Test: `target/internal/npmgraph/graph_test.go`: full `/scan` fixture → exact own fields and object references in installed-graph SPEC `@app` and `@alpha` tables, including alpha normalized author, app `_dependencies.devtool:"1.0.0"`, `unmet:"1.0.0"`, and completion-qualified order; `/graph` fixture → `client.dependencies.absent:"^1.0.0"` and `wrong.invalid:true`.
  Acceptance: installed-graph SPEC FR-010 and `/graph` contract; do not mark complete based on ID set alone.

## Phase 10 — Final executable wiring and byte-exact validation

- [x] T041 Wire `func main()` in `target/cmd/license-checker/main.go` through the existing `run` to the extended graph and record path.
  Depends: T030, T036, T040
  Test: `target/cmd/license-checker/main_test.go`: built executable `--version` → stdout `""`, stderr `25.0.1\n`, exit 1; real root plus child fixture from T029 → its complete tree stdout, empty stderr, exit 0.
  Acceptance: SPEC FR-002–004 and ARCHITECTURE composition root; `main` alone calls `os.Exit`.

- [x] T042 Extend `func TestExecutableInvocation(t *testing.T)` in `target/cmd/license-checker/main_test.go` to compare complete realistic normal stdout, stderr and status.
  Depends: T041
  Test: Build the target executable, construct all ANALYSIS § Realistic fixture files in `<scan>`, set cwd to `<scan>` and invoke with no arguments, color and debug disabled. Expected stdout is exactly the **Default realistic tree** below after replacing every `<scan>` with the actual absolute temp path; stderr `""`; exit 0. Preserve existing exact help/version checks. Run `go test ./...` from `target/` → exit 0.
  Acceptance: SPEC US3 and FR-004; package-records SPEC projection contract; report-rendering SPEC tree rules and output-delivery stdout LF. The expected bytes are derived from frozen fixture and field rules, not source execution.

### Default realistic tree

The fenced text represents stdout; it ends with **two** LF bytes after the last line (the report's LF and console LF). No other bytes are present.

```text
├─ alpha@1.0.0
│  ├─ licenses: MIT OR ISC
│  ├─ repository: https://code.example/alpha
│  ├─ url: https://author.example
│  ├─ publisher: A. Dev
│  ├─ email: a@example.org
│  ├─ path: <scan>/node_modules/alpha
│  ├─ licenseFile: <scan>/node_modules/alpha/LICENSE
│  └─ noticeFile: <scan>/node_modules/alpha/NOTICE.txt
├─ app@1.0.0
│  ├─ licenses: MIT
│  └─ path: <scan>
├─ beta@1.0.0
│  ├─ licenses
│  │  ├─ 0: BSD-3-Clause
│  │  ├─ 1: Public Domain
│  │  └─ 2: MIT
│  ├─ url: https://beta.example
│  └─ path: <scan>/node_modules/beta
├─ deep@1.0.0
│  ├─ licenses: BSD-3-Clause
│  └─ path: <scan>/node_modules/alpha/node_modules/deep
├─ devtool@1.0.0
│  ├─ licenses: ISC
│  └─ path: <scan>/node_modules/devtool
├─ gamma@1.0.0
│  ├─ licenses: UNLICENSED
│  ├─ private: true
│  └─ path: <scan>/node_modules/gamma
├─ kappa@1.0.0
│  ├─ licenses: Apache*
│  ├─ path: <scan>/node_modules/kappa
│  └─ licenseFile: <scan>/node_modules/kappa/README.md
├─ letter@1.0.0
│  ├─ licenses: Custom: MY-LICENSE.md
│  └─ path: <scan>/node_modules/letter
├─ local@1.0.0
│  ├─ licenses: MIT*
│  ├─ path: <scan>/node_modules/local
│  └─ licenseFile: <scan>/node_modules/local/LICENSE
├─ mono@1.0.0
│  ├─ licenses: UNKNOWN
│  └─ path: <scan>/node_modules/mono
├─ shared@1.0.0
│  ├─ licenses: ISC
│  └─ path: <scan>/node_modules/shared
├─ spare@1.0.0
│  ├─ licenses: Public Domain
│  └─ path: <scan>/node_modules/spare
└─ theta@1.0.0
   ├─ licenses: ISC*
   └─ path: <scan>/node_modules/theta
```

## Implementation Strategy

- **Recommended start**: T033; retain existing tested work T001–T032, with T018's explicitly narrowed acceptance.
- **Risk areas**: preserve exact help whitespace and guard ordering; avoid hardcoding fixture identity or suppressing read errors; later stages must extend these genuine initial operations rather than duplicate them.
- **Handoff**: Builder records evidence in `BUILD.md`, checks off only verified tasks, and leaves broader F-002–F-010 contracts to their owners. Historical TC-001 installed-graph parity remains unverified; the target-only test asserts its exit predicate.

## Decomposition report

US1: 2 tasks; US2: 2; US3: 33; setup: 1; wiring and process validation: 4. T001–T042 are checked, with T018 limited to the ID/reference coverage actually evidenced in BUILD.md. Every task names an exact path, dependencies, tests and acceptance. No unresolved clarification is recorded.
