# Feature Specification: CLI invocation and argument parsing

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-001 — CLI invocation and argument parsing

## Scope

Parse process-style arguments, apply defaults, and implement help, version, mutually exclusive policy flags and comma warnings. No subcommands, meaningful positional operands or stdin are used. F-002–F-006 own scanning, transformation and policy enforcement; F-007 owns report formatting, destination, callback diagnostics, final key coloring and normal scan output. This slice hands normalized options to those slices. [SA-01]

Evidence references: [SA-01] `specs/ANALYSIS.md` Entry Points and Function Inventory; [SA-02] Stream, dispatch and exit contract; [SA-03] Source-Dependency Contracts, nopt / abbrev / osenv; [SA-04] Source Test Inventory; [SA-05] Input-Field Inventory; [SA-06] realistic fixture and its trace. All refer to the indexed source evidence recorded in that analysis.

[SA-07] Source-Dependency Contracts, F-001 nopt debug stream; [SA-08] Source-Dependency Contracts, F-001 color capability and parser gate.

## User Scenarios & Testing

### User Story 1 — Invoke and configure a scan (Priority: P1)

A user passes options to select a scan; the scanner receives normalized options.

**Why this priority**: All scan journeys require correct argument handling.

**Independent Test**: Parse the realistic fixture invocation without executing the scanner.

**Acceptance Scenarios**:

1. **Given** cwd `/audit/desk`, **When** process argv is `["node","license-checker","--start","/audit/desk","--no-color","--json","--relativeLicensePath","--customPath","/audit/layout.json"]`, **Then** the options include `start:"/audit/desk"`, `color:false`, `json:true`, `relativeLicensePath:true`, `customPath:"/audit/layout.json"` and `direct:Infinity`; no `argv` property is passed onward. [SA-01] [SA-06]
2. **Given** cwd `/audit/desk`, **When** argv is `["node","license-checker","--summ","--out","./report","--","out"]`, **Then** options include `summary:true`, `out:"/audit/desk/report"`, `start:"/audit/desk"`, `relativeLicensePath:false`, `direct:Infinity`; the positional `out` is discarded. Color is the detected support value. [SA-01] [SA-03]
3. **Given** cwd `/audit/desk`, **When** argv is `["node","license-checker","--json=false","--direct"]`, **Then** options include `json:false`, `direct:0`, `start:"/audit/desk"`, `relativeLicensePath:false`; color is the detected support value. [SA-01] [SA-03]
4. **Given** POSIX, piped stdout, no conflicting environment and `FORCE_COLOR=0`, **When** argv contains `--color`, **Then** parsed `color` is `true` but cached Chalk stdout capability is `false`; neither value overrides the other. [SA-08]
5. **Given** `DEBUG_NOPT=0` and a fresh process, **When** argv ends in `--help`, **Then** nopt emits the ordered debug calls below to stderr before the ordinary help output, stdout is empty and exit is `0`. With both debug variables absent or empty, it emits no nopt calls. [SA-07]
6. **Given** the realistic fixture and cwd `/audit/desk`, **When** its full scan argv below is parsed in the specified piped baseline, **Then** the exact selected options are as shown below, with no `argv` or other input keys. [SA-01] [SA-06] [SA-08]
7. **Given** nopt arguments `--NO-json`, **When** parsed, **Then** the case-insensitive negation prefix yields known option `json:false`; **Given** `--no-JSON`, **When** parsed, **Then** case-sensitive lookup leaves unknown key `JSON:false`, with no known `json` key. [SA-03]

### User Story 2 — Request usage or version (Priority: P2)

A user requests usage or version without scanning.

**Why this priority**: Informational invocations must be usable independently.

**Independent Test**: Invoke `-vh` and check stderr and exit status against the exact help contract below.

**Acceptance Scenarios**:

1. **Given** cwd `/audit/desk`, **When** `-vh --failOn MIT --onlyAllow ISC` is supplied, **Then** help wins; stderr equals the complete help bytes below, stdout is empty and exit status is `0`. [SA-02] [SA-03]
2. **Given** cwd `/audit/desk`, **When** `--version --failOn MIT --onlyAllow ISC` is supplied without help, **Then** stderr is `25.0.1\n`, stdout is empty and status is `1`. [SA-02]

### User Story 3 — Diagnose conflicting or comma-separated policies (Priority: P3)

A user gets an actionable early diagnostic while retaining the original policy argument.

**Why this priority**: Incorrect policy combinations must be detected before a scan.

**Independent Test**: Invoke both policy flags and inspect stderr and status.

**Acceptance Scenarios**:

1. **Given** cwd `/audit/desk`, **When** `--failOn MIT --onlyAllow ISC` is supplied, **Then** stderr is `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n`, stdout is empty and status is `1`; no scan starts. [SA-02]
2. **Given** cwd `/audit/desk`, **When** `--failOn 'MIT,ISC'` is supplied alone, **Then** the warning in the output contract is written to stderr and scanning continues with `failOn:"MIT,ISC"` unchanged. Subsequent stdout, stderr and status belong to F-006/F-007. [SA-02] [SA-04]
3. **Given** cwd `/audit/desk`, **When** `--onlyAllow 'MIT;ISC'` is supplied alone, **Then** no comma warning is emitted and scanning continues with `onlyAllow:"MIT;ISC"`. [SA-02]

### Edge Cases

- Unknown options are permitted; repeated unknowns become arrays, while repeated known non-array options use the last value. `--csvComponentPrefix` with no value becomes `""`; `--out` without a value is removed. [SA-03]
- `--json=false -- out` yields `json:false`, and raw `argv.remain:["out"]`, removed by cleaning. `--customFormat` supplied as an ordinary scalar is invalid and removed. [SA-03]
- `--out ./report` from `/audit/desk` becomes `/audit/desk/report`; path values expand `~/` using the memoized OS home. A negated non-boolean path is resolved from the string `false`; a true path is rejected. [SA-03]
- A token of two or more dashes ends parsing. `--summ` resolves uniquely to `summary`; repeated `no-` toggles negation. [SA-03]

## Requirements

### Functional Requirements

- **FR-001**: Accept `license-checker [options]` with no required options; discard the first two process argv elements and remove the nopt `argv` metadata including positional remainder. Example: `["node","license-checker","--json=false","--","out"]` → clean options `{json:false}` before defaults. [SA-01] [SA-03]
- **FR-002**: Recognize boolean options `help` (`-h`), `version` (`-v`), `production`, `development`, `unknown`, `onlyunknown`, `json`, `csv`, `markdown`, `summary`, `color`, `relativeLicensePath`, `direct`, `excludePrivatePackages`; strings `start`, `csvComponentPrefix`, `exclude`, `failOn`, `onlyAllow`, `packages`, `excludePackages`; paths `out`, `customPath`, `files`; and object descriptor `customFormat`. Example: `-vh` → `version:true, help:true`. [SA-01] [SA-03]
- **FR-003**: Reproduce nopt 4.0.3 / abbrev 1.1.1 / osenv 0.1.5 parsing behavior in the ordered table below, including permissive unknown options. Example: `--summ` → `summary:true`. A replacement MUST match this dependency contract. [SA-03]
- **FR-004**: Apply defaults in the ordered table below. Example with cwd `/audit/desk`, detected color support `true`, and `{json:true,direct:true}` → `{json:true,direct:0,color:false,start:"/audit/desk",relativeLicensePath:false}`. With `{summary:true}` instead, color remains `true`. [SA-01]
- **FR-005**: Dispatch in order help, version, conflicting policy options, comma warning, then scan. Example `-vh` → help, stderr and status as below; `--version` → `25.0.1\n` on stderr and status `1`. [SA-02]
- **FR-006**: Reject simultaneously truthy `failOn` and `onlyAllow`; otherwise warn on a comma in the single nonempty policy argument without rewriting it. Examples and precise output are below. Empty values do not trigger either branch. [SA-02]
- **FR-007**: On successful normal invocation hand options to scanning; for the source test fixture rooted at `R`, `node <R>/bin/license-checker` with ignored stdio exits `0`. The complete normal report belongs to F-007. [SA-04]
- **FR-008**: If exposed as a test seam, `has` recognizes only exact `--name` or `--no-name` in the cooked nopt array; the CLI itself does not call it. Example cooked `["--json"]` matches `json`. [SA-01]
- **FR-009**: Reproduce the nopt debug activation, exact ordered call arguments and stderr routing in the debug contract below, including logging before help/version and the full raw argv. Example `DEBUG_NOPT=0` with `--help` triggers the worked trace and exit `0`; unset or empty debug variables trigger no debug calls. [SA-07]
- **FR-010**: Reproduce supports-color 5.5.0, has-flag 3.0.0 and Chalk 2.4.2 capability decisions as specified below, independently for stdout and stderr, cache them at module initialization from original process argv, and retain Chalk's stdout state independently of the parsed `color` option. Example piped stdout with `--color` and `FORCE_COLOR=0` → Chalk capability `false`, parsed color `true`. A replacement MUST match this dependency contract. [SA-08]
- **FR-011**: Match each `no-` negation prefix case-insensitively while retaining case-sensitive lookup of the remaining option name: `--NO-json` → `{json:false}`, `--no-JSON` → `{JSON:false}` before defaults. [SA-03]

### Output Contract

These are complete early-exit output formats for any fixture, including `/audit/desk`. No fields, aggregation or sort apply. `\n` below denotes a single LF; stdout is zero bytes in every early exit. stderr has no ANSI decoration in these examples. [SA-02]

**Help**: argv `--help`; exit `0`. Stderr consists of the following exact lines, each terminated by LF, followed by the exact suffix ` \n\n` (a space, LF, LF). The blank line after the version and the blank line before `--version` are significant:

```text
license-checker@25.0.1

   --production only show production dependencies.
   --development only show development dependencies.
   --unknown report guessed licenses as unknown licenses.
   --start [path of the initial json to look for]
   --onlyunknown only list packages with unknown or guessed licenses.
   --json output in json format.
   --csv output in csv format.
   --csvComponentPrefix column prefix for components in csv file
   --out [filepath] write the data to a specific file.
   --customPath to add a custom Format file in JSON
   --exclude [list] exclude modules which licenses are in the comma-separated list from the output
   --relativeLicensePath output the location of the license files as relative paths
   --summary output a summary of the license usage
   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list
   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list
   --direct look for direct dependencies only
   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list
   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list
   --excludePrivatePackages restrict output to not include any package marked as private

   --version The current version
   --help  The text you are reading right now :)
```

**Version**: argv `--version`; stderr `25.0.1\n`; stdout `""`; exit `1`.

**Conflict**: argv `--failOn MIT --onlyAllow ISC`; stderr `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n`; stdout `""`; exit `1`.

**Warnings**, emitted before scanning, no argument rewrite:

| Input | Exact stderr contribution |
|---|---|
| `--failOn 'MIT,ISC'` | `Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n` |
| `--onlyAllow 'MIT,ISC'` | `Warning: As of v17 the --onlyAllow argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n` |
| `--failOn 'MIT;ISC'` | `""` |

Warning invocations continue into F-006/F-007; their complete report and final exit are not produced by this slice. The early-output examples above assume both nopt debug variables are absent or empty; when enabled the debug output precedes these bytes. [SA-02] [SA-07]

### Algorithm Fidelity

Ordered nopt contract [SA-03]:

| Step | Rule and example |
|---|---|
| 1 | Skip two argv entries; split `--x=y`; expand exact known options before shorthand. `--json=false` → name `json`, value `false`. |
| 2 | Expand exact `v`/`h` and all-short-letter clusters; otherwise resolve uniquely identifying long prefix. `-vh` → version and help; `--summ` → summary. Prefixes use lexical sort of distinct names, comparing each name to prior and next, accepting every prefix at or after first unique length, and the full name. |
| 3 | Toggle repeated `no-` prefixes case-insensitively; known option lookup remains case-sensitive. `--NO-json` → `{json:false}`; `--no-JSON` → unknown `{JSON:false}`. Token of only two or more dashes ends parsing; remaining words go to `argv.remain`. `-- out` → `["out"]`. |
| 4 | Boolean consumes exact next `true` or `false`, applying negation; otherwise defaults to true or false per negation. `--json=false` → false. |
| 5 | Missing string → `""`, except a terminator makes it `true` and cleaning stringifies it; option-shaped following token gives `""` and is reprocessed. `--csvComponentPrefix` → `""`. |
| 6 | Known non-array repetition: last wins. Unknown options are permitted; without `=` use boolean-style, with `=` consume value; repetition produces arrays. Cleaning trims strings; unknown types permit literal null/true/false; known booleans use numeric truthiness or false/null strings as defined by nopt. |
| 7 | Paths reject true; otherwise expand `~/` from memoized OS home and resolve absolute. Negated non-boolean path becomes false, stringifies and resolves as `false`. `--out ./report` at `/audit/desk` → `/audit/desk/report`; missing `--out` is removed. Scalar `customFormat` fails `{}` validation. |
| 8 | Raw result includes enumerable `argv` fields `remain`, `cooked`, `original` in that order; nonenumerable `toString` JSON-quotes and space-joins original. Clean removes `argv`. Example `--json=false -- out` has remain `["out"]` before clean and none after. |

Ordered default rules [SA-01]:

| Order | Rule | Example |
|---|---|---|
| 1 | Undefined input calls clean; missing color takes `chalk.supportsColor`. | `{color:undefined}` → detected value. |
| 2 | If any of `json`, `markdown`, `csv` truthy, force color false; summary alone does not. This wins over explicit color. | `{color:true,json:true}` → `color:false`; `{color:true,summary:true}` → `color:true`. |
| 3 | `start = start || cwd`. | cwd `/audit/desk`, `start:""` → `/audit/desk`; `/other` remains `/other`. |
| 4 | `relativeLicensePath = !!relativeLicensePath`. | absent → false; true → true. |
| 5 | Truthy direct → `0`, otherwise `Infinity`. | true → `0`; absent → `Infinity`. |

#### nopt diagnostic calls

At module initialization, choose the logger if `DEBUG_NOPT || NOPT_DEBUG` is a nonempty string, including `"0"`, `"false"` and `"no"`; otherwise it is a no-op. Each call is `console.error.apply(console, arguments)` on stderr, without nopt namespace, prefix, timestamp or severity. It does not change stdout or status. Full argv includes executable paths and values even after `--`. Calls occur during parsing, before defaults and before early dispatch. [SA-07]

| Order / site | Exact calls and conditions |
|---|---|
| Before slicing | `debug(types, shorthands, args, slice)` with known map, `{v:["--version"],h:["--help"]}`, entire raw argv and `2`. |
| Parse entry | `debug("parse", args, data, remain)` with sliced mutable args, initially `{}` and `[]`. |
| Token loop | `debug("arg", arg)` each iteration including visited terminator. Split first `=` after this call, resolve shorthand; lazily building `___singles` calls `debug('shorthand singles', singles)` once per shorthands object, keys `v`, `h`. Then `debug("arg=%j shRes=%j", arg, shRes)`; on truthy expansion `debug(arg, shRes)` before splice/reparse. Consumed separate values are not new iterations; a rewritten shorthand is logged on its next iteration. |
| Clean each own key | `debug("val=%j", val)` with value array; `debug("types=", type)` with type array; per string `debug("string %j", val)` before trim, then as applicable `debug("jsonable %j", val)`, `debug("convert to number", val)`, `debug("convert to date", val)`. Unknown keys bypass known-type validation. Known keys log `debug("prevalidated val", d, val, types[k])`, then validation below; on success `debug("validated val", d, val, types[k])`, else `debug("invalid: "+k+"="+val, types[k])` when no invalid handler and handler is not `false` (the app sets none). Removed key logs `debug('VAL HAS NO LENGTH, DELETE IT', val, k, type.indexOf(Array))`; retained array input logs `debug(isArray, data[k], val)` before reassignment; finally every cleaned key, including removed keys, logs `debug("k=%s val=%j", k, val, data[k])`. |
| Validation | NaN type: `debug("Poison NaN", k, val, type)`; explicitly allowed exact value: `debug("Explicitly allowed %j", val)`. Otherwise visit definitions in order String, Boolean, url, Number, path, Stream, Date, logging `debug("test type %j %j %j", k, val, types[i])` each time. Number/Date validators additionally call `debug("validate Number %j %j %j", k, val, isNaN(val))` / `debug("validate Date %j %j %j", k, val, s)`. At completion log `debug("OK? %j (%j %j %j)", ok, k, val, types[i])`; exhausted `types[i]` is undefined. Recursive array validation may repeat calls. Declared CLI options do not use Number/Date. |

Worked example, **derived from code**: fresh invocation `DEBUG_NOPT=0`, full argv `["node","license-checker","--help"]`, cwd `/audit/desk`. Selected rendering baseline: macOS POSIX Node v26.15.1, native `console.error`, no ANSI, ordinary inspect defaults and line width. Its first debug call is rendered exactly below, with LF after the closing line. This baseline was rendered with the native console using a synthetic object matching the indexed argument map; the source application was not run. The indexed source fixes the call and its arguments, while this native `path` object's exact properties are baseline-dependent. [SA-07; CGC `lib/args.js`]

```text
{
  production: [Function: Boolean],
  development: [Function: Boolean],
  json: [Function: Boolean],
  csv: [Function: Boolean],
  csvComponentPrefix: [Function: String],
  markdown: [Function: Boolean],
  out: <ref *2> {
    resolve: [Function: resolve],
    normalize: [Function: normalize],
    isAbsolute: [Function: isAbsolute],
    join: [Function: join],
    relative: [Function: relative],
    toNamespacedPath: [Function: toNamespacedPath],
    dirname: [Function: dirname],
    basename: [Function: basename],
    extname: [Function: extname],
    format: [Function: bound _format],
    parse: [Function: parse],
    matchesGlob: [Function: matchesGlob],
    sep: '/',
    delimiter: ':',
    win32: <ref *1> {
      resolve: [Function: resolve],
      normalize: [Function: normalize],
      isAbsolute: [Function: isAbsolute],
      join: [Function: join],
      relative: [Function: relative],
      toNamespacedPath: [Function: toNamespacedPath],
      dirname: [Function: dirname],
      basename: [Function: basename],
      extname: [Function: extname],
      format: [Function: bound _format],
      parse: [Function: parse],
      matchesGlob: [Function: matchesGlob],
      sep: '\\',
      delimiter: ';',
      win32: [Circular *1],
      posix: [Circular *2],
      _makeLong: [Function: toNamespacedPath]
    },
    posix: [Circular *2],
    _makeLong: [Function: toNamespacedPath]
  },
  unknown: [Function: Boolean],
  onlyunknown: [Function: Boolean],
  version: [Function: Boolean],
  color: [Function: Boolean],
  start: [Function: String],
  help: [Function: Boolean],
  relativeLicensePath: [Function: Boolean],
  exclude: [Function: String],
  customPath: <ref *2> {
    resolve: [Function: resolve],
    normalize: [Function: normalize],
    isAbsolute: [Function: isAbsolute],
    join: [Function: join],
    relative: [Function: relative],
    toNamespacedPath: [Function: toNamespacedPath],
    dirname: [Function: dirname],
    basename: [Function: basename],
    extname: [Function: extname],
    format: [Function: bound _format],
    parse: [Function: parse],
    matchesGlob: [Function: matchesGlob],
    sep: '/',
    delimiter: ':',
    win32: <ref *1> {
      resolve: [Function: resolve],
      normalize: [Function: normalize],
      isAbsolute: [Function: isAbsolute],
      join: [Function: join],
      relative: [Function: relative],
      toNamespacedPath: [Function: toNamespacedPath],
      dirname: [Function: dirname],
      basename: [Function: basename],
      extname: [Function: extname],
      format: [Function: bound _format],
      parse: [Function: parse],
      matchesGlob: [Function: matchesGlob],
      sep: '\\',
      delimiter: ';',
      win32: [Circular *1],
      posix: [Circular *2],
      _makeLong: [Function: toNamespacedPath]
    },
    posix: [Circular *2],
    _makeLong: [Function: toNamespacedPath]
  },
  customFormat: {},
  files: <ref *2> {
    resolve: [Function: resolve],
    normalize: [Function: normalize],
    isAbsolute: [Function: isAbsolute],
    join: [Function: join],
    relative: [Function: relative],
    toNamespacedPath: [Function: toNamespacedPath],
    dirname: [Function: dirname],
    basename: [Function: basename],
    extname: [Function: extname],
    format: [Function: bound _format],
    parse: [Function: parse],
    matchesGlob: [Function: matchesGlob],
    sep: '/',
    delimiter: ':',
    win32: <ref *1> {
      resolve: [Function: resolve],
      normalize: [Function: normalize],
      isAbsolute: [Function: isAbsolute],
      join: [Function: join],
      relative: [Function: relative],
      toNamespacedPath: [Function: toNamespacedPath],
      dirname: [Function: dirname],
      basename: [Function: basename],
      extname: [Function: extname],
      format: [Function: bound _format],
      parse: [Function: parse],
      matchesGlob: [Function: matchesGlob],
      sep: '\\',
      delimiter: ';',
      win32: [Circular *1],
      posix: [Circular *2],
      _makeLong: [Function: toNamespacedPath]
    },
    posix: [Circular *2],
    _makeLong: [Function: toNamespacedPath]
  },
  summary: [Function: Boolean],
  failOn: [Function: String],
  onlyAllow: [Function: String],
  direct: [Function: Boolean],
  packages: [Function: String],
  excludePackages: [Function: String],
  excludePrivatePackages: [Function: Boolean]
} { v: [ '--version' ], h: [ '--help' ] } [ 'node', 'license-checker', '--help' ] 2
```

The following LF-terminated lines immediately follow that dump, then the complete help stderr above; stdout `""`, status `0`:

```text
parse [ '--help' ] {} []
arg --help
arg="--help" shRes=null
val=[true]
types= [ [Function: Boolean] ]
prevalidated val { help: true } true [Function: Boolean]
test type "help" true "String"
test type "help" true "Boolean"
OK? true ("help" true "Boolean")
validated val { help: true } true [Function: Boolean]
k=help val=[true] true
```

#### Color capability and independent parser gate

All following rows apply to POSIX and use the exact original full process argv. `has-flag` matches exact `--`-prefixed tokens only before the first literal `--`, even if a token is another option's value; it does not recognize abbreviations, casing changes, nopt shorthand or split-value equivalents. A `---` terminates nopt parsing but is not the literal `--` barrier for capability. [SA-08]

Determine `forceColor` in this order: initially undefined; if any `--no-color`, `--no-colors`, `--color=false` is present set false; otherwise if any `--color`, `--colors`, `--color=true`, `--color=always` is present set true. Negative wins irrespective of argv order. If `FORCE_COLOR` exists, override with `length === 0 || parseInt(value,10) !== 0`: `""`, `"1"`, `"false"`, `"-1"` → true; `"0"`, `"0abc"` → false. It does not request a specific level. [SA-08]

Let `min = forceColor ? 1 : 0`. First matching row wins, separately for stdout and stderr:

| Order | Predicate | Level |
|---|---|---|
| 1 | `forceColor === false` | 0 |
| 2 | Raw `--color=16m`, `--color=full`, or `--color=truecolor` | 3 |
| 3 | Raw `--color=256` | 2 |
| 4 | stream exists, `!stream.isTTY`, and `forceColor !== true` | 0 |
| 5 | `CI` present and any of `TRAVIS`, `CIRCLECI`, `APPVEYOR`, `GITLAB_CI` present, or `CI_NAME === 'codeship'` within the CI branch | 1 |
| 6 | `CI` present without a row-5 provider | `min` |
| 7 | `TEAMCITY_VERSION` present | `/^(9\.(0*[1-9]\d*)\.|\d{2,}\.)/` matches → 1, otherwise 0 |
| 8 | `COLORTERM === 'truecolor'` | 3 |
| 9 | `TERM_PROGRAM === 'iTerm.app'` | major `parseInt((TERM_PROGRAM_VERSION || '').split('.')[0],10) >= 3` → 3, otherwise 2 |
| 10 | `TERM_PROGRAM === 'Apple_Terminal'` | 2 |
| 11 | `/-256(color)?$/i.test(TERM)` | 2 |
| 12 | `/^screen|^xterm|^vt100|^vt220|^rxvt|color|ansi|cygwin|linux/i.test(TERM)` | 1 |
| 13 | `COLORTERM` present, including empty | 1 |
| 14 | `TERM === 'dumb'`, or fallback | `min` |

Level 0 → `false`; other levels → `{level,hasBasic:true,has256:level>=2,has16m:level>=3}` in that property order. `min` is not a universal floor: an old TeamCity version returns 0 even when force is true. Chalk caches stdout's result, sets `level`, and sets `enabled = level > 0`; `chalk.supportsColor` is that stdout result. A missing parsed color defaults to that object or `false`, not its Boolean coercion. JSON/CSV/Markdown override parsed color to false, but do not alter Chalk; explicit parsed true also does not alter it. [SA-08]

Worked examples, **derived from code**; all use POSIX and exactly the listed nonconflicting environment, absent other relevant variables. `L1` means `{level:1,hasBasic:true,has256:false,has16m:false}`, `L2` means `{level:2,hasBasic:true,has256:true,has16m:false}`, and `L3` means `{level:3,hasBasic:true,has256:true,has16m:true}`. [SA-08]

| argv; stdout; environment | Chalk stdout capability | parsed `args.color` |
|---|---|---|
| no flags; piped; `TERM=xterm-256color` | `false` | `false` |
| no flags; TTY; `TERM=xterm-256color` | L2 | L2 |
| no flags; TTY; `CI='' CIRCLECI='' TERM=xterm-256color` | L1 | L1 |
| `--color=256`; piped | L2 | `true` |
| `--no-color --color=256`; piped | `false` | `true` |
| `--color`; piped; `FORCE_COLOR=0` | `false` | `true` |
| `--color false`; piped | L1 | `false` |
| `--json --color=full`; piped | L3 | `false` |
| `-- --color`; piped | `false` | `false` |

Realistic scan parse baseline, **derived from code**: cwd `/audit/desk`, POSIX, stdout and stderr piped, no relevant environment variables, no nopt debug. Full argv is `["node","license-checker","--start","/audit/desk","--no-color","--json","--relativeLicensePath","--customPath","/audit/layout.json"]`. After cleaning and defaults the complete own options object, in insertion order, is `{"start":"/audit/desk","color":false,"json":true,"relativeLicensePath":true,"customPath":"/audit/layout.json","direct":Infinity}`; no `argv` remains. Chalk stdout and stderr capabilities are each `false`; parse writes stdout `""` and stderr `""`. The next scan stage receives these options; its report and exit belong to F-007, not this parser. [SA-01] [SA-06] [SA-08]

### Key Entities

- **Normalized options**: known and permissive unknown arguments after nopt cleaning and defaults; passed to the scan.
- **Process invocation**: executable argv, cwd, home, terminal/environment state and early output streams.

## Source Test Cases

`R` denotes the source project root; assertions below are exactly what the source tests assert. FR-004 and FR-007 cover all rows, while Story 3 covers TC-002. [SA-04]

| ID | Source test name | Function or command | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | `tests/bin-test.js` should exit 0 | executable | `node <R>/bin/license-checker`, cwd R, stdio ignored | exit `0` |
| TC-002 | `tests/failOn-test.js` should give warning about commas if --failOn MIT,ISC is provided | executable | cwd R, `--failOn 'MIT,ISC'`, collect stderr | `stderr.indexOf('--failOn argument takes semicolons as delimeters instead of commas') >= 0` is `true` |
| TC-003 | should handle undefined | args defaults | `undefined` | color = `chalk.supportsColor`; start = `path.resolve(R)` |
| TC-004 | should handle color undefined | args defaults | `{color:undefined,start:path.resolve(R)}` | color = `chalk.supportsColor`; start = `path.resolve(R)` |
| TC-005 | should handle direct undefined | args defaults | `{direct:undefined,start:path.resolve(R)}` | direct = `Infinity`; start = `path.resolve(R)` |
| TC-006 | should handle direct true | args defaults | `{direct:true,start:path.resolve(R)}` | direct = `0`; start = `path.resolve(R)` |
| TC-007 | should disable color on json | args defaults | `{color:undefined,start:path.resolve(R),json:true}` | start = `path.resolve(R)` |
| TC-008 | should disable color on markdown | args defaults | `{color:undefined,start:path.resolve(R),markdown:true}` | start = `path.resolve(R)` |
| TC-009 | should disable color on csv | args defaults | `{color:undefined,start:path.resolve(R),csv:true}` | start = `path.resolve(R)` |
| TC-010 | should disable color on summary | args defaults | `{color:undefined,start:path.resolve(R),summary:true}` | start = `path.resolve(R)` |

## Success Criteria

- **SC-001**: All ten source test cases pass with the asserted inputs and expectations.
- **SC-002**: All early exit examples match byte-for-byte on both streams and status.
- **SC-003**: All examples in the parsing and default tables produce the stated normalized values.

## Assumptions and Open Questions

- Evidence-supported assumption: fixture cwd is `/audit/desk`; home expansion uses the OS home and nopt's memoization. [SA-03] [SA-06]
- Debug trace rendering assumption: modern Node native console, colors disabled, ordinary line width; whitespace, quoting, function labels and `undefined` follow the sample above. The first map dump and its wrapping, paths and possible ANSI depend on host console inspection; preserve the exact call arguments and order rather than asserting a universal native-console byte rendering. No source was run to obtain the sample. [SA-07]
- Color examples assume POSIX, the specified TTY state, and no unspecified conflicting environment. Windows-specific color handling is outside the project scope. [SA-08]
- Source test inventory does not specify complete downstream scan output for TC-001/TC-002. F-007 owns that output; the early warning bytes are specified above. [SA-04]
- Untested behavior examples marked **derived from code**: `-vh` → complete help output/status above; `--version` → `25.0.1\n`, status 1; `--summ` → `summary:true`; `--out ./report` at `/audit/desk` → `/audit/desk/report`; `--json=false -- out` → false and discarded remainder. [SA-02] [SA-03]
