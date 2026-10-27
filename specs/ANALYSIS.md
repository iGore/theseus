# Source reconstruction — license-checker 25.0.1

## Scope

Source pin (established before reconstruction): `source/` is the clean Git submodule at **`de6e9a42513aa38a58efc6b202ee5281ed61f486`**, dated 2019-01-10, subject `changelog`. `source/package.json:2,5,91-94` identifies npm `license-checker` **25.0.1**, main `./lib/index.js`, executable `./bin/license-checker`. CodeGraphContext (CGC) indexes this repository as `/workspace` (`list_indexed_repositories`), with 30 files, 26 function nodes, no classes, 25 modules (`get_repository_stats`). Local `CGC.md:28,55-62` confirms the mount mapping `/workspace` → `source/`.

Bounded rewrite: this small offline installed-npm-package license auditing application: its complete CLI, callable library helpers, installed dependency graph integration, metadata/file derivation, filtering/policy, five reporting modes, custom formatting, exports and diagnostics. Not the Theseus workflow framework, npm installer, registry client, maintenance scripts (`scripts/`), test runner, remote service, or full npm system. No subcommands. Go is the requested/default target; target design belongs to Architect, not this analysis.

**Method/provenance:** CodeGraphContext was primary for identity, symbol inventory, locating `init`, `parse`, `asCSV`, classifier, and relationship queries. `find_callees(flatten)` returned only six `include` calls; `find_callees(init)` returned none, despite visible source calls. Therefore missing edges are parser/index limitations, not absence of calls. A read-only Cypher function inventory supplemented those standard queries. Exact rules were cross-checked against clean pinned local files. Versioned upstream dependency documentation/source was fetched read-only; no source application, source tests, JS library, npm install, or Node command was executed.

### Existing-work/resume assessment

At inspection, `target/` is physically empty; root Git status contains many **staged deletions** of a previous implementation and its old `target/specs/` artifacts. Do not restore, overwrite, unstage or commit them implicitly. Root `specs/` is untracked; its nine named use-case directories and fixtures directories are empty. The **only existing artifact is `specs/ARCHITECTURE.md`**. It refers to missing `SPECS.md`, nine missing SPECs, missing analysis and fixtures, a prior phase PASS, and a prior user decision “Ohne Byte-Paritätsgarantie.” Those claims are **not established by this session/user request**. Preserve that file; its owning Architect must revalidate it against new specifications and actual user decisions. There is no complete phase to resume. Resume at reconstruction/specification, reusing the stable nine IDs/slugs it mentions to minimize churn. Never treat old target test outputs as source oracles.

## Entry Points

| Interface | Contract | Slice/evidence |
|---|---|---|
| `license-checker [options]` | Node shebang executable; parse → help → version → policy validation → init → render → delivery. No consumed positional argument or stdin. | F-001, `bin/license-checker:1-109` |
| `require('license-checker').init(options, callback)` | Callable async entry; callback `(inputError, restrictedRecords)`; mutates `options.customFormat` for truthy customPath. Does **not** call argument defaults itself. Policy uses process.exit directly. | F-003 coordinator, `lib/index.js:261-469`, README:139-156 |
| library helpers | `print`, `asTree`, `asSummary`, `asCSV`, `asMarkDown`, `parseJson`, `asFiles`; direct classifier and candidate modules, args exports. | Function Inventory |
| `lib/stack.js` | Legacy independently exported `Stack`; no runtime entry imports it. Keep its disposition explicit; not a synthetic user workflow. | F-003 ancillary helper |

## Inputs and Outputs

Inputs: argv (default nopt skips node/script prefixes); cwd; TTY/color environment; an **already installed** project directory (`start`); normalized package descriptors plus resolver annotations; actual installed directories/symlinks; UTF-8 README/license/NOTICE text; ordered custom-format JSON or supplied object; output paths. No application network input, registry fetch, installation, lockfile-driven scan, database, or stdin handler.

Outputs: sorted object keyed `name@version`, record values with conditionally present metadata and string **or array** licenses; callbacks may return data and an error together. CLI chooses JSON/CSV/Markdown/summary/tree, writes stdout or `--out`, or copies original license files with `--files`. Fixed diagnostics go stderr; debug log namespace goes stdout, debug error namespace stderr. Policy stops with 1; help exits 0; **version exits 1**. Callback errors print diagnostics but source does not explicitly set failure status. Fatal synchronous read/parse/type/render/write exceptions can terminate uncaught; don't mistake every error for the callback-error path.

### CLI option inventory

All optional; exact case-sensitive names below, only aliases `-h` and `-v`. Absence remains absent except defaults listed. Boolean nopt options allow negation and false values. String/path parsing and unique abbreviations are nopt-provided, not stdlib flag behavior. No app-level validation of production+development or multiple output mode flags.

| Names | Type | Default / responsibility |
|---|---|---|
| production, development | Boolean | absent; each disables resolver dev; separate flatten predicates may both apply (F-003) |
| json, csv, markdown | Boolean | absent; any truthy disables parsed color; report precedence json > csv > markdown (F-006) |
| csvComponentPrefix | String | absent; truthy adds component column (F-006) |
| out, customPath, files | nopt `path` | absent; resolved against cwd; config F-009, delivery F-007 |
| unknown, onlyunknown | Boolean | absent; guess replacement vs report filtering (F-004/F-005) |
| version (-v), help (-h) | Boolean | absent; early exits F-001 |
| color | Boolean | `chalk.supportsColor` iff undefined; structured flags override false (F-002/F-006) |
| start | String | truthy supplied value or cwd; **not** nopt path type (F-003) |
| relativeLicensePath | Boolean | coerced `!!value`, normally false (F-004) |
| exclude | String | absent; escaped-comma license exclusion (F-005) |
| customFormat | literal `{ }` schema entry | no application JSON decoding of CLI string; callable object supported; malformed CLI behavior delegated nopt (F-009) |
| summary | Boolean | absent; after markdown, before tree; does not disable color (F-006) |
| failOn, onlyAllow | String | absent; semicolon policies, mutually exclusive **CLI only** (F-005) |
| direct | Boolean → number | truthy becomes 0; otherwise Infinity, **each defaults call** (F-002/F-003) |
| packages, excludePackages | String | absent; semicolon exact package keys, no trim (F-005) |
| excludePrivatePackages | Boolean | absent; final private removal (F-005) |

Complete schema emission order in `lib/args.js:9-35`: production, development, json, csv, csvComponentPrefix, markdown, out, unknown, onlyunknown, version, color, start, help, relativeLicensePath, exclude, customPath, customFormat, files, summary, failOn, onlyAllow, direct, packages, excludePackages, excludePrivatePackages. Help is hand-written and omits supported markdown, files, color and customFormat options; do not regenerate it from schema or “fix” spelling. README has a stray quote in summary description and calls first custom column `module_name`; actual header is `"module name"`.

## Function Inventory

Production functions, including nested named transformation callbacks; unnamed iteration callbacks belong to their enclosing function and the exact ordered algorithms below. Paths relative to `source/`.

| Function / location | Role | Owner |
|---|---|---|
| executable top-level `bin/license-checker:9-105` | early exits, policy prechecks, scan callback, mode/destination precedence | F-001 |
| `shouldColorizeOutput`, bin:107-109 | parsed color and no out/structured mode | F-006 |
| `raw`, lib/args.js:41-43 | nopt schema/alias call | F-002 |
| `has`, args:46-57 | raw current argv cooked exact `--a` or `--no-a` presence | F-002 |
| `clean`, args:59-63 | raw then delete argv bookkeeping | F-002 |
| `setDefaults` (export defaults), args:65-86 | ordered mutation/defaults | F-002 |
| `parse`, args:88-91 | clean then defaults | F-002 |
| `flatten`, lib/index.js:27-259 | current-first graph traversal, record derivation, recurse then invalid identity deletion | F-003 traversal / F-004 record |
| `include`, index:56-58 | undefined config or property !== false | F-009 |
| `forEachCallback`, index:96-105 | custom property projection/default | F-009 |
| license-array mapper, index:125-133 | object type/name or unchanged string; unsupported element undefined | F-004 |
| notice predicate, index:155-159 | upper-case basename after extension removal equals NOTICE | F-004 |
| `selectCopyRightStatements`, index:201-205 | exact paragraph prefixes, excludes license boilerplate | F-004 |
| `removeDuplicates`, index:206-208 | removes repeats of first paragraph only | F-004 |
| `init`, index:261-469 | config override, read-installed, sort/normalization, selection, policies, callback | F-003 coordinator |
| `colorizeString`, index:318-321 | bold red sentinel only if parsed color truthy | F-004 |
| `transformBSD`, index:358-360 | legacy BSD expression substitution | F-005 |
| `invert`, index:361 | negated predicate wrapper | F-005 |
| `spdxIsValid`, index:362 | correction(input) === input, **not parser validity** | F-005 |
| `print`, index:471-473 | console.log(asTree) | F-006 |
| `asTree`, index:475-477 | treeify.asTree(sorted,true) | F-006 |
| `asSummary`, index:479-506 | count coerced license keys, descending counts, treeify | F-006 |
| `asCSV`, index:508-562 | default/custom column quoting, optional component, LF join | F-006 |
| `asMarkDown`, index:571-591 | default link row or indented custom fields | F-006 |
| `parseJson`, index:593-608 | nonstring error value or UTF-8 JSON result/error value | F-009 |
| `asFiles`, index:610-627 | mkdirp, byte read/copy, missing warning | F-007 |
| `module.exports` classifier, lib/license.js:22-83 | SPDX validation passthrough, full heuristic chain | F-004 |
| `module.exports` candidates, lib/license-files.js:14-29 | one candidate per ordered regex group | F-004 |
| `Stack`, lib/stack.js:6-11; prototype `add` 14-27, returned callback 20-26; `test` 29-34; `done` 36-40 | indexed result/error aggregator, callback when finished >= total, no runtime imports | F-003 ancillary |

Tests: all describe/it/before callbacks in `tests/{bin-test,failOn-test,packages-test,license,license-files-test,test}.js` are evidence, not migrated runtime commands. Named test helpers `parseAndExclude` test.js:125, `parseAndFailOn`:215, mocked `process.exit`:218 and console `log`:613 support policy/assertion testing. CGC misses Stack prototype methods and bin function in inventory; direct source confirms them. Maintenance `scripts/` is explicitly excluded.

## Input-Field Inventory

Descriptors below are **resolver output**, not necessarily raw package.json. read-installed uses read-package-json which can normalize raw string authors/repositories, optional dependencies, readmes and many arbitrary fields. This boundary is a major parity risk: don't silently assume raw JSON === json passed to flatten. Column overrides include all application assignments; resolver contracts are below.

**Unconditional** below means **no dedicated CLI/env/config control for that replacement**, not absence of data triggers or shared `include` gates. Every source anchor in this inventory is relative to `source/`; `index` means `lib/index.js`.

| Input field/source | Default flow → output | Conditional overrides / controls | Coverage |
|---|---|---|---|
| json.name, json.version | concatenated key even if missing | duplicate key skips whole subtree (index:45); after descendants, falsy name/version deletes current record (255-257); custom format may also project strings | test.js:33, package tests; invalid/dedup path no dedicated test |
| json.private | truthy adds private:true before custom stage | **unconditional data-triggered** final private record licenses=`UNLICENSED` (324-325), independent of excludePrivatePackages/unknown flag. Custom projection can overwrite private with a string/default, affecting that test | test.js:291-310 under private fixture; packages-test:37-44 only tests removal |
| json.repository (object.url string) | sequential URL replacements → repository (index:60-68) | custom keys can overwrite normalized repository if json.repository is a string, or default when falsy (95-105); false suppresses include-aware write (56-58,60) | no dedicated URL-normalizer test; CSV test.js:39 asserts normalized result |
| json.url object.web | output url, potentially undefined (index:70-75) | **unconditional** author.url replacement when author is object, url truthy and include(url) (76,84-85); custom projection may overwrite after author (95-105) | no focused override test |
| json.author object.name/email/url | publisher/email/url if truthy (index:76-86) | false suppresses include-aware write (56-58,78-85); strings normalized upstream or ignored by flatten if still strings (76); custom format can overwrite fields after author (95-105); **unconditional** author URL precedence under shared include gate (84-85) | no focused test |
| json.path | output path if string/truthy (index:108-110); file root (114-118,151-163) and unknown dependencyPath (90-92) | **unconditional** actual-path replacement of earlier projected path (95-110), gated by include(path), truthy string path; relativeLicensePath changes file/notice paths only via basePath (307,178,230), not path/dependencyPath | test.js:480-531 |
| json.license, json.licenses | **unconditional** truthy license precedence over licenses (index:112); string/object classifier, arrays raw mapper (122-148) | readme only when no truthy metadata (139-140); **unconditional** eligible regular-file classification overrides falsy, containing UNKNOWN, or prefix Custom: (166-172), no include(licenses) gate; **unconditional** private override last regardless of metadata (324-325) | license.js tests; test.js:313-366 |
| json.readme | heuristic when no license metadata (index:139-140) | **unconditional** disk `README.md` replaces absent or containing case-insensitive `no readme data found` if path/file exists; mutates json (114-119), even with truthy license metadata, independent of any flag or include gate | no focused disk-readme override test |
| json.dependencies | traversal in Object.keys order (index:234-253) | shared key skipped (239-240); production prunes extraneous subtree; development prunes required nonroot subtree; neither flag means no prune (49-51) | test.js:368-386,582-606 weak coverage; no dedicated logical tree |
| json.extraneous, json.root | resolver-controlled prune predicates (index:49-51) | no application overwrite; custom fields can output them only when strings/default branch allows (95-105) | no focused test |
| arbitrary json[item] named by customFormat | if include and truthy string: copy exact string; truthy nonstring: **do nothing**; falsy: format default (index:95-105) | configured projection may overwrite existing derived fields (100,103); later **unconditional** path/license replacements under their data/include gates (108-148,166-172,324-329), first-candidate file fields under include/config gates (174-220), and **unconditional** NOTICE replacement (226-231) can overwrite projected values | test.js:429-478; no focused truthy-nonstring test |
| customPath (CLI/callable) | truthy path parsed and **replaces** direct customFormat (index:264-265) | dedicated customPath control; parseJson returns errors **as values**, not callback errors; any valid JSON value accepted, no schema validation (593-608) | test.js:450-475,690-716 |
| customFormat ordered keys/default values | include gate (index:56-58) and arbitrary projection (95-105); also CSV/Markdown columns (508-591) | **only strict false** suppresses include-aware writes, but false keys **remain renderer columns** (519-530,540-545,575-581); **unconditional** licenses/private/noticeFile assignments ignore include gate (28,37-39,122-148,166-172,226-231,324-329); licenses:false cannot suppress initialized/final licenses | test.js:533-553 suppresses selected fields; no exhaustive coverage |
| directory entry names and lstat | candidate/NOTICE selection (index:151-166,226-231; lib/license-files.js:14-29) | candidate winner index=0 before lstat; if first candidate is directory/symlink, later regular file will not get licenseFile/text/copyright (166,174-220); candidate type detection can still run (168-171). **Unconditional** last regular NOTICE replacement (226-231); noticeFile ignores include(false) | license-files-test all; no focused directory/symlink/notice test |
| license file UTF-8 content | classify fallback, attach path (index:166-179) | customFormat truthy includes licenseText/copyright by default unless false (181-220); CSV original args sanitizes text (186-190); copyright rule below (198-219); **unconditional** eligible regular-file classification replaces Custom URL/file sentinel under license-value predicate, without flag/include gate (168-171); index-0 file/text/copyright may replace projected defaults under shared include/config gates (174-220), no dedicated replacement control | test.js:313-323,533-553; classifier tests |
| export input record.licenseFile | existsSync relative to **cwd**, read raw bytes | not rebased to start even when relativeLicensePath set; output name from full key, unsanitized | test.js:669-685 only normal path |
| cwd | start fallback, typed path resolution, relative export reads | no chdir in application | test.js:389-425 |
| DEBUG, DEBUG_* | dependency namespace/decoration controls | log stdout override, error default stderr; see contracts | README:158-175; no full stream oracle |
| FORCE_COLOR, TERM, TTY, process argv | dependency color support | args.color defaults support, structured flags parsed color=false; global chalk enabling still independent of parsed color | args source, chalk docs; no ANSI golden |

No app-level rc or env config file. nopt may use HOME for typed path `~/` expansion; debug recognizes DEBUG_HIDE_DATE/COLORS/DEPTH/SHOW_HIDDEN and generic DEBUG_* inspect options; these are **dependency inputs**, not evidence of app-specific env reads.

Other no-dedicated-control replacements are likewise **unconditional within their shared gates**: configured arbitrary projection over earlier fields (index:95-105); single-element license-array collapse (143-147); index-0 licenseFile over a projected value if include(licenseFile) (174-179); index-0 licenseText/copyright over projected values if their include gates and truthy customFormat permit, with copyright additionally requiring qualifying paragraphs (181-220); falsy licenses→UNKNOWN (328-329). These labels do not remove the customFormat control itself, candidate regular-file/index constraints, or the separate `unknown`-flag replacement (331-338).

## Value-Transformation Tables

Rules are ordered, first matching branch except explicitly sequential assignments. Exact classifier/candidate/argument source is included below. This section distinguishes `Undefined` (classifier missing input), `null` (classifier no match), `UNKNOWN` (record default/falsy), and `UNLICENSED` (private final override). They are never interchangeable.

### F-002 — parser and defaults

`raw(args)` calls nopt(known,shorts,args || process.argv), default slice 2. `has(a)` reparses **current process.argv**, scans cooked tokens for exactly `--`+a or `--no-`+a. `clean` deletes only argv. Defaults in order: undefined object → clean(); color===undefined → chalk.supportsColor; any json/markdown/csv truthy → color=false; start=start||cwd; relativeLicensePath=!!value; direct truthy → 0 else Infinity. No summary override. Repeated defaults transforms direct 0 → Infinity. No automatic defaults inside init.

### F-004 — complete classifier (verbatim source)

Source `lib/license.js:1-83` (algorithm transcription, comments/blank lines omitted); regexes, order, first-newline-only removal, passthrough and fallback are authoritative:

```javascript
var spdxExpressionParse = require('spdx-expression-parse');
var MIT_LICENSE = /ermission is hereby granted, free of charge, to any/;
var BSD_LICENSE = /edistribution and use in source and binary forms, with or withou/;
var BSD_SOURCE_CODE_LICENSE = /edistribution and use of this software in source and binary forms, with or withou/;
var WTFPL_LICENSE = /DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE/;
var ISC_LICENSE = /The ISC License/;
var MIT = /\bMIT\b/;
var BSD = /\bBSD\b/;
var ISC = /\bISC\b/;
var GPL = /\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i;
var LGPL = /(?:LESSER|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i;
var APACHE = /\bApache License\b/;
var WTFPL = /\bWTFPL\b/;
var CC0_1_0 = /The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission./i;
var PUBLIC_DOMAIN = /[Pp]ublic [Dd]omain/;
var IS_URL = /(https?:\/\/[-a-zA-Z0-9\/.]*)/;
var IS_FILE_REFERENCE = /SEE LICENSE IN (.*)/i;
module.exports = function(str) {
    var match, version;
    try {
        spdxExpressionParse(str || '');
        return str;
    } catch (error) {
        // nothing
    }
    if (str) {
        str = str.replace('\n', '');
    }
    if (typeof str === 'undefined' || !str) {
        return 'Undefined';
    } else if (ISC_LICENSE.test(str)) {
        return 'ISC*';
    } else if (MIT_LICENSE.test(str)) {
        return 'MIT*';
    } else if (BSD_LICENSE.test(str)) {
        return 'BSD*';
    } else if (BSD_SOURCE_CODE_LICENSE.test(str)) {
        return 'BSD-Source-Code*';
    } else if (WTFPL_LICENSE.test(str)) {
        return 'WTFPL*';
    } else if (ISC.test(str)) {
        return 'ISC*';
    } else if (MIT.test(str)) {
        return 'MIT*';
    } else if (BSD.test(str)) {
        return 'BSD*';
    } else if (WTFPL.test(str)) {
        return 'WTFPL*';
    } else if (APACHE.test(str)) {
        return 'Apache*';
    } else if (CC0_1_0.test(str)) {
        return 'CC0-1.0*';
    } else if(GPL.test(str)) {
        match = GPL.exec(str);
        version = match[1];
        if(version.length === 1) {
            version = version + '.0';
        }
        return 'GPL-'+version+'*';
    } else if(LGPL.test(str)) {
        match = LGPL.exec(str);
        version = match[1];
        if(version.length === 1) {
            version = version + '.0';
        }
        return 'LGPL-'+version+'*';
    } else if(PUBLIC_DOMAIN.test(str)) {
        return 'Public Domain';
    } else {
        match = IS_URL.exec(str) || IS_FILE_REFERENCE.exec(str);
        if(match) {
            return 'Custom: ' + match[1];
        } else {
            return null;
        }
    }
};
```

Unlike some prior migration mistakes, unmatched text is **null, not raw input**. Valid SPDX returns the **entire unchanged original input**, not a normalized expression. Truthy nonstring inputs can throw on `.replace`; do not silently stringify them. GPL captures everything until comma, then only length==1 adds `.0`; no trim or numeric-version restriction.

### F-004 — candidate file ordering (complete)

`BASENAMES_PRECEDENCE = [/^LICENSE$/, /^LICENSE\-\w+$/, /^LICENCE$/, /^LICENCE\-\w+$/, /^COPYING$/, /^README$/]`. For each regex **in this order**, scan supplied dirFiles **in their order**, remove extname from basename and uppercase; append **first** match in that group, then ignore later matching entries for that group. No candidate = `[]`. Not a global lexical sort, not all LICENSE-* entries, not a recursive walk. NOTICE uses separate uppercase basename without extension equals `'NOTICE'`; regular files only; last matching file overwrites noticeFile.

### F-004/F-009 — exact record derivation sequence

1. Initialize `{licenses:'UNKNOWN'}`; truthy json.private adds `private:true`. Key=json.name+'@'+json.version. Already seen key → return shared data, no recursion. Production && extraneous OR development && !extraneous && !root → return data, no children. Insert current record before derive.
2. `include(p)` is `customFormat===undefined || customFormat[p] !== false`. Repository only object with string url; sequential **first-occurrence string** replacements: `'git+ssh://git@'`→`'git://'`; `'git+https://github.com'`→`'https://github.com'`; `'git://github.com'`→`'https://github.com'`; `'git@github.com:'`→`'https://github.com/'`; trailing `/\.git$/`→`''`. No extra lowercase, URL validation or canonicalization. json.url truthy object gives `.web`; author truthy object gives name→publisher, email→email, url→url, guarded by include and field truthiness. Author url overwrites prior url.
3. unknown truthy adds dependencyPath=json.path even if undefined. For truthy customFormat: iterate its Object.keys. If include(item) && json[item] truthy, copy only if string, otherwise do nothing (not default). Else if include(item), assign format[item] default unchanged (can be nonstring). Reassignments preserve existing key insertion position. Then include(path) && json.path truthy string assigns actual path, overriding a custom path default.
4. `licenseData=json.license || json.licenses || undefined`. Before classification, if path and (no readme OR readme.toLowerCase contains `no readme data found`), read existing path/README.md UTF-8 into json.readme. Truthy licenseData array length>0 maps each object to type||name, each string unchanged, all other elements undefined; no classifier on array members. Else truthy object with type||name → classifier of that; else string → classifier; unsupported truthy metadata leaves initial UNKNOWN (empty array is object without type/name). Only **no truthy metadata** permits classifier(readme), assigning if result truthy; classifier(undefined) yields truthy `'Undefined'`. Single-element license arrays collapse to element; multi/empty remain arrays.
5. If path exists, readdirSync (source order supplied by runtime), candidates above and NOTICE list. For each candidate index, lstat regular-file required (symlinks excluded). If licenses falsy OR `.indexOf('UNKNOWN')>-1` OR `.indexOf('Custom:')===0`, UTF-8 read/classify content and replace licenses (including null). For arrays indexOf is **exact member** search, not substring. On **candidate index 0 only**, include(licenseFile) assigns absolute path or path.relative(basePath,file). This is not “first regular file”.
6. On candidate index 0 only, if include(licenseText) and customFormat truthy, ensure content read. `_args && !_args.csv` → content.trim(); otherwise replace every `"` with `'`, replace `/\r?\n|\r/g` with a single space, trim. Thus a **callable invocation without _args follows sanitized branch**, while scan passes its original options.
7. On candidate index 0 only, if include(copyright) and customFormat truthy: content.replace(/\r\n/g,'\n').split('\n\n'); keep paragraphs where `value.startsWith('opyright',1)` AND NOT startsWith('opyright notice',1) AND NOT startsWith('opyright and related rights',1). Keep index 0 or value !== list[0] (not all-duplicate elimination). If nonempty set copyright=first.replace(/\n/g,'. ').trim(); if >1 append `'*'`. Position-1 check accepts any first character, not just C/c; leading spaces prevent match.
8. For every regular NOTICE, assign noticeFile (relative when basePath) **without include gate**. Recurse ordered json.dependencies, skipping an already present child name@version. Then if missing/falsy current name/version delete its record (children remain).
9. In init sort collected keys via Object.keys(data).sort(). For each: truthy record.private→bold-red-if-color `UNLICENSED` **even with known license, no flag**; falsy licenses→bold-red-if-color `UNKNOWN`; unknown flag && licenses!==`UNKNOWN` && licenses.indexOf('*')>-1→bold-red-if-color `UNKNOWN`. Again array indexOf differs from string substring. onlyunknown applied next by F-005.

### F-005 — complete filter/policy ordering

Source `index.js:277-467`. Prepare lists **before resolver invocation**: both empty; if onlyAllow truthy choose it/allow list, then if failOn truthy choose it/fail list, so callable both specified uses **failOn**, unlike CLI conflict. Split chosen string on `';'`, trim each, append nonempty (277-296). Resolve, then flatten (298-309); **prepare exclusion tokens next (313-315), before lexical sort, final normalization, onlyunknown and empty check (323-355)**. Token preparation is distinct from later SPDX partition/exclusion (357-402).

0. After flatten returns, prepare exclude tokenizer verbatim (313-315):

```javascript
exclude = options.exclude && options.exclude.match(/([^\\\][^,]|\\,)+/g).map(function(license) {
    return license.replace(/\\,/g, ',').replace(/^\s+|\s+$/g, '');
});
```

Falsy options.exclude short-circuits preparation. Truthy input with no regex matches makes `.match` return null, so `.map` throws **here**, before normalization, onlyunknown or creation of the empty-selection error, even if data is empty. A truthy nonstring callable exclude can throw on `.match` at the same point. Flatten's own read/type/classifier failures happen earlier and prevent tokenization. None is caught or returned through callback; no report is rendered. Exact exception/stack bytes remain B-001/B-002. No “normal CSV split” replacement.

1. Enumerate Object.keys(data).sort(), apply private/falsy/unknown normalization (F-004 step 9), then onlyunknown **per record in that same loop** (323-351): keep record if licenses.indexOf('*')>-1 OR licenses.indexOf('UNKNOWN')>-1; else omit. With flag absent retain all. If resulting sorted object empty, replace incoming resolver error with `new Error('No packages found in this path..')` (353-355) **before** SPDX partition/exclusion and further filters. No analogous empty-after-filter error. A normalization/onlyunknown type failure can occur after successful tokenization but before this check, and also bypasses callback.
2. If exclude truthy, prepare SPDX partitions (357-366): `transformBSD(spdx)` exact `'BSD'`→`'(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)'`, else passthrough. `spdxIsValid(spdx)` is `spdxCorrect(spdx) === spdx`. Partition transformed exclusions by this predicate and inverse. `spdxExcluder='( '+valid.join(' OR ')+' )'`, including empty `(  )` possibility. Correction may throw **after** the empty error has been assigned; that uncaught failure still prevents callback delivery of the error. This partition step runs even when sorted is empty.
3. If exclude truthy, visit sorted records. Falsy licenses keep. Otherwise `licenses=[].concat(licenses)`, licenseMatch=false. For each: containing `'UNKNOWN'` immediately inserts retained record, and skips correction; otherwise containing `'*'` **anywhere** removes the **last character** (`substring(0,length-1)`, not necessarily a star). Exact BSD substitution as above. If invalid exclusion exact-match license → licenseMatch=true; else if spdxCorrect(license) truthy AND spdxSatisfies(spdxCorrect(license),spdxExcluder) → true. After loop if !licenseMatch retain. Prior UNKNOWN insertion is not undone by another matched array member. No exception catch around correction/satisfaction. Without exclude, filtered=sorted.
4. restricted=filtered. Truthy packages→new object selected by exact membership in packages.split(';'), iterate filtered order. Truthy excludePackages→**another new object built from filtered, not restricted**, so blacklist replaces whitelist effect. No trim on either list. excludePrivatePackages then deletes truthy private from restricted (iterating filtered keys).
5. Visit restricted order. failOn list nonempty: `.indexOf(restricted[item].licenses)>-1` tests strict array-list membership: strings match exact, a license array is not equal to a policy string. Print `Found license defined by the --failOn flag: "`+licenses+`". Exiting.` and process.exit(1).
6. onlyAllow list nonempty: good=false; each k: if licenses.indexOf(k)===-1 && !good then false, else true; once good true stays true. This means **substring any allowed term for string**, exact member for array, not SPDX satisfaction and not all-term match. If !good print `Package "`+item+`" is licensed under "`+licenses+`" which is not permitted by the --onlyAllow flag. Exiting.` then exit(1).
7. Surviving err goes debugError and inputError=err; callback(inputError,restricted). Uncaught failures before this point are not callback errors.

### F-006 — rendering algorithms (complete application rules)

Key coloring eligibility: `args.color && !args.out && !(args.csv || args.json || args.markdown)` (files and summary do not disable). Snapshot Object.keys(json), each key split('@'), coloredKey=chalk.blue(parts[0])+chalk.dim('@')+chalk.green(parts[1]); assign json[coloredKey]=json[key], **delete json[key] even if coloredKey === key**. Scoped key splits incorrectly (`@scope/name@v` loses true version); do not fix. Global chalk disabled but parsed color true can lead to same-key deletion. Styling of sentinel values in init is separate from key coloring eligibility.

First truthy mode: json→`JSON.stringify(json,null,2)+'\n'`; csv→asCSV; markdown→asMarkDown+'\n'; summary→asSummary; otherwise asTree. `print` console.log(asTree) independently.

asTree→treeify.asTree(sorted,true), default hideFunctions undefined. asSummary: visit record keys in existing order, for truthy licenses use JS property coercion as licenseCountObj key (array→comma joined); increment. Convert Object.keys(licenseCountObj) to `{license,count}` array in that order; `.sort((a,b)=>b.count-a.count)` (tie order relies on JS runtime sort stability, not guaranteed by pinned Node version); insert in sortedLicenseCountObj in sorted order; treeify.asTree(...,true). Integer-like object keys still enumerate numeric-first by JS rules.

asCSV: text array begins header. Nonempty truthy customFormat → optional `"component"`, then `"module name"`, then each format key `"`+key+`"` in Object.keys order **including false-valued keys**. Otherwise optional component plus `"module name","license","repository"`. For each existing record order: optional `"`+prefix+`"`; `"`+key+`"`; custom each `"`+module[item]+`"` (undefined→literal `undefined`, arrays comma stringify, null→`null`), OR default licenses||'' and repository||'' quoted. Join columns by `,`, rows by LF; **no CSV escaping** of quotes/newlines at renderer stage. Default implementation pushes an array as a single lineArr entry; Array.toString produces same comma-separated triple. No terminal LF in return.

asMarkDown: nonempty truthy format → for each record push `' - **['+key+']('+repository+')**'`, then each format key `'    - '+item+': '+value`; default `'['+key+']('+repository+') - '+licenses`. Join LF, **no escaping, no terminal LF**; missing repository renders `undefined`. Empty records return ''. CLI adds LF for markdown, stdout wrapper adds another.

### F-007/F-008/F-009 — delivery, diagnostics and configuration

Formatting always happens first, **even --files**. files truthy wins over out truthy wins stdout. files: mkdirp.sync(outDir) even empty map; each record licenseFile truthy && existsSync→read Buffer, outFileName=moduleName+`-LICENSE.txt`; path.join(outDir,outFileName), mkdirp dirname, write original Buffer with utf8 argument (bytes preserved). Scoped keys create nested directories; unsanitized paths can escape destination. Missing file warns `no license file found for: `+key and continues. Relative licenseFile resolves cwd, not scan root. out: mkdirp dirname then write raw formatted UTF-8 string; stdout: console.log(formattedOutput), one additional LF. No rollback.

parseJson: nonstring→new Error(`did not specify a path`); else try UTF-8 read and JSON.parse, return parsed **any type**; catch→return error object. init truthy customPath overwrites direct customFormat even with this error; no immediate throw/check. include(null,p) can throw; Error value has no ordinary enumerable custom keys but truthy config still enables file-text derivation. Don't silently convert malformed configuration to `{}` or fatal parse error.

CLI early help emits `license-checker@25.0.1` with console.error, then exact usage array at bin:19-44 joined LF plus **second argument** `'\n'` to console.error (adds separating space and its own LF); exit 0. version stderr `25.0.1\n`, exit **1**. Both flags: help wins. CLI conflict exact `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.` stderr then 1. Else comma in selected arg warns exact `Warning: As of v17 the --`+argName+` argument takes semicolons as delimeters instead of commas (some license names can contain commas)` and continues. Callback err emits stderr `Found error\n` then console.error(err) (Node-specific inspection/stack); still color/render/deliver. Debug scanning at init start uses `debugLog('scanning %s',options.start)`; options.log for resolver same namespace.

## Output Field Contract

### Package record and provenance

Field insertion order (not sorted property names): **licenses** initialized first; **private** if truthy input; **repository** if included/valid object.url; **url** from json.url.web if object, even undefined; **publisher**, **email**, then **url** from author (overwrites at existing position or inserts here); **dependencyPath** iff unknown; arbitrary custom keys in Object.keys(format) order, possibly overwriting earlier keys without moving them; **path** if included/string; license reassignment never moves licenses; **licenseFile**, **licenseText**, **copyright** from index-0 candidate under conditions above; **noticeFile** last. A custom field can insert any of the later fields early; therefore no universal hardcoded field list/order is valid. licenses:false does not remove initialized licenses. noticeFile:false does not suppress notice assignment. No unconditional defaults for missing author/repository/publisher/email/url; absent fields remain absent unless projected. Undefined-valued object fields omitted by JSON but can print `undefined` in CSV/Markdown/tree.

Sentinel table:

| Literal/value | Producing branch |
|---|---|
| `UNKNOWN` | record initializer; init falsy licenses; unknown flag replaces starred licenses |
| `UNLICENSED` | init truthy private, **regardless of unknown flag** |
| `Undefined` | classifier absent/falsy after failed SPDX validation; can arise from absent readme |
| `null` | classifier no heuristic/custom match, subsequently normalized to UNKNOWN in scan |
| `Custom: ` + capture | first URL capture, else SEE LICENSE IN capture |
| `none`, `no`, empty string | only example JSON defaults supplied by caller, not intrinsic global defaults |
| `undefined` text | JS coercion of absent projected/rendered fields; not a JSON sentinel |

Top-level records sorted JS lexical UTF-16 key order **after** traversal/dedup. Restrictions preserve sorted iteration order; key coloring mutates order and can collide/delete. Summary groups/coerces licenses, descending count, runtime-dependent ties. CSV custom field order comes from format, not record; JSON/tree record field order comes from mutation sequence. JS Object.keys enumerates canonical integer indices first; Go map iteration is not equivalent.

### Whitespace / encoding / output channels

| Mode | Helper/raw file | CLI stdout |
|---|---|---|
| JSON | JSON.stringify, two spaces, LF + one terminal LF in CLI formatted string | same plus **one console LF**, so two trailing LFs |
| CSV | quoted strings and commas, LF between rows, **no terminal LF** | raw + one LF |
| Markdown | helper LF joins/no terminal LF; CLI adds one LF for --out | CLI string + console LF = two trailing LFs |
| Tree, summary | treeify appends LF per line; empty result '' | additional console LF; normally two trailing LFs |
| --files | original license bytes unchanged | no report stdout (debug may still write); warnings stderr |

Node fs UTF-8 text decoding vs raw export buffers must remain distinct. No CRLF conversion except specified licenseText/copyright algorithms. Error formatting, ANSI support, summary tie order and full tree/dependency output are not authenticated by committed runtime captures; see Gaps, not a byte parity promise.

## Feature Slices

IDs and slugs retained from existing architecture only for naming continuity, not acceptance of its claims. “ready” means enough static evidence for a Spec-Writer to specify the functionality and explicit open gaps. It does **not** mean an authenticated full-stream oracle or release parity is ready.

| ID / slug | Spec-ready responsibility and acceptance focus | Inputs/outputs, dependencies, side effects, questions |
|---|---|---|
| F-001 `cli-invocation-help-version` | Invocation, exact help/version status, ordered early checks, callable surface discoverability | argv→early stderr/exit or compose stages; no deps; fixed help golden stream not captured B-001 |
| F-002 `argument-parsing-defaults` | all 25 schema keys, aliases, raw/has/clean/defaults, nopt grammar and path typing | argv/cwd/support→presence-sensitive options; upstream F-001; dependency pin/grammar B-002 |
| F-003 `installed-dependency-graph` | init coordinator, normalized logical graph, prod/dev/direct, dedup/prune/order, invalid identity, legacy Stack disposition | start/options→ordered nodes/records+callback error; upstream F-002; composition consumes other slices; filesystem reads; B-002 resolver/normalizer pin |
| F-004 `license-metadata-file-derivation` | exact classifier/candidates, all fields and unconditional overrides, final sentinel pass | normalized node/text/config→record; upstream F-002,F-003; config seam F-009; reads files/mutates readme; override oracles missing B-001 |
| F-005 `filtering-license-policy` | onlyunknown, empty-before-filter, exclusions/SPDX, whitelist-replacing blacklist, private removal, distinct policies | sorted normalized records/options→restricted or terminate; upstream F-002,F-003,F-004; source process exit/diagnostics; B-002 SPDX tables |
| F-006 `report-rendering-color` | five modes, all helpers, order/coercion/line endings, key coloring mutation quirks | restricted records/format→string/mutated records; upstream F-002,F-004,F-005; F-009 config seam; B-001 full matrix gaps |
| F-007 `output-files-license-export` | files>out>stdout, raw formatting/newline vs stdout, byte exports/scopes/missing files | formatted string/records→stdout or files; upstream F-006; writes/mkdir/warns; relative export path quirk required |
| F-008 `diagnostics-debug-errors` | fixed diagnostics, namespace streams/env, callback vs fatal/policy paths | errors/options/env→streams/status; upstream F-001,F-003,F-005,F-007; dynamic inspection unpinned B-002 |
| F-009 `custom-format-configuration` | error-as-value parseJson, path override, strict-false include, arbitrary defaults/order/type handling | file/object→effective format; upstream F-002; integration producers F-004/F-006 consume config; no need to wait for them to write spec |

Spec fanout may run all nine concurrently with this common analysis as dependency context. Dependency IDs express input-contract ordering, not a cyclic implementation task schedule. F-003 orchestration composes F-004/F-005/F-009 implementations later; F-004 consumes graph contract, not full coordinator. F-009 source shared semantics must appear consistently in derivation/render specs.

## Domain Map

InstalledProject → normalized logical PackageNode (shared refs, root/extraneous/link/path annotations) → traversal record keyed name@version → sorted/final-normalized RecordSet → filtered/policy-approved RecordSet → formatted report → destination/export. License is a string, array, null/intermediate undefined, not a scalar enum. CustomFormat is an ordered key/default-value bag and include gate, not a whitelist of allowed properties. CallbackError coexists with records; terminal policy/fatal error is a separate outcome.

## Flow Map

`bin → args.parse → raw(nopt) → clean → defaults → early CLI branches → checker.init → debug scan → config path replacement → policy lists → read-installed → flatten(current metadata/files → children → delete invalid identity) → exclude tokenizer preparation (313-315; uncaught malformed-input failure here) → lexical sort → per-key private/falsy/unknown normalization then onlyunknown → empty check (353-355) → SPDX exclusion partitions → exclude records → packages → excludePackages (from filtered) → excludePrivatePackages → failOn/onlyAllow → debug callback error → callback → stderr callback diagnostic → key mutation → first format → first destination`.

## End-to-End Pipeline

Architectural composition order, **not an extra functionality item**:
1. F-002 argv/defaults; F-001 help then version.
2. F-005/F-008 CLI conflict/warning.
3. F-003 init debug; F-009 config load/override and F-005 policy preparation.
4. F-003 installed logical graph resolution/traversal; F-004/F-009 metadata and files at each node.
5. F-005 exclusion token preparation **before** F-003 sort; F-004 final normalization and F-005 onlyunknown per key; F-005 empty error then SPDX partition/exclusion, package selection and policy. Uncaught tokenizer failure precedes normalization/empty handling and bypasses callback.
6. F-008 error debug/callback/ordinary diagnostics.
7. F-006 key mutation then first report format.
8. F-007 files > out > stdout delivery; errors may terminate at any synchronous IO boundary.

## Dependency Notes

Manifest has **ranges, no committed lockfile**, no node_modules. Source commit is pinned; resolved dependencies and Node runtime are **not**. Versioned references below use manifest lower-bound versions as documentary examples only, not recovered installed provenance. Avoid claiming full historical reproducibility.

| Package/range (`package.json:59-69`) | Where used / responsibility | Risk |
|---|---|---|
| chalk ^2.4.1 | args support; index sentinel style; bin key style | support env/platform + enabled state affects data mutation |
| debug ^3.1.0 | index namespaces; resolver log forwarded | decoration/timestamps/streams |
| mkdirp ^0.5.1 | bin out and index export dirs | permissions/error behavior |
| nopt ^4.0.1 | lib/args typed parse/abbrev/unknown/bookkeeping | not just Go flag parsing |
| read-installed ~4.0.3 | index init resolver | **logical**, not physical graph; transitive normalization |
| semver ^5.5.0 | declared but no direct application require | resolver uses its own transitive semver range; don't assume same resolved version |
| spdx-correct ^3.0.0 | index exclusion identity partition/correction | full ordered correction tables and license IDs |
| spdx-expression-parse ^3.0.0 | license classifier | strict validity/passthrough + transitive ID/exception tables |
| spdx-satisfies ^4.0.0 | index exclusion satisfaction | standardized expression/range/exception semantics |
| treeify ^1.1.0 | tree and summary helpers | Unicode indentation, order, null/arrays/LF/circulars |

Node builtins fs/path/console/JSON/process control IO/typing/enumeration/serialization; unpinned Node affects sort ties, error stack and decoding. Dev deps support tests/lint/coverage/maintenance only: jenkins-mocha, eslint (pretest runs **--fix**), istanbul; package posttest references nyc but no direct declared nyc dep. Others (queue/request/rimraf etc.) are not runtime rewrite features. Source test scripts were not run, especially pretest mutates source.

## Source-Dependency Contracts

All following examples are **copied documentation/static source expectations**, never locally executed. URLs are versioned and read-only retrieval succeeded 2026-10-26. Not installed dependency proof. No undocumented current-library behavior is asserted as historical fact.

### read-installed (~4.0.3), read-package-json and normalization

Docs `https://unpkg.com/read-installed@4.0.3/README.md`: folder, optional `{dev:false,log:fn,depth:2}`, callback `(er,data)` tree; depth default Infinity, dev false. Application overrides dev true unless production/development, depth options.direct, log debugLog. Source `https://unpkg.com/read-installed@4.0.3/read-installed.js` gives a worked **logical graph**: root has foo and asdf; foo declares bar,baz,asdf with nested installed bar,baz; foo.dependencies.asdf points to root.dependencies.asdf; bar.dependencies.baz points to foo.dependencies.baz. Unmet deps stay strings, extraneous true, invalid true, peerInvalid true annotations; graph has circular parent refs.

Exact relied-on 4.0.3 source rules: opts shallow copied; nonnumber depth Infinity then Math.max(0,depth); nonfunction log no-op; bool dev; per-call realpathSeen/findUnmetSeen. Concurrent scoped node_modules readdir (ignore errors, dot names), read-package-json (root read error ignored and synthetic root), lstat+realpath; errors in next return callback(null,[]). Synthetic root creates dependency ANY sentinel per installed name. Name mismatch invalid; save `_dependencies` copy; ANY required→actual version; valid loose semver req incompatible→invalid; default extraneous=true; path=existing path||folder; realPath, link, parent only if nonlink; cache before recursion; depth property. For each installed child, if **parent depth>limit**, dependencies={} and returns parent as callback child; else recursive read using obj.dependencies[pkg] (computed dev rv local is not passed). InstalledData replaces/appends dependencies[dep.realName]. Remove optional deps only where remaining dependency is string. Inheritance first findUnmet on children then recurse objects then current. Resolve string deps using findDep(current then ancestors, object edge or realName self, stop at link); mismatched loose range logs `unmet dependency` and target.invalid=true; found object replaces string. Peers root→own children, others→ancestor deps stopping links; missing peer adds string, version mismatch target.peerInvalid=true. Set root=true. Unmark root extraneous then recursively required `_dependencies` plus root/link dev if opts.dev plus peers. findDep searches current deps, self, ancestors. Module-global `riSeen` persists between calls in this version (unlike per-call findUnmetSeen); whether to retain this memory leak is a target design decision, not silently corrected evidence.

`read-installed` uses `read-package-json`, `readdir-scoped-modules`, semver, graceful-fs/slide etc. Transitive versions unresolved. read-package-json normalizes authors/repositories/readmes/declarations; arbitrary custom field projection makes every preserved normalizer field observable. **Gap B-002:** exact historical transitive normalizer behavior/version/metadata ordering has not been recovered; raw package JSON parsing does not satisfy this contract. Architect must select and disclose a pinned compatibility profile or obtain provenance. Re-derivation risk: **standardized-and-deep**.

### nopt (^4.0.1)

Docs `https://unpkg.com/nopt@4.0.1/README.md`: accepts schema, shorts, argv, slice (default2); returns typed options plus argv.remain/original/cooked. Known Boolean accepts `--flag`, `--no-flag`, `--flag false`; path resolves cwd; unique abbreviations supported; `--` stops parsing; unknowns allowed, value supplied using equals; unknown true/false/null interpreted as equivalents; invalid known values warn stderr/remove (invalidHandler not set here). Worked docs: `--foo "blerp" --no-flag` → `{foo:"blerp",flag:false}`; `--blatzk -fp` → blatzk:true plus short flag/pick; `--blatzk=1000 -fp` → blatzk:1000; `--baz b/a/z` → baz:`/Users/isaacs/b/a/z`. This analysis **does not endorse old architecture's unknown-next-token override**, which differs from these docs. No current user approved that difference. Type defaults known schema above. Re-derivation risk **moderate** including abbreviations/coercion/unknowns; full-stream warning oracle missing.

### spdx-expression-parse (^3.0.0)

Docs `https://unpkg.com/spdx-expression-parse@3.0.0/README.md`: input SPDX expression string; output AST or throw invalid. `parse('BSD-2-Clause')→{license:'BSD-2-Clause'}`; `parse('Apache 2')` throws. `(LGPL-2.1 OR BSD-3-Clause AND MIT)` → OR with left LGPL, right AND(BSD,MIT), so AND binds tighter. `LGPL-2.1+` yields `{license:'LGPL-2.1',plus:true}`; WITH exception yields exception property. IDs include spdx-license-ids and deprecated list; standardized exceptions from spdx-exceptions. Application ignores AST, uses successful parse as unchanged string passthrough and catches failure before heuristics. Transitive ID versions unknown. Re-derivation risk **standardized-and-deep**.

### spdx-correct (^3.0.0)

Docs `https://unpkg.com/spdx-correct@3.0.0/README.md`: `correct('mit')→'MIT'`, `correct('Apache 2')→'Apache-2.0'`, `correct('No idea what license')→null`. Application requires **identity** partition (`correct(x)===x`) before expression construction, not “correctable”. Calls correction twice in satisfaction branch; does not catch library throws. Full library transformation/transposition/upgrade/last-resort tables are not vendored in source, so do not invent a subset mapping. Documentary examples are insufficient for full historical correction semantics; pin/reference/port complete selected library algorithm at architecture/implementation, with B-002 disclosed. Risk **standardized-and-deep**.

### spdx-satisfies (^4.0.0)

Docs `https://unpkg.com/spdx-satisfies@4.0.0/README.md`: accepts two expression strings; returns bool for satisfaction, parser failures may throw. Verbatim doc examples: `('MIT','MIT')→true`; `('MIT','(ISC OR MIT)')→true`; `('GPL-3.0','(ISC OR MIT)')→false`; `('GPL-3.0','GPL-2.0+')→true`; `('GPL-1.0+','GPL-2.0+')→true`; `('GPL-1.0','GPL-2.0+')→false`; `('GPL-2.0','GPL-2.0+ WITH Bison-exception-2.2')→false`; `('GPL-3.0 WITH Bison-exception-2.2','GPL-2.0+ WITH Bison-exception-2.2')→true`; `('(MIT AND GPL-2.0)','(ISC OR GPL-2.0)')→false`. These demonstrate why substring policy and SPDX exclusion must remain separate. Transitive compare/range tables unresolved. Risk **standardized-and-deep**.

### treeify (^1.1.0)

Docs `https://unpkg.com/treeify@1.1.0/README.md`, source `.../treeify.js`: `asTree(obj,showValues,hideFunctions):String`, own enumerable keys in source order, arrays treated as objects, primitive value after `': '`, null object no printed value, ancestor identity circular marker `' (circular ref.)'`. Empty key prefix `'──┐'` after branch glyph; nonempty `'─ '`. Root `'.'` not emitted; nested ancestors add `(last?' ':'│')+'  '` excluding root; branch glyph last `└` else `├`. Each output line appends **LF**; empty object returns ''. Full rule source confirms no generic lexical key sort. Worked README: `{apples:'gala',oranges:'mandarin'}`, showValues true → `├─ apples: gala` then `└─ oranges: mandarin` (source adds LF each line). Output snippet is documentation, not captured stream. Risk **moderate** (includes null/circular/coercion and blank keys).

### chalk (^2.4.1)

Docs `https://unpkg.com/chalk@2.4.1/README.md`: chain styles on string(s), later styles win conflicts; multiple arguments space-separated; detected enabled/level0 disables color; supportsColor controlled by terminal, `--color`/`--no-color`, FORCE_COLOR=1/0 overrides support checks. Worked docs: chalk.green('Hello %s') with console.log(...,'Sindre') → `'Hello Sindre'` (styled if enabled); new chalk.constructor({enabled:false}) disables. Application relies on blue/dim/green and bold.red; exact ANSI/platform reset bytes not authenticated by this README example, missing B-001/B-002. Global support vs parsed option distinct. Risk **moderate**.

### debug (^3.1.0)

Docs `https://unpkg.com/debug@3.1.0/README.md`: namespace function decorating console.error, enabled by DEBUG comma/space selectors, wildcards, `-` exclusions. Example DEBUG=`*,-connect:*` enables other namespaces but not connect. Exact documented override `log.log=console.log.bind(console); log('goes to stdout')` writes stdout while error('still goes to stderr!') writes stderr. `%s` formats scan start; non-TTY date decoration, TTY colors/elapsed times and DEBUG_* inspection env controls. No fixed decoration bytes available from app source tests. Risk **moderate**; timestamps/Node inspection must be explicitly normalized or marked compatible, not falsely byte-identical.

### mkdirp (^0.5.1), builtins, semver

Docs `https://unpkg.com/mkdirp@0.5.1/readme.markdown`: mkdirp.sync(dir,opts) creates necessary dirs; default `0777 & (~process.umask())`, returns first directory made (unused here); existing dir no-op. Doc example mkdirp('/tmp/foo/bar/baz',callback) → path exists and callback prints `pow!`; app uses synchronous counterpart. IO errors must propagate; risk **trivial/moderate** native-error text.

Node builtins: `JSON.stringify` with null,2 controls omission of undefined object values, null in arrays, escaping and insertion order; console.log adds LF, console.error inspect Error; path.relative base same returns '' rather than Go '.', lstat.isFile excludes symlink while existsSync follows stat. These are source call contracts; no pinned Node version/doc golden. License exports preserve Buffer bytes. Semver app declaration unused directly; resolver validRange(req,true)/satisfies(ver,req,true) loose contracts require full npm ranges (not string compare), source comment states URL/tag invalid ranges presumed valid. Risk deep for semver and dynamic JSON/coercion; exact malformed/Unicode/runtime behavior remains B-002.

## Golden Output Snippets and Matrix

**No live system was run. No committed complete stdout/stderr/exit matrix is present in the pinned source.** README examples and asserted source test strings below are legitimate **static oracle fragments**, NOT executed observations and NOT complete JSON/tree/summary/color/file streams. Physical fixture files in `specs/fixtures/recorded/` retain this limited provenance. Byte-level fragment checks may use them; fabricating complete expected streams from Go/the analysis and relabeling them source goldens is prohibited.

### G-001 — committed README illustrative guessed-license tree

From source README.md:64-66, verbatim block body (README storage LF, stream ending unknown):

```text
└─ debug@2.0.0
   ├─ repository: https://github.com/visionmedia/debug
   └─ licenses: MIT*
```

README:25-56 is an older larger illustrative tree with repository before licenses for many entries, unlike current code initializer order. Do **not** treat that historical illustration as current field order proof.

### G-002 — CSV default asserted lines

Source tests/test.js:38-39 asserts split('\n')[0] and [1], not complete stream:

```text
"module name","license","repository"
"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"
```

### G-003 — custom CSV asserted lines

Source tests/test.js:71-79, format key order name,description,pewpew:

```text
"module name","name","description","pewpew"
"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"
```

### G-004 — component custom CSV asserted lines

Source tests/test.js:89-91, prefix `main-module`:

```text
"component","module name","name","description","pewpew"
"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"
```

### G-005 — Markdown asserted first lines

Default tests/test.js:43:

```text
[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC
```

Custom tests/test.js:103:

```text
 - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**
```

### G-006 — missing fields and classifier sentinels

tests/test.js:638-645 asserts renderer substring `"foo","",""` for `{foo:{}}`; it does not assert a whole CLI scan with missing author/repository. `tests/license.js:11` asserts classifier(undefined) → `Undefined`; :150-153 asserts unrecognized text→null. :29-56 GPL/LGPL, :104-121 ISC/CC0 and :155-177 SPDX expression literals copied as test data in fixture. These give value oracles, not stdout or private-record JSON oracle. Private test.js:305 asserts licenses contains `UNLICENSED`; no complete expected record. No file-only text fixture exists; tests reading locale/abbrev require dependencies absent from this checkout.

### Required acceptance matrix and oracle coverage

| Mode/axis | Existing committed evidence | Gap |
|---|---|---|
| tree/default + guessed | G-001 historical doc; test.js:622 marker assertion | current complete field/stream order, stdout/file endings |
| JSON | packages-test parses JSON keys; source stringify call | **no byte golden**, all flag combinations |
| CSV default/custom/component | G-002..004 asserted lines; partial fields G-006 | complete stdout/file stream, default component, embedded quotes/newlines/types |
| Markdown default/custom | G-005 first lines; simple foo substring test.js:655 | full custom body/stream and absent repo |
| summary | test.js:658-666 only tree marker | counts, ties, array license coercion, LF |
| unknown, onlyunknown, private | value/predicate assertions test.js:291-310,555-605 | cross every mode, colors, complete records |
| prod/dev/direct, start, relative paths | weak prod/dev and path prefix assertions | logical graph fixture, dedup/hoist/link/depth cross modes |
| packages/excludePackages/excludePrivate | packages-test key assertions | combined flags replacement quirk/full streams |
| exclusion/policy | test.js:125-289 predicates, failOn-test exit and warning substring | malformed SPDX/exclude empty/multi-license/color paths |
| customFormat false/default/nonstring/error | test.js custom assertions; parseJson error tests | full field order, false columns, null/error shapes |
| licenseText/copyright/NOTICE | copyright single value test.js:547 | byte-sanitized text, duplicate paragraphs, first candidate directory |
| color/help/version/debug/errors | literal source and README debug illustration only | complete stderr/stdout/status/ANSI/decorations |
| files/out | export file name assertion test.js:684 | byte fixture, relative cwd, scoped names, IO failures |

**Superseding decision (2026-10-26):** user explicitly approved source-code-derived test fixtures **without guaranteed byte parity** (`SPECS.md`, Superseding user decision). Earlier strict-parity blocker statements are historical and superseded. **B-001 is waived as an authenticated-parity gate, not resolved provenance:** no original execution/capture exists. The selected acceptance baseline is `static-compat-v1`, described in `fixtures/source-derived/README.md` and its manifest. Builder must compare actual target bytes with the committed static expected bytes, not regenerate expectations from target output. Source installation/execution remains forbidden; final live differential remains manual/out-of-flow. No full historical parity or phase PASS is claimed.

### Data-triggered override probe requirements (static; not executed)

P-001 private:true + license:'MIT' → final UNLICENSED; also unknown false/true. P-002 url.web A + author.url B → B. P-003 readme `ERROR: No README data found!` + disk README containing MIT text → disk readme mutation and MIT*. P-004 license URL Custom + regular LICENSE with ISC text → ISC* and attached path. P-005 format path:'fake' with real json.path → real path; format licenses:false still produces licenses. P-006 format noticeFile:false + regular NOTICE → noticeFile written; format private:'yes' on absent private → final UNLICENSED. Static fixture definitions are in `specs/fixtures/probes/override-probes.json`; `<ROOT>` is a test harness substitution for a temp directory, not a normalization of observed output. These are **source-derived probe designs**, not observed outputs. Each belongs as explicit F-004/F-009 requirements, not buried under similarly named CLI flags. Their missing runtime captures remain in B-001. Tests may construct normalized-node and installed-directory inputs separately; normalized seam alone does not prove resolver parity.

#### Complete unconditional-override coverage audit (static design, not runtime verification)

| Inventory assignment/replacement | Probe(s) | Source anchor (`source/lib/index.js`) | Owner requirement mapping |
|---|---|---|---|
| private record → UNLICENSED, regardless of unknown flag/include | P-001, P-006 | 37-39,324-325 | F-004 FR-014 |
| author.url over earlier url.web | P-002 | 70-85 | F-004 field inventory / F-009 projection interface |
| disk README replaces missing/sentinel readme | P-003 | 114-119 | F-004 readme derivation |
| eligible file classification over falsy/UNKNOWN/Custom licenses | P-004 (Custom trigger) | 166-172 | F-004 file derivation |
| actual path reassigns after projection; licenses:false cannot suppress derivation | P-005 | 95-112,122-148 | F-004 FR-003/FR-005 |
| NOTICE overwrites projection even with noticeFile:false | P-006 | 95-105,226-231 | F-004 NOTICE derivation |
| truthy license wins over simultaneous licenses | P-007 | 112,122-138 | F-004 FR-005 |
| custom projection overwrites earlier derived field | P-008 (publisher default over author.name) | 76-79,95-105 | F-004 FR-003 |
| one-element license array collapses to element | P-009, P-013 | 124-133,143-147 | F-004 FR-005 |
| regular index-0 licenseFile overwrites projected licenseFile | P-010 | 95-105,151-179 | F-004 FR-009 |
| regular index-0 licenseText overwrites projected licenseText | P-011 | 95-105,174-190 | F-004 FR-010 |
| qualifying index-0 copyright overwrites projected copyright | P-012 | 95-105,174,193-220 | F-004 FR-011 |
| final falsy licenses → UNKNOWN | P-013 | 324-329 | F-004 FR-014 (FR-005 produces falsy value) |

P-007..013 retain the established P-001..006 IDs. Their JSON includes exact inputs, options, regular-file trees, source anchors, and branch reachability. Every explicitly identified unconditional inventory override maps to static probe(s). The new `fixtures/source-derived/cases/P-001` through `P-013` additionally materialize input trees, ordered complete post-normalization records and five-mode expected report/stdout/stderr bytes. These remain **NOT observed output**. B-001 authenticated evidence remains absent but its gate is expressly waived; B-002 uses the declared compatibility profile below, not recovered runtime provenance.

Reachability details: P-008 leaves `json.publisher` absent so default projection really replaces author-derived publisher (a truthy nonstring would do nothing). P-010..012 supply one regular LICENSE candidate only, truthy customFormat and non-false target keys; known MIT bypasses classification but not index-0 fields. P-011 passes original noncsv options through `_args` to select trim rather than sanitization. P-013 uses truthy `[""]`, which avoids readme fallback, maps/collapses to `""`, with an empty directory and no private/unknown override, actually reaching final falsy normalization; absent metadata alone would retain initialized UNKNOWN instead. P-005 establishes path reassignment order/value, not a change from literal `fake`: projection already copies truthy string `json.path` rather than its default. New P-008 is the explicit value-changing projection proof. Inputs are normalized resolver-output seam designs, not assertions that raw package.json survives read-package-json unchanged; upstream normalization remains B-002 evidence work.

## Risk Map

| Risk | Invariant / failure path | Severity / disposition |
|---|---|---|
| B-001 missing authenticated source goldens | no authorized source execution; static expected bytes now committed | high parity limitation explicitly waived by user; not a compatibility-progress blocker or resolved provenance |
| B-002 unresolved historical dependencies/Node | pin source ≠ pin resolver/SPDX/normalizer/runtime | high; selected static-compat-v1 replaces historic identity as acceptance baseline; historic identity remains unknown |
| raw-directory graph substitution | hoisted/shared/cyclic/logical deps vs physical dirs; extraneous drives prune | high; must implement selected resolver contract |
| approximate license/SPDX | branch order/output sentinel/validation/correction identity | high; complete rules/data required, no representative subset |
| output order/typing | initialized licenses first, custom overrides, undefined/null/string-vs-array | high; ordered model, byte tests where actual oracle exists |
| unconditional overrides | all inventory replacements mapped in coverage audit above | high; explicit requirements/static probes P-001..013; no observed goldens |
| same-key coloring delete | global support disabled but args.color truthy, scoped split/collisions | high retained quirk; don't accidentally fix |
| filter quirks | excludePackages discards whitelist; array indexOf exact; prefilter empty callback error | high; preserve source order |
| IO exception + callback mismatch | flatten called despite read err; nil/bad graph can fail before callback; parseJson error-as-value | high; distinguish error categories and target-compatible decision |
| path export security | relative cwd read and unsanitized scoped/path keys | high security/parity tension; any hardening is explicit difference, not silent fix |
| old architecture stale approvals | missing specs and user decision; staged deletions user-owned | high; preserve, require owner revalidation |
| graph incomplete callers | empty init edge set contradicts source | medium; source verified, no dead-code inference from graph alone |
| legacy Stack | direct path import possible, no app caller | low scope decision; record retained/excluded boundary explicitly |

## Open Questions

1. **B-001 (explicitly waived authenticated-parity limitation):** authenticated captures remain unavailable. User has now authorized generated source-derived fixtures without byte-parity guarantee. This does not permit source execution, relabel fixtures, or imply phase PASS. No further user answer is needed to proceed under static compatibility acceptance.
2. **B-002 (documented compatibility-baseline decision):** no historic Node/dependency pin exists. Select `static-compat-v1`: POSIX paths, no TTY/color/debug by default, stable first-appearance summary ties, source application rules plus the explicitly versioned documentary dependency contracts above. Those lower-bound versions are contract references, **not a recovered executable dependency lock**; transitive normalizer/SPDX tables and runtime-specific error/decorations remain compatible, not identical. Architect must make implementation package/table choices explicit without claiming historical provenance.
3. Should undocumented direct-path legacy Stack remain an accessible Go helper, or explicitly out-of-scope? Core CLI/main callable API are in scope regardless.
4. Security hardening of unsanitized export names would change behavior. No approval to change that behavior has been received.
5. Existing architecture must be owned/revalidated by Architect; its claimed previous phase completion and unknown-option discrepancy must not silently govern the new rewrite.

## Evidence Pointers

- Source pin/status: read-only `git -C source rev-parse HEAD`, `git -C source status --short`, `git -C source log -1`; no changes. Parent git status showed staged deletions/user modifications, left untouched.
- E-001 `source/package.json:2-5,59-100`: identity, manifest versions/ranges, entry points/build metadata. `git -C source ls-files '*lock*'` empty.
- E-002 `source/bin/license-checker:17-109`: help/version, preflight, callback error, key coloring, mode/delivery precedence.
- E-003 `source/lib/args.js:9-98`: complete schema/default/parser exports.
- E-004 `source/lib/index.js:27-259`: record and graph traversal; :261-469 init/filter/policy; :471-627 output/config/export helpers.
- E-005 `source/lib/license.js:1-83`, `source/lib/license-files.js:3-29`: complete ordered transforms, transcribed above.
- E-006 `source/tests/license.js:10-177`, `license-files-test.js:10-85`: static value/candidate oracles.
- E-007 `source/tests/test.js:36-104,291-365,389-553,609-716`: static output fragments, overrides, paths/config/export tests; `packages-test.js`, `failOn-test.js`, `bin-test.js`: key/policy/status assertions.
- E-008 `source/README.md:22-67,69-180`, `customFormatExample.json`: illustrative outputs, documented interface/options/env and config defaults.
- CGC commands: list_indexed_repositories `/workspace`; get_repository_stats; find_code init/parse/asCSV; analyze_code_relationships find_callees flatten/init; read-only Cypher `MATCH (f:Function) RETURN f.name AS name, f.path AS path, f.line_number AS line, f.end_line AS end ORDER BY path,line` (26 nodes).
- Dependency documentation/source URLs and worked examples are individually named in Source-Dependency Contracts; no dependency execution.

## Use Cases

| Use case | User goal / app task | Feature mapping |
|---|---|---|
| UC-01 | invoke/help/version, choose args and scan root | F-001,F-002 |
| UC-02 | audit already-installed root, direct/all, production/development packages | F-003,F-004 |
| UC-03 | understand exact/guessed/custom/private/missing license and metadata provenance | F-004,F-009 |
| UC-04 | restrict packages/licenses, fail CI on forbidden/not-allowed licenses | F-005,F-008 |
| UC-05 | view tree, JSON, CSV, Markdown or usage summary with custom fields/color | F-006,F-009 |
| UC-06 | save report or export original per-package license files | F-007 |
| UC-07 | diagnose scan problems/debug streams; use callable scans/helpers | F-003,F-008,all relevant helpers |

## App Tasks

T-01 discover/invoke; T-02 parse/preserve options/defaults; T-03 resolve/traverse installed logical project; T-04 derive normalized metadata/license/files; T-05 select/enforce license policy; T-06 render ordered five-mode reports; T-07 deliver reports/byte exports; T-08 diagnose without corrupting report channels; T-09 load/project ordered custom config. These map one-to-one to F-001..009 and cover UC-01..007; not implementation plans.

## Requirements Task List

| Requirement task | Required behavior/evidence | Owner |
|---|---|---|
| R-001 | fixed manual help/version statuses and ordering, callable entry boundaries E-001/002 | F-001 / T-01 |
| R-002 | complete 25-key grammar/schema, aliases, raw/has/clean/defaults exactly E-003; nopt docs unknown-value contract | F-002 / T-02 |
| R-003 | selected logical graph with normalized descriptors/hoist/link/peer/optional/depth/extraneous; preserve traversal dedup/prune/deletion E-004 + resolver contract | F-003 / T-03 |
| R-004 | full classifier/candidates and metadata/file sequence E-004/005/006, sentinels/arrays/P-001..013, unconditional coverage audit | F-004 / T-04 |
| R-005 | ordered filters, SPDX exclusion vs substring allowance, CLI conflict vs callable priority, prefilter empty error E-002/004/007 | F-005 / T-05 |
| R-006 | exact five-mode format/order/strings/newlines, helper APIs, styling key mutation E-002/004, G-001..006 | F-006 / T-06 |
| R-007 | formatting-before-delivery, files>out>stdout, raw file bytes, missing warnings/path quirks E-002/004/007 | F-007 / T-07 |
| R-008 | fixed diagnostics, error categories/debug env channels, no invented failure status on callback error E-002/004/008 | F-008 / T-08 |
| R-009 | parseJson any-shape/error-as-value, customPath priority, strict false/projection/type/order E-003/004/007 | F-009 / T-09 |
| R-010 | source-derived compatibility fixtures and byte tests against static expectations; no fake runtime captures; authenticated-parity waiver and B-002 profile explicit | all / Orchestrator gate |
| R-011 | no source execution/installation; docs under specs, Go only target; preserve staged deletions/old architecture | all / repository guidance |

## Feature-to-Task Mapping

F-001→R-001/T-01/UC-01; F-002→R-002/T-02/UC-01; F-003→R-003/T-03/UC-02,07; F-004→R-004/T-04/UC-02,03; F-005→R-005/T-05/UC-04; F-006→R-006/T-06/UC-05; F-007→R-007/T-07/UC-06; F-008→R-008/T-08/UC-04,07; F-009→R-009/T-09/UC-03,05. R-010/011 apply to every slice.

## Conformance Matrix

| Surface | Intended goal | Current evidence classification |
|---|---|---|
| application ordered rules/fixed literals/classifier | identical where specified | static source/tests, not runtime-verified |
| CSV/Markdown asserted fragments G-002..006 | identical at assertion scope only | committed expected strings; not complete stream goldens |
| README tree | illustrative only | documentation, not current schema oracle |
| resolver/normalizer/SPDX dependency profile, Node rendering/error/color semantics | compatible under static-compat-v1; full functionality retained | B-002 selected documentary profile; runtime-specific bytes not promised |
| complete mode×flag×edge historic byte identity | compatible target baseline only; authenticated identity unproven and explicitly waived | B-001; source-derived fixtures are not captures |
| P-001..013 and five-mode static expected bytes | identical **to committed compatibility fixtures** at documented seams | source-derived manifest; not proof of identity to historic source runtime |
| npm installation/network/maintenance scripts/Theseus framework | out-of-scope | not application replacement scope |

No completed rewrite, historical byte parity or phase PASS is asserted. Only the current explicit source-derived compatibility approval applies.

## Source-derived compatibility fixture handoff

The current approval is the explicit superseding decision above, not the stale architecture's prior approval. Original `fixtures/recorded/*` fragments and provenance and `fixtures/probes/override-probes.json` are preserved unchanged. `fixtures/generate_static.py` is Analyzer-owned fixture authoring code, not target application code; it imports neither source nor target. It transcribes small scalar render shapes and uses explicit hand-derived record tables rather than computing expected records with the implementation under test. Generated expected files are committed test inputs and must not be refreshed by Builder to hide failures.

Primary manifest: `fixtures/source-derived/manifest.json`. Each report case identifies evidence, seam, input-records/options/config, expected file hashes and exact byte lengths. `input-records.json` denotes the ordered **render input / expected scan result**; P cases additionally provide normalized-node plus materialized file tree and assertions, I cases an installed tree, and selection cases separate preselection input records. A renderer-only test does not cover scanning, filtering, parsing or files. Builder must test the producing stage against these expected ordered records as well as render bytes.

P fixtures derive with their fixed original options, then render that map through five report modes at a separate rendering seam. A real CLI CSV scan changes `_args.csv`, hence licenseText derivation: `P-011-csv` supplies the separate sanitized expected record; `P-011` remains the noncsv trim branch. Direct callable flatten without `_args` uses the sanitized branch too. `M-classifier-sentinels` carries every original recorded classifier value into five-mode post-normalization render fixtures; raw classifier null is separately asserted by unchanged `recorded/classifier-values.json` and becomes UNKNOWN only at final scan normalization.

`<ROOT>` substitution is a synthetic parameter, never normalization of observed output. Replace it consistently before byte equality; do not trim whitespace, reorder JSON keys, suppress ANSI, or rewrite CR/LF. `<CASE>` and `<DEST>` identify fixture directory and test export destination. `*.report` is CLI `formattedOutput` as written by `--out`; helper Markdown lacks its last LF and helper JSON is not an exported source function. `*.stdout` includes the additional console LF. `*.stderr` is empty for report cases only. Fixed diagnostics have independent stream/status manifests. Non-empty tree fixtures are intentionally scalar; arrays have other-mode fixtures and retain full tree functionality with a declared nested-tree coverage limitation.

### Mode/flag coverage and compatible limitations

| Modes / flags | Static baseline and test seam | Remaining limitation (not dropped functionality) |
|---|---|---|
| tree, JSON, CSV, Markdown, summary | all P cases and all scalar M/I cases; separate raw-file and stdout bytes | dependency library historic identity unavailable; nested array tree lacks byte fixture |
| unknown, onlyunknown | M-unknown/M-onlyunknown five modes; P-001-unknown derivation includes dependencyPath | M-unknown renderer/selection seam does not itself test dependencyPath; P repeat does |
| production, development, both, direct, start | I-all/production/development/both/direct five modes and `installed/basic` tree | basic direct tree has only first-level packages; hoist/cycle/link/peer/optional/deeper-depth remain contract assertions, no fabricated runtime oracle |
| packages, excludePackages, excludePrivatePackages | M-whitelist/M-blacklist-replaces/M-private-filter five modes; preselection input files | exact no-trim matching remains source rule; larger combinations not exhaustive |
| exclude | M-exclude five modes (ISC* removed by ISC); full tokenizer/order/SPDX rules above | malformed tokenizer/SPDX fatal bytes are runtime-dependent; test category/timing instead |
| customFormat, customPath | P configs, M-custom-false, M-component-custom, M-quotes-newlines; ordered config files | parseJson error objects, null and scalar shapes: assert error-as-value/type/branch, not Node inspection bytes |
| csvComponentPrefix | M-component-default/custom all five modes, inert outside CSV | no RFC escaping added; quote/newline case deliberately malformed CSV retained |
| relativeLicensePath | M-relative all five modes and static relative file fields | derivation must also assert basePath-relative calculation; symlink/platform walks lack authenticated captures |
| out, files | every *.report vs *.stdout; exports/manifest.json raw binary scoped copy, files>out | IO failures assert category/partial-effects; Node errno/stack text not promised |
| color, --no-color | default disabled; color/manifest.json global-disabled deletion and enabled ANSI key profile | TTY/FORCE_COLOR/TERM auto-detection, scoped empty styling and nested ANSI streams compatible only |
| help/-h, version/-v | D-help/D-version exact fixed streams/status; aliases source parser contract | full nopt malformed/abbreviation diagnostics runtime-dependent; parser cases cover selected normal/default/path grammar |
| failOn, onlyAllow | D-conflict/D-failOn/D-onlyAllow fixed streams/status | comma warnings source literals; broader multi-license/policy paths require rule assertions |
| json+csv+markdown+summary together | first truthy mode precedence source bin:84-94; reuse selected mode bytes | Builder must add dispatch test; no new renderer expected bytes necessary |
| DEBUG, DEBUG_*; callback/fatal errors | preserve streams, namespaces, failure order and callback-with-records contract | timestamps, duration, inspect/stack/errno decoration intentionally compatible; not byte fixture claims |

The machine-readable `coverage.json` enumerates all 25 flags and explicit limitations. This is a practical matrix, **not** a full Cartesian-product or executed-coverage assertion. Exact fixture comparison is mandatory for its deterministic cells; declared limitations remain implementation requirements tested by structural/type/order/error-category assertions. They are not silent scope exclusions and do not require original-system execution as an automated gate.

Fixture authoring validation: 37 report cases, 179 mode cells, 537 hashed expected byte files, plus independent diagnostic/parser/color/export manifests (706 files in source-derived including inputs/docs). An offline Python integrity check parsed every fixture JSON, checked every report hash/length, verified each stdout equals raw report plus exactly one LF, verified binary export identity and confirmed target remained empty. This validates fixture packaging only, **not target behavior or source parity**. Source commit was rechecked as de6e9a42513aa38a58efc6b202ee5281ed61f486 with clean submodule status. Neither source nor target was installed/executed.
