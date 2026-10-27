# Feature Specification: Argument Parsing and Defaults

**Created**: 2026-10-26  
**Status**: Draft — acceptance baseline `static-compat-v1`; authenticated byte parity waived  
**Input**: User description: "Write specs/argument-parsing-defaults/SPEC.md for F-002. All 25 options, presence semantics, nopt grammar. Go target."

## Scope

F-002 only: transform argv into presence-sensitive options; expose the contracts of `known`, `shorts`, `raw`, `has`, `defaults`, and `parse`, with internal `clean`. The target is Go; target API/package design belongs to Architect. Depends on F-001's invocation boundary. No scanning, rendering, help generation, policy enforcement, custom-format file loading, or output delivery is implemented by this slice. These consume its options in F-003..009. [E-003; R-002]

Inputs: argv including executable/script prefixes at the source helper boundary; current process argv for `has` and omitted-argument calls; cwd; dependency-provided color support; typed-path environment (including HOME where nopt expands `~/`); optional already-parsed object for `defaults`. Outputs: parsed options, raw parser bookkeeping, Boolean presence result, or the same mutated defaults object. No application stdin, rc-file, or environment-option configuration is introduced. [E-003; ANALYSIS Inputs and Outputs/Input-Field Inventory]

### Evidence and traceability

- **E-003**: [ANALYSIS.md evidence ledger](../ANALYSIS.md), pinned `source/lib/args.js:9-98`, commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`.
- **A-CLI**: ANALYSIS §CLI option inventory, including exact schema order and absent-value semantics.
- **A-TRANS**: ANALYSIS §Value-Transformation Tables / F-002 — parser and defaults.
- **D-NOPT**: ANALYSIS §Source-Dependency Contracts / nopt (`^4.0.1`), documented against `https://unpkg.com/nopt@4.0.1/README.md`; not a recovered installed version.
- **D-COLOR**: ANALYSIS §Source-Dependency Contracts / chalk and §Input-Field Inventory, color support versus parsed color.
- **T-ARGS**: `source/tests/test.js:389-425`, static assertions for defaults. The test titled “disable color” does not assert color; the executable rule, not its title, establishes summary behavior.
- **CGC-ARGS**: CodeGraphContext `find_code(query="setDefaults", repo_path="/workspace")` located `lib/args.js:65` and caller `parse:88`; returned source confirms ordered mutation and composition. Direct pinned-file read confirms schema, helpers, and exports. CGC is not a runtime oracle.
- **B-001/B-002**: ANALYSIS §Output parity gaps, Risk Map, Open Questions, Conformance Matrix; [USE-CASES.md F-002](../USE-CASES.md).
- **APPROVAL**: [SPECS.md §Superseding user decision](../SPECS.md) and ANALYSIS §Output parity gaps supersede earlier strict-parity blocker language (including stale coordination blocker bullets). Source-derived compatibility fixtures without guaranteed historical byte parity are expressly approved.
- **FIX-PARSER**: [parser/manifest.json](../fixtures/source-derived/parser/manifest.json), five source-derived typed-value cases; **FIX-PROFILE**: [README.md](../fixtures/source-derived/README.md) and [coverage.json](../fixtures/source-derived/coverage.json), selected profile and structural limits. These are not observed source outputs.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Select options without losing intent (Priority: P1)

As a CLI user, I can supply supported options and retain the distinction between omission, false, and true for downstream behavior.

**Why this priority**: Every downstream slice consumes this contract.

**Independent Test**: Supply argv to the parser without scanning a project; inspect typed options and presence.

**Acceptance Scenarios**:

1. **Given** argv `['node','license-checker','--no-production','--development','--start','./app']`, cwd `/work`, and color support false, **When** `parse` runs, **Then** production is present and false, development is true, start is exactly `./app`, relativeLicensePath is false, direct is `Infinity`, and color is false. [E-003; A-CLI; D-NOPT]
2. **Given** argv `['node','license-checker','-h','-v']`, **When** `raw` runs, **Then** help and version are true and `shorts` contains exactly `h → ['--help']`, `v → ['--version']`; this slice does not choose an exit branch. [E-003]
3. **Given** argv `['node','license-checker','--json','--csv','--markdown','--production','--development']`, **When** `parse` runs, **Then** all five requested options remain true, color is false, and no application-level mode or production/development conflict is raised. [A-CLI; A-TRANS]
4. **Given** current argv `['node','license-checker','--no-color']`, **When** `has('color')` runs, **Then** it returns true even though parsed color is false; **Given** no color token, **When** `has('color')` runs, **Then** it returns false irrespective of the defaults value. [E-003]

### User Story 2 - Apply the same ordered defaults (Priority: P2)

As a callable consumer, I can apply the source defaults independently of argv parsing without receiving invented defaults for other fields.

**Why this priority**: Explicit defaults and un-defaulted callable scan options are distinct interfaces.

**Independent Test**: Supply objects and injected cwd/color support; check identity, values, missing keys, and repeated calls.

**Acceptance Scenarios**:

1. **Given** `{}` and cwd `/work` with color support false, **When** `defaults` runs, **Then** the same object contains exactly the added keys color=false, start=`/work`, relativeLicensePath=false, direct=`Infinity`, and production/help/json remain absent. [E-003; A-TRANS; T-ARGS]
2. **Given** `{color:true,json:true,start:'',relativeLicensePath:'yes',direct:true}`, cwd `/work`, **When** defaults runs, **Then** color=false, start=`/work`, relativeLicensePath=true, direct=0; **When** defaults runs again on that object, **Then** direct becomes `Infinity`. [E-003; A-TRANS]
3. **Given** `{summary:true,color:true,start:'relative'}`, **When** defaults runs, **Then** color remains true and start remains `relative`; summary has no structured-output color override. [E-003; A-TRANS]
4. **Given** omitted input and current argv `['node','license-checker','--direct']`, **When** defaults runs, **Then** it parses/cleans current argv, applies defaults, returns direct=0, and returns no `argv` bookkeeping. [E-003]

### User Story 3 - Retain dependency parser grammar (Priority: P3)

As a user of the existing CLI, I retain nopt grammar rather than silently receiving a different Go flag parser.

**Why this priority**: Unknown options, abbreviations, paths, and bookkeeping are observable compatibility seams.

**Independent Test**: Exercise nopt 4.0.1 documentary contracts under `static-compat-v1` without executing the source application; use typed/structural assertions for dependency-specific cells, not invented historical byte goldens. [D-NOPT; FIX-PROFILE]

**Acceptance Scenarios**:

1. **Given** argv `['node','license-checker','--blatzk=1000']`, **When** raw parsing runs under the documented nopt contract, **Then** unknown option blatzk is numeric 1000; it is not rejected. [D-NOPT]
2. **Given** argv `['node','license-checker','--blatzk','1000']`, **When** raw parsing runs under that contract, **Then** blatzk is true and `1000` remains positional rather than being consumed as its value. [D-NOPT]
3. **Given** argv `['node','license-checker','--json','false','--','--csv']`, **When** raw parsing runs, **Then** json=false, csv is absent, and `--csv` remains positional. [D-NOPT]
4. **Given** cwd `/work` and argv `['node','license-checker','--out','reports/a','--start','reports/a']`, **When** parsing runs, **Then** out=`/work/reports/a` and start=`reports/a`. [A-CLI; D-NOPT]
5. **Given** argv `['node','license-checker','--prod']`, **When** raw parsing runs, **Then** the unique abbreviation resolves to production=true; **When** clean runs on the same argv, **Then** it returns the same parsed option values but removes only `argv`. [E-003; D-NOPT]
6. **Given** each of the five FIX-PARSER cases with `<ROOT>` replaced by an absolute POSIX directory, **When** its argv is parsed (after adding two helper-boundary prefixes), or its inputOptions is passed to defaults, **Then** option presence and typed fields equal the committed expected object, interpreting `<Infinity>` as positive infinity, not a string. These assertions establish selected-baseline compliance, not original-output parity. [FIX-PARSER; E-003; APPROVAL]

### Edge Cases

- Explicit false is not absence: `--color false` suppresses support fallback; `--no-direct` becomes `Infinity` only at defaults. [E-003; D-NOPT]
- `defaults` uses JavaScript truthiness, not Boolean-only tests: `direct:'false' → 0`, `relativeLicensePath:'' → false`, `start:0 → cwd`. Null is not the undefined-object branch; no new null-to-empty-object convenience is specified. [E-003]
- Raw/clean do not apply defaults; only parse/defaults do. An empty supplied argv still uses nopt's default two-token slice. [E-003]
- Invalid known values retain dependency warning/removal behavior; assert diagnostic category/stream and option removal structurally, not historical warning bytes. Malformed/customFormat schema details remain explicit compatible limits. [D-NOPT; FIX-PROFILE]
- Repeated/ambiguous abbreviations, malformed values, and detailed bookkeeping not established by the documentary contract require declared implementation behavior and structural tests; no observed historical result is claimed. This is not a blocker demanding unavailable captures. [B-002; FIX-PROFILE; APPROVAL]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The Go target MUST preserve all 25 case-sensitive schema entries below and only the two explicit short aliases; it MUST NOT derive supported flags from incomplete help text. Example: `-v → version:true`; `--markdown → markdown:true`. [E-003; A-CLI]
- **FR-002**: `raw(args)` MUST use the supplied argv or current process argv under the source `args || process.argv` rule, with nopt's default slice of 2, and retain typed options plus `argv.remain`, `argv.original`, `argv.cooked`. Example: `['node','tool','--json'] → json:true` plus bookkeeping, without start/direct defaults. [E-003; D-NOPT]
- **FR-003**: `has(a)` MUST reparse current process argv and return whether any cooked token equals exactly `'--'+a` or `'--no-'+a`; it MUST NOT test the parsed value or a caller's earlier parsed object. Examples: cooked `['--no-color']`, query `color → true`; cooked `['--colorful']`, query `color → false`. [E-003]
- **FR-004**: Internal `clean(args)` MUST delete only the `argv` property of raw's result; `parse(args)` MUST be `defaults(clean(args))`. Example: unknown `blatzk:1000` survives cleaning; bookkeeping does not. Source exports MUST be represented as equivalent target contracts: defaults, has, raw, parse, shorts, known; clean is not a source export. [E-003; CGC-ARGS]
- **FR-005**: Defaults MUST mutate and return the supplied object according to the complete ordered table below, preserving unrelated keys and absent options. Example: `{extra:1,direct:true} →` same object with extra=1 and direct=0; a second defaults call sets direct=`Infinity`. [E-003; A-TRANS; T-ARGS]
- **FR-006**: Parser behavior MUST match the documented nopt dependency contract below rather than a generic Go flag grammar. Examples: `--blatzk=1000 → blatzk:1000`; `--blatzk 1000 → blatzk:true` and positional `1000`. No unknown-next-token override is approved. [D-NOPT; B-002]
- **FR-007**: The parser MUST preserve simultaneous flags and exact string payloads without app-level policy splitting, trimming, validation, customFormat JSON decoding, or report selection. Examples: `--packages 'a@1; b@2' → packages:'a@1; b@2'`; json+csv remain true; production+development remain true. F-005 owns failOn/onlyAllow CLI conflict enforcement; F-009 owns configuration interpretation. [A-CLI; E-003]
- **FR-008**: Defaults MUST NOT be applied automatically inside callable scan initialization. Example: supplying `{}` to that seam must not implicitly insert F-002's start/direct/color values. F-003 owns the scan implementation. [A-TRANS; ANALYSIS Entry Points]
- **FR-009**: Tests and downstream claims MUST use `static-compat-v1` and preserve B-001/B-002 provenance: B-001's authenticated-parity gate is expressly waived, not authenticated/resolved; B-002 is a selected documentary compatibility baseline, not a recovered historical lockfile. No source install/execution, fabricated captured goldens, or historical version claim is permitted. Builder MUST test committed expectations without regenerating them from target output. [R-010; R-011; APPROVAL; FIX-PROFILE]

### Complete Option Schema

Order is source schema declaration order, **not** a claimed parsed-object serialization order. `absent` means no property inserted by the application; not false, empty string, or null. Boolean/path coercion happens in nopt before defaults. [E-003; A-CLI]

| # | Exact key | Source type | After defaults if absent |
|---|---|---|---|
| 1 | production | Boolean | absent |
| 2 | development | Boolean | absent |
| 3 | json | Boolean | absent |
| 4 | csv | Boolean | absent |
| 5 | csvComponentPrefix | String | absent |
| 6 | markdown | Boolean | absent |
| 7 | out | path | absent |
| 8 | unknown | Boolean | absent |
| 9 | onlyunknown | Boolean | absent |
| 10 | version | Boolean | absent |
| 11 | color | Boolean | exact dependency `chalk.supportsColor` value, unless structured override |
| 12 | start | String | cwd |
| 13 | help | Boolean | absent |
| 14 | relativeLicensePath | Boolean | false |
| 15 | exclude | String | absent |
| 16 | customPath | path | absent |
| 17 | customFormat | literal schema `{ }` | absent |
| 18 | files | path | absent |
| 19 | summary | Boolean | absent |
| 20 | failOn | String | absent |
| 21 | onlyAllow | String | absent |
| 22 | direct | Boolean | positive `Infinity` after defaults |
| 23 | packages | String | absent |
| 24 | excludePackages | String | absent |
| 25 | excludePrivatePackages | Boolean | absent |

`shorts = {v:['--version'], h:['--help']}`. No `-j`, `-c`, or `-s` aliases are declared. `customFormat:{ }` is not an Object/JSON decoder; unsupported schema treatment is a declared compatible dependency cell, not permission to invent an application parser or omit the option. [E-003; D-NOPT; FIX-PROFILE]

### Output Contract

This slice returns in-memory values, not a report serialization. The following exact representations describe source values; they are **not captured output bytes**. [E-003; A-TRANS]

| Boundary | Exact contract | Static example |
|---|---|---|
| raw | parsed properties + `argv` with `remain`, `original`, `cooked` | `--json → json:true`; default fields not inserted |
| clean | raw minus only `argv` | `--blatzk=1000 → {blatzk:1000}` |
| parse | clean followed by ordered defaults | empty options, cwd `/work`, support=false → `{color:false,start:'/work',relativeLicensePath:false,direct:Infinity}` |
| defaults | supplied object identity retained; assignments below | `{direct:true} → direct:0 →` next call `direct:Infinity` |
| has | Boolean | cooked `--no-color`, query color → `true` |

- **Field presence**: only color/start/relativeLicensePath/direct are assigned unconditionally by defaults; all other parsed/unknown fields survive unchanged. Raw adds bookkeeping; clean removes it. Undefined differs from missing for the two explicit undefined checks. [E-003]
- **Exact literals**: bookkeeping names `argv`, `remain`, `original`, `cooked`; prefix strings `--`, `--no-`; defaults false, 0, positive `Infinity`. Infinity MUST NOT silently become JSON null or a finite depth. No license sentinels belong here. [E-003]
- **Order/aggregation**: schema order is enumerated above; cooked/remain token sequence is retained in parser order, not sorted. Full bookkeeping layout/content is a structural compatibility contract, not a captured serialization. Defaults assignment order is below. No application aggregation exists. [E-003; D-NOPT; FIX-PROFILE]
- **Whitespace/newlines/streams**: no normal stdout/file output or newline is emitted by these helpers. Invalid-known-value stderr warnings are dependency output; assert stream/category/removal, not unobserved warning bytes. [D-NOPT; FIX-PROFILE]
- **Acceptance baseline**: FIX-PARSER contains committed source-derived typed expectations, not authenticated parser/bookkeeping/warning captures. Compare typed fields and exact presence, not the JSON fixture's indentation/key serialization. B-001's authenticated-parity gate is waived under APPROVAL; missing historical evidence remains disclosed. No F-002 stream-byte golden is asserted. Byte comparisons against committed report/diagnostic files belong to their owning slices and do not prove parser coverage. [FIX-PARSER; FIX-PROFILE; APPROVAL; R-010]

#### Exact committed parser expectations

Manifest argv contains user tokens only; add two prefixes for the helper boundary. Substitute `<ROOT>` in both inputs and expectations. `<Infinity>` below is the fixture sentinel for internal positive infinity. All cases assert exact option presence, no `argv` after parse/defaults; table key order is not an emitted serialization contract. [FIX-PARSER; E-003]

| Fixture ID | argv / inputOptions | Expected typed fields |
|---|---|---|
| defaults | `['--no-color']` | `{color:false,start:'<ROOT>',relativeLicensePath:false,direct:<Infinity>}` |
| direct | `['--no-color','--direct']` | `{color:false,direct:0,start:'<ROOT>',relativeLicensePath:false}` |
| structured-color | `['--color','--json']` | `{color:false,json:true,start:'<ROOT>',relativeLicensePath:false,direct:<Infinity>}` |
| paths | `['--no-color','--start','relative-start','--out','nested/report','--relativeLicensePath']` | `{color:false,start:'relative-start',out:'<ROOT>/nested/report',relativeLicensePath:true,direct:<Infinity>}` |
| repeated-defaults | inputOptions `{color:false,start:'<ROOT>',direct:0}` | `{color:false,start:'<ROOT>',direct:<Infinity>,relativeLicensePath:false}` |

### Algorithm Fidelity

#### Complete ordered application rule table

Sequential assignments, not first-match overall; JavaScript truthiness must be preserved for caller-supplied values. `S` below is the exact support value supplied by the dependency, and `C` is cwd. [E-003; A-TRANS; CGC-ARGS]

| Step | Condition | Assignment/result | Example / fallback |
|---|---|---|---|
| 1 | parsed is `undefined` | parsed = clean(current argv) | omitted input → clean result; otherwise retain supplied object |
| 2 | parsed.color is `undefined` | parsed.color = S | `{}` with S=false → color=false; explicit false/null retained at this step |
| 3 | parsed.json OR parsed.markdown OR parsed.csv truthy | parsed.color = false | `{color:true,csv:true} → color:false`; otherwise unchanged, including summary-only |
| 4 | always | parsed.start = parsed.start OR C | `'' → C`; `'./app' → './app'` |
| 5 | always | parsed.relativeLicensePath = !!parsed.relativeLicensePath | missing → false; `'yes' → true` |
| 6 | parsed.direct truthy | parsed.direct = 0 | `true → 0`; `'false' → 0` |
| 6 fallback | parsed.direct falsy | parsed.direct = Infinity | absent/false/0 → Infinity |
| 7 | always | return parsed | same object identity; unknown properties retained |

#### Required source dependency behavior

**nopt `^4.0.1` / D-NOPT**: preserve schema/shorts parsing, default slice 2, exact case-sensitive names, unique abbreviations, Boolean presence/negation/explicit false, string versus typed-path treatment, `--` termination, retained positional arguments, unknown equals-value parsing and Boolean/null coercion, raw bookkeeping, invalid-known-value warning/removal. Examples from the documented dependency contract include:

| Input | Required value/result |
|---|---|
| `--flag` / `--no-flag` for known Boolean | true / false |
| `--flag false` for known Boolean | false |
| `--blatzk` | unknown blatzk=true |
| `--blatzk=1000` | unknown blatzk=1000 |
| `--blatzk=true` / `--blatzk=false` / `--blatzk=null` | true / false / null |
| `--out b/a/z`, cwd `/work` | out=`/work/b/a/z` |
| `--start b/a/z`, cwd `/work` | start=`b/a/z` |
| `-- --json` | positional `--json`; no parsed json option |

No complete parser algorithm is vendored or transcribed in ANALYSIS; these are its complete documented behaviors, not a claim to cover all historical nopt internals. B-002 selects nopt 4.0.1 as a documentary reference within `static-compat-v1`, not a recovered installed version. Duplicate-option resolution, ambiguous abbreviations, malformed String/path/customFormat inputs, detailed cooked normalization, and warning text remain declared compatible cells: implement the full grammar, document the chosen behavior, and test typed values/token order/error categories rather than assert unobserved historical bytes. Architect must explicitly record faithful Go reimplementation or a justified dependency choice and its conformance limits; no decision from the preserved old architecture is assumed approved. FR-006 and Story 3 bind the replacement to this contract. [D-NOPT; B-002; FIX-PROFILE]

**chalk `^2.4.1` / D-COLOR**: preserve the supplied dependency support value when color is undefined, without treating it as permission to enable rendering globally. Terminal/argv/FORCE_COLOR support detection is separate from the parsed color option. `static-compat-v1` uses non-TTY/color false by default and chalk 2.4.1 documentary references; automatic environment detection and historic support representation are compatible, not authenticated byte cells. Example: support=false, omitted color → false; support=S, explicit color=false → false; support=S, json=true → false. Test support injection/override structurally; Architect declares target support representation and detection behavior. Rendering/ANSI behavior is F-006. [E-003; D-COLOR; FIX-PROFILE]

### Key Entities

- **Option schema**: ordered 25-key declaration plus two explicit alias expansions.
- **Parsed options**: presence-sensitive typed and unknown properties, optionally carrying parser argv bookkeeping; defaults are a mutation, not a new independent configuration source.
- **Parser context**: argv, cwd, path environment, and color support input; supplied argv and current argv are distinct for `has`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Table-driven Go tests cover all 25 schema keys and both aliases, with Boolean absence/true/false, exact String payloads, and all three typed paths. [R-002]
- **SC-002**: Tests cover every application transformation-table branch, same-object mutation semantics, direct's non-idempotence, no summary color override, raw/clean/parse separation, unknown-key preservation, and presence versus value. [E-003; A-TRANS]
- **SC-003**: Dependency-contract tests cover equals versus adjacent unknown values, true/false/null coercion, unique abbreviations, terminator, path versus start, and bookkeeping/presence behavior under `static-compat-v1`. Compatible grammar edges have explicit chosen-behavior assertions, not invented source captures. [D-NOPT; B-002; FIX-PROFILE]
- **SC-004**: All five committed FIX-PARSER cases pass exact typed-field/presence checks with `<ROOT>` substitution and internal Infinity handling. Additional structural tests cover SC-001..003, since these five cases are not exhaustive parser coverage. Where sibling slices produce deterministic bytes, actual target output is compared byte-for-byte with their committed source-derived expectations, never refreshed from target output; those tests do not count as F-002 parser tests. This establishes static-compat-v1 compliance, not authenticated original-output or historical-runtime byte parity. B-001 is expressly waived, not evidenced/resolved; B-002 is the selected compatibility profile. Live differential execution remains manual/out-of-flow, never an agent gate. [R-010; APPROVAL; FIX-PARSER; FIX-PROFILE]

### Test-to-evidence mapping

| F-002 surface | Acceptance evidence / required test | Limit |
|---|---|---|
| Defaults, direct, structured color, start/out path typing, repeated defaults | FIX-PARSER `defaults`, `direct`, `structured-color`, `paths`, `repeated-defaults` | Typed fields/presence; no captured stream or serialized-object oracle |
| All 25 schema keys, `-h`/`-v`, omitted/false/true, three path keys | SC-001 table-driven structural tests using Complete Option Schema | coverage.json's report/diagnostic/config cases test consumers, not argv parsing |
| Mutation, raw/clean/parse, has, current versus supplied argv, bookkeeping | Stories 1–3 and SC-002/003 typed/token-order assertions | No full raw bookkeeping capture; do not invent serialized ordering |
| Unknown `=`/adjacent grammar, terminator, abbreviations, invalid values, customFormat schema | D-NOPT documentary examples plus declared compatible edge assertions | Historic malformed-warning bytes and unsupported-schema details not authenticated |
| Support fallback and structured override | Inject false/true/support value; test defaults independently | Auto-color/environment representation compatible; F-006 owns rendered ANSI |

All mappings use FIX-PROFILE/coverage.json limits; lack of a byte fixture never licenses dropping a functionality. [FIX-PROFILE; R-002; R-010]

## Assumptions

- The target language is Go. Equivalent public helper contracts are required; a JavaScript module ABI is not prescribed. Target representation of missing/undefined/Infinity and support values is an Architect decision constrained by this spec. [USE-CASES F-002; E-003]
- Explicitly supplied argv at the source helper seam includes two leading entries; the F-001 Go executable adapter must account for its different native argv shape rather than accidentally dropping two user options. [E-003; D-NOPT]
- Cwd is read, not changed; start remains a String and is not normalized like out/customPath/files. [A-CLI; ANALYSIS Input-Field Inventory]
- Source-derived compatibility acceptance is explicitly approved; it does not assert release/historical parity or a phase PASS. No agent may install or run the source to close evidence gaps. [APPROVAL; R-010; R-011]

## Compatibility Decisions and Retained Limits

1. **B-001 — waived, not authenticated/resolved**: Original parser/bookkeeping/warning captures remain absent. APPROVAL permits progress using committed source-derived fixtures without guaranteed byte parity; no additional approval or maintainer capture is required for this acceptance baseline.
2. **B-002 — selected baseline, not historical lockfile**: Use `static-compat-v1`, POSIX paths, non-TTY/color false/debug disabled unless explicitly tested, source application rules plus nopt 4.0.1/chalk 2.4.1 documentary references. Historical Node/direct/transitive versions remain unknown. Architect revalidates the preserved architecture; its unknown-next-token override is not approved.
3. **Compatible grammar limits**: Duplicate flags, ambiguous abbreviation details, malformed known-value diagnostics, detailed raw bookkeeping, and unsupported `customFormat:{ }` schema treatment lack authenticated full oracles. Architect records the full chosen dependency/reimplementation behavior and Builder adds structural tests; no invented historical bytes or application JSON decoder may replace that contract.
4. **Compatible color limit**: Architect declares support representation/detection at the Go seam. Preserve source undefined/fallback/override ordering under injected support; environment auto-detection has no authenticated historical-byte guarantee. These limits require disclosure and tests, not another user answer. [FIX-PROFILE; APPROVAL]

## Conformance Matrix

| Surface | Intended conformance | Evidence status |
|---|---|---|
| 25-key schema, explicit aliases, helper composition, ordered defaults | identical | source-grounded, static |
| five parser fixture cases | compatible — exact typed fields/presence against static-compat-v1 | FIX-PARSER source-derived expectations, not executed captures |
| nopt grammar and typed paths | compatible | nopt 4.0.1 documentary baseline plus structural tests; full grammar retained; historic installation unknown |
| chalk support value/environment detection | compatible | selected non-TTY default plus injected-support assertions; renderer outside F-002 |
| parser warnings/full bookkeeping | compatible | stream/category/removal and token-order/value assertions; no authenticated byte oracle; B-001 waived |
| scanning, policies, custom configuration, reports, delivery | out-of-scope for F-002 | owned by sibling specifications, not omitted from application |

Compatibility-only acceptance is expressly approved by the superseding user decision; authenticated provenance, historical byte parity and phase PASS are not claimed. The compatible rows retain functionality and expose evidence limits rather than silently omitting features. [APPROVAL; FIX-PROFILE]
