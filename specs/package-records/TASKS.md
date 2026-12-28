# Implementation Tasks: Resolve installed packages and assemble records

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full. F-004 stops at the typed record boundary; report generation belongs to F-007.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 73 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| US1 (P1) | 51 |
| US2 (P2) | 12 |
| Validation / executable | 10 |
| Polish / cross-cutting | 0 |
| Parallel opportunities | 4 |
| MVP scope (P1 story tasks) | 51 |

All tasks are test-first. Signatures below are implementation seams; use existing `jsvalue`, `localfs`, `cli`, `layout`, `evidence` and `spdx` APIs rather than recreating them. Port the complete reachable indexed behavior and data for each named reimplementation, not just its examples; versions not specified by architecture must be established from the indexed dependency before implementation. Paths in tests are fixture paths unless explicitly under `target/`.

**Carry-forward risks:** F-003 T041 NOTICE race was blocked by the host and its task ordering carried risk; F-002 ELOOP behavior remains a risk. Do not silently assume either is verified. Historical R bytes are unavailable; use SPEC's assertion-preserving synthetic replacements. Exact native EACCES enumerable Error shape is uncertain (SPEC FR-010); use the specified baseline for its test, without claiming native confirmation. Full `NODE_DEBUG=read-installed` interleaving is not specified; assert only specified bytes and event sites.

## Phase 1 — Setup

No setup assigned.

## Phase 2 — Foundation

No shared foundation assigned.

## Phase 3 — US1: Resolve installed package records (Priority: P1)

- [x] T001 [US1] Port semver 5.7.3 `ParseVersion(string, bool) (Version, error)` in `target/internal/npmsemver/version.go`.
  Depends: none
  Test: `target/internal/npmsemver/version_test.go`: loose `v1.0.0` → version 1.0.0; `not-a-version` → error.
  Acceptance: PLAN WP01; SPEC FR-008.
- [x] T002 [US1] Port semver 5.7.3 `Clean(string) (string, bool)` in `target/internal/npmsemver/version.go`.
  Depends: T001
  Test: `target/internal/npmsemver/version_test.go`: `v1.0.0` → `("1.0.0",true)`; `not-a-version` → `("",false)`.
  Acceptance: PLAN WP01; SPEC Algorithm Fidelity 6.
- [x] T003 [US1] Port semver 5.7.3 `Compare(Version, Version) int` in `target/internal/npmsemver/version.go`.
  Depends: T001
  Test: `target/internal/npmsemver/version_test.go`: 1.0.0 vs 1.0.0 → 0; 1.0.0 vs 2.0.0 → -1.
  Acceptance: PLAN WP01; SPEC FR-008.
- [x] T004 [US1] Port semver 5.7.3 `ParseRange(string) (Range, error)` with reachable comparator expansions in `target/internal/npmsemver/range.go`.
  Depends: T001
  Test: `target/internal/npmsemver/range_test.go`: `1.x` → `>=1.0.0 <2.0.0`; `latest` → error.
  Acceptance: PLAN WP02; SPEC FR-008.
- [x] T005 [US1] Port semver 5.7.3 `ValidRange(string) bool` in `target/internal/npmsemver/range.go`.
  Depends: T004
  Test: `target/internal/npmsemver/range_test.go`: `1.x` → true; `latest` → false.
  Acceptance: PLAN WP03; SPEC graph examples.
- [x] T006 [US1] Port semver 5.7.3 `Satisfies(Version, Range) bool` in `target/internal/npmsemver/range.go`.
  Depends: T003, T004
  Test: `target/internal/npmsemver/range_test.go`: 1.0.0 with `1.x` → true; 1.0.0 with `2.x` → false.
  Acceptance: PLAN WP03; SPEC FR-011.
- [x] T007 [US1] Port debug 3.2.7 `NamespaceEnabled(string, string) bool` in `target/internal/diag/namespace.go`.
  Depends: none
  Test: `target/internal/diag/namespace_test.go`: `license-checker:*,-license-checker:log` and `license-checker:log` → false; `license-checker:*` and same namespace → true.
  Acceptance: PLAN WP04; SPEC FR-012.
- [x] T008 [US1] Port ms `Elapsed(time.Duration) string` in `target/internal/diag/elapsed.go`.
  Depends: none
  Test: `target/internal/diag/elapsed_test.go`: 1ms → `1ms`; 1s → `1s`.
  Acceptance: PLAN WP04; SPEC resolver diagnostics.
- [x] T009 [US1] Implement `NewLoggers(Config) *Loggers` in `target/internal/diag/loggers.go`, porting debug 3.2.7 and debuglog 1.0.1 environment snapshots and supported native inspection.
  Depends: T007, T008; F-001 `console.Console`
  Test: `target/internal/diag/loggers_test.go`: absent DEBUG and NODE_DEBUG → disabled app and RDS; `DEBUG=license-checker:log,NODE_DEBUG=rds` → both enabled independently.
  Acceptance: PLAN WP05; SPEC FR-012.
- [x] T010 [US1] Implement `(*Loggers).Scanning(string)` in `target/internal/diag/loggers.go`.
  Depends: T009
  Test: `target/internal/diag/loggers_test.go`: DEBUG namespace enabled, hide date, colors no, `/audit/desk` → stdout `license-checker:log scanning /audit/desk\n`; disabled → `""`.
  Acceptance: PLAN WP05; SPEC paired example 1.
- [x] T011 [US1] Implement `(*Loggers).Mismatch(string, string, string, string, string)` in `target/internal/diag/loggers.go`.
  Depends: T009
  Test: `target/internal/diag/loggers_test.go`: a path `/audit/desk/node_modules/@team/a`, b, `2.x`, `/audit/desk/node_modules/b`, `1.0.0` → `license-checker:log unmet dependency /audit/desk/node_modules/@team/a requires b@'2.x' but will load\n/audit/desk/node_modules/b,\nwhich is version 1.0.0\n` with hide date and no color.
  Acceptance: PLAN WP05; SPEC paired example 1.
- [x] T012 [US1] Implement `(*Loggers).Resolver(format string, args ...any)` in `target/internal/diag/loggers.go`.
  Depends: T009
  Test: `target/internal/diag/loggers_test.go`: NODE_DEBUG=read-installed, PID 123, realpath event `/audit/desk` → `READ-INSTALLED 123: realpath("/audit/desk") = "/audit/desk"\n`; absent → empty stderr.
  Acceptance: PLAN WP05; SPEC paired example 3 and event sites.
- [x] T013 [US1] Implement `(*Loggers).RDS(format string, args ...any)` in `target/internal/diag/loggers.go`.
  Depends: T009
  Test: `target/internal/diag/loggers_test.go`: NODE_DEBUG=rds, PID 123, empty `/audit/desk/node_modules` → `RDS 123: dir="/audit/desk/node_modules", kids=[]\nRDS 123: scopes=[]\n`; disabled → empty stderr.
  Acceptance: PLAN WP05; SPEC paired example 2.
- [x] T014 [US1] Port json-parse-even-better-errors 2.3.1 `ParseDocument([]byte, string) (jsvalue.Value, error)` in `target/internal/npmmanifest/document.go`.
  Depends: F-002 `jsvalue.ParseJSON`
  Test: `target/internal/npmmanifest/document_test.go`: empty bytes at `/audit/desk/package.json` → code `EJSONPARSE`, file that path, message `Failed to parse json\nUnexpected end of JSON input while parsing empty string`; BOM plus `{}` → empty object.
  Acceptance: PLAN WP06; SPEC FR-011.
- [x] T015 [US1] Port read-package-json 2.1.2 `ParseEmbedded([]byte) (jsvalue.Value, error)` in `target/internal/npmmanifest/document.go`.
  Depends: T014
  Test: `target/internal/npmmanifest/document_test.go`: `/**package\n{"name":"x"}\n**/` → object name `x`; empty input → error.
  Acceptance: PLAN WP06; SPEC Algorithm Fidelity 5.
- [x] T016 [US1] Extend `target/internal/localfs/os.go` with `(*OS).Realpath(string) (string, error)` using the reached graceful-fs realpath contract.
  Depends: F-001 `localfs.OS`
  Test: `target/internal/localfs/os_test.go`: real directory `/audit/desk` → `/audit/desk`; nonexistent path → ENOENT.
  Acceptance: PLAN WP06; SPEC FR-008.
- [x] T017 [US1] Extend `target/internal/localfs/os.go` with `(*OS).Lstat(string) (os.FileInfo, error)` porting reached graceful-fs retry behavior.
  Depends: F-001 `localfs.OS`
  Test: `target/internal/localfs/os_test.go`: symlink to directory → symlink mode; nonexistent path → ENOENT.
  Acceptance: PLAN WP06; SPEC FR-008/011.
- [x] T018 [US1] Port glob/minimatch `MatchGlob(string, string) bool` in `target/internal/npmmanifest/glob.go`.
  Depends: none
  Test: `target/internal/npmmanifest/glob_test.go`: `README.md` against `README*` → true; `LICENSE` against `README*` → false.
  Acceptance: PLAN WP07; SPEC Algorithm Fidelity 5.
- [x] T019 [US1] Port read-package-json 2.1.2 `SelectREADME([]string) string` in `target/internal/npmmanifest/extras.go`.
  Depends: T018
  Test: `target/internal/npmmanifest/extras_test.go`: `[README,README.md]` → `README.md`; empty list → `""`.
  Acceptance: PLAN WP07; SPEC Algorithm Fidelity 5.
- [x] T020 [US1] Port read-package-json 2.1.2 `ReadExtras(string, *jsvalue.Object) error` in `target/internal/npmmanifest/extras.go`, including reached AUTHORS, scripts, gyp, directories, bin, bundle alias and gitHead paths.
  Depends: T019; F-001 localfs
  Test: `target/internal/npmmanifest/extras_test.go`: empty directory and empty manifest → no error and no README data; directory with `README.md` containing `Hello` → README `Hello`.
  Acceptance: PLAN WP07; SPEC FR-008.
- [x] T021 [US1] Port hosted-git-info 2.8.9 `ParseHosted(string) (Hosted, bool)` in `target/internal/npmmanifest/hosted.go`.
  Depends: none
  Test: `target/internal/npmmanifest/hosted_test.go`: `org/desk` → GitHub owner `org`, project `desk`; `https://example.org/repo.git` → not hosted.
  Acceptance: PLAN WP08; SPEC FR-004/008.
- [x] T022 [US1] Port hosted-git-info 2.8.9 `HostedURLs(Hosted) URLs` in `target/internal/npmmanifest/hosted.go`.
  Depends: T021
  Test: `target/internal/npmmanifest/hosted_test.go`: GitHub `org/desk` → repository `git+https://github.com/org/desk.git`.
  Acceptance: PLAN WP08; SPEC Algorithm Fidelity 6.
- [x] T023 [US1] Port resolve sync path and indexed core data as `ResolveLocal(string, string) (string, error)` in `target/internal/npmmanifest/resolve.go`.
  Depends: F-001 localfs
  Test: `target/internal/npmmanifest/resolve_test.go`: existing `node_modules/x/package.json` with `main:"index.js"` and existing index → its absolute index path; missing module → error.
  Acceptance: PLAN WP08; SPEC FR-008.
- [x] T024 [US1] Port spdx-correct 3.2.0 ordered `CorrectionTables() Tables` in `target/internal/spdx/correction_data.go`, including indexed transpositions and active-ID fallback data.
  Depends: F-003 pinned `spdx` IDs
  Test: `target/internal/spdx/correction_data_test.go`: active IDs → exactly 93 generated fallback pairs; deprecated APL → excluded.
  Acceptance: PLAN WP08a; SPEC FR-008.
- [x] T025 [US1] Port spdx-correct 3.2.0 `CorrectionTransforms(string) []string` in `target/internal/spdx/correction_data.go`.
  Depends: T024
  Test: `target/internal/spdx/correction_data_test.go`: `CorrectionTransforms("MIT")` → exactly 27 results in order: 13 copies of `MIT`, then `MIT-only`, `MITonly`, 8 copies of `MIT`, `CC-MIT`, `CC-MIT-4.0`, `MIT`, `CC-MIT-4.0`. `Apache-2.0` is a fallback, not an `Apache` standalone transform; cover each transform using the ordered bodies in `specs/ANALYSIS.md` Appendix: Correction data.
  Acceptance: PLAN WP08a; SPEC FR-008.
- [x] T026 [US1] Port spdx-correct 3.2.0 `Correct(string) (string, bool, error)` in `target/internal/spdx/correct.go`.
  Depends: T024, T025; F-003 `spdx.Parse`
  Test: `target/internal/spdx/correct_test.go`: `Apache` → `Apache-2.0`; `Public Domain` → no result; `GPL-2.0` → `GPL-2.0-only`; `UNLICENSED` → `Unlicense`.
  Acceptance: PLAN WP08b; architecture shared corrector.
- [x] T027 [US1] Port validate-npm-package-license `ValidateLicense(jsvalue.Value) Validation` in `target/internal/npmmanifest/license.go`.
  Depends: T026; F-003 `spdx.Parse`
  Test: `target/internal/npmmanifest/license_test.go`: `Apache` → invalid for new packages, suggestion `Apache-2.0`; `MIT` → valid for new packages.
  Acceptance: PLAN WP08c; SPEC FR-008.
- [x] T028 [US1] Port normalize-package-data 2.5.0 `FixNameVersion(*jsvalue.Object) error` in `target/internal/npmmanifest/scalars.go`.
  Depends: T002
  Test: `target/internal/npmmanifest/scalars_test.go`: name ` x ` and version `v1.0.0` → `x`, `1.0.0`; version `not-a-version` → `Invalid version: "not-a-version"`.
  Acceptance: PLAN WP09; SPEC FR-008/011.
- [x] T029 [US1] Port normalize-package-data 2.5.0 `FixDescription(*jsvalue.Object)` in `target/internal/npmmanifest/scalars.go`.
  Depends: T020
  Test: `target/internal/npmmanifest/scalars_test.go`: README `# Title\n\nHello world\n` and absent description → `Hello world`; description `B data` → unchanged.
  Acceptance: PLAN WP09; SPEC FR-008 and TC-003.
- [x] T030 [US1] Port normalize-package-data 2.5.0 `FixPeople(*jsvalue.Object)` in `target/internal/npmmanifest/scalars.go`.
  Depends: none
  Test: `target/internal/npmmanifest/scalars_test.go`: author `{name:"Ada",mail:"ada@example.org",web:"https://ada.example"}` → email `ada@example.org`, url `https://ada.example`.
  Acceptance: PLAN WP09; SPEC FR-004/008.
- [x] T031 [US1] Port normalize-package-data 2.5.0 `FixLicense(*jsvalue.Object)` in `target/internal/npmmanifest/scalars.go`.
  Depends: T027
  Test: `target/internal/npmmanifest/scalars_test.go`: license `Apache` → remains `Apache`, not rejected; license `MIT` → remains `MIT`.
  Acceptance: PLAN WP09; SPEC FR-008.
- [x] T032 [US1] Port normalize-package-data 2.5.0 `FixRepository(*jsvalue.Object)` in `target/internal/npmmanifest/structural.go`.
  Depends: T021, T022
  Test: `target/internal/npmmanifest/structural_test.go`: repository `org/desk` → repository URL `git+https://github.com/org/desk.git`; URL `https://example.org/repo.git` → unchanged.
  Acceptance: PLAN WP10; SPEC FR-004/008.
- [x] T033 [US1] Port normalize-package-data 2.5.0 `FixDependencies(*jsvalue.Object)` in `target/internal/npmmanifest/structural.go`.
  Depends: T004, T022
  Test: `target/internal/npmmanifest/structural_test.go`: dependency b `1.x` and optional b `2.x` → b `2.x`; dependency x numeric 7 → removed.
  Acceptance: PLAN WP10; SPEC Algorithm Fidelity 6.
- [x] T034 [US1] Port normalize-package-data 2.5.0 and npm-normalize-package-bin `FixPackageFields(*jsvalue.Object)` in `target/internal/npmmanifest/structural.go`.
  Depends: T020, T023
  Test: `target/internal/npmmanifest/structural_test.go`: absent readme → `ERROR: No README data found!`; package name `x`, bin string `cli.js` → bin `{x:"cli.js"}`.
  Acceptance: PLAN WP10; SPEC FR-008.
- [x] T035 [US1] Implement `Normalize(*jsvalue.Object) error` in `target/internal/npmmanifest/normalize.go`, porting normalize-package-data 2.5.0 fixer order and indexed typo data.
  Depends: T028, T029, T030, T031, T032, T033, T034
  Test: `target/internal/npmmanifest/normalize_test.go`: `{name:"desk",version:"v1.0.0",license:"Apache"}` → name `desk`, version `1.0.0`, raw license `Apache`, `_id:"desk@1.0.0"`.
  Acceptance: PLAN WP11; SPEC Algorithm Fidelity 6.
- [x] T036 [US1] Port read-package-json 2.1.2 `(*Reader).Read(string) (*jsvalue.Object, error)` in `target/internal/npmmanifest/reader.go`.
  Depends: T014, T015, T020, T035
  Test: `target/internal/npmmanifest/reader_test.go`: zero-byte `/audit/desk/package.json` without fallback → EJSONPARSE with SPEC message; `{"name":"x","version":"v1.0.0"}` → `_id:"x@1.0.0"`.
  Acceptance: PLAN WP11; SPEC FR-008/011.

### Resolver continuation

- [x] T037 [US1] Implement `CloneOptions(Options) Options` in `target/internal/installed/options.go`, porting read-installed 4.0.3 and util-extend's reached shallow copy.
  Depends: none
  Test: `target/internal/installed/options_test.go`: depth -1, dev true → cloned depth 0, dev true; unspecified depth → Infinity.
  Acceptance: PLAN WP12; SPEC Algorithm Fidelity 1.
- [x] T038 [US1] Define `Edge` in `target/internal/installed/node.go`.
  Depends: F-001 `jsvalue.Value`
  Test: `target/internal/installed/node_test.go`: edge range `1.x` → range remains `1.x`, node nil; node edge to itself preserves pointer identity.
  Acceptance: PLAN WP12; SPEC Algorithm Fidelity 4.
- [x] T039 [US1] Define `Node` with `NewNode() *Node` in `target/internal/installed/node.go`.
  Depends: T038
  Test: `target/internal/installed/node_test.go`: `NewNode()` → empty dependencies, empty peer dependencies and no parent.
  Acceptance: PLAN WP12; SPEC Algorithm Fidelity 4.
- [x] T040 [US1] Implement `NewCoordinator() *Coordinator` in `target/internal/installed/coordinator.go`.
  Depends: T039
  Test: `target/internal/installed/coordinator_test.go`: `NewCoordinator()` → nonnil coordinator with empty stored values.
  Acceptance: PLAN WP12; SPEC completion order.
- [x] T041 [US1] Implement `(*Coordinator).Complete(string)` in `target/internal/installed/coordinator.go`, porting slide 1.1.6 completion accumulation.
  Depends: T040
  Test: `target/internal/installed/coordinator_test.go`: complete p then q → stored values `[p,q]`; complete q then p → `[q,p]`.
  Acceptance: PLAN WP12; SPEC graph collision examples.
- [x] T042 [US1] Implement `(*Coordinator).Values() []string` in `target/internal/installed/coordinator.go`.
  Depends: T040, T041
  Test: `target/internal/installed/coordinator_test.go`: completed p then q → `[p,q]`; no completions → `[]`; modifying returned slice does not alter stored values.
  Acceptance: PLAN WP12; SPEC graph collision examples.
- [x] T043 [US1] Implement `CompleteOnce(func()) func()` in `target/internal/installed/coordinator.go`.
  Depends: none
  Test: `target/internal/installed/coordinator_test.go`: invoke returned callback twice → callback count 1.
  Acceptance: PLAN WP12; architecture once decision.
- [x] T044 [US1] Port readdir-scoped-modules 1.1.0 `ExpandScope(string, []string) []string` in `target/internal/installed/scoped.go`.
  Depends: none
  Test: `target/internal/installed/scoped_test.go`: scope `@team`, children `[z,.hidden,a]` → `[@team/.hidden,@team/a,@team/z]`; resolver later filters only resulting names beginning with `.`.
  Acceptance: PLAN WP13; SPEC Algorithm Fidelity 1 and `specs/ANALYSIS.md` Source-Dependency Contracts.
- [x] T045 [US1] Port readdir-scoped-modules 1.1.0 `ReadScoped(string) ([]string, error)` in `target/internal/installed/scoped.go`, including dezalgo/asap dispatch and RDS calls.
  Depends: T013, T040, T043, T044; F-001 localfs
  Test: `target/internal/installed/scoped_test.go`: empty `/audit/desk/node_modules`, NODE_DEBUG=rds, PID 123 → `[]` and `RDS 123: dir="/audit/desk/node_modules", kids=[]\nRDS 123: scopes=[]\n`; regular file `@bad` → ENOTDIR.
  Acceptance: PLAN WP13; SPEC FR-011/012.
- [x] T046 [US1] Port read-installed 4.0.3 `(*Resolver).LoadNode(string, *Node, int) (*Node, error)` in `target/internal/installed/load.go`, retaining realpath cache identity, symlink state and reader error swallowing.
  Depends: T005, T006, T012, T016, T017, T036, T037, T038, T040
  Test: `target/internal/installed/load_test.go`: two symlinks to `/audit/linked` → same node pointer, first completed alias supplies path; missing root manifest → synthetic node path `/audit/desk` with empty dependencies.
  Acceptance: PLAN WP14; SPEC FR-008/011.
- [x] T047 [US1] Port read-installed 4.0.3 `(*Resolver).LoadChildren(*Node) error` in `target/internal/installed/load.go`.
  Depends: T045, T046
  Test: `target/internal/installed/load_test.go`: depth 0 with root and direct b and nested j → root and b present, j absent; `@bad` regular file → installed list empty, no propagated resolver error.
  Acceptance: PLAN WP14; SPEC FR-008/011.
- [x] T048 [US1] Port read-installed 4.0.3 `(*Resolver).ResolveDependency(*Node, string) Edge` in `target/internal/installed/reconcile.go`.
  Depends: T006, T011, T047
  Test: `target/internal/installed/reconcile_test.go`: b declares itself `1.x` → edge points to b; a requires hoisted b `2.x`, b version `1.0.0` → b edge, b invalid true, specified mismatch log.
  Acceptance: PLAN WP15; SPEC graph examples.
- [x] T049 [US1] Port read-installed 4.0.3 `(*Resolver).ResolvePeers(*Node)` in `target/internal/installed/reconcile.go`.
  Depends: T006, T047
  Test: `target/internal/installed/reconcile_test.go`: a peers b `2.x` and z `1.x`, parent b `1.0.0`, z absent → b peerInvalid true, z remains range `1.x`, no mismatch log.
  Acceptance: PLAN WP15; SPEC peer graph example.
- [x] T050 [US1] Port read-installed 4.0.3 `(*Resolver).MarkRequired(*Node, bool)` in `target/internal/installed/reachability.go`.
  Depends: T048, T049
  Test: `target/internal/installed/reachability_test.go`: root self-cycle → terminates and root extraneous false; ordinary a dev-dep extra → extra remains extraneous true.
  Acceptance: PLAN WP16; SPEC FR-008.
- [x] T051 [US1] Port read-installed 4.0.3 `(*Resolver).Resolve(string, Options) (*Node, error)` in `target/internal/installed/resolver.go`, joining or cancelling all filesystem jobs before return.
  Depends: T037, T047, T048, T049, T050
  Test: `target/internal/installed/resolver_test.go`: absent `/audit/not-present` → synthetic root, empty dependencies, nil error; root b `1.x` with installed b `1.0.0` → b node edge and nil error.
  Acceptance: PLAN WP16; SPEC FR-001/008/011.

## Phase 4 — US2: Project metadata and custom fields (Priority: P2)

- [x] T052 [US2] Implement `Include(jsvalue.Value, string) (bool, error)` in `target/internal/records/include.go`.
  Depends: F-001 `jsvalue`
  Test: `target/internal/records/include_test.go`: undefined schema and `path` → true; `{path:false}` → false; null and `repository` → `TypeError: Cannot read properties of null (reading 'repository')`.
  Acceptance: PLAN WP17; SPEC FR-003.
- [x] T053 [US2] Implement `NormalizeRepository(string) string` in `target/internal/records/metadata.go`.
  Depends: none
  Test: `target/internal/records/metadata_test.go`: `git+ssh://git@github.com/org/desk.git` → `https://github.com/org/desk`; `https://example.org/repo.git` → `https://example.org/repo`.
  Acceptance: PLAN WP17; SPEC FR-004.
- [x] T054 [US2] Implement `ProjectMetadata(*jsvalue.Object, *jsvalue.Object, jsvalue.Value) error` in `target/internal/records/metadata.go`.
  Depends: T052, T053
  Test: `target/internal/records/metadata_test.go`: desk repository URL `git+https://github.com/org/desk.git`, url.web `https://desk.example`, author Ada/email/URL → ordered repository `https://github.com/org/desk`, url `https://ada.example`, publisher `Ada`, email `ada@example.org`.
  Acceptance: PLAN WP17; SPEC US2 scenario 1.
- [x] T055 [US2] Implement `ProjectCustom(*jsvalue.Object, *jsvalue.Object, jsvalue.Value, bool) error` in `target/internal/records/custom.go`.
  Depends: T052
  Test: `target/internal/records/custom_test.go`: unknown true, path `/audit/desk`, schema `{dependencyPath:"schema path",path:"fallback"}` → dependencyPath `schema path`, path `/audit/desk`; schema `{path:false}` → no path.
  Acceptance: PLAN WP18; SPEC FR-005 and US2 scenarios 2–3.
- [x] T056 [US2] Implement `ProjectEvidence(Collector, *jsvalue.Object, *jsvalue.Object, Options) error` in `target/internal/records/evidence.go`.
  Depends: T052, T055; F-003 `evidence.Collector.Collect`
  Test: `target/internal/records/evidence_test.go`: f with license MIT and private true → licenses `MIT`, private true; i evidence null → licenses null; notice field retained despite include false.
  Acceptance: PLAN WP18; SPEC FR-006 and TC-005–007, TC-013–015.
- [x] T057 [US2] Implement `NewSet() *Set` in `target/internal/records/set.go` with ordered JS property storage.
  Depends: F-001 `jsvalue.Object`
  Test: `target/internal/records/set_test.go`: `NewSet()` → nonnil set with empty ordered backing object.
  Acceptance: PLAN WP19; SPEC output contract.
- [x] T058 [US2] Implement `(*Set).Set(string, *jsvalue.Object)` in `target/internal/records/set.go` for insertion and replacement.
  Depends: T057
  Test: `target/internal/records/set_test.go`: insert `x@1` MIT, `y@1` ISC, then replace `x@1` with Apache → underlying ordered object stores x value Apache and backing keys `[x@1,y@1]`, without calling Set.Keys or Set.Get.
  Acceptance: PLAN WP19; SPEC output contract.
- [x] T059 [US2] Implement `(*Set).Keys() []string` in `target/internal/records/set.go`.
  Depends: T057, T058
  Test: `target/internal/records/set_test.go`: insert `x@1`, `y@1`, replace `x@1` → `[x@1,y@1]`.
  Acceptance: PLAN WP19; SPEC output contract.
- [x] T060 [US2] Implement `(*Set).Get(string) (*jsvalue.Object, bool)` in `target/internal/records/set.go`.
  Depends: T057, T058
  Test: `target/internal/records/set_test.go`: missing `x@1` → `(nil,false)`; insert x MIT then get x → MIT object, true.
  Acceptance: PLAN WP19; SPEC output contract.
- [x] T061 [US2] Implement `(*Set).Delete(string)` in `target/internal/records/set.go`.
  Depends: T057, T058, T059
  Test: `target/internal/records/set_test.go`: insert x then y, delete x, reinsert x → keys `[y,x]`.
  Acceptance: PLAN WP19; SPEC output contract.

### Projection completion

- [x] T062 [US2] Implement `(*Assembler).Flatten(*installed.Node, *Set, Options) error` in `target/internal/records/flatten.go`.
  Depends: T054, T055, T056, T057, T051
  Test: `target/internal/records/flatten_test.go`: duplicate `b@1.0.0` first MIT, second ISC → single MIT record and second descendants omitted; nameless parent with child `x@1.0.0` → only child; null schema → `TypeError: Cannot read properties of null (reading 'repository')`.
  Acceptance: PLAN WP19; SPEC FR-002/003/009.
- [x] T063 [US2] Implement `(*Assembler).Assemble(*installed.Node, Options) (*Set, error)` in `target/internal/records/assemble.go`.
  Depends: T057, T062
  Test: `target/internal/records/assemble_test.go`: zero-installed-child realistic fixture → exact one-record desk map in SPEC line 145; undefined graph without relative paths → `TypeError: Cannot read properties of undefined (reading 'name')`.
  Acceptance: PLAN WP19; SPEC FR-006/009.

## Phase 5 — Executable wiring and process validation

- [x] T064 Clean up `(*Assembler).Assemble(*installed.Node, Options) (*Set, error)` in `target/internal/records/assemble.go` so the production record path uses the existing evidence collector directly and has no orphan evidencescan dependency.
  Depends: T051, T063
  Test: `target/internal/records/assemble_test.go`: zero-child fixture with real evidence collector → desk record exactly as SPEC line 145; missing evidence remains `UNKNOWN`, not an invented scan result.
  Acceptance: PLAN WP20; architecture F-004 composition and F-003 evidence boundary.
- [x] T065 Add applicable read-installed 4.0.3 resolver debug events to `(*Resolver).LoadNode` in `target/internal/installed/load.go`.
  Depends: T012, T046
  Test: `target/internal/installed/load_test.go`: successful realpath `/audit/desk`, PID 123, NODE_DEBUG=read-installed → stderr includes `READ-INSTALLED 123: realpath("/audit/desk") = "/audit/desk"\n`; disabled → `""`, same graph.
  Acceptance: PLAN WP14; SPEC resolver diagnostics contract.
- [x] T066 Add applicable read-installed 4.0.3 `next` and dependency-map debug events to `(*Resolver).LoadChildren` in `target/internal/installed/load.go`.
  Depends: T012, T047, T065
  Test: `target/internal/installed/load_test.go`: installed list `[]`, root manifest name `desk`, depth 0 → captured `next` arguments are `[]`, `"object"`, null, root realpath; disabled → no event, same graph.
  Acceptance: PLAN WP14; SPEC resolver diagnostics contract.
- [x] T067 Add applicable read-installed 4.0.3 unresolved, parent-search and finding debug events to `(*Resolver).ResolveDependency` in `target/internal/installed/reconcile.go`.
  Depends: T012, T048, T066
  Test: `target/internal/installed/reconcile_test.go`: parent desk with missing dependency `missing` range `1.x` → `unmet dep!` event carries `missing` and `1.x`; disabled → no event, unresolved edge unchanged.
  Acceptance: PLAN WP15; SPEC resolver diagnostics contract.
- [x] T068 Add read-installed 4.0.3 `not extraneous` debug event to `(*Resolver).MarkRequired` in `target/internal/installed/reachability.go`.
  Depends: T012, T050, T067
  Test: `target/internal/installed/reachability_test.go`: root `_id` `desk@1.0.0` marked required → `not extraneous` event contains `desk@1.0.0`; disabled → no event, root extraneous false.
  Acceptance: PLAN WP16; SPEC resolver diagnostics contract. Test structured arguments and circular inspection without asserting a universal async trace.
- [x] T069 Make `NewLoggers(Config) *Loggers` in `target/internal/diag/loggers.go` process DEBUG option aliases in preserved process-environment order, with later aliases overriding earlier aliases as in debug 3.2.7.
  Depends: T009
  Test: `target/internal/diag/loggers_test.go`: ordered entries `[DEBUG_COLORS=no,debug_colors=yes]` → color enabled; reversed entries → disabled; repeated constructions give the same result.
  Acceptance: PLAN WP04–05; SPEC FR-012; preserve ordered environment alongside existing map rather than relying on Go map iteration.
- [x] T070 Preserve the OS environment's original ordering in the process adapter in `target/cmd/license-checker/main.go`.
  Depends: T069; F-001 `cli.Invocation`
  Test: `target/cmd/license-checker/main_test.go`: process entries `[DEBUG_COLORS=no,debug_colors=yes]` → captured ordered environment has both entries in that order; reversed vector → reversed order.
  Acceptance: PLAN WP20; SPEC FR-012.
- [x] T071 Implement Node-compatible property-key quoting and circular rendering in `inspectNested(jsvalue.Value, bool, map[*jsvalue.Object]bool) string` in `target/internal/console/format.go`.
  Depends: T012
  Test: `target/internal/console/format_test.go`: object with property `@team/a` containing an object whose `self` property refers to itself → `{ '@team/a': { self: [Circular] } }`; property `normal` containing string `x` → `{ normal: 'x' }`.
  Acceptance: PLAN WP05/WP20; SPEC FR-012 supported Node inspection and circular handling.
- [x] T072 Wire `run` in `target/cmd/license-checker/main.go` to scan logging, existing layout and evidence, real resolver and assembler, replacing the prior milestone handoff.
  Depends: T010, T036, T051, T063, T064, T068, T070, T071; F-001 `cli.Parse`/`Dispatch`, F-002 `layout.Loader.Apply`, F-003 collector
  Test: `target/cmd/license-checker/main_test.go`: zero-installed-child realistic fixture → exact sole desk record in SPEC line 145; existing regular-file start → stderr `Error: ENOTDIR: not a directory, scandir '/audit/desk/package.json'\n`, stdout empty, status 1; null layout → specified TypeError and status 1.
  Acceptance: PLAN WP20; SPEC FR-001/009/011.
- [x] T073 Implement `TestExecutableF004(t *testing.T)` in `target/cmd/license-checker/main_test.go`, building the executable and constructing the complete realistic SPEC fixture as real temporary input files.
  Depends: T072
  Test: `target/cmd/license-checker/main_test.go`: remove fixture node_modules then create it empty, run with NODE_DEBUG=rds, DEBUG absent → stdout `""`, stderr `RDS PID: dir=\"<root>/node_modules\", kids=[]\nRDS PID: scopes=[]\n`, exit 0; NODE_DEBUG absent → both streams `""`, exit 0; regular-file start → stdout `""`, stderr `Error: ENOTDIR: not a directory, scandir '<root>/package.json'\n`, exit 1; layout file containing `null` → stdout `""`, stderr `TypeError: Cannot read properties of null (reading 'repository')\n`, exit 1. Subprocess debug precedence regression: ordered `DEBUG=license-checker:log`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=yes`, `debug_colors=no` → stdout `license-checker:log scanning <root>\n`, stderr `""`, exit 0 on every repeated run. With NODE_DEBUG=read-installed and empty installed directory, stderr contains exact structured line `READ-INSTALLED PID: next [] object null <root>\n` and exact realpath line `READ-INSTALLED PID: realpath("<root>") = "<root>"\n`; stdout `""`, exit 0. Separately use real root manifest `{"name":"desk","version":"1.0.0","dependencies":{"@team/a":"1.x"}}` with empty node_modules: stderr contains exact line `READ-INSTALLED PID: { '@team/a': '1.x' }\n`, stdout `""`, exit 0. Check applicable other event sites without requiring a universal full trace. Substitute actual temp root and child decimal PID.
  Acceptance: PLAN WP20; SPEC worked diagnostics and FR-009/011/012. No reports before F-007; do not execute the source.

## Implementation Strategy

- **Recommended start**: T001 and independent diagnostic, parser, resolver and projection leaves.
- **Critical path**: see task `Depends:` notes.
- **Risk areas**: callback ordering and alias identity; F-003 NOTICE race; F-002 ELOOP; debug trace and uncertain EACCES Error shape.
- **Handoff checklist**:
  - [x] All P1 story tasks complete
  - [x] Validation and executable tests pass, including `go test ./...`, `go test -race ./...` and `go build ./cmd/license-checker` in `target/`
  - [x] BUILD.md evidence artifact started
  - [x] No unresolved NEEDS CLARIFICATION items

Format validation: every task includes ID, exact path, Depends, Test and Acceptance. Historical fixture bytes and EACCES native shape retain the assumptions recorded above.
