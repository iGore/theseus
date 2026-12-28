# Analysis — license-checker

## Scope

The local installed-npm-package license reporting CLI, `license-checker` **25.0.1**, source commit **`de6e9a42513aa38a58efc6b202ee5281ed61f486`** (workspace `AGENTS.md` pins the commit; indexed `package.json` supplies the version). Includes CLI-reachable library behavior, filesystem discovery, reports and policy checks; direct JS exports are evidence and test entry points, not a requirement for Node interoperability. `lib/stack.js` and `scripts/contrib.js` are not on the CLI call chain; release automation and unsupported platforms are out of scope. Evidence below comes from CodeGraphContext, not a source execution.

## Entry Points

`license-checker [options]`, or `node bin/license-checker [options]`; no subcommands, meaningful positional operands, plugin dispatch or stdin. `package.json` maps the executable to `./bin/license-checker` (Node shebang), JS `main` to `./lib/index.js`; JS `init(options, callback)` takes raw options and does **not** apply CLI defaults. `bin/license-checker` requires checker and parses before any dispatch.

### Argument surface

Types below come from `lib/args.js`; unless specified, keys are absent by default and none are required. No mutual exclusion except the truthy `failOn`/`onlyAllow` pair.

| Type | Options and role |
|---|---|
| Boolean | `--help` (`-h`), `--version` (`-v`), `--production`, `--development`, `--unknown`, `--onlyunknown`, `--json`, `--csv`, `--markdown`, `--summary`, `--color`, `--relativeLicensePath`, `--direct`, `--excludePrivatePackages` |
| String | `--start` (folder, defaults on falsy to cwd), `--csvComponentPrefix`, `--exclude`, `--failOn`, `--onlyAllow`, `--packages`, `--excludePackages` |
| Path | `--out`, `--customPath`, `--files` (absolute via nopt, `~/` expansion) |
| Object type descriptor `{}` | `customFormat` exists in known map but ordinary argv values fail validation; actual custom configuration enters through `--customPath` or JS object option. |

`raw` takes full process-style argv; nopt discards the first two elements. `clean` removes `argv` incl. positional remainder. `setDefaults`: if input is undefined call `clean`; set missing color from `chalk.supportsColor`; force false if any of JSON/Markdown/CSV selected (not summary); `start = start || process.cwd()`; `relativeLicensePath = !!relativeLicensePath`; truthy `direct` → `0`, otherwise `Infinity`. `has` recognizes exact `--name` or `--no-name` in nopt's cooked array, but CLI does not call it.

F-001 has two independent mechanisms: nopt debug logging runs **during parse before any early exit**, and Chalk capability is computed at module load from the **original process argv**, not from nopt's parsed options. The exact debug call sequence and the ordered capability rules are in [Source-Dependency Contracts](#source-dependency-contracts). F-001 exports the parsed color gate and must preserve the separate library capability state; F-007 owns actual key decoration and output routing.

### Stream, dispatch and exit contract

1. Truthy help wins over version, conflict checks and scan. Stderr first `license-checker@25.0.1\n`, then the following array joined with LF (initial and final empty element), followed by console's argument separator space and literal LF second argument, then console's own LF. Exit **0**.

```text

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

2. Truthy version prints `25.0.1\n` to **stderr**, exits **1**. Truthy failOn and onlyAllow prints `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.` plus LF to stderr and exits **1**. Otherwise if the one nonempty argument contains a comma anywhere, stderr gets `Warning: As of v17 the --<argName> argument takes semicolons as delimeters instead of commas (some license names can contain commas)` plus LF, proceeding without rewriting it (`argName` is `failOn` or `onlyAllow`).
3. `init` logs `scanning %s` to the optional debug namespace `license-checker:log` (stdout) even before custom config is read. Resolver can also call this logger with `"unmet dependency"` and `<path> requires <dep>@'<range>' but will load\n<found.path>,\nwhich is version <version>`. Nonempty error at end of `init`: `license-checker:error` (stderr if enabled), callback gets it, CLI prints `Found error` and then the Error (stderr, separate writes); rendering continues. If no records *after onlyunknown but before exclusions*, create `Error('No packages found in this path..')`, superseding resolver error if flatten succeeded; the callback does not check `err` before attempting `flatten`, so a resolver failure with undefined graph can throw before this diagnostic. Empty after exclusions alone is not an error. CLI does not set a failure status on a callback error; normal completion is **0**.
4. First policy breach terminates before rendering (see rules below); checks happen before the final recoverable error callback. Unhandled exceptions (bad input shapes, file I/O, invalid exclusion expression, etc.) go to stderr with **1**; stack excerpts, call sites and runtime banners are not parity requirements.
5. Before rendering, color-key rewrite if `args.color && !args.out && !(args.csv || args.json || args.markdown)`. For each original key snapshot: split on `@`, use only `[0]` and `[1]`, set `json[chalk.blue(parts[0]) + chalk.dim('@') + chalk.green(parts[1])] = json[key]`, then delete original. Identical rewrite deletes the entry; collision can overwrite prior data, e.g. scoped keys drop version and use empty prefix. Executes even for summary or `--files`; `--out` gates key-coloring even if `--files` wins. License value coloring by `init` is separate and **not** gated by `--out`.
6. Render precedence JSON > CSV > Markdown > summary > tree. Then `files` > `out` > stdout. `--files` still causes the chosen formatter to run first but discards its output; asFiles creates output dir even if empty; for each truthy existing `licenseFile`, read as Buffer and write raw bytes to `path.join(outDir, moduleName + "-LICENSE.txt")`, recursively creating parent directories. Relative `licenseFile` is resolved by filesystem calls against cwd, **not** against scan root. No normal stdout. Missing file → stderr `no license file found for: <moduleName>\n` and continue. Existence isn't isFile here; directory / permissions failures propagate. `--out` mkdirp(dirname), overwrite UTF-8 raw formatted string; success silent. Stdout uses `console.log(formattedOutput)` and adds LF.

## Inputs and Outputs

Inputs: argv, working directory, installed npm layout, package metadata and readme/license/notice contents, optional read-only custom JSON, environment and terminal state. No network resolution, npm invocation or version lookup is performed. Outputs: ordered package records (or aggregated counts), five report types, optional individual license copies, informational/debug/error writes, status. Library outputs callback `(inputError|null, restrictedObject)` and formatting helpers return raw text; `print` logs the tree and `asFiles` writes files.

## Input-Field Inventory

Location `I` below = `lib/index.js`; manifest denotes the **normalized** result of `read-package-json` and `read-installed`, not an unprocessed JSON map. Line references are source anchors, not target requirements.

| Key / source | Default flow and overrides | Test evidence |
|---|---|---|
| `name`, `version` (manifest) | Normalizer trims name, cleans valid loose semver, absent fields → `""`; invalid name or version yields a manifest-read error. `I:31,255` builds key and deletes nameless/versionless row after traversal. Custom string fields can expose both. | `tests/test.js` abbrev keys & custom results; `tests/packages-test.js` exact selectors |
| `dependencies`, `optionalDependencies`, `bundleDependencies`/`bundledDependencies`, `devDependencies`, `peerDependencies` | Resolver normalizes declared specs, creates graph edges, merges optionals into required lookup, prunes unresolved optionals; root/link dev reachability depends on `dev`, peer reachability applies regardless. `I:235–254` only follows resolved dependencies object; unresolved range strings yield nameless temporary records, removed. With custom output `dependencies` is normally a truthy non-string, not exported as raw graph. | Development smoke test; detailed resolver cases untested by app |
| `path`, `realPath`, `realName`, `link`, `parent`, `depth`, `_dependencies`, `extraneous`, `root`, `invalid`, `peerInvalid` (resolver) | Resolver preserves a truthy manifest `path`, otherwise folder; actual realpath, traversal name/depth, optional symlink link or nonlink parent, and reachability flags are computed separately. `I:46` production prunes extraneous; development prunes non-extraneous, non-root. `I:91,108–109` adds `dependencyPath` for **every** accepted record with `unknown`, and regular `path` if included and string. Root `json.path` is relative-file base only when requested. Invalid/peerInvalid not rejection criteria. | `tests/test.js` error handler, absolute/relative paths; direct/root/invalid interaction untested |
| `private` (manifest) | Truthy → `private: true` at `I:37–39`; **unconditional override** at `I:323–325`: replace `licenses` with `UNLICENSED` even if manifest gave valid SPDX, optionally colored; `excludePrivatePackages` only controls later deletion. Custom loop may replace `private` with a truthy string or a fallback if original value falsy; later checks use resulting field. | `tests/test.js` “should reconise private modules” and `tests/packages-test.js` “should exclude private packages from the output” |
| `license`, `licenses`, each element's `type`, `name` | Truthy singular wins; else plural. Shaped per ordered transformations below. **Unconditional overrides**: qualifying files may replace missing, `UNKNOWN` or custom classification at `I:166–172`; falsy result → `UNKNOWN` at `I:327–329`; private takes precedence as above. `unknown` is a distinct optional guessed-license override at `I:330–337`. | `tests/test.js` custom URL, file reference, locale precedence, private, exclusion fixtures |
| `readme`, filesystem README | Normalizer can infer from matching actual file, with sentinel `ERROR: No README data found!`; `I:114–119` **unconditionally with respect to flags** reloads exact `README.md` if readme falsy or has case-insensitive `no readme data found` and file exists; classification only if no truthy licenseData. README may also be a normal license file candidate; guessed README may prevent later LICENSE content from changing classification. | locale/private fixtures indirectly; collision/reload untested |
| `repository` (object `.url` or string), `repositories[0]` | Dependency normalizes string → `{type:"git",url:...}` and **unconditionally** substitutes `repositories[0]` when truthy `repositories`; hosted rep rewrite precedes application. `I:60–67` **unconditionally with respect to flags** normalizes an included URL via five ordered rewrites; custom `repository` fallback can override app result only if original normalized property falsy. | Abbrev CSV/Markdown; exact rewrite sequences untested |
| `url`, `url.web`, `author.name`, `author.email`, `author.url` (and aliases `.mail`, `.web`, author string) | `I:70–85`: included truthy object `url` supplies `url.web` (possibly undefined); included truthy normalized author fields supply publisher/email and **unconditionally override** an earlier url with author.url (subject only to custom include, not a URL CLI flag). Author normalization stringifies then reparses structured aliases. | Copyright test suppresses email/publisher but does not assert those fields; override untested |
| Any custom key; `description`, `licenseModified`, `licenseFile`, `licenseText`, `copyright`, `noticeFile` | Read custom JSON before traversal; `false` is exact suppression where `include()` consulted. `I:95–106` truthy normalized string overrides fallback; truthy non-string skips assignment, falsy uses fallback (arbitrary JSON values, except false suppression). Description may be derived by read-package-json; application does not compute `licenseModified`. `I:108,177,181,193,227` can overwrite custom values from path/evidence. `noticeFile` isn't gated by include. `licenses` and native `private` cannot be suppressed by false. | `tests/test.js` custom format/Path, copyright, both path tests |
| File entry names/types/content | `I:151–232` scans existing package path with `readdirSync`, identifies candidates by rules below and lstat regular file (not symlink); read UTF-8 for classification/text, NOTICE only records path, no read. File copy reads bytes. Read-package-json extras can derive arbitrary custom strings from `index.js` inline package, `AUTHORS`, `server.js`, `*.gyp`, `directories.man`, `directories.bin`, `.git/HEAD`, refs and packed refs; see dependency contracts. | `tests/license-files-test.js`; `tests/test.js` copyright, relative license paths, exports as files |
| `DEBUG`, `DEBUG_*`, `NODE_DEBUG`, `DEBUG_NOPT`/`NOPT_DEBUG`, color env and cwd/home | `DEBUG` namespace inclusion/exclusion, `DEBUG_*` inspect/prefix, `NODE_DEBUG` resolver/scoped directory logging. nopt independently chooses direct `console.error` debug calls when either `DEBUG_NOPT` or `NOPT_DEBUG` is a nonempty string, including `"0"`; raw argv and parsed intermediate values enter the diagnostics. Supports-color inspects exact raw argv flags, `FORCE_COLOR`, `CI`, `TRAVIS`, `CIRCLECI`, `APPVEYOR`, `GITLAB_CI`, `CI_NAME`, `TEAMCITY_VERSION`, `COLORTERM`, `TERM_PROGRAM`, `TERM_PROGRAM_VERSION`, `TERM`, and per-stream TTY; Chalk uses the cached stdout result. Cwd controls default start/path flags and relative files; `HOME`/OS home drive `~/`. See exact contracts below. | `tests/test.js` defaults checks; debug/TTY untested |

## Function Inventory

Levels are longest application-call distance ignoring recursion inside a strongly connected component; `flatten → flatten` cannot satisfy a strictly decreasing level and is explicitly collapsed. Callbacks are included with their owner, with nested lexical calls credited to the owning operation (not new dispatch slices). CGC named CALLS are supplemented by whole-file evidence where import aliases or callback dispatch are unresolved; e.g. CGC `flatten`'s `fs.readdirSync` refers to Node filesystem, not the identically named scoped-reader function.

| Function / file | Item, level, role | Application calls | Libraries / runtime calls |
|---|---|---|---|
| `<entry>` / `bin/license-checker` | F-001 L4, invoke and early decisions; async callback handles format/sink | `parse`, `init`, `shouldColorizeOutput`, `asCSV`, `asMarkDown`, `asSummary`, `asTree`, `asFiles` | chalk blue/dim/green, mkdirp.sync, path.dirname, fs.writeFileSync, JSON.stringify, console.error/warn/log, process.exit |
| `shouldColorizeOutput` / `bin/license-checker:107` | F-001 L0, key color gate | — | — |
| `raw`, `has`, `clean`, `setDefaults`, `parse` / `lib/args.js:41,46,59,65,88` | F-001, L0/L1/L1/L2/L3; parse, cooked presence, discard remainder, apply defaults, public parse | `raw→—`, `has→raw`, `clean→raw`, `setDefaults→clean`, `parse→clean,setDefaults` | nopt, chalk.supportsColor, process.argv/cwd |
| `exports` (license) / `lib/license.js:22` | F-003 L0, classify one string | — | SPDX parse, regex test/exec, replace |
| `exports` (licenseFiles) / `lib/license-files.js:14` | F-003 L0, find first candidate per class | — | path.basename/extname, regex test |
| `parseJson` / `lib/index.js:593` | F-002 L0, load custom config | — | fs.readFileSync, JSON.parse, Error |
| `include` / `lib/index.js:56` | F-004 L0, custom suppression predicate | — | — |
| `flatten` / `lib/index.js:27` | F-004 L1, select and enrich package nodes; also F-003 evidence acquisition | `include`, `license`, `licenseFiles`, `flatten` | fs.existsSync/readFileSync/readdirSync/lstatSync, path.join/relative/basename/extname; built-in Object/Array/String. Inline callbacks: custom keys, array license entries, notice filter, license files and their copyright filters, notice files, and dependency relay. |
| `colorizeString`, `transformBSD`, `spdxIsValid`, `invert` / `lib/index.js:318,358,362,361` | F-005 L0/L0/L0/L1, license sentinel formatting and exclusion predicates | `invert(spdxIsValid)` returns runtime negating callback invoking `spdxIsValid`; other helpers none | chalk.bold.red; spdx-correct |
| `init` / `lib/index.js:261` | F-005 L2 (graph read F-004, policy checks F-006), scan, sort, filter, enforce and callback | `parseJson`, `flatten`, `colorizeString`, `transformBSD`, `spdxIsValid`, `invert` | read-installed, debug log/error, spdx-correct/satisfies, console.error/process.exit, Error, built-in Object/Array/String. Inline callbacks: policy list trim, resolver, selector/normalizer, per-record/per-license exclusion, package whitelist/blacklist/private restriction, policy matching. |
| `asTree`, `print`, `asSummary` / `lib/index.js:475,471,479` | F-007 L0/L1/L0, tree wrapper/log and count aggregation | `print→asTree`; others none | treeify.asTree(sorted,true), console.log for print |
| `asCSV`, `asMarkDown`, `asFiles` / `lib/index.js:508,571,610` | F-007 L0, serializers and per-package copies | — | built-in array/string/object; mkdirp.sync, path.join/dirname, fs.existsSync/readFileSync/writeFileSync, console.warn for copies |
| `Stack`, prototype `add`, `test`, `done` / `lib/stack.js` | Out of scope: unused callback barrier, L0/L1/L0/L1 | `add` wrapper and `done` call `test`; `test` invokes supplied callback | Function.apply/call |
| `<entry>` / `scripts/contrib.js` | Out of scope: maintainer contributor refresh | — | path.join, GitContributors.list, format-package-json, console.log |

F-001 owns invocation parsing/early decisions, while final routing in its callback is specified under F-007; no synthetic end-to-end checklist item.

## Value-Transformation Tables

### F-003: one-license classification (`lib/license.js`)

First try `spdxExpressionParse(str || '')`; if successful return original `str` byte-for-byte; catch anything from this probe. If truthy, `str = str.replace('\n', '')` (first LF only; truthy non-string can throw outside catch). Then first matching row wins:

| Order | Exact predicate | Return |
|---|---|---|
| 1 | `typeof str === 'undefined' || !str` | `Undefined` |
| 2 | `/The ISC License/` | `ISC*` |
| 3 | `/ermission is hereby granted, free of charge, to any/` | `MIT*` |
| 4 | `/edistribution and use in source and binary forms, with or withou/` | `BSD*` |
| 5 | `/edistribution and use of this software in source and binary forms, with or withou/` | `BSD-Source-Code*` |
| 6 | `/DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE/` | `WTFPL*` |
| 7 | `/\bISC\b/` | `ISC*` |
| 8 | `/\bMIT\b/` | `MIT*` |
| 9 | `/\bBSD\b/` | `BSD*` |
| 10 | `/\bWTFPL\b/` | `WTFPL*` |
| 11 | `/\bApache License\b/` | `Apache*` |
| 12 | `CC0_1_0` below | `CC0-1.0*` |
| 13 | `/\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i` | `'GPL-'+version+'*'`; capture `[1]` kept raw; append `.0` to a one-character capture |
| 14 | `/(?:LESSER\|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i` (table-escaped pipe) | `'LGPL-'+version+'*'`, same capture rule |
| 15 | `/[Pp]ublic [Dd]omain/` | `Public Domain` |
| 16 | `IS_URL.exec(str) \|\| IS_FILE_REFERENCE.exec(str)` | `'Custom: ' + match[1]` |
| 17 | No match | `null`, never original text |

```js
var CC0_1_0 = /The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission./i;
var IS_URL = /(https?:\/\/[-a-zA-Z0-9\/.]*)/;
var IS_FILE_REFERENCE = /SEE LICENSE IN (.*)/i;
```

### F-003/F-004: case selection, license and non-license fields

* Start `{ licenses: 'UNKNOWN' }`; add private before rejecting duplicates and scope. On truthy `data[key]` return without descending. Reject `(production && extraneous) || (development && !extraneous && !root)` without descending; both flags together generally leave root alone. Insert record before recursive visits; traverse `Object.keys(dependencies)` in enumeration order, skip already present key. Finally delete own key if `!name || !version`.
* `include(property) = customFormat === undefined || customFormat[property] !== false`. A null schema causes `TypeError` e.g. `Cannot read properties of null (reading 'repository')`; no validity schema upstream. If `repository` included, truthy, object and `.url` string, chain in order: `.replace('git+ssh://git@', 'git://')`, `.replace('git+https://github.com', 'https://github.com')`, `.replace('git://github.com', 'https://github.com')`, `.replace('git@github.com:', 'https://github.com/')`, `.replace(/\.git$/, '')`. Literal replacements are first only; last is end-anchored. URL object and author overrides as in input inventory.
* Execute custom overlay before path/files (iteration in `Object.keys(customFormat)` order). For an included truthy manifest value only copy if typeof `'string'`; for an included falsy value copy default verbatim. Then overwrite `path` if included and nonempty string. Custom schema may be primitive, array or Error; not validated. Errors and alternative shape covered below.
* `licenseData = json.license || json.licenses || undefined`. Nonempty array: map object → `license.type || license.name` (null causes unchecked-access TypeError); string → unchanged; other → undefined. Truthy object with truthy `type || name` → run classifier; else truthy string → classifier; remaining truthy shapes leave current value. No truthy licenseData: if classifier on readme truthy, assign second evaluation of that same classifier. Any resulting one-element array collapses once to its first element; no normalization of its strings, including guessed markers, commas or custom prose.
* `lib/license-files.js`: enumerate input for each regex in this exact order, append only the first hit in caller's `readdirSync` order. Compare `path.basename(filename, path.extname(filename)).toUpperCase()` to `/^LICENSE$/`, `/^LICENSE\-\w+$/`, `/^LICENCE$/`, `/^LICENCE\-\w+$/`, `/^COPYING$/`, `/^README$/`. Same precedence lane cannot replace a non-file first hit. NOTICE is separate, uppercase filename then basename, then `.replace(path.extname(filename), '')` (first replacement), exact `NOTICE`. For each candidate, lstat isFile only.
* For **each** regular candidate, reclassify only if `!licenses || licenses.indexOf('UNKNOWN') > -1 || licenses.indexOf('Custom:') === 0`. Its content may leave `null`, letting the next candidate run. `Undefined` is truthy and stops fallback, as does a guessed `MIT*` from README. Arrays use indexOf by element, not substring. Only candidate at original index zero may populate `licenseFile`, `licenseText`, `copyright`, even if later candidate provided the license. Store paths absolute by normal CLI scan or relative to root's `json.path` with the flag; notice overwrites on each matching regular file (last wins).
* Text if included and custom format truthy: `_args && !_args.csv ? content.trim() : content.replace(/"/g, "'").replace(/\r?\n|\r/g, " ").trim()`. Thus JS caller through `init` without csv preserves interior newline/quotes; even if JSON wins output, a simultaneous csv flag changes this transform. Read again if cached content is falsy.
* Copyright if included and custom truthy: `.replace(/\r\n/g, '\n').split('\n\n')`; keep `value.startsWith('opyright', 1) && !value.startsWith('opyright notice', 1) && !value.startsWith('opyright and related rights', 1)`; then keep `index === 0 || value !== list[0]` (duplicates of *first* only). If at least one, assign first `.replace(/\n/g, '. ').trim()`; append `*` if more than one. Otherwise retain default/absence.

#### F-003: failure paths and exact diagnostic boundaries

Only the SPDX **probe** in `lib/license.js:24–29` catches errors. Its parser's exception (including an unchecked-access TypeError in the parser) is discarded without logging; the classifier proceeds to its first-LF removal and ordered matching. No match itself is `null`, not an error. For CLI scans, `flatten` does not catch metadata or filesystem failures below; an escaping exception prevents the scan callback from returning a report. No `Found error` prefix, no `no license file found for: ...` warning (that warning belongs to F-007 `asFiles`), no JSON/CSV/tree for the failing scan. Under default Node uncaught-exception handling, stderr carries the error type/message and process exits **1**; stack excerpts and line decoration are runtime artifacts. Independent output already written (e.g. enabled debug logging or a CLI option warning) remains written.

| Concrete trigger / path into code | Diagnostic or non-error outcome |
|---|---|
| Indexed SPDX parser rejects classifier input, e.g. `"MIT\n"` scanner reaches LF after MIT | Probe error swallowed; first LF removed, MIT regex yields `MIT*`. It does **not** retry SPDX on the modified string or print the scanner error. |
| Manifest `license: {"type": 7}` | `lib/index.js:134–135` passes number `7` to classifier. Its probe fails and is caught; `lib/license.js:31` evaluates `str.replace('\n','')` outside the catch. Assumption: supported V8 renders `TypeError: str.replace is not a function`. There is no string coercion before this operation. |
| Manifest `licenses: [null]`, no truthy singular `license` | `lib/index.js:124–129` sees `typeof null === 'object'` and evaluates `license.type` first, before `.name`; skips ordinary postprocessing. Assumption: modern V8 emits `TypeError: Cannot read properties of null (reading 'type')`; legacy V8 may emit `TypeError: Cannot read property 'type' of null`. |
| Manifest `licenses: [{"type":7}]` and an existing regular license candidate | Object entry maps to `7`, single-element array collapses at `:143–147`; candidate reaches `:168` and `7.indexOf` is not callable. Assumption: supported V8 emits `TypeError: moduleInfo.licenses.indexOf is not a function`. With **no** regular candidate this site is not reached; downstream F-005/F-006 may hit their own `.indexOf` instead, depending on flags. |
| Truthy malformed manifest `readme: 7` and truthy normalized package path | Use manifest `description:"Present"` to avoid the dependency's earlier description derivation; reader preserves truthy readme, then `lib/index.js:114` tests `json.readme.toLowerCase()` even if the package has a known manifest `license`. Assumption: supported V8 emits `TypeError: json.readme.toLowerCase is not a function`. Without the nonempty description, the manifest normalizer may instead fail first at its own `.trim()` (outside this stage). |
| No `README.md` at fallback existence check, or no package directory at directory existence check | Skip the respective read or directory enumeration; no F-003 diagnostic. These checks are not guarantees that the later read/enumeration succeeds. |
| Existing `README.md` selected for direct fallback, but read denied | Uncaught filesystem Error from `lib/index.js:118`, before the license-data branch. Assumption: denied POSIX `open` at fixture package `g` gives `Error: EACCES: permission denied, open '/audit/desk/node_modules/g/README.md'` (same native message form as in F-002; exact origin/errno is runtime-dependent). If a directory named `README.md` reaches this fallback, there is **no** `.isFile()` gate here: Assumption: Linux/macOS Node returns EISDIR, typical `Error: EISDIR: illegal operation on a directory, read`; inclusion of a path in that native message is uncertain. This is separate from rejecting a directory as a license-file candidate. |
| `existsSync(json.path)` succeeds but directory enumeration is denied | Uncaught filesystem Error at `:152`. Assumption: on supported POSIX Node, the relevant failure is `Error: EACCES: permission denied, scandir '/audit/desk/node_modules/d'` if permissions deny `readdirSync` at that path. |
| Candidate disappears between directory listing and lstat | Uncaught filesystem Error at `:166` (license) or `:229` (notice), **not** a skip. Assumption: POSIX Node ordinary missing candidate yields e.g. `Error: ENOENT: no such file or directory, lstat '/audit/desk/node_modules/d/NOTICE'`. |
| Regular candidate exists at lstat but opening it to read is denied | Uncaught filesystem Error at `:170` when reclassifying, at `:183` for text or at `:195` for copyright if it wasn't already read. Assumption: POSIX Node denied opening fixture `d`'s license yields `Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'`. A known license plus absent/disabled text and copyright may avoid the read entirely. |
| License or notice candidate is a directory or symlink **as lstat sees it** | `.isFile()` false, skip with no diagnostic. In particular a readable symlink pointing to a regular file is not accepted. NOTICE content is never read, so making a regular notice unreadable does not itself fail; failure requires an earlier directory/listing/metadata error. |

These are source sites and derived examples, not runtime transcripts. Indexed code supplies the operations and lack of handlers; Node's native error constructors and V8 wording are not indexed. Legacy-vs-modern wording is not an application-defined choice. The changelog's historical “EISDIR, illegal operation on a directory” note concerns why the license-candidate `lstat().isFile()` was added; it is not a literal that the application prints.

### F-005/F-006: postprocessing and policy

1. Parse policy list before I/O, choose onlyAllow then let failOn replace it in JS if both truthy (CLI rejects), split `';'`, `.trim()`, discard empty substrings.
2. Compile `exclude` after flatten but before sorting (when truthy): `.match(/([^\\\][^,]|\\,)+/g).map(license => license.replace(/\\,/g, ',').replace(/^\s+|\s+$/g, ''))`. No match is `null`, `.map` throws `TypeError: Cannot read properties of null (reading 'map')`. Literal comma escapes preserved as commas. Iterate sorted package keys in JS lexical UTF-16 order. On truthy `private` replace license with `UNLICENSED` (bold red if enabled); next if falsy license replace with `UNKNOWN` (same color rule). If `unknown` and licenses truthy and not strictly `'UNKNOWN'`, replace with colored/normal `UNKNOWN` only if `.indexOf('*') > -1`. Consequently `['MIT*','ISC']` does not match `'*'`; `['*','ISC']` does. `onlyunknown` retains if `.indexOf('*') > -1 || .indexOf('UNKNOWN') > -1`, also works on colored UNKNOWN substring. Initial `UNKNOWN` stays plain unless another branch replaces it; lower-case `Undefined` never matches.
3. If excludes: map literal `'BSD'` to `'(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)'`. Partition `spdxCorrect(spdx) === spdx` vs inverse. Combine valid entries into `'( ' + entries.join(' OR ') + ' )'`, including empty `(  )`. Iterate `Object.keys(sorted)` (`lib/index.js:368–399`) **one record at a time**. Copy rows with falsy licenses; otherwise iterate `[].concat(licenses)`. If `license.indexOf('UNKNOWN') >= 0`, assign this record to `filtered` within its own turn, even if another element previously or subsequently matches. Else, if the element contains `'*'` anywhere, truncate **last character** (`substring(0,length-1)`); then expand exact BSD as above. Set `licenseMatch=true` for exact invalid-list hit, or if `spdxCorrect(license)` is truthy and `spdxSatisfies(spdxCorrect(license), spdxExcluder)`; do not break and do not clear match. After the inner loop, assign the record again or for the first time if no element matched. A successful turn retains the row if any element took the UNKNOWN branch or if none matched. The UNKNOWN branch changes **retention only**: it never deletes or reinserts a key, cannot run outside that record's turn, and does not change the retained records' relative lexical order. Case-sensitive raw comparisons; malformed later elements can still throw even after an UNKNOWN assignment. Disjoint custom text generally remains because correction returns null.
4. `packages` truthy: split `';'` (no per-token trims), rebuild restricted from filtered for exact keys in list, in `Object.keys(filtered)` order rather than list order. `excludePackages` truthy: independently rebuild from **filtered**, not whitelist, retaining nonmembers in the same relative order. `excludePrivatePackages`: walk filtered keys, delete truthy restricted `.private`; survivors are not reordered. No error merely because final result empty.
5. `failOn`: exact `.indexOf(restricted[item].licenses)` on list of strings, so arrays do not match. Stderr `Found license defined by the --failOn flag: "<licenses>". Exiting.` then exit **1** on first. `onlyAllow`: OR across tokens of `restricted[item].licenses.indexOf(k) !== -1` (substring on scalar, element on array); if none, stderr `Package "<item>" is licensed under "<licenses>" which is not permitted by the --onlyAllow flag. Exiting.` then exit **1**. JS concatenation joins arrays with commas and no spaces. ANSI sentinels, when present, are part of the checked/emitted value (e.g. exact failOn may miss them).

## Output Field Contract

Record map starts sorted by key `<name>@<version>` (UTF-16 lexical), subject to CLI color rewrite. Record field order comes from first assignment, not final value, and JS own-property enumeration (array-index keys first in ascending numeric order, then other strings in insertion order). Ordered first-assignment sites: `licenses` always; `private` if source truthy; `repository` if eligible; `url` if object url; `publisher`, `email`, `url` if truthy eligible author fields; `dependencyPath` if unknown (even when undefined, which JSON omits); included custom keys in Object.keys order as described above; `path`; then `licenseFile`, `licenseText`, `copyright`; then `noticeFile`. Updating earlier fields never moves them. Other fields only as custom keys. Undefined object properties disappear in JSON; undefined array entries serialize as null. Explicit `null` default remains in JSON unless overwritten. Sentinels: `"UNKNOWN"` initial and falsy result; `"UNLICENSED"` from private; `"Undefined"` from classifier falsy input; heuristic star outputs and `Custom: ` exactly as above. Missing CSV ordinary fields are `""`; missing custom fields / missing Markdown repository interpolate literally `undefined`.

| Output | Raw report and whitespace |
|---|---|
| JSON | `JSON.stringify(records,null,2) + '\n'`, LF, two-space indent per nesting, JS string escaping, `{}` for no records. File ends in one LF, stdout two. |
| CSV | Default header `"module name","license","repository"`. Prefix prepends `"component"` and each row's quoted `csvComponentPrefix` if truthy. Nonempty custom schema header/rows: `"module name"` then all own keys (even disabled ones), key then JavaScript interpolated values; truthy prefix prepended. Default rows key/licenses-or-empty/repository-or-empty. Each field double-quoted by concatenation; **no CSV quote escaping**. Default license array comma-joins inside quote; records joined with LF, no raw trailing LF, stdout one. Header emitted even for zero records. |
| Markdown | Default lines `[<key>](<repository>) - <licenses>`; custom nonempty schema emits ` - **[<key>](<repository>)**` and `    - <item>: <value>` per key, including disabled ones. No escaping. Helper joins with LF and adds **no terminator of its own**; an interpolated value can already end in LF/CRLF. CLI Markdown appends one LF even for empty; stdout adds another. |
| Tree | treeify asTree true; `├─ ` and `└─ `, prefixes `│  ` or `   ` by ancestor; no root label, non-object leaves `: ` plus value, arrays descend through indices; object/null no value printed, note `(circular ref.)` for ancestor identity. Raw each line ends LF, empty raw string. Stdout adds one. |
| Summary | Truthy licenses as JS property key (`['MIT','ISC']` → `MIT,ISC`), count packages, sort descending count; ties comparator zero (modern Node stable; Assumption: supported baseline uses stable sort). Result is treeify on count map; numeric-index keys still enumerate first, standard strings follow new insertion order. Same raw/stdout LF as tree; no headings. |
| Individual files | Byte copy named `<recordKey>-LICENSE.txt`, directory by scoped package name if present; raw source bytes preserved, no extra LF. Output report discarded; warnings as above. |

### F-007: Markdown newline ownership

Indexed `lib/index.js:571–590` returns `text.join('\n')` in **both** branches. The separators are LF, no blank line between records; the helper does not trim, normalize CRLF, escape data, or append a trailing separator. Indexed `bin/license-checker:84–103` takes the Markdown branch only if JSON and CSV were not selected, appends one `'\n'` to the helper's return value, and passes that string unchanged to `fs.writeFileSync` for `--out`. With no output path or copy flag it makes a single `console.log(formattedOutput)` call. Assumption: ordinary Node console writes a single string as supplied, plus one final LF (not a platform CRLF conversion); `%` in the string is not a format placeholder for other arguments here. Neither helper nor sink strips existing CR/LF. Success exit is 0; `--files` still formats and appends the LF but then discards the string. The Markdown source tests (`tests/test.js:41–44,95–105,647–656`) inspect a first line or substring only, not terminators, multi-row spacing, or destinations.

Use the realistic fixture below for these worked strings; quotes and escapes in this list denote the exact bytes, not a quoted output format:

| Invocation variant | Helper result | File with `--out` | Stdout without `--out` or `--files` |
|---|---|---|---|
| Markdown, `--packages 'desk@1.0.0'`, no custom format | `"[desk@1.0.0](https://github.com/org/desk) - MIT OR ISC"` | same + `"\n"` | same + `"\n\n"` |
| Markdown, baseline custom schema, `--packages 'i@1.0.0'` | `" - **[i@1.0.0](undefined)**\n    - name: i\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none"` | same + `"\n"` | same + `"\n\n"` |
| Same single-row custom variant; append `"tail":"end\r\n"` as the final schema key, absent in i's manifest | previous helper + `"\n    - tail: end\r\n"` | helper + `"\n"` (suffix `end\r\n\n`) | helper + `"\n\n"` (suffix `end\r\n\n\n`) |
| Markdown with `--packages 'absent@9.0.0'`, with or without custom schema | `""` | `"\n"` | `"\n\n"` |

As a second embedded-newline check, the baseline custom Markdown for `d` carries a single prefix `    - licenseText: ` followed by `Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License "notice"`, then helper separator `\n    - copyright: Copyright D. Second line*`. The original file's terminal CRLF within `licenseText` is removed **by upstream `content.trim()`**, not by Markdown; interior CRLF and quotes survive, with no prefixes injected into its lines. In this schema `licenseFile` and `noticeFile` are not Markdown fields, though both are in the JSON record. With both `--csv` and `--markdown` the CLI chooses CSV, not Markdown, and upstream CSV license-text sanitization follows `args.csv` even when another format wins.

### F-007: filesystem sinks and error examples

The only F-007 file-copy warning literal is `no license file found for: ` plus the **current map key** (possibly ANSI-decorated), printed by `console.warn` with LF to stderr. No warning for a successful copy; warnings alone do not set a failure status and processing continues. Evidence: `bin/license-checker:65–105`; `lib/index.js:610–627`; `node_modules/mkdirp/index.js:58–102` (0.5.6).

`mkdirp.sync` resolves its path absolute, uses native `mkdirSync` with requested mode `0777` (effective mode subject to runtime umask), recurses on ENOENT to the parent then retries; any other mkdir error is ignored only if `statSync` succeeds and says directory. `statSync` follows a symlink to a directory; if `statSync` fails or says not a directory, the **original mkdir error** is rethrown, not the stat error. It returns the first directory created or null if none, but the app does not read that return value. `--out` calls mkdirp on `dirname(out)` and `writeFileSync(out, formattedOutput, 'utf8')`; `--files` first calls mkdirp on its full base, then for each key with truthy existing `licenseFile`, reads with no encoding (Buffer), joins the output filename, ensures its immediate parent recursively, and writes that Buffer with `"utf8"` argument (no transcoding of Buffer bytes). Relative source path is resolved from cwd. No existence check for either destination *file*, no temporary file, no cleanup/rollback. Assumption: native Node's unspecified write flag is `w`, so a pre-existing regular destination file is truncated/overwritten, not appended; failed writes can leave partial filesystem changes depending on the operation and runtime.

| Fixture setup / chosen sink | First relevant operation and result |
|---|---|
| Existing regular `/audit/occupied`; Markdown `--out /audit/occupied/report.md` | mkdirp attempts `mkdirSync('/audit/occupied')`, catches EEXIST, stat says non-directory, rethrows EEXIST. Assumption: native diagnostic `Error: EEXIST: file already exists, mkdir '/audit/occupied'`; no report write attempted. Same error if `--files /audit/occupied` chooses this base: it fails before checking any license row, even an empty map. |
| Existing directory `/audit/desk`; Markdown `--out /audit/desk` | `mkdirp.sync('/audit')` accepts existing directory; output open attempts to open a directory for writing. Assumption: POSIX Node diagnostic `Error: EISDIR: illegal operation on a directory, open '/audit/desk'`. No fallback to console output. |
| Existing `/audit/secure` directory, destination `/audit/secure/report.md` denied at open | mkdirp accepts existing directory, write throws. Assumption: unprivileged POSIX Node, `Error: EACCES: permission denied, open '/audit/secure/report.md'`. If instead the parent base itself needs creation and creation under `/audit/secure` is denied, e.g. `--out /audit/secure/sub/report.md`, the error originates at mkdir: Assumption `Error: EACCES: permission denied, mkdir '/audit/secure/sub'`. |
| Baseline relative license paths, cwd changed to `/elsewhere`; no matching files there, `--files /audit/copies` | Base is ensured, `existsSync` sees no d/g paths relative to `/elsewhere`. Warnings for all 12 current keys in map order, no copies, no normal stdout, exit 0. No automatic rebasing to `--start`. When one candidate path is simply absent at the check, it is this warning path, not an ENOENT exception. |
| Baseline d copy, drop `--relativeLicensePath` so its source path is absolute; remove d's license **after** successful `existsSync` during copy | `fs.readFileSync` throws before creating d's destination parent (base already ensured). Assumption: `Error: ENOENT: no such file or directory, open '/audit/desk/node_modules/d/LICENSE'`. If that file exists but opening it in the copy phase is denied, same call yields Assumption: `Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'`. Distinguish from a failure during scan (F-003) before reaching F-007 at all. |
| Copy path points to an existing directory (e.g. record's custom `licenseFile` fallback points to a directory, no regular evidence overwrites it) | `existsSync` succeeds; F-007 does **not** call lstat/isFile. Assumption: macOS/Linux POSIX Node rejects read with `Error: EISDIR: illegal operation on a directory, read`; presence of a path suffix in the native diagnostic is runtime-dependent. Contrast scan-time lstat semantics. A copy path that is a readable symlink is followed by the native exists/read operations. |
| Baseline cwd `/audit/desk`, copy base `/audit/copies`, existing directory occupying `/audit/copies/g@1.0.0-LICENSE.txt` | d's Buffer is already copied, g's source read and destination-parent mkdir succeed, then write fails. Assumption: `Error: EISDIR: illegal operation on a directory, open '/audit/copies/g@1.0.0-LICENSE.txt'`. d's copy and earlier warnings are not rolled back; later h/i warnings do not run. |
| Both `--files /audit/copies` and `--out /audit/skipped.md` | Copy sink wins, never open `/audit/skipped.md`. Existing `--out` nevertheless disables CLI key recoloring at `shouldColorizeOutput` before selection, so copy filenames use original keys in this case. If the chosen formatter throws before sink selection, neither sink is started (e.g. default tree with a custom row field `"hasOwnProperty":"value"` triggers treeify's `obj.hasOwnProperty(...)` call). |

FS messages above are **assumptions for the exact stated failing operation on POSIX Node**; Node/libuv implementations are not indexed. CodeGraphContext establishes operation, paths, sink order, original-error propagation, lack of catch, and the warning literal. With normal uncaught-exception handling, failures escaping the callback give stderr diagnostic and exit 1, not callback `Found error` and not silent success; prior explicitly written debug output/error diagnostics/copy warnings may remain. No attempt is made to specify runtime stack traces. Source test `tests/test.js:669–685` checks the first copied filename only, not bytes, warnings, partial copies, permissions, or scoped directories.

### Realistic fixture — derived from code

Scan `--start /audit/desk --no-color --json --relativeLicensePath --customPath /audit/layout.json`; cwd `/audit/desk`. Inputs below are complete contents (single-line manifests; text contents expressed as JSON string escapes). Unlisted files don't exist, except listed empty directory. Names `node_modules/…` are relative to `/audit/desk`.

```text
package.json
{"name":"desk","version":"v1.0.0","repository":"org/desk","author":"Ada <ada@example.org> (https://ada.example)","url":{"web":"https://desk.example"},"license":"MIT OR ISC","dependencies":{"@team/a":"1.x","b":"1.x","c":"1.x","d":"1.x","e":"1.x","f":"1.x","g":"1.x","h":"1.x","i":"1.x","missing":"1.x"},"devDependencies":{"dev":"1.x"},"optionalDependencies":{"opt":"1.x"}}
node_modules/@team/a/package.json
{"name":"@team/a","version":"1.0.0","license":{"name":"ISC"},"url":{"web":"https://a.example"},"dependencies":{"b":"1.x"}}
node_modules/b/package.json
{"name":"b","version":"1.0.0","licenses":[{"type":"BSD-3-Clause","name":"ignore"}, "MIT"],"description":"B data"}
node_modules/c/package.json
{"name":"c","version":"1.0.0","licenses":[{"type":"Public Domain"}]}
node_modules/d/package.json
{"name":"d","version":"1.0.0","license":"See license in NOT-A-CANDIDATE.txt"}
node_modules/d/LICENSE
"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"
node_modules/d/NOTICE
"notice\n"
node_modules/e/package.json
{"name":"e","version":"1.0.0","license":"unmatched text"}
node_modules/e/LICENSE
<directory>
node_modules/e/COPYING
"GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n"
node_modules/f/package.json
{"name":"f","version":"1.0.0","private":true,"license":"MIT"}
node_modules/g/package.json
{"name":"g","version":"1.0.0"}
node_modules/g/Readme.md
"# G\n\nA report uses MIT terms.\n"
node_modules/g/LICENSE
"ISC\n"
node_modules/h/package.json
{"name":"h","version":"1.0.0","license":"https://example.org/terms"}
node_modules/i/package.json
{"name":"i","version":"1.0.0","license":"unmatched"}
node_modules/dev/package.json
{"name":"dev","version":"1.0.0","license":"ISC","author":{"mail":"dev@example.org","web":"https://dev.example"}}
node_modules/extra/package.json
{"name":"extra","version":"1.0.0","license":"BSD-2-Clause"}
/audit/layout.json
{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}
```

Complete ordered records (one exact compact JSON record per line; line label is the emitted map key; expand with JSON format above):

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

#### F-007: fixture field-order verification ledger

Evidence: indexed `lib/index.js:27–109` initializes license/private, writes repository and URL, then author metadata, dependency path and custom overlay; `:174–230` assigns license-file text/copyright and notices; `init` replaces license values without deleting/reinserting the field. `bin/license-checker:84–103` serializes the finished objects directly as JSON, but `lib/index.js:513–544,571–590` use the separate `Object.keys(customFormat)` column/item order for CSV and Markdown. The indexed treeify `filterKeys` iterates own `for…in` keys directly, not the schema. Assumption: supported baseline uses ordinary ECMAScript property ordering (ascending array-index keys before other own enumerable string keys, then insertion order); the baseline fixture has no numeric or special keys, so first surviving write decides its order.

`C = name → description → licenseModified → licenseText → copyright`. This is the assignment order for `/audit/layout.json`, after skipping `path:false`; the later file-evidence writes of existing `licenseText` and `copyright` replace values **without moving either field**.

| Fixture map row(s), in report scan order | Exact field sequence and writer checkpoints |
|---|---|
| `@team/a@1.0.0` | `licenses → url → C`. Initial licenses first; `url` from `url.web` before C. |
| `b@1.0.0`, `c@1.0.0` | `licenses → C`. Plural license results replace first field; C's b description is normalized manifest string, c uses fallback. |
| `d@1.0.0` | `licenses → C → licenseFile → noticeFile`. C's text/copyright slots precede `licenseFile` because custom defaults run first; actual content/copyright overwrite C after `licenseFile` is assigned, and notice is appended after the license loop. |
| `desk@1.0.0` | `licenses → repository → url → publisher → email → C`. `url.web` reserves URL **before** author metadata; normalized `author.url` overwrites it afterwards without reordering. |
| `dev@1.0.0` | `licenses → email → url → C`. No top-level URL slot or author name; author alias email is written before author alias URL. |
| `e@1.0.0`, `extra@1.0.0` | `licenses → C`. e's later COPYING only supplies a license; skipped candidate at index zero prevents license-file/text/copyright additions beyond C defaults. |
| `f@1.0.0` | `licenses → private → C`. `private` added right after initialization, not introduced during final license substitution; UNLICENSED replaces the earlier value only. |
| `g@1.0.0` | `licenses → C → licenseFile`. License classification still from README, text overwritten in its existing slot with `ISC` from LICENSE; no notice. |
| `h@1.0.0`, `i@1.0.0` | `licenses → C`. Custom-reference text and terminal UNKNOWN do not change positions. |

Two schema/flag variants locate edge cases without changing the base fixture: enabling `--unknown` inserts absolute `dependencyPath` just before C (after any repository/URL/author/private slots), not at the end; a custom schema key of that name can later overwrite without moving it. Add `"10":"ten","2":"two"` in that textual order to the **end** of the baseline schema with no matching manifest keys. `Object.keys(customFormat)` begins `"2","10"`; ordinary JSON records likewise emit `"2","10"` **ahead of** `"licenses"` even though licenses was assigned first; custom CSV begins `"module name","2","10",...`, and custom Markdown emits the `2` and `10` bullets before `name`, still beneath each package heading. Treeify follows own-key order inside the row. For the baseline schema (no numeric keys), CSV/Markdown still contain a `path` column/bullet with `"undefined"`/`undefined` although JSON/tree do not contain a path field. This verifies why record order and column order must not share a single alphabetical sort or fixed schema.

Fixture trace: nopt reads start string, booleans and resolves existing absolute custom path; no-color and JSON disable color. `parseJson` inserts custom fallbacks in stated order. Scoped readdir yields `@team/a`, other immediate children; no inner `node_modules`; `b` resolves from `@team/a.parent.dependencies`, already-installed object, first key wins. Root deps/peer set makes all declared installed non-extraneous; `dev` only unmarked if dev enabled; `extra` never unmarked; `missing` remains string and its temporary nameless row is deleted, `opt` disappears from dependency map before traversal. Full walk and its determinism limits are below. Normalizer cleans v1.0.0, turns `org/desk` into GitHub https git repo, author data into maps, `g` readme glob reads actual mixed-case file and derives description; missing-readme placeholder elsewhere isn't a valid or recognizable license. Parse sees exact ISC, BSD-2-Clause, MIT and MIT OR ISC; plural `b` and `c` strings aren't parsed. `d` file reference first becomes Custom, is replaced by Apache*; copyright dedup selects two distinct paragraphs and emits first with `*`. `e` null → skips LICENSE directory without changing index → COPYING guess with no file path. `g` keeps readme-derived MIT* while emitting path and text from LICENSE. `h` has no candidate replacing Custom. `f` is replaced unconditionally by UNLICENSED; `i` null → UNKNOWN. NOTICE scan records `d/NOTICE`.

#### F-004: deterministic fixture trace versus callback order

Observed rules: `node_modules/readdir-scoped-modules/readdir.js:11–27,44–82` returns a sorted list *after* expanding scopes. `node_modules/slide/lib/async-map.js:28–53` starts callbacks in list order but concatenates successful values in **completion** order, not list order. `node_modules/read-installed/read-installed.js:199–204,234–263,268–287` reassigns existing declared dependency keys without moving them and appends new physical keys in that callback order; inheritance runs only once the graph's installed phase calls back. `lib/index.js:40–53,235–258,322` performs first-winner depth-first visits in `Object.keys` order and sorts keys **after** it collects records.

Assumption: the fixture is on a POSIX filesystem, contains exactly the listed regular package directories/paths, has no path aliases or races affecting the known inputs, and uses the JS own-key ordering described above. No completion schedule is assumed for the baseline record set.

| Phase | Exact baseline order and state |
|---|---|
| Root physical discovery / job launches | `["@team/a","b","c","d","dev","e","extra","f","g","h","i"]`; scope `@team` expands to `@team/a`; `dev` and `extra` are physically read even if dev reachability is disabled. Listing order at launch does **not** prove callback completion order. |
| Root before reconciliation | Manifest `dependencies` insertion order `["@team/a","b","c","d","e","f","g","h","i","missing"]`, all `"1.x"`. Normalizer appends optional `opt:"1.x"`; `_dependencies` copies this pre-install map. `dev` is in `devDependencies`, not this key vector yet. |
| Completion and optional pruning | Each successful installed node is assigned under `dep.realName`; pre-existing keys stay put. Before inheritance root graph `dependencies` is `["@team/a","b","c","d","e","f","g","h","i","missing"]` followed by **either** `["dev","extra"]` **or** `["extra","dev"]`, depending on those two completions. `missing` remains the string `"1.x"`; `opt` is removed because it is still a string at the end of physical reconciliation. `opt` remains in `_dependencies`. |
| Inheritance and reachability | `@team/a.dependencies.b` becomes the **same object** as `desk.dependencies.b` via `a.parent = desk`; it does not create a second installation. `resolveInheritance` first calls `findUnmet` on each child in root `Object.keys` order, then recurses through object-valued dependencies and calls `findUnmet` on root; identity guards skip repeat work. No peer changes here. `unmarkExtraneous`: root, then declared installed nodes, then `dev` from root's `_dependencies` augmented by dev requirements (default); `extra` stays extraneous. |
| `flatten` visit and insertion | Visit `desk` before descendants; visit `@team/a` and its `b` before root's later `b` edge; root skips that already-populated ID. Insert permanent records `desk,@team/a,b,c,d,e,f,g,h,i`, then the two tail entries in either order. The intervening `missing` string creates then deletes `undefined@undefined`; it is not emitted. `opt` is not visited. |
| Postprocess | JS lexical UTF-16 sort yields the same emitted map for either tail completion order: `@team/a@1.0.0`, `b@1.0.0`, `c@1.0.0`, `d@1.0.0`, `desk@1.0.0`, `dev@1.0.0`, `e@1.0.0`, `extra@1.0.0`, `f@1.0.0`, `g@1.0.0`, `h@1.0.0`, `i@1.0.0`. This is not a requirement to sort physical edges before first-winner deduplication. |

Fixture variants, with exact affected output derived from the same inputs:

* `--production`: omit `dev` and `extra`; `--development`: only `desk`, `dev`, `extra`; both: only `desk`. `--direct` retains all listed rows here: hoisted `b` is already immediate; `@team/a` has no child directory entries so its declared `b` is not cleared. To distinguish depth add declared `j:"1.x"` to `b` and `node_modules/b/node_modules/j/package.json` = `{"name":"j","version":"1.0.0","license":"MIT"}`: j is emitted by default, not on `--direct`. At depth 1 with nonempty installed list and limit `0`, b's per-child loop resets `b.dependencies = {}` and calls its async-map slot back with b itself; reconciliation inserts `b.dependencies.b = b`. `flatten` suppresses this self-edge, not all edges whose child happens to have depth 1.
* `--unknown`: add each record's own absolute `dependencyPath` before `name`, replace `d,e,g` licenses with `UNKNOWN`; `--onlyunknown` alone retains `d,e,g,i`. Without custom layout all records get absolute `path` after ordinary metadata (no custom keys or text/copyright); without relative flag d/g license paths and d notice path are absolute.
* `--exclude 'MIT, BSD, Public Domain'`: remove `b,c,desk,extra,g`; keep `@team/a,d,dev,e,f,h,i`. MIT and BSD union valid and stay byte-identical; Public Domain corrects to null and enters invalid list. `b` matches its BSD atom and MIT, desk OR matches MIT, extra matches BSD union, g strips `*` and matches MIT; Apache* and GPL-2.0* correct to their SPDX forms but do not match. UNKNOWN remains, private UNLICENSED corrects to Unlicense (no hit), custom URL corrects to null. `--packages 'desk@1.0.0;f@1.0.0' --excludePackages 'desk@1.0.0' --excludePrivatePackages`: all baseline rows except desk and f.
* `--failOn 'ISC'` first rejects `@team/a` with `Found license defined by the --failOn flag: "ISC". Exiting.`. `--onlyAllow 'ISC'` accepts `@team/a`, rejects `b` with `Package "b@1.0.0" is licensed under "BSD-3-Clause,MIT" which is not permitted by the --onlyAllow flag. Exiting.`.
* Remove `--json` for each output variant. For CSV with exact schema, header is `"module name","name","description","licenseModified","path","licenseText","copyright"`; all rows derive from complete records; `path` column is `"undefined"`, d's CSV text is `Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'`, with two spaces at each blank line. Default CSV omits custom layout and writes `b` license field `"BSD-3-Clause,MIT"`. Markdown custom includes `    - path: undefined`. File copies in a separate invocation of `--files /audit/copies` with same cwd: d and g only, contents exactly as fixture; the other ten records get missing-file warnings in map order.
* Other provenance branches can be isolated without changing fixture shape: replace `e/COPYING` contents by an empty file → e license becomes `Undefined`, no copy path (index 1); remove `g/Readme.md`, use `g/README.md` containing `"ISC\n"`, and add `"readme":"ERROR: No README data found!"` to g's manifest → reader keeps explicit readme, app reloads `README.md`, recognizes exact `ISC\n` as `ISC*` after fallback (scanner rejects LF), and keeps g/LICENSE as the first file. `description` falls back to `n/a` because manifest normalizer saw the placeholder. Put `"license":{"type":"MIT","name":"ISC"}` on `@team/a` → `MIT`; set `"license":["raw spelling",{"name":"ISC"},3]` → `["raw spelling","ISC",null]` in JSON (last element is JS undefined), no scalar classifier. Put `"license":[]` on i → no new classification despite empty array, initialized `UNKNOWN` survives. Use unknown flag plus schema overlay `{"dependencyPath":"schema path"}` when resolved manifest lacks that named property → `dependencyPath` remains in its early position but now holds `"schema path"`.
* Treeify over complete records: root skipped, package ancestors indent their fields by `│  ` except last package `i` whose fields indent `   `; within `b`, the array license label has no value and two leaves `0: BSD-3-Clause`, `1: MIT`; all record fields follow the table's order, with raw multiline d license text introduced only once after `licenseText: `. Summary raw exact output:

```text
├─ ISC: 2
├─ BSD-3-Clause,MIT: 1
├─ Public Domain: 1
├─ Apache*: 1
├─ MIT OR ISC: 1
├─ GPL-2.0*: 1
├─ BSD-2-Clause: 1
├─ UNLICENSED: 1
├─ MIT*: 1
├─ Custom: https://example.org/terms: 1
└─ UNKNOWN: 1
```

For the decorated variant (`--no-json --color`, with terminal support), `@team/a@1.0.0` becomes `ESC[2m@ESC[22mESC[32mteam/aESC[39m`, all other keys use name blue and version green in sorted scan order, `f` has bold/red UNLICENSED and `i` bold/red UNKNOWN; other license values are unchanged. `--color` combined with `FORCE_COLOR=0` makes chalk identity for all these non-scoped keys; the delete-after-assignment removes them, leaving only the changed scoped key `@team/a`. This follows source assignments, not a desired UX.

#### F-003: multi-NOTICE variant of the realistic fixture

In the existing `d` fixture package, keep `NOTICE` with `"notice\n"` and `LICENSE`; add these directory entries:

| Entry in `node_modules/d/` | Type / exact input |
|---|---|
| `NOTICE.md` | regular file, `"markdown notice\n"` |
| `notice.txt` | regular file, `"plain notice\n"` |
| `notice.zip` | directory |
| `notice.zzz` | symlink to `notice.txt` |
| `notice.txt.bak` | regular file, `"not a NOTICE entry\n"` |

Assumption: for this worked case the actual `fs.readdirSync` vector is `["LICENSE","NOTICE","NOTICE.md","notice.txt","notice.txt.bak","notice.zip","notice.zzz","package.json"]`. This is an explicit input-order assumption, not a claim that `fs.readdirSync` must sort paths. `flatten` uses Node `fs.readdirSync`, not the dependency resolver's sorted scoped `node_modules` reader. The original-cased candidate vector is `["NOTICE","NOTICE.md","notice.txt","notice.zip","notice.zzz"]`: uppercasing and replacing the final extension string once admits the first three names and both non-file entries, but `notice.txt.bak` leaves `NOTICE.TXT` and is excluded. No notice read is attempted. The sequential lstat results are regular, regular, regular, directory, symlink. With `--relativeLicensePath` the writes are `"node_modules/d/NOTICE"`, `"node_modules/d/NOTICE.md"`, then `"node_modules/d/notice.txt"`; the remaining iterations leave it unchanged. The full `d` record is unchanged from the baseline except its last field is `"noticeFile":"node_modules/d/notice.txt"`. Without the flag this value is `"/audit/desk/node_modules/d/notice.txt"`. Reversing the relative input positions of `notice.txt` and `NOTICE.md` makes `NOTICE.md` win. `"noticeFile":false` in the custom schema suppresses only the custom overlay's assignment, not the native field: the lstat loop does not call `include`, and CSV/Markdown still iterate that schema key. `licenseFile`, copyright and license text still come from `LICENSE` in this fixture; NOTICE is not a license classification input.

## Dependency Notes

Source manifest declares ranges, not exact versions; exact resolved versions below are from indexed `node_modules/.package-lock.json`. The indexed install is an evidence snapshot, not an assertion that the historical test environment used the same versions. In particular historical test assert `abbrev@1.0.9` differs from indexed `abbrev` 1.1.1.

| Manifest constraint | Indexed pin | Call site and role |
|---|---:|---|
| chalk `^2.4.1` | 2.4.2 | `lib/args.js`, `lib/index.js`, `bin/license-checker`: detect ANSI capability, decorate sentinels/keys |
| debug `^3.1.0` | 3.2.7 | `lib/index.js` diagnostic namespace filtering and formatting |
| mkdirp `^0.5.1` | 0.5.6 | `bin/license-checker`, `asFiles`: recursive sync mkdir. Exact ENOENT retry, existing-directory check and original-error propagation are traced in [F-007 filesystem sinks](#f-007-filesystem-sinks-and-error-examples). |
| nopt `^4.0.1` | 4.0.3 | `lib/args.js` process argument parsing/normalization |
| read-installed `~4.0.3` | 4.0.3 | `init` local logical dependency graph |
| semver `^5.5.0` | 5.7.3 | Not directly imported; read-installed range/version matching and normalize-package-data version cleanup |
| spdx-correct `^3.0.0` | 3.2.0 | `init` correction/partition for exclusions |
| spdx-expression-parse `^3.0.0` | 3.0.1 | `lib/license.js` validity probe; correction and satisfaction AST |
| spdx-satisfies `^4.0.0` | 4.0.1 | `init` license/exclusion expression matching |
| treeify `^1.1.0` | 1.1.0 | `asTree`, `asSummary` display lines |

Development manifest: `camden.jshint=github:cfjedimaster/brackets-jshint`, `detectionizr=*`, `eslint=^4.19.1`, `format-package-json=^0.2.0`, `git-contributors=^0.2.3`, `github-changes=^1.1.2`, `istanbul=^0.4.3`, `jenkins-mocha=^6.0.0`, `locale=^0.1.0`, `queue=^4.4.2`, `request=^2.85.0`, `rimraf=^2.6.2`. Exact dev versions not in indexed lock snapshot. ESLint lint/fix in pretest, Jenkins Mocha runs `./tests/*.js`; posttest `nyc check-coverage && nyc report -r lcov -r text -r text-summary`; thresholds lines/statements/branches 99, functions 100, excluding `**/tests/*.js`. Format-package-json/GitContributors used in out-of-scope contributors update; rimraf cleans the file export test; locale and the remaining dev install tree furnish historical fixture data. Runtime built-ins: `fs`, `path`, JSON, console/process, no service storage or network.

## Source-Dependency Contracts

### nopt / abbrev / osenv — 4.0.3 / 1.1.1 / 0.1.5

Derived from `node_modules/nopt/lib/nopt.js`, `node_modules/abbrev/abbrev.js`, `node_modules/osenv/osenv.js`, `node_modules/os-homedir/index.js`. Full argv in, skip 2, options object plus `argv` with enumerable fields `remain`, `cooked`, `original` in this order; nonenumerable `toString` JSON-quotes and space-joins original. First split `--x=y`, expand exact known options before shorthand, exact `v/h` short forms and all-short-letter clusters, then uniquely identifying long prefix, repeated `no-` toggles. Prefix algorithm: lexical sort; for each distinct known name compare character-by-character with prior and next, produce every prefix at/after first unique length (always accepts full name). A token of only ≥2 dashes terminates parsing. `Boolean` consumes exact next `'true'`/`'false'` if present (negation toggles), otherwise defaults true/false per negation; `String` missing value gives `""` unless a terminator makes it `true` then cleaning stringifies; option-shaped following token gives `""` and is reprocessed. Known non-array option repetition last wins. Unknown options permitted; no `=` gives Boolean-style, with `=` consumes value; repeated become arrays; cleaning trims strings, default unknown types allow literal null/true/false while known booleans use numeric truthiness or false/null strings as defined. Path rejects true, otherwise resolve absolute after `~/` from memoized OS home if supported; negated non-boolean path is false then stringified to resolved `false`. Literal unknown custom object type `{}` cannot validate a scalar.

Worked examples: `-vh` → `version:true,help:true` (help wins); `--summ` → `summary:true`; `--json=false -- out` → `json:false`, `argv.remain:["out"]`, then discarded by app; `--csvComponentPrefix` with no token → `""`; `--out` with no token removed; `--out ./report` from `/audit/desk` → `/audit/desk/report`. Fixture parses `json`, `relativeLicensePath` as true, start as untouched string, customPath absolute. High risk of replacing permissive nopt with strict parser; shape of `argv` itself is not report data.

#### F-001: nopt debug stream (4.0.3)

`node_modules/nopt/lib/nopt.js:3–5`: at module initialization choose `process.env.DEBUG_NOPT || process.env.NOPT_DEBUG ? function () { console.error.apply(console, arguments) } : function () {}`. Both missing or empty → no nopt diagnostics. Either nonempty value (even `0`, `false`, or `no` as strings) enables the same single logger. There is no namespace, prefix, timestamp, severity label, or `DEBUG` filter supplied by nopt. Each call goes to **stderr** via native `console.error`, even for help/version; no normal report stream change and no exit change from enabling debug. The first call dumps the **entire** raw argv, including Node/executable paths and all values; `--` controls parsing, not this dump. This occurs before `setDefaults`, so no default `start`, `direct` or color object is logged as a parsed default.

Exact debug invocations, with arguments shown as code to distinguish the literal format string from subsequent values:

| Site | Calls and order |
|---|---|
| Before slicing (`:32`) | `debug(types, shorthands, args, slice)` — known type map, shorthand map, full argv, `2` for this CLI |
| Enter parse (`:243`) | `debug("parse", args, data, remain)` — sliced mutable args, initially `{}`, initially `[]` |
| Token loop (`:251`, `:273`, `:275`, `:414`) | `debug("arg", arg)` for each iteration, including terminator when visited. Option branch splits first `=` after this call, then resolves shorthand. On lazy construction of `___singles`, `debug('shorthand singles', singles)` inside resolve (once for a given shorthands object; app keys `v`, `h` in that order). Back in parse: `debug("arg=%j shRes=%j", arg, shRes)`; if truthy expansion, `debug(arg, shRes)` before splice/reparse. Consumed separate values are not new iterations; a rewritten shorthand is logged again on its next iteration. |
| Clean, one own data key at a time (`:68–127`) | `debug("val=%j", val)` (value array); `debug("types=", type)` (type array); per string `debug("string %j", val)` **before** trim, then as applicable `debug("jsonable %j", val)`, `debug("convert to number", val)`, or `debug("convert to date", val)`. Unknown keys pass through without known-type validation. Known keys: `debug("prevalidated val", d, val, types[k])`; validation subtrace below; then success `debug("validated val", d, val, types[k])`, or `debug("invalid: "+k+"="+val, types[k])` if no installed invalid handler and handler is not `false` (the app does not set one). After mapping/filtering: removed key → `debug('VAL HAS NO LENGTH, DELETE IT', val, k, type.indexOf(Array))`; if input held an array and is retained → `debug(isArray, data[k], val)` before reassignment; finally `debug("k=%s val=%j", k, val, data[k])` on every cleaned key, including removed keys. |
| Validate (`:154`, `:161`, `:203–236`) | NaN type: `debug("Poison NaN", k, val, type)`. Explicit exact allowed value: `debug("Explicitly allowed %j", val)`. Otherwise, for each type definition visited in order String, Boolean, url, Number, path, Stream, Date: `debug("test type %j %j %j", k, val, types[i])`; if Number/Date validator called it adds `debug("validate Number %j %j %j", k, val, isNaN(val))` or `debug("validate Date %j %j %j", k, val, s)` respectively. On completion of definition loop, `debug("OK? %j (%j %j %j)", ok, k, val, types[i])`; if exhausted, `types[i]` is undefined. Recursive array-type validation can repeat these calls. The CLI's declared options do not use Number/Date. |

Worked trace for `DEBUG_NOPT=0` and `--help`, first invocation: dump known map, `{v:["--version"],h:["--help"]}`, full argv and `2`; then the following native-console rendering of the remaining calls (followed by F-001 help output and exit 0):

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

Assumption: the sample's whitespace, quote style, function labels, `undefined` formatting and lack of ANSI on inspected objects use modern Node native console with colors disabled and ordinary line width; file paths, full map dump, inspect wrapping, and possible ANSI depend on the host. The indexed contract is the exact arguments/call order and stderr routing, not that every Node version inspects objects identically. No source was run to obtain the sample.

### read-installed and manifest normalization

Derived from `node_modules/read-installed/read-installed.js` 4.0.3, `node_modules/readdir-scoped-modules/readdir.js` 1.1.0, `node_modules/slide/lib/async-map.js` 1.1.6, `node_modules/read-package-json/read-json.js` 2.1.2, `node_modules/json-parse-even-better-errors/index.js` 2.3.1, `node_modules/normalize-package-data/lib/normalize.js`, `node_modules/normalize-package-data/lib/fixer.js`, `node_modules/normalize-package-data/lib/extract_description.js` 2.5.0, and `node_modules/hosted-git-info/index.js`, `node_modules/hosted-git-info/git-host.js`, `node_modules/hosted-git-info/git-host-info.js` 2.8.9.

1. Resolver takes folder, options, callback. Clones options, numeric depth or `Infinity` clamped ≥0; `dev` Boolean; per-scan realpath map and findUnmet seen list. Read scoped list (expand `@scope/kid`, lexically sorted; filter resulting names whose first character is `.` in resolver), manifest and lstat/realpath; missing installed list → empty. Under parent read errors return `(null, [])` (no array contribution to asyncMap); root missing/bad manifest can become synthetic `{dependencies:{},path:folder}` with `ANY` declarations for installed names; lstat errors take empty-array route. Realpath aliases reuse node object; symlink gains `link`, does not gain parent; parent navigation stops at links. Names mismatching install dir, or valid loose range mismatch, mark `invalid`, not discard; URL/tag ranges presumed valid if not a semver range. In installed-child loop check `depth > opts.depth` (not `>=`), clear that node's dependency map and yield node to that async-map slot rather than recurse. Reconciliation can add the current node under its own `realName` as a self-edge, and if there are no loop iterations there is no clearing at all. The loop computes `rv` from regular/dev specs but calls `readInstalled_` with `obj.dependencies[pkg]`, not `rv`; dev range alone does not trigger initial loose-range validation. AsyncMap gathers callback results in completion order; declared dependency keys keep original insertion when replaced, newly encountered physical children insert in completion order; top-level emission re-sorts by final key, but duplicate winner can be sensitive to traversal. Root and direct children are discovered for `depth:0`; inheritance can still resolve edges to already discovered nodes. Skip unresolved optional dependency strings. No lockfile or registry lookup.
2. Node shape is shallow logical description, not JSON serialization: copied normalized manifest enumerable string keys (including arbitrary custom metadata and derived `_id`, see below), adding or replacing `invalid` if mismatch, `realName`, `dependencies`, `_dependencies`, `extraneous:true`, `path`, `realPath`, `link` (possibly undefined), `parent` for nonlink child, `depth`; then `peerDependencies` default `{}` in findUnmet, `root:true` on root, `peerInvalid:true` if flagged, and `extraneous:false` for reached nodes. `findUnmet` resolves each string via first object-valued dependency of name or `realName` match going up incl. self; keeps unmet string otherwise, writes mismatch log then marks found.invalid. Peer lookup begins at parent (or own dependencies at root); absent peer adds unresolved string, mismatch marks peerInvalid. Recursively resolve with identity seen guard. `unmarkExtraneous`: root, then recursively reachable via original `_dependencies` plus root/link dev requirements if `opts.dev`, plus peers, using same upward lookup. `_dependencies` and overlaid `dependencies` are distinct objects; adding dev/peer in unmark modifies original requirement map. Fields from this shape can enter custom output if truthy strings or falsy defaults; graph-valued fields aren't copied by `flatten`. For fixture concrete roles: root `path=realPath=/audit/desk,depth=0,realName=desk,link=undefined,no parent,root=true,extraneous=false`; `@team/a` and all immediate children have realName equal install name, `depth=1`, actual absolute path/realPath, parent=root, `link=undefined`, default peers `{}`; extra extraneous true, dev nonextraneous only in default scan; dependency of `@team/a` is the same b object; no invalid flags. Missing range is a string `1.x` and yields no row. High-risk: physical directory walk cannot reproduce these edges or reachability.
3. Manifest reader callback folder/package.json UTF-8, strips BOM, `safeJSON` adds symbol fields for original newline/indent (discarded by resolver's enumerable-string copying). On ENOENT check non-directory, otherwise `index.js` fallback for `/**package` plus whitespace/end-of-line and terminating `**/` at line end, strip leading doc-comment stars and parse; same embedded-block parse attempted after JSON failure. Invalid JSON with no fallback returns `Error('Failed to parse json\n' + ex.message)` with `code:'EJSONPARSE'`, `file`; wrapped library parse message depends on runtime's JSON error syntax, then app resolver commonly swallows manifest errors. Cache cloning in this snapshot creates local arrays/objects but does not return them; do not model duplicate raw manifest texts as safe guaranteed cache hits. Readme glob accepts case-insensitive `README`/`README.*`, no directories; first match to `/\.m?a?r?k?d?o?w?n?$/i`, otherwise last exact uppercase-basename `README` seen or first match. Add `readme`, `readmeFilename`; no read success means both absent until normalization. Extra readers: optional AUTHORS → contributors (strip comment-only lines, trim/filter), gypfile/server.js generate scripts where absent, scriptpath strips leading `[./]node_modules/.bin/` form via `/^(\.[/\\])?node_modules[/\\].bin[\\/]/`, dirs populate man/bin, package bin normalized, bundle alias normalized and true expands dependency keys, `.git/HEAD` or referenced/packed refs determine `gitHead`; errors in optional reads not all equivalent (see source). No Git command.
4. Normalize: exact order name, version, description, repository, modules, scripts, files, bin, man, bugs, keywords, readme, homepage, license, dependencies, people, typos; append `_id` as name@version. `name`: trim non-strict; default `""` when falsy, non-string `name field must be a string.`, invalid encoded/leading dot/reserved names produce `Invalid name: ` + JSON.stringify(name). `version`: missing `""`, otherwise `semver.valid(ver,true)` or `Error('Invalid version: "' + ver + '"')`, `semver.clean(ver,true)`. Fixture `v1.0.0` → `1.0.0`, `1.x` range includes 1.0.0; high risk loose parsing/prereleases at edges. Description: remove truthy non-string then if absent and readme not sentinel, trim/split on LF, skip initial hash-heading/blank lines with `d[s] && d[s].trim().match(/^(#|$)/)`, take first following block to empty line, join with spaces and trim. Missing readme → `ERROR: No README data found!`. License validates for warnings, does **not** change raw field. Dependencies: objectify strings split `/[\n\r\s\t ,]+/`; arrays keep strings and split each on `/(:?[@\s><=])/`, first prefix name, reconstruct/trim remainder/drop leading `@`; optionals overwrite matching dependency constraints; bundle keys add `*` if not already a dependency; dependencies and devDependencies drop non-string values and normalize hosted URL ranges. Author string or object → name plus ` <email|mail>` plus ` (url|web)` then parse regex `/^([^\(<]+)/`, `/<([^>]+)>/`, `/\(([^\)]+)\)/`, emitting `name`, `email`, `url` in that native object order when matched. Author.url becomes app url even if top-level url supplied. `g` readme `# G` with an empty line is followed by the description paragraph; normalizer stops treating blank/heading lines as header at first nonempty paragraph.
5. Repo: `repositories[0]` overrides; strings become `{type:"git",url:r}`. Hosted recognizer accepts GitHub, BitBucket, GitLab, Gist, exact protocols/templates and host-path tests in indexed files; parses `owner/repo` as `github:owner/repo`, supports scp-like form, decodes path components, credential behavior protocol-dependent, returns unique recognized GitHost or undefined. For fixture `org/desk` → `github:org/desk` → hosted default `shortcut` → `git+https://github.com/org/desk.git`, and normalizer adds github `bugs.url` and `homepage` when absent; app emits `https://github.com/org/desk`. Non-hosted repository string like `https://example.org/repo.git` → preserves in normalized URL, app removes trailing `.git`. `homepage` is string with protocol, prepends `http://` to valid absent-protocol strings, deletes nonstring; author.url/app URL is separate. Graph only supplies normalization as indexed, never follows hyperlinks.

#### F-004: worked graph edges and branch effects

Evidence: read-installed `:194–245` (realpath cache and install edges), `:250–261` (physical insertion and optional string deletion), `:268–349` (inheritance and peers), `:352–398` (reachability and ancestor lookup), `lib/index.js::flatten` (record keys, visited cutoff and subtree pruning). Below, changes are independent variants of the realistic fixture. `X → Y` denotes an edge whose value is the same in-memory object, not a copied manifest.

| Variant | Exact graph result and app-visible consequence |
|---|---|
| **Nested duplicate, same key:** add `node_modules/@team/a/node_modules/b/package.json` = `{"name":"b","version":"1.0.0","license":"Apache-2.0"}`. Keep both b installations and root declaration order. | `a.dependencies.b → nested b`, `desk.dependencies.b → hoisted b`; both are distinct objects with same record ID `b@1.0.0`. First `@team/a` descent inserts nested b, and root's direct hoisted b edge is skipped including its descendants. Emitted `b@1.0.0` has `Apache-2.0`, not the hoisted array. The map keys' sorted positions do not change. If only root manifest declaration order changes to put `b` before `@team/a`, hoisted b wins; its baseline `["BSD-3-Clause","MIT"]` returns. Remove the custom schema's `path:false` to observe which absolute package path is emitted. |
| **Nested other version:** same addition but `"version":"2.0.0"`, leaving a's requirement `"1.x"`. | Initial physical range check flags nested `b.invalid=true`; a's dependency becomes the physically installed nested b, not hoisted b, regardless of satisfaction; both b versions emit. This physical mismatch sets invalid but does not call `opts.log("unmet dependency", …)`. |
| **Inherited version mismatch:** no nested b; change `@team/a.dependencies.b` to `"2.x"`. | `findDep` finds hoisted b1 from parent, assigns `found.invalid=true`, stores the edge **anyway**. Calls `opts.log` with two exact argument strings: `"unmet dependency"` and `"/audit/desk/node_modules/@team/a requires b@'2.x' but will load\n/audit/desk/node_modules/b,\nwhich is version 1.0.0"`. The second newline follows the comma exactly. With debug log enabled, stdout receives this debug call using the namespace formatting contract; with it disabled there is no default diagnostic, exclusion, or exit. Result otherwise matches baseline. Changing the range to `"latest"` skips the validRange mismatch/log test and still resolves the edge. |
| **Missing optional, even with hoisted installation:** change a's b declaration to `optionalDependencies:{"b":"1.x"}` and no local b install, root still installs b. | Normalizer merges b into a's requirements; a's reconciliation deletes `a.dependencies.b` while string. `_dependencies.b` remains `"1.x"`; it may still unmark root b through `findDep` during reachability, but `findUnmet(a)` no longer reconstructs the missing edge. Root b is visited directly and still emitted once. A local installed optional, by contrast, replaced the string before deletion and survives. |
| **Peer found, peer missing, peer mismatched:** give `@team/a` no ordinary `dependencies`, and `peerDependencies:{"b":"2.x","z":"1.x"}`. | Parent b found and marked `peerInvalid:true` by peer check; no new entry `a.dependencies.b` is assigned by that branch, and no unmet-range logger call for the mismatch. Missing z is written to `a.dependencies.z = "1.x"`; no z row. `_dependencies` gets peer requirements during unmarking, so peer b can make a hoisted dependency non-extraneous even if root did not declare it (provided a is reached and physical b exists). A nonroot peer search checks parent map values as truthy, not only objects; an unresolved truthy range can short-circuit the upward search and is not proof of an installed peer. |
| **Self-reference from declared range:** add `"dependencies":{"b":"1.x"}` to hoisted b without another b beneath it. | `findDep(b,"b")` ignores its range-valued child then matches `r.realName === "b"` at self. The stored edge `b.dependencies.b → b` is a cycle; identity guards in resolver and already-recorded key in `flatten` prevent unbounded recursion. An ancestor-name reference also resolves by `realName` if no closer object, e.g. a declaration `"desk":"1.x"` on a resolves back to the root. |
| **Dev-only versus link boundary:** add `devDependencies:{"extra":"1.x"}` to ordinary a, no local extra. | Nonroot nonlink dev requirements are not added by `unmarkExtraneous`; `extra` remains extraneous. Separate link variant: add root requirement `linkdep:"*"` and a symlink `/audit/desk/node_modules/linkdep` → `/audit/linked` with `{"name":"linkdep","version":"1.0.0","devDependencies":{"inner":"1.x"}}` at the target, plus target `node_modules/inner/package.json` = `{"name":"inner","version":"1.0.0","license":"ISC"}`. Assumption: `/audit/linked` is the canonical realpath, and no other traversal aliases it. linkdep's graph `path` is symlink install path, `link` and `realPath` are `/audit/linked`, `parent` is absent, `depth:1`. `inner` is discovered by physical scan under the link path, parent=linkdep; root search above link stops there. With default dev, linkdep's dev requirements unmark inner; with production, inner stays extraneous and is skipped. |
| **Realpath collision:** add two undeclared physical symlink install names `alias-a`, `alias-b` to the same external target manifest, and do not install that target separately. | First candidate passing `next` readiness records the cached object with its own `realName`, `path`, and link target; the other returns that same object. Root reconciliation uses **`dep.realName`**, so both callback values assign the winning realName key, not separate alias keys (a declared losing install name may still hold its unresolved range). The lexical launch order is not a guarantee of which wins. Assumption: filesystem resolves both links to the same canonical string and callbacks complete successfully, with no external alias already in cache. Preserve winner by actual resolver order, not by sorting realpaths. |
| **Order-sensitive distinct subtree:** add two undeclared *ordinary* root siblings `p` and `q` with matching named manifests `{"name":"p","version":"1.0.0","dependencies":{"dup":"*"}}` and same for `q`. Install nested `dup@1.0.0` under each, with `"license":"MIT"` under p and `"license":"ISC"` under q. | With default scan, p and q are appended in completion order; both may be extraneous but neither is filtered without a scope flag. The first visited subtree contributes the sole `dup@1.0.0` row (MIT or ISC); lexical emission sort never decides the winning content. This contrasts with the baseline fixture, where the only two completion-dependent tails contain no competing key. |

Dependency test corroboration (not additional application test requirements): indexed `node_modules/read-installed/test/depth-0.js` explicitly deletes self-edges before checking subdependency count; `node_modules/read-installed/test/extraneous-dev.js` distinguishes root requirements from ordinary child's dev-only dependency; `node_modules/read-installed/test/grandparent-peer.js` checks ancestor peer lookup; `node_modules/read-installed/test/cyclic-extraneous-peer-deps.js` and `node_modules/read-installed/test/linked-dep-dev-deps-extraneous.js` cover peer reachability cycles and link dev behavior. None were run.

#### F-004: exact resolver error examples and boundary with F-005

* **Missing start** `--start /audit/not-present --no-color --json`, no debug. Assumption: path is absent, `fs.lstat` returns a missing-path error and process uses ordinary Node console. Resolver `:170–189` returns `(null, [])`, not `(ENOENT, undefined)`; `resolveInheritance` sets `dependencies:{}`, `findUnmet` adds empty `peerDependencies`, root marker and non-extraneous state are set, and final resolver callback is `(null, graph)`. It is still an Array with these named properties. `flatten` deletes its nameless row and F-005 synthesizes `Error('No packages found in this path..')`. CLI stderr is `Found error\n` followed by first diagnostic line `Error: No packages found in this path..\n` (runtime stack omitted from contract); stdout is exactly `{}\n\n`; ordinary exit **0**. Runtime ENOENT from lstat is **not** the displayed diagnostic. Indexed `node_modules/read-installed/test/empty.js` asserts null error, a graph, and zero dependency keys on an unknown folder; app's `tests/test.js` only checks Error type for the no-package case.
* **Root or child malformed manifest**: assume `package.json` exists as a zero-byte readable file, no `/**package…**/` fallback, directory is readable. `node_modules/read-package-json/read-json.js:95–103,464–470` and indexed `node_modules/json-parse-even-better-errors/index.js` yield outer `Error` with message prefix `Failed to parse json\n`, `code = "EJSONPARSE"`, and `file` equal to that manifest path. Assumption: native empty-input V8 message `Unexpected end of JSON input`, hence outer `.message` is `Failed to parse json\nUnexpected end of JSON input while parsing empty string`. At **root**, read-installed `:160–166` suppresses the error and uses synthetic `{dependencies:{},path:folder}`, then seeds declared `ANY` keys from the installed list; no root row but children may appear. At **child**, `next(er)` returns `(null, [])`; async-map concatenates zero items and no child object is inserted. A predeclared requirement may remain a string; if child was extra it has no edge at all. Neither prints the manifest error in ordinary CLI scan. If no rows are left, use the same recoverable no-packages behavior above. A manifest validation `Error('Invalid version: "' + data.version + '"')` from normalize-package-data (e.g. `version:"not-a-version"` → `Invalid version: "not-a-version"`) is forwarded to the reader callback and then swallowed at the same resolver branches, without any `EJSONPARSE` wrapper.
* **Scoped list error**: create `node_modules/@bad` as a regular file alongside otherwise valid installed children. Assumption: scoped readdir on that path fails with native `Error: ENOTDIR: not a directory, scandir '/audit/desk/node_modules/@bad'`. The scoped reader forwards the failure, then read-installed sets `i=[]` for the whole root installed list; it does not keep adjacent valid children. Root declarations can remain unresolved strings. With the fixture's valid root manifest, root is emitted alone, no `Found error`, no default surfaced ENOTDIR. Same empty-list mapping for a `node_modules` enumeration error or absent `node_modules`. Optional debug channels can separately log operations; they do not turn swallowed filesystem errors into callback errors.
* **Existing file instead of start folder**: for `--start /audit/desk/package.json --no-color --json`, assume ordinary regular file and POSIX filesystem. Resolver's child directory and nested manifest lookup fail, but root lstat and realpath succeed, so the synthetic root keeps `path="/audit/desk/package.json"`. Since `existsSync` is true on a file, app flatten `lib/index.js:152` attempts `fs.readdirSync` on that file. Assumption: POSIX Node diagnostic is `Error: ENOTDIR: not a directory, scandir '/audit/desk/package.json'`; this later exception is **not** swallowed by the resolver. Stderr, exit **1**, no `Found error` prefix, no JSON, excluding unrelated prior debug. This is different from missing start.
* **Resolver reports a genuine `cb(er)` without graph**: top-level resolver has the branch at `:135–142` and app does not check `err` before using `json` at `lib/index.js:298–306`. If graph is undefined, earliest dereference on the default CLI path is `json.name` in `flatten` (`json.path` in the option construction if relative paths enabled). Assumption: modern V8 emits `TypeError: Cannot read properties of undefined (reading 'name')` (or `'path'`); fatal stderr/1, not a renderable callback error. This is a conditional source trace, **not** a claim that the ordinary missing/unreadable inputs above reach it: indexed ordinary I/O branches generally null out the error. No concrete natural trigger for that callback-without-graph branch was established by the index.

### SPDX identifier/expression parser — 3.0.1

Derived from `node_modules/spdx-expression-parse/index.js`, `node_modules/spdx-expression-parse/scan.js`, `node_modules/spdx-expression-parse/parse.js`; indexed data: `node_modules/spdx-license-ids/index.json`, `node_modules/spdx-license-ids/deprecated.json` (3.0.24), `node_modules/spdx-exceptions/index.json` (2.5.0). Scans literal spaces only, token attempt order `WITH` `AND` `OR` `(` `)` `:` `+`, `DocumentRef-` id, `LicenseRef-` id, standard/deprecated identifier or exception (`/[A-Za-z0-9-.]+/` as implemented, not an independently rewritten lexer). Parser accepts atoms in order parenthesized expression, document/license reference, standard license; trailing syntax rejected. `+` then optional `WITH` exception on standard licenses; precedence AND > OR, right-associative. Leaves `{license,plus?:true,exception?:string}` or `{license:"DocumentRef-x:LicenseRef-y"}` and binary `{left,conjunction:"and"|"or",right}`. App retains original expression, not AST or normalized output.

Worked examples: `'MIT OR ISC'` → two standard atoms, binary or, original string to desk record; `ISC`, `BSD-2-Clause`, `MIT` → single leaves; `'MIT AND ISC OR BSD-2-Clause'` → or node whose left child is and; `'MIT OR'`, `''` and `'(  )'` → `TypeError: Cannot read properties of null (reading 'type')` in `parseLicenseRef` (see precise empty-parentheses trace below). `MIT +` → scanner ``Error: Space before `+` ``; `MIT WITH` → ``Error: Expected exception after `WITH` ``; `MIT\tOR ISC` → scanner ``Error: Unexpected `<TAB>` at offset 3`` where `<TAB>` denotes the actual tab; `hello` → ``Error: Unexpected `h` at offset 0``. Reference without id produces `Expected idstring at offset <index>`; missing colon after DocumentRef gets ``Expected `:` after `DocumentRef-...` ``. Missing close after valid operand gets ``Expected `)` ``; extra tokens after successful node get `Syntax error`. Deep standardized grammar plus implementation defects.

Empty excluder exact trace: `'(  )'` scans `[OPERATOR('('),OPERATOR(')')]`; inner parseAtom at `)` tries all atom parsers, none returns a node; `parseParenthesizedExpression` consumes `)` and returns undefined; **outer** `parseAtom` now calls `parseLicenseRef()` because first operand is falsy, `token()` returns null and `t.type` throws `TypeError: Cannot read properties of null (reading 'type')`. This is not a scanner or explicit syntax error. With `--exclude 'Public Domain'` on fixture the first record is ISC and correction is truthy, so this exact uncaught failure occurs before output; the small Public Domain-only source test short-circuits and never sees this path.

#### F-005: indexed parser data completeness

CodeGraphContext returned the full `File.source` for each indexed table. Counts and checksums below were calculated on that **data**, not by running the parser or CLI. These files are local installed package snapshots with versions confirmed by the indexed lock/package manifests. Use the complete [SPDX snapshot appendix](#appendix-spdx-snapshot) for fixtures; examples alone are not a replacement dataset.

| Indexed source / version | Complete table | Used by | Data checksum |
|---|---:|---|---|
| `node_modules/spdx-license-ids/index.json` / 3.0.24 | 708 distinct active IDs | parser and spdx-correct's generated fallback groups | `a1012c3c` |
| `node_modules/spdx-license-ids/deprecated.json` / 3.0.24 | 26 distinct deprecated IDs | parser adds them after the active list, also visible to correction via parser validity; **not** inputs to generation of correction fallback groups | `86c8945a` |
| `node_modules/spdx-exceptions/index.json` / 2.5.0 | 66 distinct exceptions | parser scanner | `bbb5b183` |
| `node_modules/spdx-exceptions/deprecated.json` / 2.5.0 | 1, `Nokia-Qt-exception-1.1` | **not loaded** by `scan.js`; negative membership fixture | `9452600e` |
| `node_modules/spdx-ranges/index.json` / 2.1.1 | 36 arrays, 10 nested equal-rank groups, 143 identifier occurrences, 141 distinct IDs | both spdx-compare (rank tests) and spdx-satisfies (same-family overlap when both have `+`) | `a64106b1` |

Checksum definition: 32-bit FNV-1a of the ASCII bytes of compact `JSON.stringify` of the parsed array, no trailing LF; this checks exact spellings, nesting and order, independent of formatting in the indexed file. Active/deprecated IDs have no overlap; all 734 are disjoint from the 66 loaded exception strings. Every range identifier, including deprecated IDs like `AGPL-1.0`, `GPL-2.0` and `bzip2-1.0.5`, exists in those 734. The only range IDs repeated across families are `MPL-1.0` and `MPL-1.1`; do not merge the two MPL families by transitive closure. No loaded license or exception starts with `WITH`, `AND`, `OR`, `DocumentRef-` or `LicenseRef-`, and all fit the identifier character regex. The corrector's active-ID-only `^(.*)-\d+\.\d+$` grouping yields **93** sole-version fallback pairs after excluding `APL`; copy the full active ID array rather than using a short fallback list. Assumption: snapshot parity targets these exact installed versions, not a reconstruction of whatever dependency resolution existed historically on Node 6/8. No runtime refresh or newer SPDX release should replace these arrays.

#### F-005: test-first parser vectors (derived from indexed code)

`scan.js` scans the whole source before parsing. It skips literal space only, and `read(regex)` uses `.match` against `source.slice(index)` but advances only by the match length, **not** `match.index + length`. String operators must begin exactly at the cursor, yet need no delimiter after their spelling. `parse.js` records explicit `license`, optional `plus`, optional `exception` in that order; for binary nodes use `left`, `conjunction`, `right` in that order. References are kept as a single string property and the ref atom consumes neither plus nor `WITH`. Exact membership is case-sensitive, no canonicalization.

| Parser input | Expected AST or failure |
|---|---|
| `3D-Slicer-1.0`, `xkeyboard-config-Zinoviev`, `bzip2-1.0.5` | One `{license:<exact input>}` per string. First two active, third deprecated; include high/low list boundaries and case in the corpus tests. |
| `MIT WITH LLVM-exception` | `{license:"MIT",exception:"LLVM-exception"}`. Scanner/parser do not require a prescribed license/exception pairing. |
| `MIT WITH Nokia-Qt-exception-1.1` | ``Error: Unexpected `N` at offset 9``, from the scanner because the deprecated exception table is not loaded. |
| `MIT WITH GPL-2.0` | Scanner accepts the deprecated **license** token, then parser throws ``Error: Expected exception after `WITH` ``. |
| `DocumentRef-Local:LicenseRef-X` / `LicenseRef-local` | Respectively `{license:"DocumentRef-Local:LicenseRef-X"}` and `{license:"LicenseRef-local"}`. `LicenseRef-local+` instead leaves an operator unconsumed → `Error: Syntax error`. `LicenseRef-` → `Error: Expected idstring at offset 11`. |
| ` MIT ORISC ` | `{left:{license:"MIT"},conjunction:"or",right:{license:"ISC"}}`; spaces outside tokens ignored; no delimiter required after `OR`. |
| `MIT OR ISC OR X11` | Right-associated OR: left `MIT`, right `(ISC or X11)`. `MIT OR ISC AND X11` is left `MIT`, right `(ISC and X11)`. |
| `GPL-2.0+ WITH Bison-exception-2.2` | `{license:"GPL-2.0",plus:true,exception:"Bison-exception-2.2"}`. `GPL-2.0 +` instead throws scanner ``Error: Space before `+` ``. |
| `mit` / `MIT\tOR ISC` | Scanner ``Error: Unexpected `m` at offset 0`` / ``Error: Unexpected `<TAB>` at offset 3`` (actual tab between literal backticks). No case folding or general whitespace. `!MIT` is rejected at offset **3** with ``Error: Unexpected `T` at offset 3``: unanchored regex found MIT starting at offset 1 but advanced by only 3; scanner fails on the residual `T` before parser runs. |
| `(MIT`, `MIT OR )`, `MIT OR`, `(  )`, `DocumentRef-Local:` | Respectively ``Error: Expected `)` ``, `Error: Expected expression`, and for the final three an unchecked null-`type` access at `parseLicenseRef`. Assumption: modern Node/V8 message `TypeError: Cannot read properties of null (reading 'type')`; legacy wording may be `TypeError: Cannot read property 'type' of null`. Do not replace these with `Syntax error`. |

For table-derived tests before implementation, enumerate the complete 734 IDs as standalone license leaves and all 66 exceptions appended after `"MIT WITH "`; also assert that bare exception tokens are not license leaves (`LLVM-exception` alone → `Error: Syntax error`). These are proposed tests derived from dependency code, not additional historical source tests. On F-003 the same valid expressions are returned as original input, not these ASTs, and parser errors are swallowed by the classifier probe. F-005 may instead propagate a parser exception while checking an exclusion.

### SPDX correction and matching

Derived from `node_modules/spdx-correct/index.js` 3.2.0, `node_modules/spdx-satisfies/index.js` 4.0.1, `node_modules/spdx-compare/index.js` 1.0.0; indexed `node_modules/spdx-ranges/index.json` 2.1.1 provides version ordering/cross-series groups. `spdxCorrect` expects nonblank string, throws `Error('Invalid argument. Expected non-empty string.')` for invalid input; returns corrected string or null. Trim then try in order: valid original; valid after trimming off trailing `+`; first valid changed standalone transformation; first valid result of each transposition (validate then try transformations); substring last resort; each transposition then last resort; null. Transposition and substring candidates sort descending search text length then uppercase `localeCompare`. First matching substring uses uppercased **input** and literal search key, without uppercasing search key again. Standalone transformations: uppercase, trim, remove all dots, remove all whitespace, all whitespace → `-`, first `v`→`-`, digit delimiter → `-n`, digit delimiter → `-n.0`, version-marker delimiter → `-n`, same with `.0`, capitalize first char, first `/`→`-`, replace spaced `V` prefix and add `.0` to ending digit, append `-or-later` if contains `3.0` else `-only`, append `only`, terminal digit → `-n.0`, BSD trailing digit to `-n-Clause`, `/(-| )clause(-| )(\d)/` → `-$3-Clause`, Modified/New/Revised BSD → `BSD-3-Clause`, Simplified BSD → `BSD-2-Clause`, Free/Net BSD → `BSD-2-Clause-$1BSD`, Clear BSD → `BSD-3-Clause-Clear`, Old/Original BSD → `BSD-4-Clause`, prepend `CC-`, prepend `CC-` and append `-4.0`, replace Attribution/NonCommercial/NoDerivatives→BY/NC/ND and normalize numeric separator/remove International, same with CC- and -4.0. Strip/trim transformations are tested separately against original per attempt, not pipelined. Exact transposition and fallback data in indexed implementation (see Appendix: Correction data).

Default upgrade only applies to exact whole string: `GPL-1.0, LGPL-1.0, AGPL-1.0, GPL-2.0, LGPL-2.0, AGPL-2.0, LGPL-2.1` append `-only`; `GPL-1.0+, GPL-2.0+, GPL-3.0+, LGPL-2.0+, LGPL-2.1+, LGPL-3.0+, AGPL-1.0+, AGPL-3.0+` replace last `+` with `-or-later`; `GPL-3.0, LGPL-3.0, AGPL-3.0` append `-or-later`; otherwise return unchanged. Thus valid deprecated input can fail the application's equality test. Fixture: `MIT` preserved; BSD disjunction preserved; `Public Domain` → null; `Apache` → Apache-2.0 (substring fallback); `GPL-2.0` → GPL-2.0-only; UNLICENSED → Unlicense; Custom example URL → null. Test comma Apache phrase is in invalid list because corrected `Apache-2.0` differs from input, but exact raw phrase matches before satisfaction.

`spdxSatisfies(first, second)` parses both, normalizes AST: code's `endsWith` is `indexOf(substring) === string.length - 1` (not true suffix check); first branch replaces `'-or-later'` and sets plus, second checks `'-only'` but replaces `'-or-later'` and deletes plus. In ordinary fixture these conditions do not normalize full GPL-2.0-only; preserve implementation, not desired standard. Compare exceptions for exact identity first. Two plain licenses compare exact ID; one plus matches exact or greater/equal `spdx-compare` in same ordered range (same group index counts as equal); both plus match exact or same range. Compare branches: both and → pair straight or swapped with both pairs necessary; first and only → both halves vs other; first or → either vs other; when only second is a branch swap operand roles. Fixture `( MIT OR (0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause) )` matches MIT, BSD-3-Clause, BSD-2-Clause and `MIT OR ISC`, not ISC, Apache-2.0, GPL-2.0-only or Unlicense. Single GPL IDs corrected on left can differ from GPL tokens inside expressions. Invalid expression uncaught from parser, not converted to false; see exact empty-excluder trace. Risk: deep nonstandard quirks, can’t replace with simple sets or assume modern SPDX model.

#### F-005: test-first range and exclusion vectors (derived from indexed code)

`node_modules/spdx-compare/index.js` parses each operand, requires a `license` own property and uses the ID alone (drops plus/exception for numeric-rank lookup). A compound input to direct `compare.gt/eq/lt` fails with `Error: "<input>" is not a simple license identifier`; no ranges → false even when strings are identical. In each family, lookup is the first position whose string is equal or whose nested group contains the ID (`node_modules/array-find-index/index.js` 1.0.2, native `findIndex` or linear equivalent). For a predicate, return true if **any single family** contains both IDs and satisfies the rank comparison. One plus in spdx-satisfies is symmetric in argument ordering but the plain ID must be at/above the plus ID's rank; both plus need a shared family, irrespective of relative ranks. For valid nonempty IDs neither multi-character suffix can start at `length - 1`; the indexed `endsWith` defect means ordinary `-only` / `-or-later` spellings retain their exact ID and original plus flag. Do not repair them while porting.

| Layer and operands | Expected result and consequence |
|---|---|
| compare `gt("Apache-2.0","Apache-1.1")`, `lt("Apache-1.1","Apache-2.0")`; `eq("GPL-2.0","GPL-2.0-only")`; `eq("MIT","MIT")` | `true`, `true`, `true`, `false` respectively. The two GPL IDs share rank 1, MIT is absent from every range. |
| compare `gt("OLDAP-2.2.2","OLDAP-2.2.1")`; `gt("PHP-3.01","PHP-3.0")`; `gt("MIT OR ISC","MIT")` | `true`, `true`, and `Error: "MIT OR ISC" is not a simple license identifier`; test nested version syntax as data, not semver. |
| satisfies `("Apache-2.0","Apache-1.1+")`; `("Apache-1.0","Apache-1.1+")`; `("Apache-1.0+","Apache-2.0+")` | `true`, `false`, `true`; latter both-plus requires common family only. |
| satisfies `("GPL-3.0-only","GPL-2.0+")`; `("GPL-2.0-only","GPL-2.0+")`; plain `("GPL-2.0","GPL-2.0-only")`; plain `("GPL-3.0-only","GPL-2.0-or-later")` | `true`, `true`, `false`, `false`. Rank equivalence applies only in the plus branches; `-or-later` is not implicit plus here. |
| satisfies `("MPL-2.0+","MPL-1.1+")`, `("MPL-1.1+","MPL-2.0-no-copyleft-exception+")`, `("MPL-2.0+","MPL-2.0-no-copyleft-exception+")` | `true`, `true`, `false`; two overlapping ranges are not one merged family. |
| satisfies `("MIT+","MIT+")`; `("MIT+","ISC+")`; `("MIT WITH LLVM-exception","MIT")`; `("GPL-2.0+ WITH Bison-exception-2.2","GPL-3.0-only WITH Bison-exception-2.2")` | `true`, `false`, `false`, `true`. Same ID can match without being in a family, but exception comparison is exact first. |
| satisfies `("MIT AND ISC","ISC AND MIT")`; `("MIT AND ISC","MIT")`; `("MIT AND (ISC OR X11)","(MIT AND ISC) OR (MIT AND X11)")` | `true`, `false`, `false`. The last is logically distributive but this matcher recurses by binary pair shape, not by normal-form equivalence. |
| correct `GPL-2.0`, `GPL-2.0+`, `"(GPL-2.0+)"`, `Public Domain`, `FSL-1.1-MIT`, `Hippocratic 2.1` | Respectively `GPL-2.0-only`, `GPL-2.0-or-later`, original `"(GPL-2.0+)"`, `null`, original `FSL-1.1-MIT`, and `Hippocratic-2.1` (version separator transform and actual pinned membership). Parenthesizing protects exact-string GPL upgrade here. |
| App `--exclude 'Apache-1.1+'` on baseline fixture | Valid excluder `( Apache-1.1+ )`; d `Apache*` is trimmed to `Apache`, corrected to `Apache-2.0` then greater-rank tested, so only d is removed. Final licenses of retained rows are not replaced with the corrected form. |
| App `--exclude 'GPL-2.0+'` on baseline vs `--exclude '(GPL-2.0+)'` | First token fails equality after correction, leaving `(  )`; first record ISC has truthy correction, so parsing `(  )` fails with the null-`type` TypeError and no report. Parenthesized token passes equality, e's `GPL-2.0*` corrects to `GPL-2.0-only` and matches same rank with exactly one plus; only e is removed. |
| App `--exclude 'BSD'` on baseline; variant where raw manifest array for b is `["BSD-Source-Code","UNKNOWN"]` | BSD union removes baseline b and extra, but not variant b. `BSD-Source-Code` is a valid ID outside the four-member union; UNKNOWN bypass applies to its own array element. Stronger variants `["BSD-3-Clause","UNKNOWN"]` and `["UNKNOWN","BSD-3-Clause"]` **both retain** b: the BSD element sets the match flag, but neither a prior nor a later match undoes the UNKNOWN assignment. In either case only extra is removed; the resulting sequence still starts `@team/a@1.0.0`, `b@1.0.0`, `c@1.0.0` and continues in the original relative order. The original license array is emitted unchanged. |
| App `--exclude ','` or `--exclude 'Public Domain'` on baseline | First case `String.match` yields null and `.map` throws before sorted scan. Second case invalid literal alone leaves `(  )`; ISC hits the parser as detailed above. Neither exception is a recoverable `Found error` callback. Use malformed/invalid-only examples along with successful historic single-package Public Domain exclusion. |

Suggested table-driven coverage: for each family test registered ranks ascending, equal-rank synonyms, both-plus membership, and comparisons across two disjoint families; include overlapping MPL branches and range IDs found only in the deprecated table. Validate all three loaded scanner tables and the nested range table against counts/checksums before behavior tests. Retain the application tests from `tests/test.js` for `MIT, ISC`, escaped comma, BSD alias, Public Domain and custom file reference. Those tests do not by themselves establish table completeness or general range/exception parity.

### Treeify and terminal formatting

`node_modules/treeify/treeify.js` v1.1.0, derived from code. Accept object/array, recursively enumerates own enumerable keys via `for…in` and `hasOwnProperty`; flags `showValues=true`, `hideFunctions` not set. For empty-string keys `makePrefix` uses `──┐` instead of `─ ` after final/non-final fork. Callback appends one LF for each emitted line. `{foo:{licenses:"MIT"}}` → `└─ foo\n   └─ licenses: MIT\n`; `{}` → `""`; `{foo:[1,2],bar:null}` → `├─ foo\n│  ├─ 0: 1\n│  └─ 1: 2\n└─ bar\n`. Array `[]` as a value has label, no child. No sanitization even when data contains ANSI or LF; a user-schema `hasOwnProperty` key as a string can cause `TypeError: obj.hasOwnProperty is not a function`. Fixture traverses in map order, field order, then array-index order; no root line or header, per-line prefixes and exact summary above. Moderate re-derivation risk.

#### F-001: color capability and parser gate

Evidence: `node_modules/supports-color/index.js` 5.5.0, `node_modules/has-flag/index.js` 3.0.0, `node_modules/chalk/index.js` 2.4.2, `lib/args.js::setDefaults`. `has-flag` uses exact `argv.indexOf(prefix + flag)` in full `process.argv`; prefix is `--` for these flag names. A flag only counts before the **first literal `--`** (not nopt's broader all-dashes terminator). No check that the token is syntactically a flag rather than an option value; no case-folding, abbreviation, `--color false` equals-form rewrite, or shorthand expansion.

`forceColor` starts undefined. Presence of any `--no-color`, `--no-colors`, `--color=false` sets false; otherwise presence of any `--color`, `--colors`, `--color=true`, `--color=always` sets true. Negative wins regardless of argv order; then presence of env `FORCE_COLOR` overrides all of those: `env.FORCE_COLOR.length === 0 || parseInt(env.FORCE_COLOR, 10) !== 0`. Therefore `FORCE_COLOR=''`, `'1'`, `'false'` or `'-1'` sets true, and `'0'` or `'0abc'` sets false. It is not a request for a specific level.

Capability evaluation (first returning row wins; on non-Windows):

| Order | Exact input predicate | Level |
|---|---|---|
| 1 | `forceColor === false` | 0 |
| 2 | Raw `--color=16m`, `--color=full` or `--color=truecolor` | 3 |
| 3 | Raw `--color=256` | 2 |
| 4 | `stream && !stream.isTTY && forceColor !== true` | 0 |
| 5 | `'CI' in env` and any of `TRAVIS`, `CIRCLECI`, `APPVEYOR`, `GITLAB_CI` present, or `env.CI_NAME === 'codeship'` (the provider test is within the CI branch) | 1 |
| 6 | `'CI' in env` without one of those providers | `min` |
| 7 | `'TEAMCITY_VERSION' in env` | `/^(9\.(0*[1-9]\d*)\.|\d{2,}\.)/.test(env.TEAMCITY_VERSION) ? 1 : 0` |
| 8 | `env.COLORTERM === 'truecolor'` | 3 |
| 9 | `'TERM_PROGRAM' in env` and `TERM_PROGRAM === 'iTerm.app'` | 3 if `parseInt((env.TERM_PROGRAM_VERSION || '').split('.')[0], 10) >= 3`, else 2 |
| 10 | `TERM_PROGRAM === 'Apple_Terminal'` | 2 |
| 11 | `/-256(color)?$/i.test(env.TERM)` | 2 |
| 12 | `/^screen\|^xterm\|^vt100\|^vt220\|^rxvt\|color\|ansi\|cygwin\|linux/i.test(env.TERM)` (table-escaped pipes, no extra grouping) | 1 |
| 13 | `'COLORTERM' in env` | 1, even if empty |
| 14 | `env.TERM === 'dumb'`, or default | `min` |

`min = forceColor ? 1 : 0`; not a universal floor (e.g. low TeamCity version returns 0 even with force true). CI and most environment rules run **after** the non-TTY gate. The source also has a platform-specific Windows branch before CI, outside this scope. Translate level 0 to `false`; otherwise return `{level, hasBasic:true, has256:level>=2, has16m:level>=3}` in that property order. supports-color exposes stdout and stderr results separately at module initialization. Chalk selects `.stdout`, initializes its instance `level` and `enabled = level > 0`, and exposes the same `stdout` result as `chalk.supportsColor`. `setDefaults` fills absent `args.color` with that result (not forced to Boolean); JSON/CSV/Markdown force `args.color=false` regardless of capability. Neither explicit parsed `color=true` nor a report-format suppression mutates the Chalk instance.

Derived examples (Assumption: POSIX, streams/environment exactly as specified and no conflicting inputs):

| Original argv / stream / env | Chalk stdout capability | `args.color` |
|---|---|---|
| No color flags; piped stdout; `TERM=xterm-256color`, no `FORCE_COLOR` | `false` (non-TTY gate wins) | `false` |
| No color flags; TTY; `TERM=xterm-256color`, no earlier env match | `{level:2,hasBasic:true,has256:true,has16m:false}` | same object |
| No color flags; TTY; `CI='' CIRCLECI='' TERM=xterm-256color` | level 1; env presence counts | level-1 object |
| Piped stdout; `--color=256`, no force override | level 2 (explicit level before non-TTY) | `true` (nopt does not consume `256` as Boolean) |
| Piped stdout; `--no-color --color=256`, no force override | `false` (negative wins) | `true` (last parsed `color` value) |
| Piped stdout; `--color`, `FORCE_COLOR=0` | `false` | `true`; Chalk is still identity and the later key rewrite can delete equal keys |
| Piped stdout; `--color false` and no earlier env match | level 1 (raw `--color` forces) | `false` (nopt consumes the next token) |
| Piped stdout; `--json --color=full`, no force override | level 3 | `false` (format suppression) |
| Piped stdout; `-- --color`, no env override | `false` | `false` |

F-007 style contract: `node_modules/ansi-styles/index.js` 3.2.1 and Chalk's `applyStyle` stringify inputs (`undefined` → `"undefined"`), returning unchanged if disabled, level ≤ 0 or the string is empty. Styles wrap in reverse accumulation order; each replaces existing closing escapes with reopen, closes/reopens across `/\r?\n/g`. ANSI opens/closes (ESC sequences): blue 34/39, dim 2/22, green 32/39, bold 1/22, red 31/39. Fixture no-color means skip calls; color variant `f` → `ESC[1mESC[31mUNLICENSEDESC[39mESC[22m`; scoped key and forced-off behavior above. Moderate risk especially color gating vs policy/exclusion and scoped keys.

`node_modules/debug/src/common.js`, `node_modules/debug/src/node.js` 3.2.7; `node_modules/debuglog/debuglog.js` 1.0.1. Input `DEBUG` split on `[\s,]+`, wildcards `*` → `.*?`, anchored namespace regexes, leading `-` skips before tests of included namespaces. Disabled → no write. Format first argument and namespace; Error coerces to stack or message; `%o` one-line inspect, `%O` multiline. Uncolored `<ISO timestamp> <namespace> <message>\n` (no date if `DEBUG_HIDE_DATE` coerces truthy), colored `  <ANSI color;1m><namespace> <reset>` on each line and `+<elapsed>` suffix; JS console formatting for bound stdout logger, util.format plus LF for stderr logger. `DEBUG_COLORS` coercion yes/on/true/enabled → true, no/off/false/disabled → false, literal null or Number else; defaults stderr TTY; other DEBUG_ options become lower-camel inspect keys. `NODE_DEBUG` resolver and scoped discovery delegated to Node util.debuglog (fallback formats `'%s %d: %s'` stderr). Fixture normal disabled → no extra output; `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=no` → `license-checker:log scanning /audit/desk\n` before report; test suite doesn't assert debug prefix. Moderate risk, dynamic dates and debug timing are not report fields.

### F-002: custom JSON and runtime values

`lib/index.js:593–608` is the authoritative F-002 path. `parseJson` returns `new Error('did not specify a path')` for a non-string; otherwise it calls the Node built-in `fs.readFileSync(jsonPath, { encoding: 'utf8' })` and then native `JSON.parse(jsonFileContents)`. `catch (err) { result = err; }` returns the **original Error object**, unchanged. There is no `stat`, BOM stripping, fallback parser, error wrapping, `console.error`, or exit in this function. `init` assigns that value directly to `options.customFormat`; it is not the callback's scan error. `tests/test.js` only checks `instanceof Error` for malformed, missing and null input; it does not check the message, property descriptors, or an EACCES case. The File index does not contain Node's `fs` or V8's native JSON parser. The indexed dependency `node_modules/json-parse-even-better-errors/index.js` recognizes legacy native token/position and unexpected-end patterns, but is on the **package-manifest** path, not this custom config path: its enhanced context, hex escapes, `position`, `code: 'EJSONPARSE'`, and `systemError` do not apply here.

| Input/failing operation | Returned value and message |
|---|---|
| Non-string `null` passed directly to `parseJson` | Ordinary `Error`; exact source-defined `.message`: `did not specify a path`. This is distinct from a string path whose valid JSON contents are `null`. |
| Path `/audit/layout.json` exists but opening it to read is denied | Assumption: on the supported POSIX Node baseline, ordinary system `Error`, `.message` exactly `EACCES: permission denied, open '/audit/layout.json'`; enumerable own keys in insertion order `errno: -13` (number), `code: "EACCES"`, `syscall: "open"`, `path: "/audit/layout.json"`. Standard `message` and `stack` are non-enumerable own properties; `name` is inherited as `Error`. This models an actual denied **open** by an unprivileged process, not merely a mode bit or a failed later I/O operation. `EPERM` is not an alias for EACCES. |
| Path `/audit/layout.json` missing when opened | Assumption: same baseline, ordinary system `Error`, `.message` exactly `ENOENT: no such file or directory, open '/audit/layout.json'`; same ordered own enumerable keys, with `errno: -2`, `code: "ENOENT"`, `syscall: "open"`, `path: "/audit/layout.json"`. `message`, `stack`, `name` as for denied open. |
| Readable `tests/config/custom_format_broken.json` | Native `SyntaxError`. First bad token is the single quote starting `'version'`: UTF-16 offset **16** (zero-based), line **3**, column **2** (one-based). Assumption: legacy V8/Node template (historical `.travis.yml` lists Node 6 and 8) gives `Unexpected token ' in JSON at position 16`. Assumption: a modern V8 using its property-after-comma diagnostic gives `Expected double-quoted property name in JSON at position 16 (line 3 column 2)`. The indexed fixture fixes the location; the exact text for an unpinned Node/V8 build is **uncertain**, not normalized by the application. Later errors in this file do not determine the returned error. |
| Readable config with empty content or just `{` | Native `SyntaxError` at end of input. Assumption: the legacy V8 wording is `Unexpected end of JSON input` (the indexed wrapper checks the `Unexpected end of JSON` prefix). A modern runtime can use more specific wording for an incomplete object; that wording is **uncertain** for an unpinned runtime. Do not suffix `while parsing empty string` or append a position from the indexed wrapper. |

Assumption: for ordinary native `Error`/`SyntaxError`, `message` and `stack` are non-enumerable and `name` is inherited, so the malformed-file `SyntaxError` has `Object.keys(err) = []`, and does **not** create `message`, `name`, `stack`, `position` or `code` report columns. This is a distinction between the retained native `.message` (observable to a JS caller) and an explicit stream write (there is none for these failures). The exact Node/libuv error values and descriptor ordering above are baseline assumptions, not test assertions; different error origins/platforms may have a different `syscall`, missing `path`, or additional enumerable properties. CLI `--customPath` resolves the path first through nopt; direct JS `parseJson('./x')` supplies `'./x'` to `fs` as-is.

**Projection trace on the realistic fixture.** Deny opening `/audit/layout.json` while leaving permission to scan `/audit/desk`. Under the POSIX EACCES shape above, `Object.keys(customFormat)` is `["errno","code","syscall","path"]`. On a regular record whose normalized manifest lacks `errno`, `code` and `syscall`, the truthy number `-13` is a **schema fallback**, not a manifest value; it is copied as number `errno: -13`. Likewise `code` and `syscall` are copied as fallback strings. For a record whose manifest has a truthy value of one of these keys, the usual custom rule applies: a string replaces the fallback, a truthy non-string skips assignment. `path` is neither suppressed nor reported as the inaccessible config path for ordinary resolved records: the custom loop copies normalized package `json.path` if string, and the built-in path write then ensures it is that package path without changing insertion order. For `desk@1.0.0` the EACCES fixture variant's JSON row, in exact field order, is:

```json
{"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","errno":-13,"code":"EACCES","syscall":"open","path":"/audit/desk"}
```

Changing the same fixture invocation from JSON to CSV yields header `"module name","errno","code","syscall","path"` and desk row `"desk@1.0.0","-13","EACCES","open","/audit/desk"`. Markdown iterates the same four keys in that order. On a malformed config, the expected empty enumerable-key set instead gives the ordinary CSV/Markdown format. In both cases the Error object is still truthy: qualifying license text/copyright extraction runs, normal fields are not suppressed, and successful scan/render has its normal streams and exit. A syntactically valid JSON `null` instead leads to the unchecked access in `include` described above; array/string keys can become ordered custom fields; other primitives usually have no own keys. The baseline fixture file parses to an ordinary ordered map (none of these failure variants apply).

## Feature Slices

| ID | Boundary and main entry points | Depends on | What the next item receives / observable outputs |
|---|---|---|---|
| F-001 | `bin/license-checker` early dispatch + `lib/args.js` parser/defaults; tests/bin-test.js, tests/failOn-test.js, tests/test.js | — | Normalized args, help/version/conflict/comma messages, exit decisions |
| F-002 | `lib/index.js::parseJson` and customPath assignment in `init`; tests/test.js | F-001 | Exact custom schema/returned Error value |
| F-003 | `lib/license.js`, `lib/license-files.js`, readme/files/license transformations in `lib/index.js::flatten`; tests/license.js, tests/license-files-test.js, tests/test.js | F-001 | License classification, selected file order and evidence values for records |
| F-004 | `lib/index.js::init` read options and graph handoff, `flatten`/`include` for package records and field projection; tests/test.js | F-001, F-002, F-003 | Unsorted package record map, paths, data for restrictions |
| F-005 | `lib/index.js::init` ordering, private/unknown, exclusion/selection/empty and debug callback error; tests/test.js, tests/packages-test.js | F-004 | Ordered restricted map and error value |
| F-006 | `lib/index.js::init` policy preparation and first violation; tests/test.js, tests/failOn-test.js | F-001, F-005 | Stop before reporting or pass map/error to render |
| F-007 | `lib/index.js::asTree/print/asSummary/asCSV/asMarkDown/asFiles`, executable callback color/format/destination; tests/test.js, tests/bin-test.js, tests/packages-test.js | F-001, F-002, F-005, F-006 | Exact stdout text, report/copy bytes, errors/warnings, normal termination |

Items listed here are ready to specify; gaps in dependency or historical test environment evidence below are not blockers. No separate blocked item inferred from missing docs. This splits a monolithic `init` by observable responsibility; its own CodeGraphContext call edges and slice-level data dependencies are both recorded.

## Domain Map

Argv → CLI options; optional custom schema → per-field gates/fallbacks and custom columns; installed physical paths + manifests → normalized graph nodes with identity/reachability; graph → package-keyed license records; ordered restricted records → policy result; report format/sink → bytes, file copies and process status.

## Flow Map

### End-to-End Pipeline

1. F-001 parse/default, early help/version/conflict/warning.
2. F-002 read custom config once, F-006 prepare policy lists.
3. F-004 invoke resolver, build graph, flatten; F-003 classify evidence and choose license/notice candidates within flatten.
4. F-005 normalize/sort/select/restrict; F-006 evaluate selected rows and abort or continue.
5. F-005 propagate callback error; F-007 emits diagnostics, decorates keys, renders and selects sink. No separate dispatch item for this chain.

## Risk Map

* **High:** logical graph vs directory enumeration, realpath cache/hoist, optional/link/dev/peer reachability, scope filtering that prunes descendants, dep depth off-by-one, unstable physical child completion order affecting duplicate selection.
* **High:** metadata normalized outside application (repository shortcut/URL, author aliases, version, readme-derived description, Error fields treated as config data). Custom schema does not mean “emit only those fields”; native licenses/private/notice have bypass behavior.
* **High:** SPDX correction/equality/upgrade, tolerant legacy plural arrays, UNKNOWN bypass and invalid empty exclusion expression, unguarded `.indexOf`, sentinel color mixed with list policy, exact classifier branch order. Do not repair quirks during parity migration.
* **High:** first license file index vs first *regular* file vs file actually supplying classification. Non-file and empty/no-match license can diverge from precedence intuition.
* **Moderate:** JS own-property order, CSV escaping deliberately absent, newline counts and tree glyph order, `--files --out` and relative copy paths. Debug logs can contaminate stdout (opt-in).

## Open Questions

* Historical development fixtures installed when tests were written differ from the indexed snapshot. Exact missing bytes and evidence-supported assertion-only replacements for the `locale`, `abbrev@1.0.9` and root LICENSE cases are recorded under Source Test Inventory. Do not claim those replacements are recovered originals.
* F-002 native EACCES/ENOENT errno, property descriptors/order and parser message templates depend on the Node/libuv/V8 runtime. The indexed code establishes passthrough and projection, not the native error constructors; baseline values and variations are labelled above. Inspector formatting across Node versions and sort stability on older runtimes are also not source-tested. This does not block user-visible use cases.
* Manifest extras/glob and hosted URL cases outside the demonstrated fixture have larger compatibility surfaces than lexical filesystem code; inspect indexed dependency files if the Architect chooses reimplementation. No source test specifies these edge cases.

## Evidence Pointers

CodeGraphContext one-file `File.source` queries, including chunking `lib/index.js`, `tests/test.js` and `CHANGELOG.md`; manifest `package.json` and source readme `README.md` (not the identically named fixture); `CONTAINS` named function list, `CALLS` and source trace for callbacks. Graph paths displayed relative to source repository. Source tests and fixtures mapped in next section, dependency files named in contracts. `CHANGELOG.md` is historical corroboration, not precedence over current source (`v25.0.1` updates README; `v25.0.0` depth and options; `v21.0.0` moves private/unknown ahead of filtering). `scripts/contrib.js` and `lib/stack.js` were read as boundary checks, not target tasks.

## Use Cases

* Invoke help/version or pass normal scan flags (F-001); read a schema for report customization (F-002).
* Identify installed packages and collect exact inferred/declared license evidence and metadata (F-003/F-004).
* Restrict to unknowns, omit licenses by rules, choose specific package versions or omit private packages (F-005).
* Gate a CI run on allowed/forbidden license strings (F-006).
* Read a default tree or summary, emit CSV/Markdown/JSON, save a report or copy individual license files (F-007).

## App Tasks

Invoke or get usage; resolve local graph; classify evidence; project fields; narrow results; enforce policy; serialize or copy. Flow order is documented separately from dependencies and source placement.

## Requirements Task List

| Task | Requirement / evidence | Slice |
|---|---|---|
| R-01 | Parse invocation using source argument rules; apply exact early precedence/messages/status (`lib/args.js`, executable, nopt) | F-001 |
| R-02 | Preserve custom config order, field gates and values incl. Error shape behavior (`parseJson`, `init`, `include`) | F-002, F-004 |
| R-03 | Test exact SPDX probe + ordered license guesses and file precedence/copyright rules (`lib/license.js`, `lib/license-files.js`, `flatten`) | F-003 |
| R-04 | Resolve package metadata and logical graph, flatten and keep first identity, structure records in correct emission order (`init`, `flatten`, dependency contracts) | F-004 |
| R-05 | Implement exact sort/sentinels/filter precedence/error and reproduce debug boundaries (`init`) | F-005 |
| R-06 | Trim policy tokens, enforce first exact violation or substring/array match and stderr/exit 1 (`init`) | F-006 |
| R-07 | Serialize five outputs and route to stdout, report file or raw license files with exact LF/streams (`bin/license-checker`, six helpers) | F-007 |

## Feature-to-Task Mapping

F-001→R-01; F-002→R-02; F-003→R-03; F-004→R-02/R-04; F-005→R-05; F-006→R-06; F-007→R-07. Fixture and source tests below apply across owning items; standalone JS APIs are test seams, not a request for an extra target runtime.

## Source Test Inventory

Paths under `tests/` are graph-verified; `R` below denotes project root (`path.join(__dirname,'../')` from test files). Assertions are examples and are not strengthened silently. JS string literals shown with escapes denote exact input/output characters. A `> -1` or `assert.ok` is not a full-output assertion. Test suites were read, not run.

### CLI tests

| File, test name | Item / entry | Input | Assertions |
|---|---|---|---|
| `tests/bin-test.js` — should exit 0 | F-001/F-007 executable | `node <R>/bin/license-checker`, cwd R, stdio ignore | `assert.equal(code, 0)` |
| `tests/failOn-test.js` — should exit 1 if it finds a single license type (MIT) license due to --failOn MIT | F-006 executable | cwd R, `--failOn MIT`, stdio ignore | `assert.equal(code, 1)` |
| same — should exit 1 if it finds forbidden licenses license due to --failOn MIT;ISC | F-006 executable | cwd R, `--failOn 'MIT;ISC'`, stdio ignore | `assert.equal(code, 1)` |
| same — should give warning about commas if --failOn MIT,ISC is provided | F-001 executable | cwd R, `--failOn 'MIT,ISC'`, pipe, collect stderr | `stderr.indexOf('--failOn argument takes semicolons as delimeters instead of commas') >= 0` equals `true` |
| `tests/packages-test.js` — should restrict the output to the provided packages | F-005 executable | cwd R, `--json --packages 'readable-stream@1.1.14;y18n@3.2.1'` | parsed stdout `Object.keys` deep-equal `['readable-stream@1.1.14','y18n@3.2.1']`; commented spdx item not included |
| same — should exclude provided excludedPackages from the output | F-005 executable | cwd R, `--json --excludePackages 'readable-stream@1.1.14;spdx-satisfies@4.0.0;y18n@3.2.1'` | every listed pkg `assert.ok(!packages.includes(pkg))` |
| same — should exclude private packages from the output | F-005 executable | cwd `tests/fixtures/privateModule`, `--json --excludePrivatePackages` | parsed keys `packages.length` equals `0` |

### `tests/license-files-test.js` — `license files detector` (F-003, licenseFiles export)

| Test | Input → exact expected |
|---|---|
| should export a function | `typeof licenseFiles` equals `'function'` |
| no files | `[]` → `[]` |
| no license files | `['.gitignore','.travis.yml','TODO']` → `[]` |
| one license candidate | `['LICENSE','.gitignore','src']` → `['LICENSE']` |
| multiple license candidates detected in the right order | `['COPYING','.gitignore','LICENCE','LICENSE','src','README']` → `['LICENSE','LICENCE','COPYING','README']` |
| extensions have no effect | `['LICENCE.txt','.gitignore','src']` → `['LICENCE.txt']` |
| lower/upper case has no effect | `['LiCeNcE','.gitignore','src']` → `['LiCeNcE']` |
| LICENSE-MIT gets matched | `['LICENSE','.gitignore','LICENSE-MIT','src']` → `['LICENSE','LICENSE-MIT']` |
| only the first LICENSE-* file gets matched | `['license-foobar.txt','.gitignore','LICENSE-MIT']` → `['license-foobar.txt']` |

### `tests/license.js` — `license parser` (F-003, license export)

| Test | Input → exact asserted value(s); `≠` denotes assert.notEqual |
|---|---|
| should export a function | `typeof license` = `'function'` |
| undefined check | `undefined` → `'Undefined'` |
| MIT check | `'asdf\nasdf\nasdf\nPermission is hereby granted, free of charge, to any'` → `'MIT*'` |
| MIT word check | `'asdf\nasdf\nMIT\nasdf\n'` → `'MIT*'` |
| Non-MIT word check | `'prefixMIT\n'` ≠ `'MIT*'` |
| GPL word check | `'GNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989'` → `'GPL-1.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991'` → `'GPL-2.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007'` → `'GPL-3.0*'` |
| Non-GPL word check | same three inputs prefixed `pre` → respectively ≠ `'GPL-1.0*'`, `'GPL-2.0*'`, `'GPL-3.0*'` |
| LGPL word check | `'GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, June 1991'` → `'LGPL-2.0*'`; `'GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, February 1999'` → `'LGPL-2.1*'`; `'GNU LESSER GENERAL PUBLIC LICENSE\nVersion 3, 29 June 2007'` → `'LGPL-3.0*'` |
| BSD check | `'asdf\nRedistribution and use in source and binary forms, with or without\nasdf\n'` → `'BSD*'` |
| BSD-Source-Code check | `'asdf\nRedistribution and use of this software in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nasdf\n'` → `'BSD-Source-Code*'` |
| BSD word check | `'asdf\nasdf\nBSD\nasdf\n'` → `'BSD*'` |
| Non-BSD word check | `'prefixBSD\n'` ≠ `'BSD*'` |
| Apache word check | `'asdf\nasdf\nApache License\nasdf\n'` → `'Apache*'` |
| Non-Apache word check | `'prefixApache License\n'` ≠ `'Apache*'` |
| WTF check | `'DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE'` → `'WTFPL*'` |
| WTF word check | `'asdf\nasdf\nWTFPL\nasdf\n'` → `'WTFPL*'` |
| Non-WTF word check | `'prefixWTFPL\n'` ≠ `'WTFPL*'` |
| ISC check | `'asdfasdf\nThe ISC License\nasdfasdf'` → `'ISC*'` |
| Non-ISC word check | `'prefixISC\n'` ≠ `'ISC*'` |
| ISC word check | `'asdf\nasdf\nISC\nasdf\n'` → `'ISC*'` |
| CC0-1.0 word check | `'The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n'` → `'CC0-1.0*'` |
| Public Domain check | `'Public Domain'`, `'public domain'`, `'Public domain'` → `'Public Domain'` each |
| License at URL check | `'http://example.com/foo'` and `'See license at http://example.com/foo'` → `'Custom: http://example.com/foo'`; `'https://example.com/foo'` → `'Custom: https://example.com/foo'` |
| License at file check | `'See license in LICENSE.md'`, `'SEE LICENSE IN LICENSE.md'` → `'Custom: LICENSE.md'` each |
| Check for null | `'this is empty, hi'` → `null` |
| SPDX licenses / should parse a basic SPDX license | `'MIT'`, `'LGPL-2.0'`, `'Apache-2.0'`, `'BSD-2-Clause'` → equal input each |
| SPDX licenses / should parse more complicated license expressions | `'(GPL-2.0+ WITH Bison-exception-2.2)'`, `'LGPL-2.0 OR (ISC AND BSD-3-Clause+)'`, `'Apache-2.0 OR ISC OR MIT'` → equal input each |

### `tests/test.js` — main tests

Group names in parentheses disambiguate repeated assertions. Default start is R when described as local; `D` denotes `{name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}`.

| Test name (group when needed) | Input / item and symbol | Assertions |
|---|---|---|
| should load init | F-004 `typeof checker.init` | `'function'` |
| should load print | F-007 `typeof checker.print` | `'function'` |
| and give us results (should parse local with unknown) | F-004 init, R, no `unknown` despite group title | `Object.keys(output).length > 70` equals `true`; `output['abbrev@1.0.9'].licenses` equals `'ISC'` |
| and convert to CSV (same group) | F-007 asCSV from that map | `'"module name","license","repository"'` at LF index 0; `'"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"'` at 1 |
| and convert to MarkDown (same) | F-007 asMarkDown | `'[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC'` at 0 |
| and give us results (should parse local with unknown and custom format) | F-002/F-004 init R with customFormat D | `assert.ok(Object.keys(output).length > 70)`; abbrev description `"Like ruby's abbrev module, but in js"` |
| and convert to CSV (custom) | F-007 asCSV map and D | `'"module name","name","description","pewpew"'`; `'"abbrev@1.0.9","abbrev","Like ruby\'s abbrev module, but in js","<<Should Never be set>>"'` at 0,1 |
| and convert to CSV with component prefix | F-007 above + `'main-module'` | `'"component","module name","name","description","pewpew"'`; `'"main-module","abbrev@1.0.9","abbrev","Like ruby\'s abbrev module, but in js","<<Should Never be set>>"'` at 0,1 |
| and convert to MarkDown (custom) | F-007 asMarkDown map and D | `' - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**'` at 0 |
| should give us results (should parse local without unknown) | F-004/F-005 init R `unknown:true` despite group label | `assert.ok(output)` and `assert.ok(Object.keys(output).length > 20)` |
| should exclude MIT and ISC licensed modules from results | F-005 init R `exclude:"MIT, ISC"` | `assert.ok(excluded)` where no truthy license equals `"MIT"` or `"ISC"` |
| should exclude a license with a comma from the list | F-005 init `tests/fixtures/excludeWithComma` `exclude:"Apache License\\, Version 2.0"` | `assert.ok(excluded)` where no truthy license equals `"Apache License, Version 2.0"` |
| should exclude BSD-3-Clause | F-005 init `tests/fixtures/excludeBSD`, `exclude:"BSD"` | `assert.ok(excluded)` where no truthy license equals `"BSD-3-Clause"` |
| should exclude Public Domain (should parse local with Public Domain excludes) | F-005 init `tests/fixtures/excludePublicDomain`, `exclude:"Public Domain"` | `assert.ok(excluded)` where no truthy license equals `"Public Domain"` |
| should exclude Public Domain (should not exclude Custom if not specified in excludes) | F-005 init `tests/fixtures/custom-license-file`, `exclude:"MIT"` | `assert.ok(!excluded)` where `excluded` becomes false on exact `"Custom: MY-LICENSE.md"` |
| should exit on non MIT and ISC licensed modules from results | F-006 init R `onlyAllow:"MIT; ISC"` | stub process.exit sets result, `assert.equal(result.exitCode, 1)` |
| should exit on non ISC licensed modules from results | F-006 init R `onlyAllow:"ISC"` | `assert.equal(result.exitCode, 1)` |
| should not exist if list is complete | F-006 init R `onlyAllow` exact list below | `assert.equal(result.exitCode, 0)` |
| should exit on Apache License, Version 2.0 licensed modules from results | F-006 init R `failOn:"Apache License, Version 2.0"` | `assert.equal(result.exitCode, 1)` |
| should exit on MIT and ISC licensed modules from results | F-006 init R `failOn:"MIT; ISC"` | `assert.equal(result.exitCode, 1)` |
| should exit on ISC licensed modules from results | F-006 init R `failOn:"ISC"` | `assert.equal(result.exitCode, 1)` |
| should reconise private modules | F-005 init `tests/fixtures/privateModule` without flag | `assert.ok(privateModule)` where some truthy license `.indexOf("UNLICENSED") >=0` |
| should recognise a custom license at a url (should treat license file over custom urls) | F-003/F-004 init start historically installed `locale` under source `node_modules` (manifest/content not indexed) | first output row `item.licenses` equals `'MIT*'` |
| should recognise a custom license at a url (should treat URLs as custom licenses) | F-003/F-004 init `tests/fixtures/custom-license-url` | `assert.ok(foundCustomLicense)` if any exact `"Custom: http://example.com/dummy-license"` |
| should recognise a custom license in a file | F-003/F-004 init `tests/fixtures/custom-license-file` | `assert.ok(foundCustomLicense)` if any exact `"Custom: MY-LICENSE.md"` |
| should init without errors | F-004 init R `development:true` | `assert.equal(err, null)` |
| should init with errors (npm packages not found) | F-004/F-005 init `start:'C:\\'` | `assert.ok(util.isError(err))`; on POSIX this string is just typically nonexistent |
| should handle undefined | F-001 args.defaults `undefined` | result.color equals `chalk.supportsColor`; result.start equals `path.resolve(path.join(__dirname,'../'))` |
| should handle color undefined | F-001 defaults `{color:undefined,start:path.resolve(R)}` | same two assertions |
| should handle direct undefined | F-001 defaults `{direct:undefined,start:path.resolve(R)}` | result.direct equals `Infinity`, start equals resolved R |
| should handle direct true | F-001 defaults `{direct:true,start:path.resolve(R)}` | result.direct equals `0`, start equals resolved R |
| should disable color on json; should disable color on markdown; should disable color on csv; should disable color on summary | F-001 four tests each defaults `{color:undefined,start:path.resolve(R),[type]:true}` | result.start equals resolved R only; none assert color |
| should create a custom format using customFormat successfully | F-002/F-004 init R D | each `d[item].name`, `.description`, `.pewpew` `assert.notEqual(..., undefined)` and `.pewpew` equals `'<<Should Never be set>>'` |
| should create a custom format using customPath | F-002/F-004 argv `--customPath ./customFormatExample.json`, parsed args start set R, read same file separately for expectations | customFormatContent not equal undefined nor null; each output row and each schema key `assert.notEqual(filtered[licenseItem][definedItem], 'undefined')` (literal string, not undefined) |
| as absolute path (should output the module location) | F-004 init R | each `.path.substr(0,expectedPath.length)` equals `path.join(__dirname,'../')` |
| as absolute paths (should output the location of the license files) | F-003/F-004 init R | for defined `.licenseFile`, prefix equals `path.join(__dirname,'../')` as above |
| as relative paths when using relativeLicensePath | F-003/F-004 init R `relativeLicensePath:true` | every `.licenseFile.substr(0,1)` not equal `"/"` |
| should output copyright statements when configured in custom format | F-003/F-004 init R `{copyright:'',email:false,licenseFile:false,licenseText:false,publisher:false}` | `assert(output.hasOwnProperty('abbrev@1.0.9'), 'Check if the expected package still exists.')`; copyright equals `'Copyright (c) Isaac Z. Schlueter and Contributors'` |
| so we check if there is no license with a star or UNKNOWN found (successful only unknown) | F-005 init R `onlyunknown:true` | `assert.ok(onlyStarsFound)` where each license truthy and `.indexOf('UNKNOWN') !== -1` or `.indexOf('*') !== -1` |
| same name (with errors (argument missing)) | F-005 init R `production:true`, no onlyunknown | `assert.equal(onlyStarsFound, false)` with same predicate |
| print a tree | F-007 stub console.log, print `[{}]` | `assert.ok(data)`, `assert.ok(data.indexOf('└─') > -1)` |
| a tree | F-007 asTree `[{}]` | `assert.ok(data)`, `assert.ok(data.indexOf('└─') > -1)` |
| as csv | F-007 asCSV `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` | `assert.ok(data)`, contains `'"foo","MIT","/path/to/foo"'` |
| as csv with partial data | F-007 asCSV `{foo:{}}` | `assert.ok(data)`, contains `'"foo","",""'` |
| as markdown | F-007 asMarkDown `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` | `assert.ok(data)`, contains `'[foo](/path/to/foo) - MIT'` |
| as summary | F-007 asSummary `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` | `assert.ok(data)`, contains `'└─'` |
| as files | F-007 asFiles `{foo:{licenses:'MIT',repository:'/path/to/foo',licenseFile:<R LICENSE>},bar:{licenses:'MIT'}}`, out `path.join(require('os').tmpdir(),'lc')`; cleanup rimraf | `assert.equal('foo-LICENSE.txt', files[0])`; ignores warning, bytes and mode |
| should parse json successfully (File exists + was json) | F-002 parseJson `'./tests/config/custom_format_correct.json'` | result != undefined, != null, `.licenseModified` equals `'no'`, `assert.ok(json.licenseText)` |
| should parse json with errors (File exists + no json) | F-002 parseJson `'./tests/config/custom_format_broken.json'` | `assert.ok(json instanceof Error)` |
| should parse json with errors (File not found) | F-002 parseJson `'./NotExitingFile.json'` (test references nonexistent input) | `assert.ok(json instanceof Error)` |
| should parse json with errors (null passed) | F-002 parseJson `null` | `assert.ok(json instanceof Error)` |

Full `onlyAllow` complete-list test string:

```text
MIT;ISC;MIT;BSD-3-Clause;BSD;Apache-2.0;BSD-2-Clause;Apache*;BSD*;CC-BY-3.0;Unlicense;CC0-1.0;The MIT License;AFLv2.1,BSD;Public Domain;Custom: http://i.imgur.com/goJdO.png;WTFPL*;Apache License, Version 2.0;WTFPL;(MIT AND CC-BY-3.0);Custom: https://github.com/substack/node-browserify;BSD-3-Clause OR MIT;(WTFPL OR MIT)
```

### Source fixtures read through CodeGraphContext

Relevant contents given compactly except malformed config. Reference to unindexed historical content above is an input used by source tests, not asserted to exist in this graph.

| Exact indexed path | Relevant content |
|---|---|
| `tests/fixtures/privateModule/package.json` | `{"name":"private","version":"0.0.0","private":true}` |
| `tests/fixtures/privateModule/README.md` | `"Module README\n"` |
| `tests/fixtures/custom-license-file/package.json` | `{"name":"custom-license","version":"0.0.0","license":"See License in MY-LICENSE.md"}` |
| `tests/fixtures/custom-license-url/package.json` | `{"name":"custom-license","version":"0.0.0","license":"http://example.com/dummy-license"}` |
| `tests/fixtures/excludeWithComma/package.json` | `{"name":"invalid-with-comma","version":"0.0.0","licenses":[{"type":"Apache License, Version 2.0","url":"http://www.apache.org/licenses/LICENSE-2.0.html"}]}` |
| `tests/fixtures/excludePublicDomain/package.json` | `{"name":"public-domain-module","version":"0.0.0","licenses":[{"type":"Public Domain","url":"https://spdx.org/licenses/PublicDomain.html"}]}` |
| `tests/fixtures/excludeBSD/package.json` | `{"name":"bsd-3-module","version":"0.0.0","licenses":[{"type":"BSD-3-Clause","url":"https://spdx.org/licenses/BSD-3-Clause.html"}]}` |
| `tests/config/custom_format_correct.json` | `{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}` |
| `customFormatExample.json` | `{"name":"","version":"","description":"","licenses":"","copyright":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}` |

**Historical F-003 fixture bytes.** The File-path and content lookups found the `privateModule` fixture above, `tests/test.js` references to the historical materials, and `node_modules/abbrev/package.json` for **1.1.1** (not 1.0.9). No `locale` install files, filename/body of the `abbrev@1.0.9` license evidence, root `LICENSE` bytes, or actual `MY-LICENSE.md` bytes were recovered from the index. The test only needs the reference text for the last case, not a real file by that name. Separate the supported historical evidence from synthetic replacements:

| Historic source test / input | Established by the index | Assumption for an assertion-preserving replacement, not historical bytes |
|---|---|---|
| Private fixture (`tests/test.js:291–310`) | Indexed `tests/fixtures/privateModule/README.md` is exactly `"Module README\n"`: **14 bytes**, ASCII hex `4d 6f 64 75 6c 65 20 52 45 41 44 4d 45 0a`. Name `private`, version `0.0.0`, `private:true` appear in its manifest. README text matches no classifier branch; root private override supplies `UNLICENSED`. | No replacement README needed. Baseline reconstruction uses these bytes as-is. |
| `locale` precedence test (`tests/test.js:313–324`) | Start is the test's historical `locale` install; it asserts only the first row's `licenses === 'MIT*'`. The suite describes custom URL precedence, and the indexed manifest requests `locale` `^0.1.0`; neither the historical exact installed version, raw URL, chosen candidate name nor its bytes are asserted or indexed. | To exercise *the same precedence*, supply only `package.json` with `{"name":"locale","version":"0.1.0","license":"http://example.org/terms"}` and regular `LICENSE` with `"Permission is hereby granted, free of charge, to any\n"` (final LF). Classifier first emits `Custom: http://example.org/terms`; file replacement emits `MIT*`. Use of `0.1.0` here is a fixture choice, not a claim of the original version. |
| `abbrev@1.0.9` copyright (`tests/test.js:533–550`) | Exact **output**: `Copyright (c) Isaac Z. Schlueter and Contributors`; historical `init` custom flags suppress email/licenseFile/licenseText/publisher but not copyright. The modern indexed package has matching description/author name, not the historical test version or raw license. The output cannot recover newline convention, neighboring paragraphs, license basename, or trailing LF. | Use regular `LICENSE` with `"Copyright (c) Isaac Z. Schlueter and Contributors\n"` and synthetic historical-key manifest `{"name":"abbrev","version":"1.0.9","license":"ISC"}`. This retains the exact assertion and covers whitespace trimming; it does not guess the original full body. Multi-paragraph behavior is covered by the realistic `d` fixture. |
| Root LICENSE via `asFiles` (`tests/test.js:668–686`) | Test asserts the filename `foo-LICENSE.txt`, not content, trailing LF, permissions or exact stderr. Its `bar` record has no `licenseFile`, triggering F-007's warning by code. | Supply a known deterministic fixture file, e.g. `"fixture license bytes\n"`, to test filename and optionally raw byte parity. Do not assert this content was present in the historical checkout. |

`tests/config/custom_format_broken.json` (tabs used for indentation, no closing brace; last line has LF):

```text
{
	"name": "",
	'version': "",
	"description": "",
	"licenses": ""
	"licenseFile": "none",
	"licenseModified": "no"
```

### Untested behaviour

* **F-001:** actual help bytes, version exit 1, conflict precedence, parser abbreviations/negations/path edge cases, no positional semantics, ordered TTY/ANSI capability detection, split parsed/library color gates, and both nopt debug flags and their stderr trace. The defaults tests compare the missing-color result to `chalk.supportsColor`; format-named tests do not assert color.
* **F-002:** customPath Error reaching report, null/config primitive ordering, actual suppression vs tests' weak assertions, marker/error field content.
* **F-003:** multi-class precedence collisions, unreadable/symlink/license-directory, skipped index zero with later license classification, notice regular-file rules, mixed line endings, multi-copyright duplicate handling, Markdown/JSON vs CSV text sanitation, truthy non-string classifier errors.
* **F-004:** root/synthetic root, exact traversal/dedup/hoist/depth/extraneous/optional/peer/cycle semantics, repo rewrite chain, author URL override, custom path collision, raw metadata fallback/ordering.
* **F-005:** excludes matching mixed arrays and UNKNOWN bypass, malformed/no-match regex or empty SPDX excluder, suffix stripping when asterisk isn't at end, `--packages` and blacklist precedence, color sentinels, empty after onlyunknown vs after exclusions, recoverable error stream with render.
* **F-006:** exact failure text, ordering with selectors, arrays, substrings and colored values, all-whitespace tokens and empty match list.
* **F-007:** report format/destination precedence; Markdown helper vs file vs stdout LF, preserved embedded CRLF, and empty reports; per-record key order vs schema column order; UTF-8 output and content bytes for copied licenses; scoped coloring/naming; summary count/tie order; no-license-file warning, mkdirp error retention and partial-copy failure order.

## Appendix: SPDX snapshot

These are complete tables from the indexed dependencies named in [F-005 data completeness](#f-005-indexed-parser-data-completeness); ordered whitespace-separated identifier blocks can be split on ASCII whitespace, and the range block is JSON. The parser sees literal identifiers, not their presentations or license texts. Indexed `spdx-license-ids` marks its data CC0-1.0; the SPDX exceptions package identifies CC-BY-3.0, and the ranges README credits the Linux Foundation and contributors as SPDX licensors and the authors' MIT license for their package work. Keep attribution when moving these data sets into a target artifact.

### Active identifiers (708, source order)

```text
0BSD 3D-Slicer-1.0 AAL ADSL AFL-1.1 AFL-1.2 AFL-2.0 AFL-2.1 AFL-3.0
AGPL-1.0-only AGPL-1.0-or-later AGPL-3.0-only AGPL-3.0-or-later ALGLIB-Documentation AMD-newlib AMDPLPA AML AML-glslang
AMPAS ANTLR-PD ANTLR-PD-fallback APAFML APL-1.0 APSL-1.0 APSL-1.1 APSL-1.2 APSL-2.0
ASWF-Digital-Assets-1.0 ASWF-Digital-Assets-1.1 Abstyles AdaCore-doc Adobe-2006 Adobe-Display-PostScript Adobe-Glyph Adobe-Utopia Advanced-Cryptics-Dictionary
Afmparse Aladdin Apache-1.0 Apache-1.1 Apache-2.0 App-s2p Arphic-1999 Artistic-1.0 Artistic-1.0-Perl
Artistic-1.0-cl8 Artistic-2.0 Artistic-dist Aspell-RU BOLA-1.1 BSD-1-Clause BSD-2-Clause BSD-2-Clause-Darwin BSD-2-Clause-Patent
BSD-2-Clause-Views BSD-2-Clause-first-lines BSD-2-Clause-pkgconf-disclaimer BSD-2-Clause-pos-unchanged BSD-3-Clause BSD-3-Clause-Attribution BSD-3-Clause-Clear BSD-3-Clause-HP BSD-3-Clause-LBNL
BSD-3-Clause-Modification BSD-3-Clause-No-Military-License BSD-3-Clause-No-Nuclear-License BSD-3-Clause-No-Nuclear-License-2014 BSD-3-Clause-No-Nuclear-Warranty BSD-3-Clause-Open-MPI BSD-3-Clause-OpenWebUI BSD-3-Clause-Sun BSD-3-Clause-Tso
BSD-3-Clause-acpica BSD-3-Clause-flex BSD-4-Clause BSD-4-Clause-Shortened BSD-4-Clause-UC BSD-4.3RENO BSD-4.3TAHOE BSD-Advertising-Acknowledgement BSD-Attribution-HPND-disclaimer
BSD-Inferno-Nettverk BSD-Mark-Modifications BSD-Protection BSD-Source-Code BSD-Source-Code-no-disclaimer BSD-Source-alt-GPL BSD-Source-beginning-file BSD-Systemics BSD-Systemics-W3Works
BSD-ask-to-endorse BSL-1.0 BUSL-1.1 Baekmuk Bahyph Barr Beerware BitTorrent-1.0 BitTorrent-1.1
Bitstream-Charter Bitstream-Vera BlueOak-1.0.0 Boehm-GC Boehm-GC-without-fee Borceux Brian-Gladman-2-Clause Brian-Gladman-3-Clause Brian-Gladman-3-Clause-no-conversion
Buddy Bugroff C-UDA-1.0 CAL-1.0 CAL-1.0-Combined-Work-Exception CAPEC-tou CATOSL-1.1 CC-BY-1.0 CC-BY-2.0
CC-BY-2.5 CC-BY-2.5-AU CC-BY-3.0 CC-BY-3.0-AT CC-BY-3.0-AU CC-BY-3.0-DE CC-BY-3.0-IGO CC-BY-3.0-NL CC-BY-3.0-US
CC-BY-4.0 CC-BY-NC-1.0 CC-BY-NC-2.0 CC-BY-NC-2.5 CC-BY-NC-3.0 CC-BY-NC-3.0-DE CC-BY-NC-3.0-IGO CC-BY-NC-4.0 CC-BY-NC-ND-1.0
CC-BY-NC-ND-2.0 CC-BY-NC-ND-2.5 CC-BY-NC-ND-3.0 CC-BY-NC-ND-3.0-DE CC-BY-NC-ND-3.0-IGO CC-BY-NC-ND-4.0 CC-BY-NC-SA-1.0 CC-BY-NC-SA-2.0 CC-BY-NC-SA-2.0-DE
CC-BY-NC-SA-2.0-FR CC-BY-NC-SA-2.0-UK CC-BY-NC-SA-2.5 CC-BY-NC-SA-3.0 CC-BY-NC-SA-3.0-DE CC-BY-NC-SA-3.0-IGO CC-BY-NC-SA-4.0 CC-BY-ND-1.0 CC-BY-ND-2.0
CC-BY-ND-2.5 CC-BY-ND-3.0 CC-BY-ND-3.0-DE CC-BY-ND-4.0 CC-BY-SA-1.0 CC-BY-SA-2.0 CC-BY-SA-2.0-UK CC-BY-SA-2.1-JP CC-BY-SA-2.5
CC-BY-SA-3.0 CC-BY-SA-3.0-AT CC-BY-SA-3.0-DE CC-BY-SA-3.0-IGO CC-BY-SA-4.0 CC-PDDC CC-PDM-1.0 CC-SA-1.0 CC0-1.0
CDDL-1.0 CDDL-1.1 CDL-1.0 CDLA-Permissive-1.0 CDLA-Permissive-2.0 CDLA-Sharing-1.0 CECILL-1.0 CECILL-1.1 CECILL-2.0
CECILL-2.1 CECILL-B CECILL-C CERN-OHL-1.1 CERN-OHL-1.2 CERN-OHL-P-2.0 CERN-OHL-S-2.0 CERN-OHL-W-2.0 CFITSIO
CMU-Mach CMU-Mach-nodoc CNRI-Jython CNRI-Python CNRI-Python-GPL-Compatible COIL-1.0 CPAL-1.0 CPL-1.0 CPOL-1.02
CUA-OPL-1.0 Caldera Caldera-no-preamble Catharon ClArtistic Clips Community-Spec-1.0 Condor-1.1 Cornell-Lossless-JPEG
Cronyx Crossword CryptoSwift CrystalStacker Cube D-FSL-1.0 DEC-3-Clause DL-DE-BY-2.0 DL-DE-ZERO-2.0
DOC DRL-1.0 DRL-1.1 DSDP DocBook-DTD DocBook-Schema DocBook-Stylesheet DocBook-XML Dotseqn
ECL-1.0 ECL-2.0 EFL-1.0 EFL-2.0 EPICS EPL-1.0 EPL-2.0 ESA-PL-permissive-2.4 ESA-PL-strong-copyleft-2.4
ESA-PL-weak-copyleft-2.4 EUDatagrid EUPL-1.0 EUPL-1.1 EUPL-1.2 Elastic-2.0 Entessa ErlPL-1.1 Eurosym
FBM FDK-AAC FDK-MPEG-H FSFAP FSFAP-no-warranty-disclaimer FSFUL FSFULLR FSFULLRSD FSFULLRWD
FSL-1.1-ALv2 FSL-1.1-MIT FTL Fair Ferguson-Twofish Frameworx-1.0 FreeBSD-DOC FreeImage Furuseth
GCR-docs GD GFDL-1.1-invariants-only GFDL-1.1-invariants-or-later GFDL-1.1-no-invariants-only GFDL-1.1-no-invariants-or-later GFDL-1.1-only GFDL-1.1-or-later GFDL-1.2-invariants-only
GFDL-1.2-invariants-or-later GFDL-1.2-no-invariants-only GFDL-1.2-no-invariants-or-later GFDL-1.2-only GFDL-1.2-or-later GFDL-1.3-invariants-only GFDL-1.3-invariants-or-later GFDL-1.3-no-invariants-only GFDL-1.3-no-invariants-or-later
GFDL-1.3-only GFDL-1.3-or-later GL2PS GLWTPL GPL-1.0-only GPL-1.0-or-later GPL-2.0-only GPL-2.0-or-later GPL-3.0-only
GPL-3.0-or-later Game-Programming-Gems Giftware Glide Glulxe Graphics-Gems Gutmann HDF5 HIDAPI
HP-1986 HP-1989 HPND HPND-DEC HPND-Fenneberg-Livingston HPND-INRIA-IMAG HPND-Intel HPND-Kevlin-Henney HPND-MIT-disclaimer
HPND-Markus-Kuhn HPND-Netrek HPND-Pbmplus HPND-SMC HPND-UC HPND-UC-export-US HPND-doc HPND-doc-sell HPND-export-US
HPND-export-US-acknowledgement HPND-export-US-modify HPND-export2-US HPND-merchantability-variant HPND-sell-MIT-disclaimer-xserver HPND-sell-regexpr HPND-sell-variant HPND-sell-variant-MIT-disclaimer HPND-sell-variant-MIT-disclaimer-rev
HPND-sell-variant-critical-systems HTMLTIDY HaskellReport Hippocratic-2.1 Hippocratic-3.0-core IBM-pibs ICU IEC-Code-Components-EULA IJG
IJG-short IPA IPL-1.0 ISC ISC-Veillard ISO-permission ImageMagick Imlib2 Info-ZIP
Informatica Inner-Net-2.0 InnoSetup Intel Intel-ACPI Interbase-1.0 JPL-image JPNIC JSON
Jam JasPer-2.0 Kastrup Kazlib Knuth-CTAN LAL-1.2 LAL-1.3 LGPL-2.0-only LGPL-2.0-or-later
LGPL-2.1-only LGPL-2.1-or-later LGPL-3.0-only LGPL-3.0-or-later LGPLLR LOOP LPD-document LPL-1.0 LPL-1.02
LPPL-1.0 LPPL-1.1 LPPL-1.2 LPPL-1.3a LPPL-1.3c LZMA-SDK-9.11-to-9.20 LZMA-SDK-9.22 Latex2e Latex2e-translated-notice
Leptonica LiLiQ-P-1.1 LiLiQ-R-1.1 LiLiQ-Rplus-1.1 Libpng Linux-OpenIB Linux-man-pages-1-para Linux-man-pages-copyleft Linux-man-pages-copyleft-2-para
Linux-man-pages-copyleft-var Lucida-Bitmap-Fonts MIPS MIT MIT-0 MIT-CMU MIT-Click MIT-Festival MIT-Khronos-old
MIT-Modern-Variant MIT-STK MIT-Wu MIT-advertising MIT-enna MIT-feh MIT-open-group MIT-testregex MITNFA
MMIXware MMPL-1.0.1 MPEG-SSG MPL-1.0 MPL-1.1 MPL-2.0 MPL-2.0-no-copyleft-exception MS-LPL MS-PL
MS-RL MTLL MVT-1.1 Mackerras-3-Clause Mackerras-3-Clause-acknowledgment MakeIndex Martin-Birgmeier McPhee-slideshow Minpack
MirOS Motosoto MulanPSL-1.0 MulanPSL-2.0 Multics Mup NAIST-2003 NASA-1.3 NBPL-1.0
NCBI-PD NCGL-UK-2.0 NCL NCSA NGPL NICTA-1.0 NIST-PD NIST-PD-TNT NIST-PD-fallback
NIST-Software NLOD-1.0 NLOD-2.0 NLPL NOSL NPL-1.0 NPL-1.1 NPOSL-3.0 NRL
NTIA-PD NTP NTP-0 Naumen NetCDF Newsletr Nokia Noweb O-UDA-1.0
OAR OCCT-PL OCLC-2.0 ODC-By-1.0 ODbL-1.0 OFFIS OFL-1.0 OFL-1.0-RFN OFL-1.0-no-RFN
OFL-1.1 OFL-1.1-RFN OFL-1.1-no-RFN OGC-1.0 OGDL-Taiwan-1.0 OGL-Canada-2.0 OGL-UK-1.0 OGL-UK-2.0 OGL-UK-3.0
OGTSL OLDAP-1.1 OLDAP-1.2 OLDAP-1.3 OLDAP-1.4 OLDAP-2.0 OLDAP-2.0.1 OLDAP-2.1 OLDAP-2.2
OLDAP-2.2.1 OLDAP-2.2.2 OLDAP-2.3 OLDAP-2.4 OLDAP-2.5 OLDAP-2.6 OLDAP-2.7 OLDAP-2.8 OLFL-1.3
OML OPL-1.0 OPL-UK-3.0 OPUBL-1.0 OSC-1.0 OSET-PL-2.1 OSL-1.0 OSL-1.1 OSL-2.0
OSL-2.1 OSL-3.0 OSSP OpenMDW-1.0 OpenPBS-2.3 OpenSSL OpenSSL-standalone OpenVision PADL
PDDL-1.0 PHP-3.0 PHP-3.01 PPL PSF-2.0 ParaType-Free-Font-1.3 Parity-6.0.0 Parity-7.0.0 Pixar
Plexus PolyForm-Noncommercial-1.0.0 PolyForm-Small-Business-1.0.0 PostgreSQL Python-2.0 Python-2.0.1 QPL-1.0 QPL-1.0-INRIA-2004 Qhull
RHeCos-1.1 RPL-1.1 RPL-1.5 RPSL-1.0 RSA-MD RSCPL Rdisc Ruby Ruby-pty
SAX-PD SAX-PD-2.0 SCEA SGI-B-1.0 SGI-B-1.1 SGI-B-2.0 SGI-OpenGL SGMLUG-PM SGP4
SHL-0.5 SHL-0.51 SISSL SISSL-1.2 SL SMAIL-GPL SMLNJ SMPPL SNIA
SOFA SPL-1.0 SSH-OpenSSH SSH-short SSLeay-standalone SSPL-1.0 SUL-1.0 SWL Saxpath
SchemeReport Sendmail Sendmail-8.23 Sendmail-Open-Source-1.1 SimPL-2.0 Sleepycat Soundex Spencer-86 Spencer-94
Spencer-99 SugarCRM-1.1.3 Sun-PPP Sun-PPP-2000 SunPro Symlinks TAPR-OHL-1.0 TCL TCP-wrappers
TGPPL-1.0 TMate TORQUE-1.1 TOSL TPDL TPL-1.0 TTWL TTYP0 TU-Berlin-1.0
TU-Berlin-2.0 TekHVC TermReadKey ThirdEye TrustedQSL UCAR UCL-1.0 UMich-Merit UPL-1.0
URT-RLE Ubuntu-font-1.0 UnRAR Unicode-3.0 Unicode-DFS-2015 Unicode-DFS-2016 Unicode-TOU UnixCrypt Unlicense
Unlicense-libtelnet Unlicense-libwhirlpool VOSTROM VSL-1.0 Vim Vixie-Cron W3C W3C-19980720 W3C-20150513
WTFNMFPL WTFPL Watcom-1.0 Widget-Workshop WordNet Wsuipa X11 X11-distribute-modifications-variant X11-no-permit-persons
X11-swapped XFree86-1.1 XSkat Xdebug-1.03 Xerox Xfig Xnet YPL-1.0 YPL-1.1
ZPL-1.1 ZPL-2.0 ZPL-2.1 Zed Zeeff Zend-2.0 Zimbra-1.3 Zimbra-1.4 Zlib
any-OSI any-OSI-perl-modules atc-game bcrypt-Solar-Designer blessing bzip2-1.0.6 check-cvs checkmk copyleft-next-0.3.0
copyleft-next-0.3.1 curl cve-tou diffmark dtoa dvipdfm eGenix etalab-2.0 fwlw
gSOAP-1.3b generic-xts gnuplot gtkbook hdparm hyphen-bulgarian iMatix jove libpng-1.6.35
libpng-2.0 libselinux-1.0 libtiff libutil-David-Nugent lsof magaz mailprio man2html metamail
mpi-permissive mpich2 mplus ngrep pkgconf pnmstitch psfrag psutils python-ldap
radvd snprintf softSurfer ssh-keyscan swrule threeparttable ulem w3m wwl
xinetd xkeyboard-config-Zinoviev xlock xpp xzoom zlib-acknowledgement
```

### Deprecated identifiers (26, source order)

```text
AGPL-1.0 AGPL-3.0 BSD-2-Clause-FreeBSD BSD-2-Clause-NetBSD GFDL-1.1 GFDL-1.2 GFDL-1.3
GPL-1.0 GPL-2.0 GPL-2.0-with-GCC-exception GPL-2.0-with-autoconf-exception GPL-2.0-with-bison-exception GPL-2.0-with-classpath-exception GPL-2.0-with-font-exception
GPL-3.0 GPL-3.0-with-GCC-exception GPL-3.0-with-autoconf-exception LGPL-2.0 LGPL-2.1 LGPL-3.0
Net-SNMP Nunit StandardML-NJ bzip2-1.0.5 eCos-2.0 wxWindows
```

### Loaded exceptions (66, source order)

```text
389-exception Asterisk-exception Autoconf-exception-2.0 Autoconf-exception-3.0 Autoconf-exception-generic Autoconf-exception-generic-3.0 Autoconf-exception-macro
Bison-exception-1.24 Bison-exception-2.2 Bootloader-exception Classpath-exception-2.0 CLISP-exception-2.0 cryptsetup-OpenSSL-exception DigiRule-FOSS-exception
eCos-exception-2.0 Fawkes-Runtime-exception FLTK-exception fmt-exception Font-exception-2.0 freertos-exception-2.0 GCC-exception-2.0
GCC-exception-2.0-note GCC-exception-3.1 Gmsh-exception GNAT-exception GNOME-examples-exception GNU-compiler-exception gnu-javamail-exception
GPL-3.0-interface-exception GPL-3.0-linking-exception GPL-3.0-linking-source-exception GPL-CC-1.0 GStreamer-exception-2005 GStreamer-exception-2008 i2p-gpl-java-exception
KiCad-libraries-exception LGPL-3.0-linking-exception libpri-OpenH323-exception Libtool-exception Linux-syscall-note LLGPL LLVM-exception
LZMA-exception mif-exception OCaml-LGPL-linking-exception OCCT-exception-1.0 OpenJDK-assembly-exception-1.0 openvpn-openssl-exception PS-or-PDF-font-exception-20170817
QPL-1.0-INRIA-2004-exception Qt-GPL-exception-1.0 Qt-LGPL-exception-1.1 Qwt-exception-1.0 SANE-exception SHL-2.0 SHL-2.1
stunnel-exception SWI-exception Swift-exception Texinfo-exception u-boot-exception-2.0 UBDL-exception Universal-FOSS-exception-1.0
vsftpd-openssl-exception WxWindows-exception-3.1 x11vnc-openssl-exception
```

### Deprecated exceptions (1, indexed but not loaded)

```text
Nokia-Qt-exception-1.1
```

### Range families (36, source order)

```json
[
  ["AFL-1.1","AFL-1.2","AFL-2.0","AFL-2.1","AFL-3.0"],
  ["AGPL-1.0",["AGPL-3.0","AGPL-3.0-only"]],
  ["Apache-1.0","Apache-1.1","Apache-2.0"],
  ["APSL-1.0","APSL-1.1","APSL-1.2","APSL-2.0"],
  ["Artistic-1.0","Artistic-2.0"],
  ["BitTorrent-1.0","BitTorrent-1.1"],
  ["CC-BY-1.0","CC-BY-2.0","CC-BY-2.5","CC-BY-3.0","CC-BY-4.0"],
  ["CC-BY-NC-1.0","CC-BY-NC-2.0","CC-BY-NC-2.5","CC-BY-NC-3.0","CC-BY-NC-4.0"],
  ["CC-BY-NC-ND-1.0","CC-BY-NC-ND-2.0","CC-BY-NC-ND-2.5","CC-BY-NC-ND-3.0","CC-BY-NC-ND-4.0"],
  ["CC-BY-NC-SA-1.0","CC-BY-NC-SA-2.0","CC-BY-NC-SA-2.5","CC-BY-NC-SA-3.0","CC-BY-NC-SA-4.0"],
  ["CC-BY-ND-1.0","CC-BY-ND-2.0","CC-BY-ND-2.5","CC-BY-ND-3.0","CC-BY-ND-4.0"],
  ["CC-BY-SA-1.0","CC-BY-SA-2.0","CC-BY-SA-2.5","CC-BY-SA-3.0","CC-BY-SA-4.0"],
  ["CDDL-1.0","CDDL-1.1"],
  ["CECILL-1.0","CECILL-1.1","CECILL-2.0"],
  ["ECL-1.0","ECL-2.0"],
  ["EFL-1.0","EFL-2.0"],
  ["EPL-1.0","EPL-2.0"],
  ["EUPL-1.0","EUPL-1.1"],
  [["GFDL-1.1","GFDL-1.1-only"],["GFDL-1.2","GFDL-1.2-only"],["GFDL-1.1-or-later","GFDL-1.2-or-later","GFDL-1.3","GFDL-1.3-only","GFDL-1.3-or-later"]],
  [["GPL-1.0","GPL-1.0-only"],["GPL-2.0","GPL-2.0-only"],["GPL-1.0-or-later","GPL-2.0-or-later","GPL-3.0","GPL-3.0-only","GPL-3.0-or-later"]],
  [["LGPL-2.0","LGPL-2.0-only"],["LGPL-2.1","LGPL-2.1-only"],["LGPL-2.0-or-later","LGPL-2.1-or-later","LGPL-3.0","LGPL-3.0-only","LGPL-3.0-or-later"]],
  ["LPL-1.0","LPL-1.02"],
  ["LPPL-1.0","LPPL-1.1","LPPL-1.2","LPPL-1.3a","LPPL-1.3c"],
  ["MPL-1.0","MPL-1.1","MPL-2.0"],
  ["MPL-1.0","MPL-1.1","MPL-2.0-no-copyleft-exception"],
  ["NPL-1.0","NPL-1.1"],
  ["OFL-1.0","OFL-1.1"],
  ["OLDAP-1.1","OLDAP-1.2","OLDAP-1.3","OLDAP-1.4","OLDAP-2.0","OLDAP-2.0.1","OLDAP-2.1","OLDAP-2.2","OLDAP-2.2.1","OLDAP-2.2.2","OLDAP-2.3","OLDAP-2.4","OLDAP-2.5","OLDAP-2.6","OLDAP-2.7","OLDAP-2.8"],
  ["OSL-1.0","OSL-1.1","OSL-2.0","OSL-2.1","OSL-3.0"],
  ["PHP-3.0","PHP-3.01"],
  ["RPL-1.1","RPL-1.5"],
  ["SGI-B-1.0","SGI-B-1.1","SGI-B-2.0"],
  ["YPL-1.0","YPL-1.1"],
  ["ZPL-1.1","ZPL-2.0","ZPL-2.1"],
  ["Zimbra-1.3","Zimbra-1.4"],
  ["bzip2-1.0.5","bzip2-1.0.6"]
]
```

## Appendix: Correction data

Exact transpositions from `spdx-correct` in declaration order, then sorted as described in dependency contract:

```js
[
  ['APGL','AGPL'], ['Gpl','GPL'], ['GLP','GPL'], ['APL','Apache'],
  ['ISD','ISC'], ['GLP','GPL'], ['IST','ISC'], ['Claude','Clause'],
  [' or later','+'], [' International',''], ['GNU','GPL'], ['GUN','GPL'],
  ['+',''], ['GNU GPL','GPL'], ['GNU LGPL','LGPL'], ['GNU/GPL','GPL'],
  ['GNU GLP','GPL'], ['GNU LESSER GENERAL PUBLIC LICENSE','LGPL'],
  ['GNU Lesser General Public License','LGPL'],
  ['GNU LESSER GENERAL PUBLIC LICENSE','LGPL-2.1'],
  ['GNU Lesser General Public License','LGPL-2.1'],
  ['LESSER GENERAL PUBLIC LICENSE','LGPL'], ['Lesser General Public License','LGPL'],
  ['LESSER GENERAL PUBLIC LICENSE','LGPL-2.1'], ['Lesser General Public License','LGPL-2.1'],
  ['GNU General Public License','GPL'], ['Gnu public license','GPL'],
  ['GNU Public License','GPL'], ['GNU GENERAL PUBLIC LICENSE','GPL'],
  ['MTI','MIT'], ['Mozilla Public License','MPL'], ['Universal Permissive License','UPL'],
  ['WTH','WTF'], ['WTFGPL','WTFPL'], ['-License','']
]
```

Exact substring declaration list before adding generated sole-version entries and sorting:

```js
[
  ['UNLI','Unlicense'], ['WTF','WTFPL'], ['2 CLAUSE','BSD-2-Clause'],
  ['2-CLAUSE','BSD-2-Clause'], ['3 CLAUSE','BSD-3-Clause'], ['3-CLAUSE','BSD-3-Clause'],
  ['AFFERO','AGPL-3.0-or-later'], ['AGPL','AGPL-3.0-or-later'], ['APACHE','Apache-2.0'],
  ['ARTISTIC','Artistic-2.0'], ['Affero','AGPL-3.0-or-later'], ['BEER','Beerware'],
  ['BOOST','BSL-1.0'], ['BSD','BSD-2-Clause'], ['CDDL','CDDL-1.1'], ['ECLIPSE','EPL-1.0'],
  ['FUCK','WTFPL'], ['GNU','GPL-3.0-or-later'], ['LGPL','LGPL-3.0-or-later'],
  ['GPLV1','GPL-1.0-only'], ['GPL-1','GPL-1.0-only'], ['GPLV2','GPL-2.0-only'],
  ['GPL-2','GPL-2.0-only'], ['GPL','GPL-3.0-or-later'], ['MIT +NO-FALSE-ATTRIBS','MITNFA'],
  ['MIT','MIT'], ['MPL','MPL-2.0'], ['X11','X11'], ['ZLIB','Zlib']
]
```

Generate added pairs by grouping current SPDX IDs matching `/^(.*)-\d+\.\d+$/` by capture 1, others under property key `"null"`; project each key with list length one and `item[0] !== null && item[0] !== 'APL'` to `[key, onlyID]`. Literal `null` test is strict against string keys as implemented. Apply `b[0].length - a[0].length`, then `a[0].toUpperCase().localeCompare(b[0].toUpperCase())`.

Exact standalone transformation bodies (order preserved; each result then trimmed and compared against input before validation):

```js
a => a.toUpperCase()
a => a.trim()
a => a.replace(/\./g, '')
a => a.replace(/\s+/g, '')
a => a.replace(/\s+/g, '-')
a => a.replace('v', '-')
a => a.replace(/,?\s*(\d)/, '-$1')
a => a.replace(/,?\s*(\d)/, '-$1.0')
a => a.replace(/,?\s*(V\.|v\.|V|v|Version|version)\s*(\d)/, '-$2')
a => a.replace(/,?\s*(V\.|v\.|V|v|Version|version)\s*(\d)/, '-$2.0')
a => a[0].toUpperCase() + a.slice(1)
a => a.replace('/', '-')
a => a.replace(/\s*V\s*(\d)/, '-$1').replace(/(\d)$/, '$1.0')
a => a.indexOf('3.0') !== -1 ? a + '-or-later' : a + '-only'
a => a + 'only'
a => a.replace(/(\d)$/, '-$1.0')
a => a.replace(/(-| )?(\d)$/, '-$2-Clause')
a => a.replace(/(-| )clause(-| )(\d)/, '-$3-Clause')
a => a.replace(/\b(Modified|New|Revised)(-| )?BSD((-| )License)?/i, 'BSD-3-Clause')
a => a.replace(/\bSimplified(-| )?BSD((-| )License)?/i, 'BSD-2-Clause')
a => a.replace(/\b(Free|Net)(-| )?BSD((-| )License)?/i, 'BSD-2-Clause-$1BSD')
a => a.replace(/\bClear(-| )?BSD((-| )License)?/i, 'BSD-3-Clause-Clear')
a => a.replace(/\b(Old|Original)(-| )?BSD((-| )License)?/i, 'BSD-4-Clause')
a => 'CC-' + a
a => 'CC-' + a + '-4.0'
a => a.replace('Attribution','BY').replace('NonCommercial','NC').replace('NoDerivatives','ND').replace(/ (\d)/,'-$1').replace(/ ?International/,'')
a => 'CC-' + a.replace('Attribution','BY').replace('NonCommercial','NC').replace('NoDerivatives','ND').replace(/ (\d)/,'-$1').replace(/ ?International/,'') + '-4.0'
```

## Appendix: README contract samples and options (verbatim)

These are historical examples; the indexed code, not the sample's property order, supplies the observed output contract.

```shell
npm install -g license-checker

mkdir foo
cd foo
npm install yui-lint
license-checker
```

```text
├─ cli@0.4.3
│  ├─ repository: http://github.com/chriso/cli
│  └─ licenses: MIT
├─ glob@3.1.14
│  ├─ repository: https://github.com/isaacs/node-glob
│  └─ licenses: UNKNOWN
├─ graceful-fs@1.1.14
│  ├─ repository: https://github.com/isaacs/node-graceful-fs
│  └─ licenses: UNKNOWN
├─ inherits@1.0.0
│  ├─ repository: https://github.com/isaacs/inherits
│  └─ licenses: UNKNOWN
├─ jshint@0.9.1
│  └─ licenses: MIT
├─ lru-cache@1.0.6
│  ├─ repository: https://github.com/isaacs/lru-cache
│  └─ licenses: MIT
├─ lru-cache@2.0.4
│  ├─ repository: https://github.com/isaacs/lru-cache
│  └─ licenses: MIT
├─ minimatch@0.0.5
│  ├─ repository: https://github.com/isaacs/minimatch
│  └─ licenses: MIT
├─ minimatch@0.2.9
│  ├─ repository: https://github.com/isaacs/minimatch
│  └─ licenses: MIT
├─ sigmund@1.0.0
│  ├─ repository: https://github.com/isaacs/sigmund
│  └─ licenses: UNKNOWN
└─ yui-lint@0.1.1
   ├─ licenses: BSD
      └─ repository: http://github.com/yui/yui-lint
```

```text
└─ debug@2.0.0
   ├─ repository: https://github.com/visionmedia/debug
   └─ licenses: MIT*
```

*As of v17.0.0 the `failOn` and `onlyAllow` arguments take semicolons as delimeters instead of commas. Some license names contain
commas and it messed with the parsing*

* `--production` only show production dependencies.
* `--development` only show development dependencies.
* `--start [path of the initial json to look for]`
* `--unknown` report guessed licenses as unknown licenses.
* `--onlyunknown` only list packages with unknown or guessed licenses.
* `--json` output in json format.
* `--csv` output in csv format.
* `--csvComponentPrefix` prefix column for component in csv format.
* `--out [filepath]` write the data to a specific file.
* `--customPath` to add a custom Format file in JSON
* `--exclude [list]` exclude modules which licenses are in the comma-separated list from the output
* `--relativeLicensePath` output the location of the license files as relative paths
* `--summary` output a summary of the license usage',
* `--failOn [list]` fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list
* `--onlyAllow [list]` fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list
* `--packages [list]` restrict output to the packages (package@version) in the semicolon-seperated list
* `--excludePackages [list]` restrict output to the packages (package@version) not in the semicolon-seperated list
* `--excludePrivatePackages` restrict output to not include any package marked as private
* `--direct look for direct dependencies only`

```text
license-checker --json > /path/to/licenses.json
license-checker --csv --out /path/to/licenses.csv
license-checker --unknown
license-checker --customPath customFormatExample.json
license-checker --exclude 'MIT, MIT OR X11, BSD, ISC'
license-checker --packages 'react@16.3.0;react-dom@16.3.0;lodash@4.3.1'
license-checker --excludePackages 'internal-1;internal-2'
license-checker --onlyunknown
```

The `--customPath` option can be used with CSV to specify the columns. Note that
the first column, `module_name`, will always be used.

When used with JSON format, it will add the specified items to the usual ones.

The available items are the following:
- name
- version
- description
- repository
- publisher
- email
- url
- licenses
- licenseFile
- licenseText
- licenseModified

You can also give default values for each item.
See an example in [customFormatExample.json](customFormatExample.json).

```js
var checker = require('license-checker');

checker.init({
    start: '/path/to/start/looking'
}, function(err, packages) {
    if (err) {
        //Handle error
    } else {
        //The sorted package data
        //as an Object
    }
});
```

```shell
$ export DEBUG=license-checker*; license-checker
scanning ./yui-lint
├─ cli@0.4.3
│  ├─ repository: http://github.com/chriso/cli
│  └─ licenses: MIT
# ...
```
