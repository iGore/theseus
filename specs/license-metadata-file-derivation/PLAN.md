# Implementation Plan: License, Metadata and File Derivation (F-004)

**Builder integration update 2026-10-27:** callable facade/sparse mapper and
T034–T037 real-component acceptance now pass; see current BUILD checkpoint.
Planned integration filenames are consolidated in public tests,
callable_matrix_test.go and existing scanner suites. Earlier absent-Node/Checker/
CLI statements are historical; unreviewed full leaf/audit criteria remain open.

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [shared ARCHITECTURE.md](../ARCHITECTURE.md)
**Input**: `specs/license-metadata-file-derivation/SPEC.md`, R-004/T-04/UC-02,03; architecture is mandatory.

## Summary

Implement the full Go current-node derivation, classifier, selected SPDX parser/data and separate final normalization. Preserve ordered, typed records, mutable README, original-option-sensitive file text and every unconditional override. This is **static-compat-v1**: exact committed static expectation compliance, not authenticated historical source parity. Fixtures are acceptance examples, never the implementation's supported-language boundary. No source installation/execution, registry access at runtime, new resolver, renderer or delivery implementation belongs here.

## Progress Checklist

- [x] Planning scope confirmed against FR-001..015 and SC-001..004.
- [x] Shared architecture contracts, ownership and concrete technical context adopted.
- [x] Work packages, explicit dependencies and acceptance checks documented below.
- [x] Producing-stage probes and downstream byte handoff distinguished.
- [x] WP-04-01 through WP-04-08 implemented and verified at declared downstream seams; see current BUILD.md.
- [x] Builder records toolchain, data provenance and technical verification in its owned BUILD.md.

**Builder checkpoint 2026-10-27:** Complete current-object producer algorithms,
selected SPDX parser/data and all 15 immutable P producer cases pass. Public
`model.Node`/`model.DeriveOptions` and Checker interfaces are not yet on disk;
`derive.DeriveObject`/`derive.Options` are explicitly provisional. File/path and
style owner adapters, resolver/scanner, renderer/delivery and CLI acceptance remain
unchecked. No full F-004 completion or historical parity is claimed. BUILD.md
records exact APIs, tested seams, command results and remaining work.

## Decision Log

- [x] Use `target/internal/derive`, F-004-owned parser/data in `target/internal/spdxcompat`, and public `target/derivation.go`; no internal-to-facade imports.
- [x] Port complete selected `spdx-expression-parse@3.0.0` scanner/parser; embed all `spdx-license-ids@3.0.0` active/deprecated IDs and `spdx-exceptions@2.1.0`. No modern normalization or common-license whitelist.
- [x] Depend on F-002 tagged values/JS operations, F-003 graph/options/path/filesystem, F-009 projection/ordered decoder, F-008 faults, F-006 sentinel styling. Do not duplicate their implementations.
- [x] Keep Derive current-node only; F-003 owns traversal, key sorting and normalization/KeepUnknown placement. Unknown/private overrides are not conditional on filtering flags.
- [x] Preserve nil OriginalArgs versus a supplied empty object and original csv truthiness. Choosing a renderer later cannot mutate derivation history.
- [x] Read committed fixtures without regenerating them or using target output as expected data. Additional tests are explicitly source-derived structural assertions.

## Open Questions

No unresolved planning clarification. Historical dependency provenance is expressly unknown/waived, not a blocker to this selected profile. Future inability to retrieve complete pinned data, incompatible upstream interfaces or a failed workflow gate is an implementation blocker: report it, do not shrink functionality or silently change the architecture.

## Technical Context

**Language/Version**: module `theseus.local/licensechecker`, `go 1.26.0`, reference toolchain go1.26.7; Builder records actual version.  
**Primary Dependencies**: Go stdlib context/errors/regexp/embed/testing plus shared internal model, fileio/nodepath, config and style adapters. No new external Go SPDX dependency.  
**Storage**: installed local README/license/NOTICE files; ordered in-memory records and immutable embedded SPDX JSON. No database/cache/runtime download.  
**Testing**: stdlib table/subtests/fuzz, injected listing/type/read errors, temporary normalized-node trees, producing-stage expected-record checks, downstream byte tests.  
**Target Platform**: POSIX Darwin/Linux; UTF-8 text, LF generated reports; non-TTY/color false/debug off baseline.  
**Project Type**: offline CLI plus reusable Go library, this slice a derivation component.  
**Performance Goals**: no numeric SLA in SPEC; complete behavior first, embed/load immutable lookup tables once, do not scan network or recurse directories.  
**Constraints**: sequential mutation and error order; context on IO APIs; no global cwd/environment changes; no ordered emission via Go maps; no source/JS process or installation.  
**Scale/Scope**: all FR-001..015, every classifier branch, complete selected parser grammar/tables, arbitrary typed normalized metadata/custom keys; one node per Derive and one record per NormalizeRecord call, not merely P-fixture inputs.

## Constitution Check

Before planning: repository AGENTS.md applies; neither `memory/constitution.md` nor `/memory/constitution.md` exists. `.specify/extensions.yml` is absent, so there are no executable before_plan/after_plan hooks to surface. No setup-plan or update-agent-context scripts were found; no setup/context command ran. Repository status includes unrelated edits and staged target deletions: do not restore, stage or use them as implementation evidence.

- [x] Specs/code separation and artifact ownership: this run writes **only this PLAN.md**; no research/data-model/quickstart/contracts/TASKS files are authorized. Research and contracts are recorded inline.
- [x] SPEC and shared architecture are the baseline; no legacy target code/approval inherited.
- [x] Context7 actively consulted for Go planning (evidence below).
- [x] No source run/install or live differential gate; manual maintainer comparison remains out-of-flow.
- [x] Post-design recheck: inline contracts/order below preserve ownership, full scope and static-compat-v1 limitations; no constitution/workflow violation identified.

## Planning Research (inline)

On 2026-10-26 resolved Go through Context7 to `/golang/go`, then queried `/golang/go/go1.26.7` about directory ordering. Returned `os.ReadDir` documentation explicitly sorts by filename. Therefore consume the architecture's F-003 `ReadDirNames` adapter (open File.ReadDir(-1) order), and inject unsorted listings in tests; do not call sorted os.ReadDir or sort candidate/NOTICE names. Architecture §4 supplies documented stdlib-first package/layout decisions; this plan does not reopen adopted dependencies. The query produced no reason to change the required constructor or execution order.

## Project Structure

### Documentation

```text
specs/license-metadata-file-derivation/
  SPEC.md             # input, Spec-Writer-owned
  PLAN.md             # sole output of this planning run
  TASKS.md            # later Task Decomposer output
  BUILD.md            # later Builder evidence
```

### Planned application files (not created by Planner)

```text
target/
  derivation.go                         # thin public facade, F-004
  internal/derive/
    classifier.go, classifier_test.go
    candidates.go, candidates_test.go
    derive.go, derive_test.go
    files.go, files_test.go
    normalize.go, normalize_test.go
    probes_test.go
  internal/spdxcompat/
    engine.go, parse.go, scan.go, data.go # F-004 parser/data surfaces
    parse_test.go, data_test.go
    data/                               # entire pinned lists + attribution
  test/integration/
    derivation_pipeline_test.go          # coordinated with F-001 integration owner
```

**Structure Decision**: shared architecture §3 governs; filenames within F-004 packages may be decomposed by Task Decomposer without changing ownership. F-005 alone adds correct*/satisf*/compare* and tests to spdxcompat; never replace its parser/data. `model/*`, fileio/nodepath, config/style and checker construction are consumed, not written by this slice. Target notices/data are application assets, not workflow docs.

## Interfaces and Mandatory Execution Order

Use architecture public contracts, not lossy local structs:

- `Classify(model.Value) (model.Value,error)` and `LicenseFiles([]string) []string`.
- `Derive(ctx,*model.Node,model.DeriveOptions) (*model.Object,error)`; `NormalizeRecord(record, unknown, color) error`.
- DeriveOptions carries `CustomFormat`, `Unknown`, `BasePath`, `Color` as Values, and `OriginalArgs *Object`. Scan forwards its original mutated options; nil is reserved for the direct absent-_args seam.
- `spdxcompat.New(spdxcompat.BaselineData())` exposes `Parse(string)(*Expr,error)`; AST has License/Exception, Plus, Op, Left/Right. F-005 extends the shared engine with Correct/Satisfies without redefining parser acceptance.
- `derive.NewClassifier(spdx)` then `derive.New(fs,classifier,projector,styler)`; consumer-owned narrow interfaces live in derive. Projector is `config.Projector{}` with Include(format,key) and Project(format,node,record). FS uses ReadFile/Lstat/Stat/ReadDirNames; nodepath supplies POSIX joining/relative/extname and Node-compatible UTF-8 decoding is reused.
- Styler dependency supplies bold-red sentinel transformation while keeping parsed Color independent from global style support. Use F-006's agreed concrete capability; no render dependency in derive. Faults use F-008 `model.Fault` with category/stage/operation/path/cause, no invented callback-error channel or process exit.

Within Derive: initialize licenses/private → repository/url/author → dependencyPath if unknown → custom projection → actual path → refresh README even with declared metadata → metadata/classifier/readme choice and one-element collapse → enumerate candidates → regular-file fallback/classification → regular **index 0 only** file/text/copyright → all regular NOTICE assignments (last wins). Existing slots retain position throughout. Error stops immediately at its actual operation.

Outside Derive, F-003 owns: traversal/dedup/pruning and invalid-identity deletion; **PrepareExclude after flatten**, then JS UTF-16 lexical key sort; per record NormalizeRecord private → falsy licenses → unknown-star, immediately followed by F-005 KeepUnknown; then empty-error replacement and restrictions/policy. Do not combine this into a whole-collection selector. BasePath is root.path only if relativeLicensePath truthy. F-001 composition order is fs/SPDX → style → config/projector → classifier/deriver → resolver/selector/scanner → CLI; F-003 callable construction follows the same recipe without dispatch/defaults.

## Work Packages

Each checkbox is implementation work, not a claim of completion. External dependencies refer to feature owners; they are not requests to recreate their artifacts/code here.

### WP-04-01 — Bind shared contracts and test seams

**Depends**: F-002 model Value/Object/JSString/JS operations; F-003 Node, DeriveOptions, fileio/nodepath; F-008 Fault; F-009 Include/Project contracts; F-006 style capability contracts. Implementations of the last two may initially be injected spies, but real integration cannot pass with substitutes. **Trace**: FR-015 and architecture §§3, Composition Root.

- [x] Declare narrow consumer interfaces/constructors and compile against owner-provided shared types. Preserve absent/present Undefined, Null, arrays, arbitrary projected types, strict false and reference identity.
- [x] Tests lock mutation slot retention, integer-index enumeration, JS truthiness/IndexOf/UTF-16 semantics, inherited-property behavior and property-access failures at this consumer boundary; report upstream contract gaps to their owner.
- [x] Keep per-call mutable state separate and immutable data shareable; cancellation/fatal errors propagate without panics for expected malformed inputs or conversion to callback errors.

### WP-04-02 — Complete pinned SPDX data and parser

**Depends**: WP-04-01 (model/error boundary); no policy engine or resolver required. **Trace**: FR-004/015, SC-001, architecture “Complete classifier and SPDX data provenance”.

- [x] Statically retrieve the exact unpkg assets: `spdx-expression-parse@3.0.0/{index.js,scan.js,parse.js}`, `spdx-license-ids@3.0.0/{index.json,deprecated.json}`, `spdx-exceptions@2.1.0/index.json`, with upstream notices/licenses. Never install/run them.
- [x] Embed full lists, verify independent retrieved hashes/counts/content, record URLs/versions/attribution/hashes in Builder-owned evidence. Failed retrieval blocks completion; no tiny fallback list or refresh-to-latest.
- [x] Port every selected scanner/parser rule: ASCII-space/token order, identifier/deprecated lookup, LicenseRef/DocumentRef syntax and colon adjacency, plus adjacency, parentheses, AND-before-OR, WITH exception validation, complete consumption and rejection. Preserve AST structure for F-005.
- [x] Test every active/deprecated ID and exception, malformed tokens/references/adjacency, unsupported IDs, nested precedence and compound WITH/plus. Fuzz parser termination/rejection without treating a different modern parser as acceptance authority.

### WP-04-03 — Full classifier and ordered candidate helper

**Depends**: WP-04-02 for classifier, WP-04-01/nodepath for candidates. **Trace**: FR-004/007/015, SC-001/003; E-005/E-006/G-006.

- [x] Strict parser success returns original Value unchanged; catch validation rejection only. Falsy rejected input gives `Undefined`; truthy input removes first LF only, nonstring failure remains terminal.
- [x] Implement all 17 SPEC rule-table outcomes in order, exact CC0 pattern, JS whitespace/ASCII boundaries/case behavior, GPL/LGPL untrimmed captures and UTF-16 single-unit `.0` rule, URL before file reference, unmatched Null. No SPDX correction in classifier.
- [x] Directly execute every recorded classifier-values input plus one independent test per branch, conflict/order pairs, case sensitivity/first-LF behavior, unsupported types and valid complex expressions. Assert `Apache 2` Null versus F-005 correction as a distinct handoff.
- [x] Candidate groups exactly LICENSE, LICENSE-word, LICENCE, LICENCE-word, COPYING, README after extname removal/uppercase; first match per group in input order only. Test every group, extension handling, no matches and unsorted competing entries. No type-based promotion/retry within a group.

### WP-04-04 — Ordered metadata/projection/README derivation

**Depends**: WP-04-03; F-009 real projector; F-003 normalized property view/FS. **Trace**: FR-001..006/013/015, SC-002/003.

- [x] Initialize UNKNOWN/private, derive repository with specified first-occurrence substitutions and terminal .git removal, url.web then author publisher/email/url, strict-false include gates; no invented missing defaults.
- [x] Insert raw dependencyPath even Undefined when unknown truthy; run ordered custom projection with source truthy-node-string-only/no-op rules; then actual included truthy string path overrides projected path without moving its slot. Licenses assignment ignores include.
- [x] Refresh missing/sentinel README from README.md even with known license, mutate input first; retain Node UTF-8 replacement semantics and fatal read behavior.
- [x] Implement license || licenses, nonempty arrays' type||name/raw-string/Undefined members, null-member failure, unsupported truthy and empty arrays, readme only without truthy metadata, and collapse exactly one-element resulting arrays. Retain readme branch's source classifier invocation behavior.
- [x] Unit tests cover absent/null/empty arrays/unsupported number members, two Undefined members, fallback missing readme → Undefined, projected arbitrary values and all precedence/order branches, including custom path literal versus actual path independently of P-005's limitation.

### WP-04-05 — Files, text, copyright and unconditional overrides

**Depends**: WP-04-04 and F-003 real ordered FS/nodepath adapters. **Trace**: FR-007..012/015, SC-003.

- [x] Exists/stat and readdir follow architecture; candidate lstat excludes directories/symlinks. Apply fallback only for falsy licenses, IndexOf UNKNOWN > -1 or Custom: at 0; array search is whole-member equality. Assign even Null, permitting later retries.
- [x] Only original candidate index 0 regular file may assign included licenseFile, then text and copyright, independently of known license. A bad first candidate never promotes a later candidate to index 0, even if later classification succeeds.
- [x] licenseFile/NOTICE use relative BasePath only when truthy; no changes to path/dependencyPath. NOTICE ignores include and last regular match in supplied order wins.
- [x] Truthy customFormat (including {}) gates text/copyright. `_args && !_args.csv` trims only; otherwise replace all double quotes with single quotes, CRLF/LF/CR with spaces, then JS trim. Do not normalize other whitespace.
- [x] Implement entire copyright paragraph filtering, CRLF-only conversion, position-1 startsWith rules, excluded boilerplate, first-paragraph-only duplicate removal, newline-to-`. `, trim and multi-paragraph star. No match preserves projected value.
- [x] Test index-0 directory/symlink, all fallback guards incl arrays and Null replacement, repeated NOTICE, strict-false exceptions, both text branches plus nil OriginalArgs, excluded/no-match/repeated copyright, relative `/p/LICENSE` → `LICENSE`, unchanged metadata paths, invalid UTF-8 and read/lstat error timing. Assert projected-file/text/copyright overwrites with known MIT and no controlling CLI flags.

### WP-04-06 — Final normalization and public helper facade

**Depends**: WP-04-04/05; F-006 real styler; F-003 sorted-loop integration contract. **Trace**: FR-014/015 and architecture public APIs/order.

- [x] Implement three ordered passes: truthy record.private → UNLICENSED, falsy licenses → UNKNOWN, unknown truthy plus nonliteral UNKNOWN with IndexOf('*') > -1 → UNKNOWN. Each sentinel assignment applies bold.red only when parsed color truthy, with support independent.
- [x] Assert custom private `yes` and known MIT override even without unknown/excludePrivate flags; Null/empty string normalize; arrays containing MIT* do not match whole `*`, arrays containing `*` do. Assert style-call ordering, disabled support, failure categories for invalid IndexOf receiver.
- [x] Expose Classify/LicenseFiles/Derive/NormalizeRecord through `target/derivation.go` without defaulting, recursion or finalization inside Derive. Coordinate Checker field/method construction with F-003, not by editing its owned files.
- [x] F-003 integration spies prove PrepareExclude → sort → NormalizeRecord/KeepUnknown per record → empty-error/restrictions order and no final normalization after a prior terminal failure.

### WP-04-07 — Complete producing-stage P matrix

**Depends**: WP-04-02..06; F-009 shared ordered DecodeJSON. **Trace**: SC-002, FR-001..015, SPEC Output Contract mapping and fixture manifest/coverage.

- [x] Harness reads immutable manifest normalized node/config/original options/tree; creates a fresh directory even for empty trees and substitutes symbolic ROOT consistently in inputs and expected values. Inject listed order where relevant; do not feed raw package.json as normalized-node evidence.
- [x] Run **actual Derive**, inspect pre-final/mutated node assertions, then NormalizeRecord; compare full ordered typed final map against input-records.json and every assertion at its named seam. JSON object key order/present Undefined need structural checks beyond JSON equality. Repeat cases have no nonexistent assertions file requirement.
- [x] P-001 and P-001-unknown: private known MIT overrides with both unknown settings; repeat dependencyPath ordering. P-002: author URL override. P-003: exact README mutation, MIT* and file. P-004: Custom URL file replacement. P-005: licenses:false and actual path (supplement literal path overwrite test).
- [x] P-006: notice false ignored, projected private forces UNLICENSED. P-007: license over licenses despite false include. P-008: projected publisher default replaces author-derived value. P-009: singleton scalar collapse despite false include.
- [x] P-010: projected file replaced despite known MIT; field slot preserved before path. P-011: projected text replaced with `"A"\r\nB\rC` under original csv=false, retaining slot. P-011-csv: original csv=true replaces with `'A' B C`. Also directly derive with nil OriginalArgs to assert sanitized branch, and supplied empty object to assert unsanitized branch.
- [x] P-012: projected copyright replaced by `Copyright A. line*`, slot retained. P-013: inspect empty-string licenses **before** final UNKNOWN despite include false; no private/unknown excuse for replacement.
- [x] Test recorded classifier values independently; M-classifier-sentinels rendering is not classifier evidence, and M-relative rendering is not path computation evidence. Preserve source-derived/not-captured provenance in test names/comments.

### WP-04-08 — Downstream real-record bytes and release evidence

**Depends**: WP-04-07; F-003 scan integration; F-006 renderer/style/encoder; F-007 delivery; F-001 integrated acceptance owner. **Trace**: SC-004, architecture execution stages 4–10.

- [x] Hand actual derived records to all five manifest modes for every P case and repeat; compare committed .report/.stdout/.stderr bytes/status, keeping .report separate from extra console LF. Substitute only declared symbolic roots; no trim, field sort, line-ending repair or expectation regeneration.
- [x] Keep original P-011 derivation options fixed across its renderer matrix. For **real CLI csv derivation** use P-011-csv; switching to CSV rendering does not retroactively set OriginalArgs.csv. Test callable absent options separately from Scan's original bag.
- [x] F-001/F-003 real resolver integration verifies normalized-node delivery and original mutated options/BasePath propagation. Seam tests alone do not establish resolver equivalence; F-004 contributes assertions without owning their resolver/CLI files.
- [x] From target run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; record actual toolchain/results and any external-owner blocker. Unit success with test doubles does not mark integration passed.
- [x] Builder evidence states full grammar/table/rule coverage, immutable asset provenance and compatible limitations. Historical parity remains unproven; live source execution/manual comparison is never required for this automated gate.

## Dependencies and Execution Strategy

Critical path: WP-04-01 → 02 → 03 → 04 → 05 → 06 → 07 → 08. Candidate helper tests can proceed alongside parser work once shared path/value contracts exist; finalize tests can be prepared alongside file tests, but integrated success waits on real style/projector/filesystem. F-005 may start correction/satisfaction **after WP-04-02's engine/data contract stabilizes**, adding only its owned files. Do not make F-004 parser depend on F-005 policy. F-003 may construct scanner using the fixed Deriver interface before implementation; real integration waits on WP-04-06. Byte integration waits on F-006/F-007 and belongs to F-001's final executable reconciliation.

## Validation and Traceability Exit Checklist

| Requirement | Producing work | Required evidence |
|---|---|---|
| FR-001/002/003/013 | WP-04-04/07 | Initialization/metadata/projection/dependencyPath types and ordered slots; P-001/002/005/006/008 plus repeats |
| FR-004 | WP-04-02/03/07 | Complete pinned table/content tests, grammar AST/rejections, every classifier branch and recorded value; P-003/004 |
| FR-005/006 | WP-04-04/07 | Metadata/array/collapse/README mutation with known and absent metadata; P-003/005/007/009/013 |
| FR-007/008/009 | WP-04-03/05/07 | Every candidate group, unsorted order/lstat/fallback/index 0/path semantics; P-003/004/010 |
| FR-010/011/012 | WP-04-05/07 | Both original-option text paths and nil, full paragraph rules, NOTICE include bypass; P-006/011/011-csv/012 |
| FR-014 | WP-04-06/07 | Private/falsy/star pass order and style behavior; P-001/001-unknown/006/013 |
| FR-015 | WP-04-01..07 | Typed/order/UTF-16/Undefined/error and runtime boundary structural tests |
| SC-001..003 | WP-04-02..07 | Full algorithm tests plus all 15 P cases' actual producing-stage assertions |
| SC-004 | WP-04-08 | Actual derived records through all manifest mode bytes/streams/status; original CSV distinction |

- [x] Every FR has passing producing-stage coverage beyond fixture shortcuts.
- [x] Every P-001..013 and repeat compares complete actual ordered records and named seam assertions.
- [x] Complete selected SPDX data/grammar and every classifier/derivation rule are implemented, not stubs awaiting uncommon inputs (current-object seam; public/shared-owner wiring remains unchecked).
- [x] Cross-owner stage order and real-component byte tests pass; unresolved integration dependencies remain visibly unchecked.
- [x] Only declared compatible/out-of-scope limits are claimed; no authenticated historical parity claim, no live-source gate.

No complexity exception is required; no new framework, service or abstraction layer is introduced.
