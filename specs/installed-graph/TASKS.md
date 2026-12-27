# Implementation Tasks: Installed npm dependency graph (F-005)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full; existing partial target implementations must be extended rather than recreated.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 137 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 76 |
| Validation | 1 |
| Polish / cross-cutting | 0 |
| Integration and executable verification | 60 |
| Parallel opportunities | 0 |
| MVP scope (P1 stories) | 72 |

## Task Format Rules

Every task is test-first, one named function and its tests; signatures identify decomposition targets and may adapt to existing types without altering contracts. `Depends` is authoritative. Port indexed dependencies via CodeGraphContext only; do not run source. Exact fixtures are those in SPEC/ANALYSIS; no source-generated goldens.

## Carryover and blockers

- NEEDS CLARIFICATION (T075, T092): Phase 1 does not specify the complete ordered graph, records or output bytes for malformed `/scan/package.json`; do not infer them. The callback/synthetic-root branch, installed children, object `ANY` requirements and absence of `app@1.0.0` are specified and must be tested, not deferred.
- Historical TC-002–TC-005 require an unavailable historical installed graph. T098–T101 test the exact predicates on explicitly controlled fixtures, without claiming historical verification. TC-001 is an internal callable analogue, not a Node export.
- NEEDS CLARIFICATION (T087): SPEC fixer row 10 says legacy `bugs.web`/`bugs.name` fill a missing canonical `url`; BUILD.md § Residual Risks reports that indexed `normalize-package-data` 2.5.0 overwrites an existing URL. Phase 3 decision requires Builder to verify the indexed evidence via CodeGraphContext, record the conflicting input and outputs and its implementation decision in BUILD.md; do not amend frozen artifacts or silently claim both contracts pass.
- Frozen PLAN WP13 defers executable scan output until downstream stages, while the decomposition mandate requires executable examples now. Existing `target/` already contains partial records/selection/report/delivery; repair only missing dependencies needed by the specified examples and preserve the gap if their contracts are insufficient.
- Risk: completion order, realpath identity, own-key order, unchecked fatal versus callback errors, and native diagnostic wording must not be collapsed.

## Phase 1 — Setup

No shared setup assigned to this use case.

## Phase 2 — Foundation

No new shared package setup assigned to this use case.

## Phase 3 — Story: Discover installed packages (Priority: P1)

- [x] T001 [US1] Extend or implement `NewAnySentinel() *Any` in `target/internal/npmgraph/node.go`.
  Depends: none
  Test: `target/internal/npmgraph/node_test.go`: two calls yield distinct identities; a copied requirement retains the original identity.
  Acceptance: PLAN WP1; FR-002; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T002 [US1] Extend or implement `NewNode() *Node` in `target/internal/npmgraph/node.go`.
  Depends: T001
  Test: `target/internal/npmgraph/node_test.go`: two calls yield distinct pointers and empty dependency collections.
  Acceptance: PLAN WP1; FR-002; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T003 [US1] Extend or implement `NewArrayRoot() *Node` in `target/internal/npmgraph/node.go`.
  Depends: T002
  Test: `target/internal/npmgraph/node_test.go`: missing root → array length 0, own keys dependencies, peerDependencies, root, extraneous; root=true, extraneous=false.
  Acceptance: PLAN WP1; story 3.1; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T004 [US1] Extend or implement `CopyManifest(v jsvalue.Value) jsvalue.Value` in `target/internal/npmgraph/node.go`.
  Depends: T003
  Test: `target/internal/npmgraph/node_test.go`: {a:{b:1}} → equal ordered value with independent nested object.
  Acceptance: PLAN WP1; FR-002; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T005 [US1] Extend or implement `CopyRequirements(v jsvalue.Value) jsvalue.Value` in `target/internal/npmgraph/node.go`.
  Depends: T004
  Test: `target/internal/npmgraph/node_test.go`: {a:{}} → independent snapshot {a:{}}.
  Acceptance: PLAN WP1; FR-010; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T006 [US1] Extend or implement `parseVersion(s string) (semanticVersion, bool)` in `target/internal/npmgraph/semver.go`.
  Depends: T005
  Test: `target/internal/npmgraph/semver_test.go`: v1.2.3+pkg → valid version 1.2.3; invalid → false.
  Acceptance: PLAN WP2; FR-007; port semver 5.7.3; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T007 [US1] Extend or implement `compareVersion(a,b semanticVersion) int` in `target/internal/npmgraph/semver.go`.
  Depends: T006
  Test: `target/internal/npmgraph/semver_test.go`: 1.0.0 versus 2.0.0 → -1; 1.0.0 versus 1.0.0 → 0.
  Acceptance: PLAN WP2; FR-002; port semver 5.7.3; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T008 [US1] Extend or implement `validRange(requirement string) bool` in `target/internal/npmgraph/semver.go`.
  Depends: T007
  Test: `target/internal/npmgraph/semver_test.go`: ^1.0.0 → true; latest → false.
  Acceptance: PLAN WP2; FR-002; port semver 5.7.3; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T009 [US1] Extend or implement `RangeSatisfied(version, requirement string) bool` in `target/internal/npmgraph/semver.go`.
  Depends: T008
  Test: `target/internal/npmgraph/semver_test.go`: 2.0.0,^1.0.0 → false; 1.0.0,* → true.
  Acceptance: PLAN WP2; FR-008; port semver 5.7.3; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T010 [US1] Extend or implement `validateName(name jsvalue.Value) error` in `target/internal/npmgraph/names.go`.
  Depends: T009
  Test: `target/internal/npmgraph/names_test.go`: "@scope/name" → nil; ".bad" → Invalid name: ".bad".
  Acceptance: PLAN WP3; FR-007; port normalize-package-data 2.5.0 and indexed core-name tables; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T011 [US1] Extend or implement `parseHosted(s string) *Hosted` in `target/internal/npmgraph/hosted.go`.
  Depends: T010
  Test: `target/internal/npmgraph/hosted_test.go`: github:team/tool → GitHub team/tool; https://ignored.example/old.git → nil.
  Acceptance: PLAN WP3; FR-007; port hosted-git-info 2.8.9 and host templates; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T012 [US1] Extend or implement `hostedRepository(s string) string` in `target/internal/npmgraph/hosted.go`.
  Depends: T011
  Test: `target/internal/npmgraph/hosted_test.go`: github:team/tool → git+https://github.com/team/tool.git; https://ignored.example/old.git → unchanged.
  Acceptance: PLAN WP3; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T013 [US1] Extend or implement `hostedRange(s string) string` in `target/internal/npmgraph/hosted.go`.
  Depends: T012
  Test: `target/internal/npmgraph/hosted_test.go`: github:team/tool → github:team/tool.
  Acceptance: PLAN WP3; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T014 [US1] Extend or implement `hostedBugs(s string) string` in `target/internal/npmgraph/hosted.go`.
  Depends: T013
  Test: `target/internal/npmgraph/hosted_test.go`: github:team/tool → https://github.com/team/tool/issues.
  Acceptance: PLAN WP3; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T015 [US1] Extend or implement `hostedDocs(s string) string` in `target/internal/npmgraph/hosted.go`.
  Depends: T014
  Test: `target/internal/npmgraph/hosted_test.go`: github:team/tool → https://github.com/team/tool#readme.
  Acceptance: PLAN WP3; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T016 [US1] Extend or implement `(q *continuationQueue) listing(hasScope bool, callback func())` in `target/internal/npmgraph/scheduler.go`.
  Depends: T015
  Test: `target/internal/npmgraph/scheduler_test.go`: hasScope=false → callback absent inside handler, called exactly once after drain.
  Acceptance: PLAN WP4; FR-008; retain existing coordinator FIFO; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T017 [US1] Extend or implement `(q *continuationQueue) drain()` in `target/internal/npmgraph/scheduler.go`.
  Depends: T016
  Test: `target/internal/npmgraph/scheduler_test.go`: queued A,B plus ready I/O C → trace A,B,C.
  Acceptance: PLAN WP4; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T018 [US1] Extend or implement `matchNpmPattern(pattern,name string) bool` in `target/internal/npmgraph/patterns.go`.
  Depends: T017
  Test: `target/internal/npmgraph/patterns_test.go`: README.* versus README.md → true; README.* versus LICENSE → false.
  Acceptance: PLAN WP4; FR-007; port indexed glob/minimatch and reachable helpers; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T019 [US1] Extend or implement `globManifestFiles(pattern string) ([]string,error)` in `target/internal/npmgraph/patterns.go`.
  Depends: T018
  Test: `target/internal/npmgraph/patterns_test.go`: README glob over README.md and LICENSE → [README.md].
  Acceptance: PLAN WP4; FR-007; port indexed glob/minimatch and reachable helpers; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T020 [US1] Extend or implement `expandScopedNames(entries []string) ([]string,error)` in `target/internal/npmgraph/list.go`.
  Depends: T019
  Test: `target/internal/npmgraph/list_test.go`: ["@s","b"] with @s=["x"] → ["@s/x","b"]; scope read error → [].
  Acceptance: PLAN WP4; FR-002; port readdir-scoped-modules indexed version; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T021 [US1] Extend or implement `InstalledNames(dir string) ([]string,error)` in `target/internal/npmgraph/list.go`.
  Depends: T020
  Test: `target/internal/npmgraph/list_test.go`: node_modules entries b,a → [a,b]; missing node_modules → [].
  Acceptance: PLAN WP4; FR-002; port graceful-fs indexed retry/fallback behavior; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T022 [US1] Extend or implement `fixBundleExtra(m *jsvalue.Object)` in `target/internal/npmgraph/extras.go`.
  Depends: T021
  Test: `target/internal/npmgraph/extras_test.go`: bundleDependencies:true with dependencies {a:"1",b:"2"} → [a,b].
  Acceptance: PLAN WP5; FR-007; port read-package-json 2.1.2; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T023 [US1] Extend or implement `normalizeBin(v jsvalue.Value) (jsvalue.Value,error)` in `target/internal/npmgraph/extras.go`.
  Depends: T022
  Test: `target/internal/npmgraph/extras_test.go`: ["a/tool","b/tool"] → {tool:"b/tool"}; [1] → TypeError.
  Acceptance: PLAN WP5; FR-007; port indexed npm-normalize-package-bin; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T024 [US1] Extend or implement `cleanScriptPaths(m *jsvalue.Object)` in `target/internal/npmgraph/extras.go`.
  Depends: T023
  Test: `target/internal/npmgraph/extras_test.go`: {test:"./node_modules/.bin/mocha",bad:2} → {test:"mocha"}.
  Acceptance: PLAN WP5; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T025 [US1] Extend or implement `parseAuthors(s string) []string` in `target/internal/npmgraph/extras.go`.
  Depends: T024
  Test: `target/internal/npmgraph/extras_test.go`: "# comment\n Alice \n\nBob\n" → [Alice,Bob].
  Acceptance: PLAN WP5; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T026 [US1] Extend or implement `chooseReadme(names []string) string` in `target/internal/npmgraph/extras.go`.
  Depends: T025
  Test: `target/internal/npmgraph/extras_test.go`: [README,README.md] → README.md.
  Acceptance: PLAN WP5; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T027 [US1] Extend or implement `readGitHead(dir string) (string,error)` in `target/internal/npmgraph/extras.go`.
  Depends: T026
  Test: `target/internal/npmgraph/extras_test.go`: HEAD="ref: refs/heads/main" and ref="abc\n" → abc.
  Acceptance: PLAN WP5; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T028 [US1] Extend or implement `addGypfile(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T027
  Test: `target/internal/npmgraph/extras_test.go`: binding.gyp present and no scripts → scripts.install=node-gyp rebuild, gypfile=true.
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T029 [US1] Extend or implement `addServerJS(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T028
  Test: `target/internal/npmgraph/extras_test.go`: server.js present and no start → scripts.start=node server.js.
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T030 [US1] Extend or implement `addAuthors(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T029
  Test: `target/internal/npmgraph/extras_test.go`: AUTHORS="Alice\n#ignored\n" → contributors=[Alice].
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T031 [US1] Extend or implement `addReadme(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T030
  Test: `target/internal/npmgraph/extras_test.go`: README.md="First\n" → readme="First\n", readmeFilename=README.md.
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T032 [US1] Extend or implement `addMans(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T031
  Test: `target/internal/npmgraph/extras_test.go`: directories.man=man and man/x.1 exists → man=[absolute path to x.1].
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T033 [US1] Extend or implement `addBins(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T032
  Test: `target/internal/npmgraph/extras_test.go`: directories.bin=bin with bin/tool → bin={tool:"bin/tool"}.
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T034 [US1] Extend or implement `addGitHead(m *jsvalue.Object) error` in `target/internal/npmgraph/extras.go`.
  Depends: T033
  Test: `target/internal/npmgraph/extras_test.go`: detached .git/HEAD="abc\n" → gitHead=abc.
  Acceptance: PLAN WP6; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T035 [US1] Extend or implement `runExtras(m jsvalue.Value) error` in `target/internal/npmgraph/extras.go`.
  Depends: T034
  Test: `target/internal/npmgraph/extras_test.go`: manifest null → fatal TypeError reading bundledDependencies; empty object without files → no extra error.
  Acceptance: PLAN WP6; FR-013; invoke all nine extras in SPEC order; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T036 [US1] Extend or implement `fixName(m *jsvalue.Object) error` in `target/internal/npmgraph/fixers.go`.
  Depends: T035
  Test: `target/internal/npmgraph/fixers_test.go`: name=" tool " → tool; name=2 → name field must be a string..
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T037 [US1] Extend or implement `fixVersion(m *jsvalue.Object) error` in `target/internal/npmgraph/fixers.go`.
  Depends: T036
  Test: `target/internal/npmgraph/fixers_test.go`: version=v1.2.3+pkg → 1.2.3; version=bad → Invalid version: "bad".
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T038 [US1] Extend or implement `extractDescription(s string) string` in `target/internal/npmgraph/fixers.go`.
  Depends: T037
  Test: `target/internal/npmgraph/fixers_test.go`: "# Title\n\nFirst line.\nSecond line.\n\nOther" → First line. Second line..
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T039 [US1] Extend or implement `fixRepository(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T038
  Test: `target/internal/npmgraph/fixers_test.go`: repository=old and repositories=[github:team/tool] → repository.url=git+https://github.com/team/tool.git.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T040 [US1] Extend or implement `fixScripts(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T039
  Test: `target/internal/npmgraph/fixers_test.go`: scripts={test:"ok",bad:2} → scripts={test:"ok"}.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T041 [US1] Extend or implement `fixFiles(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T040
  Test: `target/internal/npmgraph/fixers_test.go`: files=["a",2,"", "b"] → ["a","b"].
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T042 [US1] Extend or implement `fixMan(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T041
  Test: `target/internal/npmgraph/fixers_test.go`: man="a.1" → man=["a.1"].
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T043 [US1] Extend or implement `fixBugs(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T042
  Test: `target/internal/npmgraph/fixers_test.go`: repository github:team/tool and absent bugs → {url:"https://github.com/team/tool/issues"}.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T044 [US1] Extend or implement `fixKeywords(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T043
  Test: `target/internal/npmgraph/fixers_test.go`: keywords="a, b,c" → ["a","b,c"].
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T045 [US1] Extend or implement `fixReadme(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T044
  Test: `target/internal/npmgraph/fixers_test.go`: absent readme → ERROR: No README data found!.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T046 [US1] Extend or implement `fixHomepage(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T045
  Test: `target/internal/npmgraph/fixers_test.go`: homepage="example.test" → http://example.test.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T047 [US1] Extend or implement `fixLicense(m *jsvalue.Object, engine SPDX) error` in `target/internal/npmgraph/fixers.go`.
  Depends: T046
  Test: `target/internal/npmgraph/fixers_test.go`: license={type:"MIT"} → unchanged object, nil error.
  Acceptance: PLAN WP7; FR-007; reuse F-004 engine; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T048 [US1] Extend or implement `NormalizePerson(value any) Person` in `target/internal/npmgraph/person.go`.
  Depends: T047
  Test: `target/internal/npmgraph/person_test.go`: {name:" Dev ",mail:"dev@example.test",web:"https://author.example"} → {Dev,dev@example.test,https://author.example}.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T049 [US1] Extend or implement `fixPeople(m *jsvalue.Object) error` in `target/internal/npmgraph/fixers.go`.
  Depends: T048
  Test: `target/internal/npmgraph/fixers_test.go`: author="A. Dev <a@example.org> (https://author.example)" → {name:"A. Dev",email:"a@example.org",url:"https://author.example"}.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T050 [US1] Extend or implement `objectifyDependencies(v jsvalue.Value) jsvalue.Value` in `target/internal/npmgraph/fixers.go`.
  Depends: T049
  Test: `target/internal/npmgraph/fixers_test.go`: "@scope/name@1" → {"":"scope/name@1"}.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T051 [US1] Extend or implement `mergeDependencies(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go`.
  Depends: T050
  Test: `target/internal/npmgraph/fixers_test.go`: dependencies={a:"1"}, optionalDependencies={a:"2"}, bundleDependencies=["a","b"] → dependencies={a:"2",b:"*"}.
  Acceptance: PLAN WP7; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T052 [US1] Extend or implement `finalizeManifest(m *jsvalue.Object) error` in `target/internal/npmgraph/fixers.go`.
  Depends: T051
  Test: `target/internal/npmgraph/fixers_test.go`: name=tool,version=v1.2.3+pkg → _id=tool@1.2.3 and version=1.2.3.
  Acceptance: PLAN WP7; FR-007; apply all fixer rows in order including warnings and property positions; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T053 [US1] Extend or implement `stripReaderBOM(b []byte) []byte` in `target/internal/npmgraph/manifest.go`.
  Depends: T052
  Test: `target/internal/npmgraph/manifest_test.go`: EF BB BF EF BB BF 7B 7D → EF BB BF 7B 7D.
  Acceptance: PLAN WP8; FR-012; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T054 [US1] Extend or implement `stripSafeJSONBOM(b []byte) []byte` in `target/internal/npmgraph/manifest.go`.
  Depends: T053
  Test: `target/internal/npmgraph/manifest_test.go`: EF BB BF 7B 7D → 7B 7D.
  Acceptance: PLAN WP8; FR-012; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T055 [US1] Extend or implement `readEmbeddedPackage(dir string) (jsvalue.Value,error)` in `target/internal/npmgraph/manifest.go`.
  Depends: T054
  Test: `target/internal/npmgraph/manifest_test.go`: missing package.json and index.js="/**package {\"name\":\"x\"} **/" → {name:"x"}.
  Acceptance: PLAN WP8; FR-007; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T056 [US1] Extend or implement `readManifest(dir string) (jsvalue.Value,error)` in `target/internal/npmgraph/manifest.go`.
  Depends: T055
  Test: `target/internal/npmgraph/manifest_test.go`: two BOMs + valid {"name":"bom","version":"1.0.0"} → object; three BOMs → EJSONPARSE absent fallback.
  Acceptance: PLAN WP8; FR-012; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T057 [US1] Extend or implement `normalizeManifest(dir string) (jsvalue.Value,error)` in `target/internal/npmgraph/manifest.go`.
  Depends: T056
  Test: `target/internal/npmgraph/manifest_test.go`: /normal fixture → version 1.2.3, _id tool@1.2.3, description First line. Second line..
  Acceptance: PLAN WP8; FR-007/011; include all reachable indexed library behavior and SPEC decision rows applicable to this function.
  Evidence: BUILD.md preserves worked-fixture and subsequent normalization progress; T105–T127 split the remaining helper-chain work. Revisit this gate after those tasks rather than claiming the examples alone prove FR-007.

- [x] T058 [US1] Extend or implement `assignResolverFields(n *Node, parent *Node)` in `target/internal/npmgraph/graph.go`.
  Depends: T057
  Test: `target/internal/npmgraph/graph_test.go`: normal root → path, realPath, own undefined link, depth=0 in SPEC field order.
  Acceptance: PLAN WP9; FR-010; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T059 [US1] Extend or implement `validatePhysicalRequirement(n *Node, requirement string)` in `target/internal/npmgraph/graph.go`.
  Depends: T058
  Test: `target/internal/npmgraph/graph_test.go`: wrong@2.0.0 with ^1.0.0 → invalid=true; requirement latest → invalid=false.
  Acceptance: PLAN WP9; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T060 [US1] Extend or implement `prepareChildReads(n *Node, names []string) []string` in `target/internal/npmgraph/graph.go`.
  Depends: T059
  Test: `target/internal/npmgraph/graph_test.go`: names=["b","a"] → launch ["a","b"].
  Acceptance: PLAN WP9; FR-002; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T061 [US1] Extend or implement `readPhysicalNode(dir string, parent *Node) (*Node,error)` in `target/internal/npmgraph/graph.go`.
  Depends: T060
  Test: `target/internal/npmgraph/graph_test.go`: /linkscan/node_modules/linked → path=link path, realPath=/external/linked, link=/external/linked, parent absent.
  Acceptance: PLAN WP9; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T062 [US1] Extend or implement `applyChildResult(parent, child *Node)` in `target/internal/npmgraph/scheduler.go`.
  Depends: T061
  Test: `target/internal/npmgraph/scheduler_test.go`: child realName=wire → parent.children[wire] is same child pointer; empty child → no undefined key.
  Acceptance: PLAN WP10; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T063 [US1] Extend or implement `completeGraphChild(parent *graphWork, child *Node)` in `target/internal/npmgraph/scheduler.go`.
  Depends: T062
  Test: `target/internal/npmgraph/scheduler_test.go`: launched a,b; complete b,a → child assignment order b,a.
  Acceptance: PLAN WP10; FR-010; port slide indexed version; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T064 [US1] Extend or implement `scheduleChildren(parent *Node, names []string)` in `target/internal/npmgraph/scheduler.go`.
  Depends: T063
  Test: `target/internal/npmgraph/scheduler_test.go`: names=[b,a] → launch a,b; callbacks b,a → completion b,a.
  Acceptance: PLAN WP10; FR-010; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T065 [US1] Extend or implement `readTree(ctx context.Context, start string) (*Node,error)` in `target/internal/npmgraph/graph.go`.
  Depends: T064
  Test: `target/internal/npmgraph/graph_test.go`: /graph alias to root → root.children[app] is root; broken manifest → broken remains "1.0.0".
  Acceptance: PLAN WP10; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T066 [US1] Extend or implement `findDep(n *Node, name string) *Node` in `target/internal/npmgraph/inherit.go`.
  Depends: T065
  Test: `target/internal/npmgraph/inherit_test.go`: alpha requires shared and parent owns shared → exact parent shared pointer.
  Acceptance: PLAN WP11; FR-002; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T067 [US1] Extend or implement `findUnmet(n *Node, name, requirement string) *Node` in `target/internal/npmgraph/inherit.go`.
  Depends: T066
  Test: `target/internal/npmgraph/inherit_test.go`: client wrong ^3.0.0 with ancestor wrong@2.0.0 → same wrong pointer, invalid=true.
  Acceptance: PLAN WP11; FR-006/008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T068 [US1] Extend or implement `resolveInheritance(root *Node)` in `target/internal/npmgraph/inherit.go`.
  Depends: T067
  Test: `target/internal/npmgraph/inherit_test.go`: alpha requires alpha="*" → alpha.children[alpha] is alpha.
  Acceptance: PLAN WP11; FR-002; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T069 [US1] Extend or implement `ApplyPeerRequirements(node *Node)` in `target/internal/npmgraph/peers.go`.
  Depends: T068
  Test: `target/internal/npmgraph/peers_test.go`: client peer absent="^1.0.0" with no ancestor → local unmet absent="^1.0.0".
  Acceptance: PLAN WP11; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T070 [US1] Extend or implement `unmarkExtraneous(root *Node, dev bool)` in `target/internal/npmgraph/inherit.go`.
  Depends: T069
  Test: `target/internal/npmgraph/inherit_test.go`: root requires alpha, spare undeclared → root and alpha extraneous=false, spare=true.
  Acceptance: PLAN WP11; FR-010; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T071 [US1] Extend or implement `NewResolver(fs GraphFS, scheduler Scheduler, engine SPDX, debug Logger) *Resolver` in `target/internal/npmgraph/resolve.go`.
  Depends: T070
  Test: `target/internal/npmgraph/resolve_test.go`: construct with injected adapters → non-nil resolver, zero filesystem calls (TC-001 internal callable analogue).
  Acceptance: PLAN WP12; FR-001; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T072 [US1] Extend or implement `(r *Resolver) Resolve(ctx context.Context, opts ResolveOptions) (Result,error)` in `target/internal/npmgraph/resolve.go`.
  Depends: T071
  Test: `target/internal/npmgraph/resolve_test.go`: /graph fixture → root app; wrong invalid=true; client absent peer="^1.0.0"; alias is root.
  Acceptance: PLAN WP12; FR-008; include all reachable indexed library behavior and SPEC decision rows applicable to this function.
  Evidence: BUILD.md § Residual Risks records delegation to the earlier graph implementation without scheduler, SPDX or debug propagation; T089–T093 and T095–T097 cover integration.

## Phase 4 — Story: Limit dependency scope (Priority: P2)

- [x] T073 [US2] Extend or implement `normalizeResolveOptions(opts ResolveOptions) ResolveOptions` in `target/internal/npmgraph/resolve.go`.
  Depends: T072
  Test: `target/internal/npmgraph/resolve_test.go`: depth=-2 → 0; nonnumber → Infinity; NaN → NaN; production=true → dev=false.
  Acceptance: PLAN WP1/WP12; FR-001; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T074 [US2] Extend or implement `applyDepthCutoff(n *Node, depth, limit float64) *Node` in `target/internal/npmgraph/graph.go`.
  Depends: T073
  Test: `target/internal/npmgraph/graph_test.go`: depth=1,limit=0,child exists → current node and dependencies cleared; no child → no cutoff.
  Acceptance: PLAN WP10; story 2.3; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

## Phase 5 — Story: Handle an absent scan root (Priority: P3)

- [x] T075 [US3] Extend or implement `synthesizeRoot(folder string, names []string) *Node` in `target/internal/npmgraph/graph.go`.
  Depends: T074
  Test: `target/internal/npmgraph/graph_test.go`: existing /empty without manifest → path=/empty, no name/version, dependencies={}; malformed root with installed a → requirement a=ANY.
  Acceptance: PLAN WP9; story 3.2/3.6; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

- [x] T076 [US3] Extend or implement `validateStart(start jsvalue.Value) error` in `target/internal/npmgraph/resolve.go`.
  Depends: T075
  Test: `target/internal/npmgraph/resolve_test.go`: number 42 → fatal TypeError for first path segment, not callback error; string "42" → no type error.
  Acceptance: PLAN WP12; FR-009; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

## Phase 6 — Validation

- [x] T077 Extend or implement `ResolveGraph(root string) (*Node,error)` in `target/internal/npmgraph/graph.go`.
  Depends: T076
  Test: `target/internal/npmgraph/graph_test.go`: realistic /scan fixture → alpha self pointer, hoisted shared pointer, spare extraneous=true, unmet="1.0.0", ghost absent, snapshot devtool="1.0.0".
  Acceptance: PLAN WP11/WP13; story 1.1/1.2/1.6; include all reachable indexed library behavior and SPEC decision rows applicable to this function.

## Phase 7 — Integration and executable verification

- [x] T078 Implement or extend `EmptyResultError(rs []records.Record) error` in `target/internal/selection/select.go`.
  Depends: T077
  Test: `target/internal/selection/select_test.go`: [] → Error("No packages found in this path.."); one record → nil.
  Acceptance: PLAN WP13; story 3.1; preserve callback lane.

- [x] T079 Implement or extend `PresentCallbackError(w io.Writer, err error)` in `target/internal/delivery/stdout.go`.
  Depends: T078
  Test: `target/internal/delivery/stdout_test.go`: Error("No packages found in this path..") → stderr "Found error\nError: No packages found in this path..\n".
  Acceptance: PLAN WP13; story 3.4; callback is nonfatal.

- [x] T080 Implement or extend `extractGraph(root *npmgraph.Node, options ProjectOptions) ([]Record,error)` in `target/internal/records/extract.go`.
  Depends: T079
  Test: `target/internal/records/extract_test.go`: /scan fixture production=true → app,alpha,beta,deep,gamma,kappa,letter,local,mono,shared,theta; development=true → app,devtool,spare; both → app.
  Acceptance: PLAN WP13; story 2.1/2.2; retain ID-pruning and traversal gates.
  Evidence: `TestExtractGraphScopeModes` supplies a hand-built graph, not the realistic installed fixture; T096 exercises real filesystem modes and direct cutoff.

- [x] T081 Implement or extend `NewNamespaces(env Env, console *Console) *Namespaces` in `target/internal/diag/namespaces.go`.
  Depends: T080
  Test: `target/internal/diag/namespaces_test.go`: DEBUG=license-checker:log, DEBUG_HIDE_DATE=1, DEBUG_COLORS=0 then Scan("/scan") → stdout "license-checker:log scanning /scan\n"; disabled → "".
  Acceptance: PLAN WP12; FR-006; port debug 3.2.7 and indexed debuglog/ms.

- [x] T082 Implement or extend `(n *Namespaces) Scan(start string)` in `target/internal/diag/namespaces.go`.
  Depends: T081
  Test: `target/internal/diag/namespaces_test.go`: DEBUG=license-checker:log, DEBUG_HIDE_DATE=1, DEBUG_COLORS=0, start=/scan → stdout "license-checker:log scanning /scan\n"; disabled → empty.
  Acceptance: PLAN WP12; FR-006; port debug 3.2.7.

- [x] T083 Implement or extend `resolveGraph(ctx context.Context, options *jsvalue.Object, stages licenseStages) (Result,error)` in `target/cmd/license-checker/normal.go`.
  Depends: T082
  Test: `target/cmd/license-checker/normal_test.go`: /graph fixture → root self alias, broken="1.0.0", wrong invalid; numeric start 42 → fatal TypeError.
  Acceptance: PLAN WP13; FR-001/008/009.

- [x] T084 Implement or extend `runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go`.
  Depends: T083
  Test: `target/cmd/license-checker/normal_test.go`: DEBUG enabled /scan → scan log precedes format loading; pass actual graph to existing downstream stages; null manifest → exit 1 without Found error.
  Acceptance: PLAN WP13; ARCHITECTURE §5 wiring; replace existing direct ResolveGraph call.
  Evidence: `target/cmd/license-checker/normal.go` supplies nil scheduler and nil debug to the resolver; T102–T103 finish the wired stage after the graph repairs.

- [x] T085 Implement or extend `TestF005ExecutableExamples(t *testing.T)` in `target/cmd/license-checker/main_test.go`.
  Depends: T084
  Test: `target/cmd/license-checker/main_test.go`: build binary; real /scan fixture with root removed, --start <missing> --json --no-color → stdout "{}\n\n", stderr "Found error\nError: No packages found in this path..\n", exit 0; real /scan fixture with root bytes null\n → stdout "", stderr "TypeError: Cannot read properties of null (reading 'bundledDependencies')\n", exit 1 (named modern profile); use real temp input files.
  Acceptance: PLAN WP13; story 3.4/3.5; complete stdout/stderr/status; runtime-owned stack excluded.
  Evidence: the existing test creates only a minimal null root, not the realistic fixture mutation; T104 verifies the specified real-file cases.

## Phase 8 — Gate repair: manifest, resolver and controlled acceptance

- [x] T086 Implement `readManifest(dir string) (jsvalue.Value, error)` fallback in `target/internal/npmgraph/manifest.go`.
  Depends: T056
  Test: `target/internal/npmgraph/manifest_test.go`: with missing `package.json` and `index.js` containing `/**package {"name":"x","version":"1.0.0"} **/`, return that object; malformed `package.json` bytes `{\n` without an embedded fallback return `EJSONPARSE`.
  Acceptance: SPEC FR-007; PLAN WP8; keep the original read error when missing-file fallback fails.

- [x] T087 Reconcile `fixBugs(m *jsvalue.Object)` in `target/internal/npmgraph/fixers.go` against the indexed `normalize-package-data` 2.5.0 fixer and frozen SPEC.
  Depends: T043
  Test: `target/internal/npmgraph/fixers_test.go`: input `bugs={url:"https://canonical.example",web:"https://legacy.example"}` → frozen SPEC says `{url:"https://canonical.example"}`; BUILD.md reports indexed result `{url:"https://legacy.example"}`. Verify and record both evidence and Phase 3 implementation decision without representing the contradictory expectations as simultaneously passing.
  Acceptance: SPEC FR-007 fixer row 10; PLAN WP7; architecture §6 frozen-artifact rule.

- [x] T088 Complete `normalizeManifest(dir string, engines ...SPDX) (jsvalue.Value, error)` in `target/internal/npmgraph/manifest.go`.
  Depends: T086, T052
  Test: `target/internal/npmgraph/manifest_test.go`: SPEC `/normal` bytes and README → version `1.2.3`, `_id:"tool@1.2.3"`, description `"First line. Second line."`, required `{combo:"^2.0.0",carry:"~1.0.0",opt:"1.0.0",bundle:"*"}`, dev `{combo:"^4.0.0",other:"2.0.0"}`, repository `{type:"git",url:"git+https://github.com/team/tool.git"}`, inferred bugs and homepage, and normalized author exactly as SPEC; without `repositories`, repository URL is `https://ignored.example/old.git` and inferred bugs/homepage are absent.
  Acceptance: SPEC story 1.5/1.7, FR-007/011; PLAN WP7/WP8; preserve ordered fields and supplied SPDX engine.
  Evidence: BUILD.md records passing examples but incomplete indexed glob helper chain; revisit after T127.

- [x] T089 Extend `readPhysicalNode(dir string, parent *Node, engines ...SPDX) (*Node, error)` in `target/internal/npmgraph/graph.go` to carry the normalized manifest into graph fields.
  Depends: T088, T061
  Test: `target/internal/npmgraph/graph_test.go`: `/normal` manifest and README from SPEC → node version `1.2.3`, `_id:"tool@1.2.3"`, normalized repository URL `git+https://github.com/team/tool.git`, and author `{name:"Dev",email:"dev@example.test",url:"https://author.example"}`; injected SPDX spy observes license validation.
  Acceptance: SPEC FR-002/007/011; PLAN WP9; preserve source field order and raw license value.

- [x] T090 Extend `resolveGraphWithOptions(root string, depth float64, dev bool) (*Node, error)` in `target/internal/npmgraph/graph.go` to use the physical-node path for every manifest read.
  Depends: T089, T064
  Test: `target/internal/npmgraph/graph_test.go`: resolve SPEC `/normal` → `tool@1.2.3`, description `"First line. Second line."`, mutable dependencies `{carry:"~1.0.0",bundle:"*",combo:"^3.0.0",missing:"*"}` and `_dependencies` `{combo:"^3.0.0",carry:"~1.0.0",opt:"1.0.0",bundle:"*",other:"2.0.0",missing:"*"}`.
  Acceptance: SPEC story 1.5, FR-007/010; PLAN WP9–WP11; retain reference identity and completion-sensitive order.

- [x] T091 Extend `readTree(ctx context.Context, start string) (*Node, error)` in `target/internal/npmgraph/graph.go` to propagate the invocation scheduler, SPDX engine, context and debug callback into the actual coordinator.
  Depends: T090, T071
  Test: `target/internal/npmgraph/graph_test.go`: injected scheduler launches `a,b` and completes `b,a` → assignments `b,a`; an SPDX spy sees the manifest license; a cancelled context returns `context.Canceled` and all workers join.
  Acceptance: SPEC FR-002/006/008; PLAN WP10/WP12; drain the ready FIFO before the next I/O event.

- [x] T092 Extend `synthesizeRoot(folder string, names []string) *Node` in `target/internal/npmgraph/graph.go` so fallback participates in the same resolver cache and coordinator as normal roots.
  Depends: T091, T075
  Test: `target/internal/npmgraph/graph_test.go`: root `package.json` bytes `{\n`, installed child `a@1.0.0` and no embedded fallback → synthetic root path is the fixture root, requirement `a` uses shared `ANY`, child `a@1.0.0` is present and `app@1.0.0` is absent; child reference to a hoisted sibling is the same pointer as the root edge.
  Acceptance: SPEC story 3.6 and algorithm steps 2–3; PLAN WP9; complete malformed-root output remains unspecified.

- [x] T093 Extend `(r *Resolver) Resolve(ctx context.Context, opts ResolveOptions) (Result, error)` in `target/internal/npmgraph/resolve.go` to pass the normalized options and invocation dependencies into the shared coordinator.
  Depends: T092, T073
  Test: `target/internal/npmgraph/resolve_test.go`: injected scheduler and SPDX spy are each observed during an actual installed-package read; `Dev:false` leaves root dev-only child extraneous, `Dev:true` unmarks it; absent root returns the decorated empty-array root.
  Acceptance: SPEC FR-001/002/010; PLAN WP12; keep fatal errors distinct from callback results.

- [x] T094 Extend `(r *Resolver) Resolve(ctx context.Context, opts ResolveOptions) (Result, error)` in `target/internal/npmgraph/resolve.go` for the two-pass BOM boundary.
  Depends: T093, T053, T054
  Test: `target/internal/npmgraph/resolve_test.go`: existing `/bom/package.json` bytes `EF BB BF EF BB BF` followed by `{"name":"bom","version":"1.0.0","license":"MIT"}\n` → root name `bom`, version `1.0.0`, `_id:"bom@1.0.0"`, root true; three BOMs with no fallback → synthetic nameless root and empty records.
  Acceptance: SPEC story 1.8, FR-012; PLAN WP8/WP12.

- [x] T095 Extend `readPhysicalNode(dir string, parent *Node, engines ...SPDX) (*Node, error)` in `target/internal/npmgraph/graph.go` to classify malformed, invalid and null manifests without an unchecked Go panic.
  Depends: T093
  Test: `target/internal/npmgraph/graph_test.go`: valid root with child `package.json` `null\n` → fatal TypeError referring to null `bundledDependencies`, no Go panic or synthetic child; existing root with `{"name":".bad","version":"1.0.0"}` → reader error leads to synthetic nameless root, not a fabricated `.bad@1.0.0` node.
  Acceptance: SPEC FR-002/013, algorithm steps 2–3 and manifest name fixer; PLAN WP8/WP9; distinguish fatal extras from normalization errors.

- [x] T096 Extend `extractGraph(root *npmgraph.Node, options ProjectOptions) ([]Record, error)` in `target/internal/records/extract.go` and its integration test to use the actual resolved `/scan` fixture.
  Depends: T093, T074
  Test: `target/internal/records/extract_test.go`: construct the complete SPEC `/scan` fixture as files; production → sorted IDs `alpha,app,beta,deep,gamma,kappa,letter,local,mono,shared,theta` each suffixed `@1.0.0`; development → `app,devtool,spare`; both → `app`; depth 0 without mode flags → all 13 default IDs except `deep@1.0.0`.
  Acceptance: SPEC story 2.1–2.3 and SC-002; PLAN WP10/WP13; do not replace the real fixture with a hand-built graph.

- [x] T097 Extend `findUnmet(n *Node, name, requirement string) *Node` in `target/internal/npmgraph/inherit.go` to call the supplied resolver logger on inherited version mismatches.
  Depends: T093, T067, T082
  Test: `target/internal/npmgraph/inherit_test.go`: SPEC `/graph` with `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=0` → exactly `license-checker:log scanning /graph\nlicense-checker:log unmet dependency /graph/node_modules/client requires wrong@'^3.0.0' but will load\n/graph/node_modules/wrong,\nwhich is version 2.0.0\n`; disabled debug → empty log; physical mismatch alone adds no mismatch log.
  Acceptance: SPEC FR-006/008 and `/graph` debug example; PLAN WP11/WP12.

- [x] T098 Add `TestF005TC002Controlled(t *testing.T)` in `target/cmd/license-checker/normal_test.go` for the source TC-002 predicate.
  Depends: T093, T096
  Test: `target/cmd/license-checker/normal_test.go`: generate a real installed fixture containing 71 distinct licensed packages including `abbrev@1.0.9` with license `ISC`; invoke the internal scan with `start=fixture`, no `unknown` → `len(output)>70` is true and `output["abbrev@1.0.9"].licenses=="ISC"` is true.
  Acceptance: SPEC TC-002 and PLAN historical-fixture caveat; explicitly label fixture synthetic, not historical parity.

- [x] T099 Add `TestF005TC003Controlled(t *testing.T)` in `target/cmd/license-checker/normal_test.go` for the source TC-003 predicate.
  Depends: T093, T096
  Test: `target/cmd/license-checker/normal_test.go`: controlled installed fixture containing root `app@1.0.0` with `license:"MIT"`, development true → callback error is nil.
  Acceptance: SPEC TC-003; PLAN WP13; test callback rather than only process status.

- [x] T100 Add `TestF005TC004Controlled(t *testing.T)` in `target/cmd/license-checker/normal_test.go` for the source TC-004 predicate.
  Depends: T093, T078
  Test: `target/cmd/license-checker/normal_test.go`: controlled nonexistent POSIX path string `C:\\` from a separate existing temporary cwd → callback error is an error with message `No packages found in this path..`; do not reinterpret it as a Windows platform scan.
  Acceptance: SPEC TC-004, story 3.1; PLAN WP13.

- [x] T101 Add `TestF005TC005Controlled(t *testing.T)` in `target/cmd/license-checker/normal_test.go` for the source TC-005 predicate.
  Depends: T093, T096
  Test: `target/cmd/license-checker/normal_test.go`: controlled installed fixture root `app@1.0.0` license `MIT` with no children, production true and `onlyunknown` absent → the source test's `onlyStarsFound` predicate is false.
  Acceptance: SPEC TC-005 and PLAN WP13; preserve the exact source predicate rather than substituting a similar check.

- [x] T102 Extend `resolveGraph(ctx context.Context, options *jsvalue.Object, stages licenseStages) (npmgraph.Result, error)` in `target/cmd/license-checker/normal.go` to bind the actual scheduler and debug callback.
  Depends: T094, T095, T096, T097, T098, T099, T100, T101
  Test: `target/cmd/license-checker/normal_test.go`: resolving SPEC `/graph` → inherited mismatch calls the injected logger with `"unmet dependency"` and `"<client path> requires wrong@'^3.0.0' but will load\n<wrong path>,\nwhich is version 2.0.0"`; the actual resolver observes the same invocation's SPDX engine and scheduler.
  Acceptance: SPEC FR-001/006/008; PLAN WP12/WP13 and ARCHITECTURE §5; do not introduce a placeholder.

- [x] T103 Wire `runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go` through the existing composition path to the repaired graph stage.
  Depends: T102
  Test: `target/cmd/license-checker/normal_test.go`: SPEC `/graph` with debug enabled → exact four-line scan/mismatch log from T097; scan logging precedes custom-format loading; null root produces fatal status 1 without `Found error`.
  Acceptance: SPEC FR-001/006/008/013; PLAN WP13 and ARCHITECTURE §5; finish T084 without synthetic success.

- [x] T104 Extend `TestF005ExecutableExamples(t *testing.T)` in `target/cmd/license-checker/main_test.go`.
  Depends: T103
  Test: `target/cmd/license-checker/main_test.go`: build the actual executable and create the complete SPEC `/scan` fixture as real temporary input files. Remove the entire fixture and run `--start <scan> --json --no-color` from a separate existing cwd → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0. Recreate it and replace only root `package.json` with `null\n` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'bundledDependencies')\n"` in the named modern profile, exit 1. Also assert the existing empty-directory case has the same streams and status as missing.
  Acceptance: SPEC story 3.4/3.5 and Output Contract; PLAN WP13; finish T085, compare complete streams and exit codes, exclude runtime-owned stack lines.

## Phase 9 — Bounded glob and normalization completion

These tasks split the remaining T057/T088 work without changing their IDs or prior evidence. Execute T105 onward first, then revisit the two existing unchecked integration gates. Port the indexed implementations and data through CodeGraphContext; their dependency versions are not pinned in ARCHITECTURE.md, so Builder records the indexed versions it can verify, without assuming historical lock versions. No source execution. Use the existing `sortGlobMatches` and scheduled-extras machinery.

- [x] T105 Implement or extend `balancedRange(open, close, input string) (start, end int, ok bool)` in `target/internal/npmgraph/balanced.go`.
  Depends: T056, T018, T019
  Test: `target/internal/npmgraph/balanced_test.go`: "{", "}", "x{a{b}c}z" → (1,7,true); "{", "}", "abc" → (0,0,false).
  Acceptance: balanced-match indexed `range`; SPEC FR-007 and PLAN WP4/WP8.

- [x] T106 Implement or extend `balancedMatch(open, close, input string) *balancedResult` in `target/internal/npmgraph/balanced.go`.
  Depends: T105
  Test: `target/internal/npmgraph/balanced_test.go`: "{", "}", "x{a{b}c}z" → {start:1,end:7,pre:"x",body:"a{b}c",post:"z"}.
  Acceptance: balanced-match indexed `balanced`; SPEC FR-007 and PLAN WP4/WP8.

- [x] T107 Implement or extend `braceBound(value *int, fallback int) int` in `target/internal/npmgraph/brace.go`.
  Depends: T106
  Test: `target/internal/npmgraph/brace_test.go`: value pointing to 2, fallback=10 → 2; nil value, fallback=10 → 10.
  Acceptance: brace-expansion indexed `bound` and default limits; SPEC FR-007 and PLAN WP4/WP8.

- [x] T108 Implement or extend `escapeBraces(s string) string` in `target/internal/npmgraph/brace.go`.
  Depends: T107
  Test: `target/internal/npmgraph/brace_test.go`: `escapeBraces(\`a\{b\,c\}\`)` → exactly `"a" + braceEscOpen + "b" + braceEscComma + "c" + braceEscClose`, using the actual per-process sentinel values.
  Acceptance: brace-expansion indexed escapeBraces; SPEC FR-007 and PLAN WP4/WP8.

- [x] T109 Implement or extend `unescapeBraces(s string) string` in `target/internal/npmgraph/brace.go`.
  Depends: T108
  Test: `target/internal/npmgraph/brace_test.go`: escapeBraces(`a\{b\,c\}`) → unescape → `a{b,c}`.
  Acceptance: brace-expansion indexed unescapeBraces; SPEC FR-007 and PLAN WP4/WP8.

- [x] T110 Implement or extend `balancedBraceWithBudget(s, masked string, budget *braceBudget) *balancedResult` in `target/internal/npmgraph/brace.go`.
  Depends: T109
  Test: `target/internal/npmgraph/brace_test.go`: s=masked="a{b,c}d", budget=100 → pre="a",body="b,c",post="d"; budget=-1 → nil.
  Acceptance: brace-expansion indexed balancedWithBudget; SPEC FR-007 and PLAN WP4/WP8.

- [x] T111 Implement or extend `maskUnmatchedOpens(s string, budget *braceBudget) string` in `target/internal/npmgraph/brace.go`.
  Depends: T110
  Test: `target/internal/npmgraph/brace_test.go`: `"a{b"` with budget 100 → `"a\x00b"` and budget 97.
  Acceptance: brace-expansion indexed maskUnmatchedOpens; SPEC FR-007 and PLAN WP4/WP8.

- [x] T112 Implement or extend `parseCommaParts(s string, budget *braceBudget) []string` in `target/internal/npmgraph/brace.go`.
  Depends: T111
  Test: `target/internal/npmgraph/brace_test.go`: `"a,{b,c},d"` with `budget.remaining=100` → `["a","{b,c}","d"]` and `budget.remaining=91`; with `budget.remaining=1` → `nil` and `budget.remaining=-6`.
  Acceptance: brace-expansion indexed parseCommaParts; SPEC FR-007 and PLAN WP4/WP8.

- [x] T113 Implement or extend `expandBraceSequence(body string, limits braceLimits) []string` in `target/internal/npmgraph/brace.go`.
  Depends: T112
  Test: `target/internal/npmgraph/brace_test.go`: "01..03" → ["01","02","03"]; "c..a" → ["c","b","a"]; "1..5..2" → ["1","3","5"].
  Acceptance: brace-expansion indexed expandSequence and budget/length boundaries; SPEC FR-007 and PLAN WP4/WP8.

- [x] T114 Implement or extend `combineBraceParts(prefixes, values []string, pre string, limits braceLimits) []string` in `target/internal/npmgraph/brace.go`.
  Depends: T113
  Test: `target/internal/npmgraph/brace_test.go`: prefixes=["a","b"], values=["1","2"], pre="" → ["a1","a2","b1","b2"].
  Acceptance: brace-expansion indexed combine; preserve indexed ordering and bounds; SPEC FR-007 and PLAN WP4/WP8.

- [x] T115 Implement or extend `expandBrace(s string, limits braceLimits, depth int, top bool) []string` in `target/internal/npmgraph/brace.go`.
  Depends: T114
  Test: `target/internal/npmgraph/brace_test.go`: "x{a,b}y" → ["xay","xby"]; "x{{a,b}}y" → ["x{a}y","x{b}y"]; "${a,b}" → ["${a,b}"].
  Acceptance: brace-expansion indexed expand; include rewrite and budget behavior; SPEC FR-007 and PLAN WP4/WP8.

- [x] T116 Implement or extend `expandBraceTop(s string) []string` in `target/internal/npmgraph/brace.go`.
  Depends: T115
  Test: `target/internal/npmgraph/brace_test.go`: "" → []; "{README,README.*}" → ["README","README.*"]; "{1..3}" → ["1","2","3"].
  Acceptance: brace-expansion indexed expandTop; SPEC FR-007 and PLAN WP4/WP8.

- [x] T117 Implement or extend `parseNpmPatternSegment(segment string, options matchOptions) (segmentPattern, error)` in `target/internal/npmgraph/patterns.go`.
  Depends: T116
  Test: `target/internal/npmgraph/patterns_test.go`: segment="*.[0-9]" matches "man.1" and rejects "man.x"; segment="@(a|b)" matches "a" and "b" but not "c".
  Acceptance: minimatch indexed parse; port escaping, classes and extglobs; SPEC FR-007 and PLAN WP4/WP8.

- [x] T118 Implement or extend `compileNpmPattern(pattern string, options matchOptions) ([][]segmentPattern, error)` in `target/internal/npmgraph/patterns.go`.
  Depends: T117
  Test: `target/internal/npmgraph/patterns_test.go`: "{README,README.*}" → two alternatives, README and README.*; "**/*.[0-9]" → globstar followed by man-file segment.
  Acceptance: minimatch indexed make/braceExpand; do not use filepath.Match as substitute; SPEC FR-007 and PLAN WP4/WP8.

- [x] T119 Implement or extend `matchNpmSegments(pattern []segmentPattern, path []string, options matchOptions) bool` in `target/internal/npmgraph/patterns.go`.
  Depends: T118
  Test: `target/internal/npmgraph/patterns_test.go`: "**/*.[0-9]" vs ["a","x.1"] → true; "*" vs [".hidden"] → false; ".*" vs [".hidden"] → true.
  Acceptance: minimatch indexed matchOne; preserve globstar and dot rules; SPEC FR-007 and PLAN WP4/WP8.

- [x] T120 Implement or extend `matchNpmPattern(pattern, name string) bool` in `target/internal/npmgraph/patterns.go`.
  Depends: T119
  Test: `target/internal/npmgraph/patterns_test.go`: "{README,README.*}" vs "README.md" → true; "@(a|b)" vs "c" → false; "!*.js" vs "foo.js" → false.
  Acceptance: minimatch indexed entry point and negation handling; SPEC FR-007 and PLAN WP4/WP8.

- [x] T121 Implement or extend `globReadDir(dir string) ([]string, error)` in `target/internal/npmgraph/glob.go`.
  Depends: T120
  Test: `target/internal/npmgraph/glob_test.go`: directory containing a,b → entries ["a","b"]; missing directory → empty, nil; permission denied → error.
  Acceptance: glob indexed readdir error and symlink handling using injected FS; SPEC FR-007 and PLAN WP4/WP8.

- [x] T122 Implement or extend `globProcessLiteral(dir, name string) ([]string, error)` in `target/internal/npmgraph/glob.go`.
  Depends: T121
  Test: `target/internal/npmgraph/glob_test.go`: existing server.js → ["server.js"]; missing server.js → []; no directory-read permission but lstat permitted → ["server.js"].
  Acceptance: glob indexed literal/lstat branch; SPEC FR-007 and PLAN WP4/WP8.

- [x] T123 Implement or extend `globProcessSegment(dir string, segment segmentPattern) ([]string, error)` in `target/internal/npmgraph/glob.go`.
  Depends: T122
  Test: `target/internal/npmgraph/glob_test.go`: directory containing a.gyp,b.txt → segment "*.gyp" → ["a.gyp"].
  Acceptance: glob indexed pattern segment processing and error behavior; SPEC FR-007 and PLAN WP4/WP8.

- [x] T124 Implement or extend `globProcessGlobstar(dir string, rest []segmentPattern) ([]string, error)` in `target/internal/npmgraph/glob.go`.
  Depends: T123
  Test: `target/internal/npmgraph/glob_test.go`: root has x.1 and sub/y.1 → "**/*.[0-9]" → ["sub/y.1","x.1"]; symlinked directory → follow the SPEC/BUILD one-level case.
  Acceptance: glob indexed globstar symlink handling; SPEC FR-007 and PLAN WP4/WP8.

- [x] T125 Implement or extend `globManifestFiles(dir, pattern string) ([]string, error)` in `target/internal/npmgraph/patterns.go`.
  Depends: T124
  Test: `target/internal/npmgraph/patterns_test.go`: files README.md, README, other → pattern "{README,README.*}" → ["README","README.md"]; missing cwd → []; cwd regular file and "*.gyp" → ENOTDIR.
  Acceptance: glob indexed completion, sorted output, reachability and errors; reuse existing sortGlobMatches; SPEC FR-007 and PLAN WP4/WP8.

- [x] T126 Implement or extend `addReadme(m *jsvalue.Object, dir string) error` in `target/internal/npmgraph/extras.go`.
  Depends: T125
  Test: `target/internal/npmgraph/extras_test.go`: README.md="First\n", README="Other\n", directory README.txt → readme="First\n", readmeFilename="README.md"; glob EACCES → error.
  Acceptance: read-package-json 2.1.2 README extra; use ported glob with nocase and directory marking; SPEC FR-007 and PLAN WP4/WP8.

- [x] T127 Implement or extend `normalizeManifest(dir string, engines ...SPDX) (jsvalue.Value, error)` in `target/internal/npmgraph/manifest.go`.
  Depends: T126
  Test: `target/internal/npmgraph/manifest_test.go`: SPEC `/normal` → _id="tool@1.2.3", description="First line. Second line.", repository.url="git+https://github.com/team/tool.git"; without repositories → url="https://ignored.example/old.git" and inferred bugs/homepage absent.
  Acceptance: PLAN WP7/WP8, FR-007/011; rerun ordered fixture and scheduled-extras regressions before closing T057/T088; SPEC FR-007 and PLAN WP4/WP8.

- [x] T128 Implement or extend `runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go`.
  Depends: T127
  Test: `target/cmd/license-checker/normal_test.go`: SPEC /scan with README.md="Apache License\n\nAutomatic detection.\n" → resolved kappa description="Apache License"; enabled scan debug precedes custom-format loading.
  Acceptance: ARCHITECTURE §5 and PLAN WP13; exercise already wired stage with repaired manifest path; SPEC FR-007 and PLAN WP4/WP8.

- [x] T129 Implement or extend `TestF005ExecutableExamples(t *testing.T)` in `target/cmd/license-checker/main_test.go`.
  Depends: T128
  Test: `target/cmd/license-checker/main_test.go`: build target; realistic /scan removed, --json --no-color → stdout "{}\n\n", stderr "Found error\nError: No packages found in this path..\n", status 0; realistic /scan root replaced by null\n → stdout "", stderr "TypeError: Cannot read properties of null (reading 'bundledDependencies')\n", status 1.
  Acceptance: SPEC story 3.4/3.5; executable regression after manifest changes; SPEC FR-007 and PLAN WP4/WP8.

## Phase 10 — Verifier gate repairs

The earlier BUILD.md entries are chronological evidence, not current-state claims. Builder must append a reconciliation after these tests: identify which older statements have been superseded, cite the exact passing tests and commands, and retain any still-open risks, including malformed-root full-output uncertainty and the `bugs.web` conflict. Do not delete historical evidence or edit frozen artifacts.

- [x] T130 Extend `unmarkExtraneous(root *Node, dev bool)` in `target/internal/npmgraph/inherit.go` for hoisted peer closure.
  Depends: T070, T108, T112, T129
  Test: `target/internal/npmgraph/inherit_test.go`: root `app@1.0.0` requires `client:"1.0.0"`; `client@1.0.0` has peer `shared:"1.0.0"`; root has physically installed undeclared `shared@1.0.0`; after peer resolution and closure with `dev=false` → app, client and the root's shared node have `extraneous=false`, client has no newly fabricated local shared edge, and production traversal IDs are exactly `["app@1.0.0","client@1.0.0","shared@1.0.0"]`.
  Acceptance: SPEC algorithm steps 6–8, FR-002; PLAN WP11; retain hoisted pointer identity.

- [x] T131 Extend `resolveInheritance(root *Node)` in `target/internal/npmgraph/inherit.go` to use ordered dependency traversal and pass the invocation logger.
  Depends: T130, T097
  Test: `target/internal/npmgraph/inherit_test.go`: parent `/scan` holds `a@2.0.0` and `b@2.0.0`; child `/scan/node_modules/client` has unresolved requirements inserted in order `b:"^1.0.0"`, then `a:"^1.0.0"` → exactly two logger argument pairs, first `["unmet dependency","/scan/node_modules/client requires b@'^1.0.0' but will load\n/scan/node_modules/b,\nwhich is version 2.0.0"]`, then the corresponding `a` pair with `/scan/node_modules/a`; both found nodes are invalid.
  Acceptance: SPEC FR-006 and algorithm step 6; PLAN WP11; no map-iteration ordering and no duplicate mismatch log.

- [x] T132 Extend `resolveGraphWithOptions(root string, depth float64, dev bool) (*Node, error)` in `target/internal/npmgraph/graph.go` to use the ordered inheritance and peer closure stages.
  Depends: T131
  Test: `target/internal/npmgraph/graph_test.go`: real `/scan`-shaped fixture with the two T131 requirements and root required client plus hoisted peer shared → mismatch calls are ordered `b,a` for every one of 100 controlled runs; production graph marks shared `extraneous=false` and keeps the root's exact shared pointer.
  Acceptance: SPEC FR-002/006 and PLAN WP10/WP11; use actual coordinator results, not an isolated helper-only graph.

- [x] T133 Extend `(r *Resolver) Resolve(ctx context.Context, opts ResolveOptions) (Result, error)` in `target/internal/npmgraph/resolve.go` for a dangling root symlink.
  Depends: T132
  Test: `target/internal/npmgraph/resolve_test.go`: create `<tmp>/dangling -> <tmp>/missing` with no target; resolve start `<tmp>/dangling` → no fatal error, root is a zero-length array with own keys `dependencies:{}, peerDependencies:{}, root:true, extraneous:false` in that order and no `path`; downstream empty records produce callback error `"No packages found in this path.."`.
  Acceptance: SPEC FR-002/004 and algorithm step 2; PLAN WP9/WP12; test actual lstat-success/realpath-failure boundary.

- [x] T134 Add `TestResolverRealisticCompleteGraph(t *testing.T)` in `target/internal/npmgraph/graph_test.go` against the production resolver.
  Depends: T132, T133
  Test: `target/internal/npmgraph/graph_test.go`: construct the complete SPEC `/scan` fixture on disk, resolve with depth `Infinity`, `dev=true`, and compare every own field and all values of `@app`, `@alpha`, `@beta`, `@deep`, `@devtool`, `@gamma`, `@kappa`, `@letter`, `@local`, `@mono`, `@shared`, `@spare`, `@theta` to SPEC § Complete canonical `/scan` graph, substituting the temporary absolute root. Assert alpha's self-reference, alpha/root shared pointer identity, each parent pointer, own undefined `link`, snapshot `devtool:"1.0.0"`, missing optional ghost, unmet string and spare `extraneous=true`; preserve declared field/key slots while allowing the explicitly qualified asynchronous completion order.
  Acceptance: SPEC story 1.1/1.2/1.6, FR-010 and full `/scan` graph contract; PLAN WP11/WP13. Record actual test and command evidence in BUILD.md without treating asynchronous property order as fixed.

- [x] T135 Extend `scanInstalled(ctx context.Context, options *jsvalue.Object, project records.ProjectOptions, stages licenseStages, logger npmgraph.Logger) ([]records.Record, error, error)` in `target/cmd/license-checker/normal.go` to derive the relative-license base from the resolved root.
  Depends: T134
  Test: `target/cmd/license-checker/normal_test.go`: create `<tmp>/scan/package.json` with `{"name":"app","version":"1.0.0","license":"MIT","path":"<tmp>/projected","dependencies":{"p":"1.0.0"}}`, child `node_modules/p/package.json` with `{"name":"p","version":"1.0.0","license":"MIT"}` and child `LICENSE` with `MIT` content. With `relativeLicensePath=true` → p's `licenseFile` is exactly `../scan/node_modules/p/LICENSE`, relative to `<tmp>/projected`, not the scan start; with the option false → p's licenseFile is the absolute `<tmp>/scan/node_modules/p/LICENSE`.
  Acceptance: SPEC FR-003 and PLAN WP13; retain the resolved root's projected path rather than independently using `options.start`.

- [x] T136 Extend `runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int` in `target/cmd/license-checker/main.go` to retain the repaired scan composition.
  Depends: T135
  Test: `target/cmd/license-checker/normal_test.go`: invoke with the T135 fixture, `--json --no-color --relativeLicensePath` → p's decoded `licenseFile` is `"../scan/node_modules/p/LICENSE"`, stderr `""`, status 0; a dangling start → callback diagnostic and status 0.
  Acceptance: SPEC FR-003/004; PLAN WP13 and ARCHITECTURE §5; keep the real resolver and extraction stage wired without a placeholder.

- [x] T137 Extend `TestF005ExecutableExamples(t *testing.T)` in `target/cmd/license-checker/main_test.go` to verify the wired repaired stage and reconcile Builder evidence.
  Depends: T136
  Test: `target/cmd/license-checker/main_test.go`: build the actual executable; a dangling `<tmp>/dangling -> <tmp>/missing` invoked with `--start <tmp>/dangling --json --no-color` → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit 0. For the real T135 fixture with `--json --no-color --relativeLicensePath`, decode stdout and assert p's `licenseFile` is `"../scan/node_modules/p/LICENSE"`, stderr `""`, exit 0; retain the complete missing-root and null-root byte comparisons in T129.
  Acceptance: SPEC FR-003/004, story 3.1/3.4/3.5; PLAN WP13; Builder records exact tests, commands and superseded BUILD.md statements after verification.

## Phase 11 — Polish & Cross-Cutting

No documentation-only tasks.

## Implementation Strategy

- **Recommended start**: recheck T108 and T112 against their exact tests, then T130; preserve existing `npmgraph` implementations and repair the actual production path rather than adding parallel models.
- **Critical path**: dependencies are stated on each task; wiring and executable verification are the last two tasks.
- **Risk areas**: full npm normalization and semver compatibility, asynchronous ordering, late-stage callback presentation, and historical fixture availability.
- **Handoff**: Builder records evidence in BUILD.md; run `go test ./...` and `go build ./cmd/license-checker` in `target/`; carry forward the two explicit clarification items above.

Per-story counts: US1 72, US2 2, US3 2; validation 1, integration and gate repair 60. Every task has an ID, exact file, Depends, Test and Acceptance; unresolved items are listed above.
