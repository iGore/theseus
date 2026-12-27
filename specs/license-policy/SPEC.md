# Feature Specification: License Policy and Early Failure

**Created**: 2026-12-27  
**Status**: Draft  
**Input**: F-008 — License policy and early failure.

## Scope

Validate CLI policy combinations, issue comma warnings, and apply `failOn` or `onlyAllow` to the ordered F-007 selection before invoking the callback. F-002 owns parsing; F-007 owns normalization and filtering; F-009 and F-010 own report formatting and delivery. Help and version precede these gates and belong to F-001. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Reject forbidden licenses (Priority: P1)

An auditor stops a scan on the first exactly forbidden license. **Why this priority**: it enforces a deny policy. **Independent Test**: use the realistic fixture and `--failOn MIT`; compare the streams and exit below.

1. **Given** the realistic fixture and `--failOn MIT`, **When** policy runs, **Then** alpha's `MIT OR ISC` does not match but app's `MIT` does, and the complete failure is the failOn example below. [SA-003]
2. **Given** selected `{"a@1":{"licenses":["MIT","ISC"]},"b@1":{"licenses":"MIT"}}` and `failOn:"MIT"`, **When** policy runs, **Then** the array does not match, `b@1` triggers `Found license defined by the --failOn flag: "MIT". Exiting.\n` on stderr, stdout is empty, and exit is 1. [SA-002]
3. **Given** selected `{"a@1":{"licenses":"ISC"}}` and `failOn:" MIT ; ; ISC "`, **When** policy runs, **Then** stderr is `Found license defined by the --failOn flag: "ISC". Exiting.\n`, stdout is empty and exit is 1. [SA-002]

### User Story 2 - Permit specified licenses (Priority: P2)

An auditor stops on the first license that has no allowed match. **Why this priority**: an allow policy complements denial. **Independent Test**: use the realistic fixture and `--onlyAllow MIT`; compare its complete diagnostic below.

1. **Given** the realistic fixture, **When** `--onlyAllow MIT` is applied, **Then** alpha, app, and beta pass, deep fails, stdout is empty, and stderr and exit match the onlyAllow example below. [SA-003]
2. **Given** `{"a@1":{"licenses":["MIT","ISC"]}}`, **When** `onlyAllow:"MIT"` is applied, **Then** the record passes unchanged; with `onlyAllow:"IT"` it fails with stderr `Package "a@1" is licensed under "MIT,ISC" which is not permitted by the --onlyAllow flag. Exiting.\n`, empty stdout and exit 1. [SA-002]
3. **Given** `{"a@1":{"licenses":"MIT OR ISC"}}`, **When** `onlyAllow:"IT"` is applied, **Then** it passes unchanged because `IT` is a substring; `onlyAllow:"BSD"` instead fails with stderr `Package "a@1" is licensed under "MIT OR ISC" which is not permitted by the --onlyAllow flag. Exiting.\n`, empty stdout and exit 1. [SA-002]

### User Story 3 - Validate policy invocation (Priority: P3)

A user receives immediate feedback about conflicting flags or comma-separated values. **Why this priority**: this prevents misconfiguration before report generation. **Independent Test**: invoke the controlled examples below without relying on scan contents.

1. **Given** `--failOn MIT --onlyAllow ISC`, **When** invoked without help or version, **Then** the conflict example below exits 1 before scanning. [SA-002]
2. **Given** the realistic fixture, **When** `--failOn 'MIT,ISC'` is invoked with JSON and `--packages app@1.0.0`, **Then** it warns, treats the comma as part of one token, and produces the complete warning/pass example below. [SA-002] [SA-003]
3. **Given** the realistic fixture, **When** `--onlyAllow 'MIT,ISC'` is invoked, **Then** it warns and fails on alpha, with the exact two stderr lines below. [SA-002] [SA-003]
4. **Given** both flags truthy and help or version also requested, **When** invoked, **Then** F-001's help/version branch wins and no policy diagnostic is emitted. [SA-002]
5. **Given** a successful direct `init` scan selecting `{"a@1":{"licenses":"MIT"}}`, **When** both `onlyAllow:"MIT"` and `failOn:"MIT"` are supplied, **Then** stderr is `Found license defined by the --failOn flag: "MIT". Exiting.\n`, stdout is empty, exit is 1, and no callback runs. [SA-002]
6. **Given** the same selected record, **When** direct `init` is supplied `onlyAllow:" ; "`, **Then** it invokes `(null,{"a@1":{"licenses":"MIT"}})` with empty stdout and stderr and no exit; **When** supplied `onlyAllow:"ISC"` instead, **Then** it exits 1 with the exact onlyAllow diagnostic in the derived empty-list examples. [SA-002]
7. **Given** direct `init` with `failOn:42` and no exception handler, **When** it tokenizes policy before resolving, **Then** it throws TypeError, never calls the resolver or callback, and the process exits 1 with empty stdout and the native diagnostic described below. [SA-002]

### Edge Cases

- A truthy string containing only semicolons and whitespace becomes an empty list: `failOn:" ; "` and `onlyAllow:" ; "` both run no policy; absent or empty-string options also run no policy. A nonempty allow list rejects a record with no match. [SA-002]
- Policy runs after selection: excluded packages cannot violate it. Empty selected maps pass without a new error, though an existing F-007 error still reaches the callback. [SA-002]
- A direct library caller can supply both options: `failOn` overwrites `onlyAllow`, unlike the CLI preflight. With `{onlyAllow:"MIT",failOn:"MIT"}` and record `MIT`, it exits 1; with `{onlyAllow:"ISC",failOn:" ; "}`, neither policy runs and the callback succeeds. [SA-002]
- A truthy non-string chosen direct policy value such as `failOn:42` throws at `.split` before the resolver is called; no callback is invoked. [SA-002]
- Tests TC-001–TC-009 below are requirements on their historical inputs and assertions, with the explicitly stated fixture limitations. [SA-004]

## Requirements

### Functional Requirements

- **FR-001**: The CLI MUST check truthy `failOn` and `onlyAllow` together after help/version and before scanning; on conflict emit the exact conflict diagnostic and terminate 1, without warning or report. `failOn:"",onlyAllow:"MIT"` is not a conflict. [SA-002]
- **FR-002**: For a truthy chosen CLI policy argument containing `,`, MUST emit exactly the warning below on stderr and continue; absence of a comma emits no warning. Do not split on commas. [SA-002]
- **FR-003**: Before calling the resolver, MUST initialize both policy lists empty, select truthy `onlyAllow`, then independently overwrite that choice with truthy `failOn`; split only the selected value on `;`, trim each token and discard empty tokens. Falsy options or an empty token list activate no policy. `"; MIT ; ; ISC "` becomes `["MIT","ISC"]`; `"MIT,ISC"` becomes `["MIT,ISC"]`. A truthy non-string selected value without a callable `.split` MUST throw a TypeError before the resolver or callback. [SA-002]
- **FR-004**: MUST process records in F-007 order; `failOn` uses strict equality between an entire license value and a token, not array membership or substring matching. First match terminates 1 with the exact diagnostic, no callback or report. `"MIT"` matches `"MIT"`; `"MIT OR ISC"` and `["MIT"]` do not. [SA-002]
- **FR-005**: `onlyAllow` MUST permit a record if any token has `licenses.indexOf(token) !== -1`, using JavaScript string substring or array exact-element semantics; otherwise terminate 1 on the first violation with the exact diagnostic. `"MIT OR ISC"` contains `"IT"` but `["MIT","ISC"]` does not contain element `"IT"`. No SPDX satisfaction is used. [SA-002]
- **FR-006**: On no violation MUST pass `(err || null, restricted)` to the callback, preserving the selected map, its fields and order, and any truthy F-007 error; a truthy error is also sent to the debug sink. For `err:null` and `{"a@1":{"licenses":"MIT"}}` with `onlyAllow:"MIT"`, callback receives `(null,{"a@1":{"licenses":"MIT"}})`. [SA-002]
- **FR-007**: MUST preserve all source assertions TC-001–TC-009 under their stated historical inputs, without treating the stubbed `process.exit` as an actual process termination. [SA-004]

### Output Contract

Policy success emits no policy-owned stdout, stderr, file, header, indentation, or newline; it passes the F-007 map through unchanged. Its ordered keys are JS UTF-16 lexical selection order; full field order and conditional presence are the F-007 output contract in `specs/record-selection/SPEC.md` § Output Contract. The policy does not alter sentinels `UNKNOWN` or `UNLICENSED`, arrays, fields, or ordering. Report output is subsequently owned by F-009/F-010. [SA-002]

Policy failure emits no report or callback: stdout `""`; stderr is exactly one of these UTF-8 lines with a single trailing LF; exit `1`: [SA-002]

```text
--failOn and --onlyAllow can not be used at the same time. Choose one or the other.
Found license defined by the --failOn flag: "<licenses>". Exiting.
Package "<item>" is licensed under "<licenses>" which is not permitted by the --onlyAllow flag. Exiting.
```

`<item>` is the selected key, `<licenses>` is JS string coercion of the whole license value, including comma-joining arrays. Literal quotes are not escaped by these templates. A prior warning, if applicable, precedes the failure line:

```text
Warning: As of v17 the --<flag> argument takes semicolons as delimeters instead of commas (some license names can contain commas)
```

`<flag>` is exactly `failOn` or `onlyAllow`; the spelling `delimeters` is intentional. Each line ends LF. Preflight conflict occurs before this warning. [SA-002]

### Algorithm Fidelity

Execute this complete ordered table using JavaScript truthiness, strict equality, `String.prototype.indexOf`, `Array.prototype.indexOf`, `split`, `trim`, and interpolation coercion; no SPDX parser or correction dependency participates in policy matching. Tokenization precedes the resolver; enforcement follows F-007 selection. [SA-002]

| Order | Condition | Action / fallback |
|---|---|---|
| 1 | CLI help or version | Exit via F-001, before policy checks. Otherwise continue. |
| 2 | CLI `failOn` and `onlyAllow` both truthy | Emit conflict and exit 1; otherwise continue. |
| 3 | Chosen truthy CLI policy text contains `,` | Emit its warning once; otherwise no warning. Continue either way. |
| 4 | Direct `init` policy selection | Start both token arrays empty. If `onlyAllow` is truthy choose it and its array; independently, if `failOn` is truthy overwrite the choice with it and its array. CLI rejects collision at step 2. If neither is truthy, leave both arrays empty. |
| 5 | Chosen policy | Before resolver call, split chosen value on `;`, trim each part, push nonempty strings into its array. Commas remain literal. A chosen truthy value without a callable `.split` throws TypeError before resolver. An empty resulting array activates no policy, without reverting to an overwritten choice. |
| 6 | After selection, visit each selected record in order, nonempty `failOn` array | If any token is strictly equal to the entire `.licenses` value, emit failOn error and exit 1; otherwise visit next. An array is not strictly equal to a string token. |
| 7 | After selection, visit each selected record in order, nonempty `onlyAllow` array | If any token occurs according to `.licenses.indexOf(token) !== -1`, visit next; otherwise emit onlyAllow error and exit 1. An empty token array skips this branch. |
| 8 | No violation, including no records | Debug-log a truthy error and invoke callback with `(err || null, restricted)`. |

**Derived collision examples:** for a successful scan selecting `{"a@1":{"licenses":"MIT"}}`, direct `init` with `onlyAllow:"MIT",failOn:"MIT"` emits stderr `"Found license defined by the --failOn flag: \"MIT\". Exiting.\n"`, stdout `""`, exits 1 and never invokes the callback; CLI with both instead emits the conflict diagnostic and exits 1 before scanning. Direct `init` with `onlyAllow:"ISC",failOn:" ; "` emits stdout `""`, stderr `""`, invokes `(null,{"a@1":{"licenses":"MIT"}})` and does not exit; it does not fall back to the allow list. [SA-002]

**Derived empty-list examples:** on the same scan, direct `init` with `onlyAllow:" ; "` emits stdout `""`, stderr `""`, invokes `(null,{"a@1":{"licenses":"MIT"}})` and does not exit. With `onlyAllow:"ISC"` it emits stdout `""`, stderr `"Package \"a@1\" is licensed under \"MIT\" which is not permitted by the --onlyAllow flag. Exiting.\n"`, exits 1 and does not invoke the callback. [SA-002]

**Derived unchecked input error:** direct `init({start:"/scan",failOn:42}, callback)` throws a `TypeError` at `checker.split` synchronously, before resolver and callback. If uncaught in a controlled Node process, stdout is `""`, stderr contains the native TypeError diagnostic, and exit is 1; a representative modern-Node semantic line is `"TypeError: checker.split is not a function\n"`. Node version and exact native wording are not pinned; stack, source excerpts and runtime banner are excluded. [SA-002]

### Complete Examples

All examples are derived from code, not source execution. Unless otherwise stated use `/scan` realistic fixture from `specs/ANALYSIS.md` § Realistic fixture, `--start /scan --json --relativeLicensePath --customPath /scan/format.json`, color and debug off, no preload, and no output file. Selection without package filters contains 13 records in this exact order: `alpha`, `app`, `beta`, `deep`, `devtool`, `gamma`, `kappa`, `letter`, `local`, `mono`, `shared`, `spare`, `theta`, each suffixed `@1.0.0`. Installed undeclared shared and spare are included; missing ghost and unmet are not records. [SA-003]

Streams below use JSON string notation: `\n` is exactly one LF, and `""` is empty.

| Case and added options | stdout | stderr | Exit |
|---|---|---|---|
| Conflict: `--failOn MIT --onlyAllow ISC` | `""` | `"--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n"` | 1 |
| Deny: `--failOn MIT` | `""` | `"Found license defined by the --failOn flag: \"MIT\". Exiting.\n"` | 1 |
| Allow: `--onlyAllow MIT` | `""` | `"Package \"deep@1.0.0\" is licensed under \"BSD-3-Clause\" which is not permitted by the --onlyAllow flag. Exiting.\n"` | 1 |
| Warning and failure: `--onlyAllow 'MIT,ISC'` | `""` | `"Warning: As of v17 the --onlyAllow argument takes semicolons as delimeters instead of commas (some license names can contain commas)\nPackage \"alpha@1.0.0\" is licensed under \"MIT OR ISC\" which is not permitted by the --onlyAllow flag. Exiting.\n"` | 1 |

**Warning and pass:** add `--packages app@1.0.0 --failOn 'MIT,ISC'`; selected map contains only app, so the complete stdout is the following exact JSON text followed by **two** LF bytes (one after the closing brace and one empty line); stderr is exactly `"Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n"`; exit `0`. [SA-003]

```json
{
  "app@1.0.0": {
    "licenses": "MIT",
    "description": "Root application",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan"
  }
}
```

**Empty allow list, CLI:** using the same realistic fixture and `--packages app@1.0.0 --onlyAllow ' ; '`, stdout is exactly the JSON block above followed by two LF bytes, stderr is `""`, and exit is `0`. Replace the allow argument with `ISC`: stdout is `""`, stderr is `"Package \"app@1.0.0\" is licensed under \"MIT\" which is not permitted by the --onlyAllow flag. Exiting.\n"`, exit `1`. [SA-002] [SA-003]

**Unmodified full-fixture pass:** `--failOn 'not-a-license'` passes all 13 records unchanged to the callback `(null, restricted)`; the complete ordered values and conditional fields are the 13 rows in `specs/ANALYSIS.md` § Output Field Contract, with `P` and `N` expanded as specified there. This is a callback value, not a separately rendered output format. [SA-003]

### Key Entities

- **Policy list**: ordered nonempty trimmed semicolon-delimited strings, possibly zero elements. [SA-002]
- **Selected record**: exact F-007 ordered key and record, including string or array `licenses`. [SA-002]

## Source Test Cases

`ROOT=path.join(__dirname,'../')`, `INIT=checker.init`; tests use the historic root graph, whose exact installed contents are not recovered. TC-004–TC-009 stub `process.exit` to record a value initialized to `0`; the source assertions below are not claims about exact stderr or first offender. FR-007 covers every row. [SA-004]

| ID | Source test name | Function or command under test | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should exit 1 if it finds a single license type (MIT) license due to --failOn MIT | spawn node bin | cwd ROOT, `--failOn MIT`, stdio ignore | exit code `1` |
| TC-002 | should exit 1 if it finds forbidden licenses license due to --failOn MIT;ISC | spawn node bin | cwd ROOT, `--failOn 'MIT;ISC'`, stdio ignore | exit code `1` |
| TC-003 | should give warning about commas if --failOn MIT,ISC is provided | spawn node bin | cwd ROOT, `--failOn 'MIT,ISC'`, stdio pipe | stderr `.indexOf('--failOn argument takes semicolons as delimeters instead of commas') >= 0` is `true` |
| TC-004 | should exit on given list of onlyAllow licenses / should exit on non MIT and ISC licensed modules from results | INIT | root, `onlyAllow:"MIT; ISC"`, stubbed exit | recorded exitCode `1` |
| TC-005 | should exit on single onlyAllow license / should exit on non ISC licensed modules from results | INIT | root, `onlyAllow:"ISC"`, stubbed exit | recorded exitCode `1` |
| TC-006 | should exit on complete list / should not exist if list is complete | INIT | root, `onlyAllow:COMPLETE` below, stubbed exit | recorded exitCode `0` |
| TC-007 | should exit on given list of failOn licenses / should exit on Apache License, Version 2.0 licensed modules from results | INIT | root, `failOn:"Apache License, Version 2.0"`, stubbed exit | recorded exitCode `1` |
| TC-008 | should exit on given list of failOn licenses / should exit on MIT and ISC licensed modules from results | INIT | root, `failOn:"MIT; ISC"`, stubbed exit | recorded exitCode `1` |
| TC-009 | should exit on single failOn license / should exit on ISC licensed modules from results | INIT | root, `failOn:"ISC"`, stubbed exit | recorded exitCode `1` |

`COMPLETE` is exactly this one line, excluding its displayed terminal newline:

```text
MIT;ISC;MIT;BSD-3-Clause;BSD;Apache-2.0;BSD-2-Clause;Apache*;BSD*;CC-BY-3.0;Unlicense;CC0-1.0;The MIT License;AFLv2.1,BSD;Public Domain;Custom: http://i.imgur.com/goJdO.png;WTFPL*;Apache License, Version 2.0;WTFPL;(MIT AND CC-BY-3.0);Custom: https://github.com/substack/node-browserify;BSD-3-Clause OR MIT;(WTFPL OR MIT)
```

## Success Criteria

- **SC-001**: All nine recorded source assertion predicates are preserved under their stated inputs.
- **SC-002**: All listed controlled scenarios reproduce their exact policy outcome, streams and exit, including both policy precedence branches and first-violation order.
- **SC-003**: Passing policies preserve all 13 realistic fixture records and their exact fields when no selection filters are active.

## Assumptions

- F-002 supplies parsed string values and F-007 supplies the selected map and error; no Node ABI compatibility is required. [SA-001] [SA-002]
- Realistic fixture and its outcomes are static derivations, not source execution. Color and debugging are disabled in controlled CLI examples. [SA-003]
- Historical root graph and runner details for TC-001–TC-009 are not fully recovered; preserve the exact source predicates without inventing their installed packages. [SA-004]

## Open Questions / Analyzer Gate

- Historical test graph is unavailable; exact first offenders and full stderr for those historic tests cannot be independently reconstructed. Controlled fixture examples above specify complete outcomes instead. [SA-004]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-008; `specs/flag-parsing/SPEC.md`; `specs/record-selection/SPEC.md`.
- **SA-002**: CodeGraphContext-backed `specs/ANALYSIS.md` §§ Entry Points, Selection and policy, Diagnostics and Exit Codes, Output Field Contract.
- **SA-003**: `specs/ANALYSIS.md` § Realistic fixture and controlled policy traces.
- **SA-004**: `specs/ANALYSIS.md` § Source Test Inventory, executable and main integration tests.
