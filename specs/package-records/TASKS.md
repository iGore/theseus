# Implementation Tasks: Extract Package License Records (F-006)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. Existing implementations in `target/` are provisional: adapt and test them rather than recreating packages.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 37 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 20 |
| Validation | 15 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 8 |
| MVP scope (P1 stories) | 13 |

## Task Format Rules

Each task is test-first; implement or repair the named function with the named test. `undefined` means the existing JS undefined value; ordered fields and own properties are significant. Exact synthetic filesystem paths denote injected FS paths unless a real temporary fixture is specified. No historical replay or source execution.

## Clarifications and carryover

- **NEEDS CLARIFICATION**: F-005 frozen `bugs.web` producer contract conflicts with its existing fixture expectations. Do not select a new normalization rule; validate stated F-006 fields independently. Affects realistic integration task T031.
- **NEEDS CLARIFICATION**: F-005 malformed root does not specify complete output; only its synthetic-root branch, children, and absence of app@1.0.0 can be asserted. Affects T031.
- Historical installation unavailable; synthetic TC predicates are not historical replay. F-006 story 1 scenario 1 labels its table post-selection, but PLAN and architecture explicitly use it pre-F-007.
- Existing provisional report and selection code is not evidence that downstream stages are complete. Preserve real wiring, do not introduce fake output or new probe flags. Native diagnostic text is profile-dependent.

## Phase 1 — Setup

No tasks assigned to this phase.

## Phase 2 — Foundation

No tasks assigned to this phase.

## Phase 3 — Story: Construct package records (Priority: P1)

- [x] T001 [US1] Adapt `NewTable() *Table` in `target/internal/records/root.go` to preserve ordered ID slots and existing `Record`/`Field` interoperability
  Depends: none
  Test: target/internal/records/root_test.go: new table → zero entries; insert p@1 then q@1 and overwrite p@1 → keys [p@1,q@1]
  Acceptance: PLAN WP1; SPEC FR-001

- [x] T002 [US1] Implement `RecordID(name, version jsvalue.Value) string` in `target/internal/records/root.go`
  Depends: none
  Test: target/internal/records/root_test.go: ("p","1") → "p@1"; (undefined,undefined) → "undefined@undefined"
  Acceptance: PLAN WP1; SPEC FR-001

- [x] T003 [US1] Implement `IncludeField(format jsvalue.Value, key string) (bool,error)` in `target/internal/records/project.go`
  Depends: none
  Test: target/internal/records/project_test.go: (undefined,"path") → true; ({path:false},"path") → false; (null,"repository") → TypeError
  Acceptance: PLAN WP1; SPEC FR-002/008

- [x] T004 [US1] Implement `NewRecord(id string, private jsvalue.Value) Record` in `target/internal/records/root.go`
  Depends: T002
  Test: target/internal/records/root_test.go: ("p@1",true) → [licenses:"UNKNOWN",private:true]; ("p@1",false) → [licenses:"UNKNOWN"]
  Acceptance: PLAN WP1; SPEC FR-001

- [x] T005 [US1] Adapt `NormalizeRepository(url string) string` in `target/internal/records/project.go`
  Depends: none
  Test: target/internal/records/project_test.go: "git+ssh://git@github.com/a/b.git" → "https://github.com/a/b"; "https://example.test/a.git" → "https://example.test/a"
  Acceptance: PLAN WP2; SPEC FR-002

- [x] T006 [US1] Adapt `RelativeEvidence(path, base string) string` in `target/internal/records/evidence.go`
  Depends: none
  Test: target/internal/records/evidence_test.go: ("/scan/node_modules/a/LICENSE","/scan") → "node_modules/a/LICENSE"; ("/p/LICENSE","") → "/p/LICENSE"
  Acceptance: PLAN WP4; SPEC TC-009/010

- [x] T007 [US1] Verify and correct `FormatLicenseText(content string, csv bool) string` in `target/internal/records/evidence.go`
  Depends: none
  Test: target/internal/records/evidence_test.go: (" A\r\n\"B\"\rC ",false) → "A\r\n\"B\"\rC"; same with true → "A 'B' C"
  Acceptance: PLAN WP4; SPEC FR-004

- [x] T008 [US1] Verify and correct `FormatCopyright(content string) string` in `target/internal/records/evidence.go`
  Depends: none
  Test: target/internal/records/evidence_test.go: "Copyright A\n\nCopyright B\n\nCopyright B" → "Copyright A*"; "Copyright notice X" → ""; "Xopyright A" → "Xopyright A"
  Acceptance: PLAN WP4; SPEC TC-011

- [x] T009 [US1] Implement `IsNoticeName(name string) bool` in `target/internal/records/notice.go`
  Depends: none
  Test: target/internal/records/notice_test.go: "NOTICE.txt" → true; "NOTICE.txt.txt" → false; "license" → false
  Acceptance: PLAN WP4; SPEC FR-004

- [x] T010 [US1] Implement `MapLicenseArray(values []jsvalue.Value) ([]jsvalue.Value,error)` in `target/internal/records/license.go`
  Depends: none
  Test: target/internal/records/license_test.go: ["MIT",{name:"Public Domain"}] → ["MIT","Public Domain"]; [null] → TypeError reading type
  Acceptance: PLAN WP5; SPEC FR-003/008

- [x] T011 [US1] Implement `EligibleForFileGuess(value jsvalue.Value) bool` in `target/internal/records/license.go`
  Depends: none
  Test: target/internal/records/license_test.go: "Custom: x" → true; "MIT" → false; ["UNKNOWN","MIT"] → true; ["Custom: x","MIT"] → false
  Acceptance: PLAN WP6; SPEC FR-004

- [x] T012 [US1] Implement `ReadFallbackReadme(node *npmgraph.Node, fs EvidenceFS) error` (define its consumer-owned `EvidenceFS` port alongside it) in `target/internal/records/license.go`
  Depends: none
  Test: target/internal/records/license_test.go: no path + "ERROR: No README data found!" → unchanged, zero reads; /p marker + README.md "ISC" → readme "ISC"; /p readme 42 → TypeError
  Acceptance: PLAN WP5; SPEC FR-003/008

- [x] T013 [US1] Implement `ApplyDeclaration(record *Record, node *npmgraph.Node, classifier Classifier, fs EvidenceFS) error` in `target/internal/records/license.go`
  Depends: T010, T012
  Test: target/internal/records/license_test.go: license "MIT OR ISC" plus licenses ["BSD-3-Clause"] → "MIT OR ISC"; only [{type:"ISC"}] → "ISC"; {type:42} → TypeError
  Acceptance: PLAN WP5; SPEC TC-001/003–005; FR-003/008

## Phase 4 — Story: Project and enrich fields (Priority: P2)

- [x] T014 [US2] Implement `ProjectMetadata(record *Record, node *npmgraph.Node, format jsvalue.Value) error` in `target/internal/records/project.go`
  Depends: T003, T005
  Test: target/internal/records/project_test.go: url.web="https://web", author.url="https://author" → url "https://author"; url={} → own url undefined; author="Alice" → no publisher
  Acceptance: PLAN WP2; SPEC TC-002/006, US2.1

- [x] T015 [US2] Implement `ProjectCustom(record *Record, node *npmgraph.Node, format jsvalue.Value, unknown bool) error` in `target/internal/records/project.go`
  Depends: T003
  Test: target/internal/records/project_test.go: path "/p", unknown true, format {dependencyPath:"override"} → dependencyPath "override"; false → "/p"; audit 9 + default "unset" → audit absent
  Acceptance: PLAN WP3; SPEC TC-006/007; US2.6

- [x] T016 [US2] Implement `ProjectPath(record *Record, node *npmgraph.Node, format jsvalue.Value) error` in `target/internal/records/project.go`
  Depends: T003
  Test: target/internal/records/project_test.go: path "not-present" with format undefined → path "not-present"; /p with {path:false} → path absent
  Acceptance: PLAN WP3; SPEC TC-008; US2.7

- [x] T017 [US2] Implement `ApplyLicenseCandidate(record *Record, node *npmgraph.Node, candidate string, index int, options Options, fs EvidenceFS) error` in `target/internal/records/evidence.go`
  Depends: T003, T006, T007, T008, T011
  Test: target/internal/records/evidence_test.go: index 0 LICENSE="Permission is hereby granted, free of charge, to any\n", initial "Custom: x" → licenses "MIT*", licenseFile "/p/LICENSE"; initial "MIT" → "MIT"; lstat symlink → no changes
  Acceptance: PLAN WP6; SPEC TC-003/009/010/011, US2.2–3

- [x] T018 [US2] Implement `ApplyLicenseFiles(record *Record, node *npmgraph.Node, names []string, options Options, fs EvidenceFS, candidates Candidates) error` in `target/internal/records/evidence.go`
  Depends: T017
  Test: target/internal/records/evidence_test.go: LICENSE directory then COPYING="The ISC License\n" → licenses "ISC*" and no licenseFile; lstat error EACCES → same categorized error
  Acceptance: PLAN WP6; SPEC US2.3, FR-004

- [x] T019 [US2] Implement `ApplyNotices(record *Record, node *npmgraph.Node, names []string, base string, fs EvidenceFS) error` in `target/internal/records/notice.go`
  Depends: T006, T009
  Test: target/internal/records/notice_test.go: regular [NOTICE,NOTICE.txt] with /p base /p → noticeFile "NOTICE.txt"; symlink NOTICE.txt → noticeFile "NOTICE"; lstat EACCES → error
  Acceptance: PLAN WP7; SPEC FR-004

- [x] T020 [US2] Implement `ExtractNode(record *Record, node *npmgraph.Node, options Options) error` in `target/internal/records/project.go`
  Depends: T013, T014, T015, T016, T018, T019
  Test: target/internal/records/project_test.go: /p marker README and physical MIT text → projected readme marker, licenses "MIT*", path "/p", licenseFile "/p/README.md"; format null → TypeError before report
  Acceptance: PLAN WP8; SPEC US2.4–5

## Phase 5 — Validation

- [x] T021 Implement `VisitNode(node *npmgraph.Node, table *Table, options Options) error` in `target/internal/records/extract.go` after node assembly exists
  Depends: T001, T002, T004; T020
  Test: target/internal/records/extract_test.go: root p@1 → child q@1 → root p@1 → keys [p@1,q@1]; missing identity parent → only valid child; production extraneous child → child subtree absent
  Acceptance: PLAN WP9; SPEC FR-001

- [x] T022 Implement `NewExtractor(fs EvidenceFS, classifier Classifier, candidates Candidates) *Extractor` in `target/internal/records/extract.go`
  Depends: none
  Test: target/internal/records/extract_test.go: injected fs/classifier/candidates → identical dependencies retained, no I/O calls
  Acceptance: PLAN WP9; SPEC FR-003/004

- [x] T023 Implement `(*Extractor).Extract(root *npmgraph.Node, table *Table, options Options) (*Table,error)` in `target/internal/records/extract.go`
  Depends: T021, T020, T022
  Test: target/internal/records/extract_test.go: preexisting p@1 and root p@1→q@1 → same table, q@1 absent; synthetic locale LICENSE → locale@0.1.0 licenses "MIT*"
  Acceptance: PLAN WP9; SPEC TC-001–011, SC-001

- [x] T024 Repair `Resolve` root-field handling in `target/internal/npmgraph/resolve.go` without replacing the existing resolver
  Depends: none
  Test: target/internal/npmgraph/resolve_test.go and target/internal/records/extract_test.go: real empty root with installed child manifest `{"name":"p","version":"1.0.0","license":"MIT"}` → child `p@1.0.0` retained and unnamed root dropped; real root `p@1.0.0` with self dependency at depth 0 → one `p@1.0.0` record; separately, handwritten direct-extraction graph `p@1→p@1` → one `p@1` record without invoking manifest version validation; manifest path `"not-present"` → unchanged.
  Acceptance: PLAN WP9/10; SPEC FR-001/005; F-005 carryover

- [x] T025 Verify `ReadRootManifest(dir string) (RootManifest,error)` in `target/internal/npmgraph/manifest.go` against its real file-reader boundary
  Depends: none
  Test: target/internal/npmgraph/manifest_test.go: directory with package.json `{"name":"p","version":"1","license":"MIT"}` → name `p`, version `1`, license `MIT`, nil error; existing directory without package.json → `os.IsNotExist(err)` true and empty manifest. Synthetic-root creation belongs to the resolver, not this reader.
  Acceptance: PLAN WP9/10; SPEC FR-005; F-005 carryover

- [x] T026 Test and, if necessary, repair `(*Resolver).Resolve(ctx context.Context, opts ResolveOptions) (Result,error)` in `target/internal/npmgraph/resolve.go` at the production synthetic-root boundary
  Depends: T023, T024, T025
  Test: target/internal/npmgraph/resolve_test.go and target/internal/records/extract_test.go: existing temporary root without package.json or index.js, with `node_modules/p/package.json` containing `{"name":"p","version":"1","license":"MIT"}` → unnamed synthetic root, child `p` absent and extraction has no `p@1` (invalid npm version); replacing version `1` with `1.0.0` → child `p` with ID `p@1.0.0` and extraction retains `p@1.0.0`; neither includes `undefined@undefined`; `ReadRootManifest` on the missing root manifest returns an `os.IsNotExist` error.
  Acceptance: PLAN WP9/10; SPEC synthetic abbrev fixture and FR-001/005

- [x] T027 Correct `setRecordField(record *Record, key string, value any)` in `target/internal/records/license.go` to enumerate integer-index keys before non-integer keys while preserving non-integer insertion slots and overwrite positions
  Depends: T001, T015
  Test: target/internal/records/project_test.go: start fields `[licenses:"UNKNOWN"]`, project custom defaults in insertion order `{"10":"ten","2":"two","audit":"unset"}` → exact own keys `["2","10","licenses","audit"]` and corresponding values `["two","ten","UNKNOWN","unset"]`; overwrite `"2"` with `"TWO"` → same key order and value `"TWO"`.
  Acceptance: PLAN WP1/WP3; SPEC Output Contract own-key enumeration and FR-002

- [x] T028 Verify and correct `ApplyLicenseCandidate(record *Record, node *npmgraph.Node, candidate string, index int, options Options, fs EvidenceFS) error` in `target/internal/records/evidence.go` for unreadable evidence
  Depends: T017
  Test: target/internal/records/evidence_test.go: node path `/p`, licenses `"UNKNOWN"`, first regular `LICENSE`, injected `ReadFile("/p/LICENSE")` returns `&os.PathError{Op:"open",Path:"/p/LICENSE",Err:syscall.EACCES}` → same error class, operation `open` and path `/p/LICENSE`, no classified license and no successful report.
  Acceptance: PLAN WP6; SPEC FR-004 and controlled native unchecked error boundary

- [x] T029 Implement `formatExtractionError(err error) string` in `target/cmd/license-checker/normal.go` for source-visible native evidence errors
  Depends: T028
  Test: target/cmd/license-checker/normal_test.go: extraction error wrapping `&os.PathError{Op:"open",Path:"/p/LICENSE",Err:syscall.EACCES}` → `"Error: EACCES: permission denied, open '/p/LICENSE'\n"` under the SPEC named Node 22-style English POSIX profile; also an extraction error `&os.PathError{Op:"scandir",Path:"/p/locked",Err:syscall.EACCES}` → `"Error: EACCES: permission denied, scandir '/p/locked'\n"` under that profile; preserve `ENOTDIR` scandir operation and path and existing TypeError message. On other profiles assert kind, operation and path without inventing exact OS wording.
  Acceptance: PLAN WP10; SPEC FR-004/008 and unchecked filesystem error boundary

- [x] T030 Verify and correct `(OSEvidenceFS).ReadDir(path string) ([]string,error)` in `target/internal/records/evidence.go` so evidence-directory read denial is reported as the source-visible `scandir` operation
  Depends: T028
  Test: target/internal/records/evidence_test.go: searchable parent with existing directory `/p/locked` mode `000`, run as unprivileged user without DAC/ACL override → `ReadDir("/p/locked")` returns no entries and an error with `errors.Is(err, syscall.EACCES) == true`, operation `scandir`, and path `/p/locked`; same directory mode `0700` containing regular `LICENSE` → `["LICENSE"]`, nil error. Restore permissions before cleanup; skip only the real mode-000 subtest if privileges bypass denial. Inject the equivalent `&os.PathError{Op:"scandir",Path:"/p/locked",Err:syscall.EACCES}` in the command diagnostic test independently of privileges.
  Acceptance: PLAN WP6/WP10; SPEC FR-004 native unchecked filesystem error boundary

- [x] T031 Repair `TestRealisticExtraction` in `target/internal/records/realistic_f006_test.go` using complete real `/scan` input files
  Depends: T023, T024, T025, T026, T027, T028
  Test: target/internal/records/realistic_f006_test.go: build the real SPEC fixture twice; drive the actual `npmgraph.Resolver` scheduler/filesystem completions so root undeclared children complete `devtool, shared, spare` and `spare, shared, devtool`, respectively, and alpha dependencies enumerate `alpha, deep, shared`; pass each unmodified returned root directly to `Extractor.Extract`. Each run → all 13 exact pre-F-007 records in SPEC table, gamma licenses "Apache-2.0", mono licenses null; exact outer IDs in both orders are the two sequences in SPEC Output Contract. Do not edit `DependencyOrder` or mutate the graph after resolution.
  Acceptance: PLAN WP9; SPEC SC-002/003

- [x] T032 Add `TestSyntheticPredicates` in `target/internal/records/realistic_f006_test.go` for the three synthetic fixtures
  Depends: T023, T026
  Test: target/internal/records/realistic_f006_test.go: locale with LICENSE → MIT*, without → Custom: https://license.example/terms; abbrev custom copyright → Copyright (c) Isaac Z. Schlueter and Contributors; abbrev + 70 fillers → 71 records
  Acceptance: PLAN WP9; SPEC TC-001–011

- [x] T033 Add `TestManifestPathRelativeEvidence` in `target/cmd/license-checker/realistic_test.go` for actual resolved graph evidence
  Depends: T023, T024, T025, T026
  Test: target/cmd/license-checker/realistic_test.go: root path "not-present" → record path "not-present"; missing override /scan and alpha LICENSE → record path /scan/node_modules/alpha, licenseFile node_modules/alpha/LICENSE
  Acceptance: PLAN WP10; SPEC US2.7, FR-005

- [x] T034 Verify `extractRecords(root *npmgraph.Node, options records.Options, stages licenseStages) (*records.Table,error)` in `target/cmd/license-checker/main.go` binds this invocation's actual classifier and candidate selector
  Depends: T023, T031, T032, T033, T027, T028
  Test: target/cmd/license-checker/normal_test.go: synthetic locale node with LICENSE `"Permission is hereby granted, free of charge, to any\n"` and selected format undefined → record `locale@0.1.0` licenses `"MIT*"`, absolute licenseFile; valid node and selected null → TypeError reading repository.
  Acceptance: PLAN WP10; ARCHITECTURE composition root step 5

- [x] T035 Verify `scanInstalled(ctx context.Context, options *jsvalue.Object, project records.ProjectOptions, stages licenseStages, logger npmgraph.Logger) ([]records.Record,error,error)` in `target/cmd/license-checker/normal.go` passes the resolved root and options to the real extraction stage
  Depends: T034, T026
  Test: target/cmd/license-checker/normal_test.go: resolved root `/scan`, alpha path `/scan/node_modules/alpha`, relativeLicensePath true → alpha path `/scan/node_modules/alpha` and licenseFile `node_modules/alpha/LICENSE`; selected format null → fatal extraction TypeError, not callback error.
  Acceptance: PLAN WP10; SPEC FR-005/008; ARCHITECTURE composition root step 5

## Phase 6 — Polish & Cross-Cutting

- [x] T036 Wire `runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/normal.go` to the actual `extractRecords` stage in `target/cmd/license-checker/main.go`, preserving native extraction error delivery
  Depends: T029, T035, T030
  Test: target/cmd/license-checker/normal_test.go: injected extraction EACCES for `/p/LICENSE` → stdout `""`, stderr `"Error: EACCES: permission denied, open '/p/LICENSE'\n"` under named profile, status 1; injected directory EACCES at `/p/locked` → stdout `""`, stderr `"Error: EACCES: permission denied, scandir '/p/locked'\n"` under named profile, status 1; valid graph and null selected format → stdout `""`, TypeError on stderr, status 1; no callback `Found error` line in either case.
  Acceptance: PLAN WP10; SPEC FR-004/008; ARCHITECTURE composition root step 5

- [x] T037 Add `TestExecutableF006Examples` in `target/cmd/license-checker/main_test.go` building the binary and running real temporary fixture files
  Depends: T036
  Test: target/cmd/license-checker/main_test.go: --help → stdout `""`, stderr exactly main.go helpText, exit 0; realistic `/scan` JSON plus each SPEC controlled error edit → stdout `""`, exit 1, stderr semantic TypeError or ENOTDIR as SPEC controlled error examples; compare exact lines only for named profile. In particular, for null format create the complete realistic fixture, change only `format.json` to `null\n`, retain `package.json` and all other fixture bytes unchanged, and run from the scan directory with `--start <scan> --json --no-color --customPath <scan>/format.json` → stdout `""`, TypeError reading `repository` on stderr, exit 1; under the SPEC modern V8 profile stderr exactly `"TypeError: Cannot read properties of null (reading 'repository')\n"`. Add real LICENSE mode 000 in a searchable temporary fixture under an unprivileged effective UID with no DAC/ACL override → stdout `""`, stderr reports `EACCES`, operation `open` and the actual LICENSE path, exit 1; under named Node 22-style English POSIX profile compare `"Error: EACCES: permission denied, open '<actual LICENSE path>'\n"` exactly. Also set the root manifest path to an existing mode-000 directory under a searchable parent, with ordinary non-marker readme and license `"MIT"` → stdout `""`, stderr identifies `EACCES`, operation `scandir` and that directory path, exit 1; under the named profile compare `"Error: EACCES: permission denied, scandir '<actual directory path>'\n"` exactly. If privileges prevent denial, skip only the affected OS-mode subtests; T028–T030 deterministic injected diagnostic checks remain mandatory.
  Acceptance: PLAN WP10; SPEC FR-004/008 controlled errors; F-001 help

## Implementation Strategy

- **Recommended start**: T001–T013; work on independent leaf functions in parallel only after respecting shared-file coordination.
- **Critical path**: see `Depends:` notes; finish node assembly and traversal before executable wiring.
- **Risk areas**: JS undefined and key order, mutable graph fields, real filesystem error boundaries, scheduling order, and F-005 carryovers.
- **Builder evidence reconciliation**: `BUILD.md` contains historical task IDs from earlier versions of this checklist as well as current IDs. The Builder owns that artifact: distinguish historical numbering from current numbering, reconcile its traceability to the current T024–T037 tasks using actual test evidence, and update the T037 result only after the corrected null-format test runs. Preserve historical observations without presenting the old T026 contradiction or old task ranges as current requirements.
- **Handoff checklist**: P1 and P2 tasks complete; validation passes; Builder starts BUILD.md evidence; resolve clarification items without editing frozen artifacts.

**Per-story task counts**: US1 13; US2 7. MVP: US1 tasks T001–T013 plus their dependency closure, including P2 node assembly T014–T020 and validation/wiring T021–T037; the P1 phase alone is not executable. Every checklist task includes ID, file path, Depends, Test and Acceptance.
