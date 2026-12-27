# Feature Specification: Extract Package License Records

**Created**: 2026-12-27  
**Status**: Draft  
**Input**: F-006 — Extract package license records.

## Scope

Transform the F-005 normalized installed graph into an in-memory package-ID map, including traversal, custom projection, license evidence, paths, notices and copyright. F-003 supplies the selected custom format; F-004 supplies the classifier and filename selection; F-007 owns subsequent sorting, private/unknown normalization and filtering; F-009/F-010 own presentation and delivery. The flag-less input overrides below remain requirements irrespective of flag names. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Construct package records (Priority: P1)

An auditor obtains records for all reachable installed packages, including undeclared installations. **Why this priority**: records are the basis of every report. **Independent Test**: flatten the controlled `/scan` graph and compare the complete records below. [SA-002]

1. **Given** the realistic fixture and options below, **When** records are extracted then F-007 normalizes them, **Then** the complete ordered map is exactly the fixture table below, including undeclared `shared@1.0.0` and `spare@1.0.0`, excluding missing `unmet` and `ghost`. Derived from code. [SA-003]
2. **Given** a node with `license:"MIT OR ISC"` and `licenses:["BSD-3-Clause"]`, **When** extracted, **Then** `licenses` is `"MIT OR ISC"`; without the first field the result is `"BSD-3-Clause"`. [SA-002]
3. **Given** a private node with `license:"Apache-2.0"`, **When** extracted without `excludePrivatePackages`, **Then** its preselection record has `licenses:"Apache-2.0",private:true` and F-007 changes `licenses` to `"UNLICENSED"`. With `private:false` the value remains `"Apache-2.0"`. [SA-002] [SA-003]

### User Story 2 - Project and enrich fields (Priority: P2)

An auditor requests defaults and evidence paths. **Why this priority**: audit provenance must survive projection. **Independent Test**: flatten a single controlled normalized node with supplied files and check the exact field values. [SA-002]

1. **Given** alpha of the realistic fixture with `url.web:"https://web.example/alpha"` and author URL `"https://author.example"`, **When** extracted, **Then** URL is `"https://author.example"`; without author URL it is `"https://web.example/alpha"`. Derived from code. [SA-002]
2. **Given** realistic alpha, **When** `_args.csv` is false, **Then** `licenseText` is `"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\""` and `copyright` is `"Copyright (c) Alpha*"`; **when** `_args.csv` is true the text is `"Copyright (c) Alpha  Copyright (c) Other  License 'body'"`. Derived from code. [SA-003]
3. **Given** realistic theta, whose first selected `LICENSE` is a directory and second selected `COPYING` contains `"The ISC License\n"`, **When** extracted, **Then** `licenses:"ISC*"` and `licenseFile`, `licenseText`, `copyright` are absent. If the first candidate is instead a regular file, its path and eligible text are assigned. [SA-003]
4. **Given** a format of `null` and a valid node, **When** extraction starts, **Then** accessing `repository` throws TypeError before a report is produced; the controlled CLI error below applies. [SA-004]
5. **Given** the README marker and physical file fixture in Algorithm Fidelity, **When** extracting, **Then** the projected `readme` retains the marker while `licenses` becomes `"MIT*"` from physical `README.md`; with a non-marker readme `"ISC"`, **then** the license is `"ISC"` instead. Derived from code. [SA-002]
6. **Given** unknown is true, node `path:"/p"` and no node `dependencyPath`, **When** custom format contains `dependencyPath:"override"`, **Then** the record's `dependencyPath` is `"override"`; **when** its value is `false`, **then** it remains `"/p"`. Derived from code. [SA-002]
7. **Given** `/scan/package.json` has truthy manifest `path:"not-present"` and `not-present` does not exist relative to cwd `/scan`, **When** the root record is extracted with path included, **Then** its `path` is exactly `"not-present"`; **when** that manifest property is absent, **then** its path is `"/scan"`. Derived from code. [SA-002] [SA-008]

### Edge Cases

- Unmet strings yield an `undefined@undefined` temporary record that is deleted; duplicate IDs prune their whole subtree. Production and development gates prune before recursion. [SA-002]
- Truthy non-string custom source values suppress the default without being copied; `false` format values suppress included fields, not private, primary license, notice or dependencyPath writes. Null format throws. [SA-002]
- File candidates are tested using `lstat` regular-file status; symlinks do not qualify. Only index zero gives evidence fields; all regular candidates can classify if eligible. [SA-002]
- `undefined` custom values are own keys, although JSON omits them. Missing name or version removes only the current record after children are traversed. [SA-002]

## Requirements

### Functional Requirements

- **FR-001**: MUST implement traversal, duplicate and production/development pruning and post-recursion deletion in the ordered algorithm below. Example `root→child→root` yields one record per ID; a string unmet requirement yields none. [SA-002]
- **FR-002**: MUST preserve all metadata, custom projection, inclusion, overwrite and JavaScript own-key order rules below, including unconditional author URL override and truthy non-string suppression. Example `audit:9` with default `"unset"` yields no audit property; `audit:"checked"` yields `"checked"`. [SA-002] [SA-003]
- **FR-003**: MUST implement declaration, README fallback and classifier ordering exactly, including raw array handling and null/undefined results; MUST match F-004 and ANALYSIS § Source-Dependency Contracts SPDX parser behavior. Example `[ {type:"ISC"} ]` → `"ISC"`; `["MIT",{name:"Public Domain"}]` → `["MIT","Public Domain"]`. [SA-002] [SA-005]
- **FR-004**: MUST implement evidence selection, UTF-8 reads, license guessing, per-field gates, text transformation, copyright and notice ordering below, preserving native filesystem error boundary. Example local's custom URL is replaced by `"MIT*"` from its LICENSE; a valid `"MIT"` declaration is not replaced by an ISC file. [SA-002] [SA-003]
- **FR-005**: MUST preserve `unknown` dependencyPath insertion and compute relative evidence-file paths from the root graph path when `relativeLicensePath` is truthy. Record `path` MUST be the resolver's truthy string unchanged when included, independent of `relativeLicensePath`: a truthy manifest `path` overrides the scanned folder and can be relative; otherwise the resolver uses the scanned folder. Example manifest `path:"not-present"` → record path `"not-present"`; without an override, alpha path `"/scan/node_modules/alpha"` and relative licenseFile `"node_modules/alpha/LICENSE"`. [SA-002] [SA-003] [SA-008]
- **FR-006**: MUST preserve the unconditional overrides and collision ordering in Algorithm Fidelity, including the downstream F-007 private override without requiring `excludePrivatePackages`. [SA-002]
- **FR-007**: MUST preserve the exact source assertions TC-001–TC-011 under their stated preconditions and pass the controlled synthetic tests below. Historical installation bytes are unavailable; neither replay nor parity with that installation is claimed. [SA-006]
- **FR-008**: MUST preserve specified TypeError kind, failure condition, stdout/stderr and status for unchecked null format, null array member, non-string readme and non-string object license; native message spelling is runtime-dependent. [SA-004]

### Output Contract

Input: F-005 resolver root and references, existing `data` map, `customFormat` (undefined or any JS value), production/development/unknown, `basePath`, `_args`. Output: the same accumulating map with keys `name + "@" + version`; traversal insertion order, not sorted here. F-007 sorts package IDs using JS UTF-16 lexical order. There is no independent rendered format, separator, indentation, trailing newline, stdout or stderr in a successful extraction. [SA-002]

Record own-key enumeration: integer-index keys ascending, then non-integer keys by insertion; overwrite never moves a key. Exact insertion schedule and conditions: [SA-002] [SA-003]

1. `licenses:"UNKNOWN"`; `private:true` iff truthy node private.
2. `repository` iff included and repository object has string URL; `url` iff included and truthy object URL (its `.web` may be undefined); `publisher`, `email` iff `author` is a truthy object, included, and the respective member is truthy; author `url` iff the same object and inclusion gates hold and its URL is truthy, overwriting existing URL without moving it.
3. `dependencyPath` iff unknown (even undefined); custom keys in `Object.keys(customFormat)` order subject to the algorithm; `path` iff included and node path is a truthy string.
4. First selected candidate only, if regular: `licenseFile` iff included, then `licenseText` and `copyright` iff custom format truthy and each included and value assigned. A previous custom slot stays in its original position. `noticeFile` last iff any qualifying notice, last regular notice wins.

`licenses` may be a string, array, null or undefined before F-007; a one-element array is unwrapped, even when its member is undefined. Exact values include `"UNKNOWN"`, `"Undefined"`, `"Custom: ..."` and classifier guesses such as `"MIT*"`. The later F-007 step turns falsy licenses to `"UNKNOWN"` and private licenses to `"UNLICENSED"`; it does not change field order. An undefined property remains present in memory and JSON omits it; undefined array entries serialize as `null`. [SA-002] [SA-003]

#### Complete realistic fixture extraction — derived from code

Input is the complete `/scan` fixture, files, directory types and exact bytes in `specs/ANALYSIS.md` § Realistic fixture, with `--start /scan --json --relativeLicensePath --customPath /scan/format.json`, no color and no filtering. `format.json` is `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}`. The table is the **complete pre-F-007 map**, with all record fields in exact insertion order; table rows are sorted for lookup, not a claim about outer insertion order. `N` stands for `/scan/node_modules/`; concatenation denotes actual strings, not output notation. There is no field header in this in-memory map. [SA-003]

| Package ID | Complete ordered record |
|---|---|
| `alpha@1.0.0` | `licenses:"MIT OR ISC", repository:"https://code.example/alpha", url:"https://author.example", email:"a@example.org", description:"n/a", audit:"checked", licenseModified:"no", path:N+"alpha", licenseFile:"node_modules/alpha/LICENSE", licenseText:"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"", copyright:"Copyright (c) Alpha*", noticeFile:"node_modules/alpha/NOTICE.txt"` |
| `app@1.0.0` | `licenses:"MIT", description:"Root application", audit:"unset", licenseModified:"no", path:"/scan"` |
| `beta@1.0.0` | `licenses:["BSD-3-Clause","Public Domain","MIT"], url:"https://beta.example", description:"n/a", audit:"unset", licenseModified:"no", path:N+"beta"` |
| `deep@1.0.0` | `licenses:"BSD-3-Clause", description:"n/a", audit:"unset", licenseModified:"no", path:N+"alpha/node_modules/deep"` |
| `devtool@1.0.0` | `licenses:"ISC", description:"n/a", licenseModified:"no", path:N+"devtool"` |
| `gamma@1.0.0` | `licenses:"Apache-2.0", private:true, description:"n/a", audit:"unset", licenseModified:"no", path:N+"gamma"` |
| `kappa@1.0.0` | `licenses:"Apache*", description:"Apache License", audit:"unset", licenseModified:"no", path:N+"kappa", licenseFile:"node_modules/kappa/README.md", licenseText:"Apache License\n\nAutomatic detection."` |
| `letter@1.0.0` | `licenses:"Custom: MY-LICENSE.md", description:"n/a", audit:"unset", licenseModified:"no", path:N+"letter"` |
| `local@1.0.0` | `licenses:"MIT*", description:"n/a", audit:"unset", licenseModified:"no", path:N+"local", licenseFile:"node_modules/local/LICENSE", licenseText:"Permission is hereby granted, free of charge, to any"` |
| `mono@1.0.0` | `licenses:null, description:"n/a", audit:"unset", licenseModified:"no", path:N+"mono"` |
| `shared@1.0.0` | `licenses:"ISC", description:"n/a", audit:"unset", licenseModified:"no", path:N+"shared"` |
| `spare@1.0.0` | `licenses:"Public Domain", description:"n/a", audit:"unset", licenseModified:"no", path:N+"spare"` |
| `theta@1.0.0` | `licenses:"ISC*", description:"n/a", audit:"unset", licenseModified:"no", path:N+"theta"` |

Outer order is depth-first in the actual F-005 graph's `Object.keys(dependencies)` order, inserting a node before its children, skipping duplicate IDs and removing the temporary unmet ID; it is **not** necessarily the sorted row order. For the controlled resolver completion in which root's newly appended installed children complete in `devtool, shared, spare` order, and alpha's dependencies enumerate `alpha, deep, shared`, the complete pre-F-007 outer order is `app@1.0.0, alpha@1.0.0, deep@1.0.0, shared@1.0.0, beta@1.0.0, gamma@1.0.0, kappa@1.0.0, letter@1.0.0, local@1.0.0, mono@1.0.0, theta@1.0.0, devtool@1.0.0, spare@1.0.0`. If root completion instead appends `spare, shared, devtool`, the order is identical through `theta@1.0.0`, then `spare@1.0.0, devtool@1.0.0`; shared was already visited through alpha. Completion may vary; use the actual resolved key order, not an assumed sorted callback order. F-007 sorts the map and changes gamma to `"UNLICENSED"` and mono to `"UNKNOWN"`; all other record fields remain as shown. [SA-002] [SA-003] [SA-008]

#### Controlled error examples

Start with the complete `/scan` fixture and make only the stated edit for each row, independently. Use cwd `/scan`, debug off, no preloads or exception handler, and argv `--start /scan --json --no-color --customPath /scan/format.json`. Excluding runtime-owned stack/excerpts/banner, each uncaught error occurs before the callback: stdout `""`, exit `1`. The complete semantic stderr lines below are **conditional on modern V8/Node**, not pinned across source runtimes. [SA-004]

| Input variation on `/scan` | Complete semantic stderr line under assumption |
|---|---|
| Replace `/scan/format.json` bytes with `null\n`; leave manifests unchanged. | `TypeError: Cannot read properties of null (reading 'repository')\n` |
| Replace root `/scan/package.json` with `{"name":"app","version":"1.0.0","description":"Root application","licenses":[null]}\n`. | `TypeError: Cannot read properties of null (reading 'type')\n` |
| Replace root `/scan/package.json` with `{"name":"app","version":"1.0.0","description":"Root application","readme":42,"license":"MIT"}\n`. The valid truthy description prevents resolver README-derived description handling from failing earlier. | `TypeError: json.readme.toLowerCase is not a function\n` |
| Replace root `/scan/package.json` with `{"name":"app","version":"1.0.0","description":"Root application","license":{"type":42}}\n`. | `TypeError: str.replace is not a function\n` |

**Regular-file path failure**, derived from code: use the same complete `/scan` fixture and argv, with `/scan/format.json` retained as its regular, readable custom format file; replace only `/scan/package.json` with `{"name":"app","version":"1.0.0","description":"Root application","readme":"ordinary readme","license":"MIT","path":"/scan/format.json"}\n`. The non-marker README bypasses the physical README fallback. The resolver preserves the truthy path, `existsSync` succeeds, then `readdirSync("/scan/format.json")` throws before callback. Under the named profile **modern Node 22-style English libuv diagnostics, Linux x86-64, ordinary POSIX filesystem**, with `/scan` searchable, debug/color/preloads off, and excluding runtime-owned stack/excerpts/banner: stdout is exactly `""`, stderr exactly `"Error: ENOTDIR: not a directory, scandir '/scan/format.json'\n"`, exit status `1`; there is no report or `Found error` line. The error kind, operation, supplied path and uncaught boundary are required independently of profile-specific spelling. [SA-002] [SA-004] [SA-008]

For unreadable files and other native unchecked operations, preserve the native error kind/message and uncaught status rather than inventing a fixed OS-dependent diagnostic. [SA-004]

### Algorithm Fidelity

Implement the following complete ordered record algorithm with JavaScript truthiness, property access, `Object.keys`, string and array `indexOf`, JS string coercion and path behavior. [SA-002] [SA-007]

1. Initialize `{licenses:"UNKNOWN"}` and, if `json.private` truthy, `private:true`; key `json.name + '@' + json.version`. If `data[key]` truthy return without recursion. Likewise return if `(production && json.extraneous) || (development && !json.extraneous && !json.root)`; otherwise insert immediately.
2. `include(p) = customFormat === undefined || customFormat[p] !== false` (null dereference throws). For included truthy repository object with string URL, first occurrence replacements in order: `git+ssh://git@` → `git://`; `git+https://github.com` → `https://github.com`; `git://github.com` → `https://github.com`; `git@github.com:` → `https://github.com/`; finally remove trailing `/\.git$/`. Included truthy object `url` assigns `.web`, including undefined. Only if `json.author` is truthy and `typeof json.author === 'object'`, included truthy author name/email/url assign publisher/email/url, URL overwriting previous value unconditionally.
3. If unknown, assign `dependencyPath=json.path` unconditionally. If customFormat truthy iterate its own keys: if included and `json[key]` truthy, assign it only if string; a truthy non-string does nothing and does not fall back. Otherwise if included assign format default, including null, false-like values and undefined; exact `false` disables that key. Then if path included and truthy string, assign node path, overwriting any custom path default.
4. Choose `json.license || json.licenses || undefined`. Before classification, if `json.path && (!json.readme || json.readme.toLowerCase().indexOf('no readme data found') > -1)`, read exact-case `path/README.md` if it exists and replace node readme. A falsy path bypasses the entire fallback, even when readme contains the marker. Custom readme projection occurred before replacement. If declaration is a nonempty array, map each object to `type || name`, each string unchanged, all other entries to undefined; null object access throws. Nonarray object with truthy type/name classifies that value; string classifies it; any other truthy declaration leaves the existing value. With no declaration, call classifier on readme and assign only if its result is truthy. Unwrap any length-one `licenses` array. The F-004 classifier and six-candidate filename rule tables are incorporated in full from `specs/license-classification/SPEC.md` § Algorithm Fidelity, including parser-first, all 17 rules and fallback, and are mandatory here. [SA-005]
5. If path exists, list entries. Feed listing to F-004 filename selector. Select notices by uppercase basename with the first occurrence of extname removed equaling `NOTICE`. In candidate order, skip nonregular `lstat` results. For every regular candidate, reclassify file contents iff `!licenses || licenses.indexOf('UNKNOWN') > -1 || licenses.indexOf('Custom:') === 0`; on arrays these are exact member tests, not substring tests. Keep scanning: a later candidate overrides only while eligibility remains true. At candidate index 0 only, set included `licenseFile` to path relative to truthy basePath, otherwise joined file path. If customFormat truthy and licenseText included, reuse nonempty contents or read UTF-8; if `_args && !_args.csv`, assign `content.trim()`, else replace all double quotes with single quotes, every CRLF/LF/CR with one space, then trim.
6. At index 0 only with truthy customFormat and copyright included, reuse nonempty contents or read it; replace CRLF with LF, split on `\n\n`; retain paragraphs where `startsWith('opyright',1)` and not `startsWith('opyright notice',1)` or `startsWith('opyright and related rights',1)`. Keep first and later elements not exactly equal to the **first** filtered element. If nonempty, first paragraph with each LF replaced by `. ` and trimmed is copyright; append `*` if more than one remains. If empty preserve any prior default. The first character may be anything.
7. For every notice in directory order, if regular, assign `noticeFile` using same path rule; last regular one wins. For each `Object.keys(json.dependencies)` visit child unless its computed child ID already exists; propagate options. Finally delete current record if name or version falsy.

**Worked collisions and opposite branches, derived from code** [SA-002] [SA-003]:

- `repository.url:"git+ssh://git@github.com/a/b.git"` → `"https://github.com/a/b"` (steps 1, 3, 5 collide); `https://example.test/a.git` → `https://example.test/a`. Custom format `{repository:"fallback"}` with truthy object repository leaves normalized native value, while absent repository gives `"fallback"`.
- Custom `{url:"fallback"}` with node `url:{web:"https://web"},author:{url:"https://author"}` yields `"https://author"` because truthy non-string `json.url` suppresses custom default; with missing node URL and same author it yields `"fallback"` because custom iteration follows author assignment.
- At the direct flatten boundary, node `{name:"p",version:"1",license:"MIT",author:{name:"Alice",email:"a@b",url:"https://author"}}`, with no path or custom format, yields `{"p@1":{licenses:"MIT",publisher:"Alice",email:"a@b",url:"https://author"}}`; changing `author` to the string `"Alice"` yields `{"p@1":{licenses:"MIT"}}`. The graph producer normally normalizes author strings before this boundary. [SA-002] [SA-008]
- README collision fixture, direct flatten: existing directory `/p` contains only regular `/p/README.md` with bytes `"Permission is hereby granted, free of charge, to any\n"`; node `{name:"p",version:"1",path:"/p",readme:"ERROR: No README data found!",dependencies:{}}`, `customFormat:{readme:"fallback"}`, `_args:{csv:false}`, no basePath. Complete result is `{"p@1":{licenses:"MIT*",readme:"ERROR: No README data found!",path:"/p",licenseFile:"/p/README.md",licenseText:"Permission is hereby granted, free of charge, to any"}}`, and node readme becomes `"Permission is hereby granted, free of charge, to any\n"` after custom projection. If node readme is instead `"ISC"` and all else is unchanged, complete result is `{"p@1":{licenses:"ISC",readme:"ISC",path:"/p",licenseFile:"/p/README.md",licenseText:"Permission is hereby granted, free of charge, to any"}}`; no readme replacement or file reclassification occurs. [SA-002]
- README guard opposite branch: direct node `{name:"p",version:"1",readme:"ERROR: No README data found!",license:"MIT"}` with no path and no custom format gives `{"p@1":{licenses:"MIT"}}`; no `README.md` existence check or read occurs, despite the marker. [SA-002]
- DependencyPath collision, direct flatten: node `{name:"p",version:"1",license:"MIT",path:"/p"}`, `/p` does not exist, `unknown:true`, `customFormat:{dependencyPath:"override"}` produces `{"p@1":{licenses:"MIT",dependencyPath:"override",path:"/p"}}`: custom default runs after and overwrites the unknown assignment. With `{dependencyPath:false}` instead, output is `{"p@1":{licenses:"MIT",dependencyPath:"/p",path:"/p"}}`; with node `dependencyPath:"node-value"` and custom `"override"`, output instead contains `dependencyPath:"node-value"`. With unknown false and format `{dependencyPath:false}`, it is absent. [SA-002]
- Format `{path:"fallback",private:"yes"}`, node `{path:"/scan/p",private:true,license:"MIT"}` produces `path:"/scan/p",private:true,licenses:"MIT"` before selection; F-007 then yields `"UNLICENSED"`. Format `{private:"yes"}` with missing node private assigns string `"yes"`, also triggering F-007 private override. Format `{private:false}` does not suppress initial truthy node private.
- `license:"https://license.example/terms"` plus LICENSE `"Permission is hereby granted, free of charge, to any\n"` → `"MIT*"`; `license:"MIT"` plus same file remains `"MIT"`. `licenses:["Custom: x","MIT"]` does not match array index zero for `"Custom:"`, while `["UNKNOWN","MIT"]` does match UNKNOWN. `license:[]` is truthy and leaves initial license unchanged.
- File `"Copyright A\n\nCopyright B\n\nCopyright B"` → `"Copyright A*"`; `"Copyright A\n\nCopyright A"` → `"Copyright A"`; `"Copyright notice X"` → no derived copyright, retaining prior default. Text `" A\r\n\"B\"\rC "` → non-CSV `"A\r\n\"B\"\rC"`; CSV → `"A 'B' C"`.
- With format `{licenseFile:false,licenseText:false,copyright:false}` alpha omits those derived properties but retains `noticeFile:"node_modules/alpha/NOTICE.txt"`; absent format allows licenseFile but does not produce text/copyright. With unknown true, alpha adds `dependencyPath:"/scan/node_modules/alpha"` even if `{dependencyPath:false}`.
- If first candidate LICENSE content classifies null and second COPYING contains `"The ISC License\n"`, license becomes `"ISC*"`; if first classifies `"MIT*"`, second is not applied. Multiple notices `NOTICE`, `NOTICE.txt` in that directory order yield last `noticeFile` pointing to `NOTICE.txt`.

### Key Entities

- **Resolver node**: graph-produced normalized metadata, identity, path, dependency references and extraneous/root flags. [SA-008]
- **Package record**: ordered dynamic fields keyed by `name@version`; inserted before visiting dependencies. [SA-002]
- **Evidence file**: selected regular license or notice file with path and optional content-derived metadata. [SA-002]

## Source Test Cases

All rows from `tests/test.js`; `ROOT=path.join(__dirname,'../')`, `INIT` means `checker.init`; relative fixture paths are exactly source test literals. Predicate assertions are preserved rather than inflated to guessed outputs. FR-007 covers every row. [SA-006]

| ID | Source test name | Function | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should parse local with unknown / and give us results | INIT | `{start:ROOT}`, no unknown | `Object.keys(output).length > 70 === true`; `output['abbrev@1.0.9'].licenses == 'ISC'` |
| TC-002 | should parse local with unknown and custom format / and give us results | INIT | `{start:ROOT,customFormat:{name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}}` | `Object.keys(output).length > 70`; `output['abbrev@1.0.9'].description == "Like ruby's abbrev module, but in js"` |
| TC-003 | should treat license file over custom urls / should recognise a custom license at a url | INIT | `{start:path.join(__dirname,'../node_modules/locale')}`, no other flags | `output[Object.keys(output)[0]].licenses == 'MIT*'` |
| TC-004 | should treat URLs as custom licenses / should recognise a custom license at a url | INIT | start `./fixtures/custom-license-url` | some `.licenses === 'Custom: http://example.com/dummy-license'` |
| TC-005 | should treat file references as custom licenses / should recognise a custom license in a file | INIT | start `./fixtures/custom-license-file` | some `.licenses === 'Custom: MY-LICENSE.md'` |
| TC-006 | custom formats / should create a custom format using customFormat successfully | INIT | ROOT and TC-002 format | every item's name, description, pewpew `!= undefined`; every pewpew `== '<<Should Never be set>>'` |
| TC-007 | custom formats / should create a custom format using customPath | parse, INIT | append `--customPath ./customFormatExample.json` to existing argv, parse, set start ROOT, pop appended argv; read example | file content `!= undefined` and `!= null`; for each record and format key value `!= 'undefined'` (literal string) |
| TC-008 | should output the module location / as absolute path | INIT | `{start:ROOT}` | each `output[key].path.substr(0,ROOT.length) == ROOT` |
| TC-009 | should output the location of the license files / as absolute paths | INIT | `{start:ROOT}` | each defined `licenseFile` has prefix `ROOT` of length `ROOT.length` |
| TC-010 | same / as relative paths when using relativeLicensePath | INIT | `{start:ROOT,relativeLicensePath:true}` | each defined `licenseFile.substr(0,1) != '/'` |
| TC-011 | handle copytight statement / should output copyright statements when configured in custom format | INIT | `{start:ROOT,customFormat:{copyright:'',email:false,licenseFile:false,licenseText:false,publisher:false}}` | output has own `abbrev@1.0.9`; its copyright `== 'Copyright (c) Isaac Z. Schlueter and Contributors'` |

The test title in TC-003 does not assert a license file, URL, selected key, or origin of the guess. TC-011 does not establish that the copyright came from a file: a truthy projected manifest field is another possibility. The historical locale package/version, abbrev 1.0.9 manifest and license bytes, and installed graph are unavailable in the index. Indexed abbrev is 1.1.1 and is not a substitute. The table records source assertions, not a successful historical replay. [SA-006]

### Independent synthetic tests — derived from code, not historical fixture bytes

Each described file ends in LF, all are regular, and no other files exist except those explicitly added below. These are controlled assumptions, not facts about the old installation. [SA-006]

1. **Locale file override:** `/f006-locale/package.json` is `{"name":"locale","version":"0.1.0","license":"https://license.example/terms"}`; `/f006-locale/LICENSE` is `Permission is hereby granted, free of charge, to any\n`. For `init({start:"/f006-locale"})`, the complete result is `{"locale@0.1.0":{licenses:"MIT*",path:"/f006-locale",licenseFile:"/f006-locale/LICENSE"}}`. The version is the lower bound of the source's declared dev range and the URL is illustrative, not recovered. If LICENSE is removed, the complete result is `{"locale@0.1.0":{licenses:"Custom: https://license.example/terms",path:"/f006-locale"}}`. This tests the intended file-over-URL branch, not the actual historical input. [SA-006]
2. **Abbrev copyright and projection:** `/f006-abbrev` has no root manifest or `index.js`. Its `node_modules/abbrev/package.json` is `{"name":"abbrev","version":"1.0.9","license":"ISC","description":"Like ruby's abbrev module, but in js","repository":"git+https://github.com/isaacs/abbrev-js.git"}`. Its `node_modules/abbrev/LICENSE` has exact bytes encoded by `"Copyright (c) Isaac Z. Schlueter and Contributors\n\nFixture body.\n"`. With `init({start:"/f006-abbrev",customFormat:{copyright:"",email:false,licenseFile:false,licenseText:false,publisher:false}})`, the complete output is `{"abbrev@1.0.9":{licenses:"ISC",repository:"https://github.com/isaacs/abbrev-js",copyright:"Copyright (c) Isaac Z. Schlueter and Contributors",path:"/f006-abbrev/node_modules/abbrev"}}`. Without custom format the complete output is `{"abbrev@1.0.9":{licenses:"ISC",repository:"https://github.com/isaacs/abbrev-js",path:"/f006-abbrev/node_modules/abbrev",licenseFile:"/f006-abbrev/node_modules/abbrev/LICENSE"}}`. This synthetic manifest and file are selected to exercise the assertions, not reconstructed historical bytes. [SA-006]
3. **Historical count and first-position predicates with controlled input:** extend the preceding fixture with directories `node_modules/m001` through `node_modules/m070`, each containing only a `package.json` of shape `{"name":"mNNN","version":"1.0.0","license":"ISC"}`, substituting that directory's three digits. The unnamed root is dropped; the result has exactly 71 records, sorted first key `abbrev@1.0.9`, whose license is `"ISC"`. With TC-002's three-field format, its `name` is `"abbrev"`, description is `"Like ruby's abbrev module, but in js"`, and `pewpew` is `"<<Should Never be set>>"`; those same defaults apply to the missing fields of the 70 synthetic siblings. The filler packages do not describe the old graph. [SA-006]

## Success Criteria

- **SC-001**: All controlled scenarios and synthetic tests pass; the 11 historical source assertions remain recorded without a claim that the original installation was replayed.
- **SC-002**: Every pre-F-007 record and field and each specified resolver-completion-dependent outer order matches the realistic fixture; downstream normalization changes only the stated values.
- **SC-003**: Traversal cycles terminate and each extraction, override, file-gate and text branch above has a deterministic test.

## Assumptions

- The `/scan` fixture and examples are static derivations from the indexed snapshot, not runs of the source. [SA-003]
- F-005 supplies normalized graph values and source directory ordering; F-004 supplies exact SPDX parsing and filename selection semantics. [SA-005] [SA-008]
- Native Node version and OS diagnostic details are not pinned; the modern diagnostic examples explicitly state their runtime assumption. [SA-004]
- Debug is disabled in controlled stream examples. No network lookup or source installation is required. [SA-003]
- Synthetic locale and abbrev packages, their fields and the 70 filler packages are test inputs chosen to exercise source rules, not recovered historical package data. [SA-006]

## Open Questions / Analyzer Gate

- Runtime-native error spellings vary with Node/OS and cannot be fixed to one universal byte string; preserve category, failed operation and application boundary. [SA-004]
- Historical `locale` and `abbrev@1.0.9` package contents and the original installation graph are unavailable. Full historical replay would require the original installation or separately provided inputs; it is not a specification gate. The source predicates and synthetic branch tests above remain distinct. [SA-006]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-006.
- **SA-002**: CodeGraphContext indexed `/workspace/lib/index.js:flatten` and `init`; `specs/ANALYSIS.md` §§ Input-Field Inventory, Record construction, Output Field Contract.
- **SA-003**: `specs/ANALYSIS.md` § Output Field Contract, Realistic fixture and Untested behaviour.
- **SA-004**: `specs/ANALYSIS.md` §§ Diagnostics and Exit Codes, F-003 Native error boundary.
- **SA-005**: `specs/license-classification/SPEC.md` § Algorithm Fidelity and `specs/ANALYSIS.md` § Source-Dependency Contracts, SPDX transformations.
- **SA-006**: `specs/ANALYSIS.md` §§ Source Test Inventory, Source test fixtures and Untested behaviour.
- **SA-007**: `specs/custom-format/SPEC.md` § Algorithm Fidelity and error-as-data boundary.
- **SA-008**: `specs/installed-graph/SPEC.md` §§ Output Contract, Algorithm Fidelity.
