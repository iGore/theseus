# Build evidence: package records

## Implementation Scope

- T001–T006: `target/internal/npmsemver/version.go` and `range.go`, with adjacent tests, implement version parsing, cleaning, precedence, comparator expansion and satisfaction for the resolver's semver boundary (FR-008/011, WP01–03).
- T007–T008: `target/internal/diag/namespace.go` and `elapsed.go`, with adjacent tests, implement namespace enablement and elapsed formatting (FR-012, WP04).
- T009–T013: diagnostic logger configuration, app and resolver/scoped writes in `internal/diag/loggers.go`, with tests (FR-012, WP05).
- T014–T015: manifest JSON and embedded package parsing in `internal/npmmanifest/document.go`, with tests (FR-011, WP06).
- T016: absolute canonical realpath and tests in `internal/localfs` (FR-008, WP06).
- T017–T024 add filesystem lstat, manifest glob, extras, hosted URL, local resolution and correction-table helpers. The retry adds extglob matching, array/object bin normalization, hosted gist validation, and embedded `is-core-module` data with version-aware lookup.
- T072 wires `target/cmd/license-checker/main.go` through scan logging, layout, the real resolver and record assembler; the typed records are returned in `cli.Result` while report output remains deferred to F-007. The resolver accepts the collector filesystem for existing injected-I/O tests.
- T025–T032 add the ordered SPDX transforms and shared corrector, npm license validator, manifest scalar fixers and repository fixer, with adjacent tests.
- T033–T036 add dependency/package field fixers, ordered normalization, and a filesystem-backed manifest reader. T037–T043 add resolver option cloning, ordered graph edge/node types, completion-order accumulation and a once-only callback helper.
- T044–T051 add scoped discovery, filesystem graph loading, dependency/peer reconciliation, reachability and resolver composition in `internal/installed`; the resolver waits for child results before returning.
- T052–T063 add ordered record storage, inclusion and projection, evidence integration and graph flattening in `internal/records`. The assembler consumes the real F-003 collector through its interface.
- T064 and T065–T073 validate the real collector path, resolver diagnostic events, ordered environment propagation, property-key quoting, circular-safe inspection and executable wiring. The former orphan evidence-scan package has been retired.

## Build Steps

Implemented the assigned tasks in numerical order, adding each task's tests alongside its implementation and checking its task after a successful full test run. Indexed `semver/semver.js`, `debug/src/common.js`, and `ms/index.js` were consulted through CodeGraphContext. Indexed ms is 2.1.3.

## Test Evidence

- `go test ./...` from `target/`: passed after each task; the first T004 attempt failed because of a typo in the new test, corrected before its successful rerun.
- `go build ./...` from `target/`: passed.
- Tests cover each assigned case, numeric prerelease precedence, prerelease admission and negative elapsed rounding.
- T009–T016: `go test ./...` passed after each task; T010 initially exposed numeric debug-option coercion and a subsequent import error, both corrected and rerun. `go build ./...` passed after T016. Realpath tests use a temporary directory instead of the illustrative `/audit/desk`.
- T017–T022: `go test ./...` passed after each task. Existing `Lstat` already delegates to `os.Lstat`; indexed graceful-fs applies UID/GID adjustment rather than lstat retry on this platform.
- T023–T024: file/module resolution and the 93-entry correction-table test pass individually, but `go test ./...` fails at `TestResolveCore` on repeated runs. `go build ./...` passed. Added brace and string-bin tests, initially failing, then repaired. Additional tests for extglob, array-bin normalization and invalid gist paths each fail twice.
- Retry T018/T020/T021/T023/T024: the four previously failing tests now pass; added negated-extglob, gist-shortcut and core-version boundary cases. `go test ./...` and `go build ./...` both pass from `target/`. Indexed `is-core-module/core.json` was copied unchanged into `internal/npmmanifest/core-data.json` through CodeGraphContext.
- T025–T032: `go test ./...` passed after each function/test pair; final `go build ./...` passed. Indexed spdx-correct, validate-npm-package-license, normalize-package-data fixer and description extractor were read via CodeGraphContext.
- T025's corrected task note requires the complete 27-result `MIT` vector; the test now asserts it and exercises every ordered transform. `Apache-2.0` is a last-resort result rather than an `Apache` standalone transform; T026 verifies the corrector result.
- T033–T043: `go test ./...` passed during implementation; T036's first run encountered an import syntax error, repaired before rerun. A reader test additionally loads the complete realistic root manifest and checks normalized ID, optional overlay and author email. Indexed read-package-json, normalize-package-data, read-installed, util-extend, slide, dezalgo and once code was consulted through CodeGraphContext.
- T044–T051: scoped implementation initially failed compilation due to an unused import and passed after correction. Tests cover scoped debug, invalid scope, symlink identity, depth, inherited mismatch, peers, reachability, missing roots and self-reference. Paths use temporary fixtures.
- T041 now denotes coordinator completion and is covered in both completion orders; T042 tests the returned-slice copy. The corrected T044 scoped-discovery test retains `@team/.hidden`, as does the indexed library.
- T052–T063: `TestAssemble` resolves the zero-child fixture and compares the complete ordered one-record JSON notation in SPEC line 145. `TestRealisticRecords` creates the full realistic fixture, uses the real resolver and evidence collector, and compares all 12 complete ordered records against the SPEC, including CRLF and escaping.
- T064: `TestAssemble` verifies the complete specified desk record using the real evidence collector; `TestAssembleNoEvidenceRemainsUnknown` verifies missing evidence remains `UNKNOWN`. The former orphan package is absent from `go list ./...`.
- T057–T061: set tests now separately check nonnil/empty construction, missing and present lookup, replacement ordering and delete/reinsert ordering, matching the current task decomposition.
- T071: `TestInspectPropertyKeysAndNestedCycle` initially failed on the unquoted scoped key, then passed after the inspector fix; it also checks a normal key and nested circular value.
- T072: `TestRunF004` checks the exact ordered one-record handoff, regular-file ENOTDIR and null-layout TypeError. `TestRunOrderedDebugOptions` verifies both orderings. The existing production composition needed no replacement for this retry.
- T073: `TestExecutableF004` builds the target and constructs the complete realistic fixture. It checks full-fixture PID-qualified resolver event sites; zero-child exact realpath, structured `next`, RDS and quiet streams; scoped-key exact inspection with a separate real manifest; regular-file ENOTDIR and null-layout TypeError; and conflicting DEBUG color aliases in 10 child processes per run. `go test ./...`, `go test -race ./...`, `go build ./...`, and `go test ./cmd/license-checker -run '^TestExecutableF004$' -count=5` passed. The repeated test exercises precedence 50 times. No universal asynchronous trace is asserted.
- T066's corrected task note specifies a null root name argument, as does the indexed `read-installed` code; the test asserts that argument.

## Residual Risks

- Semver range edge behavior, especially the source's specialized comparator-whitespace scanner and uncommon malformed or oversized ranges, has not been exhaustively verified; expand tests and implementation when subsequent resolver tasks exercise these cases.
- Debug namespace patterns use Go regexp rather than a full JavaScript regexp engine; uncommon JS-only regular expressions are not covered.
- Diagnostic formatting reuses the existing console formatter; native inspection of arbitrary objects and circular references, additional Node format specifiers, and 256-color debug output are not fully implemented or verified. The exact provided no-color and RDS/realpath examples pass, but full WP05 trace fidelity remains open.
- Enhanced JSON error context for non-ASCII and unusual malformed JSON depends on the existing JSON syntax-error baseline and has not been exhaustively verified against UTF-16 position and quoting behavior.
- The Go target has no Node runtime version; core-module recognition selects Node 20.0.0 as a compatibility baseline. Version-dependent names may differ if a different source runtime is assumed.
- Glob, manifest-extra and hosted helpers now cover the reported failures, but nested/extreme minimatch patterns, asynchronous enumeration/error behavior, and hosted URL escaping and host-specific cases have not been exhaustively verified.
- Correction table sorting uses Go lexical comparison rather than JavaScript locale collation; equal-length ordering across punctuation/case needs independent verification.
- Repository handling for non-shortcut hosted representations and non-string exceptional cases, Unicode whitespace/regex edge behavior, and complete correction-vector coverage need further verification.
- T033–T036 reader/normalization coverage does not yet establish complete parity for unusual dependency arrays, hosted representations, warning-only typo paths, reader cache behavior or filesystem completion order.
- T040–T042 provide thread-safe string completion-order accumulation; multi-result/error accumulation and dezalgo timing still need integration and verification with scoped discovery and resolver jobs. No schedule or alias-winner parity is claimed.
- The loader uses goroutine completion and a realpath cache, but exact Node callback scheduling, first-ready alias arbitration and full diagnostic interleaving are not proven. `ReadScoped` currently performs scope reads synchronously. Added resolver events use a bounded Go graph representation; debug call counts/order and V8's exact circular-reference labels are not fully reproduced.
- Array and string custom-schema property enumeration, including UTF-16 indices, has not been exhaustively verified. The injected manifest reader uses the supplied read operation but extras still use host paths, so virtual filesystem extras are not fully modeled.
- Prior F-003 NOTICE race and F-002 ELOOP risks remain. F-005 selection, F-006 policy and F-007 reports are not part of this milestone.

## Traceability

- `version.go` / `version_test.go`: T001–T003, WP01, FR-008 and Algorithm Fidelity 6.
- `range.go` / `range_test.go`: T004–T006, WP02–03, FR-008/011.
- `namespace.go` and `elapsed.go` with tests: T007–T008, WP04, FR-012.
- `loggers.go` and `loggers_test.go`: T009–T013, WP05, FR-012.
- `document.go` and `document_test.go`: T014–T015, WP06, FR-011 and Algorithm Fidelity 5.
- `localfs/os.go` and `os_test.go`: T016, WP06, FR-008.
- `localfs/os_test.go`: T017, WP06, FR-008/011.
- `npmmanifest/glob.go`, `extras.go`, `hosted.go` and tests: T018–T022, WP07–08.
- `npmmanifest/resolve.go` and tests: T023, WP08; `spdx/correction_data.go` and test: T024, WP08a.
- `spdx/correction_data.go`, `correct.go` and tests: T025–T026, WP08a–b.
- `npmmanifest/license.go`, `scalars.go`, `structural.go` and tests: T027–T032, WP08c–10 and FR-004/008/011.
- `npmmanifest/structural.go`, `normalize.go`, `reader.go` and tests: T033–T036, WP10–11, FR-008/011.
- `installed/options.go`, `node.go`, `coordinator.go` and tests: T037–T043, WP12, FR-008.
- `installed/scoped.go`, `load.go`, `reconcile.go`, `reachability.go`, `resolver.go` and tests: T044–T051, WP13–16, FR-001/008/011/012.
- `records/include.go`, `metadata.go`, `custom.go`, `evidence.go`, `set.go`, `flatten.go`, `assemble.go` and tests: T052–T063, WP17–19, FR-002–006/009.
- `records/assemble.go`, real collector and assembler tests: T064, WP20 and FR-006.
- `installed/debug.go`, resolver event sites, `console/format.go`, `diag/loggers.go`, `cli.Invocation`, process adapter and associated tests: T065–T071, FR-012.
- `cmd/license-checker/main.go`, `main_test.go`, `cli.Result`, and injected filesystem seams in `installed`/`npmmanifest`: T072, WP20, FR-001/009/011/012.
- `cmd/license-checker/main_test.go` executable fixture and child-process assertions: T073, WP20 and FR-009/011/012.
