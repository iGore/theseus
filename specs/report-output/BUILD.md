# Build: Report output

## Implementation Scope

- T001–T008: ordered JSON serialization, CSV and Markdown helpers, treeify traversal, summary counts, key rewriting, and JSON report helper in `target/internal/jsvalue` and `target/internal/report`.
- Formatter selection, tree print, Chalk verification, collision integration, mkdirp, file copies, report writes and sink selection in `target/internal/report`, with filesystem primitives in `target/internal/localfs`.
- Report callback and CLI integration after selection and policy; report integration, deterministic filesystem fault and executable tests.
- Gate repair T013–T020: verified the existing filesystem adapter and mkdirp/error helpers with individual tests; no production implementation changes were needed.
- Gate repair T025–T026: added callback render/sink integration tests and real-filesystem race tests in a test-binary child; no production fault-injection interface or behavior was added.

## Build Steps

- Added serializer and report helpers in task order using existing ordered JS values, records, and cached terminal style; tree traversal follows indexed treeify 1.1.0 `treeify.js`.
- Added source-assertion-equivalent unit inputs and realistic SPEC JSON, tree and summary fixture checks.
- Added format dispatch and `Print`, exercised existing Chalk wrapping, then ported the synchronous mkdirp path from indexed `node_modules/mkdirp/index.js` and implemented byte-preserving sinks.
- Added callback diagnostics and render-before-sink dispatch, then bound the real callback into the CLI after policy and `selection.Deliver`.
- Reconciled earlier milestone tests with the report stage, retained diagnostic-only tests by directing reports to temporary files, and covered the remaining filesystem failure vectors through injectable filesystem operations.
- Reviewed the indexed `mkdirp/index.js` synchronous implementation through CodeGraphContext and verified the existing port's mkdir-first, ENOENT recursion and stat fallback behavior.
- Exercised empty Markdown file/stdout routing and formatter-before-sink failure through the existing callback, then tested the two post-existence source mutations with a test-only OS-delegating wrapper.

## Test Evidence

- Ran `go test ./...` from `target/` after each implementation pair; all passed. Ran it again after circular-array handling; all passed.
- Ran `go build ./...` from `target/`; passed.
- The complete JSON, tree, and summary raw strings decoded from SPEC match in `TestRealisticOutputs`. No source system was run.
- Earlier task numbering, T009–T016: `go test ./...` passed after each task; `go build ./...` passed at the end. Five complete realistic rendered strings match the decoded SPEC; CSV's input reflects the earlier CSV evidence transformation specified upstream.
- Copy tests check the realistic d/g bytes, ten ordered warnings, EISDIR partial progress, missing sources and mkdirp's original-error fallback. Scoped collision is checked through renderer and stdout sink.
- Under earlier task numbering, callback and integration tests passed including `-race` before CLI wiring.
- After the earlier CLI wiring task, `go test ./...` initially failed on prior CLI tests expecting empty output before report integration; repeated the suite with the same result. No previous test expectation was changed at that point. `go build ./...` passed.
- Focused `go test ./cmd/license-checker -run '^(TestReportExecutable|TestReportExecutableEmptyAndDirectory|TestReportCallbackWiring|TestRunPolicyPendingSuppression)$' -count=1` and `go test ./internal/report -count=1` passed. The target executable matched all five realistic format strings, copy bytes and warnings, shadowed-layout failure, directory-copy failure, occupied-parent failure and empty-scan output.
- Retry: `go test ./...`, `go test -race ./...`, and `go build ./...` from `target/` all passed after the CLI test reconciliation and fault-vector additions. The executable default-invocation exit-0 equivalent also passed. Permission and post-existence-check failures use deterministic injected faults; no source system was run.
- Updated milestone output expectations are required by SPEC Story 1 scenario 1 and complete realistic JSON/tree fixtures, the empty-report contract and Story 3 scenario 1. The single-desk JSON is derived from the SPEC fixture after selection. Debug-only tests retain their existing stream expectations by using an output file; their debug assertions remain intact.
- Gate repair: added `TestMkdirAdapter`, `TestStatAdapter`, `TestWriteFileAdapter`, `TestFSErrorString`, `TestFSErrorUnwrap`, `TestFSErrorMapping`, `TestMkdirpWithAdapter`, and `TestMkdirpRealAdapter`. Ran `go test ./...` after each task; all passed. Ran `go build ./...` after T020; passed. Existing executable tests exercised the complete realistic SPEC fixture during each full suite.
- T025–T026: `go test ./...` passed after each task; `go test -race ./...` and `go build ./...` passed at the end. `TestCopyRaceSubprocess` ran with an unprivileged effective UID (501 in this environment), proves the real source was initially readable, performs a real successful existence check, then removes the file or its read permission before the real `ReadFile`. Both child cases assert the specified complete stderr, empty stdout, exit 1, an existing empty copy base and source mutation. If the parent is root, the test attempts to drop the child's credentials and fails rather than silently accepting a privilege or permission precondition failure.
- These race cases use a re-executed **Go test binary**, with a test-only filesystem wrapper and the production callback/sink; they do not claim to inject a race into the stock executable. The stock executable was separately built and exercised against the ordinary realistic formats, copies, and specified non-race failures in `TestReportExecutable` and related executable tests.
- T027 capability probe: built the stock executable with `go build -gcflags='all=-N -l'`; LLDB resolved `main.main` but batch `run` did not complete within 25 seconds. A separate LLDB attach to that stock executable waiting on a real FIFO did not complete within 15 seconds. `/usr/sbin/DevToolsSecurity -status` reported developer mode disabled. Both debugger probes were terminated and their debugserver processes cleaned up. The current effective UID is 501, and an independent real-file permission check confirmed mode `000` produces EACCES for that identity.
- Neither T027 post-existence race case was executed at its required breakpoint: the above launch/attach probes establish no usable debugger stop. No `report_race_executable_test.go` or production hook was added, and the earlier test-binary child results are not stock-executable race evidence.

## Residual Risks

- Further source-test equivalents and edge coverage remain useful for T001–T008; realistic report and filesystem examples are covered at the boundaries described above, except for the stock-executable race verification below.
- T027 remains blocked by unavailable debugger launch/attach on this host. Developer mode is disabled; the observed timeouts do not by themselves establish that this setting is the sole cause. The stock-executable ENOENT and EACCES post-existence races remain unverified.
- Treeify callable shadowing and JS object prototype corner cases are not fully represented by existing value primitives. JS stringification of lone surrogate code units is limited by the existing Go string representation.
- Earlier risks remain: F-005 JS whitespace; F-004 NODE_DEBUG structured format/task-order; F-003 NOTICE race; F-002 ELOOP; Phase 1 debug traces.

## Traceability

- T001/T008 → SPEC output JSON and ordered field contract; architecture `jsvalue` compatibility.
- T002/T003 → SPEC output CSV/Markdown contracts; architecture report formatting.
- T004 → SPEC FR-003 and treeify dependency; T005/T006 → summary count and tree output contract.
- T007 → SPEC FR-007 rewrite gate and existing `termstyle.State.Wrap`.
- T009–T012 → SPEC FR-001/002/007 and scoped collision; existing Chalk implementation reused without changes.
- Current T013–T015 → SPEC FR-005/008/010: real OS mkdir, symlink-following stat and truncating writes.
- Current T016–T020 → SPEC FR-008/010 and WP08: typed filesystem error text, errno identity, recursive mkdirp and real adapter binding.
- Current T025/T026 → SPEC FR-001/004/005/008 and filesystem partial-progress vectors: callback routing and real-OS post-check failures in a test-binary subprocess.
- Current T027 → PLAN WP11 and SPEC filesystem failure vectors: stock-executable breakpoint verification remains blocked as described above.
- Subsequent report tasks → SPEC FR-004/005/006/008, Story 3 and filesystem examples: copy byte/ordering, callback continuation and fatal return, CLI integration and executable acceptance tests.
