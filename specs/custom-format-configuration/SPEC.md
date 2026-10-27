# Feature Specification: Custom Format Configuration (F-009)

**Created**: 2026-10-26  
**Status**: Draft — static-compat-v1 acceptance; authenticated historical byte parity waived, not proven  
**Input**: User description: "Write F009: ordered arbitrary keys/default types, strict false/truthy nonstring, path override/error as value/any JSON, renderer columns and unconditional overrides. Go target; no source install/run."

## Scope

Own F-009 / R-009 / T-09 from [USE-CASES.md](../USE-CASES.md): configuration loading, inclusion, ordered projection/defaults, and configuration-sensitive derivation/rendering seams. F-002 owns CLI parsing/path typing (no invented CLI JSON decoding); F-003 supplies normalized nodes; F-004 owns full metadata/classifier/file algorithms; F-006 owns full renderers; F-007 owns delivery. The Go target MUST preserve these seams rather than replace configuration with a validated string-only schema. No source installation/execution, architecture approval, or runtime oracle is implied.

### Evidence references

All analysis references below refer to [ANALYSIS.md](../ANALYSIS.md), pinned source commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`.

| ID | Source-backed contract |
|---|---|
| SA-901 | F-009 delivery/configuration; `source/lib/index.js:264-265,593-608`: truthy customPath replaces customFormat, UTF-8 parseJson, error-as-value, any JSON |
| SA-902 | Input-Field Inventory; F-004/F-009 sequence steps 1–3; `lib/index.js:27-109`: inclusion/projection/order |
| SA-903 | F-004/F-009 steps 4–9; Output Field Contract; override probes P-001..006; `lib/index.js:112-259,277-296`: later unconditional replacements |
| SA-904 | F-006 rendering; Output Field Contract; `lib/index.js:495-591`, `bin/license-checker:84-104`: custom columns/coercion/newlines |
| SA-905 | G-003/G-004/G-005; `tests/test.js:71-103`: asserted fragments, not complete stream captures |
| SA-906 | `customFormatExample.json`; `tests/test.js:429-478,533-553,690-716`: example defaults, inclusion and parser tests |
| SA-907 | Source-Dependency Contracts: resolver/normalizer and Node builtins; Gaps B-001/B-002; R-010/R-011 |
| SA-908 | Analysis “Source-derived compatibility fixture handoff”, “Mode/flag coverage and compatible limitations”, updated B-001/B-002 and R-010; [fixture README](../fixtures/source-derived/README.md), [manifest](../fixtures/source-derived/manifest.json), [coverage](../fixtures/source-derived/coverage.json); source-derived, never executed captures |
| DEC-901 | [SPECS.md superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility): source-derived compatibility without guaranteed historical byte parity; supersedes older strict-gate/open-blocker text |
| CGC-901 | CodeGraphContext `find_code(query='forEachCallback', repo_path='/workspace')` confirms `flatten` at `lib/index.js:27` (include and projection) and `asCSV` at line 508 (all format keys as columns). Direct pinned-file reads supplement the graph's truncated flatten source and parser omission. |

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Project ordered custom fields (Priority: P1)

As a callable consumer, I can select arbitrary fields and defaults without losing types or source ordering.

**Why this priority**: Defines the core configuration-to-record contract.

**Independent Test**: Supply normalized nodes to the derivation seam with controlled file absence; assert ordered typed records before rendering.

**Acceptance Scenarios**:

1. **Given** format `{"name":"","missing":7,"arr":[1],"nil":null}` and node name `pkg`, with the other named fields absent, **When** projection runs, **Then** the projected entries are `name="pkg", missing=7, arr=[1], nil=null` in that order, not converted to strings. [SA-902]
2. **Given** format `{"x":"fallback","y":"fallback","z":"fallback"}` and node `x={}`, `y=0`, `z=""`, with no existing x field, **When** projection runs, **Then** x remains absent, y and z equal `"fallback"`; truthy nonstring x neither copies nor defaults. [SA-902]
3. **Given** format `{"repository":false,"licenses":false}` and a node with repository metadata and license `MIT`, **When** scanning finishes with styling disabled, **Then** repository is absent but licenses is `MIT` and remains the first record field. [SA-902, SA-903]
4. **Given** format text `{"10":"ten","2":"two","z":"zed","a":"aye"}` and absent corresponding node fields, **When** projection runs, **Then** inserted custom fields enumerate as `2,10,z,a`; overwriting an existing field does not move it. [SA-902, SA-904]

### User Story 2 — Load configuration without invented validation (Priority: P1)

As a caller, I can use direct configuration or a file and observe source-compatible parser results.

**Why this priority**: Loading determines the effective format and failure channel.

**Independent Test**: Exercise parseJson with fixture files and inspect the init configuration replacement independently of report rendering.

**Acceptance Scenarios**:

1. **Given** direct format `{"x":"direct"}` and a truthy customPath whose file contains `{"x":"file"}`, **When** init loads it, **Then** the options' customFormat is replaced with `{"x":"file"}`; the direct default does not survive. [SA-901]
2. **Given** a nonstring parser argument such as `false`, **When** parseJson is called directly, **Then** its result is an error value with message `did not specify a path`, not a thrown exception or callback error. [SA-901]
3. **Given** files containing respectively `null`, `false`, `0`, `"abc"`, `[]`, and `{}`, **When** parsed, **Then** their respective JSON values/types are returned unchanged, with no object-only validation. [SA-901]
4. **Given** a truthy customPath that is unreadable or contains malformed JSON and a valid direct format, **When** init loads configuration, **Then** the returned read/parse error value replaces that direct format without an immediate parser-failure callback or fatal check; later behavior follows the ordinary inclusion/projection paths. Exact system error text is not stipulated. [SA-901, SA-907]
5. **Given** effective format null and a node that reaches include(repository), **When** inclusion is evaluated, **Then** property access fails rather than null silently becoming an empty object. [SA-901, SA-902]
6. **Given** `M-custom-false/custom-format.json` loaded through its options customPath and a normalized node `name="alpha", version="1.0.0", license="MIT"`, no description/repository/path and no files, **When** configuration loading and derivation/finalization run, **Then** the ordered result equals M-custom-false/input-records.json (`licenses="MIT", description="fallback"`), and rendering matches that fixture's committed mode bytes, including the false-valued repository and licenses columns. [SA-901..904, SA-908]

### User Story 3 — Keep columns and later derivation faithful (Priority: P2)

As a report consumer, I see the requested columns even where inclusion suppresses a field, and I see actual derived data where later stages replace defaults.

**Why this priority**: Prevents a superficially correct projection from changing report output.

**Independent Test**: Pass controlled formats/records directly to renderer helpers, and normalized-node/file fixtures to derivation; no installed source execution is required.

**Acceptance Scenarios**:

1. **Given** format `{"x":false}`, record map `{"p@1":{"licenses":"MIT"}}`, and no component prefix, **When** asCSV renders, **Then** its exact helper string is `"module name","x"\n"p@1","undefined"` (no terminal LF); false suppresses writes, not columns. [SA-904]
2. **Given** that same format/record, **When** asMarkDown renders, **Then** its exact helper string is ` - **[p@1](undefined)**\n    - x: undefined` with no terminal LF. [SA-904]
3. **Given** a real node path `<ROOT>/pkg`, format path default `fake`, and a regular NOTICE with format noticeFile false, **When** derivation runs, **Then** actual path replaces `fake` and noticeFile is still assigned the NOTICE path (relative only when basePath is supplied). [SA-903; P-005/P-006]
4. **Given** format `{"private":"yes"}`, no private input, known MIT metadata, and styling disabled, **When** init finalizes the record, **Then** projected private is `"yes"` and licenses becomes `UNLICENSED`, without any unknown flag. [SA-903; P-006]
5. **Given** a regular index-0 LICENSE containing ` A"B\r\nC `, truthy format `{}`, and no licenseText false exclusion, **When** derivation runs with original options csv true (or no `_args`), **Then** licenseText is `A'B C`; **Given** `_args={}` instead, **When** it runs, **Then** licenseText is `A"B\r\nC`. [SA-903]
6. **Given** the normalized nodes, fixed options/configuration and regular-file trees for P-001..P-013, **When** derivation and finalization execute, **Then** every ordered record equals its committed input-records.json and every assertions.json pre-final/mutation assertion holds; rendering those actual results matches every mode listed in the manifest. P-008 replaces author-derived publisher with `Projected Publisher`; P-010 replaces licenseFile with `<ROOT>/LICENSE`; P-012 replaces copyright with `Copyright A. line*`; P-013 has pre-final licenses `""` and final `UNKNOWN` despite licenses false. [SA-903, SA-908]
7. **Given** P-011's node/tree and original noncsv options passed as `_args`, **When** deriving then rendering in each recorded mode, **Then** licenseText remains `"A"\r\nB\rC`; **Given** the same node/tree with P-011-csv original options or a direct flatten call without `_args`, **When** deriving, **Then** licenseText is `'A' B C`, and the CSV-option variant matches P-011-csv's committed record and mode bytes. Selecting a renderer alone MUST NOT change the original derivation options. [SA-903, SA-908]

### Edge Cases

- Undefined format includes properties; false/0/empty string skip projection but are not strict-false property exclusions. Null can fail include access. Empty object/array is truthy and enables file-text derivation despite selecting default renderer columns. [SA-901..904]
- Nonempty JSON strings enumerate character-index keys; arrays enumerate index keys. Do not reject these parser results or treat every nonobject as `{}`. Runtime-specific boxing/property edge details use the selected B-002 compatibility profile, not recovered historic provenance. [SA-901, SA-907, SA-908]
- A truthy error value normally has no enumerable custom keys: default columns, but truthy-format licenseText/copyright work still applies. [SA-901, SA-903]
- Falsy normalized fields (including false, null, zero, empty string, absent) take typed defaults; truthy arrays/objects/numbers/booleans do not. [SA-902]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-901**: The target MUST implement the SA-901 parser/replacement contract, including any JSON return type, exact nonstring message, error-as-value and mutation of supplied options for truthy customPath. Example: direct `{x:"direct"}` + file `{x:"file"}` → effective `{x:"file"}`; false customPath → direct unchanged. Read/parse failures MUST NOT be converted to `{}` or automatically promoted to fatal configuration errors. [SA-901]
- **FR-902**: Inclusion MUST evaluate `format === undefined || format[property] !== false`. Only Boolean false at the named property suppresses include-aware writes; it does not delete existing writes. Example: `licenses:false` → initialized licenses survives; `x:0` → x is included. Null access failures MUST NOT be silently normalized away. [SA-902, CGC-901]
- **FR-903**: Projection MUST follow the complete ordered table below, preserving arbitrary keys, typed defaults and JavaScript key enumeration. Example: missing x + default `[1]` → x `[1]`; truthy node x `{}` → no assignment. [SA-902, SA-906, CGC-901]
- **FR-904**: Composition with F-004 MUST preserve every later overwrite listed below, not treat format as a final allowlist. Examples: `path:"fake"` + actual string path → actual path; `noticeFile:false` + regular NOTICE → NOTICE path; projected private `"yes"` → final licenses `UNLICENSED`. [SA-903]
- **FR-905**: F-006 MUST consume every effective-format key as a custom CSV/Markdown column when format is truthy and nonempty, including false-valued keys, with exact coercion/order/whitespace below. The same mutated options customFormat MUST reach CLI renderer selection; example false x → `"undefined"` CSV cell, not an omitted column. [SA-904, CGC-901; golden fragments G-003/G-004/G-005 below]
- **FR-906**: Target equivalents of JavaScript truthiness, Object.keys, typed defaults, property access, string coercion, JSON.parse and UTF-8 reads MUST match the documented Source-Dependency Contracts rather than Go map/string-only behavior. Resolver-normalized arbitrary fields MUST remain the projection input, not raw-manifest substitutes. Example Object.keys `{"10":0,"2":0,"z":0}` → `2,10,z`. B-002 selects static-compat-v1, not recovered runtime/normalizer provenance. Architect MUST record full dependency/normalizer choices against Analysis Source-Dependency Contracts; none is preapproved here. [SA-907, SA-908, DEC-901]
- **FR-907**: Tests MUST exercise configuration loading and producing-stage derivation/finalization as well as rendering, following the fixture acceptance map below. Actual target bytes MUST equal the committed static expectations after declared token substitution; tests MUST NOT generate expectations from target output. Passing these comparisons demonstrates static-compat-v1 compliance, not authenticated source parity. Example P-006 projects private `"yes"` → final licenses `UNLICENSED` and NOTICE path, then its five committed reports. [SA-908, DEC-901]

### Output Contract

**Golden baseline — asserted fragments only**: SA-905 / Analysis G-003 reproduces these two source test lines verbatim:

```text
"module name","name","description","pewpew"
"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"
```

G-004, prefix `main-module`:

```text
"component","module name","name","description","pewpew"
"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"
```

G-005 custom Markdown asserted first line:

```text
 - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**
```

These establish only the original assertion scope, not authenticated full helper/stdout/file streams. The selected **golden acceptance baseline** for FR-901..907 is now the committed source-derived manifest/expected files below, supplemented by explicit structural assertions for uncovered shapes. All additional worked strings are **static rule-derived expectations**, not captured goldens. Under DEC-901, B-001 is waived as an authenticated-parity gate, not resolved; historical source byte identity remains unproven. [SA-908]

| Observable | Exact contract [SA-902..905] |
|---|---|
| Record emission order | `licenses`; `private` iff input truthy; `repository` iff included/valid metadata; `url` iff included/object json.url; `publisher`, `email`, author `url` iff included/truthy; `dependencyPath` iff unknown; custom keys in Object.keys order; `path` iff included/truthy string; `licenseFile`, `licenseText`, `copyright` per candidate rules; `noticeFile` per NOTICE. Existing-key assignments never move position; custom keys may insert later-stage fields early. |
| Key enumeration | Canonical integer-index keys first ascending, other string keys insertion order. Records entering renderer retain F-005 sorted/restricted order, not newly sorted format keys. |
| Built-in example format | Ordered `name:"", version:"", description:"", licenses:"", copyright:"", licenseFile:"none", licenseText:"none", licenseModified:"no"`; these are supplied example defaults, never global defaults. |
| Custom CSV | Optional `"component"`, mandatory `"module name"`, then `"` + each key + `"`; rows use optional quoted prefix, quoted module key, then quoted string-coerced record values; comma columns, LF rows; no escaping, no terminal LF. |
| Default CSV condition | Falsy format or zero Object.keys count → `"module name","license","repository"` (optional component first). |
| Custom Markdown | Per record ` - **[` + key + `](` + repository + `)**`, then `    - ` + each key + `: ` + coerced value; LF join, no terminal LF. Falsy/empty format uses F-006 default Markdown. |
| Coercion/literals | Missing → `undefined`; null → `null`; false → `false`; `[1,2]` → `1,2`; plain object → `[object Object]`; e.g. array cell `"1,2"`. No renderer escaping of embedded quotes/newlines. |
| Sentinels affected by config | Initial/final falsy licenses → `UNKNOWN`; truthy private → `UNLICENSED`; classification may yield `Undefined`, `Custom: ` + capture, null before final normalization; format false does not remove these writes. |
| JSON / channels | JSON omission of undefined object fields; two-space indentation; CLI formatted JSON one terminal LF, stdout adds another. CSV helper/file no terminal LF, stdout one LF. Markdown helper none, CLI file one LF, stdout two LFs. Tree/summary whitespace owned by F-006; no new F-009 layout. |

### Fixture acceptance map and structural limits

All paths below are relative to `specs/fixtures/source-derived/`. `manifest.json` pins exact expected paths, lengths and hashes. Compare bytes without trimming, field reordering, newline normalization or escaping repairs. Substitute `<ROOT>` consistently in input/expectations with the absolute POSIX fixture root and `<CASE>` with the case directory; these are synthetic parameters, not normalization of observations. Build fresh empty directories for empty tree manifests. [SA-908]

| Required test / F-009 acceptance | Fixture and exact oracle | Limits / additional producing-stage assertions |
|---|---|---|
| All unconditional derivation seams | `cases/P-001`..`P-013`: normalized-node.json, options.json, any custom-format.json, tree-manifest.json/input-tree; derive against ordered input-records.json and assertions.json; then every manifest-listed expected mode | P-001 private finalization; P-002 author URL overwrite; P-003 disk README mutation; P-004 Custom→ISC* file replacement; P-005 path/false licenses; P-006 false NOTICE/truthy projected private; P-007 license precedence; P-008 publisher projection; P-009 array collapse; P-010 file; P-011 text; P-012 copyright; P-013 falsy finalization. Normalized seam is not proof of upstream raw-package normalization. |
| Original-option-sensitive derivation | `P-001-unknown`, `P-011-csv` records/options and expected modes | Reuse base P-001/P-011 node/tree where variant omits them; assert dependencyPath, sanitization and direct-no-_args branch. Fixed original options precede independent mode rendering. |
| customPath and strict-false columns | `cases/M-custom-false/{options.json,custom-format.json,input-records.json,expected/}` | Load actual file and separately produce expected record (Story 2 scenario 6); renderer-only fixture cannot establish path precedence, typed parse result or projection. |
| Custom/default component CSV | `M-component-custom`, `M-component-default`, all manifest-listed modes | Component prefix affects CSV only; custom format ordered keys drive columns. Derive description fallback separately; these M records are renderer inputs, not scan captures. |
| Quotes/newlines and absent/typed fields | `M-quotes-newlines`, `M-missing-fields`, `M-array`, `M-sanitized-text` | Preserve unescaped quote/LF cells and array coercion; produce quoted description from normalized string field and sanitized text via derivation assertions. M-array has no nested-tree byte oracle: nested tree functionality still requires structural assertions. Arbitrary default types, integer-key order and nonstring no-op require Story 1 tests, not claims of M fixture coverage. |
| Path-sensitive configuration | `M-relative` expected modes plus P-005/P-010 | M-relative is rendered prederived data: also assert basePath-relative licenseFile/NOTICE calculation, not merely string rendering. |
| Parser/error/scalar shapes | Story 2 scenarios, Algorithm Fidelity rules 1–10 and Analysis contracts | Add direct parseJson/init tests for valid any-JSON files, missing/malformed paths, options mutation, error-as-value, null access failure, scalar/array enumeration and false/0/empty formats. Test exact fixed nonstring message; other runtime errors structurally by category/value channel/timing, not Node stack/errno bytes. |

For every manifest-listed mode cell compare `expected/*.report` (CLI formattedOutput/file) and `*.stdout` (report plus exactly one LF), and its empty stderr/status 0. Markdown helper is the report minus CLI's final LF; CSV helper equals report; JSON is a CLI mode, not a source exported helper. Do not apply empty stderr/status expectations to failure scenarios. The manifest/coverage is a practical matrix, not an exhaustive Cartesian product or executed-coverage claim. Integer-key JSON, surrogates, nested-tree layout, CLI nopt malformed object shapes, historical normalization, environment auto-color and dynamic errors remain compatible surfaces requiring contract/structural tests, not dropped functionality. [SA-904, SA-907, SA-908]

### Algorithm Fidelity

Complete configuration/projection decision table, in source order; rules after projection are not optional flag behaviors. [SA-901..904]

| Order | Condition | Exact action / example |
|---|---|---|
| 1 | truthy customPath | `options.customFormat = parseJson(customPath)` even if result is error/null/false; otherwise retain direct value |
| 2 | parseJson nonstring | return Error(`did not specify a path`) |
| 3 | parseJson string | UTF-8 synchronous read then JSON.parse; success return any parsed value; catch return caught error |
| 4 | record setup | initialize licenses `UNKNOWN`, private true if json.private truthy; derive include-aware repository/url/author; unknown adds dependencyPath independently of include |
| 5 | falsy effective format | skip projection; include still follows strict-false expression (null property access can throw) |
| 6 | truthy format | iterate Object.keys(format), not sorted lexical keys |
| 7 | include(item) false | no projection assignment, including no default |
| 8 | included and json[item] truthy string | assign exact json[item] |
| 9 | included and json[item] truthy nonstring | no assignment; retain prior value if any; no fallback default |
| 10 | included and json[item] falsy/absent | assign format[item] unchanged, any type |
| 11 | included path, truthy string json.path | assign actual path after projection; false path suppresses this write, not file discovery |
| 12 | later F-004 derivation | metadata classification/readme fallback/file classification can replace projected licenses regardless of include(licenses); disk README may replace absent/placeholder readme after custom readme projection |
| 13 | index-0 regular license candidate | include(licenseFile) controls path; truthy format plus include(licenseText/copyright) controls text/copyright; later assignments replace custom defaults |
| 14 | every regular NOTICE | assign noticeFile regardless of false exclusion, last encountered wins |
| 15 | init finalization | truthy record.private → `UNLICENSED`; else falsy licenses → `UNKNOWN`; unknown flag with starred license → `UNKNOWN` per F-004 string/array rules |
| 16 | CSV/Markdown selection | truthy format and nonzero Object.keys length → all format keys, even false; otherwise default columns/layout |

Text transformation in rule 13 is complete: with `_args && !_args.csv`, `content.trim()`; otherwise replace every `"` with `'`, replace `/\r?\n|\r/g` with one space, then trim. Copyright: replace CRLF with LF; split on `\n\n`; retain paragraphs with `startsWith('opyright',1)` excluding `startsWith('opyright notice',1)` and `startsWith('opyright and related rights',1)`; retain index 0 or entries unequal to first retained paragraph; if nonempty, first paragraph replaces LF with `. ` and trims; append `*` if more than one retained paragraph. No matching paragraph → preserve any projected copyright. Example `Copyright A\nline\n\nCopyright B` → `Copyright A. line*`; ` copyright A` → no derivation. Candidate ordering/classifier complete tables remain owned by F-004, not a new F-009 approximation. [SA-903]

### Key Entities

- **Effective format**: undefined or arbitrary JSON/direct value or parser error; ordered enumerable keys and typed defaults, not merely a list of strings.
- **Normalized node**: F-003 resolver output containing arbitrary preserved fields and path; B-002 selects compatibility behavior, without historic normalization provenance.
- **Package record**: ordered mutable fields; inclusion is a write gate, not deletion or a final schema.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-901**: All acceptance scenarios and every ordered-table branch have deterministic target tests; projection tests assert value types, absence versus undefined/null, and key order. Configuration parsing and actual derivation/finalization MUST be tested, not substituted by rendering prebuilt records.
- **SC-902**: Target byte tests reproduce G-003/G-004 lines and G-005 first-line assertion exactly within their recorded scope, with provenance retained. Static examples MUST be labeled as such, never promoted to observed source captures.
- **SC-903**: Every relevant committed P/M manifest cell in the acceptance map passes byte equality against static expected report/stdout/stderr with prescribed substitutions and status; P-001..013 plus variants additionally pass ordered producing-stage record/mutation assertions. This is the selected byte-level compatibility baseline, **not live source differential parity**. Authenticated historical byte equality is explicitly waived/unproven under DEC-901; any final live differential is maintainer-only and out-of-flow.
- **SC-904**: All uncovered parser/type/order/error/path and nested-tree surfaces listed above have structural tests; dependency/runtime compatibility limits and Architect decisions are explicit. No feature is omitted because fixtures are compact; no Go defaults silently replace source rules. No claim of recovered historical B-002 provenance is permitted.

## Assumptions and Open Decisions

- Go is the target; no Go API/package design is prescribed. F-002 supplies parsed options and F-003 normalized nodes. Input order must survive into configuration/records.
- **B-001 — waived authenticated-parity gate, not resolved evidence**: Authenticated full source capture matrix is absent. DEC-901 approves source-derived compatibility without guaranteed historical byte parity; no further captures/user decision are required for this acceptance baseline. Agents MUST NOT install/run source or relabel static fixtures as captures.
- **B-002 — selected baseline, not recovered provenance**: static-compat-v1 uses POSIX paths, UTF-8, generated LF, non-TTY, color/debug disabled unless explicit, and stable first-appearance summary ties. Analysis documentary contracts reference read-installed 4.0.3, nopt 4.0.1, treeify 1.1.0, chalk 2.4.1, debug 3.1.0, mkdirp 0.5.1, spdx-correct 3.0.0, spdx-expression-parse 3.0.0, spdx-satisfies 4.0.0; these are not an executable historic lock. Full resolver/normalizer/SPDX functionality remains required. Dynamic error inspection/errno/stacks, auto-color, readdir order and transitive normalization/runtime details remain compatible, not authenticated identical. Architect must document implementation choices/limits. [SA-907, SA-908]
- `null` failing at include and parse errors returned as values are reconstructed behavior, not recommendations to harden. Any schema validation, fatal configuration diagnostic, or object-only restriction requires an explicit change decision.
- Existing architecture approval/PASS statements do not carry forward. Only DEC-901's compatibility decision and selected Analysis baseline apply; no dependency implementation choice or phase PASS is asserted. No remaining user clarification blocks this slice under that decision.

## Conformance Matrix

| Surface / mode / flags | Conformance | Required acceptance / evidence status |
|---|---|---|
| G-003/G-004 lines; G-005 first line | identical at original assertion scope | Original fragments, not complete captures |
| P-001..013, variants: tree/JSON/CSV/Markdown/summary | identical to committed static fixtures | Producing-stage records/assertions plus every manifest-listed mode report/stdout/stderr/status; no historical runtime guarantee |
| customFormat/customPath; default/custom/component CSV, Markdown, other listed modes | identical to static fixture cells; compatible historical behavior | M-custom-false/component/quotes fixtures plus loader/projection structural tests; false remains a column, typed arbitrary defaults preserved |
| relativeLicensePath, unknown, original csv options | identical to static fixture cells; compatible beyond them | M-relative/P-001-unknown/P-011-csv plus path/dependencyPath/option-sensitive producing-stage tests |
| any-JSON/error-as-value, key order/type/coercion, normalizer/runtime edge shapes | compatible | Full documented semantics and structural assertions; B-002 selected, not historically recovered |
| Full mode × flag × edge historic byte identity | compatible target baseline only | B-001 authenticated identity waived/unproven; practical fixture matrix is not exhaustive |
| Other feature implementations | out-of-scope for ownership only | All F-009 composition seams above remain required; no functionality dropped |
