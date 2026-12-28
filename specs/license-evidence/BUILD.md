# Build: License evidence

## Implementation Scope

T001–T026: CLI composition, collector, candidate processing, parser, classifier and evidence leaves in addition to pinned SPDX membership/data, OS directory/existence/lstat adapters, JS indexOf, and typed filesystem/type diagnostics. Changes are under `target/internal/{spdx,localfs,jsvalue,evidence}`; `target/cmd/license-checker/main.go` binds the real collector at the normal-scan handoff and `internal/cli` exposes the typed method.

## Build Steps

Implemented the eight ordered foundation tasks and updated their task checkboxes; the remaining tasks are for subsequent batches. Indexed SPDX dependency JSON was consulted through CodeGraphContext; complete tables were copied mechanically from the frozen analysis snapshot and checked against the pinned checksums.

## Test Evidence

Added membership and snapshot checksum tests, temporary-directory and symlink tests, indexOf tests including UTF-16 offsets, and error wording/cause tests. Ran `go test ./...` from `target/` once after each task: all passed. Ran `go build ./...` once after T008: passed. Tests and implementations were written in the same edit before each run; no separate red-phase run was performed.

## Residual Risks

Full F-004 resolver semantics remain downstream; the normal-scan path now discovers real packages and emits no report. The nine specified failure boundaries are covered by T040. JS array/object identity beyond the explicitly assigned indexOf examples is not established by these tests. The previously documented F-002 ELOOP mapping risk remains.

## Traceability

T001–T002: SPEC FR-001 and architecture SPDX snapshot; T003–T005: FR-004/009/010 filesystem primitives; T006: FR-009 and algorithm step 5; T007–T008: FR-009 failure output contract. WP01 and WP04 remain open until all related implementation and verification are complete.


### T009–T016 batch

- Ported scanner and parser from indexed `spdx-expression-parse` 3.0.1 `scan.js`, `parse.js`, and `index.js` via CodeGraphContext, retaining scanner offset and parser null-token defects. Added classifier and filename/notice/path leaf functions from FR-001/003/005/007.
- Added scanner, parser, classification, candidate, notice and path tests. Parser checks all 734 pinned IDs and all 66 active exceptions; classification checks the CC0, precedence, failure and SPDX examples.
- Ran `go test ./...` after each task; T012 initially failed the `(  )` null-token check, then passed after correcting the parser fallback. Final `go build ./...` passed. Tests were written in the same edit before implementations; separate red-phase runs were not performed.
- T009–T012 trace to WP05/WP06; T013 to WP07; T014 to WP02; T015 to WP10; T016 to WP09/WP10. The subsequent batches verify the collector fixture and the executable handoff. Go regexp whitespace and UTF-16 corner cases beyond the provided vectors remain a compatibility risk.


### T017–T024 batch

- Implemented conditional reclassification, README fallback, manifest selection, notice processing, text/copyright transforms, candidate processing and the real single-package collector. Introduced an injectable filesystem and `Input` with normalized package, root, relative/CSV/custom flags and inclusion predicate.
- Added tests for the task vectors, both path modes, skipped first candidate/symlink, empty-content rereads, filesystem failures, twelve independently supplied normalized fixture rows (including exact d text, copyright, and paths), and synthetic abbrev. Ran `go test ./...` after each task, and `go test -race ./...` and `go build ./cmd/license-checker` after T024; all final runs passed. Tests were written alongside implementations; separate red-phase runs were not performed. T022's first test run failed before its fix.
- T017/T023 trace to WP09, T018–T019 to WP08, T020 to WP10, T021–T022 to WP03 and T024 to WP11; all map to SPEC FR-002–010. The subsequent batch implements command wiring and executable checks.
- **SPEC contradiction:** T022 explicitly expects synthetic `Copyright ... Contributors\n` to yield no final period, whereas SPEC algorithm step 9 says replace every LF with `. ` before trimming, which would produce a final period. The implementation trims the selected paragraph before replacing interior newlines to satisfy the explicit task/TC-042 fixture. This is a known parity risk; no source application was consulted or run.


### T025–T026 batch

- Bound `evidence.Collector{FS: localfs.OS{}}.Collect` into `cli.Result` after the real custom-layout loader. Terminal dispatch returns before the collector factory; an injected factory verifies that no collector is constructed on help. No production dummy manifest, scan, or report was introduced.
- `TestRunBindsEvidenceCollector` exercises the bound collector on the real fixture d files and asserts the exact classification, two relative paths, license bytes and copyright. Its initial test-first run failed to compile because the handoff did not yet exist; after implementation `go test ./...` passed.
- `TestEvidenceExecutable` builds and runs the target against the real temporary d fixture and six-field layout: normal handoff produced empty stdout/stderr and status 0; `-vh --failOn MIT --onlyAllow ISC` produced the exact F-001 help stderr, empty stdout, and status 0. `go test ./...` and `go build ./...` passed from `target/`.
- Traceability: T025/T026 implement WP12, architecture composition stage 3, SPEC realistic fixture and F-001 early dispatch. Full CLI error reachability still depends on the F-004 traversal and is not claimed here.

### Gate repair: T001, T009, T012, T013, T015, T016, T030, T031

- Added direct tests for `decodeIDs`, `readFailure`, parser `token`, `op`, `binary`, and `and`; all existing helper implementations passed without code changes. Corrected the twelve-row collector fixture: b/c use plural `licenses`, b retains `name:"ignore"`, and f has `private:true` with singular MIT.
- Added `internal/evidencescan/manifest.go` and tests: ordered JSON manifest fields remain typed and unclassified, actual package path is assigned, existing README values are preserved, and a discovered README or missing-data placeholder is provided. A directory or its `package.json` path is accepted. README discovery/read failure leaves the placeholder for the evidence stage's own fallback/error handling.
- Ran `go test ./...` after each assigned task; all final runs passed. T031 was tested first and initially failed to compile because the reader was absent; after implementation the test passed. T030 also passed `go test -race ./...` and `go build -o /dev/null ./cmd/license-checker`; final `go build ./...` passed. No source was run.
- Traceability: T001 → WP01, T009 → WP04/WP08, T012/T013/T015/T016 → WP06, T030 → WP11 and T031 → the real-manifest prerequisite of WP12. The subsequent batch wires the reader to discovery and CLI; The subsequent T040 batch verifies the specified failure boundaries. Full F-004 manifest normalization, malformed-manifest compatibility, and CLI failure reachability are not claimed by this bounded prerequisite. Existing F-002 ELOOP and copyright-spec contradiction risks remain.


### Gate repair: T032–T039

- Implemented ordered package-directory discovery, including scoped/nested packages and realpath alias/cycle deduplication; added `localfs.OS.Realpath` for real filesystem identity. Filesystems without a realpath adapter skip symlink entries rather than follow unidentifiable cycles. Discovery is a bounded prerequisite, not the complete F-004 resolver.
- Added invocation-derived evidence input and ordered schema defaults; `CollectDiscovered` reads actual package manifests, binds actual normalized paths and invokes the real collector on each discovered package. The command now dispatches, loads layout, constructs the real collector and runs discovery; compatible fatal diagnostics are emitted on stderr with status 1. Early terminal dispatch does not construct the collector or discover packages. No reports or fake production manifests are generated.
- Tests cover scoped/nested discovery, empty root and cyclic/alias symlinks, layout options and unsuppressed NOTICE, ordered defaults, two actual malformed-license failures, twelve real discovered package manifests, direct collector fixture d, real run fatal output and subprocess version/help. `go test ./...` passed after each task and after the realpath extension; `go build ./...` passed after T039. Tests and implementations were written in the same edit before their green runs; no separate red-phase run was made in this batch.
- T032 → discovery prerequisite, T033–T034 → FR-005–007 and evidence projection, T035 → real manifest/collector flow, T036–T039 → WP12 composition and SPEC failure boundary. The subsequent T040 batch verifies all nine failure/stream cases. Full npm resolver/normalization parity and diagnostics for other discovery/manifest failures remain downstream; unknown Go errors are not printed as user diagnostics. Prior F-002 ELOOP and copyright-spec contradiction risks remain.


### Gate repair: T040

- Extended `TestEvidenceExecutable` to build the actual Go executable and run the complete twelve-package fixture, the six-field layout and the four separately mutated manifest failures. All four assert exact stderr, empty stdout and status 1; success asserts both streams empty and status 0. Existing help output is retained.
- Exercised the other five exact `/audit/desk` diagnostics through `runWithCollector` and the real collector, using an injected filesystem that translates those paths onto real fixture files and injects only the specified failures. The README directory is a real directory, not a fake collector. Also executed real unprivileged chmod-denied README and LICENSE subprocess checks; both passed on this host.
- Initial tests exposed case-insensitive macOS fixture filename collision and `/var` versus `/private/var` cwd canonicalization; fixture setup and expected actual canonical paths were corrected. No production code change was required. Final commands from `target/`: `go test ./...`, `go test -race ./...`, `go build -o /dev/null ./cmd/license-checker`, and `go test ./cmd/license-checker -run '^TestEvidenceExecutable$' -v`: all passed, including both real permission checks. No source was run.
- Traceability: T040 → SPEC failure output contract and PLAN WP12. Full F-004 resolver/normalization parity, prior F-002 ELOOP behavior and the documented copyright-spec contradiction remain risks; these results do not claim those broader contracts.

### Gate retry: T007, T012, T016, T020, T041

- Added direct tests for `localfs.OS.Realpath` (symlink and ENOENT) and `jsTrim` (BOM/ECMAScript whitespace, preserved internal whitespace, and U+0085). T016 refactors the parser atom to invoke an injected nested-expression callback; `Parse` binds the real expression parser so no production placeholder is selected. T020 adds direct nested production parsing and specified null-token checks; existing all-identifier/all-exception tests remain green.
- Ran `go test ./...` after each completed task and `go build ./...` after T020: passed. Test and code changes for T016 were made together, including the production binding to keep earlier tests green; no separate red-phase run was made.
- **T041 blocked:** an independently witnessed real subprocess NOTICE disappearance was not established. On this Darwin host uid 501, `/usr/bin/fs_usage -w -f filesystem` reports that it must run as root; `dtrace` reports additional privileges required; `/dev/auditpipe` is root-only; Darwin kqueue `EVFILT_VNODE` does not expose a file-open event. No production flag or replacement executable was introduced, and the existing injected boundary test is not claimed as proof of the subprocess race. A privileged OS open-event observer is needed to attempt the bounded race and verify its schedule.
- Traceability: T007 → discovery realpath alias resolution, T012 → FR-006 trim, T016/T020 → FR-001 parser grammar and error behavior; T041 → SPEC NOTICE disappearance and PLAN validation. Existing F-002 ELOOP and copyright-spec contradiction risks remain.
