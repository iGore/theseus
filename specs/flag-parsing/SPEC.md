# Feature Specification: Flag Parsing and Defaults

**Created**: 2026-12-26  
**Status**: Draft  
**Input**: F-002 — Flag parsing and defaults.

## Scope

Convert process argument vectors into typed options and defaults, including the source's `raw`, `has`, `clean`, `defaults`, and `parse` behavior. F-001 owns help/version output; F-003–F-010 own consumption of options, scanning, policy, reports and delivery. The options object is an internal contract, not a report format. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Parse flags (Priority: P1)

A user supplies options without being forced into a stricter command-line grammar.

**Why this priority**: All later CLI stages consume these values.

**Independent Test**: Parse the vectors below using a controlled current directory and color capability, without scanning.

**Acceptance Scenarios**:

1. **Given** cwd `/scan`, no color support, and the realistic fixture in `ANALYSIS.md`, **When** parsing `["node","license-checker","--start","/scan","--json","--relativeLicensePath","--customPath","/scan/format.json"]`, **Then** the complete parsed object is `{start:"/scan",json:true,relativeLicensePath:true,customPath:"/scan/format.json",color:false,direct:Infinity}`. No fixture records are inspected. [SA-002] [SA-003]
2. **Given** the same cwd and color capability, **When** parsing `["node","license-checker","--no-json","false","--csvComponentPrefix=","unbound"]`, **Then** the complete parsed object is `{json:true,csvComponentPrefix:"",color:false,start:"/scan",relativeLicensePath:false,direct:Infinity}`; the positional `unbound` is discarded. Derived from code. [SA-002] [SA-003]
3. **Given** cwd `/scan` and color capability false, **When** parsing `["node","license-checker","--json","--no-json"]`, **Then** the object is `{json:false,color:false,start:"/scan",relativeLicensePath:false,direct:Infinity}`; the last known occurrence wins. [SA-002] [SA-003]

### User Story 2 - Apply defaults (Priority: P2)

A caller gets a usable start directory, color setting, relative-path Boolean and graph depth.

**Why this priority**: These values are required even without flags.

**Independent Test**: Apply defaults to the explicit objects in TC-002–TC-009.

**Acceptance Scenarios**:

1. **Given** cwd `/scan` and color capability false, **When** defaults are applied to `{}`, **Then** the result is `{color:false,start:"/scan",relativeLicensePath:false,direct:Infinity}`. [SA-003]
2. **Given** `{color:true,start:"/scan",direct:true,json:true}`, **When** defaults are applied, **Then** the result is `{color:false,start:"/scan",direct:0,json:true,relativeLicensePath:false}`: the JSON override wins over explicit color. Without `json:true`, the same input produces `{color:true,start:"/scan",direct:0,relativeLicensePath:false}`. Derived from code. [SA-003]
3. **Given** `start:ROOT_ABS`, **When** defaults are applied to the exact inputs of TC-002–TC-009, **Then** every expected assertion in that table holds. [SA-004]

### User Story 3 - Inspect flag presence (Priority: P3)

A caller can inspect the parsed raw argument metadata and determine whether an exact cooked flag or its negation appeared.

**Why this priority**: This preserves the source helper contract without coupling it to scanning.

**Independent Test**: Supply controlled process arguments and inspect `raw`, `has`, and `parse`.

**Acceptance Scenarios**:

1. **Given** process argv `["node","license-checker","--no-json"]`, **When** calling `has("json")`, **Then** it returns `true`, even though the parsed JSON value is false. [SA-003]
2. **Given** process argv `["node","license-checker","--json"]`, **When** calling `has("csv")`, **Then** it returns `false`; `parse` removes `argv` metadata. [SA-003]
3. **Given** cwd `/scan` and process argv `["node","license-checker","--out","--json"]`, **When** calling `has("json")`, **Then** it returns `true` although `--json` was consumed as a path value and parsed `json` is absent. [SA-002]
4. **Given** cwd `/scan`, **When** `raw` receives `["node","cmd","-hv=false","pos","---","--json"]`, **Then** data is `{help:true,version:false}`, remain is `["pos","--json"]`, cooked is `["--help","--version","false","pos","--","--json"]`, original is `["-hv=false","pos","---","--json"]`, and `argv.toString()` is `"-hv=false" "pos" "---" "--json"`. Derived from code. [SA-002]
5. **Given** cwd `/scan`, **When** `raw` receives `["node","cmd","--p","--pr","--pa=a","--cs","--csv","--csvC=x","--excludeP","--excludePr"]`, **Then** data excluding metadata is `{p:true,production:true,packages:"a",cs:true,csv:true,csvComponentPrefix:"x",excludeP:true,excludePrivatePackages:true}` and remain is `[]`. Derived from code. [SA-002]
6. **Given** the named `/scan` console profile below, **When** `parse(["node","cmd"])` is called with parser debug enabled and then, in a fresh process, disabled, **Then** each invocation returns the exact options and produces the complete stderr and stdout specified in that example. [SA-002]

### Edge Cases

- `--` and any token of two or more hyphens terminate flag processing; positionals do not configure the command. [SA-001]
- Both `production` and `development` can be true; parsing does not resolve the conflict. [SA-001]
- Unknown options are not usage errors. `customFormat` is a known descriptor but CLI input is discarded by validation; programmatic objects are a separate F-003 input. [SA-001] [SA-002]
- `summary` alone does not force color off; `json`, `markdown`, or `csv` do, regardless of explicit `color:true`. [SA-003]

## Requirements

### Functional Requirements

- **FR-001**: Parse an argv vector after ignoring its first two entries; if the vector is not supplied, use process argv. Preserve nopt 4.0.3 and abbrev 1.1.1 parsing and validation behavior described in the ordered table below, including unknown options and metadata. [SA-002] [SA-003]
- **FR-002**: Recognize the complete known option names and types in the output contract, exact aliases `v → --version` and `h → --help`, and nopt's accepted abbreviations and composed shorthand. [SA-002] [SA-003]
- **FR-003**: `raw` returns nopt's options with `argv.remain`, `argv.cooked`, `argv.original` and nonenumerable `argv.toString`; `clean` removes `argv`; `parse` applies defaults to `clean`; `has(a)` checks every process argv cooked token for exact `--` + `a` or `--no-` + `a`, including consumed values and tokens after a terminator, irrespective of value. [SA-002] [SA-003]
- **FR-004**: Apply the default rules below in order. Preserve existing other option values, including unknown options, and distinguish absent/undefined from false. [SA-003]
- **FR-005**: Resolve `out`, `customPath`, `files` as nopt paths relative to cwd, expanding `~/` against home; `start` is a string and is not path-resolved by the parser. For cwd `/scan`, `--customPath ./format.json` gives `customPath:"/scan/format.json"`; `--start ./project` gives `start:"./project"`. [SA-001] [SA-002]
- **FR-006**: Preserve TC-001 through TC-010, including the limited assertions actually made by source tests. [SA-004]
- **FR-007**: Preserve parser debug calls, stderr routing and activation in the nopt contract below; the application installs no invalid handler. [SA-002]

### Output Contract

The observable output of this slice is the options mapping; it emits no report, stdout, stderr, or exit by itself when parser debug is disabled. Property insertion follows parsing and mutation order; no sorting, line indentation, quoting, or newline applies to the in-memory mapping. `Infinity` is the numeric positive-infinity value, not a string or JSON literal. Optional keys are absent unless parsed or explicitly supplied; the four defaults always add or update `color`, `start`, `relativeLicensePath`, `direct`. Raw metadata is removed from cleaned/parsed output. [SA-002] [SA-003]

| Type | Complete exact keys |
|---|---|
| Boolean | `production`, `development`, `json`, `csv`, `markdown`, `unknown`, `onlyunknown`, `version`, `color`, `help`, `relativeLicensePath`, `summary`, `direct`, `excludePrivatePackages` |
| String | `csvComponentPrefix`, `start`, `exclude`, `failOn`, `onlyAllow`, `packages`, `excludePackages` |
| Path | `out`, `customPath`, `files` |
| Empty object descriptor | `customFormat` |

### Algorithm Fidelity

The following complete fixed-descriptor dependency algorithm and derived examples are requirements. [SA-002]

### Complete nopt argument contract (F-002)

**Evidence:** `lib/args.js`, `node_modules/nopt/lib/nopt.js` (`nopt`, `parse`, `resolveShort`, `clean`, `validate`, `validateString`, `validateBoolean`, `validatePath`), `node_modules/abbrev/abbrev.js`, `node_modules/osenv/osenv.js`, `node_modules/os-homedir/index.js`. Indexed versions nopt **4.0.3**, abbrev **1.1.1**; application option names/types are listed in Inputs and Outputs. The algorithm below covers the fixed descriptor set supplied by this application. nopt's independent CLI and generic Number/Date/URL/Stream/union/Array descriptor APIs are not used; the internal default union for unknown options and arrays from repeats **are** used.

**Token pass, in order.** Work on `args = (args || process.argv).slice(2)` (empty array is truthy); preserve a separate copy as `original`. Start `data={}`, `remain=[]`. Use ordinary JS objects and original assignment/coercion, including direct property lookup before own-key checks; do not lower-case names or automatically reject unknown keys.

1. If current token matches `/^-{2,}$/`, append all subsequent tokens to `remain`, replace the current `cooked` token with `"--"`, stop. Else if length ≤1 or does not begin `-`, append the token unchanged to `remain` and continue. Positionals before the terminator do **not** end parsing.
2. For an option, split at the **first** `=` (if present): splice option and the entire suffix separately into the cooked vector, including a zero-length suffix. Remember `hadEq` for this pass only. This does not quote or protect the suffix against the normal lookahead rules.
3. Shorthand resolution strips all leading dashes in its local copy. Exact known option wins over shorthand; then exact shorthand (`v → ["--version"]`, `h → ["--help"]`); then any string entirely made of registered one-character shorthands expands each letter in order; then a known option abbreviation wins over a shorthand abbreviation; then abbreviated shorthand/final lookup. `___singles` cached on the shared shorthand object is an internal side effect of the third check. The concatenation branch does **not** count dashes despite its comment: `--hv` expands like `-hv`. Splice the result into `cooked` and reprocess from the same index if its first token differs; e.g., expansion discards the original pass's `hadEq`. No shorthand pass is repeated after stripping `no-`.
4. Strip all leading dashes from the working name (not `cooked`), initialize `no=null`, toggle for each leading case-insensitive `no-` while removing those 3 characters; next resolve a case-sensitive abbreviation of the remainder. `abbrev` sorts strings lexically, compares immediate previous/next, registers all prefixes starting at the first differing position (and always registers the full name). A prefix shared by different options is not a usage error and can become an **unknown key**. Shortest accepted spelling per known key in descriptor order: `production:pr`, `development:de`, `json:j`, `csv:csv`, `csvComponentPrefix:csvC`, `markdown:m`, `out:ou`, `unknown:u`, `onlyunknown:onlyu`, `version:v`, `color:co`, `start:st`, `help:h`, `relativeLicensePath:r`, `exclude:exclude`, `customPath:customP`, `customFormat:customF`, `files:fi`, `summary:su`, `failOn:fa`, `onlyAllow:onlyA`, `direct:di`, `packages:pa`, `excludePackages:excludePa`, `excludePrivatePackages:excludePr`. Full exact names always work; all intervening longer prefixes work. The `v` and `h` spellings ordinarily expand through shorthand first (`--no-v` instead resolves the `v` option abbreviation to `version` at this step). `p`, `cs`, `custom`, `only`, `excludeP` and uppercase `JSON` are not known names after resolution.
5. On each encounter of an **unknown own key already present in `data`**, wrap its existing scalar in an array once; enable append for this and every later occurrence. No known descriptors in this CLI are arrays: known options overwrite as encountered, **including** invalid values that will be removed later; never fall back to an earlier valid value. Append is based on the resolved name, including negation and case-sensitive identity.
6. Select Boolean branch if there was any `no-` (even count also selects this branch), the descriptor is Boolean, or `typeof argType === 'undefined' && !hadEq`. The generic nopt null/Boolean/array-type alternatives do not occur under these descriptors. Initial value `!no`; consume lookahead only if raw token is exactly `"true"` or `"false"`, convert via JSON.parse, invert that explicit value iff `no` is true. Unconsumed lookahead is next iteration. Example: `--json=0` sets `json:true` and leaves `"0"` as a positional; validator's numeric string rule does not make this syntax false. `--no-no-start value` sets raw Boolean `true` for the String descriptor, cooks `start:"true"` during validation, and leaves `"value"` positional.
7. Otherwise read next token. For String descriptor: missing lookahead sets `""`; `/^-{1,2}[^-]+/` sets `""` and backs up one index so the option-like token is revisited, even if it originally came after `=`. Next, in every non-Boolean branch, if lookahead is truthy and matches `/^-{2,}$/`, set it to `undefined` and back up to revisit as a terminator. Assign `true` if lookahead is `undefined`, otherwise assign lookahead (including `""`), then advance past the consumed position (the earlier backup cancels that advance). Paths, `customFormat`, and unknown `=` options have **no** String-specific option-like lookahead guard.

**Cleanup and wrapper.** Visit `Object.keys(data)` in JS order; skip key `argv` (nopt replaces it with metadata afterward). Treat scalars as temporary one-element arrays; remember original array shape. Effective type list for unknowns is `[false,true,null,String,Array]`. Trim every string. Parse exact `"null"` if descriptor allows null, `"true"` if descriptor allows `true` or Boolean, and `"false"` if descriptor allows `false` or Boolean, in that order. With these types `"null"` is a string for Boolean validation (where it becomes false), String and Path; only unknown `"null"` becomes actual null. No numeric/date coercion of unknowns, despite source comment. Unknowns now pass unchanged; knowns validate:

| Known descriptor | Cleanup rule and results |
|---|---|
| String | `String(val)`; exact textual `"true"`, `"false"`, `"null"` remain strings, as do `""` and Boolean-origin values converted to those literals. |
| Boolean | Boolean wrapper → `.valueOf()`; string → if `!isNaN(val)` then `!!(+val)`, else exact `"null"` or `"false"` → false, else true; non-string → `!!val`. Raw CLI Boolean branch normally supplies a Boolean directly. |
| Path | Actual `true` rejects; actual `null` accepts unchanged (not producible with this descriptor from string argv); otherwise `String(val)` and `path.resolve(home,val.substr(2))` only if a truthy home and `/^~\//` matches on Unix, else `path.resolve(val)`. `osenv.home` memoizes `os-homedir`, which uses native `os.homedir` if available; fallback on Darwin is `HOME`, else `/Users/` plus first truthy `LOGNAME`, `USER`, `LNAME`, `USERNAME`, else null; Linux fallback is `HOME`, else `/root` if uid 0, else `/home/` plus same user lookup or null. `""` → cwd; negated `false` → path `false` under cwd; `~` alone is not expanded. |
| Empty object (`customFormat`) | No type definition matches `{}` and argv cannot supply that same object by strict identity. Every CLI value rejected, even a JSON-looking string, a bare flag, or negated form; an apparent next option can still be consumed during the token pass. |

Reject removes that value; if no survivors and the descriptor doesn't allow Array, delete the key. If originally an array retain array shape, else take first. nopt attaches enumerable `argv` with fields in order `{remain,cooked,original}`; nonenumerable `argv.toString()` is `this.original.map(JSON.stringify).join(" ")` (individual token quoting, not shell escaping). `cooked` reflects only the splices/terminator replacement, not name canonicalization, trimming, type coercion, or positionals removed. `lib/args.js:clean` deletes `argv`; `parse` applies defaults in order color capability when undefined → color false if JSON/Markdown/CSV truthy → `start || process.cwd()` → `!!relativeLicensePath` → truthy direct becomes `0`, otherwise `Infinity`. `defaults(undefined)` cleans current process argv first; supplied objects are mutated directly. `has(a)` always parses process argv (not a caller vector), finds exact cooked `--<a>` or `--no-<a>` anywhere, even after a terminator or as a consumed value, independent of validation and Boolean value. Thus `has('json')` cannot infer truth of parsed `json`, and `--j` leaves `has('json')` false unless some exact cooked token also occurs.

**Worked raw traces (derived, not executed).** In every row input is the tail after the two ignored slots. `original` is the input tail exactly; `cooked` is unchanged except where expressly shown. `data` omits `argv` to fit the table; `remain` defaults to `[]` unless shown. Assume Unix cwd `/scan`, home `/home/analyst` for path rows. Invalid fields are absent, not null.

| Input tail | `data`; metadata effects |
|---|---|
| `[]` | `{}`; all three metadata arrays empty, `argv.toString()` returns `""`. |
| `["-hv=false","pos","---","--json"]` | `{help:true,version:false}`; cooked `["--help","--version","false","pos","--","--json"]`; remain `["pos","--json"]`. `argv.toString()` returns the text `"-hv=false" "pos" "---" "--json"` (quotes included). |
| `["--hv","--no-h","--no-v","--No-no-JSON","--j"]` | `{help:false,version:false,JSON:true,json:true}`; cooked first entry becomes two entries `"--help","--version"` only. `--no-h` and `--no-v` resolve via known-option abbreviations after negation, so there are no `h`/`v` keys. |
| `["--p","--pr","--pa=a","--cs","--csv","--csvC=x","--excludeP","--excludePr"]` | `{p:true,production:true,packages:"a",cs:true,csv:true,csvComponentPrefix:"x",excludeP:true,excludePrivatePackages:true}`; equals tokens split; prefixed spellings stay in cooked. |
| `["--x","--x= false ","--x=null","--no-x","--x=007","--x=","--x=hello=world"]` | `{x:[true,false,null,false,"007","","hello=world"]}`; every equals token splits, including leading/trailing whitespace in cooked values; no positions left. |
| `["--json","--no-json","--json=0","--unknown"," false "]` | `{json:true,unknown:true}`; cooked `["--json","--no-json","--json","0","--unknown"," false "]`; remain `["0"," false "]`. |
| `["--start","--json","--packages=-x","--no-exclude","--start","---","--csv"]` | `{start:"true",json:true,packages:"",x:true,exclude:"false"}`; cooked `["--start","--json","--packages","-x","--no-exclude","--start","--","--csv"]`; remain `["--csv"]`. The first `start` got `""`; the last, before terminator, gets Boolean true then String `"true"`. A lone terminal `["--start"]` gives `{start:""}` before defaults. |
| `["--out=","--files","~/licenses","--customPath","null"]` | `{out:"/scan",files:"/home/analyst/licenses",customPath:"/scan/null"}`; cooked has separate `["--out",""]`. |
| `["--out","--json","--no-files","--customPath","--","tail"]` | `{out:"/scan/--json",files:"/scan/false"}`; `customPath` receives actual true then is deleted; remain `["tail"]`. `--json` is consumed as a filename, not parsed as Boolean, but `has('json')` would still see it in cooked. |
| `["--out","report","--out"]` | `{}`; last `out` lacked a value, replacing and then dropping the earlier valid path. |
| `["--customFormat","--json","--customFormat={}","--csv"]` | `{csv:true}`; first customFormat consumes `"--json"` and second consumes `"{}"`; key finally dropped. Cooked contains both consumed values. |
| `["--x=--","after"]` | `{x:true}`; cooked `["--x","--","after"]`; remain `["after"]`. The lookahead terminator is reconsidered as its own token. |
| `["--start","/scan","--json","--relativeLicensePath","--customPath","/scan/format.json"]` | Realistic fixture: raw known fields `start:"/scan",json:true,relativeLicensePath:true,customPath:"/scan/format.json"`; parse drops metadata, adds `color:false`, `direct:Infinity`. |

**Diagnostics.** Missing path values, invalid `customFormat`, ambiguous abbreviations and normal unknowns do not cause nopt usage/errors or exit. At dependency load, any truthy `DEBUG_NOPT` or `NOPT_DEBUG` (including `"0"`/`"false"`) switches the debug function from noop to `console.error.apply(console,arguments)`; there is no special diagnostic prefix. Application does not install `nopt.invalidHandler`. Whole-call format strings and values follow these exact sequences (semicolon separates calls; console supplies its usual formatting and one LF per call):

- Entry `debug(types, shorthands, args, slice)` before slicing. Token pass: `debug("parse",args,data,remain)` once, `debug("arg",arg)` each iteration; when building shorthand cache `debug('shorthand singles',singles)` once; for option `debug("arg=%j shRes=%j",arg,shRes)`, then `debug(arg,shRes)` if shorthand expansion was returned.
- For each key except `argv`: `debug("val=%j",val)` (temporary array); `debug("types=",type)`; for each string before trim `debug("string %j",val)`; on exact literal conversion `debug("jsonable %j",val)`; known validation `debug("prevalidated val",d,val,types[k])`; validation tries each typeDef in order `String,Boolean,url,Number,path,Stream,Date`, logging `debug("test type %j %j %j",k,val,types[i])` until successful or exhausted (exact-value validation shortcut logs `debug("Explicitly allowed %j",val)` instead). After these attempts, `debug("OK? %j (%j %j %j)",ok,k,val,types[i])` (loop index at exit, possibly undefined, value may be undefined after rejected validator). On success `debug("validated val",d,val,types[k])` logs original cleanup value and validator-result dictionary, in that parameter order; on failure default `debug("invalid: "+k+"="+val,types[k])`. Final branch logs `debug('VAL HAS NO LENGTH, DELETE IT',val,k,type.indexOf(Array))` on deletion or `debug(isArray,data[k],val)` on array replacement, then always `debug("k=%s val=%j",k,data[k])`.
- Example observable diagnostic messages with debug enabled: `--customFormat=bad` emits `invalid: customFormat=bad {}` followed by the deletion trace and final `k=customFormat val=undefined` on current Node console conventions. With debug disabled, those lines do not exist. Diagnostic class/message from non-string programmatically supplied argv tokens is outside normal process argv (e.g. numeric token hits `arg.match` and throws TypeError); no parser code catches such exceptions. Console object presentation can vary with Node; exact format strings/values and stream above are from code, not a byte claim about an unpinned Node version.

**Complete debug example — `/scan`, named `Node-26 shallow-console` profile, derived from code.** Call the parser directly, not the full CLI: cwd `/scan`; argv `["node","cmd"]`; Chalk capability `false`; fresh nopt module per case; no other diagnostics. Install a Node 26-style `Console` whose stderr is the captured stream and whose `inspectOptions` are `{depth:-1,colors:false}` before calling the parser. This controlled console profile is an explicit test assumption, not a claim about default console formatting or a historical runtime. The `parse` result in both cases is exactly `{color:false,start:"/scan",relativeLicensePath:false,direct:Infinity}`; stdout is `""`, the call returns normally, and there is no process exit at this helper boundary. [SA-002] [SA-003]

- Debug off: both `DEBUG_NOPT` and `NOPT_DEBUG` unset at module load; complete stderr is `""`.
- Debug on: `DEBUG_NOPT="1"` and `NOPT_DEBUG` unset at module load; complete stderr is exactly `"[Object] [Object] [Array] 2\nparse [] {} []\n"`. The first line is the entry call with the nonempty known-descriptor object, shorthand object, complete two-element argv, and slice `2`; the second is the token-pass call with empty sliced argv, empty data and empty remain. No cleanup-key calls occur. Each line ends in LF. [SA-002]


**Defaults, ordered** (`undefined` means missing or JS undefined; examples use cwd `/scan`): [SA-003]

| Order | Condition → result | Positive and negative example |
|---|---|---|
| 1 | `color === undefined` → `chalk.supportsColor`; otherwise preserve color. | capability false: `{}` → `color:false`; `{color:true}` → `color:true` at this step. |
| 2 | truthy `json` OR `markdown` OR `csv` → `color:false`; otherwise leave step 1 result unchanged. | `{color:true,json:true}` → false; `{color:true,summary:true}` → true. |
| 3 | falsy `start` → cwd; otherwise preserve. | `start:""` → `"/scan"`; `start:"./x"` → `"./x"`. |
| 4 | `relativeLicensePath = !!relativeLicensePath`. | absent → false; true → true. |
| 5 | truthy `direct` → numeric `0`; otherwise → `Infinity`. | true → `0`; false or absent → `Infinity`. |

Collision: `{color:true,json:true,summary:true}` produces `color:false`: step 2 overrides the preserved explicit color; summary does not reverse it. [SA-003]

`chalk.supportsColor` is the source dependency used as the default, with environment/TTY capability behavior described in `ANALYSIS.md` § Source-Dependency Contracts, Chalk. Preserve its value, which need not be a Boolean when enabled, rather than replacing it with an unconditional constant. TC-002 and TC-003 exercise equality to that dependency. [SA-002] [SA-004]

## Source Test Cases

All tests below are `tests/test.js`; `ROOT_ABS = path.resolve(path.join(__dirname,'../'))`. TC-002–TC-009 are under `should parse with args`; assertions listed are exact, not strengthened descriptions. [SA-004]

| ID | Source test name | Function | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | custom formats / should create a custom format using customPath | `parse` / `init` | Append `--customPath ./customFormatExample.json` to process argv; parse; set `start` to root; remove appended tokens; invoke init | `assert.notEqual(customFormatContent, undefined)` and `assert.notEqual(customFormatContent, null)`; for each output record and each format key, `assert.notEqual(filtered[licenseItem][definedItem], 'undefined')` (string literal). `assert.notEqual` uses loose inequality, not `!==`. |
| TC-002 | should handle undefined | `defaults` | `undefined` | `color == chalk.supportsColor`; `start == ROOT_ABS`. |
| TC-003 | should handle color undefined | `defaults` | `{color:undefined,start:ROOT_ABS}` | `color == chalk.supportsColor`; `start == ROOT_ABS`. |
| TC-004 | should handle direct undefined | `defaults` | `{direct:undefined,start:ROOT_ABS}` | `direct == Infinity`; `start == ROOT_ABS`. |
| TC-005 | should handle direct true | `defaults` | `{direct:true,start:ROOT_ABS}` | `direct == 0`; `start == ROOT_ABS`. |
| TC-006 | should disable color on json | `defaults` | `{color:undefined,start:ROOT_ABS,json:true}` | `start == ROOT_ABS`. |
| TC-007 | should disable color on markdown | `defaults` | `{color:undefined,start:ROOT_ABS,markdown:true}` | `start == ROOT_ABS`. |
| TC-008 | should disable color on csv | `defaults` | `{color:undefined,start:ROOT_ABS,csv:true}` | `start == ROOT_ABS`. |
| TC-009 | should disable color on summary | `defaults` | `{color:undefined,start:ROOT_ABS,summary:true}` | `start == ROOT_ABS`. |
| TC-010 | custom formats / should create a custom format using customPath (parse portion) | `parse` | Same argv and mutation as TC-001 | Same whole-test assertions as TC-001; no separate parsed-path assertion. |

TC-001 and TC-010 reference the same source test, not separate tests. The following evidence and deterministic reconstruction do not assert historical environment values. [SA-004]

**F-002 TC-001 / TC-010 runner-dependent customPath invocation.** The source test appends exactly `["--customPath","./customFormatExample.json"]` to the **running test process's existing** `process.argv`. It calls `args.parse()` (not `raw`), then overrides `args.start = path.join(__dirname, '../')`, pops only the two appended tokens from process argv, and passes the parsed object to `checker.init`. `init` synchronously adds `customFormat = parseJson(options.customPath)` if that argument survived parsing. The callback reads the reference format independently with `path.join(__dirname,'./../customFormatExample.json')`, not with the parser's resolved path. The file text is tested with `assert.notEqual(customFormatContent, undefined)` and `assert.notEqual(customFormatContent, null)`; for every observed record and reference-format key the test uses `assert.notEqual(filtered[licenseItem][definedItem], 'undefined')` (the string, **not** JS undefined). It asserts neither raw metadata nor parsed path/color/cwd, no result contents or cardinality, and no callback success/error value. `package.json`'s `jenkins-mocha ./tests/*.js` script is launch intent, not the actual process argv observed inside the runner; shell glob expansion, wrapper/runner mutation of argv, cwd, run path, Chalk's initial environment/TTY and installed graph are not fixed by this test. The separate `args.defaults` test comparing `start` to `ROOT_ABS` supports a root-cwd suite assumption, but does not capture TC-001 runner argv.

Let `A` be the preexisting runner tail (`process.argv.slice(2)`), `C` its cwd, `R` the source root, and `K` the Chalk capability value at dependency load. In all environments `raw().argv.original` during the call **would** be `A.concat(['--customPath','./customFormatExample.json'])`; `cooked` and `remain` depend on the token pass over that full tail, and TC-001 never retains any of these arrays. If `A` reaches its end without termination or swallowing the appended flag (e.g. no open Path option at the end), the last `customPath` wins and resolves to `path.resolve(C,'./customFormatExample.json')`; this equals the independent reference path if `C=R`. `A` may also contribute arbitrary parsed options; a prior `--` instead leaves the appended pair in `remain`, and an outstanding `--out` can consume `"--customPath"` as a filename. Do not recover invented values for `A`, `C`, `K`, or the final record graph.

**Deterministic reconstruction under explicit inputs, not a purported capture or stronger source assertion.** Source-root path `/fixture`, test directory `/fixture/tests`, cwd `/fixture`, preexisting process argv `["/node","/runner","./tests/test.js"]`, no debug, Chalk supportsColor `false` (e.g. forced off before module load). Immediately after push:

```text
process.argv = ["/node","/runner","./tests/test.js","--customPath","./customFormatExample.json"]
raw data = {customPath:"/fixture/customFormatExample.json"}
argv.remain   = ["./tests/test.js"]
argv.cooked   = ["./tests/test.js","--customPath","./customFormatExample.json"]
argv.original = ["./tests/test.js","--customPath","./customFormatExample.json"]
argv.toString() = "\"./tests/test.js\" \"--customPath\" \"./customFormatExample.json\""
parse result = {customPath:"/fixture/customFormatExample.json",color:false,start:"/fixture",relativeLicensePath:false,direct:Infinity}
init input after explicit assignment and the two pops = {customPath:"/fixture/customFormatExample.json",color:false,start:"/fixture/",relativeLicensePath:false,direct:Infinity}
```

In the example `/fixture/` is the Unix `path.join(__dirname,'../')` result with trailing separator, not the `process.cwd()` default. `parseJson` adds the object from `customFormatExample.json` during `init`; it is not part of nopt output. Keep `Infinity` numeric, not a JSON string or null. 

## Success Criteria

- **SC-001**: All listed source assertions and acceptance scenarios pass under their stated inputs.
- **SC-002**: The parser preserves the complete dependency contract for known/unknown flags and all five default stages.

## Assumptions

- The pinned application is license-checker 25.0.1; the indexed dependency evidence is nopt 4.0.3 and abbrev 1.1.1, not a claim that the source manifest locks those versions. [SA-001] [SA-002]
- The `/scan` example is a static, unexecuted fixture; cwd and disabled color support are explicitly controlled for deterministic examples. [SA-001] [SA-002]
- Historical test installation and its graph are environment-specific; TC-001 retains the source assertion without inventing its package records. [SA-004]

- The deterministic TC-001 reconstruction assumes root cwd, a known runner tail, disabled parser debug and disabled color support solely as controlled inputs; the real test does not establish these values. [SA-004]

## Open Questions

None for the reconstructed fixed-descriptor parser. Historical runner arguments, terminal capability, runtime console presentation and installed package graph are not fixed by the source test; use the explicit controlled reconstruction above instead of treating it as a capture. [SA-004]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-002; `specs/ANALYSIS.md` § Entry Points, § Inputs and Outputs, § Realistic fixture.
- **SA-002**: `specs/ANALYSIS.md` § Source-Dependency Contracts, nopt and Chalk; § Dependency Notes.
- **SA-003**: CodeGraphContext indexed `/workspace/lib/args.js`, full file; `raw`, `has`, `clean`, `setDefaults`, `parse`.
- **SA-004**: `specs/ANALYSIS.md` § Source Test Inventory, Main integration and helper tests.
