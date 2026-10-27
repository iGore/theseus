# Implementation Tasks: Installed dependency graph and scan coordinator

**Date**: 2026-10-26 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
**Scope**: Full F-003; Go implementation, `static-compat-v1`. Builder implementation/evidence as of 2026-10-27 is complete; independent workflow verification is not claimed here.

**Builder checkpoint (latest):** raw Array/primitive/null manifest handling is repaired with actual typed PropertyView receivers, recursive object/Array.map copy, preserved reference/annotation behavior and caught-final versus uncaught-extras timing. New raw, public production-selection/projection and executable stream tests pass. Canonical full uncached tests/race/vet/build pass after the final edit; five maps, 25 CLI cells and 15 P seams retain unchanged fixture equality. The separately installed PATH-discovered target passed 50 stdout/out golden invocations; 75 I assets, manifest/coverage and 34 upstream source/table/license hashes match. Full table and 27-warning inventories pass. **Zero unchecked task/handoff boxes remain.** BUILD.md contains exact contracts, API refinement, branch mapping and commands. No source run/install, fixture edit, Git operation, delegation or conformance reclassification. Historical authentication remains unproven/waived, not newly certified.

### Bounded sparse integration checklist (2026-10-27)

- [x] T020/T024 consumer repair: canonical indexed script writes/deletes use SetIndex/DeleteIndex with write errors propagated.
- [x] T025/T026/T027 scoped regression: filter/forEach skip holes, people map preserves gaps/length; present Undefined retains warning/terminal behavior.
- [x] T009/T010 strengthened: out-of-order result/error OwnKeys/LookupIndex and present Undefined result assertions.
- [x] Audit all F-003 normalization/graph loops; canonical tests/race/vet/library build plus five producing-map golden rows pass unchanged (BUILD.md).
- [x] T004/T044 coordinator now uses concrete policy-owned declarations; CLI acceptance remains separate.

## Task Summary

| Metric | Count |
|--------|-------|
| Total tasks | 61 |
| Phase 1 (Setup) | 2 |
| Phase 2 (Foundation) | 8 |
| Story phases | 3 (42 tasks) |
| Validation | 7 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 27 |
| MVP scope (P1 stories) | 29 story tasks; supporting and late validation gates still apply |

Per-story counts: US1/P1 **29** (T011–T039); US2/P2 **4** (T040–T043); US3/P3 **9** (T044–T052). Stack is ancillary foundation, not an invented user story. Architecture explicitly retains Stack and selects per-scan mutable state, resolving SPEC Q3 and the repeated-scan decision without editing SPEC.

## Inputs, ownership and workflow gates

- Read baseline: PLAN.md, SPEC.md and shared ARCHITECTURE.md; optional research.md, data-model.md, contracts/ and quickstart.md are absent from this requirement folder. PLAN contains inline research/contracts/quickstart.
- `.specify/` and therefore `.specify/extensions.yml` are absent: no executable before_tasks/after_tasks hooks, optional or automatic, commands or prompts to surface. No setup/agent-context filename matches or repository shell scripts were found; no setup/update script ran. `/memory/constitution.md` is absent; AGENTS.md governs. Preserve unrelated changes and staged target deletions; never restore or use deleted target material as implementation/oracle evidence.
- Context7 was actively resolved to `/masterminds/semver` and queried for Go comparison primitives, constraint grammar, prerelease behavior and global coercion on 2026-10-26. Retrieved documentation confirms the need for an npm grammar/tuple-admission adapter rather than direct constraint forwarding. Current docs are not proof of APIs in v3.5.0: inspect the pin; never adopt newer convenience flags/resource limits or mutate package globals implicitly.
- F-001 alone creates/edits `target/go.mod` and `target/go.sum`: early bootstrap with module `theseus.local/licensechecker`, Go directive `1.26.0`, Masterminds v3.5.0 and architecture term/sys pins. Bootstrap must not await model, Checker or CLI integration. F-003 requests pins/checksums from F-001, never competes for module-file writes.
- F-002 supplies public ordered Value/Object, UTF-16/coercion/ordinary-object operations, sparse arrays, options and Environment. F-008 supplies Fault/diagnostic contracts. F-009 supplies the only ordered DecodeJSON. Do not write substitutes or alter sibling-owned model files. F-005 owns PreparedPolicies, PreparedExclude and PolicyOptions; publish their early declarations independently of its concrete implementation.
- Early contracts are gates **E0–E3** below, not completion of sibling scanners/facades. Late integration gates **L1–L2** must not feed back into early contracts. Stubs are allowed in independent unit tests, never as final production acceptance.
- Static HTTP source/data reads are allowed; no source/JS execution or installation, npm/node subprocess, registry lookup, runtime download, package installation or lockfile replacement graph. Retrieval failure or a genuine contract contradiction blocks the affected task and must be reported, not approximated.

## Dependency Graph

```text
E0 = F-001 early module bootstrap (no model/Checker/CLI prerequisite)
E1 = F-002 early ordered model/options/environment + F-008 Fault shape
E2 = F-004 Derive/NormalizeRecord, F-005 prepared-type/method declarations,
     F-008 diagnostic, F-009 decoder/projector/loader contracts (no concrete scan)
E3 = F-009 actual DecodeJSON (no Checker/CLI prerequisite)
L1 = concrete F-004/F-005/F-008/F-009 + style/SPDX components
L2 = F-001 executable wiring + F-002 defaults + F-006 render + F-007 delivery

T001 -> T002
E0+E1 -> T003 (graph carriers) -> T004
E2+T003 -> T004 (early consumer interfaces, no root imports)
T003 -> [P] T005 -> T006      shared IO lane
T003 -> [P] T007 -> T008      path lane
E1   -> [P] T009 -> T010      ancillary Stack lane
T002 -> [P] T011 -> [P] T016  static rule/data inventory
E0   -> [P] T012 -> T013 -> T014 -> T015  npm grammar lane
T005+T007+T011 -> T017 -> T018           profile glob
T016+T019 -> T020 -> T021 -> T022       ordered extras
T014+T016+T022 -> T023 -> T024 -> T025 -> T026 -> T027 -> T028
E3+T004+T005+T007+T011 -> T019          actual ordered decoder
T028 -> T029 -> T030 -> T031 -> T032 -> T033 -> T034
T034 -> [P] T035 / [P] T036 / [P] T037
T004+T003 -> T038 -> T039              stub-safe flatten lane
T038 -> T040 -> [P] T041
T003 -> T042 -> [P] T043               option-forwarding lane
T040+T042 -> T044 -> [P] T045 / [P] T046 / [P] T047 / [P] T048
L1+T044 -> T049                        concrete policy/derivation timing
L1+T010+T034+T044 -> T050 -> [P] T051 / [P] T052
T050+T041+T043 -> [P] T053 / [P] T054
L2+T053 -> T055                       producing scan -> 25 byte cells
T035..039+T041+T043+T045..049+T051..055 -> T056
T056 -> [P] T057 / [P] T058 -> T059 -> T060 -> T061
```

Detailed `Depends:` notes below are authoritative. Cross-lane inputs are listed there even when omitted from this compact graph. No installed package imports derive; no internal package imports the root facade; no sibling's unit implementation waits for T050 or T055. F-001 owns final executable wiring, F-003 owns checker.go and its graph integration contribution.

## Parallelism Guidance

- `[P]` means safe with independent sibling tasks in the same phase once all explicit prerequisites are satisfied; phase boundaries still apply. The dependency graph also exposes independent work lanes, not permission to skip prerequisites.
- Tasks sharing a production file run serially. In particular extras/fixers, resolver stages and checker.go have one writer. Split test files permit parallel tests without competing edits.
- Early interface publication allows sibling test work before the full graph exists. Builders may use stubs at those seams, but T049–T055 require real components and cannot be satisfied by spies or renderer-only fixtures.

## Task Format Rules

Every implementation task is `- [ ] Tnnn [P] [USN] Description with exact file path`; `[P]` appears only for parallel-safe tasks and `[USN]` only in story phases. Every task has `Depends:` and `Acceptance:` notes. IDs are sequential; dependencies include explicit external gates where required. PLAN WP references preserve checklist traceability. Handoff checkboxes at the end are not additional implementation tasks.

---

## Phase 1 — Setup

- [x] T001 Confirm F-001 early bootstrap requirements for `target/go.mod` and `target/go.sum` without editing these sibling-owned files.
  Depends: none; E0 must be supplied by F-001 before dependent code compiles.
  Acceptance: PLAN technical context/WP-02; ARCHITECTURE definitive bootstrap: exact module/Go/semver/term/sys pins and real checksums, no early tidy that drops unused pins; no Checker/model prerequisite.

- [x] T002 Establish the F-003 branch-to-test and external-contract tracking outline in `specs/installed-dependency-graph/BUILD.md` when Builder starts, recording actual toolchain and static-compat-v1 scope.
  Depends: T001.
  Acceptance: PLAN WP-09; SPEC FR-307/SC-304; Builder-owned evidence distinguishes static expectations from captures, leaves unfinished work visible, records no claimed test success before execution. Only Builder creates this later artifact.

---

## Phase 2 — Foundation

- [x] T003 Implement `target/model/graph.go`, `target/model/result.go`, `target/model/derivation_options.go` and `target/model/graph_test.go` with ordered logical edges and shared metadata views.
  Depends: T001; E1. These public carriers require no F-004/F-005/F-009 consumer declarations or implementations.
  Acceptance: PLAN WP-01; SPEC FR-305/output contract. Node stores Manifest, Path/RealPath/RealName, Parent, all annotations, Depth and saved declarations; edges contain Node pointer or unmet string. Test cyclic/shared references, annotation reflection without copies, original args nil distinction and ScanResult terminal-versus-CallbackErr carrier. Do not edit F-002/F-008 model files.

- [x] T004 Publish consumer-owned interfaces and fixed constructor signatures in `target/internal/scan/contracts.go` and `target/internal/installed/contracts.go` using existing public model and policy-owned prepared types.
  Depends: T003; E2 early declarations (not L1 concrete implementations). F-004/F-005/F-009 may consume T003 carriers before this task; none waits for this task to declare its own producer APIs.
  Acceptance: PLAN WP-01/WP-05/WP-06; ARCHITECTURE Stage seams/Selector signatures. Keep Resolve graph+error, separate Derive/NormalizeRecord and PreparePolicies/PrepareExclude/KeepUnknown/ApplyRestrictions/Enforce; Load returns Value; no Defaults/Preflight, common-policy duplicate types, cli/root imports or dependency cycle.

- [x] T005 [P] Implement snapshotted-cwd native filesystem operations in `target/internal/fileio/os.go`.
  Depends: T003; E1 Fault contract.
  Acceptance: PLAN WP-01; ARCHITECTURE native IO: ReadFile/Lstat/Stat/ReadDirNames/Realpath/MkdirAll/WriteFile only as consumers require; File.ReadDir(-1) order, no sorted os.ReadDir, context checks between operations, no chdir, modes 0777/0666 with umask, truncate not atomic replacement.

- [x] T006 [P] Test native and injected filesystem contracts in `target/internal/fileio/os_test.go`.
  Depends: T005.
  Acceptance: PLAN WP-01; test injected unsorted listings/read failures, cwd-relative reads, lstat/stat/realpath link differences, cancellation, write/truncate/partial failure and byte fidelity; leave Node text replacement to text consumers and confine path escapes to temporary sandboxes.

- [x] T007 [P] Implement POSIX basename/extname/join/dirname/resolve/relative operations in `target/internal/nodepath/path.go`.
  Depends: T003.
  Acceptance: PLAN WP-01; ARCHITECTURE native path contract: same-path relative is empty string, relative IO uses snapshot cwd, scoped and unsanitized keys retain source join behavior, no global process changes or new hardening.

- [x] T008 [P] Test path spelling, symlink-independent lexical operations and sandboxed escape cases in `target/internal/nodepath/path_test.go`.
  Depends: T007.
  Acceptance: PLAN WP-01; SPEC coverage start/relativeLicensePath limited cells; assert absolute/relative/dot/scoped/empty/extname cases and same-path empty result, not Go default dot.

- [x] T009 [P] Port the separately callable indexed Stack implementation to `target/internal/legacy/stack.go` by statically reading `source/lib/stack.js`.
  Depends: T003; E1 sparse arrays and Values.
  Acceptance: PLAN WP-07; ARCHITECTURE Stack disposition: Add preserves all original args, stores truthy first arg at indexed sparse error slot, increments finished before fn, assigns result before Test; fn error stops assignment/Test. Done stores callback/data then Test; finished>=total, no exactly-once guard or scan dependency.

- [x] T010 [P] Test Stack callback ordering and sparse arrays in `target/internal/legacy/stack_test.go`.
  Depends: T009.
  Acceptance: PLAN WP-07/SC-304; zero total, deferred Done, repeated callback/Test/completion, out-of-order indexed completion, Undefined holes, null only when error-array length zero, data forwarding and terminal fn failure; no invented concurrency.

---

## Phase 3 — Story: Scan the installed logical graph (Priority: P1, US1)

- [x] T011 [P] [US1] Inventory complete pinned normalizer/resolver/semver rule and transitive data sources in `target/internal/installed/profile.go` and attribution inputs in `target/THIRD_PARTY_NOTICES.md`.
  Depends: T002.
  Acceptance: PLAN WP-03; ARCHITECTURE static unpkg references: read-installed 4.0.3, read-package-json 2.0.0, normalize-package-data 2.0.0, hosted-git-info 2.1.4, readdir-scoped-modules 1.0.0, glob 5.0.3, npm semver 5.5.0. Statically inspect full files and transitive rule/data dependencies; record exact URLs, hashes, licenses and full table counts/content in Builder evidence. Retrieval failure blocks dependent work; never install/evaluate JS or author target-derived expected outputs.

- [x] T012 [P] [US1] Implement npm-loose version lexing and Clean in `target/internal/npmsemver/version.go` over pinned Masterminds comparison primitives.
  Depends: T001; E0; static npm 5.5.0 grammar reference (no source execution).
  Acceptance: PLAN WP-02; ARCHITECTURE npm adapter: inspect v3.5.0 APIs first, preserve loose prefix/spacing, invalid versions, prerelease/metadata and cleaning; no package-global coercion mutations or undocumented newer convenience APIs.

- [x] T013 [US1] Implement full comparator-set parsing and ValidRange in `target/internal/npmsemver/range.go`.
  Depends: T012.
  Acceptance: PLAN WP-02; SPEC FR-302: exact/inequality/partial/x/X/*/tilde/caret/hyphen/space-AND/OR and empty range; gate !=, =>, =< and commas according to selected npm grammar, not Masterminds grammar. Tags/URLs remain nonranges; no direct arbitrary NewConstraint forwarding.

- [x] T014 [US1] Implement Satisfies and adapter construction in `target/internal/npmsemver/adapter.go`.
  Depends: T013.
  Acceptance: PLAN WP-02; require prerelease comparator with same major.minor.patch tuple in the same OR set; use version comparison primitives, ignore metadata for comparison per selected rules, never broad global prerelease admission. Export the architecture Clean/ValidRange/Satisfies boundary.

- [x] T015 [US1] Cover every grammar production and prerelease boundary in `target/internal/npmsemver/adapter_test.go` and `target/internal/npmsemver/fuzz_test.go`.
  Depends: T014.
  Acceptance: PLAN WP-02; include ^0.2.3, ^0.0.3, ~1.2.3, 1.2 - 1.4.5, 1.x, OR, loose cleaning, invalid/range-bypass inputs, comma/alias guards, distinct OR prerelease tuples and metadata. Named rule-coverage table plus fuzz regression seeds, not example-only success.

- [x] T016 [P] [US1] Port complete hosted templates, core-module, typo, description and warning data to `target/internal/installed/data.go` and `target/internal/installed/hosted.go`.
  Depends: T011.
  Acceptance: PLAN WP-03; full selected source data, GitHub/Bitbucket/GitLab/gist shorthands and object URL forms; immutable tables with independently checked counts/content and attribution, not tiny dictionaries or runtime downloads.

- [x] T017 [US1] Implement all profile-used glob operations in `target/internal/installed/glob.go`.
  Depends: T005, T007, T011.
  Acceptance: PLAN WP-03; selected glob 5.0.3 dot/directory/mark/nocase/order/symlink rules for every actual man/bin/README/extra pattern; no shell, generic glob product or silently omitted pattern.

- [x] T018 [P] [US1] Test profile glob patterns and ordered scoped inventory helpers in `target/internal/installed/glob_test.go`.
  Depends: T017.
  Acceptance: PLAN WP-03/SC-304; injected order and real disposable directories test dot entries, scopes, directory marks, case matching, symlink traversal, unreadable branches and each source-used pattern.

- [x] T019 [US1] Implement ordered manifest loading and static fallback in `target/internal/installed/normalizer.go`.
  Depends: T004, T005, T007, T011; E3 real F-009 DecodeJSON.
  Acceptance: PLAN WP-03; manifest-only BOM stripping, Node replacement text decoding, duplicate-key update/order/arbitrary field types through the shared decoder; static /**package ... **/ index.js fallback as data only. No unordered map round-trip, second decoder or JS evaluation; expose NewNormalizer/Read contracts.

- [x] T020 [US1] Implement gypfile/install, server.js/start and scriptpath cleanup extras in `target/internal/installed/extras.go`.
  Depends: T016, T019.
  Acceptance: PLAN WP-03; complete source condition/type/error/warning branches and selected deterministic extra schedule, no overwrite/default beyond the pinned rules; preserve insertion slots and arbitrary metadata.

- [x] T021 [US1] Add AUTHORS, preferred README/readmeFilename and man/bin expansion to `target/internal/installed/extras.go`.
  Depends: T017, T020.
  Acceptance: PLAN WP-03; full pattern selection/preference and ordering, contributor normalization handoff, mutable README and source-used directory cases; no single-file README/bin shortcut.

- [x] T022 [US1] Complete gitHead/ref reads and bin-reference warnings in `target/internal/installed/extras.go` with per-scan warning state.
  Depends: T021.
  Acceptance: PLAN WP-03/WP-04 lifecycle; selected extra order, every lookup/read/warning/error branch, no persistent warning suppression, no git subprocess; immutable profile tables may be shared, mutable state may not.

- [x] T023 [US1] Implement name/version/description and repository fixers in `target/internal/installed/fixers.go`.
  Depends: T014, T016, T022.
  Acceptance: PLAN WP-03; exact selected fixer order and validation/warning branches, loose version cleaning, all hosted forms and description extraction data. Retain untouched field types/order and source error distinctions.

- [x] T024 [US1] Add modules/scripts/files/bin/man fixers in `target/internal/installed/fixers.go`.
  Depends: T023.
  Acceptance: PLAN WP-03; every source type, coercion, invalid-field removal, bin/man normalization and warning branch, maintaining declared fixer order rather than schema sanitization.

- [x] T025 [US1] Add bugs/keywords/readme/homepage/dependencies fixers in `target/internal/installed/fixers.go`.
  Depends: T024.
  Acceptance: PLAN WP-03; optional dependency overrides, source declaration normalization, mutable readme and exact missing sentinel ERROR: No README data found!; preserve arbitrary metadata and source field insertion/overwrite behavior.

- [x] T026 [US1] Complete people/typos and final _id normalization in `target/internal/installed/fixers.go`.
  Depends: T025.
  Acceptance: PLAN WP-03; author/contributor name/email/url strings and object forms, all typo/core-module/data-driven branches, _id last. Finish every selected fixer, not only fixture-visible fields.

- [x] T027 [P] [US1] Test every raw-read/extra/fixer branch with ordered typed assertions in `target/internal/installed/normalizer_test.go`.
  Depends: T026.
  Acceptance: PLAN WP-03; SPEC FR-305/SC-304. Cover BOM/fallback, duplicate keys, arbitrary nested types, author/repository declarations, extras, missing README, optional overrides and all warning/error outcomes. Expected assertions derive from static contracts, not target snapshots; P normalized nodes are not raw-normalizer evidence.
  Completed envelope extension: `internal/installed/envelope_test.go` tests raw arrays/all JSON primitives/null, extras-before-failure and exact warning order, falsy fallback rejection, object/prototype/sparse Array copy, real typed child placeholders and graph annotations. Public and executable envelope suites independently test synthetic-root/production selection, shared Array projection/README and terminal/callback stream ordering. See current BUILD mapping; no fake Object bridge or profile reduction.

- [x] T028 [US1] Verify complete profile-data integrity and mutable projection views in `target/internal/installed/profile_test.go`.
  Depends: T015, T018, T027; E2 projector contract (stub allowed for local view assertions).
  Acceptance: PLAN WP-03/WP-01; full table content/count assertions and named coverage inventory for every extra/fixer; arbitrary fields and later README/annotation mutation stay visible on the same Object reference. Real F-009 projection is separately required at T051, not implied by stubs here.

- [x] T029 [US1] Implement per-resolve session allocation, inventory and root acquisition in `target/internal/installed/resolver.go`.
  Depends: T004, T005, T007, T028.
  Acceptance: PLAN WP-04; resolver rows 1–2/10: shallow-copy options, nonnumber depth Infinity then Math.max including NaN, log/dev handling, scoped listing ignoring read errors/dots, synthetic root with ANY on root read failure. lstat/realpath next failure returns null-error/unusable graph, never a manufactured valid root; caches and warnings belong to this invocation.

- [x] T030 [US1] Add descriptor annotations and physical identity caching in `target/internal/installed/resolver.go`.
  Depends: T029.
  Acceptance: PLAN WP-04; resolver rows 3–4: save _dependencies, ANY actual version, folder-name and valid-range invalid annotations, URL/tag bypass at call site, existing path fallback, RealPath/Link, Parent only nonlinks, depth and cache-before-recursion; no conflation with name@version traversal dedup.

- [x] T031 [US1] Implement installed-child expansion, unusual depth cutoff and slot replacement in `target/internal/installed/resolver.go`.
  Depends: T030.
  Acceptance: PLAN WP-04; resolver rows 5–6: parent depth > limit clears parent's dependencies and returns parent as child, not conventional cutoff; pass original requirement despite computed dev rv; replace/append realName in declaration slots and remove optional only while still string.

- [x] T032 [US1] Implement children-first find-unmet inheritance and findDep search in `target/internal/installed/unmet.go`.
  Depends: T031.
  Acceptance: PLAN WP-04; resolver row 7: children first, then object edges, then current; search current dependencies/self/ancestors with link stops; shared pointer replacement, remaining strings, mismatch logging and target invalid annotation; identity visited sets terminate cycles without dropping branches.

- [x] T033 [US1] Implement peer resolution and extraneous unmarking in `target/internal/installed/peers.go`.
  Depends: T032.
  Acceptance: PLAN WP-04; resolver rows 8–9: root peers own children, others ancestors with link stops, missing peer strings, peerInvalid on incompatible targets; mark root/unmark via saved required/peers and root/link dev only when Dev=true; use source findDep lookup order.

- [x] T034 [US1] Complete resolver integration and cancellation/state cleanup in `target/internal/installed/resolver.go`.
  Depends: T033.
  Acceptance: PLAN WP-04; actual normalizer and semver used end to end, ordered edges/annotations synchronized with metadata, usable graph plus pending error retained, context checked between operations; per-call realpath/findUnmet/riSeen/warnings, no global mutable caches or source execution.

- [x] T035 [P] [US1] Test hoisted/shared/cyclic graphs and logical ordering in `target/internal/installed/logical_test.go`.
  Depends: T034.
  Acceptance: PLAN WP-04; US1 scenarios 1–2; root→foo/asdf, foo→bar/baz/asdf, bar→baz pointer equality; scopes, links/link-stop searches, conflicting physical same-name/version nodes, cycles and deep graphs. Assert saved declarations, every annotation and edge/property order, not only flattened maps.

- [x] T036 [P] [US1] Test resolver faults, unmet/optional/peer and depth branches in `target/internal/installed/branches_test.go`.
  Depends: T034.
  Acceptance: PLAN WP-04; SPEC resolver rows 1–9: synthetic root, unreadable enumeration, malformed/missing/invalid descriptors vs absent dependencies, ANY, mismatch logging, URL/tag bypass, optional still-string deletion, peerInvalid, parent-as-child branch. Cover numeric zero/negative/Infinity/NaN/omitted/Boolean depths; no valid-root substitution for next failures.

- [x] T037 [P] [US1] Test repeated resolution and warning/cache isolation in `target/internal/installed/lifecycle_test.go`.
  Depends: T034.
  Acceptance: PLAN WP-04; SPEC resolver row 10/SC-304: filesystem mutation between calls, independent resolver instances and cancellation followed by retry; shared references within a call but no stale nodes, riSeen/findUnmet entries or warning suppression across calls. T054 later verifies the same through a reused public Checker.

- [x] T038 [US1] Implement current-first flatten and derivation handoff in `target/internal/scan/traversal.go`.
  Depends: T003, T004; E2 Derive/projector contracts, stubs allowed before actual graph completion.
  Acceptance: PLAN WP-05; SPEC traversal rows 1–2/4–6: shared coercion name+'@'+version, licenses UNKNOWN first/private marker, ordinary-object truthy dedup before derivation/subtree, current insert/Derive before ordered children, same options/basePath/original args, delete falsy identity after descendants, temporary undefined@undefined for unmet strings. No sorted/copy graph or fabricated missing-package record.

- [x] T039 [P] [US1] Test flatten identity, coercion, mutation and postorder deletion in `target/internal/scan/traversal_test.go`.
  Depends: T038.
  Acceptance: PLAN WP-05; US1 scenarios 2–3: duplicate identity with unique later child skips entire later subtree, root back-edge terminates, missing-version parent retains valid child; truthiness/nonstring identities, ordinary-object/inherited keys, Object.keys integer order, shared README mutation and original args pointer are asserted with stub-derived event order, not renderer output.

---

## Phase 4 — Story: Select traversal without changing defaults (Priority: P2, US2)

- [x] T040 [US2] Add production/development prune predicates to `target/internal/scan/traversal.go` before insert/derive/recurse.
  Depends: T038.
  Acceptance: PLAN WP-05; SPEC traversal row 3/US2 scenarios 2–3: production rejects extraneous including root; development rejects required nonroot and whole subtree; when both truthy both predicates apply, no generic dependency-category replacement.

- [x] T041 [P] [US2] Test all four selection combinations and subtree pruning in `target/internal/scan/selection_test.go`.
  Depends: T040.
  Acceptance: PLAN WP-05; US2 scenarios 2–3: root→required→extraneous and directly reachable extraneous; root/extraneous behavior, duplicate identity interaction and ordinary truthiness; derive spy proves rejected subtree never runs.

- [x] T042 [US2] Implement un-defaulted resolver/derivation option views in `target/internal/scan/options.go`.
  Depends: T003, T004.
  Acceptance: PLAN WP-06; SPEC FR-301: Start/Direct/Log unchanged, Dev=!(production||development), root.path basePath only if relativeLicensePath truthy, original mutated bag and Value-valued flags preserved; no args.Defaults or CLI Preflight and no direct coercion in scan.

- [x] T043 [P] [US2] Test callable-versus-CLI direct and option forwarding in `target/internal/scan/options_test.go`.
  Depends: T042, T031; E1; F-002 early Defaults implementation for CLI comparison, not full parser facade/Checker.
  Acceptance: PLAN WP-04/WP-06; US2 scenario 1: callable true stays Boolean then resolver Infinity, F-002 normalized numeric zero stays zero; absent/negative/NaN/nonnumber edge matrix and a deeper graph prove parent-depth rule independently of shallow I-direct; log identity, Start spelling and Dev all combinations unchanged.

---

## Phase 5 — Story: Compose a callable scan (Priority: P3, US3)

- [x] T044 [US3] Implement coordinator and normal ScanResult envelope in `target/internal/scan/scanner.go`.
  Depends: T003, T040, T042; E2 fixed APIs, producer spies allowed initially.
  Acceptance: PLAN WP-06; SPEC FR-304/306 exact order: DebugLog → truthy customPath Load/replace bag → PreparePolicies → Resolve → flatten → PrepareExclude → UTF-16 lexical sort → each NormalizeRecord then KeepUnknown → empty replacement → ApplyRestrictions → Enforce → pending DebugError → ScanResult with effective CustomFormat. Separate terminal return, no callback completion on failures.

- [x] T045 [P] [US3] Instrument complete coordinator timing and per-record finalization in `target/internal/scan/order_test.go`.
  Depends: T044.
  Acceptance: PLAN WP-06; SC-302: assert ordered events, UTF-16 not locale/byte/natural sort, PreparePolicies before Resolve, PrepareExclude before sort even empty/falsy exclude, NormalizeRecord immediately followed by KeepUnknown, then empty/restrictions/enforcement/debug completion; no callable Defaults/Preflight.

- [x] T046 [P] [US3] Test tokenizer terminal precedence on empty and nonempty flatten output in `target/internal/scan/tokenizer_test.go`.
  Depends: T044.
  Acceptance: PLAN WP-06; US3 scenario 4/FR-306: exclude ',' produces terminal Type Fault at null.map; no sort/finalization/KeepUnknown/empty-message creation/restrictions/enforcement/debug callback completion. Verify falsy exclude still invokes timing seam and disabled result; no terminal failure stored as CallbackErr.

- [x] T047 [P] [US3] Test recoverable, empty and terminal error channels in `target/internal/scan/errors_test.go`.
  Depends: T044.
  Acceptance: PLAN WP-06; US3 scenarios 2–3: (E,usableGraph) completes with restricted records and DebugError; empty after sorted/onlyunknown replaces E with exact No packages found in this path..; empty only after restrictions does not replace E/create error. Fatal config/derivation/policy/cancellation stop at stage, no universal wrapper, one diagnostic owner and no successful envelope.

- [x] T048 [P] [US3] Test customPath/config mutation and derivation arguments in `target/internal/scan/configuration_test.go`.
  Depends: T044.
  Acceptance: PLAN WP-06; US3 scenario 1: truthy customPath replaces customFormat on caller's original object before Resolve; arbitrary null/scalar/ErrorValue retained until actual failing operation; relativeLicensePath uses root.path, original _args pointer forwarded and effective format returned; nil direct Derive args remains distinct.

- [x] T049 [US3] Exercise real tokenizer/policy/normalization failure seams in `target/internal/scan/real_seams_test.go`.
  Depends: T044, T045, T046, T047, T048; L1 concrete policy/derive/config/diagnostic implementations and their prepared-type declarations.
  Acceptance: PLAN WP-06/WP-08; repeat malformed exclude empty/nonempty timing through actual F-005 tokenizer, real NormalizeRecord→KeepUnknown, policy emit-once terminal return and config ErrorValue operations. Do not count spy-only tests as real-seam acceptance; do not rewrite F-005 tokenizer or print diagnostics locally.

- [x] T050 [US3] Compose public Checker, Scan delegation and Stack facade in `target/checker.go` without CLI imports.
  Depends: T010, T034, T044, T049; L1 and E1 public Environment/options.
  Acceptance: PLAN WP-08; ARCHITECTURE Composition Root recipe: fs/versions/SPDX → style/logger → loader/projector/classifier/deriver → normalizer/resolver/selector/scanner. New does not scan/default; scan state invocation-local. Coordinate shared Checker fields with other facade owners and signatures with F-001, never concurrently edit checker.go or sibling facades/module files.

- [x] T051 [P] [US3] Run P-001..013 and documented variants through real derivation/config seams in `target/internal/scan/derivation_seams_test.go`.
  Depends: T050; real F-004/F-009 implementations and immutable P fixtures.
  Acceptance: PLAN WP-08; SPEC integration seams/FR-307: normalized-node inputs, pre-final fields, mutable README, arbitrary projection, format priority, basePath and original args/nil direct-Derive distinctions. Retain expected order/type/value assertions and state clearly these tests do not prove raw-manifest normalization or installed-tree producing stages.

- [x] T052 [P] [US3] Test public library construction/Scan/Stack from an external package in `target/checker_test.go`.
  Depends: T050.
  Acceptance: PLAN WP-08; SC-302/304: callers construct ordered options with public model only, no internal imports, New performs no IO/default scan, callback-error plus records distinguish terminal failure, Stack exposes typed original Value callbacks with sparse semantics. Compile with concrete production constructors, not test-only substitutes.

---

## Phase 6 — Validation

- [x] T053 [P] Materialize installed/basic manifests and verify produced ordered I-case maps in `target/test/integration/installed_graph_test.go`.
  Depends: T050, T041, T043; actual resolver/normalizer/derive/policy/config and F-002 defaults at applicable CLI seam.
  Acceptance: PLAN WP-09; US1 scenario 4/SC-303: fresh temporary trees from specs/fixtures/source-derived/installed/basic, no install; actual filesystem→resolver→derivation→policy scan for I-all/production/development/both/direct compared to committed input-records.json. Identity order all/direct app,dep,extra; production app,dep; development app,extra; both app; record order licenses then path. Substitute ROOT only in expected copies; never inject expected records into renderer as replacement for scan.

- [x] T054 [P] Verify per-scan lifecycle through public Checker in `target/test/integration/scan_lifecycle_test.go`.
  Depends: T050, T037, T041, T043.
  Acceptance: PLAN WP-04/WP-08; two calls on same Checker after filesystem/manifest change, independent Checkers, changed warnings, link/realpath paths and cancelled-then-retried scans; no stale riSeen/findUnmet/realpath nodes or warning suppression. Share immutable tables only; do not assert concurrent mutation of same options bag is supported.

- [x] T055 Verify all 25 producing-scan CLI report cells with F-001 in `target/test/integration/installed_reports_test.go`.
  Depends: T053; L2 concrete executable/defaults/render/delivery wiring supplied by F-001/F-002/F-006/F-007.
  Acceptance: PLAN WP-09; SC-303: each five I-cases × tree/json/csv/markdown/summary runs actual materialized-tree scan and CLI delivery. Compare committed report/stdout/stderr bytes, status 0, original fixture SHA256 and lengths, documented ROOT substitution in expected copies. No trim, sorting, newline normalization, target-generated expectations, direct-render-only tests or shallow-tree claim about deep cutoff. Coordinate F-001's final wiring ownership without editing its production files.

- [x] T056 Audit complete branch-to-named-test coverage in `specs/installed-dependency-graph/BUILD.md` and assertions in `target/internal/installed/coverage_test.go`.
  Depends: T035, T036, T037, T039, T041, T043, T045, T046, T047, T048, T049, T051, T052, T053, T054, T055.
  Acceptance: PLAN WP-09; SPEC SC-301–304: map resolver rows 1–10, traversal rows 1–6, every extra/fixer/semver production and limited graph/coordinator cells (production/development/start/direct/relativeLicensePath/exclude/customPath) to tests. Separate installed-tree, raw-normalizer, injected traversal, coordinator and P seams; fixture success never waives missing branches. Add missing owned assertions before proceeding.

- [x] T057 [P] Recheck full static asset provenance/content against implementation in `target/internal/installed/assets_test.go` and `target/THIRD_PARTY_NOTICES.md`.
  Depends: T056.
  Acceptance: PLAN WP-03/WP-09; full pinned rules/tables and transitive data hashes/counts/content/attribution verified; no truncated host/core/typo/description tables, runtime retrieval or selected-version drift. Retrieval/API contradiction remains a blocker, not a profile reduction.

- [x] T058 [P] Run targeted semver/normalizer/resolver/traversal/coordinator/Stack tests and committed fuzz seeds from `target/`, recording results in `specs/installed-dependency-graph/BUILD.md`.
  Depends: T056.
  Acceptance: PLAN WP-09; named suites from internal/npmsemver, installed, scan and legacy pass, including ordered-metadata/grammar regression seeds; record real command output/toolchain/failures, not presumed success. No source test/runtime/install invocation.

- [x] T059 Execute repository-wide Go validation and executable build from `target/`, recording commands in `specs/installed-dependency-graph/BUILD.md`.
  Depends: T057, T058; L2 final concrete integration.
  Acceptance: PLAN WP-09/ARCHITECTURE testing gate: go test ./..., go test -race ./..., go vet ./..., go build ./cmd/license-checker all pass against actual code, including all producing-stage byte tests. Shared-file fixes go through their owners. Record failures as blockers; do not restore deleted target code or run source for comparison.

---

## Phase 7 — Polish & Cross-Cutting

- [x] T060 Finalize complete attribution and selected compatible scheduling/state comments in `target/THIRD_PARTY_NOTICES.md`, `target/internal/installed/profile.go` and `target/internal/installed/resolver.go`.
  Depends: T059.
  Acceptance: PLAN WP-03/WP-09; document pinned full profile, deterministic extras/native listing order, per-scan lifetime and Stack retention without claiming recovered historical versions or full runtime identity. Documentation-only cleanup does not alter accepted semantics; behavior changes require rerunning T058–T059.

- [x] T061 Finalize F-003 evidence, conformance and checklist handoff in `specs/installed-dependency-graph/BUILD.md` and update completed entries in `specs/installed-dependency-graph/TASKS.md`.
  Depends: T060 and all preceding tasks.
  Acceptance: PLAN WP-01–09/SC-304; Builder records exact fixture equality versus structural compatible behavior, commands/toolchain, source/data hashes/notices, branch coverage and outstanding failures. Keep authenticated historical parity waived/unproven and maintainer-only live differential out of flow. Report WP completion to Planner/Orchestrator for owner-controlled PLAN checklist reconciliation; never silently delete unfinished work or edit sibling stage artifacts.

---

## Implementation Strategy

- **Recommended start**: T001–T004 and E0–E3 early contract release, then native IO/path/Stack lanes. Normalizer and semver are full functionality, not scaffolding to be replaced after a fixture demo.
- **Critical path**: E0/E1/E3 → T019–T028 → T029–T034 → L1/T049–T050 → T053 → L2/T055 → T056–T061; semver T012–T015 and profile assets T011/T016 also gate normalization. Traversal/options/coordinator may be developed against contracts without waiting for real resolver completion.
- **MVP scope**: US1 T011–T039 plus T001–T008 support delivers a testable complete logical resolver/normalizer and traversal seam; a usable public end-to-end P1 scan additionally needs T040/T042/T044/T049/T050 and real partner implementations, and P1 scenario 4 requires T053/T055/L2. Do not call the early graph slice a completed integrated MVP or weaken P1 acceptance to avoid late gates. Ancillary Stack foundation is retained independently.
- **Risk areas**: complete static/transitive rule retrieval, npm grammar vs Masterminds differences, normalizer field order/types/extras, parent-depth callback behavior, shared cycles vs identity dedup, warning/cache lifetime, tokenizer terminal precedence, ordinary-object/UTF-16 sorting semantics, and cross-slice constructor ownership. Park a genuine contradiction as NEEDS CLARIFICATION on the affected task and stop that dependency chain; do not guess or edit upstream architecture/spec/plan.
- **Handoff checklist**:
  - [x] All P1 story tasks complete, including supporting public scan/integration acceptance where required.
  - [x] Validation tasks T053–T059 pass with actual producing-stage evidence.
  - [x] Builder-owned BUILD.md started and finalized with attribution/conformance/test evidence.
  - [x] No unresolved NEEDS CLARIFICATION items in task list.

## Decomposition Report and Gate Recheck

- **Counts**: 61 tasks = Setup 2 + Foundation 8 + US1 29 + US2 4 + US3 9 + Validation 7 + Polish 2. Three story phases, each in SPEC priority order.
- **Parallel locations (27)**: T005–T010; T011–T012; T016; T018; T027; T035–T037; T039; T041; T043; T045–T048; T051–T052; T053–T054; T057–T058. The actual checklist is authoritative; parallel tasks still wait for dependencies and phase entry.
- **Format validation**: every implementation task has a unique sequential ID, exact file paths, Depends and Acceptance; all story tasks carry their corresponding US label, all non-story tasks omit it. Dependency arrows flow forward from contracts to implementations to late integration, never back into early bootstrap/model/decoder declarations.
- **Unresolved items**: none at decomposition. External gates are explicit scheduled deliveries, not missing design decisions. Stack and lifetime decisions come from architecture, not assumptions.
- **Gate recheck**: architecture/spec/plan unchanged; sole Task Decomposer output is this TASKS.md; no code, assets, fixtures, BUILD evidence or other artifact created now. No source execution/install or historical-parity gate added. Hand off this file with SPEC.md, PLAN.md and ../ARCHITECTURE.md to Builder; request read-only consistency analysis if a later implementation uncovers coverage gaps or contradictory contracts.
