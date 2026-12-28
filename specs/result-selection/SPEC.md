# Feature Specification: Sort, normalize and restrict results

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-005 — Sort, normalize and restrict results

## Scope

Transform the F-004 flattened record map into an ordered, restricted map and pending error at an independently observable **pre-policy result seam**. F-004 owns discovery and record construction; F-006 owns policy checks, which precede final error logging and callback delivery; F-007 owns serialization, console diagnostics and output destinations. The seam is a testable logical boundary, not a claim that the source exports a separate function. This slice produces the in-memory pair, not a report. [SA-01] [SA-02]

Evidence: [SA-01] `specs/ANALYSIS.md` § F-005/F-006 postprocessing; [SA-02] Output Field Contract and realistic fixture; [SA-03] Source-Dependency Contracts, SPDX correction and matching and Appendix: Correction data; [SA-04] Source Test Inventory and Untested behaviour; [SA-05] `specs/package-records/SPEC.md`. Analyzer evidence was obtained through CodeGraphContext.

[SA-06] CodeGraphContext `find_code("init")`, indexed `lib/index.js:261`, exclusion loop and callback: the element call is `license.indexOf(UNKNOWN)` and does not catch failures.

## User Scenarios & Testing

### User Story 1 — Normalize and order records (Priority: P1)

A user receives predictable package ordering and sentinel values for private and unknown licenses.

**Why this priority**: Every selection and downstream policy uses these values.

**Independent Test**: Apply no options and no color to the twelve F-004 fixture records and compare the complete map below.

**Acceptance Scenarios**:

1. **Given** the realistic fixture F-004 map, **When** selection runs with no restrictions and color disabled, **Then** the complete ordered map below is returned with `f` set to `UNLICENSED` and `i` set to `UNKNOWN`, including undeclared installed `extra`. [SA-01] [SA-02] [SA-05]
2. **Given** `{licenses:"MIT*",private:true}` and `unknown:true`, **When** processed without color, **Then** the result is `{licenses:"UNLICENSED",private:true}`; private replacement runs first, so the guessed marker no longer matches. With `private:false`, it is `{licenses:"UNKNOWN",private:false}`. [SA-01]
3. **Given** `licenses:["MIT*","ISC"]`, **When** unknown is enabled, **Then** the array is unchanged; **given** `["*","ISC"]`, **then** it becomes `"UNKNOWN"`. [SA-01]

### User Story 2 — Restrict package results (Priority: P2)

A user filters guessed, excluded, explicitly named or private packages.

**Why this priority**: Selection limits the report and policy inputs.

**Independent Test**: Apply each option to the realistic fixture and check the exact key vectors below.

**Acceptance Scenarios**:

1. **Given** the fixture and `onlyunknown:true`, **When** selected, **Then** keys are `["d@1.0.0","e@1.0.0","g@1.0.0","i@1.0.0"]`. [SA-01] [SA-02]
2. **Given** the fixture and `exclude:"MIT, BSD, Public Domain"`, **When** selected, **Then** keys are `["@team/a@1.0.0","d@1.0.0","dev@1.0.0","e@1.0.0","f@1.0.0","h@1.0.0","i@1.0.0"]`. [SA-01] [SA-02] [SA-03]
3. **Given** the fixture and `packages:"desk@1.0.0;f@1.0.0"`, `excludePackages:"desk@1.0.0"` and `excludePrivatePackages:true`, **When** selected, **Then** all baseline keys except `desk@1.0.0` and `f@1.0.0` remain; blacklist rebuilds from the filtered map, overriding the whitelist. [SA-01] [SA-02]
4. **Given** `licenses:["MIT","UNKNOWN"]` and `exclude:"MIT"`, **When** selected, **Then** the record remains despite the MIT match; without `UNKNOWN`, `["MIT","ISC"]` is removed. [SA-01]
5. **Given** `licenses:"MIT OR ISC"` and `exclude:"MIT"`, **When** selected, **Then** the record is removed by SPDX expression satisfaction; `licenses:"ISC"` remains. [SA-03]
6. **Given** the realistic fixture and `exclude:"Apache-1.1+"`, **When** selected, **Then** only `d@1.0.0` is removed; its `Apache*` is tested as `Apache-2.0`, but corrected values do not replace retained record licenses. [SA-03]
7. **Given** the fixture and `exclude:"(GPL-2.0+)"`, **When** selected, **Then** only `e@1.0.0` is removed. **Given** instead `exclude:"GPL-2.0+"`, **When** selected, **Then** the empty valid excluder causes `TypeError: Cannot read properties of null (reading 'type')` before output. [SA-03]
8. **Given** comparison inputs `MPL-2.0+` and `MPL-2.0-no-copyleft-exception+`, **When** SPDX satisfaction is evaluated, **Then** it returns `false`; `MPL-1.1+` satisfies each of them separately. [SA-03]
9. **Given** the realistic fixture with b's `licenses` replaced by either `["BSD-3-Clause","UNKNOWN"]` or `["UNKNOWN","BSD-3-Clause"]`, **When** `exclude:"BSD"` is applied, **Then** b remains with its original array, only extra is removed, and the complete surviving key order is `["@team/a@1.0.0","b@1.0.0","c@1.0.0","d@1.0.0","desk@1.0.0","dev@1.0.0","e@1.0.0","f@1.0.0","g@1.0.0","h@1.0.0","i@1.0.0"]`. [SA-01] [SA-03]

### User Story 3 — Diagnose empty and invalid selection (Priority: P3)

A user receives the source-compatible callback error for an empty scan and a fatal error for malformed exclusions.

**Why this priority**: These paths distinguish a scan failure from a valid empty restriction.

**Independent Test**: Use an empty F-004 map and, separately, a nonempty map restricted to zero.

**Acceptance Scenarios**:

1. **Given** an empty flattened map, **When** selection runs, **Then** callback receives `Error("No packages found in this path..")` and `{}`; a pre-existing resolver error is replaced. [SA-01] [SA-02]
2. **Given** the fixture and `packages:"not-installed@1.0.0"`, **When** selected, **Then** callback receives `null` and `{}`; restriction emptiness alone is not an error. [SA-01]
3. **Given** the realistic fixture and `exclude:"Public Domain"`, **When** the first ISC record is evaluated against empty valid expression `(  )`, **Then** the uncaught error is `TypeError: Cannot read properties of null (reading 'type')`, with no result. [SA-03]
4. **Given** the no-guesses fixture defined under Output Contract, **When** `onlyunknown:true` is applied, **Then** selection returns `(Error("No packages found in this path.."), {})`; **when** instead `onlyunknown` is off and `packages:"not-installed@1.0.0"` is applied to the same fixture, **then** selection returns `(null,{})`. [SA-01] [SA-02]
5. **Given** the malformed-license fixture defined under Output Contract, **When** `exclude:"BSD"` is applied, **Then** the later numeric license element throws `TypeError: license.indexOf is not a function` despite an earlier UNKNOWN retention; no callback is invoked. [SA-01] [SA-06]
6. **Given** the no-guesses fixture, `onlyunknown:true`, the enabled debug conditions and controlled error-stack seam in the debug example below, **When** the pending pair passes policy without termination, **Then** the exact debug stderr is `"license-checker:error Error: No packages found in this path..\n"` and callback receives the same error and `{}`; **when** that namespace is disabled, **then** debug stderr is `""` and the callback pair is unchanged. [SA-01] [SA-03] [SA-06]

### Edge Cases

- `onlyunknown` occurs before the empty-scan check and exclusion; zero after `onlyunknown` is an error, but zero after license or package restriction is not. [SA-01]
- No-match exclusion regex throws before sorting; malformed record license types can likewise throw instead of being silently dropped. [SA-01]
- UNKNOWN in an array assigns the row during that record's own turn. No later match deletes it, and neither an earlier nor later UNKNOWN assignment reorders retained rows; a later malformed element can still throw. [SA-01]
- ANSI sentinel bytes participate in exclusions and policy, not merely display. F-001 supplies color gate and Chalk capability. [SA-01] [SA-03]

## Requirements

### Functional Requirements

- **FR-001**: MUST sort keys in JavaScript UTF-16 lexical order, normalize in the ordered table, and preserve each record's property positions. Fixture order and all values are below. [SA-01] [SA-02]
- **FR-002**: MUST reproduce string versus array `indexOf` behavior and private/falsy/unknown precedence. Examples are Story 1 scenarios 2–3; `"Undefined"` is not `"UNKNOWN"` and does not qualify as unknown. [SA-01]
- **FR-003**: MUST compile and apply license exclusions with exact BSD expansion, correction, satisfaction, UNKNOWN bypass and asterisk handling in the ordered table. Example `exclude:"MIT"` removes `["BSD-3-Clause","MIT"]`, but keeps `["MIT","UNKNOWN"]`. [SA-01] [SA-03]
- **FR-004**: MUST replicate `spdx-correct` 3.2.0, `spdx-satisfies` 4.0.1, `spdx-compare` 1.0.0 and SPDX range/parser contracts, including the complete correction data and parser rules in [SA-03]; these tables are normative, not replaceable by common-license approximations. Example correction `Apache` → `Apache-2.0`; `Public Domain` → null; `MIT OR ISC` satisfies `( MIT )`. Story 2 scenario 5 tests the dependency. [SA-03]
- **FR-005**: MUST apply exact package whitelist, blacklist and private deletion precedence. Example Story 2 scenario 3; `packages:" desk@1.0.0"` matches no key, whereas `packages:"desk@1.0.0"` matches exactly one. [SA-01]
- **FR-006**: MUST create the empty-scan pending error at the pre-exclusion boundary, preserve any resolver error otherwise, and expose the independent pre-policy pair `(pendingError|null, restrictedMap)` after restrictions. Example on the paired no-guesses fixture: `onlyunknown:true` → `(Error("No packages found in this path.."),{})`; `onlyunknown:false, packages:"not-installed@1.0.0"` → `(null,{})`. After F-006 policy passes, F-005 MUST log a non-null pending error to enabled `license-checker:error` and deliver the same pair to the callback; a terminating policy breach prevents both. Exact enabled and disabled debug examples are below. [SA-01] [SA-03] [SA-06]
- **FR-007**: MUST preserve all source assertions in the Source Test Cases table. [SA-04]
- **FR-008**: MUST propagate malformed exclusion and SPDX failures without a callback result; error examples are below. [SA-01] [SA-03]
- **FR-009**: MUST use the complete pinned SPDX snapshot in `specs/ANALYSIS.md` § Appendix: SPDX snapshot, preserving exact table contents, order and nested range groups; it is normative input data, not illustrative text. MUST validate the counts and checksums below before dependency behavior tests. For example `bzip2-1.0.5` is a deprecated license leaf, while `Nokia-Qt-exception-1.1` is not a loaded exception. [SA-03]
- **FR-010**: MUST reproduce the parser and range vectors below, including scanner defects, exact errors, association, exception handling and overlapping families. Example ` MIT ORISC ` parses as `{"left":{"license":"MIT"},"conjunction":"or","right":{"license":"ISC"}}`; `!MIT` fails with ``Error: Unexpected `T` at offset 3``. [SA-03]

### Output Contract

The independent pre-F-006 result seam is `(pendingError|null, restrictedObject)`, reached immediately after private deletion and before policy checks. It is an intermediate contract and does not invoke a callback or logger. If F-006 passes, F-005 then logs a non-null error when its namespace is enabled and calls back with the same pair. F-007 owns report bytes. The seam produces no headers, whitespace, newline, stdout or file output; the separately gated debug diagnostic is specified below. Keys are `<name>@<version>`, sorted in UTF-16 lexical order before filtering; selectors rebuild in filtered-map enumeration order, not user token order. UNKNOWN bypass changes retention but never changes relative lexical order. Field order, conditional fields and undefined handling are inherited unchanged from F-004 [SA-05]; updating `licenses` retains its existing first position. No aggregation occurs. Sentinels are exactly `UNKNOWN`, `UNLICENSED`, `Undefined`; guessed strings retain their trailing `*` unless `unknown` replaces them. With enabled parsed color and enabled Chalk capability the private sentinel is `\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m`; the same wrapping surrounds newly generated `UNKNOWN`. Existing initial plain `UNKNOWN` is not recolored. [SA-01] [SA-03] [SA-06]

**Complete realistic fixture intermediate result**, derived from code. Input is the complete `/audit/desk` fixture and schema in ANALYSIS.md § Realistic fixture, F-004 result in [SA-05], no color, no restrictions. `error:null`; each line gives one map key and every field in order, as JSON notation, not a serialized report. [SA-02]

```text
@team/a@1.0.0 {"licenses":"ISC","url":"https://a.example","name":"@team/a","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
b@1.0.0 {"licenses":["BSD-3-Clause","MIT"],"name":"b","description":"B data","licenseModified":"no","licenseText":"none","copyright":"none"}
c@1.0.0 {"licenses":"Public Domain","name":"c","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
d@1.0.0 {"licenses":"Apache*","name":"d","description":"n/a","licenseModified":"no","licenseText":"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"","copyright":"Copyright D. Second line*","licenseFile":"node_modules/d/LICENSE","noticeFile":"node_modules/d/NOTICE"}
desk@1.0.0 {"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","name":"desk","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
dev@1.0.0 {"licenses":"ISC","email":"dev@example.org","url":"https://dev.example","name":"dev","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
e@1.0.0 {"licenses":"GPL-2.0*","name":"e","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
extra@1.0.0 {"licenses":"BSD-2-Clause","name":"extra","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
f@1.0.0 {"licenses":"UNLICENSED","private":true,"name":"f","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
g@1.0.0 {"licenses":"MIT*","name":"g","description":"A report uses MIT terms.","licenseModified":"no","licenseText":"ISC","copyright":"none","licenseFile":"node_modules/g/LICENSE"}
h@1.0.0 {"licenses":"Custom: https://example.org/terms","name":"h","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
i@1.0.0 {"licenses":"UNKNOWN","name":"i","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
```

`missing` and `opt` are absent; installed undeclared `extra` and development `dev` are present. With `unknown:true`, F-004 first adds each absolute `dependencyPath`; d, e, g become `UNKNOWN`, all other licenses stay as above. [SA-02]

**Paired empty-boundary fixture**, derived from code: use the realistic fixture and schema above, no color, no policy, and change manifest licenses for d, e, g and i to `"MIT"` (replace d/e/i's existing `license`, add `license:"MIT"` to g). Existing license candidates and all other inputs remain unchanged. The twelve F-004 records have no `*` or `UNKNOWN` after normalization: d/e/g/i are MIT, f is UNLICENSED, and the other licenses remain as in the complete fixture map. With `onlyunknown:true` and no package filter, result is exactly `(Error("No packages found in this path.."), {})`: sorted map is empty at the boundary. With `onlyunknown:false`, `packages:"not-installed@1.0.0"` and no license exclusion, all twelve reach the boundary and the later whitelist gives exactly `(null,{})`. No report rendering is needed for either comparison. [SA-01] [SA-02] [SA-05]

**Enabled/disabled error debug**, derived from code: use the paired no-guesses fixture, `onlyunknown:true`, no policies, no color, no other debug namespaces, and no CLI renderer. The pre-policy seam is exactly `(Error("No packages found in this path.."), {})`. For an exact reproducible logging test, immediately after this seam and before the passing policy stub, set that *same* pending Error object's `stack` property to the exact string `"Error: No packages found in this path.."` (no trailing LF); this is controlled test instrumentation, not a claim about a naturally generated stack. Initialize debug with `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=no`. Following the passing policy stub, F-005 invokes the error logger once with the Error object, then invokes callback once with that identical Error and `{}`. Complete F-005 debug stderr is exactly `"license-checker:error Error: No packages found in this path..\n"`; F-005 debug stdout is `""`; the seam itself has no process exit. With `DEBUG` unset or not matching `license-checker:error`, keeping the same fixture and controlled stack, debug stderr and stdout are both `""`, and callback is identical. With an unmodified native Error, debug coerces to `error.stack` if truthy and otherwise `error.message`: the application-determined first line is `license-checker:error Error: No packages found in this path..\n` under the same prefix settings; subsequent stack frames are runtime-generated and excluded from byte parity. Do not silently drop enabled debug logging or substitute F-007's `Found error` diagnostic. [SA-01] [SA-03] [SA-06]

**Malformed-license fixture**, derived from code: retain the entire realistic fixture and its schema, except replace b's manifest with `{"name":"b","version":"1.0.0","licenses":["UNKNOWN",{"type":7}],"description":"B data"}`. There are no license candidates in b's directory. F-004 therefore passes b's `licenses` as `["UNKNOWN",7]`; no `unknown` or `onlyunknown` flag is set. Apply `exclude:"BSD"`, no color, no debug, no policy. Selection visits `@team/a` first, then b: UNKNOWN assigns b to the intermediate filtered map, then the numeric `7` reaches `license.indexOf(UNKNOWN)` and throws; this partial map is never returned. Under modern V8 the application-determined error is exactly `TypeError: license.indexOf is not a function`; callback is not invoked. In an uncaught CLI invocation, with no prior independent output, stdout is `""`, stderr diagnostic is `"TypeError: license.indexOf is not a function\n"`, exit `1`; runtime stack and excerpts are excluded. This fatal path occurs before F-006/F-007. [SA-01] [SA-05] [SA-06]

**Error boundaries**, derived from code, no debug or prior warnings; application-determined diagnostic lines only, runtime stack excluded. Fatal paths happen before F-006/F-007. [SA-01] [SA-03]

| Input | F-005 callback or fatal diagnostic contract |
|---|---|
| Empty map, e.g. absent `/audit/not-present`, no color, no policy | callback `(Error("No packages found in this path.."), {})`; downstream console rendering belongs to F-007. |
| Fixture, `exclude:","`, JSON/no-color | stdout `""`; stderr `"TypeError: Cannot read properties of null (reading 'map')\n"`; exit `1`. |
| Fixture, `exclude:"Public Domain"`, JSON/no-color | stdout `""`; stderr `"TypeError: Cannot read properties of null (reading 'type')\n"`; exit `1`. |
| Single record `{licenses:"Public Domain"}`, `exclude:"Public Domain"` | callback `(null,{})`: exact invalid-list match prevents correction/satisfaction for this element. |

### Algorithm Fidelity

The following rows execute in order. All examples are derived from code. [SA-01] [SA-03]

| Order | Exact rule and example |
|---|---|
| 1 | If `exclude` truthy, call `.match(/([^\\\][^,]\|\\,)+/g)` (the table pipe represents regex alternation), then `.map` each match with `.replace(/\\,/g, ',').replace(/^\s+\|\s+$/g, '')` (table pipe is alternation). No match throws. Example `Apache License\\, Version 2.0` → `["Apache License, Version 2.0"]`; absent/falsy exclude skips compilation. |
| 2 | Sort record keys as JS UTF-16 strings. Truthy `private` assigns `UNLICENSED`; then falsy licenses assign `UNKNOWN`; then if `unknown` and licenses truthy and not strictly `"UNKNOWN"`, `.indexOf('*') > -1` assigns `UNKNOWN`. Assignments call Chalk bold red only when enabled. `{private:true,licenses:null}` → private `UNLICENSED`, not UNKNOWN; `{licenses:null}` → UNKNOWN. |
| 3 | If `onlyunknown`, retain records for which `.indexOf('*') > -1 || .indexOf('UNKNOWN') > -1`. On strings this is substring search, on arrays element equality. `["MIT*","ISC"]` is dropped, `["*","ISC"]` retained; `"Undefined"` dropped. If this intermediate map is empty, replace callback error with `Error("No packages found in this path..")`. |
| 4 | Transform exact exclude token `BSD` to `(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)`; otherwise keep it. Partition entries by `spdxCorrect(s) === s`; valid form `'( ' + entries.join(' OR ') + ' )'`, including `(  )`; remaining exact strings are invalid-list entries. Example `MIT, BSD, Public Domain` → valid `( MIT OR (0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause) )`, invalid `["Public Domain"]`. |
| 5 | Iterate sorted keys one record at a time: falsy licenses copy; otherwise `[].concat(licenses)`. For each element, if `indexOf('UNKNOWN') >= 0`, assign this record during its own turn; otherwise if it contains `*`, remove its **last character**, not the star's position; then expand exact BSD. Exact invalid-list hit sets match; otherwise a truthy `spdxCorrect(element)` is passed with valid expression to `spdxSatisfies`; match is sticky and loop continues. After loop assign if no match; an UNKNOWN assignment persists regardless of earlier or later matches. The record is never deleted or reinserted and surviving records stay in lexical relative order. A later malformed element still throws. Example `MIT*x` → `MIT*` before correction, not `MITx`; `["MIT","UNKNOWN"]` and `["UNKNOWN","MIT"]` survive `exclude:"MIT"`. |
| 6 | If truthy `packages`, split by `;` without trimming and rebuild from filtered map for exact membership. If truthy `excludePackages`, independently rebuild from **filtered**, retaining nonmembers, replacing the whitelist result. If `excludePrivatePackages`, walk filtered keys and delete entries whose restricted record has truthy `.private`. No final-empty error. Example `packages:"desk@1.0.0"` alone → desk; add `excludePackages:"desk@1.0.0"` → all filtered keys except desk. |
| 7 | Produce the independent pre-policy seam `(err|null, restricted)` after all restrictions: no debug log or callback yet. Example paired no-guesses fixture with `onlyunknown:true` → `(Error("No packages found in this path.."),{})`; the same fixture with `onlyunknown:false, packages:"not-installed@1.0.0"` → `(null,{})`. F-006 subsequently checks restricted rows; if it does not terminate, F-005 logs non-null `err` to the enabled `license-checker:error` namespace and invokes callback with the same pair. Enabled and disabled exact examples are above. |

Dependency algorithm: correction trims then tries valid original, valid without trailing `+`, each standalone transform, each transposition with validation and standalone transforms, substring fallback, each transposition plus fallback, then null. Candidate transpositions and substring searches are sorted by descending search length then uppercase `localeCompare`; substring matching uses uppercase input and literal search key. Each standalone transform applies separately, not as a pipeline: uppercase; trim; remove dots; remove whitespace; whitespace to hyphen; first `v` to hyphen; digit delimiter to `-n`, then `-n.0`; version-marker delimiter to `-n`, then `-n.0`; capitalize first; first slash to hyphen; spaced V prefix and ending `.0`; append `-or-later` if `3.0` else `-only`; append `only`; terminal digit to `-n.0`; BSD number to `-n-Clause`; clause-number rewrite; Modified/New/Revised BSD to BSD-3-Clause; Simplified BSD to BSD-2-Clause; Free/Net BSD to BSD-2-Clause-$1BSD; Clear BSD to BSD-3-Clause-Clear; Old/Original BSD to BSD-4-Clause; prepend `CC-`; prepend `CC-` plus `-4.0`; Attribution/NonCommercial/NoDerivatives to BY/NC/ND with separator normalization and International removal; same with CC- and -4.0. Exact transposition and fallback tables in [SA-03] are incorporated in full. Correction also applies the exact default GPL/LGPL/AGPL upgrades in [SA-03]; `GPL-2.0` → `GPL-2.0-only`, `UNLICENSED` → `Unlicense`, `Public Domain` → null. Nonblank-string validation failure is `Error('Invalid argument. Expected non-empty string.')`. [SA-03]

Satisfaction parses both expressions; preserves the indexed implementation's `indexOf(substring) === string.length - 1` pseudo-suffix check and its `-only` branch that removes `-or-later`, not `-only`. Exceptions compare by exact identity; plain IDs by exact ID; plus versions by indexed ordered-range comparison; AND/AND permits straight or swapped pairs with both required, first AND requires both halves, first OR either half, and a branch only on the second operand swaps operands. Invalid expressions throw, including the `(  )` diagnostic above. Full range and parser data in [SA-03] is normative. [SA-03]

#### Pinned SPDX data and verification

The complete literal ordered datasets are incorporated by reference to `specs/ANALYSIS.md` § Appendix: SPDX snapshot, including the full JSON nested range block. Copy the complete data, not a subset or a current release; retain the attribution recorded in that appendix. These indexed data counts and checksums were computed by Analyzer from CodeGraphContext-returned data, not by executing the source. [SA-03]

| Dataset and pinned version | Required contents | FNV-1a checksum |
|---|---|---|
| `spdx-license-ids` 3.0.24 active | 708 distinct IDs | `a1012c3c` |
| `spdx-license-ids` 3.0.24 deprecated | 26 distinct IDs, appended to active for parser, excluded from generated correction fallback groups | `86c8945a` |
| `spdx-exceptions` 2.5.0 active | 66 distinct exceptions | `bbb5b183` |
| `spdx-exceptions` 2.5.0 deprecated | `["Nokia-Qt-exception-1.1"]`, **not loaded** by scanner | `9452600e` |
| `spdx-ranges` 2.1.1 | 36 arrays, 10 nested equal-rank groups, 143 occurrences, 141 distinct IDs | `a64106b1` |

Checksum: 32-bit FNV-1a over ASCII bytes of compact `JSON.stringify` of the parsed array, no trailing LF. Active and deprecated licenses are disjoint, as are all 734 licenses and 66 loaded exceptions. Every range ID occurs in those 734. Only `MPL-1.0` and `MPL-1.1` occur in multiple families; do not merge overlapping families transitively. Active IDs grouped by `^(.*)-\d+\.\d+$` yield 93 sole-version correction fallback pairs after excluding `APL`; use the generation algorithm and full correction tables in `specs/ANALYSIS.md` § Appendix: Correction data. [SA-03]

For test-first verification enumerate all 734 licenses as standalone `{license:<exact ID>}` and all 66 exceptions in `MIT WITH <exception>` as `{license:"MIT",exception:<exact exception>}`. Bare `LLVM-exception` → `Error: Syntax error`; `MIT WITH Nokia-Qt-exception-1.1` → ``Error: Unexpected `N` at offset 9``. For each range family test ascending ranks, equal-rank groups and both-plus membership; test disjoint and overlapping MPL families. These are derived dependency vectors, not historical application tests. [SA-03]

#### Parser contract and vectors

The 3.0.1 scanner processes the entire input before parsing, skipping literal ASCII spaces only. Token attempts are `WITH`, `AND`, `OR`, `(`, `)`, `:`, `+`, `DocumentRef-` id, `LicenseRef-` id, then standard/deprecated identifier or loaded exception using `/[A-Za-z0-9-.]+/`. String operators must start at the cursor but need no following delimiter. The regex reader matches `source.slice(index)` unanchored, then advances only match length, not match offset plus length. Membership is case-sensitive. Parser tries parenthesized expression, document/license reference, then standard license; standard license takes optional `+` followed by optional `WITH` exception, but references take neither. AND binds tighter than OR; both associate right. A leaf has ordered properties `license`, optional `plus`, optional `exception`; binary node properties are `left`, `conjunction`, `right`. Trailing tokens fail. F-005 can propagate parser errors; F-003's classifier instead swallows its probe errors. [SA-03]

| Exact input | Exact output or failure, derived from code |
|---|---|
| `3D-Slicer-1.0`, `xkeyboard-config-Zinoviev`, `bzip2-1.0.5` | respectively `{license:"3D-Slicer-1.0"}`, `{license:"xkeyboard-config-Zinoviev"}`, `{license:"bzip2-1.0.5"}` |
| `MIT WITH LLVM-exception` | `{license:"MIT",exception:"LLVM-exception"}`; no prescribed license/exception pairing check |
| `MIT WITH GPL-2.0` | ``Error: Expected exception after `WITH` `` |
| `DocumentRef-Local:LicenseRef-X` / `LicenseRef-local` | `{license:"DocumentRef-Local:LicenseRef-X"}` / `{license:"LicenseRef-local"}` |
| `LicenseRef-local+` / `LicenseRef-` | `Error: Syntax error` / `Error: Expected idstring at offset 11` |
| ` MIT ORISC ` | `{left:{license:"MIT"},conjunction:"or",right:{license:"ISC"}}` |
| `MIT OR ISC OR X11` | `{left:{license:"MIT"},conjunction:"or",right:{left:{license:"ISC"},conjunction:"or",right:{license:"X11"}}}` |
| `MIT OR ISC AND X11` | `{left:{license:"MIT"},conjunction:"or",right:{left:{license:"ISC"},conjunction:"and",right:{license:"X11"}}}` |
| `GPL-2.0+ WITH Bison-exception-2.2` | `{license:"GPL-2.0",plus:true,exception:"Bison-exception-2.2"}` |
| `GPL-2.0 +` / `mit` / `MIT\tOR ISC` | ``Error: Space before `+` `` / ``Error: Unexpected `m` at offset 0`` / ``Error: Unexpected `<TAB>` at offset 3``; `<TAB>` represents the actual tab character |
| `!MIT` | ``Error: Unexpected `T` at offset 3`` |
| `(MIT` / `MIT OR )` | ``Error: Expected `)` `` / `Error: Expected expression` |
| `MIT OR` / `(  )` / `DocumentRef-Local:` | each `TypeError: Cannot read properties of null (reading 'type')` under modern V8 assumption |

#### Range, correction and exclusion vectors

`spdx-compare` parses each operand, demands an own `license` field, and drops plus and exception for rank lookup; a compound input fails `Error: "<input>" is not a simple license identifier`. A family lookup returns the first matching string or nested group's position. Return true only if one family contains both IDs and meets the comparison; absence from ranges yields false even for identical IDs. One-plus satisfaction requires the plain ID at or above the plus ID's rank, symmetrically; both-plus requires a shared family, irrespective of relative ranks, except identical IDs can match directly without a family. Ordinary `-only` and `-or-later` do not acquire a plus because of the pseudo-suffix defect. [SA-03]

| Exact operation and inputs | Expected result, derived from code |
|---|---|
| `compare.gt("Apache-2.0","Apache-1.1")`; `compare.lt("Apache-1.1","Apache-2.0")`; `compare.eq("GPL-2.0","GPL-2.0-only")`; `compare.eq("MIT","MIT")` | `true`; `true`; `true`; `false` |
| `compare.gt("OLDAP-2.2.2","OLDAP-2.2.1")`; `compare.gt("PHP-3.01","PHP-3.0")`; `compare.gt("MIT OR ISC","MIT")` | `true`; `true`; `Error: "MIT OR ISC" is not a simple license identifier` |
| `satisfies("Apache-2.0","Apache-1.1+")`; `satisfies("Apache-1.0","Apache-1.1+")`; `satisfies("Apache-1.0+","Apache-2.0+")` | `true`; `false`; `true` |
| `satisfies("GPL-3.0-only","GPL-2.0+")`; `satisfies("GPL-2.0-only","GPL-2.0+")`; `satisfies("GPL-2.0","GPL-2.0-only")`; `satisfies("GPL-3.0-only","GPL-2.0-or-later")` | `true`; `true`; `false`; `false` |
| `satisfies("MPL-2.0+","MPL-1.1+")`; `satisfies("MPL-1.1+","MPL-2.0-no-copyleft-exception+")`; `satisfies("MPL-2.0+","MPL-2.0-no-copyleft-exception+")` | `true`; `true`; `false` |
| `satisfies("MIT+","MIT+")`; `satisfies("MIT+","ISC+")`; `satisfies("MIT WITH LLVM-exception","MIT")`; `satisfies("GPL-2.0+ WITH Bison-exception-2.2","GPL-3.0-only WITH Bison-exception-2.2")` | `true`; `false`; `false`; `true` |
| `satisfies("MIT AND ISC","ISC AND MIT")`; `satisfies("MIT AND ISC","MIT")`; `satisfies("MIT AND (ISC OR X11)","(MIT AND ISC) OR (MIT AND X11)")` | `true`; `false`; `false` |
| `correct("GPL-2.0")`; `correct("GPL-2.0+")`; `correct("(GPL-2.0+)")`; `correct("Public Domain")`; `correct("FSL-1.1-MIT")`; `correct("Hippocratic 2.1")` | `"GPL-2.0-only"`; `"GPL-2.0-or-later"`; `"(GPL-2.0+)"`; `null`; `"FSL-1.1-MIT"`; `"Hippocratic-2.1"` |
| Fixture `exclude:"BSD"` | Remove only `b@1.0.0` and `extra@1.0.0`. If b's array is `["BSD-3-Clause","UNKNOWN"]`, b survives due to UNKNOWN bypass. |

### Key Entities

- **Record map**: F-004 package keys and ordered typed fields, subsequently normalized and filtered.
- **Exclusion**: raw list, valid SPDX expression and invalid literal list.
- **Callback error**: resolver error or pre-exclusion empty-scan replacement.

## Source Test Cases

`R` denotes the historical installed source project root; fixture names are relative to its `tests/fixtures`. Assertions below retain source strength. All rows covered by FR-007. [SA-04]

| ID | Source test name | Function or command under test | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should restrict the output to the provided packages | executable | cwd R, `--json --packages 'readable-stream@1.1.14;y18n@3.2.1'` | parsed keys exactly `["readable-stream@1.1.14","y18n@3.2.1"]` |
| TC-002 | should exclude provided excludedPackages from the output | executable | cwd R, `--json --excludePackages 'readable-stream@1.1.14;spdx-satisfies@4.0.0;y18n@3.2.1'` | none of those three keys included |
| TC-003 | should exclude private packages from the output | executable | cwd `privateModule`, `--json --excludePrivatePackages` | parsed key count `0` |
| TC-004 | should give us results (should parse local without unknown) | `init` | start R, `unknown:true` | output truthy and key count `>20` |
| TC-005 | should exclude MIT and ISC licensed modules from results | `init` | start R, `exclude:"MIT, ISC"` | no truthy scalar licenses equal `"MIT"` or `"ISC"` |
| TC-006 | should exclude a license with a comma from the list | `init` | `excludeWithComma`, `exclude:"Apache License\\, Version 2.0"` | no truthy license equals `"Apache License, Version 2.0"` |
| TC-007 | should exclude BSD-3-Clause | `init` | `excludeBSD`, `exclude:"BSD"` | no truthy license equals `"BSD-3-Clause"` |
| TC-008 | should exclude Public Domain (should parse local with Public Domain excludes) | `init` | `excludePublicDomain`, `exclude:"Public Domain"` | no truthy license equals `"Public Domain"` |
| TC-009 | should exclude Public Domain (should not exclude Custom if not specified in excludes) | `init` | `custom-license-file`, `exclude:"MIT"` | record with `"Custom: MY-LICENSE.md"` exists |
| TC-010 | should reconise private modules | `init` | `privateModule`, no flag | some truthy license has `.indexOf("UNLICENSED") >= 0` |
| TC-011 | should init with errors (npm packages not found) | `init` | `start:'C:\\'` | `util.isError(err)` truthy |
| TC-012 | so we check if there is no license with a star or UNKNOWN found (successful only unknown) | `init` | start R, `onlyunknown:true` | every truthy license contains `UNKNOWN` or `*` by `.indexOf`; assertion true |
| TC-013 | same name (with errors (argument missing)) | `init` | start R, `production:true`, no `onlyunknown` | same all-record predicate equals false |

## Success Criteria

- **SC-001**: All 13 source-test assertions pass on their stated fixtures with cooperating slices.
- **SC-002**: All twelve realistic fixture records, values, field positions and key order match the complete intermediate contract.
- **SC-003**: Every acceptance scenario and each ordered-rule example produces its exact map or error.
- **SC-004**: All error examples, including malformed-license and paired empty-boundary fixtures, meet their stated callback, diagnostic and exit contracts.
- **SC-005**: All five snapshot tables match their specified counts and checksums; every parser and range vector matches its exact result.

## Assumptions and Open Questions

- Historical R's installed dependency bytes are not fully recovered; source tests above preserve asserted predicates, not invented fixture contents. [SA-04]
- Error examples assume modern V8 and POSIX behavior; runtime stack/source excerpts are excluded. [SA-03]
- The fixture's package contents, cwd and custom layout are exactly those in ANALYSIS.md; no source system is run. [SA-02]
- All examples marked derived from code are not execution transcripts. The full SPDX correction data and range tables are normative by reference to [SA-03].
- Snapshot parity targets the exact indexed dependency versions and the complete Analyzer snapshot, not an unknown historical Node 6/8 installation or a newer SPDX release. The prior dataset-completeness blocker is resolved by the full tables, counts, checksums and test vectors in [SA-03].
