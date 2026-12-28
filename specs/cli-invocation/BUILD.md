# Build Evidence — CLI invocation

## Implementation Scope

- T001–T008: `target/go.mod` and `target/internal/jsvalue/{value,object}.go`, with adjacent tests. Provides distinct values, insertion-preserving object mutation and JavaScript-style indexed key ordering, truthiness and basic string coercion (WP01; architecture §3; FR-003/004/006).
- This assigned slice does not include CLI wiring; that is T031 and remains unfinished.

## Build Steps

1. Created module and value kinds/constructors with import and kind tests.
2. Added ordered object set, get, delete and keys in task order, testing each.
3. Added truthiness and string coercion with task examples.

## Test Evidence

- `go test ./...` from `target/` passed after each task pair (T001/T002 share their explicit test dependency). Tests cover all T001–T008 examples.
- `go build ./...` from `target/` passed after T008.
- No source application was read or run. No reimplemented third-party dependency is involved in these tasks.

## Residual Risks

- T009–T032 and CLI end-to-end fixture validation remain for later assignments.
- Numeric string coercion uses Go fixed-point formatting; full JavaScript number-to-string exponent formatting is not established by T008's examples and may need extension when later tasks require it.
- Test and implementation were written in the same edit as required; no separate red-state test run was performed.

## Traceability

- T001–T002: module and distinct constructors → PLAN technical context and WP01, architecture §3.
- T003–T006: object ordering → WP01 and architecture §3.
- T007–T008: truthiness/coercion → WP01 and SPEC FR-003/004/006.

## T009–T016 implementation and evidence

- Implemented `internal/termstyle/{flags,capability,state,style}.go` and `internal/cli/lookup.go`, with adjacent tests. These cover PLAN WP02–WP04, FR-003/010, capability ordering, per-stream state, ANSI reopen/newlines, abbrev and shorthand selection. No CLI composition is claimed.
- Read indexed `has-flag/index.js`, `supports-color/index.js`, `chalk/index.js`, `ansi-styles/index.js`, `abbrev/abbrev.js`, and `nopt/lib/nopt.js` via CodeGraphContext; no source application was read or executed. Static ANSI pairs are attributed in code. The architecture excludes dynamic color conversions as unreached.
- Ran `go test ./...` from `target/` after each task: all passed; also tested iTerm numeric-prefix parsing and CRLF styling. Ran `go build ./...` successfully. Tests and implementations were written in the same edit; a separate red-state run was not performed.
- **T016 contradiction:** the indexed nopt `resolveShort` returns null for both `--summ` and exact `--summary`; the outer parse loop separately resolves the former. Re-read indexed `nopt/lib/nopt.js` and retained that result in the unit test and implementation as required by the source-library rule, rather than the T016 example that attributes expansion to the helper. T024 must perform the subsequent abbreviation lookup.
- The complete realistic fixture cannot yet be run: the parser and executable are T024/T030/T031, outside this assignment. Fixture comparison remains a later integration verification, not evidence of parity here. UTF-16 lexical handling of non-ASCII abbreviation names is not established by these ASCII option examples; future extensions should account for it if required.

## T017–T024 initial implementation and evidence (superseded by retry below)

- Restored the two WP02/WP03 checklist entries in frozen `PLAN.md` to their state before the preceding assignment. No other plan or specification edits were made.
- Added `internal/cli/home.go`, `debug.go`, `validate.go`, `parse.go`, `internal/console/{format,console}.go` and corresponding tests. T017–T019 and T021 are checked. T020 and T022–T024 have partial implementations and are explicitly blocked in `TASKS.md` because their complete diagnostic/event acceptance is not implemented.
- Consulted indexed `osenv/osenv.js`, `os-homedir/index.js`, and `nopt/lib/nopt.js` via CodeGraphContext. The home constructor receives an injected native-home provider and memoizes its result. No source application was read or run.
- `go test ./...` from `target/` passed after each implementation and after additional raw argv metadata testing; one intermediate cleaning test accidentally used the known `unknown` flag as an unknown key and was corrected to `mystery`. `go build ./...` passed. Tests and implementations were written in the same edit; no separate red-state test runs were performed.
- Traceability: T017–T018 → WP04/FR-003, T019–T021 → WP05/FR-009, T022–T023 → WP06/FR-003/009, T024 → WP07/FR-001–003/009/011.

### Initial residual risks (see retry resolution below)

- Console inspection is partial; it cannot yet render the selected native help diagnostic, function values or path module objects. Formatting and parsing diagnostic calls are not wired; the selected help trace is unverified.
- Validation and cleaning cover the task's value examples, not the complete nopt contract or diagnostic ordering. Object-descriptor identity, numeric coercion edge cases, and absence of emitted events remain unresolved.
- `ParseRaw` covers tested token examples and enumerable argv metadata; it lacks debug events and non-enumerable `argv.toString`. It is not a complete nopt port and the realistic fixture has not been compared end-to-end. Treat it as incomplete until T024's blocker is resolved.


## T020 / T022–T024 retry

### Implementation scope and traceability

- Extended `internal/jsvalue` with function/path diagnostic values and non-enumerable properties; added selected POSIX path inspection, nested function/string formatting, and JSON substitutions to `internal/console`. The complete selected SPEC debug help trace now matches byte-for-byte, including the initial ordered map and path objects (T020, WP05, FR-009).
- Ported reachable validator and cleaning event sequence, values and deletion/array handling into `internal/cli/validate.go`; revised raw token parsing to emit ordered events and preserve metadata and non-enumerable `argv.toString` (T022–T024; WP06/07, FR-001–003/009/011). Corrected option-shaped string handling against indexed nopt.
- Re-read indexed `node_modules/nopt/lib/nopt.js` via CodeGraphContext. No source application was read or run. Prior blocked notes for these four tasks were removed after retry.

### Test evidence

- `go test ./...` passed after each iterative edit. Added exact SPEC help-debug baseline test, structured validation and cleaning ordering tests, shorthand/unknown debug events, realistic raw fixture key/value checks, argv metadata/toString, nested path/function inspection and JSON escaping. `go test -race ./...` and `go build ./...` passed.
- Existing SPEC realistic fixture is checked at the raw parser boundary; defaulting and full fixture output require T025/T026/T030 and have not yet been compared end-to-end. T031/T032 own executable verification. No source-generated golden was used; the exact trace is transcribed from the frozen SPEC.

### Residual risks

- Native console inspection beyond the selected SPEC trace (including wrapping of other large diagnostic objects and host-dependent path rendering) is not demonstrated byte-for-byte. The specification provides no full realistic enabled-debug byte trace; event semantics and selected help trace are tested instead.
- Full defaulted realistic fixture and runnable CLI remain for subsequent tasks, not this retry. Existing numeric string-coercion limitations in `jsvalue` remain relevant to uncommon values.

## T025–T032 executable milestone

### Implementation scope

- `internal/cli/{parse,defaults,help,dispatch}.go` and tests implement the clean boundary, ordered defaults and named downstream option accessors, help bytes, policy warnings, early dispatch and capability-preserving parser composition (FR-001/004–006/010; WP07–WP10). Unlimited direct depth is `math.Inf(1)`; finite direct depth is zero.
- `cmd/license-checker/main.go` wires actual argv, cwd, environment, home, per-descriptor TTY, independent `termstyle.State`, parsing, stderr diagnostics and dispatch. `run` returns the real normalized options when nonterminal; it does not fabricate a scan or report. Darwin TTY uses `TIOCGETA` ioctl (`tty_darwin.go`); Linux ioctl support is also present for tests on that host.

### Build steps and test evidence

- Implemented tasks T025–T032 in order, updating each task checkbox. Added tests for clean ordering, defaults and accessors, exact help, dispatch precedence and warnings, realistic parse/cached color, run handoff and real process examples. Test and implementation were written in the same edit; no separate red-state runs were performed.
- `go test ./...` passed after each task; `go test -race ./...` and `go build ./cmd/license-checker` passed. `TestExecutableExamples` builds the actual executable and runs it against a temporary fixture containing package and layout JSON; it checks the exact help, version, conflict, and enabled-debug streams and exit codes. The build-generated root binary was removed afterwards.
- Resolved T032 logical argv without production changes: `exec.Command` launches the absolute built binary while setting its `Args[0]` to `license-checker`. The operating system therefore supplies that exact real `os.Args[0]`; the executable's production adapter still prepends `node` to actual `os.Args`. The debug process output matches the complete selected SPEC trace plus help byte-for-byte.
- The realistic parse example is verified at the in-process handoff (ordered keys, path, color switches, infinite depth; no stdout/stderr), while executable early exits are verified byte-for-byte. The scan/report continuation and TC-001/TC-002 final scan behavior remain for F-004–F-007, as the frozen plan states.

### Residual risks

- No full realistic enabled-debug byte trace is specified beyond the selected help trace; previously recorded host-dependent inspection risks remain. Normal scan execution is deliberately not implemented by F-001.
- Frozen plans and specifications were not modified during this assignment; prior phase notes above describe historical states and are superseded where this section reports completion.
- Added a complete ordered handoff-value assertion with LF delimiters. Its newly added intermediate expectation was corrected from Go's `+Inf` to `Infinity` when JS number coercion was fixed, as required by SPEC FR-004 and the realistic parse baseline; all tests, race tests and the build passed again afterward. This is a boundary assertion, not a rendered scan report.

## F-001 gate repair: split tasks

### Implementation scope and traceability

- T003: verified existing `jsvalue.NewObject` with a dedicated test proving a non-nil object with zero entries and hidden properties (WP01; architecture §3).
- T020a/T031: added `internal/localfs.OS.Getwd` and wired `main` through it; preserved actual process argv, home, environment, independent per-FD TTY detection and existing `run` wiring (WP10 and composition root).
- T030a/T032: added `makeRealisticFixture` and a JSON/readability test; reused it for executable examples and added a real-path handoff test that compares all ordered realistic options, including the actual layout path, and empty streams. The actual executable early exits and selected debug trace remain byte-for-byte assertions (SPEC realistic parse baseline, FR-005/009).

### Test evidence

- From `target/`, `go test ./...` passed after each task. `go test -race ./...` and `go build ./cmd/license-checker` passed after the final task. Process-level tests build and run only the Go target, never the source.
- The final combined shell command returned status 1 after all three Go commands succeeded because zsh reserves the variable name `status`; the generated binary was then removed in a separate successful command. This was a shell cleanup error, not a Go test or build failure.
- T003, T031 and T032 extend or verify existing implementations; their tests were added against already-existing functions. T020a and T030a had their tests and implementation written in the same edit, without a separate red-state run.

### Residual risks

- F-001 does not implement a scan or report. Full TC-001 and TC-002 scan behavior remains for the F-004–F-007 integration gate. The realistic enabled-debug trace beyond the selected help example is not specified byte-for-byte.
- Re-ran the complete final chain as `go test ./... && go test -race ./... && go build ./cmd/license-checker && rm -f license-checker`; the chain exited 0.

## F-001 gate repair: T035–T042

### Implementation scope and traceability

- Independently tested the existing `option`, `optionString`, `Start`, `JSON`, `CSV`, `Markdown`, `Summary` and `Production` implementations in `target/internal/cli/defaults.go`; no production code changes were needed. Separate tests were added in `defaults_test.go` for each task, covering WP08 and architecture input propagation. Boolean accessor tests also check false values.
- Existing implementations predate this repair, so these verification tests were run against already-implemented functions rather than a red test before implementation.

### Build steps and test evidence

- Worked T035–T042 in order; after adding each independent test ran `go test ./...` from `target/` and checked off that task before the next. All eight runs passed, including earlier tests.
- Ran `go build ./...` from `target/` after the final task; it passed. No source system was run and no frozen plan or specification was modified.

### Residual risks

- Remaining unchecked split tasks T043 onward are outside this assignment; their individual coverage has not been claimed here. Full scan/report verification remains at the F-004–F-007 integration gate.

## F-001 gate repair: T043–T050

### Implementation scope and traceability

- Independently tested the existing `Development`, `UnknownOption`, `OnlyUnknown`, `RelativeLicensePath`, `ExcludePrivatePackages`, `Direct`, `Color` and `CustomFormat` accessors in `internal/cli/defaults.go` (WP08 and architecture input propagation). Added one test per accessor in `defaults_test.go`; boolean tests also cover false and direct depth covers infinity.
- These functions were implemented before this repair, so the new verification tests ran against existing implementations rather than first observing a failing test. No production code change was necessary.

### Build steps and test evidence

- Worked T043–T050 in order, running `go test ./...` from `target/` and checking off each task before starting the next. All eight runs passed, including earlier tests.
- `go build ./...` from `target/` passed after the final task. Frozen plans and specifications were not modified.

### Residual risks

- Remaining unchecked split tasks T051 onward are outside this assignment; their individual test coverage is not claimed here. Full scan/report verification remains at the F-004–F-007 integration gate.

## F-001 gate repair: T051–T058

### Implementation scope and traceability

- Independently tested the existing `CustomPath`, `Out`, `Files`, `Exclude`, `FailOn`, `OnlyAllow`, `Packages` and `ExcludePackages` accessors in `internal/cli/defaults.go` (WP08 and architecture input propagation). Added one test per accessor in `defaults_test.go`, covering its specified value and missing-key undefined result.
- These functions predate this repair, so the new verification tests ran against existing implementations rather than first observing a failing test. No production code change was necessary.

### Build steps and test evidence

- Worked T051–T058 in order, running `go test ./...` from `target/` and checking off each task before starting the next. All eight runs passed, including earlier tests.
- `go build ./...` from `target/` passed after the final task. Frozen plans and specifications were not modified.

### Residual risks

- Remaining unchecked split tasks T059 onward are outside this assignment; their individual test coverage is not claimed here. Full scan/report verification remains at the F-004–F-007 integration gate.

## F-001 gate repair: T059, T066, T069

### Implementation scope and traceability

- T059: added an independent test for the existing `CSVComponentPrefix` accessor, including its specified value and missing-key behavior (WP08, architecture input propagation). The implementation predated this repair, so no red-state test was observed.
- T066: rebuilt the test fixture from `ANALYSIS.md` § Realistic fixture (lines 231–268, SPEC [SA-06]): 18 exact file paths and byte contents, including CRLF license text, the empty `node_modules/e/LICENSE` directory, and no `node_modules/missing`. A separate recursive test compares all 18 paths and bytes and checks the empty directory and absence of the missing dependency.
- Corrected the existing minimal-fixture test and handoff test to expect `layout.json` alongside `desk`, not inside it. The new expectation follows SPEC's realistic baseline (`/audit/desk`, `/audit/layout.json`) and the T066 requirement, replacing the earlier T065 minimal-fixture location; production semantics were not changed.
- T069: existing executable-example tests now run against the complete fixture, asserting exact help, version, conflict and selected enabled-debug stderr, empty stdout and status. The actual built binary is launched with controlled real `Args[0]` as specified.

### Build steps and test evidence

- Completed T059, T066 and T069 in order. `go test ./...` passed after each added test/fixture edit; `go test -count=1 ./...`, `go test -race -count=1 ./...`, and `go build ./cmd/license-checker` all passed after the fixture repair. The generated binary was removed. Fixture test and implementation were written in the same edit, without a separate red-state run.
- No source system was run. Frozen plans and specifications were not modified.

### Residual risks

- The realistic enabled-debug byte trace beyond the selected help baseline is not specified. Full scan/report verification remains at the F-004–F-007 integration gate; this fixture and the executable tests do not fabricate or claim scan output.
