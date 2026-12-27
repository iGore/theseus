# license-checker CLI reconstruction

## Scope

Bounded to the single-command npm license scanner and the library functions called by it, plus helper exports used in the source tests. Source is **license-checker 25.0.1** (`package.json`), commit **`de6e9a42513aa38a58efc6b202ee5281ed61f486`** (workspace `AGENTS.md` pin; not an independently queried HEAD). All source paths below are relative to the indexed source root; `node_modules/` identifies dependency evidence, not application code. CodeGraphContext maps this source snapshot to `/workspace`; nothing was installed or run. `lib/stack.js` and contributor maintenance are inventoried but not CLI requirements. Public Node embedding is evidence for behavior, not a requirement for Node ABI compatibility in Go. No network lookup and no stdin are used to obtain npm package or license data.

## Entry Points

`license-checker [options]` → executable `bin/license-checker` (Node shebang, manifest `bin`); no commands, required positional arguments or positional configuration. Manifest `main` is `lib/index.js`. Executable sequence in **End-to-End Pipeline**. The first two argv slots are ignored by nopt, positionals are discarded by `clean`, and `--` (in fact any token consisting of two or more hyphens) ends flag processing. `-h` and `-v` are aliases (also accepted doubled or composed as shorthand); all application flag names are case-sensitive, with nopt's special case-insensitive `no-` prefix. `--help` wins over `--version`, and both run before policy validation, file reads and scanning.

## Inputs and Outputs

| Option type | Exact option names and defaults | Effect |
|---|---|---|
| Boolean | `production`, `development`, `unknown`, `onlyunknown`, `excludePrivatePackages` (absent/falsy) | Graph/filter and guess controls below. Both production and development may be set; their exclusions combine, not override one another. |
| Boolean | `direct` (true becomes `0`, false/absent becomes `Infinity`) | Resolver depth; library's exact cutoff matters. |
| Boolean | `json`, `csv`, `markdown`, `summary` (absent/falsy) | Precedence JSON > CSV > Markdown > summary > tree. All three of JSON/CSV/Markdown independently disable app color even if not selected; CSV also affects `licenseText` independently of selected renderer. |
| Boolean | `relativeLicensePath` (coerced to false if absent); `color` (defaults to `chalk.supportsColor`); `help`, `version` (absent/falsy) | Relative license and notice paths, ANSI handling, immediate diagnostics/exit. |
| String | `start` (falsy → `process.cwd()`); `csvComponentPrefix`, `exclude`, `failOn`, `onlyAllow`, `packages`, `excludePackages` (absent) | Scan directory (not manifest filename); optional CSV prefix; exclusion/policy/restriction lists. `failOn` and `onlyAllow` truthy together are rejected. |
| Path | `out`, `customPath`, `files` (absent) | Output filename, JSON projection filename, license copy destination. nopt resolves relative paths against the working directory and expands `~/` against home. `files` wins over `out`. |
| nopt descriptor `{ }` | `customFormat` (absent; exposed programmatically but CLI input discarded by validation) | Only actual CLI entry is `customPath`; passing `customFormat` through API accepts an object. |

`--markdown`, `--files`, `--color` and `customFormat` are not in executable help. Output is a report on stdout or to a UTF-8 file; `files` copies contents instead. Warnings, help, version and most errors go to stderr (debug scan and unmet-package messages go to stdout when enabled). File writes replace existing files; no atomic output/rollback. See diagnostic literals below.

## Input-Field Inventory

Source line anchors are to `lib/index.js` unless a different file is named. Any truthy custom format can request **arbitrary keys**, not only README's list, so every arbitrary manifest string is potentially read at 95–105. Non-string truthy values do not become custom properties (they also suppress the fallback); otherwise the format value is assigned, even if not a string, unless it is exactly `false`. Distinguish assignments from optional default fill, and distinguish resolver node data from raw JSON.

| Source field | Default flow and overrides | Coverage |
|---|---|---|
| `package.json.name`, `.version` | Resolver loose normalizer trims name, sets missing name/version to `""`, cleans valid versions, rejects invalid ones; no CLI flag controls these transformations. Joined as `name + '@' + version` at 31; duplicate key prunes subtree at 44/239; falsy name/version deleted after recursion at 255. Custom format can also expose both. | `tests/test.js` abbrev and dynamic custom fields; `tests/packages-test.js` exact ids. |
| `.private` | Truthy → `private: true` at 37. **Unconditional override:** truthy resulting record `.private` forces `licenses = UNLICENSED` (possibly ANSI) at 324–326, regardless of valid manifest license, inferred file license, or presence of `--excludePrivatePackages`. A custom field can also assign `.private` at 95–105; private exclusion later reads the record. | `tests/test.js` “should reconise private modules” exercises flag-less override; `tests/packages-test.js` separately exercises the flag. |
| `.repository`, `.repository.url`, `.repositories[0]` | Resolver always takes first legacy `.repositories` when truthy, wraps string repository as `{type:"git",url:<string>}` and normalizes hosted URLs. App requires object/string URL, transforms URL at 60–67. Custom key `"repository"` false suppresses native projection; custom default may populate if resolver field falsy. | Exact normalized abbrev URL in default CSV/Markdown. |
| `.author`, `.author.{name,email,mail,url,web}`, `.url`, `.url.web` | Resolver normalizes person strings and aliases before flattening. App writes `url.web` only from truthy object; it reads `author.name`, `.email`, and `.url` **only if `json.author && typeof json.author === 'object'`** (`lib/index.js:76`). Inside that guard each property must be truthy and permitted by `include`; name/email → publisher/email; author URL overwrites previous URL when eligible (no flag selects this precedence). Custom strings/defaults run afterward and may overwrite native values. Links are never fetched. | CSV/Markdown rely on repo, not author; exclusion of email/publisher configured but not asserted in copyright test. |
| `.license`, `.licenses`, `.licenses[].type/name` and object equivalents | 112–146: truthy `license` wins over truthy `licenses`; classify string/object; array extracts raw strings/type/name and normalizes singleton; no URL member lookup. Missing declaration invokes README; file fallback at 169–174 can **unconditionally override** missing/falsy, `UNKNOWN` or leading `Custom:` licenses. Private override at 324–326; false/falsy classification → `UNKNOWN` at 329–331; `--unknown` switches `.indexOf('*')` matches to `UNKNOWN` at 332–339. `--onlyunknown`, `--exclude`, policies read resulting record (no normalization of raw array values outside these specific rules). | `tests/test.js` “should treat license file over custom urls” uses `locale`; URL/file-ref root tests, exclusion tests, private override, onlyunknown. |
| `.description` | Resolver unconditional type cleanup and README-derived description when missing/falsy; projected only via custom format, 95–105. | abbrev expected description; custom tests. |
| `.readme`; on-disk `README`, `README.*` | read-package-json extras prefer readme field, then markdown-like extension then its fallback; normalize substitutes `ERROR: No README data found!` if still falsy. App unconditionally replaces absent readme or marker substring with exact-case physical `README.md` if present (114–119), then classifies on absent license declaration (140–142). It may also use README as last file candidate even with a declaration. Custom extraction sees resolver readme **before** the app's replacement. | Private fixture has `README.md`; no test isolates substitution. |
| `.path` / resolver `.path`; `.extraneous`, `.root`, `.dependencies` | Resolver keeps truthy manifest `path`, otherwise folder; resets extraneous true then marks root/required closure false; `root=true` at root; child raw `root` not cleared. Dependencies are resolved references/ranges, not raw strings. App uses them at 48–50, 90–92, 108–119, 150–175, 177–178, 224–257 and `init`'s basePath; `path` property needs string, `dependencyPath` is raw resolver path when `unknown`, relative base at root. Custom can expose graph-produced strings. | absolute package and relative/absolute license paths; development/production; no direct graph test. |
| `.dependencies.*`, `.devDependencies.*`, `.optionalDependencies.*`, `.peerDependencies.*`, `.bundleDependencies`/`.bundledDependencies` | Graph resolver and manifest normalizer, not independent report fields. Optional overrides required map entry; missing optional strings removed. Bundled array entries can seed `*`. Root/link dev added to needed map only with `opts.dev`; peer requirements enter needed map; actual installed nodes are scanned independently. `--production` and `--development` both set `opts.dev=false`. | broad graph smoke tests and production/development invocations; no targeted graph fixtures. |
| Other resolver metadata | `realName`, `_dependencies`, `realPath`, `link`, `parent`, `depth`, `_id`, `invalid`, `peerInvalid`, `readmeFilename`; see producer shape in dependency contracts. Manifest loader also reads `.scripts`, `.gypfile`, `.contributors`, `.maintainers`, `.bin`, `.man`, `.directories.{bin,man}`, `.gitHead`, `.homepage`, `.bugs`, `.modules`, `.keywords`, `.files`, legacy typos; normalization can affect arbitrary custom keys. It reads `AUTHORS`, `server.js`/`*.gyp` presence, bin/man paths, git refs, and `index.js` embedded package comment as fallback. No lockfile consumed. | No direct tests. |
| Scan directory entries and bytes | lstat regular file only for license/notice; symlinks are not regular here. License candidate directory can win name selection then be skipped, with no second candidate of that pattern; notice last regular entry wins. First license candidate index alone provides `licenseFile`, `licenseText`, `copyright`. Read as UTF-8 unless copying bytes. | `tests/license-files-test.js` precedence, extensions, case and only-first; copyright and paths in `tests/test.js`. |
| Custom JSON root → `<key>` | `--customPath` at 264–266 overrides any existing `customFormat` with `parseJson` result (including Error, null, primitive or array). False suppresses ordinary included fields, including file/text/copyright individually; it does not skip primary license, private, notice or dependencyPath writes. Output custom order is `Object.keys`. `name/version/description/repository/publisher/email/url/licenses/licenseFile/licenseText/licenseModified` documented, `copyright` in example, no built-in mtime generation. | Correct/broken/missing/null parse tests, format/path tests, copyright test. |
| Process / environment | CWD for `start`, `out`, `files`, `customPath`, and any relative license copy source; home for nopt tilde (`osenv.home`). No app-owned environment lookup; `DEBUG` and `DEBUG_*` via debug, `NODE_DEBUG` resolver debuglog, `DEBUG_NOPT`/`NOPT_DEBUG` parser, color via stdout TTY/`FORCE_COLOR`, `CI`, `TRAVIS`, `CIRCLECI`, `APPVEYOR`, `GITLAB_CI`, `CI_NAME`, `TEAMCITY_VERSION`, `COLORTERM`, `TERM`, `TERM_PROGRAM`, `TERM_PROGRAM_VERSION`. | args tests compare color to Chalk, no environment fixture. |

## Function Inventory

L0 calls no other known application function. Levels include runtime invocation of application callbacks by native collection operations and third-party APIs, not just lexical direct calls. A callback created but not invoked (e.g. `invert` returning a predicate) is not a call edge; unknown external callback targets are shown but not assigned a level. The recursive SCC `flatten` ↔ its dependency visitor is level 3 as a unit (strictly decreasing levels cannot hold inside a cycle); all outgoing application calls go to lower levels. Rows marked “callback” use file/line identifiers for distinct anonymous functions. The `CALLS` query reports named/direct edges; whole indexed bodies disambiguate imported aliases and bind callbacks (CGC can misresolve native `fs.readdirSync` to readdir-scoped-modules). `Stack` and contributor maintenance are outside the CLI, retained here for completeness.

| File:symbol (item) | Level | Application callees / role | Library, runtime calls |
|---|---:|---|---|
| `bin/license-checker` top-level (F-001/F-008/F-010) | 6 | `parse`, `init` (passes callback :65); early exits and policy preflight | `require`, array `join`, string `indexOf`, `console.error/warn`, `process.exit` |
| `bin/license-checker:65` callback, CLI `init` completion (F-009/F-010) | 3 | `shouldColorizeOutput`, :76, `asCSV`, `asMarkDown`, `asSummary`, `asTree`, `asFiles`; diagnostics, render and deliver | `console.error/log`, `Object.keys`, array `forEach`, `JSON.stringify`, `path.dirname`, `mkdirp.sync`, `fs.writeFileSync` |
| `bin/license-checker:76` callback, rekey one record (F-010) | 0 | None; replace key, then delete old | `String.split`, `chalk.blue/dim/green` |
| `bin/license-checker:107 shouldColorizeOutput` (F-010) | 0 | None; key-color predicate | none |
| `lib/args.js:41 raw` (F-002) | 0 | None; invoke argv parser | `nopt` |
| `lib/args.js:46 has` (F-002) | 1 | `raw`, :50; exact cooked flag/negated flag check | array `forEach` |
| `lib/args.js:50` callback, inspect one cooked token (F-002) | 0 | None; exact string equality and set result | none |
| `lib/args.js:59 clean` (F-002) | 1 | `raw`; strip argv metadata | none |
| `lib/args.js:65 setDefaults` (F-002) | 2 | `clean` if undefined; fill defaults | `chalk.supportsColor` property, `process.cwd` |
| `lib/args.js:88 parse` (F-002) | 3 | `clean`, `setDefaults` | none |
| `lib/license.js:22 exports` anonymous classifier (F-004) | 0 | None; classify SPDX/text | `spdx-expression-parse`, string `replace`, regex `test/exec` |
| `lib/license-files.js:14 exports` anonymous selector (F-004) | 2 | :16; return selected candidates in precedence order | array `forEach` |
| `lib/license-files.js:16` callback, scan one filename pattern (F-004) | 1 | :18; reset `found` for each pattern | array `forEach` |
| `lib/license-files.js:18` callback, try one filename (F-004) | 0 | None; choose first hit per pattern | `path.extname/basename`, string `toUpperCase`, regex `test`, array `push` |
| `lib/index.js:27 flatten` (F-006) | 3 (SCC) | `include`, license classifier and candidate selector; callbacks :96, :125, :155, :162, :226, :236 | `Object.keys`, `Array.isArray` and collection `forEach/map/filter`, `fs.existsSync/readFileSync/readdirSync`, `path.join`, string `replace/toLowerCase/indexOf/toString` |
| `lib/index.js:56 include` (F-006) | 0 | None; explicit `false` format guard | none |
| `lib/index.js:96 forEachCallback`, custom overlay (F-006) | 1 | `include` | none |
| `lib/index.js:125` callback, map license-array member (F-006) | 0 | None; select `type || name`, raw string or implicit undefined | none |
| `lib/index.js:155` callback, notice name check (F-006) | 0 | None; test exact normalized basename | `String.toUpperCase/replace`, `path.basename/extname` |
| `lib/index.js:162` callback, process candidate file (F-006) | 1 | `include`, license classifier, `selectCopyRightStatements`, `removeDuplicates` | `path.join/relative`, `fs.lstatSync/readFileSync`, `Stats.isFile`, license `indexOf`, string `trim/replace/split`, array `filter` |
| `lib/index.js:201 selectCopyRightStatements` callback (F-006) | 0 | None; include/exclude statement prefixes | `String.startsWith` |
| `lib/index.js:206 removeDuplicates` callback (F-006) | 0 | None; retain first and later values not equal to first | none |
| `lib/index.js:226` callback, process one notice path (F-006) | 0 | None; last regular notice wins | `path.join/relative`, `fs.lstatSync`, `Stats.isFile` |
| `lib/index.js:236` callback, visit one child dependency (F-006) | 3 (SCC) | `flatten` if ID not already present | none |
| `lib/index.js:261 init` (F-003/F-005/F-007/F-008) | 5 | `parseJson` if custom path, :289 and :298 | `debugLog` (debug), string `split`, array `forEach`, `read-installed` |
| `lib/index.js:289` callback, collect a policy token (F-008) | 0 | None; trim/drop empty | string `trim`, array `push` |
| `lib/index.js:298` callback, resolve graph to restricted records (F-005/F-007/F-008) | 4 | `flatten`; :313, :323, `transformBSD`, `spdxIsValid`, `invert` and its returned predicate, :368, :410, :421, :429, :437; calls completion callback (CLI binding `bin/license-checker:65`, API may supply arbitrary callback) | `String.match`, `Object.keys`, array `sort/map/filter/forEach/join`, string `split`, `Error`, `debugError` (debug) |
| `lib/index.js:313` callback, clean one exclusion match (F-007) | 0 | None; unescape comma, trim ends | string `replace` |
| `lib/index.js:318 colorizeString` (F-007) | 0 | None; optionally color sentinel | `chalk.bold.red` |
| `lib/index.js:323` callback, normalize one sorted key (F-007) | 1 | `colorizeString`; private/falsy/unknown rewrites and onlyunknown gate | license `indexOf` (string or array) |
| `lib/index.js:358 transformBSD` callback (F-007) | 0 | None; literal BSD expansion | none |
| `lib/index.js:361 invert` predicate factory (F-007) | 0 | None; returns :361 predicate without invoking it | none |
| `lib/index.js:361` returned predicate callback (F-007) | 1 | `spdxIsValid` (binding of `fn` here), then negate | none |
| `lib/index.js:362 spdxIsValid` callback (F-007) | 0 | None; strict equality against correction | `spdxCorrect` |
| `lib/index.js:368` callback, SPDX/raw exclusions for one record (F-007) | 1 | :376 | array `concat/forEach` |
| `lib/index.js:376` callback, test one license in a record (F-007) | 0 | None; keep UNKNOWN or track an exclusion hit | string `indexOf/substring`, array `indexOf`, `spdxCorrect`, `spdxSatisfies` |
| `lib/index.js:410` callback, apply package whitelist (F-007) | 0 | None; assign exact matching ID | array `includes` |
| `lib/index.js:421` callback, apply package blacklist (F-007) | 0 | None; assign exact nonmatching ID from filtered | array `includes` |
| `lib/index.js:429` callback, prune private record (F-007) | 0 | None; delete restricted entry when eligible | none |
| `lib/index.js:437` callback, enforce active policy for one record (F-008) | 1 | :446, only for nonempty allowlist | array `indexOf/forEach`, `console.error`, `process.exit` |
| `lib/index.js:446` callback, test one allowed token (F-008) | 0 | None; preserve true if an earlier token matched | license `indexOf` (string or array) |
| `lib/index.js:471 print` (F-009) | 1 | `asTree`; write report | `console.log` |
| `lib/index.js:475 asTree` (F-009) | 0 | None; tree wrapper | `treeify.asTree` |
| `lib/index.js:479 asSummary` (F-009) | 1 | :484, :492, :497, :501; count/sort/render | `Object.keys`, array `forEach/sort`, `treeify.asTree` |
| `lib/index.js:484` callback, count one record (F-009) | 0 | None; increment truthy license group | JS property-key coercion |
| `lib/index.js:492` callback, collect a license-count entry (F-009) | 0 | None; append `{license,count}` | array `push` |
| `lib/index.js:497` callback, compare two counts (F-009) | 0 | None; descending count comparator | none |
| `lib/index.js:501` callback, insert one sorted count (F-009) | 0 | None; assign to render object | none |
| `lib/index.js:508 asCSV` (F-009) | 2 | :517, :525, :531; build CSV text | `Object.keys`, array `forEach/push/join` |
| `lib/index.js:517 forEachCallback`, custom CSV header field (F-009) | 0 | None; append quoted field name | array `push` |
| `lib/index.js:525` callback, default CSV header field (F-009) | 0 | None; append literal header | array `push` |
| `lib/index.js:531` callback, one CSV record (F-009) | 1 | custom-field callback :542 when applicable | `Object.keys`, array `forEach/push/join`, JS coercion |
| `lib/index.js:542 forEachCallback`, one custom CSV cell (F-009) | 0 | None; append quoted raw property | array `push`, JS coercion |
| `lib/index.js:571 asMarkDown` (F-009) | 2 | :575 or :583; build Markdown text | `Object.keys`, array `forEach/join` |
| `lib/index.js:575 sortedCallback`, custom Markdown record (F-009) | 1 | :577; emit heading then properties | `Object.keys`, array `push/forEach`, JS coercion |
| `lib/index.js:577 customCallback`, custom Markdown field (F-009) | 0 | None; append field line | array `push`, JS coercion |
| `lib/index.js:583` callback, default Markdown record (F-009) | 0 | None; append link and license | array `push`, JS coercion |
| `lib/index.js:593 parseJson` (F-003) | 0 | None; return parsed value or Error | `fs.readFileSync`, `JSON.parse`, `Error` |
| `lib/index.js:610 asFiles` (F-010) | 1 | :612; create directory then visit records | `mkdirp.sync`, `Object.keys`, array `forEach` |
| `lib/index.js:612` callback, copy one license (F-010) | 0 | None; check/read/create/write or warn | `fs.existsSync/readFileSync/writeFileSync`, `path.join/dirname`, `mkdirp.sync`, `console.warn` |
| `lib/stack.js:6 Stack` (outside CLI) | 0 | None; initialize bookkeeping | none |
| `lib/stack.js:14 Stack.prototype.add` (outside CLI) | 0 | None; increments total and returns :20 without invoking it | none |
| `lib/stack.js:20` callback returned by `add` (outside CLI) | 1 | `Stack.prototype.test`; also user-supplied `fn` via `apply` | `Function.apply` |
| `lib/stack.js:29 Stack.prototype.test` (outside CLI) | 0 | User-supplied completion callback only, when finished ≥ total | `Function.call` |
| `lib/stack.js:36 Stack.prototype.done` (outside CLI) | 1 | `Stack.prototype.test`; stores callback/data | none |
| `scripts/contrib.js` top-level (outside CLI) | 2 | :12 | `require`, `path.join`, `GitContributors.list` |
| `scripts/contrib.js:12` callback, contributor list (outside CLI) | 1 | :13 and :17 | array `forEach/sort`, `format-package-json` |
| `scripts/contrib.js:13` callback, one contributor (outside CLI) | 0 | None; build/append entry | array `join/push` |
| `scripts/contrib.js:17` callback, format completion (outside CLI) | 0 | None; print amount and path | `console.log` |

## Value-Transformation Tables

### License classification and candidate filenames (F-004)

First try `spdxExpressionParse(str || '')`; success returns original `str` unchanged. Swallow parser exceptions, then if `str` truthy execute `str = str.replace('\n','')` (only first LF, no trim; truthy non-string lacking `.replace` fails). Execute this exhaustive ordered rule list; regex text is source, not a normalization suggestion:

```text
 1  undefined or falsy                                                     → 'Undefined'
 2  /The ISC License/                                                       → 'ISC*'
 3  /ermission is hereby granted, free of charge, to any/                    → 'MIT*'
 4  /edistribution and use in source and binary forms, with or withou/       → 'BSD*'
 5  /edistribution and use of this software in source and binary forms, with or withou/ → 'BSD-Source-Code*'
 6  /DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE/                            → 'WTFPL*'
 7  /\bISC\b/                                                               → 'ISC*'
 8  /\bMIT\b/                                                               → 'MIT*'
 9  /\bBSD\b/                                                               → 'BSD*'
10  /\bWTFPL\b/                                                             → 'WTFPL*'
11  /\bApache License\b/                                                    → 'Apache*'
12  /The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission./i → 'CC0-1.0*'
13  /\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i                        → 'GPL-' + version + '*'
14  /(?:LESSER|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i             → 'LGPL-' + version + '*'
15  /[Pp]ublic [Dd]omain/                                                    → 'Public Domain'
16  /(https?:\/\/[-a-zA-Z0-9\/.]*)/.exec(str) || /SEE LICENSE IN (.*)/i.exec(str) → 'Custom: ' + match[1]
17  no match                                                                → null
```

Version is capture 1, append `.0` iff its length is exactly one, no trimming. For each of `/^LICENSE$/`, `/^LICENSE\-\w+$/`, `/^LICENCE$/`, `/^LICENCE\-\w+$/`, `/^COPYING$/`, `/^README$/` **in order**, take first entry for which `path.basename(filename,path.extname(filename)).toUpperCase()` matches. Otherwise append nothing for that bucket.

### Record construction (F-006)

1. Start `{licenses:'UNKNOWN'}`, assign `private:true` if truthy `json.private`. Compute key `json.name + '@' + json.version`. If `data[key]` truthy, return whole data; if `(production && json.extraneous) || (development && !json.extraneous && !json.root)` return without recursing. Otherwise assign `data[key]` before visiting any children.
2. `include(property) = customFormat === undefined || customFormat[property] !== false` (not a truthiness test; null throws). If allowed and repository object with string `.url`, do these first-occurrence string replacements in order: `'git+ssh://git@' → 'git://'`, `'git+https://github.com' → 'https://github.com'`, `'git://github.com' → 'https://github.com'`, `'git@github.com:' → 'https://github.com/'`, then `/\.git$/ → ''`. Allowed truthy object `json.url` → assign `.web` (even if undefined). **Only inside `if (json.author && typeof json.author === 'object')`**, write truthy `json.author.name`, `.email`, `.url` to `publisher`, `email`, `url` respectively when the corresponding `include` passes. A falsy or non-object author skips all three author reads and cannot unset a preexisting `url`; do not test member truthiness as a substitute for the outer guard. If unknown, assign dependencyPath unconditionally. Custom iteration as in Input-Field Inventory, followed by allowed truthy string `path`.
3. Use `json.license || json.licenses || undefined`. Before classifying, try the README fallback described above. Truthy nonempty array → map objects to `type || name`, strings unchanged, other elements `undefined`; null element attempts `.type` and throws. Nonarray object with truthy `type || name` → classify it. String → classify it. Other truthy declaration leaves record license as previously set. Absent declaration → `if (license(json.readme)) moduleInfo.licenses = license(json.readme)`. Unwrap length-one output arrays, even if their sole entry is undefined.
4. If `json.path` truthy and exists, list entries. Notice filter uppercases, strips the first occurrence of `path.extname(filename)` from `path.basename(filename)`, compares exactly `NOTICE`. Iterate candidate list; only regular lstat files qualify. Run classifier on contents iff `!licenses || licenses.indexOf('UNKNOWN') > -1 || licenses.indexOf('Custom:') === 0`. On arrays these are exact element tests, not substring tests. Keep scanning all candidates; a later file changes the guess only when eligibility still true. At candidate index **0** only, assign path (relative to basePath iff truthy); with truthy custom format and allowed field, assign `licenseText` as `content.trim()` if `_args && !_args.csv`, else `content.replace(/"/g, "'").replace(/\r?\n|\r/g, " ").trim()`.
5. Same first-file/custom gate for `copyright`: `content.replace(/\r\n/g,'\n').split('\n\n')`; keep `value.startsWith('opyright',1) && !value.startsWith('opyright notice',1) && !value.startsWith('opyright and related rights',1)`; keep index 0 and later strings not exactly equal to the first filtered string. If nonempty write first statement `.replace(/\n/g,'. ').trim()`; if >1 append `'*'`. Otherwise previously assigned custom default stays. The first character is unrestricted by code. Reuse earlier file content if truthy, otherwise re-read it.
6. For every regular notice assign `noticeFile` (same relative rule); last wins. Recurse `Object.keys(json.dependencies)` using child ID guard, then remove current record if `!json.name || !json.version`. Unmet ranges passed as strings ordinarily make a temporary `undefined@undefined` record that is removed; no synthetic missing package line.

### Selection and policy (F-007/F-008)

1. **Before calling the resolver, choose and tokenize policy input (`init:277–296`).** Start with two empty arrays, `toCheckforFailOn` and `toCheckforOnlyAllow`. Truthy `options.onlyAllow` sets `checker`/`pusher` to that value and the allow array. Then, independently, truthy `options.failOn` **overwrites both** with its value and the fail array. In direct programmatic `init`, there is no mutual-exclusion error; split *only* the chosen string on `';'`, `.trim()` each token, and push only tokens with `.length > 0`. If both are truthy, allow array remains empty even when fail input splits into **zero** tokens; **neither policy is active** in that case, not a fallback to allow. The executable's two-truthy-options rejection happens before `init`; it does not govern direct calls.
2. **Resolver callback `init:298–317`: flatten first, tokenize `exclude` next, before sorting/normalization.** `data = flatten(...)`, then initialize `colorize`, `sorted={}`, `filtered={}`, then `exclude = options.exclude && options.exclude.match(/([^\\\][^,]|\\,)+/g).map(...)`, then `inputError=null`. Inside the match map: `.replace(/\\,/g,',').replace(/^\s+|\s+$/g,'')` in that order, **without dropping empty mapped strings**. Keep the exact regex (first character class excludes backslash, `]`, `[`, `^`, comma; second alternative consumes an escaped comma together). A truthy exclusion with no regex matches yields null; `.map` throws before any sort, sentinel rewrite, `onlyunknown` gate, or empty-record error assignment. A flatten failure occurs even earlier. There is no SPDX correction/satisfaction at the tokenization step.
3. **Normalize sorted records, `init:323–355`.** Sort keys with JS `Object.keys(data).sort()` (UTF-16 lexical), then for each: truthy `private` → `UNLICENSED`; falsy `licenses` → `UNKNOWN`; then if `unknown && licenses && licenses !== 'UNKNOWN' && licenses.indexOf('*') > -1`, assign `UNKNOWN`. All three sentinel assignments use `colorizeString` (optional `chalk.bold.red`); a preexisting `UNKNOWN` not reassigned stays as it was. If `onlyunknown`, retain iff `.indexOf('*') > -1 || .indexOf('UNKNOWN') > -1`; otherwise retain all. `Undefined` is not `UNKNOWN`. Array lookups match whole entries, including literal `*` only. If sorted is empty, replace resolver error with `Error('No packages found in this path..')`; no second emptiness test.
4. **Only after normalization and the sorted-empty check, apply SPDX/raw exclusion, `init:357–401`.** If the tokenized `exclude` is truthy, run `exclude.map(transformBSD).filter(spdxIsValid)` for valid tokens, then `exclude.map(transformBSD).filter(invert(spdxIsValid))` independently for invalid tokens: `transformBSD` expands exact `BSD` to `(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)`, validity is `spdxCorrect(s) === s`. Construct `'( ' + valid.join(' OR ') + ' )'` even if valid is empty. This classification executes even if no sorted records remain. For each sorted record: falsy licenses → keep. Else iterate `[].concat(licenses)`. If a member contains `UNKNOWN`, place the record in filtered immediately (never remove it afterward). Else if `.indexOf('*') >= 0`, drop the **last character** (not necessarily a star); expand exact BSD. If exact match in invalid-SPDX list, mark matched; else if `spdxCorrect(license)` truthy and `spdxSatisfies(spdxCorrect(license),spdxExcluder)` truthy, mark matched. Visit all members even after match. Append record if never marked matched. If no truthy exclude, `filtered = sorted`.
5. A truthy whitelist `packages` selects exact keys with `.split(';')`, no trim. A truthy blacklist `excludePackages` builds a **new selection from filtered, not from whitelist result**. Then `excludePrivatePackages` deletes truthy private records in current selection (iterate filtered's keys with guard).
6. **Enforce active policy on restricted records, `init:437–461`.** Each branch runs only when its respective token array length is greater than zero. `failOn` matches by strict equality of the whole license value to a list item, so arrays never match. `onlyAllow` succeeds on **any** permitted substring in a string or any permitted exact array element (`record.licenses.indexOf(k) !== -1`), not all elements or SPDX satisfaction. First policy violation writes stderr and exits 1. Otherwise callback gets `(err || null, restricted)` (truthy errors mirrored to debug sink), no gating on filtered emptiness. For example, on an otherwise successful direct `init` of a single MIT record, `onlyAllow:"ISC", failOn:"; \t ;"` runs neither policy; `onlyAllow:"ISC", failOn:"GPL-3.0"` runs only `failOn`, which does not match; the same options through CLI are rejected before scanning. For order discrimination, `exclude:","` throws during tokenization even for a graph with no records; `exclude:" "` instead maps a real match to an empty token and reaches `spdxCorrect('')` only at the later SPDX stage, after the sorted-empty check.

## Diagnostics and Exit Codes

- Help: stderr `license-checker@25.0.1\n`, then the help array joined by LF as first argument and `"\n"` as second to `console.error`: one inter-argument space and console's terminal LF. Exit **0**. Version: stderr `25.0.1\n`, exit **1**.
- Both policy flags: stderr `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.` plus LF, exit **1**. Truthy chosen argument containing a comma logs (stderr, continues) `Warning: As of v17 the --<flag> argument takes semicolons as delimeters instead of commas (some license names can contain commas)` plus LF.
- Policy failures: `Found license defined by the --failOn flag: "<licenses>". Exiting.` or `Package "<item>" is licensed under "<licenses>" which is not permitted by the --onlyAllow flag. Exiting.` plus LF on stderr, exit **1**, no report. Array/string interpolation is JS coercion (array comma-join).
- Callback error: stderr `Found error` plus LF, then `console.error(err)`; an empty pre-exclusion set produces `Error: No packages found in this path..` (message prefix as printed), still renders and completes **0** unless another failure. There is no `return` from this branch. Callback exception, invalid argument to an unchecked native operation, mkdir/write errors, malformed exclusions etc. can be uncaught, stderr and status **1**; Node stack, version banner and source excerpts excluded by workspace rule, but class/message in scope.
- `asFiles`: per missing/falsy/nonexistent path stderr `no license file found for: <moduleName>` plus LF and continue; mkdir/read/write errors uncaught. Custom JSON read/parse errors are returned as error values, not printed or passed as scan errors by `init`; non-string parseJson input returns `Error('did not specify a path')`. Valid JSON `null` with an eligible record reaches `include` and attempts `.repository` on null (`TypeError: Cannot read properties of null (reading 'repository')` on modern Node; source Node version not pinned).
- `--exclude ','` reaches `.map` on null (`TypeError: Cannot read properties of null (reading 'map')` on modern Node); null declaration-array entry gets `TypeError: Cannot read properties of null (reading 'type')`; an undefined non-singleton license-array member under `--exclude` gets `TypeError: Cannot read properties of undefined (reading 'indexOf')`. A truthy non-string `readme:42` reaches `json.readme.toLowerCase()` and a truthy non-string declared `.license.type:42` reaches `str.replace` after failed SPDX parsing (modern messages `json.readme.toLowerCase is not a function` and `str.replace is not a function`, both TypeError). These are unchecked, so stderr/status 1; runtime spelling is not separately pinned.

### Verbatim help lines (between leading/trailing empty array entries)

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

### F-003: Native error boundary and controlled failure examples

**Indexed evidence:** `lib/index.js:parseJson` returns its own `new Error('did not specify a path')` only for `typeof jsonPath !== 'string'`; it does not read a file in that branch. For strings it calls **Node's built-ins** `fs.readFileSync(jsonPath, {encoding:'utf8'})` then `JSON.parse(jsonFileContents)` (no pre-trim, BOM removal, safe JSON dependency, or shape check). The `catch` returns the **same error object**; it does not rewrite, relabel, serialize or log it. `lib/index.js:init` assigns that value to `options.customFormat` for a truthy `customPath`, then asks the graph reader to scan. Malformed-file or read errors are not the `err` passed into the scanner callback. `bin/license-checker` therefore does not emit `Found error` just because custom-format loading failed.

| Controlled input | Source-determined result | Native detail and evidence boundary |
|---|---|---|
| direct `parseJson(null)` (also `undefined`, number, object) | Plain `Error` with exact `.message === "did not specify a path"`; no FS call/streams/exit. | Standard Error `message` is non-enumerable; stack is runtime-owned. No application-added `code`, `errno`, `syscall`, `path` or other fields. |
| direct `parseJson("./tests/config/custom_format_broken.json")` from source root, fixture bytes below | The first parse defect is a single quote where a double-quoted property key is required; quote byte/UTF-16 offset **16** zero-based, line **3**, column **2** one-based. Native `SyntaxError` returned unchanged; test only asserts `instanceof Error`; no FS-read error and no application diagnostic for this call. | Missing comma after `"licenses": ""` and missing final `}` are later defects; not three sequential errors. Exact V8 message (e.g. unexpected-token wording vs expected-property-name wording, location formatting) and additional own properties are not fixed by app/index. Do not prescribe offset/location being printed by every runtime. |
| direct `parseJson("./NotExitingFile.json")` from source root, file deliberately absent and parent accessible | No file bytes; native read error returned unchanged; test only asserts `instanceof Error`. | For the controlled POSIX missing-file case, expect `Error` with `code:"ENOENT"`, `syscall:"open"` and `path:"./NotExitingFile.json"` (use exact supplied string; direct call does not run nopt path resolution). Native `errno`, `message` and exact own-field order/enumerability come from Node/OS, not from the source; native properties are retained, not replaced with `{}`. For the corresponding CLI argument nopt would supply an absolute path instead. |
| `--start /scan --json --no-color --customPath /scan/format.json`, where format bytes are `null\n`, `/scan/package.json` describes a valid record (e.g. realistic fixture root), debug off, no Node preload/exception handler | `JSON.parse` succeeds and returns `null`. `flatten` reaches `include("repository")`, where `customFormat[property]` tries to read property `repository` of null; throws uncaught `TypeError` **before** checker callback can format or write. Expected stdout exactly empty (`""`); stderr contains native TypeError diagnostic, not `Found error` or a custom JSON loading message; ordinary Node uncaught-exception exit **1**. | Representative semantic stderr line on modern V8/Node is `TypeError: Cannot read properties of null (reading 'repository')\n`; older V8/Node can use singular-property wording. This is a supported runtime-family illustration, **not** pinned or executed source output. No invariant byte-exact native line is derivable; no stack, excerpt or banner required by workspace rule. |

`package.json` has no `engines` pin. The indexed `.travis.yml` selects Node major versions `"6"` and `"8"` (not an exact release, platform/error locale or live test-run record); `bin/license-checker` uses `#!/usr/bin/env node`. Thus `TypeError` and attempted property, `SyntaxError` and bad token/location, or POSIX `ENOENT`/failed open/supplied path are usable controlled semantics, but exact Node/V8/OS-generated messages and property layouts cannot be inferred as a single baseline. Artifact consumers should keep native details under a named runtime assumption or treat exact spelling/layout as uncertain, and must not silently turn any of these into application-authored console messages.

**Error-as-data consequences.** An Error result is truthy. In `flatten`, only enumerable own keys from `Object.keys(options.customFormat)` can act as custom keys; neither `message` nor `stack` is an application-injected default. A native FS Error can expose enumerable syscall fields (commonly `errno`, `code`, `syscall`, `path` in Node); if present, each passes through the usual projection rules, including a manifest/graph value or subsequent native field assignment overriding its default. In particular a truthy `json.path` can keep the record's path, rather than copying the failure path, because `flatten` projects `path` after custom defaults. A returned Error with no enumerable keys still activates the truthy-format license-text/copyright gates and renders with the default CSV/Markdown column rules; don't equate truthy Error with format absent. `null`, unlike Error, throws during the per-record property lookup above. The source does not assign error property values, order or names itself.

### F-010: Controlled native sink failures and exact diagnostic streams

**Indexed evidence and runtime boundary.** `/workspace/bin/license-checker` renders before choosing a sink. `out` calls `mkdirp.sync(path.dirname(args.out))`, then `fs.writeFileSync(args.out, formattedOutput, 'utf8')`. `/workspace/lib/index.js:asFiles` calls `mkdirp.sync(outDir)` before iteration. The positive branch is exactly `licenseFile && fs.existsSync(licenseFile)` — **not** a regular-file or readability test. Then `fs.readFileSync(licenseFile)` supplies **no encoding** (native byte-buffer read); only after a successful read does it derive `path.join(outDir, moduleName + "-LICENSE.txt")`, create the destination's parent and call `fs.writeFileSync(outPath, fileContents, "utf8")`. Relative read paths are passed to `fs` as stored, not resolved against `--start`. There is no catch around these calls and no recovery/rollback. Falsy/missing path and a thrown read are distinct: only the former path produces the app's missing-license warning and continues.

`/workspace/node_modules/mkdirp/index.js:sync` (indexed `0.5.6`) resolves the directory path, attempts `mkdirSync`, and on `ENOENT` creates ancestor/retries. For other mkdir errors it tries `statSync`; if stat throws or proves the target is not a directory, it throws the **original mkdir error**, not the stat error nor an application-generated `ENOTDIR` replacement. A successful stat of an existing directory lets mkdirp return. It does not stat/check the final report/copy filename. CLI import `require('fs')` is Node's built-in; `File` queries for `lib/fs.js`, `internal/errors.js`, `src/node_file.cc` and native errno definitions returned no implementation in the index; `list_indexed_repositories` confirmed `/workspace` indexed. Indexed runtime configuration (`package.json` has no `engines`; `.travis.yml` says Node majors `6` and `8`) does not pin native diagnostics. No source was run to obtain messages.

**Supported test profile, not a claim about all runtimes:** use modern Node 22-style errno formatting on Linux x86-64 with an ordinary local POSIX filesystem (directory can be opened read-only, reading it as bytes fails with `EISDIR`; opening it for writing fails with `EISDIR`; `mkdir` over an existing file fails with `EEXIST`). Assume native formatter uses English libuv error text, exact syscall label and quotes a path when supplied. For the unencoded `readFileSync` directory case, the modeled error originates in the `read` on an opened descriptor, not in `open`; no path is attached to that `read` diagnostic. Keep LF only; exclude runtime-added stack, source excerpts and banner, per workspace rule. Run as a normal user with the indicated paths accessible, all non-conflicting destination parents writable, no concurrent FS changes, no debug, no color, no preloaded uncaught-exception handlers, and an error-free scan callback. The strings below are exact **under this named diagnostic profile**; their native English wording, quoting and path inclusion are not source-authored or historical runtime pins.

Use the canonical `/scan` fixture and `--start /scan --relativeLicensePath --customPath /scan/format.json --json --no-color`. Define this shared **complete warning prefix** `W`, in exact order, ending LF after gamma:

```text
no license file found for: app@1.0.0
no license file found for: beta@1.0.0
no license file found for: deep@1.0.0
no license file found for: devtool@1.0.0
no license file found for: gamma@1.0.0
```

In every failure case below, stdout is exactly `""`, status **1** (uncaught runtime exception), and stderr is exactly the stated normalized bytes under the profile. There is no `Found error` line because the scan callback itself was successful. The report string was computed but discarded when the selected sink failed.

| Case and controlled setup | Failing operation and **complete stderr** (JSON string notation or `W` concatenation) | Side effects and stopping point |
|---|---|---|
| **Report parent mkdir failure.** Cwd `/scan`; `/export` exists as a regular file. Select `--out /export/report.json` with no `--files`. | `mkdirSync("/export", 0777)` → `EEXIST`, `syscall:"mkdir"`, `path:"/export"`; `statSync("/export")` succeeds but is not a directory → original error. `"Error: EEXIST: file already exists, mkdir '/export'\n"` | `/export` unchanged, no report write attempted. If selecting `--files /export` instead under the same conditions, identical failure before first record and zero copy warnings. |
| **Report write failure.** Cwd `/scan`; writable `/export` is a directory; `/export/report.json` already exists **as a directory**. Select `--out /export/report.json` with no `--files`. | Parent mkdirp accepts `/export`. Native `writeFileSync` fails to open target for writing (`EISDIR`, `syscall:"open"`, `path:"/export/report.json"`). `"Error: EISDIR: illegal operation on a directory, open '/export/report.json'\n"` | Target remains a directory; no report is written anywhere, no fallback to stdout. This is not a parent mkdir error. |
| **License copy read failure.** Cwd `/other`; `/scan` and its fixtures unchanged. Give `/other/node_modules/alpha/LICENSE` the exact bytes `"alpha from cwd\n"`, and make `/other/node_modules/kappa/README.md` a searchable **directory**; `/export` initially empty/writable. Select `--files /export` with no `--out`. | `existsSync("node_modules/kappa/README.md")` true in `/other`; unencoded `readFileSync("node_modules/kappa/README.md")` opens directory then fails byte read (`EISDIR`, `syscall:"read"`, no path in modeled diagnostic). `W + "Error: EISDIR: illegal operation on a directory, read\n"` | `/export/alpha@1.0.0-LICENSE.txt` remains exactly `"alpha from cwd\n"`; all five earlier warnings remain. No kappa missing-file warning, destination construction/write for kappa is not reached, local and later records are not visited. Source scanning was not broken because it reads under `/scan`, whereas the copy uses cwd. |
| **License copy write failure.** Cwd `/scan`; `/export` writable, initially contains only directory `/export/kappa@1.0.0-LICENSE.txt`; source kappa README still a normal readable file. Select `--files /export` with no `--out`. | Kappa source buffer read succeeds; parent `/export` accepted; `fs.writeFileSync` can't open target directory for writing (`EISDIR`, `syscall:"open"`, `path:"/export/kappa@1.0.0-LICENSE.txt"`). `W + "Error: EISDIR: illegal operation on a directory, open '/export/kappa@1.0.0-LICENSE.txt'\n"` | Alpha's copied bytes remain exactly `"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n"`, kappa target stays a directory, no kappa warning, local and later records are not visited. |

**Optional read-denial discriminator:** instead of the kappa directory in the cwd `/other` read case, make it an ordinary file with mode `000`; require unprivileged effective UID, no DAC override capability or ACL grants, and searchable parent dirs so `existsSync` is true. Now the read attempt fails at `open` with `EACCES`, expected normalized stderr `W + "Error: EACCES: permission denied, open 'node_modules/kappa/README.md'\n"` under the same formatting profile. Unlike the descriptor-based `EISDIR` line, the native `open` error has the relative string passed by the application, not `/scan/...`. Side effects and iteration cutoff are the same. If that path does not exist at all, it is not this failure case: the source warns for kappa and continues.

**Gate decision:** source grounds the exact native call, syscall family and supplied path, absence of catch/extra stream writes, and persistence or absence of all fixture outputs. For portable verification use these controlled failure semantics; byte-assert the diagnostic line only under the explicit native profile (without runtime stack/excerpt/banner). The unavailable built-in implementation is not a blocker for F-010 and is not license-checker text to duplicate unconditionally.

## Output Field Contract

Record map keys are sorted package IDs, except that mixed license exclusions can insert a record early within its visit (still sorted across visits), package filters preserve that order, and CLI key recoloring deletes/reinserts. Within a record, use JavaScript own-key order (integer-index keys first in ascending numeric order, then insertion order; overwrite retains position). The exact insertion schedule is:

1. `licenses` first (`UNKNOWN`), then `private` if truthy input. Final license writes never move the field. Array elements originate from declaration order.
2. `repository`, then `url` from `url.web` if applicable, then `publisher`, `email`, then `url` from author (reuses any reserved URL position). The three author-derived assignments require truthy object `json.author` plus their individual `include` and member-truthiness gates.
3. `dependencyPath` for `unknown`, then arbitrary custom keys in `Object.keys(customFormat)` order, then `path` from resolver. An undefined custom/native assignment reserves the key for tree but is omitted by JSON. Truthy non-string custom source reserves nothing.
4. First qualifying index-0 file assigns `licenseFile`, `licenseText`, `copyright` in that order where gates allow; previously populated custom keys keep their first insertion position. Finally assign `noticeFile` when any regular notice exists; if more than one, last value wins.

| Output | Exact representation |
|---|---|
| JSON | `JSON.stringify(records,null,2) + '\n'` (2-space increments, LF, string escapes as JS JSON including no replacement for `<>&`, undefined object fields omitted, undefined array slots → `null`). Stdout appends one further LF; `--out` no added LF. Empty: file `{}\n`, stdout `{}\n\n`. |
| Tree | treeify `asTree(records,true)`, own keys, nested arrays with numeric indexes. Each branch has `├─ ` or `└─ `, ancestry columns `│  ` or three spaces, scalar `: <value>`, no scalar suffix for objects/null. Each emitted line including last has LF; empty string for no keys; stdout adds LF. |
| Summary | Count by JS string coercion of each truthy `.licenses`; arrays join by comma, no splitting. Plain object counts; collect keys in JS order; `.sort((a,b) => b.count-a.count)` stable on current Node, ties follow initial key order; copy to plain object (integer-index keys can enumerate first regardless of insertion). Render with treeify as above. |
| CSV | Default header `"module name","license","repository"`; optional `"component",` prepended if prefix is truthy. In that case each data row starts `"<prefix>",`. Default row `"<id>","<licenses or empty>","<repository or empty>"`; custom nonempty format header uses `"module name"` then quoted custom field names in their order (even false); row uses JS concatenation around each `module[item]` including literal `undefined`, `null` and array commas. No CSV quote escaping beyond prior `licenseText` transform. Join lines with LF; no final LF on file, one on stdout; zero records still header. |
| Markdown | Default per record `[<id>](<repository>) - <licenses>`. Custom nonempty format per record ` - **[<id>](<repository>)**` then `    - <field>: <value>` for every custom key in order, even false. No escaping. Missing values stringify as `undefined`. Join LF, CLI adds LF (including empty); stdout adds a further LF. |
| Files | App computes report first even when `files` is selected; creates output directory and scoped subdirectories as needed. For each existing `licenseFile` read bytes and write to `path.join(files,moduleName + "-LICENSE.txt")` (no newline/contents modification). Relative source paths resolve against current working directory, not `start`. Scope slash creates a subdirectory. `--out` creates dirname and writes report; neither sink prints report to stdout. |

Color applies to application sentinel substitutions when `args.color` truthy; file output only suppresses **key** coloring, not license value coloring if Chalk active. Colorized keys use `key.split('@')`, `chalk.blue(parts[0]) + chalk.dim('@') + chalk.green(parts[1])`, then `json[new] = json[old]; delete json[old]`, sequentially over snapshot of keys. A scoped ID loses version and has empty first piece; collisions overwrite. If color condition is true but Chalk itself disabled (e.g. forced via parsed flag that Chalk did not recognize as force, or `FORCE_COLOR=0` wins), unscoped `new === old`, and the record is deleted. This applies also before summary/file copying. The `files` option alone does not inhibit coloring.

### Realistic fixture — derived from code, not executed

Working directory `/scan`; UTF-8 files below are named relative to `/scan`. All JSON entries are complete file bodies; use one LF after each text file's last displayed line. `node_modules` directories implied by file paths; all files regular except `theta/LICENSE` (directory); no unlisted files. Run logical input `--start /scan --json --relativeLicensePath --customPath /scan/format.json`. Numeric/wildcard dependency strings are npm requirements, not discovered via the network.

```text
package.json
{"name":"app","version":"1.0.0","description":"Root application","license":"MIT","dependencies":{"alpha":"1.0.0","beta":"1.0.0","gamma":"1.0.0","kappa":"1.0.0","letter":"1.0.0","local":"1.0.0","mono":"1.0.0","theta":"1.0.0","unmet":"1.0.0"},"devDependencies":{"devtool":"1.0.0"},"optionalDependencies":{"ghost":"1.0.0"}}
format.json
{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}
node_modules/alpha/package.json
{"name":"alpha","version":"1.0.0","repository":{"type":"git","url":"https://code.example/alpha.git"},"url":{"web":"https://web.example/alpha"},"author":"A. Dev <a@example.org> (https://author.example)","license":"MIT OR ISC","licenses":["BSD-3-Clause"],"audit":"checked","dependencies":{"alpha":"*","deep":"1.0.0","shared":"1.0.0"}}
node_modules/alpha/LICENSE
Copyright (c) Alpha

Copyright (c) Other

License "body"
node_modules/alpha/NOTICE.txt
Alpha notices
node_modules/alpha/node_modules/deep/package.json
{"name":"deep","version":"1.0.0","license":{"name":"BSD-3-Clause"}}
node_modules/beta/package.json
{"name":"beta","version":"1.0.0","url":{"web":"https://beta.example"},"licenses":[{"type":"BSD-3-Clause","url":"https://ignored.example"},{"name":"Public Domain"},"MIT"]}
node_modules/devtool/package.json
{"name":"devtool","version":"1.0.0","licenses":[{"type":"ISC"}],"audit":9}
node_modules/gamma/package.json
{"name":"gamma","version":"1.0.0","private":true,"license":"Apache-2.0"}
node_modules/kappa/package.json
{"name":"kappa","version":"1.0.0"}
node_modules/kappa/README.md
Apache License

Automatic detection.
node_modules/letter/package.json
{"name":"letter","version":"1.0.0","license":"See license in MY-LICENSE.md"}
node_modules/local/package.json
{"name":"local","version":"1.0.0","license":"https://license.example/terms"}
node_modules/local/LICENSE
Permission is hereby granted, free of charge, to any
node_modules/mono/package.json
{"name":"mono","version":"1.0.0","license":"unrecognized terms"}
node_modules/shared/package.json
{"name":"shared","version":"1.0.0","license":{"type":"ISC"}}
node_modules/spare/package.json
{"name":"spare","version":"1.0.0","license":"Public Domain"}
node_modules/theta/package.json
{"name":"theta","version":"1.0.0","license":"unknown declaration"}
node_modules/theta/COPYING
The ISC License
```

**Complete record set for the indicated invocation.** Read each row as an ordered object of the displayed pairs only. `P` means `"/scan"`, `N` means `"/scan/node_modules/"`; `P+"…"` and `N+"…"` denote string concatenation (not literal output). `L`, `D`, `A`, `M`, `Pth` mean `licenses`, `description`, `audit`, `licenseModified`, `path`; remaining field names are literal. Strings below use JSON quoting/escapes:

| ID (outer key order) | Exact ordered record |
|---|---|
| `alpha@1.0.0` | `L:"MIT OR ISC", repository:"https://code.example/alpha", url:"https://author.example", email:"a@example.org", D:"n/a", A:"checked", M:"no", Pth:N+"alpha", licenseFile:"node_modules/alpha/LICENSE", licenseText:"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"", copyright:"Copyright (c) Alpha*", noticeFile:"node_modules/alpha/NOTICE.txt"` |
| `app@1.0.0` | `L:"MIT", D:"Root application", A:"unset", M:"no", Pth:P` |
| `beta@1.0.0` | `L:["BSD-3-Clause","Public Domain","MIT"], url:"https://beta.example", D:"n/a", A:"unset", M:"no", Pth:N+"beta"` |
| `deep@1.0.0` | `L:"BSD-3-Clause", D:"n/a", A:"unset", M:"no", Pth:N+"alpha/node_modules/deep"` |
| `devtool@1.0.0` | `L:"ISC", D:"n/a", M:"no", Pth:N+"devtool"` |
| `gamma@1.0.0` | `L:"UNLICENSED", private:true, D:"n/a", A:"unset", M:"no", Pth:N+"gamma"` |
| `kappa@1.0.0` | `L:"Apache*", D:"Apache License", A:"unset", M:"no", Pth:N+"kappa", licenseFile:"node_modules/kappa/README.md", licenseText:"Apache License\n\nAutomatic detection."` |
| `letter@1.0.0` | `L:"Custom: MY-LICENSE.md", D:"n/a", A:"unset", M:"no", Pth:N+"letter"` |
| `local@1.0.0` | `L:"MIT*", D:"n/a", A:"unset", M:"no", Pth:N+"local", licenseFile:"node_modules/local/LICENSE", licenseText:"Permission is hereby granted, free of charge, to any"` |
| `mono@1.0.0` | `L:"UNKNOWN", D:"n/a", A:"unset", M:"no", Pth:N+"mono"` |
| `shared@1.0.0` | `L:"ISC", D:"n/a", A:"unset", M:"no", Pth:N+"shared"` |
| `spare@1.0.0` | `L:"Public Domain", D:"n/a", A:"unset", M:"no", Pth:N+"spare"` |
| `theta@1.0.0` | `L:"ISC*", D:"n/a", A:"unset", M:"no", Pth:N+"theta"` |

Trace and controlled variations (same input files):

- Resolver reads root package and all flattened installed child names (scoped expansion if present); matches alpha's installed deep, its self `alpha` and hoisted `shared` via inheritance, preserving as object references. Missing optional ghost is removed; unmet root remains a range. `_dependencies` retains original requirements including ghost; `opts.dev=true` unmarks devtool; spare stays extraneous. Flatten follows alpha's cycle only once; the root's shared reference does not emit a second shared and the unmet placeholder is removed. `--production` removes devtool/spare, `--development` retains exactly app/devtool/spare, both retain exactly app. `--direct` skips deep due to alpha's installed loop, but still includes root physically installed children, including shared, devtool and spare with default scope; depth cutoff and mode can combine.
- Parser validates original `MIT OR ISC`, root/shared/gamma/deep SPDX values; beta/devtool arrays bypass SPDX, devtool unwraps to ISC; `letter` is custom (file not dereferenced by its text); local's custom URL overridden from candidate text; kappa's README loaded by resolver drives both description and Apache guess, then first file is named but not needed to reclassify; mono becomes null and then `UNKNOWN`; spare matches Public Domain heuristic; theta's first candidate is a directory so no `licenseFile`/`licenseText`/`copyright`, but COPYING at index 1 classifies ISC. `gamma` is forcibly `UNLICENSED` even though its declared SPDX license is valid.
- `--onlyunknown` → exactly kappa, local, mono, theta (in that order). `--unknown --onlyunknown` still yields those four with `UNKNOWN` and inserts their absolute `dependencyPath` after regular identity metadata and before custom keys. `--exclude 'MIT, BSD'` matches alpha (OR branch MIT), app, beta (BSD and MIT), deep (BSD), local (`MIT*` shortened); survivors devtool, gamma, kappa, letter, mono, shared, spare, theta. `--exclude 'BSD, Public Domain'` removes beta, deep, spare. `--packages 'app@1.0.0;gamma@1.0.0' --excludePrivatePackages` → only app; add `--excludePackages 'alpha@1.0.0'` and whitelist is superseded; all except alpha and gamma remain. `--failOn MIT` fails on app, not alpha; `--onlyAllow MIT` lets alpha/app/beta through and fails deep (diagnostic `Package "deep@1.0.0" is licensed under "BSD-3-Clause" which is not permitted by the --onlyAllow flag. Exiting.`).
- CSV custom header `"module name","description","audit","licenseModified","publisher"` then alpha `"alpha@1.0.0","n/a","checked","no","undefined"`, app `"app@1.0.0","Root application","unset","no","undefined"` etc. Add `--csvComponentPrefix local-audit` → prepend `"component",` / `"local-audit",`. Alpha text in the internal CSV record is `Copyright (c) Alpha  Copyright (c) Other  License 'body'` (two spaces for two LFs), but CSV does not print that field for this format. Markdown first block uses alpha, repository, then exactly the four custom keys including `publisher: undefined`. For `--files /export` without other changes: writes alpha, kappa, local license bytes from the relative paths under `/scan`, warns for the other ten records in sort order. With `--out /export/report.json` instead, file gets the ordered map and one final LF; stdout without `--out` gets two final LFs.
- Uncolored summary of these same records is exactly this (including LF after final printed branch; stdout adds another):

```text
├─ ISC: 2
├─ MIT OR ISC: 1
├─ MIT: 1
├─ BSD-3-Clause,Public Domain,MIT: 1
├─ BSD-3-Clause: 1
├─ UNLICENSED: 1
├─ Apache*: 1
├─ Custom: MY-LICENSE.md: 1
├─ MIT*: 1
├─ UNKNOWN: 1
├─ Public Domain: 1
└─ ISC*: 1
```

### F-009 mixed flags: complete verified collision output

Evidence: indexed `bin/license-checker` callback, `lib/args.js:setDefaults`, and `lib/index.js:flatten` (first candidate's `licenseText`), `init` (passes the same parsed options through `_args`). Use the canonical `/scan` fixture, `--start /scan --relativeLicensePath --customPath /scan/format.json --no-color`, no debug, filters, policy flags, or license copies. **Static derivation; not executed.** `--json --csv --markdown --summary` selects JSON but there are **two** changed data values relative to JSON alone, not one:

| Record | JSON alone, decoded `licenseText` | With any truthy `csv`, decoded `licenseText` |
|---|---|---|
| `alpha@1.0.0` | `"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\""` | `"Copyright (c) Alpha  Copyright (c) Other  License 'body'"` |
| `kappa@1.0.0` | `"Apache License\n\nAutomatic detection."` | `"Apache License  Automatic detection."` |
| `local@1.0.0` | `"Permission is hereby granted, free of charge, to any"` | identical (only terminal LF, trimmed after either transform) |

`flatten` uses `content.trim()` if `_args && !_args.csv`, else `content.replace(/"/g,"'").replace(/\r?\n|\r/g," ").trim()`; it does not inspect the selected renderer or whether the format will print the field. The `kappa` README is an index-0 regular license candidate even though its inferred license was already found from readme metadata. `theta` has no such text because its index-0 candidate was a directory. No other record has license text. `copyright` reuses original `content`, not `moduleInfo.licenseText`, so alpha's `copyright` and `*` remain unchanged. No key order, inclusion, license, or other field changes on this fixed, color-disabled fixture. The entire JSON report for the collision (one LF after `}` as shown by file/report string semantics; stdout adds another):

```json
{
  "alpha@1.0.0": {
    "licenses": "MIT OR ISC",
    "repository": "https://code.example/alpha",
    "url": "https://author.example",
    "email": "a@example.org",
    "description": "n/a",
    "audit": "checked",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha",
    "licenseFile": "node_modules/alpha/LICENSE",
    "licenseText": "Copyright (c) Alpha  Copyright (c) Other  License 'body'",
    "copyright": "Copyright (c) Alpha*",
    "noticeFile": "node_modules/alpha/NOTICE.txt"
  },
  "app@1.0.0": {
    "licenses": "MIT",
    "description": "Root application",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan"
  },
  "beta@1.0.0": {
    "licenses": [
      "BSD-3-Clause",
      "Public Domain",
      "MIT"
    ],
    "url": "https://beta.example",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/beta"
  },
  "deep@1.0.0": {
    "licenses": "BSD-3-Clause",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha/node_modules/deep"
  },
  "devtool@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "licenseModified": "no",
    "path": "/scan/node_modules/devtool"
  },
  "gamma@1.0.0": {
    "licenses": "UNLICENSED",
    "private": true,
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/gamma"
  },
  "kappa@1.0.0": {
    "licenses": "Apache*",
    "description": "Apache License",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/kappa",
    "licenseFile": "node_modules/kappa/README.md",
    "licenseText": "Apache License  Automatic detection."
  },
  "letter@1.0.0": {
    "licenses": "Custom: MY-LICENSE.md",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/letter"
  },
  "local@1.0.0": {
    "licenses": "MIT*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/local",
    "licenseFile": "node_modules/local/LICENSE",
    "licenseText": "Permission is hereby granted, free of charge, to any"
  },
  "mono@1.0.0": {
    "licenses": "UNKNOWN",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/mono"
  },
  "shared@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/shared"
  },
  "spare@1.0.0": {
    "licenses": "Public Domain",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/spare"
  },
  "theta@1.0.0": {
    "licenses": "ISC*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/theta"
  }
}
```

Equivalent dispositions cover every Boolean combination, in precedence order:

| Truthy flags after nopt | Renderer and remaining output effects |
|---|---|
| `json`, `csv` (Markdown and summary immaterial) | Exact collision JSON above. |
| `json`, not `csv` (Markdown and summary immaterial) | Same JSON bytes except restore both text values from the JSON-alone column as JSON strings (escape quote/LFs); no Markdown/summary effect. |
| not `json`, `csv` (Markdown and summary immaterial) | CSV wins; two text values are transformed upstream but not among this fixture's custom columns. `csvComponentPrefix` only affects the selected CSV renderer: adds `"component",` to header and the quoted prefix plus comma to every row when truthy. |
| neither `json` nor `csv`, `markdown` (summary immaterial) | Markdown wins with unflattened text internally; no changes to custom columns or strings in the Markdown-only example. |
| none of JSON/CSV/Markdown, `summary` | Summary only, unflattened text internally, license groups/counts unchanged. |
| all four report flags falsy | Tree only, unflattened text; prefix flag ignored. |

Absent explicit `--no-color`, **any** of JSON/CSV/Markdown being true disables color in `setDefaults`; summary/tree alone do not. Mode combinations can then differ in sentinel styling/rekeying upstream (F-007/F-010), not in extra renderer transformations. `--out` and `--files` are sinks, not format flags; rendering still runs before delivery, and a renderer exception prevents copy or report writes.

## Source-Dependency Contracts

These are static derivations from indexed code. The exact upstream pin for the application is not the same as a locked dependency set: see version table. Data tables needed for replacements are called out by pathname where indexed; no generator/parity execution here.

### Resolution and manifest producers

**read-installed 4.0.3**, `node_modules/read-installed/read-installed.js`: accepts `(folder,opts,cb)` with `opts.dev` Boolean-coerced, numeric depth or Infinity, `Math.max(0,depth)` (NaN remains NaN), log default noop. `readInstalled_` starts npm dir list, package read and lstat→realpath; waits until all usable results. Read-error installed list becomes empty; root bad/missing package JSON is replaced with Boolean true → synthetic object `{dependencies:{},path:folder}` populated with the internal **object** sentinel `ANY = {}` for each installed name, not `"*"`. The child's original `reqver === ANY` uses its actual `version` as the required value. `_dependencies` copies the sentinel to an ordinary empty object. Stat/read error on a nonroot returns `cb(null, [])`; **`slide` flattens that empty array, so it never reaches the parent as a dependency object**. Root lstat error also takes `next(er)` → `cb(null,[])` but this root return does not pass through `slide`; public wrapper mutates the array with `dependencies:{}`, `peerDependencies:{}`, `root:true`, `extraneous:false` in that order. Flatten temporarily constructs then drops its missing-ID record and produces the app's no-packages error. Direct `cb(er)` is present but `next` swallows primary filesystem/manifest callback failures. Invalid programmatic input can throw before any callback.

Each package object initially copies all normalized manifest keys in enumeration order, recursively (arrays copied by map). Then sets, in order (existing slots retained): `invalid:true` on installed folder/name mismatch, `realName` (installed name or manifest name), `dependencies` (existing truthy value or `{}`), `_dependencies` snapshot via recursive `copy` before replacing ranges, potentially `invalid:true` on valid semver constraint mismatch, `extraneous:true`, `path` (truthy manifest override otherwise scanned folder), `realPath` (realpath), `link` (symlink realpath or own undefined), `parent` if child/nonlink, `depth` (root 0). Cache by realpath before recursing, so shared symlinks reuse one object. `node_modules/readdir-scoped-modules/readdir.js` treats every `@`-leading entry as a scope (no file type gate), removes those entries themselves, maps its inner names other than `'.'`, `'..'` or empty to `scope + '/' + name`, concatenates non-scoped names, sorts strings. Error on any scope listing errors the combined listing; read-installed treats it as empty, not partial. Read-installed skips final strings starting `.` only, so an inner `@scope/.hidden` is not skipped by this check. Native `fs.readdirSync` for evidence filenames is not this scoped function.

Installed packages overwrite dependency entries by `.realName` after enumeration. **Enumeration starts the asynchronous reads in sorted name order; `node_modules/slide/lib/async-map.js` appends results in callback completion order** with `(data[i - 1] || []).concat(arguments[i])`. New dependency keys may therefore be inserted nondeterministically; existing keys retain position. A later result writing the same key wins, but races must not be resolved by claiming sorted callback order. Empty child result arrays yield zero elements (no `"undefined"` key). Declare-but-unmet strings remain except optional strings deleted. `depth > opts.depth` is tested **inside** the installed-child mapper, after reading package and listing folders, clears dependencies and returns current object in place of each such child; on empty child list the mapper doesn't run. Root-level direct (0) includes physically present direct entries, not just manifest requirements. The mapper computes a candidate `rv` with dev fallback but calls `readInstalled_` with `obj.dependencies[pkg]`, **not** `rv`: physical validation doesn't check an otherwise dev-only range here.

`resolveInheritance` first calls `findUnmet` for every dependency value; then recurses object values or debug-logs remaining ranges; then calls `findUnmet` on the node itself. Nonobject values do not recurse. Each `findUnmet` handles a node/value once per read, resolving textual dependencies by looking in current node, then parent chain through last reached link. `findDep` first checks an object-valued matching dependency then matching `realName` at each node, so a node can find itself. Mismatch on a syntactically valid loose semver range retains selected object, sets `invalid:true` and when found in `findUnmet` calls log with `"unmet dependency"` and `<obj.path> requires <dep>@'<range>' but will load\n<found.path>,\nwhich is version <found.version>`. The early physical required-version check only marks, with no such log. `findUnmet` assigns `peerDependencies = peerDependencies || {}`; for a root-like node (no `parent`, including links), check its own `.dependencies[d]`; otherwise check parent dependencies outward, stopping at a link. Falsy/missing peer → attach range under `.dependencies[d]`, overwriting an unresolved local range when the ancestor search fails. Truthy mismatched peer (no `validRange` guard) → assign `peerInvalid:true` on dependency object; assignment to a string does not persist in this non-strict library. Do not convert a peer found only in an ancestor into an extra local edge. After inheritance, wrapper sets `root:true`, then recursively unmarks `extraneous` for required closure using its snapshot plus root/link dev requirements if `opts.dev` and finally peer requirements (last writer); `unmarkExtraneous` mutates `_dependencies` with these additions. It recurs only to an object found by `findDep` whose `extraneous` is still truthy. `resolveInheritance` uses module-level `riSeen`; `findUnmet` has per-read tracking. These fields including undefined, parent backreferences, and readme/etc. are producer data; do not copy graph metadata wholesale into output.

Fixture trace: root scans alpha, beta, devtool, gamma, kappa, letter, local, mono, shared, spare, theta plus missing textual `unmet`/`ghost`. Physical deep is found via alpha, while alpha and shared references are resolved by `findDep`. Root optional ghost is removed from mutable dependencies; `_dependencies` still names it. Deep's exact version meets `1.0.0`, self meets `*`, shared meets `1.0.0`; under production, devtool and spare stay extraneous; root `path` is `/scan`, all normal package paths absolute. Alpha's read edges include its parent-root link, self and shared; flat report does not include them as fields. Missing package minimal example: existing directory, no manifest or installed children → synthetic root (no id) → no report records and callback error. Risk: **high**; a directory-only walk cannot preserve need, depth, realpath, name mismatch and hoisting behavior.

**read-package-json / normalize-package-data**: `node_modules/read-package-json/read-json.js`, `node_modules/normalize-package-data/lib/{normalize.js,fixer.js,extract_description.js}`. Reader accepts package filename and callback, optional strict/log (not used here). The detailed ordered producer contract follows the worked resolver example; errors propagate as above, not as direct CLI diagnostics.

Fixture trace: root's explicit description remains; alpha repository stays object and ordinary nonhosted URL, gets `.git` stripped only by app; author string produces `{name:"A. Dev",email:"a@example.org",url:"https://author.example"}`, so native URL slot is reserved by `url.web` then overwritten. Kappa loads `README.md`, supplies `readmeFilename:"README.md"` and `"Apache License"` description before application sees it; other absent readmes become `"ERROR: No README data found!"`, not empty text (it classifies `null` if used as license). Optional ghost is merged into required map even before graph cleanup. Fixture names and versions clean unchanged. Risk: **high** for silent field transformations and error swallowing.

#### F-005 exact edge-case graph fixture

This supplementary fixture isolates graph edge cases without altering the canonical `/scan` output fixture. **Derived from code; not executed.** All paths are under `/graph`, whose own realpath is `/graph`; directory hierarchy implied by file paths; all files readable/regular unless noted, no other files, no `index.js` fallback for `broken`. Invoke resolver via `init` with `start:"/graph"`, no production/development, depth Infinity (log controlled separately). All shown JSON files end in LF. `node_modules/alias` is a directory symlink **to `/graph`**. The parent registers its realpath before enumerating children, so this is not a two-sibling realpath race.

```text
package.json
{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alias":"1.0.0","broken":"1.0.0","client":"1.0.0","wire":"1.0.0","wrong":"^1.0.0"}}
node_modules/broken/package.json
{
node_modules/client/package.json
{"name":"client","version":"1.0.0","license":"ISC","dependencies":{"wrong":"^3.0.0"},"peerDependencies":{"absent":"^1.0.0"}}
node_modules/wire/package.json
{"name":"renamed","version":"1.0.0","license":"MIT"}
node_modules/wrong/package.json
{"name":"wrong","version":"2.0.0","license":"MIT"}
```

`readInstalled` callback `err=null`, `obj=A`. Complete graph below: `@A`, `@C`, `@W`, `@V` are **references**, not strings or deep copies; `undefined` explicitly denotes an own key of that value; keys not shown are absent. Output key order observable through enumeration is as written (existing `dependencies` keys seeded by declaration; only one successful unseeded key `app`, so completion order doesn't affect this fixture). `README` is literal `"ERROR: No README data found!"`, not a physical file.

```text
A = {
  name:"app", version:"1.0.0", license:"MIT",
  dependencies:{alias:"1.0.0",broken:"1.0.0",client:@C,wire:@W,wrong:@V,app:@A},
  readme:README, _id:"app@1.0.0",
  realName:"app",
  _dependencies:{alias:"1.0.0",broken:"1.0.0",client:"1.0.0",wire:"1.0.0",wrong:"^1.0.0"},
  extraneous:false, path:"/graph", realPath:"/graph", link:undefined, depth:0,
  peerDependencies:{}, root:true
}
C = {
  name:"client", version:"1.0.0", license:"ISC", dependencies:{wrong:@V,absent:"^1.0.0"},
  peerDependencies:{absent:"^1.0.0"}, readme:README, _id:"client@1.0.0",
  realName:"client", _dependencies:{wrong:"^3.0.0",absent:"^1.0.0"}, extraneous:false,
  path:"/graph/node_modules/client", realPath:"/graph/node_modules/client", link:undefined, parent:@A, depth:1
}
W = {
  name:"renamed", version:"1.0.0", license:"MIT", readme:README, _id:"renamed@1.0.0",
  invalid:true, realName:"wire", dependencies:{}, _dependencies:{}, extraneous:false,
  path:"/graph/node_modules/wire", realPath:"/graph/node_modules/wire", link:undefined, parent:@A, depth:1,
  peerDependencies:{}
}
V = {
  name:"wrong", version:"2.0.0", license:"MIT", readme:README, _id:"wrong@2.0.0",
  realName:"wrong", dependencies:{}, _dependencies:{}, invalid:true, extraneous:false,
  path:"/graph/node_modules/wrong", realPath:"/graph/node_modules/wrong", link:undefined, parent:@A, depth:1,
  peerDependencies:{}
}
```

- `alias` reads the root's manifest but returns `realpathSeen["/graph"]` **before** initial name/validity/path assignments. The cached object retains `depth:0`, `link:undefined`, no parent; parent insertion is key `app`, not `alias`. The original declared `alias` range remains unresolved. Recursion encounters `@A` but the application already holds `app@1.0.0`.
- `broken/package.json` triggers the reader's error callback. For the nonroot case, resolver's `next(er)` calls `cb(null,[])`, consumed by `slide` as no entries. `broken` stays a dependency string; there is no node, no synthetic placeholder `dependencies.undefined`, and no resolver error passed to the application. An unlisted broken manifest would contribute no edge at all. The same outcome follows for a dangling child symlink (realpath error) or missing nonroot manifest without a valid embedded `index.js` package.
- `wire` satisfies `1.0.0` semver but is installed under a name different from `name:"renamed"`; `invalid` is inserted **before** `realName`, dependency key remains `wire`, report ID is `renamed@1.0.0`. `wrong` matches installed name but doesn't satisfy root `^1.0.0` (`>=1.0.0 <2.0.0` under indexed loose semver); sets `invalid` **after** `_dependencies`; keeps actual version and edge. This physical mismatch alone does not call `opts.log`.
- `client`'s required `wrong:"^3.0.0"` (`>=3.0.0 <4.0.0`) finds `@V` via its parent; this second mismatch logs, retains reference, sets `invalid:true` without moving its key. Peer `absent` is not present at parent, so is appended to local `dependencies` as a range; it never becomes a package object. Required closure adds that peer requirement to `_dependencies` but cannot unmark a nonexistent node. If the range is about a peer the parent does have, no local edge is added for that reason alone.
- Expected sorted record IDs (default): `["app@1.0.0","client@1.0.0","renamed@1.0.0","wrong@2.0.0"]`. With `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=0` and no other debug namespace, pre-report stdout is exactly:

```text
license-checker:log scanning /graph
license-checker:log unmet dependency /graph/node_modules/client requires wrong@'^3.0.0' but will load
/graph/node_modules/wrong,
which is version 2.0.0
```

One LF after the last line. No mismatch log for version check at initial physical read, name mismatch, missing peer, alias reuse or broken manifest. Plain `DEBUG` disabled → no such output.

**New symlink (no cache hit), separate minimal input:** `/linkscan/package.json` is `{"name":"linkscan","version":"1.0.0","license":"MIT","dependencies":{"linked":"1.0.0"}}`; `/linkscan/node_modules/linked -> /external/linked`; `/external/linked/package.json` is `{"name":"linked","version":"1.0.0","license":"ISC"}`; no other files/dirs. Output root in same shape/order as `A` above with names/paths changed, `dependencies:{linked:@L}`, `_dependencies:{linked:"1.0.0"}`. `L` in order: `{name:"linked",version:"1.0.0",license:"ISC",readme:README,_id:"linked@1.0.0",realName:"linked",dependencies:{},_dependencies:{},extraneous:false,path:"/linkscan/node_modules/linked",realPath:"/external/linked",link:"/external/linked",depth:1,peerDependencies:{}}`; **no** `parent`. With aliases that independently reach an uncached realpath concurrently, the first usable read wins representation; do not assume sorted launch order fixes that winner.

#### F-005 complete manifest normalization decision order

**Indexed sources:** `node_modules/read-package-json/read-json.js`; `node_modules/json-parse-even-better-errors/index.js`; `node_modules/normalize-package-data/lib/{normalize.js,fixer.js,extract_description.js,typos.json}`; `node_modules/npm-normalize-package-bin/index.js`; `node_modules/hosted-git-info/{index.js,git-host.js,git-host-info.js}`; `node_modules/semver/semver.js`. Arbitrary custom projection can request any *string* property surviving normalization; truthy objects/arrays/numbers suppress a custom default without being copied by that projection, so type changes and deletions still affect output. Source retains non-normalized manifest keys verbatim except explicit extra/fixer mutations.

**Read and fallback.** Read UTF-8. On ENOENT, stat containing path; when it exists but isn't directory, return an inherited copy of the input error with `code:"ENOTDIR"`; otherwise try sibling `index.js` (unless requested basename already `index.js`), and on missing/unparseable sibling return original manifest read error. Other read errors return unchanged. For normal contents, if truthy cache hit by raw text return `jsonClone(cache[text])`; cache is effectively inert for normal objects/arrays because `jsonClone` creates and populates an object/array in those branches but doesn't return it, and stores its result in `cache[text]`. (Primitive truthy values, if any survive extras, follow the scalar return.) Strip initial `\uFEFF`, then `safeJSON` also strips initial BOM on entry. `safeJSON` on objects/arrays adds symbol properties in order `Symbol.for('newline')`, `Symbol.for('indent')`, computed from formatting regexes in its `index.js`; these **do not survive** `read-installed.copy` (`for...in` for objects, `.map` for arrays). If parse throws, seek embedded package in same bytes by `.split(/^\/\*\*package(?:\s|$)/m)` and `.split(/\*\*\/$/m)`, then `.replace(/^\s*\*/mg,'')` and safe JSON parse of that interior. Missing/failed embedded block → `Error('Failed to parse json\n' + ex.message)` with own `code:'EJSONPARSE'`, then `.file=<filename>`. `safeJSON` wraps underlying V8 exceptions in `JSONParseError`: context defaults to 20, empty text appends `' while parsing empty string'`; legacy unexpected-token/position or unexpected-end messages add escaped excerpt/position, otherwise uses first 40 characters and position 0. Its nested `systemError` is not sent to the CLI by resolver. No native wording is pinned. There is **no** post-parse object guard: a valid JSON `null` manifest reaches the first extra and throws reading `data.bundledDependencies` outside `final`'s catch; unlike a syntax-error callback it does not produce a synthetic root/failure array.

**In-place extras before normalization.** Launch in this order; callbacks run to completion before `final`, or first callback error short-circuits. Independent asynchronous writes have no guaranteed relative key order. All checks below refer to original property truthiness unless a strict comparison is shown.

| Extra | Complete decision and mutations relevant to projected data |
|---|---|
| `bundleDependencies` | If legacy `bundledDependencies !== undefined`, fill `bundleDependencies` with it only when canonical is `undefined`, then delete legacy. Canonical exactly false → delete; exactly true → `Object.keys(data.dependencies || {})` **before dependency objectification**; defined nonarray otherwise → delete; array stays for later filtering. |
| `gypfile` | Existing truthy `scripts.install` or `.preinstall` bypasses. Otherwise glob `*.gyp` in package dir; errors callback; strictly `gypfile === false` bypasses after glob. Match(es) → `scripts.install='node-gyp rebuild'`, `gypfile=true`; no match unchanged. |
| `serverjs` | Existing truthy `scripts.start` bypasses. Glob `server.js`; errors callback; any match → `scripts.start='node server.js'`; else unchanged. |
| `scriptpath` | When scripts truthy, visit its own keys; remove nonstring entries, otherwise strip one leading `/^(\.[/\\])?node_modules[/\\].bin[\\/]/` match by replacing it with `''` (the dot before `bin` is the regex wildcard as written). |
| `authors` | Truthy existing contributors bypasses; read `AUTHORS` UTF-8, ignore read errors; split `/\r?\n/g`, replace `/^\s*#.*$/` with `''`, trim, remove empty entries; assign contributors array, normalized as people later. |
| `readme` | Truthy existing readme bypasses. Glob `'{README,README.*}'` with `nocase:true,mark:true`; glob error callbacks; remove `/\/$/` directory names. First filename matching `/\.m?a?r?k?d?o?w?n?$/i` wins; otherwise use last case-sensitive `/README$/` candidate, or candidate index 0. Read selected UTF-8; on read error no mutation. Assign `readme` contents then `readmeFilename=path.basename(file)`; no candidates leaves absent. |
| `mans` | If `man` truthy or no truthy `directories.man`, bypass; otherwise glob `**/*.[0-9]` under that directory, then map matched names to absolute resolved paths as `data.man`. Errors callback. |
| `bins` | First normalize `bin`: falsy or unsupported value deleted; string requires truthy name and becomes `{[name]:value}`; array reduces by basename (duplicate basename last wins; non-string entries can trigger native `basename` TypeError); object goes directly to sanitizer. Sanitizer iterates own keys, converts `\` and `:` in bin key to `/`, takes basename and canonical root-relative key (`join('/',base).substr(1)`); skip empty keys or nonstring destinations. Destination `join('/',value).replace(/\\/g,'/').substr(1)`; skip empty. Last write per sanitized key wins; no valid values → delete `.bin`. If `.bin` is then absent/falsy and `directories.bin` truthy, glob `**` there; keep truthy non-dot-leading match, key basename, target `path.join(directories.bin || '.', match)`, then normalize again. No “must be regular file” test in the reducer. Later `checkBinReferences_` stat checks only warn (silent in this caller). |
| `githead` | Truthy `gitHead` bypasses; read `.git/HEAD` UTF-8 (errors ignored). If no `/^ref: /`, trim as value. Else strip prefix, trim as ref, try `.git/<ref>`; truthy contents strip `/^ref: /` and trim. Missing/empty ref file tries `.git/packed-refs`, split `'\n'`, first `/^([0-9a-f]{40}) (.+)$/` whose captured ref trimmed is exact, use hex capture; no match/read failure leaves absent. Never fetch git/network. |

**Ordered final fixers.** `strict=false` in this caller. A truthy `scripts.install === 'node-gyp rebuild'` with no truthy `.preinstall` sets `gypfile=true` before fixers. Validation warnings go to the `readJson` default noop (private also suppresses warnings). `normalizeData` throws are caught and returned to resolver; synchronous throws from an extra aren't caught by `final`.

| Step | Exact conditions and output |
|---|---|
| 1 name | Falsy → `""` and return; truthy nonstring → `Error("name field must be a string.")`; otherwise `.trim()`. Reject with `Error("Invalid name: " + JSON.stringify(name))` if leading `.`, not valid scoped/unscoped encoding, or case-insensitive `node_modules`/`favicon.ico`. Scoped means leading `@`, exactly two nonempty slash-separated components, both already equal to `encodeURIComponent`; unscoped means no `/ @ whitespace + % :` as `/[\/@\s\+%:]/` and equal to `encodeURIComponent`. Builtin names warn only. |
| 2 version | Falsy → `""`. `semver.valid(version,true)` false → `Error('Invalid version: "' + data.version + '"')`. Otherwise assign `semver.clean(version,true)`; e.g. `"v1.2.3+build"` → `"1.2.3"`. Indexed semver 5.7.3: `valid` uses loose parse and returns `.version` or null; `clean` parses `.trim().replace(/^[=v]+/,'')`, `.version` contains numbers/prerelease not build metadata. Loose parse guards nonstring/oversize/regex/constructor errors; `validRange` returns normalized range or `'*'`, catches → null; `satisfies` catches invalid range construction → false and otherwise uses `Range.test`. Use loose range semantics, not raw string comparison. |
| 3 description | Truthy nonstring deletes; if readme truthy and description falsy, use `extractDescription`: if no data or exact `ERROR: No README data found!`, return undefined; else `.trim().split('\n')`, skip starting lines only while line is truthy and `line.trim().match(/^(#|$)/)`; beginning at next index, extend until blank trimmed subsequent line, join with one space and trim. Undefined description is deleted, remaining falsy only warns. |
| 4 repository | Truthy `repositories` unconditionally sets `repository=repositories[0]`; do not delete legacy key. Falsy result warns/returns; wrap string as `{type:"git",url:<string>}`. Truthy `.url` → hosted parser; recognized shortcut uses `.https()` otherwise `.toString()`, unknown leaves value unchanged. `/github.com\/[^\/]+\/[^\/]+\.git\.git$/` warns only (truthy nonstring can throw at `.match`). See URL producer below. |
| 5 modules | Truthy → delete. |
| 6 scripts | Falsy → no change. Truthy nonobject → delete; otherwise delete nonstring values; `server` if no `start` and `tests` if no `test` are warnings only (no renaming). |
| 7 files | Truthy nonarray → delete; truthy array → keep only truthy strings in input order. |
| 8 bin | Falsy → unchanged; surviving string would wrap under unscoped package basename (`/^@[^/]+[/](.*)$/`) or full name, but extra normally already normalized or removed it. |
| 9 man | Truthy string → singleton `[man]`, other types unchanged. |
| 10 bugs | Falsy input and truthy repository URL: if recognized hosted URL and `.bugs()` truthy, assign `{url:hosted.bugs()}` (e.g. GitHub/GitLab issues). Truthy string matching `/^.+@.*\..+$/` → `{email:old}`; else if `url.parse(old).protocol` truthy → `{url:old}`; otherwise warn. Truthy nonstring: legacy own `web`/`name` each copy into `url` only if no truthy canonical `url`; build new `{}` then set `.url` only if string with protocol, `.email` only if string matches email regex; finally if neither `.email` nor `.url`, delete `.bugs`. Legacy keys not carried into the new object. |
| 11 keywords | String → `.split(/,\s+/)` (don't split a bare comma without whitespace). Truthy nonarray → delete; otherwise truthy array filters to truthy strings. |
| 12 readme | Falsy → assign literal `"ERROR: No README data found!"`; truthy retained. |
| 13 homepage | Falsy and repository URL truthy: assign hosted `.docs()` iff truthy. If still falsy return; truthy nonstring → delete; string whose `url.parse(..).protocol` falsy gets prefix `"http://"`, otherwise unchanged. |
| 14 license | Warn missing/falsy, nonstring, empty/whitespace-only or not validForNewPackages; **never** replace/delete the field. No legacy `licenses` rewrite. |
| 15 dependencies | Exact subtable below. |
| 16 people | On author if truthy and maintainers/contributors if arrays: first unparse, then parse. Unparse retains strings, otherwise `(name || "")` + optional `" <"+(email || mail)+">"` + optional `" ("+(url || web)+")"`. Parse string with `/^([^\(<]+)/`, `/<([^>]+)>/`, `/\(([^\)]+)\)/`; create object, ordered properties nonempty trimmed name, email capture, URL capture. Array elements are passed without a per-element truthiness gate; null hits unchecked `person.name` access; no schema sanitization. |
| 17 typos, then `_id` | Own top-level typo keys only warn according to `typos.json` (e.g. `repo`, `autohr`, `dependancies`); **not** translated into canonical fields. After fixers assign `_id = data.name + "@" + data.version`, preserving an existing slot if supplied. |

**Step 15: manifest dependency merging (complete ordered rules).**

1. For truthy `dependencies`, `devDependencies`, `optionalDependencies` in that order, objectify: if string, trim and `.split(/[\n\r\s\t ,]+/)`; nonarray then stays as-is; for arrays keep string items only, split each `d.trim()` on `/(:?[@\s><=])/`, shift name `dn`, rejoin rest, trim, remove only leading `@` from value, assign `out[dn] = dv`. Duplicate keys overwrite with no order change. This literal tokenizer is **not** scoped npm package parsing: a string/array entry `"@scope/name@1"` becomes `{"":"scope/name@1"}`; ordinary object-form scoped names don't have this defect.
2. If optional map truthy, take `d = data.dependencies || {}`, assign every own optional key `d[k]=o[k]`, then store `data.dependencies=d`. Optional value wins even when invalid; optional map itself remains.
3. If truthy legacy bundled map and no truthy canonical bundle map, copy then delete legacy (normally already removed in extra). Truthy canonical nonarray → delete. Truthy array → filter to nonempty strings; on each accepted item create `dependencies={}` if falsy, and **only if dependency name is not an own key** set it to `"*"`. Retain duplicate bundle names in the array. This step precedes deletion of invalid nonstring ranges, so an invalid own key can prevent a bundle seed and then disappear.
4. Visit `dependencies`, then `devDependencies` if property `in data`. Falsy or nonobject → delete whole field. For each own entry, delete nonstring range; then pass the remaining value to hosted-git-info; a recognized hosted URL replaces range with its `.toString()` (shortcut stays hosted shortcut here, not `.https()`); otherwise unchanged. This sanitation is **not** applied directly to `optionalDependencies` or `peerDependencies`. Installed graph then makes `_dependencies` snapshot, overwrites available physical entries, deletes unmet optional strings in mutable map, resolves textual inheritance/peer lookups, and mutates `_dependencies` with dev (when root or link and `opts.dev`) then peer ranges.

**Hosted URL sub-producer.** `hosted-git-info` 2.8.9 accepts string only and caches by input + JSON options (no options supplied by normalizer). Unqualified owner/repo is treated as `github:` when `/^[^:@%/\s.-][^:@%/\s]*[/][^:@\s/%]+(?:#.*)?$/` matches; legacy `gist:<id>` is corrected for no-path form. `parseGitUrl` first checks scp-like `/^([^@]+)@([^:/]+):[/]?((?:[^/]+[/])?[^/]+?)(?:[.]git)?(#.*)?$/` and synthesizes git+ssh protocol, else uses legacy `url.parse`, with WHATWG `URL` auth re-encoding where available. `.fromUrl` requires exactly one host match from GitHub (`github.com`), Bitbucket (`bitbucket.org`), GitLab (`gitlab.com`), Gist (`gist.github.com`); shortcuts extract host, optional owner, project and trim final `.git`; otherwise match configured protocol, exact domain or `www.` alias, host-specific path from `git-host-info.js`; decode owner/project/fragment, ignore URIError from percent decoding. Preserve `auth` only on git/https/git+https/http/git+http; protocol mapping `git+ssh:/ssh:→sshurl`, `git+https:→https`, `git:→git`, otherwise protocol sans colon (unsupported representation falls back to `sshurl`). Host-specific path regexes, metadata and template strings are that file's data contract; default path allows `/user/project(.git or / optional)`, GitLab allows nested project path excluding archive and `/-/` paths, Gist requires lowercase alphanumeric id ≥32 chars. Template `_fill` URI-encodes values with component-wise encoding for path/project, leaves raw auth for `auth@` and raw fragment for `#committish`, defaults a required committish placeholder to `"master"` while optional path/hash fragments are omitted when none given. For repository `github:team/tool`, shortcut `.https()` → `git+https://github.com/team/tool.git`; `.bugs()` → `https://github.com/team/tool/issues`; `.docs()` → `https://github.com/team/tool#readme`; dependency-range normalization of that shortcut instead calls `.toString()` → `github:team/tool`. Only F-006 subsequently strips the GitHub prefix and terminal `.git` on repository output. Native URL parse error text is not part of this producer contract; normalize's `final` catches it.

**Worked normalization collision (separate derived fixture).** `/normal/package.json` is the following object (UTF-8, LF), `/normal/README.md` is `"# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"` (actual LFs), no installed modules or other files. Resolve with `dev:true`, default depth:

```json
{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","repositories":["github:team/tool"],"author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}
```

- Bundle extra keeps canonical array and deletes legacy `"legacy"` list. After objectification required `{combo:"^1.0.0",carry:"~1.0.0",drop:"latest"}` becomes `{combo:"^2.0.0",carry:"~1.0.0",drop:9,opt:"1.0.0"}` after optional assignments; bundle step produces `["combo","bundle","drop"]` and appends only `bundle:"*"`. `drop` owns an invalid slot at bundle time, so no `"*"` seed; sanitize deletes `drop`. Final normalized required `{combo:"^2.0.0",carry:"~1.0.0",opt:"1.0.0",bundle:"*"}`; dev `{combo:"^4.0.0",other:"2.0.0"}`; optional and peer maps retain their original values. A `bundleDependencies:true` with exact object dependencies `{"a":"1","b":"2"}` instead becomes `["a","b"]` at extra stage; with array `["a@1","b@2"]` it becomes `["0","1"]`, later seeding `"0":"*","1":"*"` after objectification (integer-index keys enumerate before `a,b`).
- Root's mutable deps after optional cleanup and peers: `{carry:"~1.0.0",bundle:"*",combo:"^3.0.0",missing:"*"}`; missing optional `combo` and `opt` were deleted, then peer insertion re-adds combo with peer range. Root snapshot after unmark is `{combo:"^3.0.0",carry:"~1.0.0",opt:"1.0.0",bundle:"*",other:"2.0.0",missing:"*"}`: dev overwrites combo with `^4.0.0`, peer overwrites with `^3.0.0`, and slot remains first. All deps textual, no flags `invalid`/`peerInvalid`; root `extraneous:false`.
- Other normalized values: `version:"1.2.3"`, `_id:"tool@1.2.3"`, `license:{type:"MIT"}` unchanged, `readmeFilename:"README.md"`, `description:"First line. Second line."`; `repositories:["github:team/tool"]` unchanged, canonical `repository:{type:"git",url:"git+https://github.com/team/tool.git"}`, inferred `bugs:{url:"https://github.com/team/tool/issues"}`, `homepage:"https://github.com/team/tool#readme"`, `author:{name:"Dev",email:"dev@example.test",url:"https://author.example"}`. An arbitrary custom field `homepage` can expose synthesized string instead of default; truthy normalized `bugs` object prevents custom string default but isn't itself copied from graph by F-006 projection.

#### F-005 diagnostics: stable application text vs runtime text

- **Absent root** `/does-not-exist`: no manifest and lstat error -> `cb(null,[])` from raw reader; wrapper returns array with own `dependencies:{}`, `peerDependencies:{}`, `root:true`, `extraneous:false` (array length 0), no `path`. **Empty existing** `/empty` with no manifest/index/install: wrapper returns ordered object `{dependencies:{},path:"/empty",realName:undefined,_dependencies:{},extraneous:false,realPath:"/empty",link:undefined,depth:0,peerDependencies:{},root:true}`. Both flatten to no records and eventually callback `(Error('No packages found in this path..'), {})`; this Error's exact `.name` is `"Error"` and `.message` is `"No packages found in this path.."` (two periods).
- For either root, `--json --no-color`, debug off, no filters/policy/custom output: stdout **`"{}\n\n"`**, exit **0**, stderr stable portion **`"Found error\nError: No packages found in this path..\n"`** after removing runtime-owned stack lines per workspace rule. The first line is an explicit app write; `console.error(err)` supplies the `Error: <message>` heading and its runtime trace, not another app-authored diagnostic. No complete byte string including stack can be pinned, and no omit/deduplicate of the class/message is intended. `DEBUG=license-checker:*` can add scan/error logs, so not part of this controlled example.
- **Invalid path type** is an API case, not an ordinary `--start` token (parser produces String). `checker.init({start:42}, callback)` with debug off and no custom path calls the resolver which immediately evaluates `path.resolve(folder,"node_modules")`; this throws native **TypeError** for numeric first segment before readdir/manifest/lstat or an app callback. The resolver does not catch it, no application writes/records, no `Found error` or no-packages message; in a plain Node subprocess with no handler, stdout empty and uncaught status **1**. On a modern Node runtime the representative diagnostic line is `TypeError [ERR_INVALID_ARG_TYPE]: The "paths[0]" argument must be of type string. Received type number (42)` (runtime-family assumption, not executed or claimed universal); native implementation/patch is not indexed, manifest has no engine pin and CI names Node 6 and 8 majors only. Source-determined diagnostic semantics are invalid **first path segment**, expected string, received number **42**, and native TypeError outside callback; do not turn it into a scan-empty error. With debug enabled, init's scan log occurs before failure and follows the separate debug contract.

### SPDX transformations

#### F-004 gate: indexed SPDX tables verified accessible

CodeGraphContext returned the **complete** `File.source` for each indexed table below. Each result was decoded as one JSON array; counts, exact-case uniqueness, ordering endpoints, and cross-table overlaps were checked on the returned data. No source or dependency code was installed or run.

| Exact indexed path | Installed version evidence | Complete table result |
|---|---|---|
| `/workspace/node_modules/spdx-license-ids/index.json` | `/workspace/node_modules/spdx-license-ids/package.json` → `3.0.24` | 11,576 indexed characters; **708** distinct identifier strings; first `0BSD`, last `zlib-acknowledgement`. Includes `MIT`, `ISC`, `Apache-2.0`, `BSD-2-Clause`, `BSD-3-Clause`, `GPL-2.0-only`. |
| `/workspace/node_modules/spdx-license-ids/deprecated.json` | Same installed package, `3.0.24` | 512 indexed characters; **26** distinct deprecated identifier strings; first `AGPL-1.0`, last `wxWindows`. Includes `GPL-2.0` and `LGPL-2.0` used by the source tests. |
| `/workspace/node_modules/spdx-exceptions/index.json` | `/workspace/node_modules/spdx-exceptions/package.json` → `2.5.0` | 1,731 indexed characters; **66** distinct exception strings; first `389-exception`, last `x11vnc-openssl-exception`. Includes `Bison-exception-2.2` used by the source tests. |

`/workspace/node_modules/spdx-expression-parse/package.json` gives installed parser **3.0.1** and declares `spdx-license-ids: "^3.0.0"` and `spdx-exceptions: "^2.1.0"`. These are dependency ranges, not historical lock pins. `/workspace/node_modules/spdx-expression-parse/scan.js` concatenates the current identifier array followed by the deprecated array (**734** distinct strings, no overlap); it reads the exception array separately (no overlap with identifiers in this snapshot). The scanner tests identifier membership first, then exception membership, both case-sensitive. Parser grammar restricts exceptions to the `WITH` position; do not merge exception names into valid standalone license IDs or discard deprecated names. `BSD`, `mit`, `Apache*`, `UNKNOWN` and `UNLICENSED` are not license identifiers in these tables; the application may still classify such strings via its own rules. These checks are a retrieval gate, not a substitute for the full arrays.

Reproduce the evidence with one query per file: `MATCH (f:File) WHERE f.path ENDS WITH 'node_modules/spdx-license-ids/index.json' RETURN f.path, size(f.source), f.source` (substitute `spdx-license-ids/deprecated.json` or `spdx-exceptions/index.json` for the other arrays). Use the indexed tables at these versions rather than a live SPDX registry or a hand-picked subset. **F-004 remains ready; no table-access blocker.**

**spdx-expression-parse 3.0.1** (`node_modules/spdx-expression-parse/{index.js,scan.js,parse.js}`): validates against `node_modules/spdx-license-ids/index.json`, then `node_modules/spdx-license-ids/deprecated.json`, and `node_modules/spdx-exceptions/index.json`. Scans ASCII spaces, ordered operators `WITH AND OR ( ) : +`, document ref, license ref, then known identifier/exception. `read` of literal requires an exact match at cursor; `read` of regex uses `source.slice(index).match(value)`, then advances by match length, not offset plus length. Preserve the unanchored `[ ]*` and `[A-Za-z0-9-.]+` regex semantics and exact case. `+` preceded by space throws `Error('Space before \`+\`')`; malformed ref ID throws `Error('Expected idstring at offset ' + index)`; unrecognized input throws `Error('Unexpected \`' + source[index] + '\` at offset ' + index)`. Parser gives atoms `{license}`, optional `plus:true`, then optional `exception`; refs produce concatenated `license` field. WITH applies to licenses, AND tighter than OR, both right-associative; binary shape `{left,conjunction:'and'|'or',right}` in that order, parentheses return inner node. Errors: `Expected exception after \`WITH\``, `Expected \`:\` after \`DocumentRef-...\``, `Expected \`)\``, `Expected expression`, `Syntax error` in their corresponding direct throws. On empty source, atom directly reaches `parseLicenseRef` `t.type` with `t=null` → TypeError, not the final `Syntax error`; similarly dangling binary op may fail reading `type` before explicit `Expected expression`. Missing text/tab case depends on index and token availability. In `lib/license.js` all parser errors are swallowed. Fixture `MIT OR ISC` → `{left:{license:"MIT"},conjunction:"or",right:{license:"ISC"}}` → original string unchanged; canonical MIT, BSD-3-Clause, ISC, Apache-2.0 → atomic and unchanged. `Public Domain`, `See license in …`, `https://…`, MIT/ISC/Apache prose and invalid declarations fail tokenization then follow app rules; array elements do not enter parser during collection. Re-derivation **standardized and deep**; preserve pinned data and parser quirks.

**spdx-correct 3.2.0** (`node_modules/spdx-correct/index.js`): input trimmed nonempty string, otherwise throws `Error('Invalid argument. Expected non-empty string.')`. Order: parse-valid as-is → parse after terminal `+` removal → first of ordered standalone transforms that gives a different, valid trimmed value → first transposition whose result parses or is transformable → first substring fallback → transpositions applied to substring fallback → `null`. Transpositions and last-resort tables sorted decreasing pattern length, then localeCompare upper-case; last resorts include generated sole-version IDs from current registry (except APL), not a portable fixed short alias table. Unless `upgrade:false`, exact GPL/LGPL/AGPL version strings can be upgraded: `GPL-1.0,LGPL-1.0,AGPL-1.0,GPL-2.0,LGPL-2.0,AGPL-2.0,LGPL-2.1` append `-only`; `GPL-1.0+,GPL-2.0+,GPL-3.0+,LGPL-2.0+,LGPL-2.1+,LGPL-3.0+,AGPL-1.0+,AGPL-3.0+` replace last `+` with `-or-later`; bare `GPL-3.0,LGPL-3.0,AGPL-3.0` append `-or-later`. Others unchanged. `mit` → case transform → `MIT`, hence **not** strict-valid as an exclusion term but can correct a package license; `Apache License, Version 2.0` corrects to `Apache-2.0` yet is compared as raw invalid term first. `Public Domain` → null; fixtures' compound BSD exclusion and `MIT` parse/pass unchanged. `Apache*` is trimmed by app to `Apache`, then corrected to `Apache-2.0`; custom file text `Custom: MY-LICENSE.md` does not correct; `UNLICENSED` qualifies for `UNLI` last resort → `Unlicense`, not `UNLICENSED`. Skip literal `UNKNOWN` before this call. Re-derivation **high**.

**spdx-satisfies 4.0.1**, `node_modules/spdx-satisfies/index.js`, `node_modules/spdx-compare/index.js`, `node_modules/spdx-ranges/index.json`: two independently parsed expressions, no try/catch; exception must match exactly. Leaves both plain → equality; one `plus` → same ID or compare ≥ in shared tiered range; both plus → same ID or same range. Binary recursion: AND/AND permits aligned or crossed matches; AND with other expression requires both children satisfied; OR requires either; recurse on first operand conjunction before considering second (swap when only second is compound). Important indexed quirk: `endsWith` compares `indexOf(substring) === string.length - 1`, not general suffix; `-only` branch moreover replaces `'-or-later'` not `'-only'`. Preserve code, not aspirational normalization. `'(  )'` fed as second arg parses `(` then `)`; inner atom sees operator and yields no node, closes `)`, attempts alternatives with `t=null`, so `parseLicenseRef` reading `.type` throws TypeError (`Cannot read properties of null (reading 'type')` on modern Node). Thus a nonempty invalid-only exclusion list can crash when a nonmatching package has a correctable license; single-root non-SPDX exclusion tests do not expose this. Fixture `MIT OR ISC` vs `( MIT OR (0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause) )` succeeds at left MIT; beta matches BSD and MIT even though Public Domain does not correct; deep hits BSD leaf; local hits MIT; shared/devtool/theta ISC, kappa Apache-2.0, gamma Unlicense all fail expression; mono directly kept. Re-derivation **high**; not general truth-table implication.

### CLI dependencies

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

Risk **moderate/high** if replaced with a strict Go flag parser; most permissive divergences affect which tokens are swallowed, rather than only how values are cast.

**Chalk 2.4.2 + supports-color 5.5.0** (`node_modules/chalk/index.js`, `node_modules/supports-color/index.js`, `node_modules/ansi-styles/index.js`): stdout detection sets Chalk's default level/enabled once; color option controls calls but not library level. CLI no-color/no-colors/color=false disables; color/colors/color=true/color=always forces; `FORCE_COLOR` presence overrides using empty or parsed nonzero (NaN counts nonzero); explicit 16m/full/truecolor and 256 levels precede stream gate. Then CI (known CI → 1, else forced minimum), TeamCity regex, truecolor `COLORTERM`, terminal program/version, `TERM` suffix `-256(color)?`, recognized terminal regex, COLORTERM presence, minimum. Disabled or empty string returns cast string unchanged; nested styles wrap inner-first, reopen embedded closing sequences, and reset/reopen across LF/CRLF. Enabled `chalk.bold.red('UNKNOWN')` → `\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m`; alpha key gets `\x1b[34malpha\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1.0.0\x1b[39m`. In fixture JSON forces no calls; controls/ANSI only matter on changed mode. Risk **moderate**.

### F-009 treeify 1.1.0: exact traversal, special keys and cycles

Evidence: indexed `/workspace/node_modules/treeify/treeify.js` (`makePrefix`, `filterKeys`, `growBranch`, `asTree`) and its `package.json` **1.1.0**; indexed `/workspace/lib/index.js` (`asTree`, `asSummary`, `print`). Both source call paths pass `showValues=true` and **do not** pass `hideFunctions`. The library's unrelated `asLines` API is not the application path.

1. `asTree` initializes `tree=''`; calls `growBranch('.',input,false,[],true,undefined, callback)`, whose callback appends `line + '\n'`. `growBranch` stores `[root,last]` in a copied path-state array. No line for the synthetic root (incoming path length 0), **even if scalar**.
2. For each non-root branch, loop incoming states; for every `idx>0` add `(ancestorWasLast ? ' ' : '│') + '  '`, so the synthetic root contributes no indent. Independently compare every ancestor's value/reference `=== root` and mark circular if found. Use `'└'` for last sibling, otherwise `'├'`; append key-dependent suffix `key ? '─ ' : '──┐'`, then the key itself. With `showValues`, append `': ' + root` if `typeof root !== 'object' || root instanceof Date`; ordinary objects and null have no value suffix, undefined does. A Date uses ordinary JS concatenation (can depend on timezone and own coercion); it can also have enumerable child fields, because the descent predicate still sees an object. Append `' (circular ref.)'` after any value suffix when circular. Never escape strings; embedded LF/CRLF stays literal and is not re-indented.
3. If not circular and `typeof root === 'object'`, collect keys with **`for (var branch in obj)` then `obj.hasOwnProperty(branch)`**; if it returns falsy skip; no `Object.prototype.hasOwnProperty.call`, `Object.keys`, or intrinsic override. Normal built-in predicate excludes inherited enumerable properties. Enumeration happens before descending into any sibling values; optional `hideFunctions` is falsy here so function-valued keys are printed as scalars via stringification, with no descendants even if the functions have own properties. Iterate collected keys in that exact `for...in` order (for ordinary objects on modern Node, ascending array-index keys first then insertion order; symbol and nonenumerable keys not visited); end marker is based on the **filtered** keys. Arrays use only enumerated own indexes/properties, skipping holes and built-in nonenumerable `length`. For `null`, Node's `for...in` supplies no keys; no `hasOwnProperty` call occurs. Circular identity is **path-local**, not a visited-global set; siblings sharing an object still each traverse it. Recursion has no depth cap or exception handler.

**Worked outputs (derived, not executed).** The quoted strings preserve exact `\n`, indentation and end of report; stdout via CLI/`print` adds one more LF only after success.

| Input to `asTree` | Exact return or failure |
|---|---|
| `{foo:{licenses:"MIT"}}` / `[{}]` | `"└─ foo\n   └─ licenses: MIT\n"` / `"└─ 0\n"` |
| `{}`, `null`, `undefined`, or top-level `"MIT"` | `""` (nothing emits the synthetic root) |
| Object `x` whose prototype is `{inherited:"not printed"}`; create enumerable own properties `"" -> null`, `"constructor" -> "own"`, `"toString" -> "own too"`, `"__proto__" -> "data"` in that order (define `__proto__` as own data property, not prototype setter) | `"├──┐\n├─ constructor: own\n├─ toString: own too\n└─ __proto__: data\n"`; no inherited key and no normalization of those own names. |
| `{a:b}` where `b` is array with a hole at 0, explicit `undefined` at 1, `null` at 2 and enumerable `extra:false` | `"└─ a\n   ├─ 1: undefined\n   ├─ 2\n   └─ extra: false\n"` |
| `{when:d}` where `d=new Date(NaN)` and enumerable `d.note="child"` | `"└─ when: Invalid Date\n   └─ note: child\n"`; invalid Date avoids timezone-dependent expected fixture bytes. |
| `{a:o}` where `o=Object.create(null)` with zero enumerable keys | `"└─ a\n"`; no predicate is called. With own enumerable `x:1`, **throws** `TypeError` at `obj.hasOwnProperty(branch)` (modern message `obj.hasOwnProperty is not a function`); no return or partially printed report. |
| `{a:{hasOwnProperty:"shadow", x:1}}` | Same TypeError reaching that nested branch; owning a non-callable `hasOwnProperty` shadows the built-in. In contrast an object with a callable shadow returning false for every key produces no children: no bypass or validation of a callable shadow. A prototype inheriting a non-callable shadow can also fail when any key is enumerated. |
| `r={}; r.self=r` | `"└─ self (circular ref.)\n"` (comparison includes synthetic root's object, not just displayed ancestors). |
| `r={left:{},right:{}}`; add `r.left.parent=r`, then `r.left.self=r.left`; add shared object `s={x:1}` via `r.left.shared=s`, `r.right.shared=s` | `"├─ left\n│  ├─ parent (circular ref.)\n│  ├─ self (circular ref.)\n│  └─ shared\n│     └─ x: 1\n└─ right\n   └─ shared\n      └─ x: 1\n"` |

Realistic fixture follows these same steps: first branches start `├─ alpha@1.0.0\n│  ├─ licenses: MIT OR ISC\n`; beta license list becomes child keys `0`,`1`,`2`; alpha/kappa license text literals contain unindented continuation lines; final `└─ theta@1.0.0` ends with `   └─ path: /scan/node_modules/theta\n`. Summary has exactly the separate complete fixture output above. Reconstruction risk **moderate**, especially prototype collisions, ancestry and newer versus unpinned legacy JS enumeration.

### F-009 summary special keys and renderer-owned failures

**Summary uses two normal `{}` objects**, not clean dictionaries. For each truthy `.licenses`, perform JS property-key coercion, then `counts[key] = counts[key] || 0; counts[key]++`. Thus numeric/index-looking keys may reorder at both `Object.keys` passes, and symbols used as count keys never enter the sorted entries. Arrays group by their whole coercion: ordinary string array yields comma-joined value with empty slots for null/undefined; a truthy empty array groups under the empty string, giving an empty-key tree glyph. Comparator is exactly `b.count - a.count`; no explicit secondary comparator (ties stable on modern Node, and NaN comparator results act as 0). Do not replace inherited properties such as `constructor` with a zero default. The following examples assume unmodified standard `Object.prototype` and current ECMAScript own-key order:

| Direct summary input | Exact output or failure |
|---|---|
| `{a:{licenses:"__proto__"}}` | `""`; first assignment goes through inherited setter, increment converts inherited prototype object to NaN and primitive write does not create an own property; no count key survives. |
| `{a:{licenses:"constructor"},b:{licenses:"toString"}}` | `"├─ constructor: NaN\n└─ toString: NaN\n"`; inherited functions are truthy initial values; conversion on increment makes own `NaN` counts; results compare as tie. |
| `{a:{licenses:"hasOwnProperty"}}` | Own count becomes `NaN`, copied as own into sorted count object, then treeify tries to invoke it as predicate; native TypeError at `obj.hasOwnProperty(branch)`. |
| `{a:{licenses:[]}}` | `"└──┐: 1\n"`; coerced count key `""`, not falsy empty input license. |
| `{a:{licenses:"10"},b:{licenses:"2"},c:{licenses:"MIT"},d:{licenses:"MIT"}}` | `"├─ 2: 1\n├─ 10: 1\n└─ MIT: 2\n"`; sort places MIT count first logically but final object reenumerates integer keys first. |

**Renderer boundary.** Neither CLI renderer selection nor the render helpers introduce an explicit error message, `catch`, or `process.exit`. Direct helper native errors **throw to caller**; no streams unless caller chooses to print, and `print` invokes `console.log` only after `asTree` returns. In CLI callback, a renderer exception escapes **before** `asFiles`, output-directory creation, report writes, or stdout report; in a plain Node subprocess with no handler it appears on stderr and exits **1**. If an earlier callback error existed, CLI has already printed `Found error` and that error, and optional debug can already have emitted lines; those are not renderer diagnostics. No exception below is converted into `Found error` by rendering. Use semantic class/trigger plus representative modern wording; Node patch/version isn't pinned and native text/stack can vary. Stack, location excerpts and version banner stay out of scope.

| Renderer / triggering input | Throw point and controlled expectation |
|---|---|
| Tree or summary with shadow/absent `hasOwnProperty` and any enumerable key | Native TypeError at exact expression `obj.hasOwnProperty(branch)`; modern diagnostic `TypeError: obj.hasOwnProperty is not a function`. Tree may have accumulated internal strings, but never returns or writes a partial report. Empty null-prototype object is not a failure. |
| CSV, Markdown or summary direct helper called with `sorted=null`/`undefined` | `Object.keys(sorted)` throws native TypeError (modern `Cannot convert undefined or null to object`). No return even if CSV already built internal header. Tree on these inputs returns empty instead. |
| Input map `{foo:null}` to direct helper | CSV default hits `.licenses`; CSV custom hits first selected `module[item]` (no fallback); Markdown both layouts hit `.repository`; summary hits `.licenses`. These are native TypeErrors, e.g. modern `Cannot read properties of null (reading 'licenses')` for CSV default/summary. Tree/JSON do not reject null record values for this reason. |
| Symbol used as concatenated value in tree, CSV, or Markdown | Native TypeError at `': ' + root` or format concatenation (modern `Cannot convert a Symbol value to a string`). Distinct from summary's symbol-as-key omission. Likewise an object without a usable primitive conversion can throw in concatenation or summary key coercion (modern `Cannot convert object to primitive value`). Runtime getter/proxy/override exceptions are not caught. |
| JSON formatter injected with an enumerable cycle or a BigInt without serializing `toJSON` | `JSON.stringify(records,null,2)` throws native TypeError (modern headings `Converting circular structure to JSON` and `Do not know how to serialize a BigInt`). No report LF appended and no writes. Shared *acyclic* reference is not a cycle. Native serialization intentionally calls `toJSON` when callable; exceptions propagate. These adversarial JS values are not manufactured by ordinary acyclic manifest/config JSON files. |
| Tree recursion on sufficiently deep acyclic (or before reaching a distant cyclic backedge) input | Native `RangeError` at stack exhaustion (modern `Maximum call stack size exceeded`); no deterministic source-level depth threshold or partial write. |

**Reachable CLI failure fixture (derived, not executed):** `/render-error` exists and has only `package.json` = `{"name":"edge","version":"1.0.0","licenses":["hasOwnProperty"]}\n` (no `node_modules`). Invoke `--start /render-error --summary --no-color` with debug off, no filters or policy flags. `flatten` takes raw array member and unwraps to string `"hasOwnProperty"`; post-selection retains it unchanged. `asSummary` creates own property `"hasOwnProperty":NaN` as above; treeify throws before delivery. Stdout exactly `""`, stderr native TypeError diagnostic with the semantic message above, no application-authored `Found error` or other renderer diagnostic, ordinary Node exit **1**. Adding `--out /render-error/report` or `--files /render-error/copies` does not bypass rendering, and neither destination is written/created by this invocation. `--json --summary` instead selects JSON and emits the license string. This is separate from the canonical successful `/scan` fixture and from F-003 null-config, F-007 selection, F-008 policy and F-010 sink errors.

**mkdirp 0.5.6** (`node_modules/mkdirp/index.js`): `mkdirp.sync` resolves path, mkdir with default `0777` (OS umask applies), recurses parent and retries on ENOENT, otherwise stat and accept an existing directory, or rethrow original error. Return is first path created or null, unused here. Fixture `/export/report.json` requires `/export`; repeated copy mkdir for the same existing directory succeeds. `/export` as regular file instead rethrows mkdir's system error (exact native message varies by target). Risk low.

**debug 3.2.7** (`node_modules/debug/src/{common,node}.js`, `node_modules/debuglog/debuglog.js` for resolver): application sets `license-checker:error` (stderr) and `license-checker:log` (`console.log.bind(console)`, stdout). `DEBUG` split `/[\s,]+/`; `*` → `.*?`, leading `-` means reject, regex anchored, skips tested before enables, disabled means no output. `DEBUG_*` env recognized case-insensitively as inspect options, names lowercased then `_x` to uppercase `X`, values yes/on/true/enabled → true, no/off/false/disabled → false, exact `null` → null, otherwise `Number(val)`. Color follows Boolean `colors` if present or stderr TTY, independent of Chalk and despite the log sink being stdout. Non-ANSI prefix is ISO date plus space unless `hideDate`, then namespace plus space; ANSI prefix uses namespace hash (`hash=(hash<<5)-hash+charCode`, signed 32-bit) into color palette, wraps namespace, repeats prefix at each LF and appends colored `+<elapsed>` suffix. Error argument is coerced to `.stack || .message` (stack artifacts out of scope). `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=0` adds `license-checker:log scanning /scan\n` before fixture JSON; fixture constraints satisfied and missing range with no found package does not call opts.log. Resolver and scoped reader use separate `NODE_DEBUG` categories `read-installed` and `rds` through util.debuglog (fallback formats `%s %d: %s` to stderr). Nopt debug uses direct stderr console, whenever `DEBUG_NOPT || NOPT_DEBUG` is truthy. Risk **moderate**.

### Complete spdx-correct ordered tables

Source is the indexed dependency above; `s` denotes the current identifier and replacements are JS first-match except `g`. Each candidate passed to `validTransformation` is trimmed before parse; if same as input skip. This is correction for **filtering** only, never for primary license-field output.

```text
 1 s.toUpperCase()
 2 s.trim()
 3 s.replace(/\./g, '')
 4 s.replace(/\s+/g, '')
 5 s.replace(/\s+/g, '-')
 6 s.replace('v', '-')
 7 s.replace(/,?\s*(\d)/, '-$1')
 8 s.replace(/,?\s*(\d)/, '-$1.0')
 9 s.replace(/,?\s*(V\.|v\.|V|v|Version|version)\s*(\d)/, '-$2')
10 s.replace(/,?\s*(V\.|v\.|V|v|Version|version)\s*(\d)/, '-$2.0')
11 s[0].toUpperCase() + s.slice(1)
12 s.replace('/', '-')
13 s.replace(/\s*V\s*(\d)/, '-$1').replace(/(\d)$/, '$1.0')
14 s + (s.indexOf('3.0') !== -1 ? '-or-later' : '-only')
15 s + 'only'
16 s.replace(/(\d)$/, '-$1.0')
17 s.replace(/(-| )?(\d)$/, '-$2-Clause')
18 s.replace(/(-| )clause(-| )(\d)/, '-$3-Clause')
19 s.replace(/\b(Modified|New|Revised)(-| )?BSD((-| )License)?/i, 'BSD-3-Clause')
20 s.replace(/\bSimplified(-| )?BSD((-| )License)?/i, 'BSD-2-Clause')
21 s.replace(/\b(Free|Net)(-| )?BSD((-| )License)?/i, 'BSD-2-Clause-$1BSD')
22 s.replace(/\bClear(-| )?BSD((-| )License)?/i, 'BSD-3-Clause-Clear')
23 s.replace(/\b(Old|Original)(-| )?BSD((-| )License)?/i, 'BSD-4-Clause')
24 'CC-' + s
25 'CC-' + s + '-4.0'
26 s.replace('Attribution','BY').replace('NonCommercial','NC').replace('NoDerivatives','ND').replace(/ (\d)/,'-$1').replace(/ ?International/,'')
27 'CC-' + [rule 26] + '-4.0'
```

#### F-007 expanded transposition and fallback tables

Evidence: `/workspace/node_modules/spdx-correct/index.js` (installed **3.2.0**) and `/workspace/node_modules/spdx-license-ids/index.json` (installed **3.0.24**). The latter is the **current** 708-ID table; deprecated IDs and exception names are not inputs to fallback table generation. Both files were fetched in full through CodeGraphContext. The lists below were derived from the returned literals/data, not by executing the source module.

**Exact sort:** compare `b[0].length - a[0].length` (JS UTF-16 code units). If nonzero use it; otherwise compare `a[0].toUpperCase().localeCompare(b[0].toUpperCase())`. A comparator tie retains declaration/concatenation order under stable sort, including case variants. The numbered lists show the **English (`en-US`) collation, stable-sort** reference order. Source leaves `localeCompare` locale/options implicit and does not pin Node/ICU; do not claim a locale-independent bytewise tie-breaker. The numbers are order labels only. Left/right strings are quoted to preserve case and leading spaces exactly.

**Transposition use:** visit rows in order. Match original identifier via case-sensitive `.indexOf(pattern) > -1`; apply `.replace(pattern, replacement)` to the **first** occurrence only. Each row tries the original identifier, not the failed previous candidate. First pass accepts corrected candidate immediately if SPDX-valid, else tries ordered transformations 1–27 on that corrected candidate; keep searching if the result is null. A later pass after direct fallback retries the same transpositions, but checks only the last-resort table on each replaced candidate. Duplicate `GLP` and differing replacement rows for the same long LGPL phrases are intentional.

```text
 1. "GNU LESSER GENERAL PUBLIC LICENSE" → "LGPL"
 2. "GNU Lesser General Public License" → "LGPL"
 3. "GNU LESSER GENERAL PUBLIC LICENSE" → "LGPL-2.1"
 4. "GNU Lesser General Public License" → "LGPL-2.1"
 5. "LESSER GENERAL PUBLIC LICENSE" → "LGPL"
 6. "Lesser General Public License" → "LGPL"
 7. "LESSER GENERAL PUBLIC LICENSE" → "LGPL-2.1"
 8. "Lesser General Public License" → "LGPL-2.1"
 9. "Universal Permissive License" → "UPL"
10. "GNU General Public License" → "GPL"
11. "GNU GENERAL PUBLIC LICENSE" → "GPL"
12. "Mozilla Public License" → "MPL"
13. "Gnu public license" → "GPL"
14. "GNU Public License" → "GPL"
15. " International" → ""
16. " or later" → "+"
17. "-License" → ""
18. "GNU LGPL" → "LGPL"
19. "GNU GLP" → "GPL"
20. "GNU GPL" → "GPL"
21. "GNU/GPL" → "GPL"
22. "Claude" → "Clause"
23. "WTFGPL" → "WTFPL"
24. "APGL" → "AGPL"
25. "APL" → "Apache"
26. "GLP" → "GPL"
27. "GLP" → "GPL"
28. "GNU" → "GPL"
29. "Gpl" → "GPL"
30. "GUN" → "GPL"
31. "ISD" → "ISC"
32. "IST" → "ISC"
33. "MTI" → "MIT"
34. "WTH" → "WTF"
35. "+" → ""
```

**Generation and lookup of all fallback rows:** for each current SPDX ID, apply `/^(.*)-\d+\.\d+$/`; group its full ID by captured base or by `null` if no match (ordinary object key `"null"`). Retain a group exactly when it contains one full ID, the key is not `null`, and the key is not `"APL"`; project the key and sole full ID. The 488 unmatched IDs share the `"null"` key and therefore fail the size-one check (the source `item[0] !== null` is not a comparison to string `"null"`). `APL` would have the sole `APL-1.0` but is explicitly excluded. Append all 93 generated rows to 29 literal rows, then sort the combined **122** rows by the comparator above. In `validLastResort`, uppercase the **input only**, then perform case-sensitive literal substring checks against these **unmodified** patterns in order. The first hit returns its listed value, without revalidating it; the outer function still runs its `upgradeGPLs` postprocessing when enabled. Miss → `null`. Thus rows such as `"Affero"` and `"libselinux"` appear in the exact data even though their mixed/lowercase patterns cannot match the uppercased input as written.

```text
  1. "ESA-PL-strong-copyleft" → "ESA-PL-strong-copyleft-2.4"
  2. "MIT +NO-FALSE-ATTRIBS" → "MITNFA"
  3. "ESA-PL-weak-copyleft" → "ESA-PL-weak-copyleft-2.4"
  4. "Sendmail-Open-Source" → "Sendmail-Open-Source-1.1"
  5. "ParaType-Free-Font" → "ParaType-Free-Font-1.3"
  6. "ESA-PL-permissive" → "ESA-PL-permissive-2.4"
  7. "LZMA-SDK-9.11-to" → "LZMA-SDK-9.11-to-9.20"
  8. "Community-Spec" → "Community-Spec-1.0"
  9. "CDLA-Sharing" → "CDLA-Sharing-1.0"
 10. "Hippocratic" → "Hippocratic-2.1"
 11. "LiLiQ-Rplus" → "LiLiQ-Rplus-1.1"
 12. "OGDL-Taiwan" → "OGDL-Taiwan-1.0"
 13. "Ubuntu-font" → "Ubuntu-font-1.0"
 14. "CERN-OHL-P" → "CERN-OHL-P-2.0"
 15. "CERN-OHL-S" → "CERN-OHL-S-2.0"
 16. "CERN-OHL-W" → "CERN-OHL-W-2.0"
 17. "DL-DE-ZERO" → "DL-DE-ZERO-2.0"
 18. "libselinux" → "libselinux-1.0"
 19. "OGL-Canada" → "OGL-Canada-2.0"
 20. "3D-Slicer" → "3D-Slicer-1.0"
 21. "Frameworx" → "Frameworx-1.0"
 22. "Inner-Net" → "Inner-Net-2.0"
 23. "Interbase" → "Interbase-1.0"
 24. "2 CLAUSE" → "BSD-2-Clause"
 25. "2-CLAUSE" → "BSD-2-Clause"
 26. "3 CLAUSE" → "BSD-3-Clause"
 27. "3-CLAUSE" → "BSD-3-Clause"
 28. "ARTISTIC" → "Artistic-2.0"
 29. "DL-DE-BY" → "DL-DE-BY-2.0"
 30. "LZMA-SDK" → "LZMA-SDK-9.22"
 31. "Sendmail" → "Sendmail-8.23"
 32. "TAPR-OHL" → "TAPR-OHL-1.0"
 33. "CUA-OPL" → "CUA-OPL-1.0"
 34. "ECLIPSE" → "EPL-1.0"
 35. "Elastic" → "Elastic-2.0"
 36. "LiLiQ-P" → "LiLiQ-P-1.1"
 37. "LiLiQ-R" → "LiLiQ-R-1.1"
 38. "NCGL-UK" → "NCGL-UK-2.0"
 39. "OpenMDW" → "OpenMDW-1.0"
 40. "OpenPBS" → "OpenPBS-2.3"
 41. "OSET-PL" → "OSET-PL-2.1"
 42. "Unicode" → "Unicode-3.0"
 43. "XFree86" → "XFree86-1.1"
 44. "AFFERO" → "AGPL-3.0-or-later"
 45. "Affero" → "AGPL-3.0-or-later"
 46. "APACHE" → "Apache-2.0"
 47. "CATOSL" → "CATOSL-1.1"
 48. "CC-PDM" → "CC-PDM-1.0"
 49. "Condor" → "Condor-1.1"
 50. "etalab" → "etalab-2.0"
 51. "JasPer" → "JasPer-2.0"
 52. "libpng" → "libpng-2.0"
 53. "ODC-By" → "ODC-By-1.0"
 54. "OPL-UK" → "OPL-UK-3.0"
 55. "Python" → "Python-2.0"
 56. "RHeCos" → "RHeCos-1.1"
 57. "SAX-PD" → "SAX-PD-2.0"
 58. "TORQUE" → "TORQUE-1.1"
 59. "Watcom" → "Watcom-1.0"
 60. "Xdebug" → "Xdebug-1.03"
 61. "BOOST" → "BSL-1.0"
 62. "C-UDA" → "C-UDA-1.0"
 63. "CC-SA" → "CC-SA-1.0"
 64. "D-FSL" → "D-FSL-1.0"
 65. "ErlPL" → "ErlPL-1.1"
 66. "GPL-1" → "GPL-1.0-only"
 67. "GPL-2" → "GPL-2.0-only"
 68. "GPLV1" → "GPL-1.0-only"
 69. "GPLV2" → "GPL-2.0-only"
 70. "NICTA" → "NICTA-1.0"
 71. "NPOSL" → "NPOSL-3.0"
 72. "O-UDA" → "O-UDA-1.0"
 73. "OPUBL" → "OPUBL-1.0"
 74. "SimPL" → "SimPL-2.0"
 75. "SISSL" → "SISSL-1.2"
 76. "TGPPL" → "TGPPL-1.0"
 77. "AGPL" → "AGPL-3.0-or-later"
 78. "BEER" → "Beerware"
 79. "BOLA" → "BOLA-1.1"
 80. "BUSL" → "BUSL-1.1"
 81. "CDDL" → "CDDL-1.1"
 82. "COIL" → "COIL-1.0"
 83. "CPAL" → "CPAL-1.0"
 84. "CPOL" → "CPOL-1.02"
 85. "FUCK" → "WTFPL"
 86. "LGPL" → "LGPL-3.0-or-later"
 87. "NASA" → "NASA-1.3"
 88. "NBPL" → "NBPL-1.0"
 89. "OCLC" → "OCLC-2.0"
 90. "ODbL" → "ODbL-1.0"
 91. "OLFL" → "OLFL-1.3"
 92. "PDDL" → "PDDL-1.0"
 93. "RPSL" → "RPSL-1.0"
 94. "SSPL" → "SSPL-1.0"
 95. "UNLI" → "Unlicense"
 96. "Zend" → "Zend-2.0"
 97. "ZLIB" → "Zlib"
 98. "BSD" → "BSD-2-Clause"
 99. "BSL" → "BSL-1.0"
100. "CAL" → "CAL-1.0"
101. "CC0" → "CC0-1.0"
102. "CDL" → "CDL-1.0"
103. "CPL" → "CPL-1.0"
104. "GNU" → "GPL-3.0-or-later"
105. "GPL" → "GPL-3.0-or-later"
106. "IPL" → "IPL-1.0"
107. "MIT" → "MIT"
108. "MPL" → "MPL-2.0"
109. "MVT" → "MVT-1.1"
110. "OGC" → "OGC-1.0"
111. "OPL" → "OPL-1.0"
112. "OSC" → "OSC-1.0"
113. "PSF" → "PSF-2.0"
114. "QPL" → "QPL-1.0"
115. "SPL" → "SPL-1.0"
116. "SUL" → "SUL-1.0"
117. "TPL" → "TPL-1.0"
118. "UCL" → "UCL-1.0"
119. "UPL" → "UPL-1.0"
120. "VSL" → "VSL-1.0"
121. "WTF" → "WTFPL"
122. "X11" → "X11"
```

**Worked correction outcomes (derived):** `MTI` → first transposition-phase valid candidate `MIT`; `terms for CERN-OHL-P` → generated row 14, `CERN-OHL-P-2.0`; `terms for libselinux` → `null` (row 18 does not match the uppercased string and no other row wins). `MIT +NO-FALSE-ATTRIBS` → fallback row 2 `MITNFA`, not shorter `MIT`, after validation/transforms/replacement attempts fail. `Apache` → literal row 46 `Apache-2.0`. `+` exercises an unchecked transformation rather than a null return: stripping terminal plus leaves invalid empty string, as does the `"+" → ""` transposition; that transposition's `validTransformation("")` reaches rule 11 and attempts `.toUpperCase()` on `undefined` (native TypeError; modern message `Cannot read properties of undefined (reading 'toUpperCase')`). These are **correction-library** results, not primary license classification or by themselves the result of `--exclude`.

**F-007 gate:** all table pairs and their comparison/consumption order are explicit. Source runtime collation is the stated portability assumption, not a missing data dependency.

## Dependency Notes

`package.json` supplies **ranges**, not exact pins; the second column below is verbatim. Last column is indexed installed manifest evidence, not an assertion that the source checkout locked a transitive set. Runtime entry `./lib/index.js`; bin `./bin/license-checker`; `preferGlobal:true`; license `BSD-3-Clause`; scripts `changes: github-changes -o davglass -r license-checker`, `contrib: ./scripts/contrib.js`, `pretest: eslint --fix .`, `test: jenkins-mocha ./tests/*.js`, `posttest: nyc check-coverage && nyc report -r lcov -r text -r text-summary`. NYC excludes `**/tests/*.js`, thresholds lines 99, statements 99, functions 100, branches 99; this historical tooling is not a Go requirement.

| Dependency | Declared | Use | Indexed installed |
|---|---|---|---|
| chalk | `^2.4.1` | args capability, policy sentinels, CLI key styling | 2.4.2 |
| debug | `^3.1.0` | init scan/errors and resolver callback logger | 3.2.7 |
| mkdirp | `^0.5.1` | CLI report parent and copy dirs | 0.5.6 |
| nopt | `^4.0.1` | argv, aliases, abbreviations, path conversion | 4.0.3 |
| read-installed | `~4.0.3` | installed npm graph | 4.0.3 |
| semver | `^5.5.0` | no direct runtime import in app; used by graph/manifest implementations | 5.7.3 |
| spdx-correct | `^3.0.0` | exclusion partition and correction | 3.2.0 |
| spdx-expression-parse | `^3.0.0` | classify and passthrough SPDX | 3.0.1 |
| spdx-satisfies | `^4.0.0` | exclusion expressions | 4.0.1 |
| treeify | `^1.1.0` | default tree/summary formatting | 1.1.0 |

Dev declarations (no installed pins established): `camden.jshint=github:cfjedimaster/brackets-jshint`, `detectionizr=*`, `eslint=^4.19.1`, `format-package-json=^0.2.0`, `git-contributors=^0.2.3`, `github-changes=^1.1.2`, `istanbul=^0.4.3`, `jenkins-mocha=^6.0.0`, `locale=^0.1.0`, `queue=^4.4.2`, `request=^2.85.0`, `rimraf=^2.6.2`. Dev manifest doubles as test scan input; `locale` specifically used for license-file-over-URL scenario, `rimraf` cleans copy test, `jenkins-mocha` runs tests, eslint/istanbul run lint/report, contributor/changelog tools maintain metadata. Additional producer manifests indexed include `read-package-json 2.1.2`, `normalize-package-data 2.5.0`, `abbrev 1.1.1`, `spdx-license-ids 3.0.24`, `spdx-exceptions 2.5.0`, `spdx-compare 1.0.0`, `spdx-ranges 2.1.1`. Exact snapshots for source-test package graph and assorted historical tested dev packages are not present in the index.

## Source Test Inventory

Every `it` in indexed `tests/*.js` is listed; assertions are predicates/literals from the test, not invented stronger guarantees. `ROOT = path.join(__dirname,'../')` for JS tests, `ROOT_ABS = path.resolve(ROOT)`. `INIT = checker.init`; helpers `parseAndExclude` and `parseAndFailOn` use `path.join(__dirname, parsePath)`. No fixtures or test installation executed. “root graph” refers to the source repo and its then-installed modules; source test package counts and individual versions are evidence, not properties of every installed graph.

### Executable tests

| File · test name | Inputs and exact assertions | Function / item |
|---|---|---|
| `tests/bin-test.js` · should exit 0 | `spawn('node',[bin],{cwd:ROOT,stdio:'ignore'})`; `assert.equal(code,0)` | bin default F-001/F-010 |
| `tests/failOn-test.js` · should exit 1 if it finds a single license type (MIT) license due to --failOn MIT | same spawn + `['--failOn','MIT']`; `assert.equal(code,1)` | bin/init F-008 |
| same · should exit 1 if it finds forbidden licenses license due to --failOn MIT;ISC | `['--failOn','MIT;ISC']`; `assert.equal(code,1)` | bin/init F-008 |
| same · should give warning about commas if --failOn MIT,ISC is provided | `['--failOn','MIT,ISC']`, `stdio:'pipe'`, collect stderr; `assert.equal(stderr.indexOf('--failOn argument takes semicolons as delimeters instead of commas') >= 0,true)` | bin F-008 |
| `tests/packages-test.js` · should restrict the output to the provided packages | spawnSync root `--json --packages 'readable-stream@1.1.14;y18n@3.2.1'`; `assert.deepEqual(Object.keys(JSON.parse(output.stdout.toString())), restrictedPackages)` i.e. `['readable-stream@1.1.14','y18n@3.2.1']` | bin/init F-007/F-009 |
| same · should exclude provided excludedPackages from the output | `--json --excludePackages 'readable-stream@1.1.14;spdx-satisfies@4.0.0;y18n@3.2.1'`; `assert.ok(!packages.includes(pkg))` for each of those three | bin/init F-007 |
| same · should exclude private packages from the output | `--json --excludePrivatePackages`, cwd `tests/fixtures/privateModule`; `assert.equal(packages.length,0)` | bin/init F-007 |

### Filename unit tests (`tests/license-files-test.js`, F-004)

All assertions are `assert.deepEqual(licenseFiles(input), expected)` unless noted.

| Test name | Exact input → asserted value |
|---|---|
| should export a function | `assert.equal(typeof licenseFiles, 'function')` |
| no files | `[] → []` |
| no license files | `['.gitignore','.travis.yml','TODO'] → []` |
| one license candidate | `['LICENSE','.gitignore','src'] → ['LICENSE']` |
| multiple license candidates detected in the right order | `['COPYING','.gitignore','LICENCE','LICENSE','src','README'] → ['LICENSE','LICENCE','COPYING','README']` |
| extensions have no effect | `['LICENCE.txt','.gitignore','src'] → ['LICENCE.txt']` |
| lower/upper case has no effect | `['LiCeNcE','.gitignore','src'] → ['LiCeNcE']` |
| LICENSE-MIT gets matched | `['LICENSE','.gitignore','LICENSE-MIT','src'] → ['LICENSE','LICENSE-MIT']` |
| only the first LICENSE-* file gets matched | `['license-foobar.txt','.gitignore','LICENSE-MIT'] → ['license-foobar.txt']` |

### Classifier unit tests (`tests/license.js`, F-004)

Inputs below are JS string literals (`\n` is an actual LF at runtime). Each arrow is `assert.equal(license(input),expected)`, or `assert.notEqual` where `≠` shown.

| Test name | Exact input and asserted value |
|---|---|
| should export a function | `assert.equal(typeof license,'function')` |
| undefined check | `undefined → 'Undefined'` |
| MIT check | `'asdf\nasdf\nasdf\nPermission is hereby granted, free of charge, to any' → 'MIT*'` |
| MIT word check | `'asdf\nasdf\nMIT\nasdf\n' → 'MIT*'` |
| Non-MIT word check | `'prefixMIT\n' ≠ 'MIT*'` |
| GPL word check | `'GNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989' → 'GPL-1.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991' → 'GPL-2.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007' → 'GPL-3.0*'` |
| Non-GPL word check | `'preGNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989' ≠ 'GPL-1.0*'`; `'preGNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991' ≠ 'GPL-2.0*'`; `'preGNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007' ≠ 'GPL-3.0*'` |
| LGPL word check | `'GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, June 1991' → 'LGPL-2.0*'`; `'GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, February 1999' → 'LGPL-2.1*'`; `'GNU LESSER GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007' → 'LGPL-3.0*'` |
| BSD check | `'asdf\nRedistribution and use in source and binary forms, with or without\nasdf\n' → 'BSD*'` |
| BSD-Source-Code check | `'asdf\nRedistribution and use of this software in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nasdf\n' → 'BSD-Source-Code*'` |
| BSD word check | `'asdf\nasdf\nBSD\nasdf\n' → 'BSD*'` |
| Non-BSD word check | `'prefixBSD\n' ≠ 'BSD*'` |
| Apache word check | `'asdf\nasdf\nApache License\nasdf\n' → 'Apache*'` |
| Non-Apache word check | `'prefixApache License\n' ≠ 'Apache*'` |
| WTF check | `'DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE' → 'WTFPL*'` |
| WTF word check | `'asdf\nasdf\nWTFPL\nasdf\n' → 'WTFPL*'` |
| Non-WTF word check | `'prefixWTFPL\n' ≠ 'WTFPL*'` |
| ISC check | `'asdfasdf\nThe ISC License\nasdfasdf' → 'ISC*'` |
| Non-ISC word check | `'prefixISC\n' ≠ 'ISC*'` |
| ISC word check | `'asdf\nasdf\nISC\nasdf\n' → 'ISC*'` |
| CC0-1.0 word check | `'The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n' → 'CC0-1.0*'` |
| Public Domain check | `'Public Domain'`, `'public domain'`, `'Public domain'` → `'Public Domain'` each |
| License at URL check | `'http://example.com/foo'` and `'See license at http://example.com/foo'` → `'Custom: http://example.com/foo'`; `'https://example.com/foo' → 'Custom: https://example.com/foo'` |
| License at file check | `'See license in LICENSE.md'`, `'SEE LICENSE IN LICENSE.md'` → `'Custom: LICENSE.md'` each |
| Check for null | `'this is empty, hi' → null` |
| SPDX licenses / should parse a basic SPDX license | `'MIT'`, `'LGPL-2.0'`, `'Apache-2.0'`, `'BSD-2-Clause'` each → input unchanged |
| SPDX licenses / should parse more complicated license expressions | `'(GPL-2.0+ WITH Bison-exception-2.2)'`, `'LGPL-2.0 OR (ISC AND BSD-3-Clause+)'`, `'Apache-2.0 OR ISC OR MIT'` each → input unchanged |

### Main integration and helper tests (`tests/test.js`)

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

In the example `/fixture/` is the Unix `path.join(__dirname,'../')` result with trailing separator, not the `process.cwd()` default. `parseJson` adds the object from `customFormatExample.json` during `init`; it is not part of nopt output. Keep `Infinity` numeric, not a JSON string or null. For **F-001's different TC-001** (`tests/bin-test.js`), spawn explicitly sets root cwd and ignores stdio, passes only the script path to `node`, and does not specify env: child/user argv tail after slot 2 is empty, raw data `{}`, metadata arrays empty, then `parse` produces `{color:K,start:process.cwd(),relativeLicensePath:false,direct:Infinity}`. Neither Node executable selected by PATH, inherited env, nor concrete root location is pinned by that test; its sole assertion remains code `0`. Ignored stdout is not evidence that the CLI emitted no text.

| Group / test name | Input and asserted behavior | Function/item |
|---|---|---|
| should load init | `assert.equal(typeof checker.init,'function')` | init F-005 |
| should load print | `assert.equal(typeof checker.print,'function')` | print F-009 |
| should parse local with unknown / and give us results | INIT root, no `unknown` despite group title; `assert.equal(Object.keys(output).length > 70,true)` and `assert.equal(output['abbrev@1.0.9'].licenses,'ISC')` | init F-005/F-006 |
| same / and convert to CSV | same root output, `asCSV`; line 0 `'"module name","license","repository"'`, line 1 `'"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"'` | asCSV F-009 |
| same / and convert to MarkDown | same root output, `asMarkDown`; line 0 `'[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC'` | asMarkDown F-009 |
| should parse local with unknown and custom format / and give us results | INIT root + format `{'name':'<<Default Name>>','description':'<<Default Description>>','pewpew':'<<Should Never be set>>'}` (no unknown flag); `assert.ok(Object.keys(output).length > 70)`; abbrev `.description` equals `"Like ruby's abbrev module, but in js"` | flatten F-006 |
| same / and convert to CSV | `asCSV(output,format)`; line 0 `'"module name","name","description","pewpew"'`; line 1 `"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"` | asCSV F-009 |
| same / and convert to CSV with component prefix | `asCSV(output,format,"main-module")`; line 0 `'"component","module name","name","description","pewpew"'`; line 1 `"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"` | asCSV F-009 |
| same / and convert to MarkDown | `asMarkDown(output,format)`; line 0 `' - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**'` | asMarkDown F-009 |
| should parse local without unknown / should give us results | INIT root + `unknown:true` (despite group title); `assert.ok(output)` and `assert.ok(Object.keys(output).length > 20)` | init F-007 |
| should parse local with unknown and excludes / should exclude MIT and ISC licensed modules from results | `parseAndExclude('../',"MIT, ISC",result)` (no unknown option); `assert.ok(excluded)` iff no truthy `.licenses === "MIT"` or `"ISC"` | init F-007 |
| should parse local with excludes containing commas / should exclude a license with a comma from the list | start `./fixtures/excludeWithComma`, exclude `"Apache License\\, Version 2.0"`; `assert.ok(excluded)` iff no truthy `.licenses === "Apache License, Version 2.0"` | init F-007 |
| should parse local with BSD excludes / should exclude BSD-3-Clause | start `./fixtures/excludeBSD`, exclude `"BSD"`; `assert.ok(excluded)` iff no truthy `.licenses === "BSD-3-Clause"` | init F-007 |
| should parse local with Public Domain excludes / should exclude Public Domain | start `./fixtures/excludePublicDomain`, exclude `"Public Domain"`; `assert.ok(excluded)` iff no truthy `.licenses === "Public Domain"` | init F-007 |
| should not exclude Custom if not specified in excludes / should exclude Public Domain | actually `./fixtures/custom-license-file`, exclude `"MIT"`; `assert.ok(!excluded)` iff truthy `.licenses === "Custom: MY-LICENSE.md"` exists | init F-007 |
| should exit on given list of onlyAllow licenses / should exit on non MIT and ISC licensed modules from results | stub `process.exit` sets `exitCode` (initialized 0); INIT root `onlyAllow:"MIT; ISC"`; `assert.equal(result.exitCode,1)` | init F-008 |
| should exit on single onlyAllow license / should exit on non ISC licensed modules from results | same stub, `onlyAllow:"ISC"`; exitCode `1` | init F-008 |
| should not exit on complete list / should not exist if list is complete | same stub, root `onlyAllow` exact string shown below; exitCode `0` | init F-008 |
| should exit on given list of failOn licenses / should exit on Apache License, Version 2.0 licensed modules from results | same stub, root `failOn:"Apache License, Version 2.0"`; exitCode `1` | init F-008 |
| should exit on given list of failOn licenses / should exit on MIT and ISC licensed modules from results | same stub, root `failOn:"MIT; ISC"`; exitCode `1` | init F-008 |
| should exit on single failOn license / should exit on ISC licensed modules from results | same stub, root `failOn:"ISC"`; exitCode `1` | init F-008 |
| should parse local and handle private modules / should reconise private modules | INIT `./fixtures/privateModule`, no private flag; `assert.ok(privateModule)` iff a truthy license has `.indexOf("UNLICENSED") >= 0` | init F-007 |
| should treat license file over custom urls / should recognise a custom license at a url | INIT `../node_modules/locale`; first item `.licenses === 'MIT*'` | flatten F-006 |
| should treat URLs as custom licenses / should recognise a custom license at a url | INIT `./fixtures/custom-license-url`; `assert.ok(foundCustomLicense)` iff `.licenses === "Custom: http://example.com/dummy-license"` | flatten F-006 |
| should treat file references as custom licenses / should recognise a custom license in a file | INIT `./fixtures/custom-license-file`; `assert.ok(foundCustomLicense)` iff `.licenses === "Custom: MY-LICENSE.md"` | flatten F-006 |
| error handler / should init without errors | INIT root, `development:true`; `assert.equal(err,null)` | init F-005/F-007 |
| error handler / should init with errors (npm packages not found) | INIT `{start:'C:\\'}`; `assert.ok(util.isError(err))` | init F-005/F-007 |
| should parse with args / should handle undefined | `args.defaults(undefined)` → `result.color == chalk.supportsColor`, `result.start == ROOT_ABS` (`assert.equal`) | setDefaults F-002 |
| same / should handle color undefined | `args.defaults({color:undefined,start:ROOT_ABS})`; same two exact comparisons | setDefaults F-002 |
| same / should handle direct undefined | `args.defaults({direct:undefined,start:ROOT_ABS})`; `assert.equal(result.direct,Infinity)`, `assert.equal(result.start,ROOT_ABS)` | setDefaults F-002 |
| same / should handle direct true | `args.defaults({direct:true,start:ROOT_ABS})`; direct `0`, start `ROOT_ABS` | setDefaults F-002 |
| same / should disable color on json | `args.defaults({color:undefined,start:ROOT_ABS,json:true})`; only assertion `assert.equal(result.start,ROOT_ABS)` | setDefaults F-002 |
| same / should disable color on markdown | same with `markdown:true`; only start asserted | setDefaults F-002 |
| same / should disable color on csv | same with `csv:true`; only start asserted | setDefaults F-002 |
| same / should disable color on summary | same with `summary:true`; only start asserted | setDefaults F-002 |
| custom formats / should create a custom format using customFormat successfully | INIT root with name/description/pewpew format above; for each item `assert.notEqual(d[item].name,undefined)`, same for `.description` and `.pewpew`; `assert.equal(d[item].pewpew,'<<Should Never be set>>')` | flatten F-006 |
| custom formats / should create a custom format using customPath | push argv `--customPath ./customFormatExample.json`, parse, set start root, pop argv, INIT; read example text `assert.notEqual(customFormatContent,undefined)` and `null`; for every record and format key `assert.notEqual(filtered[licenseItem][definedItem],'undefined')` (string literal, not undefined value) | parse/parseJson/flatten F-002/F-003/F-006 |
| should output the module location / as absolute path | INIT root; each `output[key].path.substr(0,ROOT.length) == ROOT` | flatten F-006 |
| should output the location of the license files / as absolute paths | INIT root; for each `dep.licenseFile !== undefined`, prefix of length `ROOT.length` equals `ROOT` | flatten F-006 |
| same / as relative paths when using relativeLicensePath | INIT root with `relativeLicensePath:true`; for each present `.licenseFile`, `assert.notEqual(dep.licenseFile.substr(0,1),"/")` | flatten F-006 |
| handle copytight statement / should output copyright statements when configured in custom format | INIT root `customFormat:{copyright:'',email:false,licenseFile:false,licenseText:false,publisher:false}`; `assert(output.hasOwnProperty('abbrev@1.0.9'),'Check if the expected package still exists.')`; `assert.equal(output['abbrev@1.0.9'].copyright,'Copyright (c) Isaac Z. Schlueter and Contributors')` | flatten F-006 |
| should only list UNKNOWN or guessed licenses successful / so we check if there is no license with a star or UNKNOWN found | INIT root + `onlyunknown:true`; `assert.ok(onlyStarsFound)` iff every record truthy licenses and `.indexOf('UNKNOWN') !== -1` or `.indexOf('*') !== -1` | init F-007 |
| should only list UNKNOWN or guessed licenses with errors (argument missing) / so we check if there is no license with a star or UNKNOWN found | INIT root + `production:true` but not `onlyunknown`; `assert.equal(onlyStarsFound,false)` using same predicate | init F-005/F-007 |
| should export / print a tree | `checker.print([{}])`, stub console.log, `assert.ok(data)` and `assert.ok(data.indexOf('└─') > -1)` | print/asTree F-009 |
| same / a tree | `checker.asTree([{}])`; same two assertions | asTree F-009 |
| same / as csv | `asCSV({foo:{licenses:'MIT',repository:'/path/to/foo'}})`; `assert.ok(data)` and substring `'"foo","MIT","/path/to/foo"'` index > −1 | asCSV F-009 |
| same / as csv with partial data | `asCSV({foo:{}})`; `assert.ok(data)` and substring `'"foo","",""'` index > −1 | asCSV F-009 |
| same / as markdown | `asMarkDown({foo:{licenses:'MIT',repository:'/path/to/foo'}})`; `assert.ok(data)` and substring `'[foo](/path/to/foo) - MIT'` index > −1 | asMarkDown F-009 |
| same / as summary | `asSummary({foo:{licenses:'MIT',repository:'/path/to/foo'}})`; `assert.ok(data)` and substring `'└─'` index > −1 | asSummary F-009 |
| same / as files | `asFiles({foo:{licenses:'MIT',repository:'/path/to/foo',licenseFile:path.join(__dirname,'../LICENSE')},bar:{licenses:'MIT'}},path.join(require('os').tmpdir(),'lc'))`; `assert.equal('foo-LICENSE.txt',files[0])`; rimraf cleanup | asFiles F-010 |
| json parsing / should parse json successfully (File exists + was json) | `parseJson('./tests/config/custom_format_correct.json')`; `assert.notEqual(json,undefined)`, `assert.notEqual(json,null)`, `assert.equal(json.licenseModified,'no')`, `assert.ok(json.licenseText)` | parseJson F-003 |
| json parsing / should parse json with errors (File exists + no json) | `parseJson('./tests/config/custom_format_broken.json')`; `assert.ok(json instanceof Error)` | parseJson F-003 |
| json parsing / should parse json with errors (File not found) | `parseJson('./NotExitingFile.json')`; `assert.ok(json instanceof Error)` | parseJson F-003 |
| json parsing / should parse json with errors (null passed) | `parseJson(null)`; `assert.ok(json instanceof Error)` | parseJson F-003 |

OnlyAllow complete-list input (line shown unbroken; capitalization, separators and duplicates significant):

```text
MIT;ISC;MIT;BSD-3-Clause;BSD;Apache-2.0;BSD-2-Clause;Apache*;BSD*;CC-BY-3.0;Unlicense;CC0-1.0;The MIT License;AFLv2.1,BSD;Public Domain;Custom: http://i.imgur.com/goJdO.png;WTFPL*;Apache License, Version 2.0;WTFPL;(MIT AND CC-BY-3.0);Custom: https://github.com/substack/node-browserify;BSD-3-Clause OR MIT;(WTFPL OR MIT)
```

### Source test fixtures (contents)

**Exact F-003 bytes recovered from indexed `File.source`.** Each entry below is a JSON **string encoding of the file contents**, not the parsed file. Decode that one string to obtain the bytes: `\t` = ASCII tab, `\n` = LF (including final LF), no BOM or CR. All decoded characters are ASCII; byte counts match indexed `size(f.source)`. No later whitespace/brace is implicit.

`tests/config/custom_format_correct.json` — **143 bytes**:

```json
"{\n\t\"name\": \"\",\n\t\"version\": \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\",\n\t\"licenseFile\": \"none\",\n\t\"licenseText\": \"none\",\n\t\"licenseModified\": \"no\"\n}\n"
```

Complete `parseJson` result in insertion order, derived from the bytes (source test only asserts non-nullish, `licenseModified == 'no'`, and truthy `licenseText`):

```json
{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}
```

`tests/config/custom_format_broken.json` — **116 bytes**:

```json
"{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"
```

`customFormatExample.json` — **161 bytes**:

```json
"{\n\t\"name\": \"\",\n\t\"version\": \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\",\n\t\"copyright\": \"\",\n\t\"licenseFile\": \"none\",\n\t\"licenseText\": \"none\",\n\t\"licenseModified\": \"no\"\n}\n"
```

Complete parsed object in insertion order:

```json
{"name":"","version":"","description":"","licenses":"","copyright":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}
```

The missing-file test intentionally names `./NotExitingFile.json` (exact spelling). CodeGraphContext query for paths ending `/NotExitingFile.json` returned no file, and `list_indexed_repositories` confirmed `/workspace` is indexed. This supports the test's explicitly stated missing input; it is not a request to reconstruct or create an absent fixture.

Other source fixtures below are presented as readable content (JSON compacted); the F-003 string encodings above override presentation whitespace for the exact bytes.

```text
tests/fixtures/custom-license-file/package.json
{"name":"custom-license","version":"0.0.0","license":"See License in MY-LICENSE.md"}
tests/fixtures/custom-license-url/package.json
{"name":"custom-license","version":"0.0.0","license":"http://example.com/dummy-license"}
tests/fixtures/excludeBSD/package.json
{"name":"bsd-3-module","version":"0.0.0","licenses":[{"type":"BSD-3-Clause","url":"https://spdx.org/licenses/BSD-3-Clause.html"}]}
tests/fixtures/excludePublicDomain/package.json
{"name":"public-domain-module","version":"0.0.0","licenses":[{"type":"Public Domain","url":"https://spdx.org/licenses/PublicDomain.html"}]}
tests/fixtures/excludeWithComma/package.json
{"name":"invalid-with-comma","version":"0.0.0","licenses":[{"type":"Apache License, Version 2.0","url":"http://www.apache.org/licenses/LICENSE-2.0.html"}]}
tests/fixtures/privateModule/package.json
{"name":"private","version":"0.0.0","private":true}
tests/fixtures/privateModule/README.md
Module README
```

Root `customFormatExample.json` below is the complete fixture. Exact root LICENSE bytes are not indexed; the license copy test only asserts the filename, not its contents. Historical package test evidence is detailed below.

### F-006 historical installation: `locale` and `abbrev@1.0.9`

**Index check.** CodeGraphContext `MATCH (f:File) WHERE toLower(f.path) CONTAINS 'locale' OR toLower(f.path) CONTAINS 'abbrev' RETURN f.path, size(f.source)` found only `/workspace/node_modules/abbrev/README.md` (499 chars), `/workspace/node_modules/abbrev/abbrev.js` (1,763 chars), `/workspace/node_modules/abbrev/package.json` (509 chars). Checked `list_indexed_repositories` after the missing historical results: only `/workspace` is indexed. No `locale` package/version path, no historical `abbrev@1.0.9` package/version path, no `abbrev` license file, and no application-level npm/yarn lockfile appeared in the source File index. The three retrieved `abbrev` files are for **1.1.1**, not a substitute for the old package payload. Indexed manifest facts for 1.1.1: `name:"abbrev"`, `license:"ISC"`, `description:"Like ruby's abbrev module, but in js"`, `author:"Isaac Z. Schlueter <i@izs.me>"`, `repository:"http://github.com/isaacs/abbrev-js"`. Some fields corroborate old **assertions**, but they do not prove the old manifest values or original file contents. Application `package.json` lists dev range `"locale": "^0.1.0"`; it does not establish exact installed version. `CHANGELOG.md` contains a separate historical report “Apparently abbrev is now at version 1.0.5 which caused the unit test to fail.” This corroborates installation-sensitive tests, not the existence or bytes of 1.0.9 in the current index.

**Direct source assertions.** `tests/test.js` lines 313–323 call `checker.init({start:path.join(__dirname,'../node_modules/locale')}, ...)`; no flags beyond `start`; select `var item = output[Object.keys(output)[0]];` and assert `assert.equal(item.licenses, 'MIT*');`. The test's group is `should treat license file over custom urls`, but it does not assert the selected key, that the first item is the root locale package, the raw manifest/license URL, the candidate filename, the file bytes, or which branch produced `'MIT*'`. In particular a guessed MIT string in a manifest or README could also produce `'MIT*'`; the title indicates intended coverage, not the missing input.

`tests/test.js` runs the following historical root invocations (`ROOT = path.join(__dirname,'../')`):

- Lines 19–44, `checker.init({start:ROOT}, ...)` (no `unknown` despite group title): `assert.equal(Object.keys(output).length > 70, true);` and `assert.equal(output['abbrev@1.0.9'].licenses, 'ISC');`. Default CSV first two split lines are exactly `"module name","license","repository"` and `"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"`; default Markdown first split line is exactly `[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC`. Those constrain output repository, not raw repository URL or author/publisher.
- Lines 47–104, same root with `customFormat:{name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}`: `assert.ok(Object.keys(output).length > 70);`, `assert.equal(output['abbrev@1.0.9'].description, 'Like ruby\'s abbrev module, but in js');`. Exact custom CSV header `"module name","name","description","pewpew"` and first data line `"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"`. With `"main-module"` prefix, exact header `"component","module name","name","description","pewpew"` and first data line `"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"`. Custom Markdown asserts just first heading line ` - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**` (leading space).
- Lines 533–548, same root with `customFormat:{copyright:'',email:false,licenseFile:false,licenseText:false,publisher:false}`: `assert(output.hasOwnProperty('abbrev@1.0.9'), 'Check if the expected package still exists.');` and `assert.equal(output['abbrev@1.0.9'].copyright, 'Copyright (c) Isaac Z. Schlueter and Contributors');`. The empty fallback alone cannot produce that statement; possible source is selected first candidate bytes or an already truthy manifest `copyright` string preserved in custom projection. The test does not assert file origin, time, filename, package path, field suppression or preservation of source newlines.

**Supported independent test inputs (derived, synthetic; not recovered historic bytes).** Keep the exact historical assertions above. The following controlled input tests separate the predicates from unknown installation state and test the code path the group titles identify. They are supplemental, not an assertion that the source test installed either fixture. Every file below uses LF including its final newline, no other files:

1. `/f006-locale/package.json`: `{"name":"locale","version":"0.1.0","license":"https://license.example/terms"}` (version chosen as dev-range lower bound only; URL illustrative). `/f006-locale/LICENSE`: `Permission is hereby granted, free of charge, to any`. INIT `{start:'/f006-locale'}`. String license first yields `Custom: https://license.example/terms`; leading `Custom:` qualifies file reclassification; `LICENSE` is regular candidate at index 0 and MIT phrase wins. Only ID `locale@0.1.0` → ordered record `{licenses:"MIT*",path:"/f006-locale",licenseFile:"/f006-locale/LICENSE"}`. Remove the `LICENSE` to isolate the before/after assertion: same record without `licenseFile`, licenses `Custom: https://license.example/terms`. Do not substitute `tests/fixtures/custom-license-url` as proof of the old locale test bytes; that separate indexed fixture has different contents and tests the opposite (surviving URL).
2. `/f006-abbrev` is a directory with no own manifest/index; create `/f006-abbrev/node_modules/abbrev/package.json` with `{"name":"abbrev","version":"1.0.9","license":"ISC","description":"Like ruby's abbrev module, but in js","repository":"git+https://github.com/isaacs/abbrev-js.git"}`. Those synthetic fields are chosen to produce the source assertions, not a reconstruction of the unindexed historical manifest. `/f006-abbrev/node_modules/abbrev/LICENSE` exact escaped bytes: `"Copyright (c) Isaac Z. Schlueter and Contributors\n\nFixture body.\n"` (decode this JSON string). INIT `start:'/f006-abbrev'` and historical copyright custom format; synthetic unnamed root doesn't emit a record, and only `abbrev@1.0.9` remains. `licenseFile:false` does not bypass reading candidate for copyright; contents split at the two LFs, so no trailing period from newline replacement. Ordered record `{licenses:"ISC",repository:"https://github.com/isaacs/abbrev-js",copyright:"Copyright (c) Isaac Z. Schlueter and Contributors",path:"/f006-abbrev/node_modules/abbrev"}`. Without a custom format, `copyright` is absent and `licenseFile` present as `/f006-abbrev/node_modules/abbrev/LICENSE`. With the three-field `name`/`description`/`pewpew` format, the synthetic manifest yields the asserted name, description and missing-key default. To exercise historical `> 70` and first-position assertions *together* without a live installation, additionally create 70 sibling directories `/f006-abbrev/node_modules/m001` through `m070` (inclusive), each with only `package.json` of shape `{"name":"mNNN","version":"1.0.0","license":"ISC"}` using its own directory's actual three digits. The unnamed resolver root is removed, default mode preserves the 71 named packages, and lexical sort places `abbrev@1.0.9` first. The filler choices say nothing about the old graph.

**Decision.** Exact historical bytes are unavailable through the indexed source; no claim to replay the old installed graph byte-for-byte. The predicates are known and the extraction branch is independently testable with the complete controlled inputs above, so F-006 remains ready for specification. Full historical replay would require the original recorded installation or separately provided inputs; it is not an implicit migration gate.

### Untested behaviour

| Item | Code-only behavior not established by named source assertions |
|---|---|
| F-001 | Full help/version stream/exit, early precedence, no args vs positional/unknown, callback error stderr and continuing to render. |
| F-002 | Abbreviations, negation, stop token, `has`, repeated flags, path expansion, no assertion of color outcome despite test names. |
| F-003 | Malformed/missing returned error message, type/null JSON root in continued scan, `customPath` precedence, arbitrary keys. |
| F-004 | Conflicting matches/first rule wins, raw SPDX whitespace preservation, non-string behavior, LICENCE suffix, file URL truncation, only first LF removed. |
| F-005 | Resolver cutoffs, missing required/optional/peers, nested/hoisted dedupe and symbolic links, invalid version and synthetic root, combined production+development. |
| F-006 | All field ordering, license-vs-licenses, many array cases, actual suppressed fields, directory-winning name, notice, custom licenseText transformations, copyright duplicate logic and `*`, publisher/URL/email override, dependencyPath, scans of unusable records. |
| F-007 | Empty pre/post filter distinction, arrays with mixed unknown+excluded, malformed exclusion, scoped ids, unsupported combinations, whitelist superseded by blacklist, private overriding valid SPDX without exclusion. |
| F-008 | Diagnostic exactness except substring warning, both flags, filtering precedes policies, partial-string allow and strict array fail asymmetry. |
| F-009 | Full field/column/line order, escapes, JSON indentation/trailing LF, summary sort/ties, nested tree indentation, custom Markdown continuation. |
| F-010 | Output format/sink priorities, file-vs-console LF, error handling, exact copy content and warning, relative source resolution, ANSI collisions/recoloring when writing copies. |

## Documentation Evidence and Verbatim Samples

Evidence here is documentary, not an override of the executable. In particular guessing can happen on a manifest string, `onlyAllow` does not require full-license equality, `--start` is a directory and `--version` really exits 1. README options block:

```text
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
```

README warning: “As of v17.0.0 the `failOn` and `onlyAllow` arguments take semicolons as delimeters instead of commas. Some license names contain commas and it messed with the parsing” (README wraps after “contain”). README exclusion examples allow SPDX ids, `MIT OR X11` and non-SPDX `Public Domain`. The documented setup and report:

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
│  ├─ repository: https://github.com/isaacs/node-lru-cache
│  └─ licenses: MIT
├─ lru-cache@2.0.4
│  ├─ repository: https://github.com/isaacs/node-lru-cache
│  └─ licenses: MIT
├─ minimatch@0.0.5
│  ├─ repository: https://github.com/isaacs/minimatch
│  └─ licenses: MIT
├─ minimatch@0.2.9
│  ├─ repository: https://github.com/isaacs/minimatch
│  └─ licenses: MIT
├─ sigmund@1.0.0
│  ├─ repository: https://github.com/sigmund/sigmund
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

```shell
license-checker --json > /path/to/licenses.json
license-checker --csv --out /path/to/licenses.csv
license-checker --unknown
license-checker --customPath customFormatExample.json
license-checker --exclude 'MIT, MIT OR X11, BSD, ISC'
license-checker --packages 'react@16.3.0;react-dom@16.3.0;lodash@4.3.1'
license-checker --excludePackages 'internal-1;internal-2'
license-checker --onlyunknown
```

README calls the first CSV column `module_name`; implementation literal is `"module name"`. README lists custom fields `name`, `version`, `description`, `repository`, `publisher`, `email`, `url`, `licenses`, `licenseFile`, `licenseText`, `licenseModified`; users may set defaults. `customFormatExample.json` includes additional `copyright`:

```json
{
	"name": "",
	"version": "",
	"description": "",
	"licenses": "",
	"copyright": "",
	"licenseFile": "none",
	"licenseText": "none",
	"licenseModified": "no"
}
```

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

## Feature Slices

The dispatch index owns sequencing. F-001 is narrowly the **invocation/early-exit contract**, not a synthetic end-to-end feature. F-005/F-006/F-007/F-008 share `init`'s code boundary, not target architecture. Public surfaces exposed upstream are data and behaviors, not an instruction to mirror JavaScript function layout.

| ID | Boundary and main acceptance behaviors | Exposes / upstream |
|---|---|---|
| F-001 Invocation and terminal help/version | `bin/license-checker` top-level before policy validation; command identity, stdout/stderr, help/version ordering and literal output; `tests/bin-test.js` smoke | entrypoint and early-exit contract / none (invocation context first) |
| F-002 Flag parsing and defaults | `lib/args.js`; `tests/test.js` args groups; aliases, unknown flags/positionals, `start`, `direct`, `relativeLicensePath`, forced no color modes | parsed options / F-001 |
| F-003 Custom format loading | `lib/index.js:parseJson` and customPath assignment in `init`; `tests/test.js`; synchronous parser returns value or Error, same chosen config reaches output | chosen format / F-002 |
| F-004 License text and candidate discovery primitives | `lib/license.js`,`lib/license-files.js`; `tests/license.js`, `tests/license-files-test.js`; exact classifier and filename precedence | classifier and candidate sequence / none (spec after option surface by convention) |
| F-005 Installed graph resolution | `lib/index.js:init` resolver setup/callback; `tests/test.js`, `tests/bin-test.js`; dev/depth mapping, real npm logical nodes and errors | graph + resolver diagnostics / F-002 |
| F-006 Package record extraction | `lib/index.js:flatten/include`; `tests/test.js`; recurse/record field provenance including author/repo/license/text/copyright/notice and relative paths | records / F-003, F-004, F-005 |
| F-007 Record selection | `lib/index.js:init` callback's post-flatten exclusion tokenization, sorted normalization/empty check, later SPDX/raw exclusion, restriction/private handling; `tests/test.js`, `tests/packages-test.js`; flag-less private override as separate FR | ordered restricted records and callback error / F-006 |
| F-008 License policy | `bin/license-checker` policy gates and `lib/index.js:init` policy list/parser/loop; `tests/failOn-test.js`, `tests/test.js` | policy termination or pass-through / F-002, F-007 |
| F-009 Report rendering | `lib/index.js:asTree/asSummary/asCSV/asMarkDown/print`, bin report-selection + JSON wrapper; `tests/test.js`, `tests/packages-test.js` | formatted byte string / F-002, F-003, F-007 |
| F-010 Output delivery and scan-error diagnostics | `bin/license-checker` callback, `shouldColorizeOutput`, `lib/index.js:asFiles`; `tests/bin-test.js`,`tests/test.js`; key recolor prior to render, sink priority/missing license, path IO and stderr | process streams/files/exits / F-002, F-007, F-008, F-009 |

## Domain Map

`Parsed options` hold Boolean controls/string lists/native paths and a chosen custom-format value. `Package node` is normalized manifest data plus graph metadata, local package directory, and shared references. `Candidate` is one filename from a precedence bucket (not necessarily a file until lstat). `Package ID` is the concatenated name/version; `record` is an insertion-ordered property bag (license scalar or array, optional path/provenance/custom fields). `Selected report` is an ordered map of eligible notes/records and optional callback error; `sink` is stdout, a text file, or per-license file copies. Separate raw package-license inputs from final output sentinels, and separate npm selection (graph mode) from post-extraction report filters.

## Flow Map

argv/env/CWD → parsed options; custom JSON → selected projection; chosen policy input → trimmed nonempty policy tokens before resolver call. `start`/normalized manifest/filesystem → resolver graph; license text and filenames/paths alongside projection and graph → flatten records → tokenize `exclude` (`match`/`map`, no SPDX yet) → sorted keys and private/default/unknown rewrite → `onlyunknown` → sorted-empty error check → SPDX/raw exclusion application → package restrictions → private exclusion → conditionally run nonempty policy list → callback error plus report. Key colorization precedes renderer and delivery; debug/license warning streams are independent from report delivery. No external service is contacted at runtime by the bounded source flow.

## End-to-End Pipeline

1. CLI boot (F-001), parse raw argv/defaults (F-002); F-001 help/version gates after parsing.
2. CLI preflight policy incompatibility/commas (F-008); init logs scan and reads optional custom format (F-003); construct resolver options (F-005) and policy lists (F-008).
3. Resolve npm package graph (F-005); per-package inference and candidates (F-004) support record extraction (F-006).
4. After flatten, tokenize the exclusion string; then sort, normalize, apply `onlyunknown`, check sorted emptiness, apply SPDX/raw exclusions and restrict (F-007). Enforce only a nonempty selected policy list (F-008); if still running invoke callback with result/error.
5. Callback error diagnostics and ANSI key transformation (F-010), choose and compute report (F-009), choose sink and deliver (F-010). Ordinary completion implicitly status 0.

## Risk Map

- **High — graph identity/depth:** npm graph isn't physical walk; missing and invalid nodes, hoisted aliases, cycles, dev closure, symlinks, root records, prerelease range behavior. Keep manifest normalization and need marking separate.
- **High — finder/policy divergence:** copy regex and `.indexOf` scalar/array semantics; `Undefined`/`UNKNOWN`/`UNLICENSED` distinct; ANSI changes string equality; valid exclusion partition may yield an invalid empty expression.
- **High — byte identity:** object insertion order, custom default overwrite, boxed malformed inputs, JS string coercion, ANSI color scope and copy names, terminal line endings, throw vs return Error, mutable last notice value.
- **High — test environment:** source tests scan old installed versions and assert results dependent on that footprint. Recreate underlying behavior and declared outputs with explicit inputs; no running source or generating source goldens. See fixture availability below.
- **Moderate — filesystem handling:** pattern selection before lstat, relative copy paths resolve from working directory, output writes not transactional, platform-sourced errors must keep code-determined message portions. Non-target OS and runtime stack/invalid-Unicode formatting excluded.

## Open Questions

- Historical test inputs `locale`, root license bytes, and exact old graph with `abbrev@1.0.9` are not indexed. Assertions remain evidence; use them to derive equivalent focused fixtures, not to assume today’s graph is that environment. No active item is blocked by these gaps.
- Node version and OS-native diagnostic wording/order are not pinned in `package.json`. Error type, failing operation and code-generated fragments are captured; exact native phrasing and Error enumerable property order where the runtime produces it (e.g. FS failures with `errno`, `code`, `syscall`, `path`, and custom JSON parse errors) are **uncertain**. Errors remain values in `parseJson`; ordinary `Error('did not specify a path')` has standard `message` as nonenumerable, not an invented JSON default. JSON malformed input errors differ with runtime; do not assume all errors have the same own keys.
- Third-party installed metadata has no lockfile evidence. Exact data tables/edge cases for semver, hosted-git-info, and indirectly used package-normalizer helpers should be taken from indexed package implementations when choosing replacements; observed caller behavior and fixture derivations are recorded above. `nopt` path/home falls back to Node OS APIs via `osenv` (no separate app `HOME` precedence).

## Evidence Pointers

- CGC `MATCH (f:File) … RETURN f.path,size(f.source)`, whole-file read using `ENDS WITH`; `lib/index.js` and `tests/test.js` retrieved in two contiguous pieces. `list_indexed_repositories` identifies `/workspace`.
- `bin/license-checker` invocation/callback/sinks and `lib/args.js` options; `lib/license.js` classifier; `lib/license-files.js` filenames; `lib/index.js` extraction 27–259, init 261–469, render/export 471 onward. CodeGraphContext `find_callees` and `Function`/`CALLS` inventory supplemented by whole bodies for callbacks and unresolved imports.
- `README.md`, `package.json`, `customFormatExample.json` document the source invocation and versions. `CHANGELOG.md` v25.0.0 records the addition/documentation of `--start` and depth; v25.0.1 includes README update. Source implementation determines current contract.
- `tests/bin-test.js`, `tests/failOn-test.js`, `tests/packages-test.js`, `tests/license-files-test.js`, `tests/license.js`, `tests/test.js`; fixture paths in Source Test Inventory.

## Use Cases

- Discover available options/version (F-001/F-002).
- Audit installed licenses from current or supplied directory; select production/development/direct scan (F-002/F-004/F-005/F-006).
- Customize fields, inspect evidence files and focus unknowns (F-003/F-004/F-006/F-007).
- Exclude licenses/packages and check acceptable licenses before report delivery (F-007/F-008).
- Read a tree/summary, export JSON/CSV/Markdown or gather license texts on disk (F-009/F-010).

## App Tasks

Inspect (“what is installed?”); investigate (“where did this license come from?”); restrict (“show only relevant packages and guesses”); enforce (“fail CI on policy violation”); share (“emit a readable, structured or file-based report”). All correspond to the same executable without subcommand dispatch.

## Requirements Task List

| Task | Requirement + evidence |
|---|---|
| R-001 | Command identity and help/version short-circuits, exact diagnostics and status. `bin/license-checker` help/version branches. |
| R-002 | Typed permissive argv and option normalization. `lib/args.js`; nopt/source defaults tests. |
| R-003 | Load/propagate custom format or returned error without inventing user-facing error. `init` and `parseJson`; JSON parsing tests. |
| R-004 | Classify SPDX/text and identify precedence candidates faithfully. Both license helpers and their unit tests. |
| R-005 | Use normalized installed graph semantics, including root, depth, scope, missingness and flags. `init` reader options and read-installed contract. |
| R-006 | Assemble/recurse with ordered fields; preserve declaration, text, URL and author precedence, copyright/notice/path/custom. `flatten` and extraction tests. |
| R-007 | Sort and apply private sentinel override (independent of private exclusion), unknown/onlyunknown, excludes, exact package restrictions and callback error. `init` after flatten + packages tests. |
| R-008 | Validate policy flags and apply exact first-violation semantics after selection. bin and `init` policy branches + failOn and onlyAllow tests. |
| R-009 | Render JSON, default/custom CSV and Markdown, tree/summary with source-specific formatting. bin + `as*` methods and source formatting tests. |
| R-010 | Choose sink, colorize keys under source conditions, copy per-license files or write/print formatted output, surface diagnostics and failures. bin callback/asFiles tests. |

## Feature-to-Task Mapping

F-001→R-001, F-002→R-002, F-003→R-003, F-004→R-004, F-005→R-005, F-006→R-006, F-007→R-007, F-008→R-008, F-009→R-009, F-010→R-010. Test IDs are the verbatim test names in Source Test Inventory. Shared use cases are composed through the End-to-End Pipeline rather than a synthetic dispatch item.
