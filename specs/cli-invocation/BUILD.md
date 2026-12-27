# Build — CLI invocation

## Implementation Scope

- `target/cmd/license-checker`: help/version guards, executable wiring and real no-argument target-only root processing; process tests cover early exits and the target-only fixture.
- `target/internal/npmgraph`, `records`, `selection`, `report`, `delivery`: initial manifest reading, ordered root projection, selection, tree rendering and stdout delivery.
- T010 adds ordered recursive tree traversal, array-index ordering, path-local cycle detection, empty keys, null/undefined, Date display and predicate failure handling; `RenderRoot` uses the traversal. T014 verifies the already-wired `main`. T015 adds process-level normal-invocation verification, retaining the realistic early-exit test.

## Build Steps

Implemented T010, T014 and T015 in task order, adding tests first, running `go test ./...` and updating the task checklist as each passed. T014 required no additional production wiring because `main` had already been adapted in T013.

## Test Evidence

- `cd target && go test ./...` passed after each completed task; `go build ./...` passed at the end. T010 tests initially failed until the traversal was implemented; an intermediate duplicate-key prefix defect was corrected and the suite passed.
- `TestTreeRealisticFixture` decodes the ordered 13-record JSON input from the frozen report specification and compares the complete tree report byte-for-byte, including its final LF. Additional traversal tests cover nested arrays, undefined/null, cycles, shared references and shadowed predicate failure.
- `TestMainWiring`, `TestExecutableInvocation`, and the retained `TestExecutableEarlyExits` build and run the target: version and help streams/statuses, aliases, precedence and real fixture setup are covered; the no-argument target-only fixture's full stdout, empty stderr and zero exit are checked.
- `node_modules/treeify/treeify.js` was read in full through CodeGraphContext. No source CLI or source system was installed or run.
- Earlier T013 changed the pre-continuation empty-stream expectation to the normal continuation specified by CLI SPEC FR-004 and the target-only fixture; early-exit expected bytes and statuses remain unchanged.

## Residual Risks

- Tree traversal supports the represented ordered values and tested fixture, but does not yet model every JavaScript object behavior: inherited enumerable properties, getters/proxies, callable property shadowing with full JS semantics, arbitrary coercion and exact JS number formatting remain for F-009 and shared JS-value work. `RenderRoot`'s current string-only record interface cannot propagate a tree traversal error. No broad JavaScript or historical parity is claimed.
- Normal scanning is restricted to the initial target-only root shape; installed dependencies, manifest normalization, policy, other options, other renderers and source-specified failure diagnostics require later use cases. Historical TC-001's installed graph has not been replayed.
- F-002 must replace the narrow literal flag adapter, including its treatment of `--`.

## Traceability

- T001–T005: CLI SPEC FR-001–003/005 and PLAN WP1–WP3; T006–T007: installed-graph FR-007 and the target-only fixture.
- T008–T009: ordered root projection and unfiltered selection; T010: report-rendering FR-003 and indexed treeify traversal; T011: output-delivery stdout newline.
- T012–T015: CLI SPEC FR-004, US1–US3 early exits and target-only TC-001 status predicate; ARCHITECTURE command composition. Historical parity is not asserted.


## Increment: T014–T021 dependency foundations

### Implementation Scope and Traceability

- T014: `internal/npmgraph/manifest.go` retains polymorphic `license`, ordered `licenses`, dev/optional dependencies and arbitrary decoded fields; installed-graph FR-007, package-records realistic declarations.
- T015–T017: `internal/npmgraph/list.go`, `resolve.go`, `node.go` read real directory entries, resolve installed paths and load nodes; installed-graph US1 and FR-008. The listing expands scopes and discards a listing on a scope-read error.
- T018: `internal/npmgraph/graph.go` builds a physical tree with realpath identity and resolves declared parent/self references. The realistic-fixture ID and reference test passes, but the task remains unchecked because the complete graph contract in its acceptance has not been implemented: normalized manifest fields, unmet and optional string edges, peer/invalid/extraneous state, and asynchronous completion ordering remain outstanding. This is a known implementation gap, not an evidence blocker.
- T019: `internal/records/license.go` selects and unwraps the declaration shapes in package-records US1. T020: `internal/license/candidates.go` implements the six ordered filename buckets. T021: `internal/license/classifier.go` implements the evidence rule order and SPDX-first text path, with indexed SPDX identifier, deprecated identifier and exception tables embedded unchanged in `internal/license/data/`.

### Build Steps and Test Evidence

- Worked T014–T021 in order; each added a task-focused test and `cd target && go test ./...` passed. For T018, the specified fixture ID/identity assertions pass but do not establish its complete acceptance contract. T021's initial compile test failed until the function was added; final tests pass, including every listed realistic-fixture classification input and the complete 13-node graph ID/identity test.
- `cd target && go test ./... && go build ./...` passed at the end. Existing executable tests continue to exercise early exits and the target-only root. The new graph/classifier functions are not wired into the production command: that integration belongs to later T022–T032.
- Read indexed `read-installed/read-installed.js`, `read-package-json/read-json.js`, `readdir-scoped-modules/readdir.js`, `spdx-expression-parse/{index,scan,parse}.js` and all three SPDX tables through CodeGraphContext. No source CLI or source system was run.

### Residual Risks

- T018 remains open for its complete graph acceptance; this increment does not implement read-installed/read-package-json/normalization parity. Physical-graph errors and synthetic-root cases also need the full specified handling; full-output realistic-fixture comparison awaits actual record selection and report wiring. A passing ID set is not full graph parity.
- Manifest data currently uses native Go maps for arbitrary properties and dependency keys; the eventual graph producer and renderer must preserve JS key order and richer values. Native maps are not emitted as output here.
- `ClassifyEvidence` is string-only and uses an empty string to represent a truthy no-match result; its callers must map this to the spec's null value. Full JS value/exception handling and exact Unicode whitespace and offset behavior require later work. Indexed SPDX tables were transferred without retyping.
- Prior residual risks concerning unimplemented normal scanning, CLI parser, renderer semantics and historical fixture parity remain applicable. T022–T032 are not assigned in this increment.


## Increment: T018 and T022–T028

### Implementation Scope and Traceability

- T018: `npmgraph/graph.go` / `node.go` retain unresolved required requirements, remove unresolved optional requirements, mark required and root dev dependency closures non-extraneous, and preserve the existing realpath cache and parent/self references. This implements the named realistic-fixture IDs and references and extends the graph representation; remaining graph parity gaps are below.
- T022–T024: `records/evidence.go`, `project.go`, `extract.go` inspect candidate files, project records and traverse graph references once by package ID. `records.Field` now carries typed values, preserving null, booleans and arrays. Tests cover theta, local, app, gamma and the 13-ID realistic fixture.
- T025–T027: `selection/normalize.go`, `select.go`, `report/tree.go` normalize private/unknown licenses, sort IDs by UTF-16 and render ordered records through the existing tree traversal, propagating its error.
- T028: `cmd/license-checker/normal.go` adds the narrow start argument adapter; T029–T032 own its later production wiring and executable graph integration.

### Build Steps and Test Evidence

- Implemented T018, then T022–T028 in task order; each task's tests and implementation were added together, followed by `cd target && go test ./...` and its checklist update. Existing fixture tests for T018 remained intact; added explicit unresolved, optional and extraneous tests.
- Final `cd target && go test ./... && go build ./...` passed. Tests include a real file fixture with all 13 realistic package IDs, identity cycles, hoisted edges and theta evidence. Existing CLI process tests continue to pass.
- Re-read indexed `node_modules/read-installed/read-installed.js` using CodeGraphContext; no source system was installed or run. The indexed treeify port remains the report traversal used by T027.

### Residual Risks

- T018's requested identity/ID behavior and added requirement/extraneous behavior are implemented, but the complete read-installed graph and normalization contract is not established: peers, range validation, symlink boundaries, source asynchronous completion order, full normalized manifest state and synthetic/error-root behavior require further work. The previous section's statement that T018 is unchecked is superseded by this increment; no full graph parity is claimed.
- Projected records do not yet reproduce all realistic metadata, custom-format fields, README and author/repository normalization, text/copyright/notice rules or all error behaviors. The full 13-record report has not been compared character-by-character to the realistic specification. Evidence read errors are currently skipped; the task signatures do not expose them.
- `ResolveGraph`, `ExtractGraph`, `SelectRecords`, `RenderRecords` and `parseStart` are not yet wired into the production command: T029–T032 remain open. Realistic full scanner output is therefore not claimed. Existing CLI behavior remains the earlier target-only root path.
- The previously documented JavaScript compatibility, classifier, parser and historical fixture risks remain. `read-installed` and its transitive dependency implementation has not been fully ported; later work must retain indexed data and source semantics.

## Increment: T029–T032 executable integration

### Implementation Scope and Traceability

- T029 wires `runNormal` to `ResolveGraph`, `ExtractGraph`, `SelectRecords`, `RenderRecords` and `DeliverRoot` in order. A two-package test checks the complete stdout, stderr and status.
- T030 passes the narrow `--start` adapter to the normal path after the existing help/version guards. Its tests exercise an actual two-package tree and version with a missing start directory.
- T031 verifies the existing `main` process adapter and early version/no-argument tests; no additional `main` change was needed.
- T032 reuses the full static realistic file fixture for process tests. The built executable's no-argument scan asserts all 13 unique IDs in order, gamma's `UNLICENSED`, theta's `ISC*`, empty stderr and exit 0. Existing exact help/version and target-only root process tests remain intact.

### Build Steps and Test Evidence

- Completed T029–T032 in order, running `cd target && go test ./...` after each and updating the respective task checkbox. The T031 process test already existed and passed against the integrated `run`.
- Final `cd target && go test ./... && go vet ./... && go build ./...` passed. `TestExecutableInvocation` builds and executes the actual target against the realistic fixture. No source CLI or source system was run.
- The realistic scan assertion follows T032's stated ID, order and license predicates; it is not a byte-for-byte comparison of the full default tree.

### Residual Risks

- The previous section's statement that graph stages are not wired is superseded: they are now wired. Previously documented read-installed, normalized metadata, custom formatting, classifier, output, error and argument-parser gaps remain. In particular this increment does not claim complete default report or historical installed-graph parity.
- The narrow literal parser and incomplete error mapping remain for later use cases; failure paths in the current composition return status 1 without a complete source-equivalent diagnostic.

## Increment: T033–T040 metadata and graph work

### Implementation Scope and Traceability

- T033–T036 add person and repository projection, last-regular notice selection, and ordered record metadata. Alpha and beta projections are tested against the task examples.
- T037 adds missing-peer and ancestor-peer handling, and T039 adds arrival-order completion collection. Both are tested at their requested boundaries.
- T038 has an initial implementation for exact full versions and full caret ranges, with tests for the requested versions and zero-major caret behavior. **It remains unchecked**: this is not the complete indexed semver loose-range implementation.
- T040 partially integrates peer requirements into the existing physical graph and tests a missing peer. **It remains unchecked**: the graph does not yet satisfy the requested complete normalized fields, invalid-range and completion-coordinator contract.

### Build Steps and Test Evidence

- Worked the task IDs in order, pairing tests with changes and running `cd target && go test ./...` after each. T038 and T040 remain open because their implementation is incomplete, not because parity is merely unproven.
- Extended `TestExecutableInvocation` to compare the built target's realistic default tree with the complete independently specified T042 tree, including both trailing LFs and actual temp paths. `go test ./...` passed. This does not mark T042 complete, which is outside the assigned tasks.
- Final `cd target && go vet ./... && go build ./...` passed. Indexed `normalize-package-data/lib/fixer.js`, `hosted-git-info/index.js`, `read-installed/read-installed.js`, `slide/lib/async-map.js`, and `semver/semver.js` were read via CodeGraphContext. No source CLI or source system was run.

### Residual Risks

- T038 needs full loose semver range parsing, comparison, prerelease, wildcard, union, hyphen and error behavior; its partial function is not wired into graph resolution. T040 still needs those results, peer-invalid flags, normalized graph metadata and the actual asynchronous completion coordinator, as well as its complete `/scan` and `/graph` acceptance tests.
- Repository projection implements the reached replacements tested here, not the complete `hosted-git-info` host and representation contract. Person coercion and peer traversal likewise do not cover every JavaScript or symlink edge. No full dependency-port parity is claimed.
- The realistic default tree now matches the complete task example; other report modes, custom formatting, failure diagnostics and historical installed-graph parity remain outside the established evidence.

## Increment: T038, T040–T042

### Implementation Scope and Traceability

- T038 expands `internal/npmgraph/semver.go` from exact/caret-only handling to loose versions, comparison operators, caret, tilde, wildcard/partial, hyphen and union ranges, and prerelease filtering. Tests cover the stated caret inputs and additional range families. The T038 checkbox is checked for those implemented and tested semantics; this is not a claim that every indexed semver corner case is verified.
- T040 replaces the recursive graph read with goroutine filesystem reads whose results are applied by a single graph-owning coordinator in arrival order. It adds root/parent/path/depth, normalized author/readme, invalid version and peer-invalid state. Tests cover the realistic root/alpha metadata and `/graph`-style malformed child, alias, missing peer, renamed node and incompatible dependency.
- T041 adds the requested executable root-plus-child check to the existing `TestMainWiring`; `main` was already wired to `run`. T042's existing `TestExecutableInvocation` compares the complete realistic tree and streams, including both trailing LFs.

### Build Steps and Test Evidence

- Added tests alongside the semver and graph changes, ran `cd target && go test ./...` after each increment, and updated the T038, T041 and T042 checklist items after their tests passed. The existing T042 byte-exact executable test was retained.
- Final `cd target && go test ./... && go vet ./... && go build ./...` passed. No source CLI or source system was run.
- T040 remains unchecked: although its specified ID/reference, author, missing peer and invalid-version assertions now pass, the complete own-field representation and the architecture's scope-free deferred FIFO ordering are not implemented or independently tested. This is a known implementation gap, not an unproven-parity blocker.

### Residual Risks

- The coordinator currently preserves received filesystem-completion order but does not implement the required separate scope-free continuation FIFO or deterministic scheduling controls. Ordered own-property slots, full normalized manifest extras, link-specific semantics, peer and error lanes, and the complete `/scan` and `/graph` own-field contracts remain incomplete.
- The semver implementation has not been established statement-for-statement for every semver 5.7.3 loose-input edge, including JavaScript coercion, numeric limits and all malformed-range handling. The prior T038 incomplete status is superseded for the range cases implemented here, but broader dependency-port parity is not claimed.
- The complete realistic default tree matches the task's fixture; other output modes and historical installed-graph parity remain outside this evidence.

## Increment: T040 graph field contract and deferred FIFO

### Implementation Scope and Traceability

- `internal/npmgraph/graph.go` now issues manifest, realpath and installed-list reads as independent worker events. The graph-owning coordinator defers scope-free listing continuations through its FIFO, drains them before receiving another filesystem completion, and processes scoped listings after their reads complete.
- `scheduler.go` collects sibling results in subtree-completion order and applies them after all sibling callbacks complete, preserving the indexed `slide` assignment behavior. Link nodes retain their realpath, omit a parent, and stop inheritance at the link boundary.
- `manifest.go`, `node.go` and `fields.go` retain ordered manifest/dependency keys and expose ordered own fields, including unresolved ranges, object references, `_dependencies`, link/parent presence and invalid/extraneous state. Tests compare all specified own fields and object references for realistic `@app` and `@alpha`, and `/graph` A, C, W and V, including declared-key order and completion-qualified additions.
- `scheduler_test.go` covers a scope-free continuation after its caller returns and before a ready I/O callback, plus subtree completion order. `graph_test.go` also covers an uncached link. This completes the T040 fixture-level acceptance; it does not assert universal read-installed parity.

### Build Steps and Test Evidence

- Added the FIFO, ordered-field and graph tests with their implementation, keeping earlier tests green. `cd target && go test ./...`, `go test -race ./...`, `go test -count=20 ./internal/npmgraph`, `go vet ./...` and `go build ./...` passed. The existing byte-exact realistic executable scan remains in `go test ./...`.
- Read indexed `readdir-scoped-modules/readdir.js` through CodeGraphContext and used the previously recorded indexed `read-installed` and `slide` evidence. No source CLI or source system was run.

### Residual Risks

- This increment supersedes the earlier T040-open and missing-FIFO statements. The complete historical installed graph was not replayed. Full normalization/extras, source error lanes, semver corner cases, non-fixture JavaScript property semantics and other report modes remain separately documented risks; the T040 tests establish the named graph fixtures rather than general dependency-port parity.
