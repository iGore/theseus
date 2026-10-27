# Feature Specification: Filtering and License Policy (F-005)

**Created**: 2026-10-26  
**Status**: Draft — static-compat-v1 acceptance; authenticated historical byte parity not guaranteed  
**Input**: User description: "Update F005 for approved source-derived static expectations; no source install/run; B-001 waived, not proved/resolved; B-002 selected baseline, not lockfile."

## Scope and Evidence

Own exactly [USE-CASES.md F-005](../USE-CASES.md). Consume F-002 options, F-003 ordered records/resolver error, and F-004 final license normalization; produce restricted records or a policy termination for F-006/F-008. Include the CLI policy preflight but not argument parsing, graph resolution, classification, formatting, delivery, or general debug rendering. Go is the target, not a license to change source semantics.

Source pin: `de6e9a42513aa38a58efc6b202ee5281ed61f486` (license-checker 25.0.1). References below are stable local evidence labels:

| ID | Evidence |
|---|---|
| SA-001 | [ANALYSIS.md](../ANALYSIS.md), F-005 complete filter/policy ordering; `source/lib/index.js:277-467`; R-005/T-05/UC-04 |
| SA-002 | Analysis F-004 derivation step 9 and F-005 step 1; `source/lib/index.js:323-355` |
| SA-003 | Analysis delivery/diagnostics rules; `source/bin/license-checker:54-71` |
| SA-004 | Analysis Source-Dependency Contracts: spdx-correct@3.0.0, spdx-satisfies@4.0.0, spdx-expression-parse@3.0.0 |
| SA-005 | Analysis golden coverage matrix (exclusion/policy), Risk Map, B-001/B-002, R-010; `source/tests/test.js:125-310`, packages-test/failOn-test |
| SA-006 | [SPECS.md, Superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility); Analysis source-derived compatibility baseline/B-002 decision and Conformance Matrix; supersedes earlier strict-parity blocker language, not the source-execution prohibition. |
| SA-007 | [Static fixture README](../fixtures/source-derived/README.md), [manifest.json](../fixtures/source-derived/manifest.json), [coverage.json](../fixtures/source-derived/coverage.json); selection M inputs/expected maps and independent diagnostics manifests. Expectations are source-derived, not observed source output. |
| CGC-005 | Spec-stage CodeGraphContext `find_code(query='init', repo_path='/workspace')`: located `lib/index.js:261`, confirmed policy preparation, tokenizer, normalization and onlyunknown ordering; returned truncated function source. Pinned direct reads of `index.js:341-467` and `bin/license-checker:54-63` supply the omitted tail. Graph truncation is not evidence of absent rules. |

## User Scenarios & Testing *(mandatory)*

Examples below are source-derived test designs, not claims of executed source captures. Unless specified otherwise, color is disabled, incoming error is null, options are absent, and fixtures enter after F-004 normalization.

### User Story 1 — Select an auditable package set (Priority: P1)

An auditor restricts normalized scan records without changing their metadata or silently hiding an empty initial scan.

**Why this priority**: Defines the report population and the input to every policy check.

**Independent Test**: Feed ordered synthetic records directly to the filtering boundary and compare ordered keys, record values, and callback error.

**Acceptance Scenarios**:

1. **Given** records `a@1:MIT`, `b@1:MIT*`, `c@1:UNKNOWN`, **When** `onlyunknown=true`, **Then** keys are `b@1,c@1` in that order. [SA-002]
2. **Given** only `a@1:MIT` and an incoming resolver error, **When** `onlyunknown=true`, **Then** records are empty and the callback error message is exactly `No packages found in this path..`, replacing the incoming error. [SA-001]
3. **Given** `a@1:MIT,b@1:ISC,c@1:MIT`, **When** `packages='a@1'` and `excludePackages='b@1'`, **Then** keys are `a@1,c@1`, because the blacklist rebuilds from the license-filtered set. [SA-001]
4. **Given** only `a@1:MIT`, **When** `packages=' a@1'`, **Then** records are empty and the callback error remains null; no package-list trimming or empty-after-filter error occurs. [SA-001]
5. **Given** `a@1` has truthy `private` and normalized `UNLICENSED`, **When** `excludePrivatePackages=true`, **Then** it is removed before license policy evaluation. [SA-001, SA-002]

### User Story 2 — Exclude licenses faithfully (Priority: P1)

An auditor applies source-compatible SPDX exclusions while retaining unknown information.

**Why this priority**: SPDX exclusion is not the same operation as policy matching.

**Independent Test**: Test tokenization and exclusion with a contract-conforming dependency adapter, independently of report formatting.

**Acceptance Scenarios**:

1. **Given** the exact tokenizer below, **When** the input is `Custom\, License`, **Then** its token is `Custom, License`; it is not two CSV fields. [SA-001]
2. **Given** licenses `["UNKNOWN","MIT"]` and `exclude='MIT'`, **When** exclusion runs, **Then** the record remains, even though `MIT` matches, because UNKNOWN inserted it before the final match decision. [SA-001]
3. **Given** license `MIT*` and `exclude='MIT'`, **When** exclusion runs, **Then** the comparison value is `MIT`, the record is removed, and no retained record has its license rewritten. [SA-001]
4. **Given** the correction contract `correct('mit')='MIT'`, **When** exclusion tokens are partitioned for `mit`, **Then** `mit` belongs to the invalid/exact-match partition, not the identity-valid partition. [SA-004]
5. **Given** the satisfaction contract, **When** the pairs `('GPL-3.0','GPL-2.0+')` and `('(MIT AND GPL-2.0)','(ISC OR GPL-2.0)')` are evaluated, **Then** results are respectively true and false; substring matching cannot replace this dependency. [SA-004]
6. **Given** flattening has completed with either no records or only `a@1:MIT`, an incoming resolver error, `onlyunknown=true`, and `exclude=','` (no tokenizer matches), **When** the coordinator prepares exclusion tokens, **Then** the uncaught null-match `.map` failure occurs before sorted normalization, onlyunknown selection or empty-error replacement; no callback or policy diagnostic occurs. Assert failure category and timing, not historical exception/stack bytes under static-compat-v1. [SA-001, CGC-005, SA-006]

### User Story 3 — Enforce a CI license policy (Priority: P1)

A CI caller rejects prohibited licenses using the source's distinct fail and allow semantics.

**Why this priority**: Wrong matching or failure status can approve a prohibited build.

**Independent Test**: Test policy preparation, matching and termination on normalized records; separately test CLI preflight with a scan spy.

**Acceptance Scenarios**:

1. **Given** license `MIT`, **When** `failOn=' ; MIT ; '`, **Then** it fails with exit status 1 and the exact fail message in the Output Contract. **Given** instead `["MIT"]`, **When** the same policy runs, **Then** it does not fail: a license array is not strictly equal to a policy string. [SA-001]
2. **Given** string license `MIT OR ISC`, **When** `onlyAllow='Apache-2.0;MIT'`, **Then** it passes; **Given** array `["MIT OR ISC"]`, **When** the same policy runs, **Then** it fails with the exact allow message for that array's comma-joined string value. [SA-001]
3. **Given** both `failOn='MIT'` and `onlyAllow='ISC'`, **When** invoked via CLI, **Then** the conflict message is emitted to stderr, status is 1 and scanning does not start; **When** invoked at the callable boundary with `a@1:MIT`, **Then** only failOn is prepared and the fail message is emitted. [SA-001, SA-003]
4. **Given** `onlyAllow='MIT,ISC'`, **When** CLI preflight runs, **Then** it warns with the exact `onlyAllow` warning below and continues; the comma is not converted into a policy separator. [SA-003]
5. **Given** only `a@1:MIT`, **When** `packages='missing@1'` and `onlyAllow='ISC'`, **Then** no policy failure occurs because restricted records are empty, and callback error remains null. [SA-001]

### Edge Cases

- Truthy exclusion text with no regex matches reaches `.map` on null: preserve failure rather than inventing an empty token list. Truthy nonstring callable input fails at `.match`; flatten failures prevent tokenization. Successful tokenization can precede a normalization/type failure; SPDX partition failure occurs after empty-error assignment even with zero records. All bypass callback. Historical exception bytes are compatible, not promised identical. [SA-001, SA-006]
- Exclusion with no identity-valid tokens constructs `(  )`; a correctable record may reach satisfaction with this expression and throw. No catch converts that failure to callback data. [SA-001, SA-004]
- An internal `*` removes the last character, not the star: `M*IT` → comparison `M*I`; original record remains unchanged if retained. [SA-001]
- Array `indexOf` tests whole elements, string `indexOf` tests substrings; `["MIT*"]` does not contain the element `'*'`. F-004's unknown replacement and onlyunknown must preserve this distinction. [SA-002]
- Policy text containing only semicolons/whitespace prepares an empty list and enforces nothing. Colorized license values participate literally in comparisons; do not strip ANSI before policy checks. Use explicit color assertions from the selected baseline; complete historical ANSI streams are not guaranteed. [SA-001, SA-002, SA-006, SA-007]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST preserve the complete ordered algorithm below, including no-option/fallback branches and observable failure paths; MUST NOT replace it with generic set intersection. Example: whitelist `a@1` plus blacklist `b@1` over `a,b,c` → `a,c`. [SA-001, CGC-005]
- **FR-002**: System MUST consume F-004 normalized records, preserving license string-versus-array types and private truthiness. The shared seam MUST perform private→`UNLICENSED`, falsy license→`UNKNOWN`, then `unknown` replacement before onlyunknown. F-004 owns those mutations, not a duplicate filter rewrite. Example: private+MIT→UNLICENSED→removed by excludePrivatePackages; `MIT*`+unknown→UNKNOWN before selection. [SA-002]
- **FR-003**: System MUST use the verbatim tokenizer semantics and exact correction-identity/BSD/satisfaction sequence below. It MUST NOT trim package lists, parse exclusion as CSV, strip all stars, or equate correction with parser validity. Example: `correct('mit')='MIT'` still yields identity-valid=false. [SA-001, SA-004]
- **FR-004**: System MUST preserve failOn strict whole-value membership versus onlyAllow any substring/member matching and the callable failOn priority. Example: failOn MIT rejects `"MIT"` but not `["MIT"]`; onlyAllow MIT permits `"MIT OR ISC"`. [SA-001]
- **FR-005**: System MUST expose the exact diagnostic literals/statuses below, checking CLI conflict before comma warnings and scanning. Example: both truthy options→conflict/status1/no scan. Ordinary policy exit is fatal and does not complete the callback or render a report. [SA-001, SA-003]
- **FR-006**: System MUST preserve error timing: after flattening, prepare exclusion tokens before sorted normalization, onlyunknown selection and the empty check; malformed-token failure MUST precede those operations and MUST NOT become a callback error. After successful preparation, onlyunknown-empty replaces the incoming error; later-empty does not introduce an error; normal completion returns surviving error and restricted records. Examples: `exclude=','` with empty flattened data→uncaught tokenizer failure, not the fixed empty error; incoming `E` plus nonempty initial set removed by packages→`(E,{})`; onlyunknown-empty→new fixed error. [SA-001, CGC-005]
- **FR-007**: The Go implementation MUST reproduce full selected spdx-correct and spdx-satisfies dependency behavior, including parser/range/exception/ID data and throws, not a handwritten common-license subset. If dependencies are replaced, the replacement MUST satisfy the same contract. Architect MUST record its dependency/table decision in shared ARCHITECTURE.md against static-compat-v1's documentary references (correct 3.0.0, satisfies 4.0.0, parser 3.0.0). These are contract references, not a recovered installed lockfile or historical identity proof. Example: GPL range/exception pairs below remain required beyond MIT. [SA-004, SA-005, SA-006, SA-007]
- **FR-008**: System MUST pass producing-stage selection assertions using each M case's `selection-input-records.json` and `options.json`, comparing the complete ordered result to `input-records.json` before rendering. It MUST additionally test uncovered structural branches from coverage.json and the algorithm below; renderer-only fixture success MUST NOT count as selection/policy coverage. Example: M-blacklist-replaces restores private and void despite the alpha-only whitelist. Expected bytes/maps MUST NOT be regenerated from target output. [SA-001, SA-006, SA-007]

### Output Contract

**Golden/static baseline**: `static-compat-v1` is the approved acceptance baseline: committed selection maps, per-mode bytes and independent diagnostic manifests under `fixtures/source-derived/`, plus the verbatim source literals below. These are **source-derived expectations, not executed/authenticated goldens**. G-001..G-006 alone are not a complete F-005 oracle. B-001's authenticated-parity gate is waived, not proved or resolved; passing byte comparisons proves conformity to static expectations only. This supersedes earlier strict-parity statements in SPECS/Analysis. Every output FR (FR-001/002/004/005/006/008) uses this baseline and the following exact values. [SA-005, SA-006, SA-007]

| Event | Exact value / byte construction | Channel / outcome |
|---|---|---|
| CLI conflict | `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.` + `\n` | stderr; exit 1 |
| CLI comma warning | `Warning: As of v17 the --` + `failOn` or `onlyAllow` + ` argument takes semicolons as delimeters instead of commas (some license names can contain commas)` + `\n` | stderr; continue |
| failOn match | `Found license defined by the --failOn flag: "` + JS-string(licenses) + `". Exiting.` + `\n` | stderr; exit 1 |
| onlyAllow miss | `Package "` + key + `" is licensed under "` + JS-string(licenses) + `" which is not permitted by the --onlyAllow flag. Exiting.` + `\n` | stderr; exit 1 |
| Empty initial selection | `No packages found in this path..` | Error.message in callback, not a stream emitted here |
| Success | callback `(null, restricted)` | no policy diagnostic |
| Surviving resolver error | callback `(err, restricted)` | general debug/CLI error presentation belongs to F-008 |

For example, `a@1:MIT` + failOn MIT emits exactly `Found license defined by the --failOn flag: "MIT". Exiting.\n`; onlyAllow ISC emits exactly `Package "a@1" is licensed under "MIT" which is not permitted by the --onlyAllow flag. Exiting.\n`. JS-string of `["MIT","ISC"]` is `MIT,ISC`, not JSON. [SA-001, SA-003]

| Output property | Contract |
|---|---|
| Record key order | F-003/F-004 `Object.keys(data).sort()` order; later phases traverse source object enumeration order. UNKNOWN early insertion may alter the license-filtered order: keys `a@1,b@1`, where only a's second license is UNKNOWN and both survive, still insert a before b; insertion is at the visit point, never a separate sorting pass. |
| Field order/presence | Retained records preserve **all** F-004 fields, original insertion order, optional presence, value types and values; F-005 adds/reorders no fields. No fixed field whitelist is introduced. |
| Sentinels | Exact case `UNKNOWN`, `UNLICENSED`, marker `*`; UNKNOWN substring insertion is case-sensitive. |
| Collection aggregation | None; retain source records, do not deduplicate license array entries or aggregate packages. |
| Whitespace | Diagnostics have zero indentation and one console-added LF. Callback records have no serialized whitespace/newline. F-006 owns JSON/tree/CSV/Markdown/summary bytes; F-007 owns stdout/file differences. |

#### Producing-stage fixture and test mapping

Paths below are relative to `../fixtures/source-derived/`. For every selection row, load `cases/<ID>/selection-input-records.json` and `options.json`, run normalization/selection as applicable, and compare **all ordered keys, fields, presence and typed values** with `cases/<ID>/input-records.json`. Only then compose with F-006/F-007 and compare committed `expected/{tree,json,csv,markdown,summary}.{report,stdout,stderr}` using manifest status/byte metadata. `.report` is raw formattedOutput; `.stdout` adds one console LF; these success cases have empty stderr/status 0. Never use empty success stderr files for failing policies. [SA-007]

| Case | Producing-stage expectation (ordered keys; full values in expected map) | Additional assertions, not replaced by report bytes |
|---|---|---|
| M-onlyunknown | `guess@1.0.0,void@1.0.0` | Whole-element array indexOf versus string substring; empty initial selection replaces resolver error. |
| M-unknown | `alpha@1.0.0,guess@1.0.0,private@1.0.0,void@1.0.0`; guess `ISC*`→`UNKNOWN` | Exercise F-004 normalization seam before F-005 onlyunknown; P-001-unknown separately tests dependencyPath. |
| M-exclude | `alpha@1.0.0,private@1.0.0,void@1.0.0` | `ISC*` compares as ISC; full SPDX correction/satisfaction/BSD, escaped commas, UNKNOWN array insertion, failure timing and invalid `(  )` remain structural tests. |
| M-whitelist | `alpha@1.0.0` | Semicolon exact membership/no trim; no new empty error after package filtering. |
| M-blacklist-replaces | `alpha@1.0.0,private@1.0.0,void@1.0.0` | Blacklist rebuilds from filtered, not whitelist result. |
| M-private-filter | `alpha@1.0.0,guess@1.0.0,void@1.0.0` | Truthy private removal precedes policy; P-006 separately tests projected private derivation. |
| M-empty-after-filter | empty map `{}` | Nonempty initial selection + missing package whitelist yields callback `(null,{})`; incoming error, if supplied, survives. |
| diagnostics/D-failOn, D-onlyAllow, D-conflict | Compare each `manifest.json`'s exact argv/record input, stdout/stderr/status | Exercise policy/preflight producer, not just display; verify no scan on conflict, no callback/report on fatal policy. |

Coverage.json additionally requires comma-warning literal/continuation tests, failOn string-versus-array membership, onlyAllow substring-versus-member matching, callable failOn priority, malformed-token fatal ordering and full SPDX behavior. All acceptance scenarios and rule-table fallback branches remain required even where no byte fixture exists. Default baseline: POSIX, non-TTY, color false, debug disabled, UTF-8 and LF. Apply only documented symbolic substitutions to both inputs and expectations; do not trim, reorder fields, normalize line endings or generate expectations from target output. This matrix is practical coverage, not an exhaustive Cartesian product or an executed-source coverage claim. [SA-001, SA-004, SA-007]

### Algorithm Fidelity

All rows are normative [SA-001, SA-002]; dependency semantics are [SA-004]. Execute in order, without silently adding exception handling.

| Step | Complete rule and fallback |
|---|---|
| 0 CLI only | After F-001 early help/version, both policy values truthy→conflict/exit1; otherwise choose failOn or onlyAllow, warn if chosen text contains comma, continue unchanged. Callable bypasses this guard. |
| 1 Prepare | Initialize both policy lists empty. Truthy onlyAllow selects its string/list; truthy failOn replaces that selection. Split selected string on `;`, trim each token, append only nonempty tokens. No selected string→both lists empty. |
| 2 Upstream | Resolve/flatten into data. Do not yet enumerate sorted keys or apply F-004 final private/missing/unknown normalization. |
| 3 Tokenize | After flattening, prepare exclusion using the exact expression below (`index.js:313-315`). Falsy options.exclude→no exclusion. Malformed tokenizer input fails here, before the sorted normalization/onlyunknown loop and empty check (`index.js:323-355`); do not defer preparation to exclusion execution. |
| 4 Normalize | Enumerate lexically sorted package keys and apply F-004 private/missing/unknown normalization; do not reinterpret license arrays as strings. For each record, perform step 5 immediately after its normalization, within the same loop. |
| 5 onlyunknown | Flag absent→retain every record. Otherwise retain iff `licenses.indexOf('*')>-1 OR licenses.indexOf('UNKNOWN')>-1`. |
| 6 Empty | After the sorted loop, if sorted selection has zero keys, replace resolver error with new Error having fixed message above; otherwise preserve incoming error. There is no subsequent empty check. |
| 7 Partition | For each prepared token exact `BSD`→`(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)`, otherwise unchanged. Valid iff `spdxCorrect(token) === token`; invalid is its negation (independent filter passes). Build `'( ' + valid.join(' OR ') + ' )'`, including `(  )`. |
| 8 Exclude | No exclusion→filtered=sorted. Otherwise visit sorted records: falsy licenses→retain; else concatenate into one-level license array and set licenseMatch=false. For every member: containing UNKNOWN→insert retained record immediately, skip correction for that member; otherwise any star→remove final character; exact BSD→expression above; exact invalid-token membership→licenseMatch=true; else truthy correct(license) AND satisfies(correct(license),excluder)→licenseMatch=true. Otherwise leave match unchanged. After all members, !licenseMatch→insert; true→no insertion, **not deletion** of any earlier UNKNOWN insertion. Neither correction nor satisfaction is caught. |
| 9 Packages | restricted=filtered. Truthy packages→new object containing exact `packages.split(';')` members visited in filtered order. No trimming; false→no change. |
| 10 Blacklist | Truthy excludePackages→new object from **filtered**, excluding exact `excludePackages.split(';')` members. This replaces step 9. False→no change. |
| 11 Private | Truthy excludePrivatePackages→iterate filtered keys, delete restricted entries with truthy private; otherwise no change. |
| 12 Policy | Visit restricted keys in order. Nonempty fail list: strict list membership of the complete licenses value→message/exit1. Nonempty allow list: initialize good=false; for each k, if licenses.indexOf(k)===-1 AND !good keep false, else true. !good→message/exit1. Empty lists and passes→continue. Arrays use member equality; strings use substring. First real process exit stops traversal. |
| 13 Callback | If err survives, debugError(err), inputError=err; otherwise inputError=null. callback(inputError,restricted). Earlier uncaught dependency/tokenizer failures and policy exits do not become callback errors. |

Verbatim tokenizer from Analysis F-005:

```javascript
exclude = options.exclude && options.exclude.match(/([^\\\][^,]|\\,)+/g).map(function(license) {
    return license.replace(/\\,/g, ',').replace(/^\s+|\s+$/g, '');
});
```

Do not normalize this unusual regex into a more conventional grammar. Go regex/replacement syntax is not itself the specification; observable JavaScript matching, escaping, whitespace and null-match behavior are. [SA-001]

#### Source-dependency contracts that MUST survive

- **spdx-correct@3.0.0**: `mit→MIT`, `Apache 2→Apache-2.0`, `No idea what license→null`; partition requires unchanged identity, not merely a successful correction or parse. Complete correction/transposition/upgrade/last-resort tables are not vendored and must not be invented. Source calls correction twice on the satisfaction branch. [SA-004]
- **spdx-satisfies@4.0.0**: preserve all documented pairs, not just MIT: `(MIT,MIT)→true`; `(MIT,(ISC OR MIT))→true`; `(GPL-3.0,(ISC OR MIT))→false`; `(GPL-3.0,GPL-2.0+)→true`; `(GPL-1.0+,GPL-2.0+)→true`; `(GPL-1.0,GPL-2.0+)→false`; `(GPL-2.0,GPL-2.0+ WITH Bison-exception-2.2)→false`; `(GPL-3.0 WITH Bison-exception-2.2,GPL-2.0+ WITH Bison-exception-2.2)→true`; `((MIT AND GPL-2.0),(ISC OR GPL-2.0))→false`. Invalid expressions can throw. [SA-004]
- **SPDX parser and tables**: preserve AND tighter than OR, parentheses, `+` ranges, WITH exceptions, deprecated identifiers and selected ID/exception data. Analysis parser examples: `BSD-2-Clause→{license:'BSD-2-Clause'}`, `Apache 2→throw`, `LGPL-2.1+→{license:'LGPL-2.1',plus:true}`. Do not use parser validity instead of correction identity. B-002 selects static-compat-v1 documentary contracts; Architect must still document the complete implementation/table choices, without asserting recovered transitive provenance. [SA-004, SA-006, SA-007]

### Key Entities

- **Normalized record set**: ordered package-key→record mapping from F-004, licenses string or string array and optional private value; metadata is opaque to this slice.
- **Filter options**: optional Boolean onlyunknown/excludePrivatePackages; optional String exclude/packages/excludePackages/failOn/onlyAllow; upstream unknown/color affect normalized values. Callable inputs do not gain CLI defaults automatically.
- **Policy outcome**: retained ordered records plus nullable callback error, or fatal policy diagnostic/status1, or uncaught tokenizer/dependency failure.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every acceptance scenario and every ordered rule/fallback has a target test, including string/array distinction, UNKNOWN-plus-matched-array retention, blacklist replacement, whitespace-only policies, malformed tokenizer input and pre-/post-exclusion emptiness.
- **SC-002**: Target tests assert exact ordered keys, unchanged retained field types/presence/order, error replacement/preservation, fatal status1, and byte-level diagnostic strings including LF; all pass without executing or installing source.
- **SC-003**: For all seven selection M cases above, target-produced ordered records MUST equal committed expected maps; composed output MUST be byte-identical to the committed static expectations in each of the five recorded modes. Diagnostic cases MUST match their committed exact streams/status. Include the edge/structural assertions identified above (arrays, missing/private/file-derived licenses, non-common SPDX and failures). This is a differential comparison against **static-compat-v1 expectations only**, not authenticated historical source output; the historical byte-parity gate is explicitly waived under SA-006, not demonstrated. [SA-006, SA-007]
- **SC-004**: All documented SPDX dependency pairs above pass and the complete selected algorithm/data choices are recorded by Architect with contract-reference versions and disclosed historical provenance gaps. Passing only these example pairs is insufficient to claim complete SPDX functionality or historical dependency parity. [SA-004, SA-006, SA-007]

## Assumptions and Open Decisions

- F-002/F-003/F-004 supply the stated contracts; integration must reconcile them before implementation acceptance. Synthetic normalized records test filtering, not resolver/classifier parity.
- **B-001 waived, not proved/resolved**: No authenticated full F-005 stream/edge/matrix baseline exists. The latest user approval expressly permits static expectations without guaranteed byte parity. Source execution/installation remains prohibited. Any eventual maintainer live differential run is manual/out-of-flow, never an agent gate. Earlier no-waiver/blocking statements are historical and superseded. [SA-005, SA-006, SA-007]
- **B-002 baseline selected, historical provenance unknown**: static-compat-v1 uses versioned documentary contracts, not an installed/recovered lockfile or exact Node runtime. Full SPDX functionality remains required. Architect must document concrete complete package/table choices. Historical transitive ID/exception versions, runtime exception/stack bytes, automatic color and Unicode runtime edge details are compatible rather than authenticated identical; preserve specified category, timing, fields and ordering. [SA-004, SA-006, SA-007]
- Shared ARCHITECTURE.md's earlier approvals do not carry over; owner revalidation and explicit dependency choices are still required. No phase PASS is asserted here. [SA-006]

## Conformance Matrix

| Surface / modes and flags | Required conformance | Present evidence |
|---|---|---|
| onlyunknown, unknown, exclude, packages, excludePackages, excludePrivatePackages × tree/json/csv/markdown/summary | compatible historically; exact selected maps/bytes required | seven selection M cases above; producing-stage and structural assertions |
| failOn, onlyAllow, CLI conflict/comma warning, callable priority | compatible historically; exact fixed literals/statuses required | D-failOn/D-onlyAllow/D-conflict plus acceptance scenarios; warning/array tests additional |
| Complete SPDX functionality and tokenizer/normalization/dependency failure ordering | compatible under static-compat-v1; no tiny allowlist/subset permitted | complete rule table/documentary dependency contracts; selected complete implementation choices required |
| Explicit color and runtime-specific exception/stack decorations | compatible, not guaranteed historical byte-identical | color/manifest.json and structural timing/category/stream assertions; no stack golden |
| Authenticated full historical byte matrix | compatible acceptance only; authenticated-parity gate waived, not proved/resolved | B-001 absence disclosed; B-002 references are not a lockfile |
| Rendering, graph, derivation, delivery | composed with F-003/F-004/F-006/F-007/F-008; no feature silently out of scope | seam contracts and recorded five-mode static expectations |

The user-approved waiver concerns authenticated historical byte-parity assurance, not functionality, selection ordering, complete SPDX coverage or exact comparisons to committed static expectations. No source install/run or new phase PASS is authorized. [SA-006, SA-007]
