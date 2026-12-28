# Feature Specification: Enforce license policy

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-006 — Enforce license policy

## Scope

Prepare license-policy tokens and check the F-005 restricted record map before returning its callback or allowing F-007 to render. F-001 owns argument parsing, simultaneous-flag rejection and comma warnings; F-005 owns normalized records, color sentinels, filtering and callback error creation; F-007 owns all successful report formats and sinks. This slice does not serialize successful reports. [SA-01] [SA-02]

Evidence: [SA-01] `specs/ANALYSIS.md` § F-005/F-006 postprocessing and Output Field Contract; [SA-02] `specs/USE-CASES.md` F-006 and dependencies `specs/cli-invocation/SPEC.md`, `specs/result-selection/SPEC.md`; [SA-03] `specs/ANALYSIS.md` § Source Test Inventory and Untested behaviour; [SA-04] CodeGraphContext `lib/index.js::init`, line 261, indexed function body; [SA-05] `specs/ANALYSIS.md` § Realistic fixture.

## User Scenarios & Testing

### User Story 1 — Reject forbidden licenses (Priority: P1)

A user stops a scan when a selected package has an explicitly forbidden license.

**Why this priority**: A forbidden dependency must not reach reporting as an apparently successful scan.

**Independent Test**: Apply `failOn:"ISC"` to the F-005 realistic fixture map and compare the complete failure output below.

**Acceptance Scenarios**:

1. **Given** the realistic fixture and no color, **When** `--failOn ISC` runs, **Then** the first record `@team/a@1.0.0` triggers the exact failOn diagnostic below, stdout is empty and exit is 1. [SA-01] [SA-05]
2. **Given** the same fixture with `packages:"b@1.0.0"` and `failOn:"MIT"`, **When** checked, **Then** `["BSD-3-Clause","MIT"]` does not match the string `"MIT"` and the same one-record map proceeds to the callback. [SA-01]
3. **Given** the fixture with `packages:"dev@1.0.0"` and `failOn:"ISC"`, **When** checked, **Then** dev causes the same ISC diagnostic; with `packages:"b@1.0.0"` instead, there is no breach. [SA-01] [SA-05]

### User Story 2 — Permit listed licenses (Priority: P2)

A user identifies the first selected package not matching any permitted token.

**Why this priority**: Allowlisting supports a complementary policy and needs the source's precise string and array semantics.

**Independent Test**: Apply `onlyAllow:"ISC"` to the realistic fixture and compare the complete onlyAllow failure below.

**Acceptance Scenarios**:

1. **Given** the realistic fixture and `onlyAllow:"ISC"`, **When** checked, **Then** `@team/a` passes and `b@1.0.0` fails with the exact array diagnostic below, stdout empty and exit 1. [SA-01] [SA-05]
2. **Given** a single selected record `x@1` with `licenses:"MIT OR ISC"`, **When** `onlyAllow:"MIT"` is checked, **Then** it passes by substring; **when** its license is `["MIT OR ISC","BSD"]`, **then** it fails because neither element equals `"MIT"`. [SA-01] [SA-04]
3. **Given** selected `x@1` with `licenses:["BSD-3-Clause","MIT"]`, **When** `onlyAllow:" ISC ; MIT "` is checked, **Then** it passes by exact array-element match; with `onlyAllow:"ISC"` it fails. [SA-01]

### User Story 3 — Handle policy edge cases (Priority: P3)

A user gets consistent behavior for whitespace-only lists, colored sentinels and overlapping library options.

**Why this priority**: These inputs can otherwise silently change the policy decision.

**Independent Test**: Feed prepared F-005 maps and the policy options in the worked examples below to the policy stage.

**Acceptance Scenarios**:

1. **Given** the fixture, **When** `onlyAllow:" ;  ; "` is supplied, **Then** the token list is empty, the check is disabled and the entire map proceeds unchanged; `onlyAllow:"ISC"` instead rejects b. [SA-04] [SA-05]
2. **Given** `x@1` with colored license `"\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m"`, **When** `failOn:"UNLICENSED"` is applied, **Then** it passes; the uncolored `"UNLICENSED"` fails. With `onlyAllow:"UNLICENSED"` the colored scalar passes by substring. [SA-01] [SA-02]
3. **Given** a direct library call with `onlyAllow:"ISC"` and `failOn:"MIT"` and a map containing `x@1` with license `"ISC"`, **When** prepared, **Then** failOn wins the list-selection collision, onlyAllow remains empty and the record passes. The CLI instead rejects both truthy flags before this stage. [SA-04] [SA-02]
4. **Given** the realistic fixture variant and package restriction specified below, with `i@1.0.0.licenses` equal to numeric `7`, **When** `onlyAllow:"MIT"` is active, **Then** the unchecked `indexOf` call raises the exact TypeError below, stdout is empty and exit is 1; **when** `onlyAllow:" ; "` is supplied instead, **then** the call is skipped and the one-record map passes unchanged. [SA-01] [SA-04] [SA-05]

### Edge Cases

- Empty restricted map performs no checks and passes through its existing error and map. Empty policy lists disable their respective checks, even for an all-whitespace truthy argument. [SA-04]
- Original license values, including stars, case, arrays and ANSI bytes, are not normalized by policy. Matching is case-sensitive. [SA-01]
- Policy failure precedes callback error reporting, even if an earlier stage already recorded an error. Independent earlier debug or F-001 warning output is not retracted. [SA-01] [SA-04]

## Requirements

### Functional Requirements

- **FR-001**: MUST prepare policy lists with the ordered table below, before resolver I/O. `onlyAllow:" MIT ; ; ISC "` yields `["MIT","ISC"]`; `" ; "` yields `[]`. [SA-04]
- **FR-002**: MUST enforce exact failOn array membership against each whole license value after all F-005 restrictions. `"ISC"` matches `"ISC"`; `["ISC"]` does not match `"ISC"`. [SA-01]
- **FR-003**: MUST enforce onlyAllow as any-token string substring or array element match, not SPDX satisfaction, by calling `licenses.indexOf` without a type guard for each token when the list is nonempty. `"MIT OR ISC"` with token `"MIT"` passes, whereas `"ISC"` with `"MIT"` fails; numeric `7` with `"MIT"` throws the TypeError below. An empty list skips the call and numeric `7` passes unchanged. [SA-01] [SA-04]
- **FR-004**: MUST stop at the first violating restricted record in its existing enumeration order, emit the exact applicable diagnostic and exit 1 before callback or rendering. Fixture ISC failures are specified below. [SA-01]
- **FR-005**: On no violation MUST preserve and forward the identical restricted map and existing callback error; no policy output or exit is generated. Example a map `{x@1:{licenses:"ISC"}}` with `failOn:"MIT"` and error `null` passes unchanged. [SA-04]
- **FR-006**: MUST retain ANSI bytes in matching and diagnostic interpolation and reproduce JS array-to-string comma joining. For `["BSD-3-Clause","MIT"]` and `onlyAllow:"ISC"` diagnostic value is `BSD-3-Clause,MIT`. [SA-01]
- **FR-007**: MUST reproduce the source-test assertions in the table, with cooperating dependencies. Historical fixture R is not assumed to be the realistic fixture. [SA-03]
- **FR-008**: Direct calls with both truthy options MUST prepare only failOn; CLI conflict handling remains F-001's responsibility. Example `onlyAllow:"ISC",failOn:"MIT"` and license `"ISC"` passes; `failOn:"ISC"` with same onlyAllow fails. [SA-04]

### Output Contract

Input is F-005's ordered map of `<name>@<version>` records, with `licenses` normally a string or array but potentially a non-indexable value such as `7`, and all other fields preserved. No new fields, aggregation, header or successful report bytes are produced; passing delivers the same map and error to the callback. Enumeration is the actual F-005 restricted-map own-key order: retained rows preserve UTF-16 lexical order; UNKNOWN bypass affects retention only, not relative order. Exact sentinels `UNKNOWN`, `UNLICENSED`, `Undefined`, guessed `*` suffixes and colored sentinels are passed through unmodified. On a violation stdout is empty, stderr has exactly one LF-terminated line below, and status is 1; no output file is created by this stage. Prior debug/warning bytes are excluded from these examples. [SA-01] [SA-02]

**Complete realistic fixture failure examples**, derived from code: use `/audit/desk`, `/audit/layout.json`, cwd `/audit/desk`, `--no-color --json --relativeLicensePath --customPath /audit/layout.json` as in [SA-05], with no debug environment. Before policy, the twelve records in order are `@team/a@1.0.0`, `b@1.0.0`, `c@1.0.0`, `d@1.0.0`, `desk@1.0.0`, `dev@1.0.0`, `e@1.0.0`, `extra@1.0.0`, `f@1.0.0`, `g@1.0.0`, `h@1.0.0`, `i@1.0.0`; installed undeclared `extra` and dev are included, missing and opt are absent. Full field values and order are the complete map in [SA-02].

| Additional argument | Complete stdout | Complete stderr (`\n` = LF) | Exit |
|---|---|---|---|
| `--failOn ISC` | `""` | `Found license defined by the --failOn flag: "ISC". Exiting.\n` | 1 |
| `--onlyAllow ISC` | `""` | `Package "b@1.0.0" is licensed under "BSD-3-Clause,MIT" which is not permitted by the --onlyAllow flag. Exiting.\n` | 1 |

For a passing fixture, `failOn:"NOT-IN-FIXTURE"` preserves exactly the twelve-record map and `error:null` from [SA-02]; policy writes zero bytes to both streams. Any subsequent JSON, file or other report belongs to F-007. [SA-01] [SA-02]

**Non-indexable realistic fixture variant**, derived from code: replace only `/audit/desk/node_modules/i/package.json` with `{"name":"i","version":"1.0.0","licenses":[{"type":7}]}`; no files exist in that package directory besides its manifest. Keep the fixture invocation above and add `--packages i@1.0.0`; do not enable `--unknown`, `--onlyunknown`, or `--exclude`. The single-element array collapses to number `7`; no candidate triggers the earlier file-stage `indexOf`. Selection yields `error:null` and the complete restricted map:

```text
i@1.0.0 {"licenses":7,"name":"i","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
```

With additionally `--onlyAllow MIT`, policy calls the non-function `restricted[item].licenses.indexOf` and does not reach callback or report. Complete stdout: `""`; complete application-determined stderr line: `TypeError: restricted[item].licenses.indexOf is not a function\n`; exit `1` (modern V8 wording assumption; runtime stack and source excerpts excluded). With `--onlyAllow ' ; '` instead, the token list is empty, policy does not call `indexOf`, emits `""` on both streams, and passes the exact map above and `null` error to F-007. F-007 owns subsequent report bytes and normal exit. [SA-01] [SA-04] [SA-05]

### Algorithm Fidelity

Ordered rules, **derived from code** [SA-04]:

| Order | Rule and worked input → expected |
|---|---|
| 1 | Start both token arrays empty. If onlyAllow truthy select it and its array; if failOn truthy select it and its array afterward, replacing the earlier selection. Both truthy: `onlyAllow:"ISC",failOn:"MIT"` → allow `[]`, fail `["MIT"]`; `failOn:""` leaves allow `["ISC"]`. |
| 2 | For the selected truthy string split on `;`, JS trim each token and discard zero-length results; preserve order and duplicates. `" MIT ;; ISC ;MIT "` → `["MIT","ISC","MIT"]`; `" ; "` → `[]`. Commas are not separators: `"MIT,ISC"` → `["MIT,ISC"]`. |
| 3 | After F-005 filtering and restriction, iterate `Object.keys(restricted)` in its existing enumeration order. Empty map → no violation. With fixture ISC, `@team/a` is visited before `dev`. |
| 4 | If fail list length > 0, find the whole `licenses` value using JS array `indexOf` strict equality. Match → failOn stderr and exit 1 immediately; no match → next check. `"ISC"` against `["ISC"]` fails; license array `["ISC"]` against that same token list passes. |
| 5 | If allow list length > 0, set `good=false`; for each token, call `licenses.indexOf(token)` without checking its type, set true when the result is not `-1`, and keep true once set. The call still runs for later tokens even after a match. No match after all tokens → onlyAllow stderr and exit 1. Scalar `"MIT OR ISC"` with `"MIT"` passes; array `["MIT OR ISC"]` with `"MIT"` fails; numeric `7` with `"MIT"` throws the TypeError above. Empty allow list skips the call and the check, not a deny-all: numeric `7` with `" ; "` passes. |
| 6 | If neither branch terminates, deliver the existing callback error and unchanged restricted map. Example empty map with `Error("No packages found in this path..")` → same error and `{}`; normal nonempty map with no breach → `(null,map)`. |

No SPDX parser or correction dependency is invoked by policy; those operations belong to F-005. JS string/array `indexOf`, string trimming and concatenation behavior are required, not approximate license matching. [SA-01] [SA-04]

### Key Entities

- **Policy list**: ordered, trimmed nonempty string tokens; separate fail and allow arrays.
- **Restricted record**: selected F-005 key and fields, including typed `licenses`.
- **Policy decision**: pass with unchanged callback inputs, or first failure with diagnostic and exit 1.

## Source Test Cases

`R` is the historical source project root, with the original installed fixture referenced by the test. TC-003–008 stub `process.exit` and observe the callback result; real `process.exit(1)` terminates immediately. All cases covered by FR-007. [SA-03] [SA-04]

| ID | Source test name | Function or command under test | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should exit 1 if it finds a single license type (MIT) license due to --failOn MIT | executable | cwd R, `--failOn MIT`, stdio ignored | exit `1` |
| TC-002 | should exit 1 if it finds forbidden licenses license due to --failOn MIT;ISC | executable | cwd R, `--failOn 'MIT;ISC'`, stdio ignored | exit `1` |
| TC-003 | should exit on non MIT and ISC licensed modules from results | `init` | start R, `onlyAllow:"MIT; ISC"` | stubbed `result.exitCode == 1` |
| TC-004 | should exit on non ISC licensed modules from results | `init` | start R, `onlyAllow:"ISC"` | stubbed `result.exitCode == 1` |
| TC-005 | should not exist if list is complete | `init` | start R, `onlyAllow` exact complete-list string below | stubbed `result.exitCode == 0` |
| TC-006 | should exit on Apache License, Version 2.0 licensed modules from results | `init` | start R, `failOn:"Apache License, Version 2.0"` | stubbed `result.exitCode == 1` |
| TC-007 | should exit on MIT and ISC licensed modules from results | `init` | start R, `failOn:"MIT; ISC"` | stubbed `result.exitCode == 1` |
| TC-008 | should exit on ISC licensed modules from results | `init` | start R, `failOn:"ISC"` | stubbed `result.exitCode == 1` |

TC-005 exact string:

```text
MIT;ISC;MIT;BSD-3-Clause;BSD;Apache-2.0;BSD-2-Clause;Apache*;BSD*;CC-BY-3.0;Unlicense;CC0-1.0;The MIT License;AFLv2.1,BSD;Public Domain;Custom: http://i.imgur.com/goJdO.png;WTFPL*;Apache License, Version 2.0;WTFPL;(MIT AND CC-BY-3.0);Custom: https://github.com/substack/node-browserify;BSD-3-Clause OR MIT;(WTFPL OR MIT)
```

## Success Criteria

- **SC-001**: All eight source-test assertions hold with their stated historical inputs or assertion-preserving fixture equivalents.
- **SC-002**: Both policy-violation examples and the non-indexable realistic fixture diagnostic match their stated stderr, stdout and status.
- **SC-003**: Every acceptance scenario and ordered-rule example produces its stated decision and unchanged output on pass.

## Assumptions and Open Questions

- The realistic fixture and field values are exactly [SA-05]; debug logging is disabled in stream examples. [SA-01]
- Historical R's installed package bytes are not fully recovered; the source test assertions above do not establish an exact historical map. [SA-03]
- All edge-case examples are derived from indexed code, not source execution. F-001's warning and conflict output is specified in its dependency spec. [SA-02] [SA-04]
- Non-indexable diagnostic assumes the supported modern V8 error wording; runtime stack and source excerpts are excluded. [SA-01]
- No open policy-rule questions remain for the supported string and array inputs.
