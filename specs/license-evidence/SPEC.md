# Feature Specification: Identify license evidence

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-003 — Identify license evidence

## Scope

Classify manifest and README license evidence, discover license and notice files, and derive evidence fields for a single already-resolved package. F-001 supplies options; F-002 supplies custom format; F-004 owns traversal, inclusion, metadata and record assembly; F-005 owns private and falsy-license final sentinel overrides; F-007 owns all complete reports, streams, copy operations and output formats. The examples below are intermediate evidence, not reports. [SA-01] [SA-02]

Evidence: [SA-01] `specs/ANALYSIS.md` Value-Transformation Tables F-003 and F-003/F-004; [SA-02] Input-Field Inventory and Output Field Contract and realistic fixture; [SA-03] Source-Dependency Contracts, SPDX identifier/expression parser; [SA-04] Source Test Inventory and fixtures; [SA-05] Untested behaviour. All source evidence was reconstructed via CodeGraphContext.

## User Scenarios & Testing

### User Story 1 — Classify supplied license text (Priority: P1)

A user receives a source-compatible identifier or guessed classification from evidence.

**Why this priority**: Identification is the fundamental output of the slice.

**Independent Test**: Exercise the classifier on the source test inputs and expected values in the source test table.

**Acceptance Scenarios**:

1. **Given** `MIT OR ISC`, **When** it is classified, **Then** the result is exactly `MIT OR ISC`. [SA-01] [SA-03]
2. **Given** `The ISC License Permission is hereby granted, free of charge, to any`, **When** classified, **Then** the result is `ISC*`, not `MIT*`: the ISC phrase wins. [SA-01] [SA-05]
3. **Given** `prefixMIT\n`, **When** classified, **Then** the result is `null`, not `MIT*`. [SA-01] [SA-04]
4. **Given** the SPDX parser inputs and test cases in the source test table, **When** classified, **Then** every exact assertion holds, including passthrough of parenthesized expressions. [SA-03] [SA-04]

### User Story 2 — Prefer applicable file evidence (Priority: P2)

A user obtains license evidence from ordered candidate files without losing stronger earlier evidence.

**Why this priority**: Manifest and README data can be absent, vague or custom.

**Independent Test**: Supply one package and a controlled directory-entry list, without rendering a report.

**Acceptance Scenarios**:

1. **Given** entries `["COPYING","LICENCE","LICENSE","README"]`, **When** candidates are selected, **Then** the result is `["LICENSE","LICENCE","COPYING","README"]`. [SA-01] [SA-04]
2. **Given** fixture d with manifest `See license in NOT-A-CANDIDATE.txt` and LICENSE contents in the realistic fixture, **When** evidence is collected, **Then** `Custom: NOT-A-CANDIDATE.txt` is replaced by `Apache*`; `licenseFile` is `node_modules/d/LICENSE`, `noticeFile` is `node_modules/d/NOTICE`, `copyright` is `Copyright D. Second line*`, and `licenseText` is the exact d text below. [SA-01] [SA-02]
3. **Given** fixture e whose `LICENSE` is a directory and `COPYING` contains `GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n`, **When** evidence is collected, **Then** license is `GPL-2.0*` and no `licenseFile`, `licenseText`, or `copyright` is derived from COPYING, because it is candidate index 1. [SA-01] [SA-02] [SA-05]
4. **Given** fixture g README `# G\n\nA report uses MIT terms.\n` and LICENSE `ISC\n`, **When** evidence is collected, **Then** README wins classification `MIT*`, while LICENSE supplies `licenseFile: node_modules/g/LICENSE` and `licenseText: ISC`. [SA-01] [SA-02]
5. **Given** the multi-NOTICE fixture and its explicit directory-entry order below, **When** evidence is collected with relative paths and `noticeFile:false`, **Then** `noticeFile` is `node_modules/d/notice.txt`; reversing `notice.txt` and `NOTICE.md` makes `node_modules/d/NOTICE.md` win. [SA-02]
6. **Given** fixture d with `licenses:[null]` and no truthy singular license, **When** the CLI scans without debug or warnings, **Then** stdout is empty, the uncaught error is `TypeError: Cannot read properties of null (reading 'type')`, and exit is `1` under the modern V8 assumption. [SA-01]
7. **Given** a normalized package with `path:"/audit/desk/node_modules/g"`, `readme:"ERROR: No README data found!"`, no license, and readable `README.md` containing `ISC\n`, **When** evidence is collected, **Then** README reload yields `ISC*`. **Given** the same normalized package except `path:""`, **When** collected, **Then** no reload or directory scan occurs and licenses remain `UNKNOWN`. [SA-01] [SA-02]

### User Story 3 — Extract configured text and copyright (Priority: P3)

A user requesting custom fields receives text and copyright with source-compatible transformations.

**Why this priority**: Evidence inspection requires accurate source text and attribution.

**Independent Test**: Apply both text transforms and copyright selection to fixture d.

**Acceptance Scenarios**:

1. **Given** fixture d and truthy custom format with `csv:false`, **When** text is extracted, **Then** `licenseText` equals the exact non-CSV string in the fixture table below. [SA-01] [SA-02]
2. **Given** the same fixture and `csv:true`, **When** text is extracted, **Then** it equals `Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'`, even if JSON is also selected. [SA-01] [SA-02]
3. **Given** paragraphs `Copyright A\n\nCopyright B\n\nCopyright B`, **When** copyright is extracted, **Then** it is `Copyright A*`; only duplicates of the first paragraph are removed. [SA-01] [SA-05]

### Edge Cases

- Missing/empty input classifies as `Undefined`; unmatched text gives `null`, not `UNKNOWN` until F-005. [SA-01]
- A truthy non-string classifier input may throw after the caught SPDX probe; unreadable candidate reads, directory operations and invalid shapes propagate, with the baseline diagnostics below. [SA-01] [SA-05]
- Symlinks and directories are rejected by lstat; an earlier non-file occupies its lane and index, so a later valid lane can classify without yielding the primary file. [SA-01] [SA-05]
- Empty file classifies `Undefined`, stopping subsequent classification; absent readme or filename yields no such override. [SA-01] [SA-02]

## Requirements

### Functional Requirements

- **FR-001**: Classify with the complete ordered table below, preserving valid SPDX input byte-for-byte; reproduce the parser dependency contract below. Examples `MIT OR ISC` → `MIT OR ISC`, `this is empty, hi` → `null`. [SA-01] [SA-03]
- **FR-002**: Select manifest data as `license || licenses || undefined`; apply array, object, string and README rules below in order. Example `{license:{type:"MIT",name:"ISC"}}` → `MIT`; `{license:["raw spelling",{name:"ISC"},3]}` → `["raw spelling","ISC",undefined]`. [SA-01] [SA-02]
- **FR-003**: Select candidate names by the six ordered basename lanes below and first encounter within each lane, irrespective of entry type. Example `['license-foobar.txt','LICENSE-MIT']` → `['license-foobar.txt']`. [SA-01] [SA-04]
- **FR-004**: Read only regular candidates and reclassify only for missing/falsy, UNKNOWN-containing or leading Custom evidence, with original index zero alone eligible for primary file fields. Example e `LICENSE` directory then `COPYING` GPL → `GPL-2.0*` without primary file fields. [SA-01] [SA-02]
- **FR-005**: Record every eligible regular NOTICE in directory order, overwriting so the last wins, regardless of `noticeFile:false`. Example only `NOTICE` → `node_modules/d/NOTICE`; no notices → no generated notice field. [SA-01] [SA-02]
- **FR-006**: Populate included `licenseText` and `copyright` only for truthy custom format, applying exact table below; retain existing defaults when no eligible result. Example fixture d → `Copyright D. Second line*`; no copyright with default `none` → `none`. [SA-01] [SA-02]
- **FR-007**: Relative evidence paths use `path.relative(root.json.path, file)` when `relativeLicensePath` is true; otherwise retain joined path. Example `/audit/desk/node_modules/d/LICENSE` relative to `/audit/desk` → `node_modules/d/LICENSE`; flag false → `/audit/desk/node_modules/d/LICENSE`. [SA-01] [SA-02]
- **FR-008**: All entries and assertions in Source Test Cases are requirements, including historical source-test integration assertions; F-004 supplies the resolved historical fixture. [SA-04]
- **FR-009**: Propagate evidence acquisition errors and preserve the failure paths and diagnostic messages below; suppress only errors from the SPDX probe. Example `{"license":{"type":7}}` → `TypeError: str.replace is not a function`, exit `1` under the stated baseline; `MIT\n` → `MIT*` with no error. [SA-01]
- **FR-010**: Reload exact `README.md` only when normalized package `path` is truthy, the existing readme is falsy or matches `no readme data found` case-insensitively, and the joined file exists. With no manifest license, placeholder README, and `README.md` bytes `ISC\n`, path `/audit/desk/node_modules/g` → `ISC*`; path `""` → `UNKNOWN`, even if that file exists elsewhere. [SA-01] [SA-02]

### Output Contract

This slice returns intermediate typed values, not serialized output; F-004/F-005/F-007 own record layout and report field order, stdout, stderr, newline, sort, and exit. Classifier outputs are string, `null`, or propagated error. Candidate selection returns string array in lane order, not lexically sorted. Optional fields are absent unless a custom default or applicable file creates them. Assignment order in assembled record: `licenses` first, custom keys in schema order, then `licenseFile`, `licenseText`, `copyright`, then `noticeFile`; updates do not move existing keys. Exact sentinel literals: `Undefined` for falsy classifier input, `null` for no match; `UNKNOWN` is initial and F-005 final fallback, `UNLICENSED` is F-005 private override. [SA-01] [SA-02]

**Failure output contract**, derived from code: with fixture `/audit/desk`, no enabled debug output or CLI warning, each failure below prevents the scan callback and rendering. Stdout is exactly `""`; exit is `1`; stderr includes the exact error type and message below, followed by LF. Native stack, source excerpts and runtime decorations are excluded from byte parity. These are supported modern V8/POSIX assumptions, not captured executions; other V8 versions can use different TypeError wording. An earlier independently emitted CLI warning or debug output remains. No `Found error` or `no license file found for: ...` is added. [SA-01]

| Fixture change / exact precondition | Error type and message |
|---|---|
| Set a manifest `license` to `{"type":7}` | `TypeError: str.replace is not a function` |
| Set manifest `licenses` to `[null]` and remove truthy singular `license` | `TypeError: Cannot read properties of null (reading 'type')` |
| Set manifest `licenses` to `[{"type":7}]`, remove truthy singular `license`, and provide a regular candidate | `TypeError: moduleInfo.licenses.indexOf is not a function` |
| Set manifest `readme:7`, `description:"Present"`, and use a truthy normalized package path, even if license is known | `TypeError: json.readme.toLowerCase is not a function` |
| g's direct fallback selects existing `/audit/desk/node_modules/g/README.md` and opening is denied | `Error: EACCES: permission denied, open '/audit/desk/node_modules/g/README.md'` |
| g's direct fallback selects a directory `/audit/desk/node_modules/g/README.md` | `Error: EISDIR: illegal operation on a directory, read` — required baseline; **uncertain** as to historical native runtime wording. This fallback does not test `isFile`. |
| d's directory exists but enumeration is denied | `Error: EACCES: permission denied, scandir '/audit/desk/node_modules/d'` |
| d's `NOTICE` disappears after listing but before lstat | `Error: ENOENT: no such file or directory, lstat '/audit/desk/node_modules/d/NOTICE'` |
| d's LICENSE is regular at lstat but a required read is denied | `Error: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'` |

A known license with text and copyright disabled can avoid reading a candidate; absent fallback README or absent package directory skips the respective operation without diagnostic. A candidate that is a directory or symlink is skipped without diagnostic, even if the symlink points to a readable regular file; a regular NOTICE is never read, so its unreadability alone does not fail. `MIT\n` has a rejected SPDX probe, then the first LF is removed and the regex returns `MIT*`, with no logged parser error. [SA-01]

**Multi-NOTICE fixture**, derived from code: in d, keep baseline LICENSE and add regular `NOTICE` (`"notice\n"`), `NOTICE.md` (`"markdown notice\n"`), and `notice.txt` (`"plain notice\n"`); add directory `notice.zip`, symlink `notice.zzz` → `notice.txt`, and regular `notice.txt.bak` (`"not a NOTICE entry\n"`). Assume the actual unsorted filesystem entry vector is `["LICENSE","NOTICE","NOTICE.md","notice.txt","notice.txt.bak","notice.zip","notice.zzz","package.json"]`. Candidate notices in order are `["NOTICE","NOTICE.md","notice.txt","notice.zip","notice.zzz"]`; `.bak` is excluded. The first three are regular, the final two not; the final relative field is exactly `"noticeFile":"node_modules/d/notice.txt"` and the absolute version is `"/audit/desk/node_modules/d/notice.txt"`. Reverse the positions of `notice.txt` and `NOTICE.md` and the latter wins. This remains true with `"noticeFile":false`; there is no NOTICE content read. LICENSE fields remain as in baseline. [SA-02]

For realistic fixture `/audit/desk` with schema `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`, `--relativeLicensePath`, no CSV: evidence for all records is as follows. JSON strings show exact escaping; `—` means no evidence-generated primary file/notice field. Records include installed-but-undeclared `extra`; missing and opt are absent because F-004 resolves them. Final f and i shown in brackets are F-005 outcomes, not produced by F-003. [SA-02]

**Independently supplied normalized evidence inputs:** test F-003 directly with the twelve rows below, without invoking F-004 or a package resolver. Set root `json.path` to `/audit/desk`; each row's normalized `path` is `/audit/desk` for desk and `/audit/desk/node_modules/<name>` for every other row, including `/audit/desk/node_modules/@team/a`. All paths exist as directories. Each row starts with `licenses:"UNKNOWN"` and custom defaults `licenseText:"none",copyright:"none"`; `licenseFile` and `noticeFile` are absent. `licenseFile`, `licenseText` and `copyright` are included, custom format is truthy, `_args.csv` is false, and `relativeLicensePath` is true. Unlisted `license` or `licenses` manifest properties are absent. Unless given otherwise, normalized `readme` is `"ERROR: No README data found!"`, exact `README.md` does not exist, and the only directory entry is regular `package.json`. The table specifies evidence-relevant normalized input, not a reconstruction of other metadata fields. [SA-01] [SA-02]

| Package | Normalized manifest license data | Directory entries and file contents beyond `package.json` |
|---|---|---|
| `@team/a@1.0.0` | `license:{"name":"ISC"}` | none |
| `b@1.0.0` | `licenses:[{"type":"BSD-3-Clause","name":"ignore"},"MIT"]` | none |
| `c@1.0.0` | `licenses:[{"type":"Public Domain"}]` | none |
| `d@1.0.0` | `license:"See license in NOT-A-CANDIDATE.txt"` | regular `LICENSE` bytes `"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"`; regular `NOTICE` bytes `"notice\n"` |
| `desk@1.0.0` | `license:"MIT OR ISC"` | none |
| `dev@1.0.0` | `license:"ISC"` | none |
| `e@1.0.0` | `license:"unmatched text"` | directory `LICENSE`; regular `COPYING` bytes `"GNU GENERAL PUBLIC LICENSE\nVersion 2, test\n"` |
| `extra@1.0.0` | `license:"BSD-2-Clause"` | none |
| `f@1.0.0` | `license:"MIT"`; `private:true` | none |
| `g@1.0.0` | absent; normalized `readme:"# G\n\nA report uses MIT terms.\n"` | regular `Readme.md` with the same bytes as `readme`; regular `LICENSE` bytes `"ISC\n"` |
| `h@1.0.0` | `license:"https://example.org/terms"` | none |
| `i@1.0.0` | `license:"unmatched"` | none |

For d, e, and g, the listed candidate lanes are distinct, so the order of directory entries within each lane does not alter this example. The selected candidate vectors are respectively `["LICENSE"]`, `["LICENSE","COPYING"]`, and `["LICENSE","Readme.md"]`. The output table below is the complete evidence-field projection of these twelve direct inputs; F-004 is not required to construct or execute this fixture. [SA-01] [SA-02]

| package | F-003 licenses | primary file | licenseText | copyright | notice |
|---|---|---|---|---|---|
| `@team/a@1.0.0` | `ISC` | — | `none` | `none` | — |
| `b@1.0.0` | `["BSD-3-Clause","MIT"]` | — | `none` | `none` | — |
| `c@1.0.0` | `Public Domain` | — | `none` | `none` | — |
| `d@1.0.0` | `Apache*` | `node_modules/d/LICENSE` | `"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\""` | `Copyright D. Second line*` | `node_modules/d/NOTICE` |
| `desk@1.0.0` | `MIT OR ISC` | — | `none` | `none` | — |
| `dev@1.0.0` | `ISC` | — | `none` | `none` | — |
| `e@1.0.0` | `GPL-2.0*` | — | `none` | `none` | — |
| `extra@1.0.0` | `BSD-2-Clause` | — | `none` | `none` | — |
| `f@1.0.0` | `MIT` [final `UNLICENSED`] | — | `none` | `none` | — |
| `g@1.0.0` | `MIT*` | `node_modules/g/LICENSE` | `ISC` | `none` | — |
| `h@1.0.0` | `Custom: https://example.org/terms` | — | `none` | `none` | — |
| `i@1.0.0` | `null` [final `UNKNOWN`] | — | `none` | `none` | — |

### Algorithm Fidelity

SPDX dependency: `spdx-expression-parse` 3.0.1 with identifier/deprecated sets 3.0.24 and exceptions 2.5.0. A replacement MUST match the Source-Dependency Contracts in [SA-03]: literal spaces only; token attempts `WITH`, `AND`, `OR`, `(`, `)`, `:`, `+`, `DocumentRef-` id, `LicenseRef-` id, standard/deprecated identifier or exception; atoms are parenthesized, document/license reference, or standard identifier; standard license allows `+` then optional `WITH` exception; AND binds above OR, both right-associate; reject trailing syntax. Successful probe returns original text, not AST. Example `MIT AND ISC OR BSD-2-Clause` passes unchanged; `MIT OR` fails the probe and falls through to `MIT*`. The scanner/parser error is caught in classification, not emitted. [SA-01] [SA-03]

Probe `spdxExpressionParse(str || '')` first; catch all probe errors; if truthy run `str.replace('\n','')`, removing only first LF. A truthy non-string can throw at replace. Then first matching predicate wins: [SA-01]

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


**Manifest and file sequence** [SA-01] [SA-02]:

| Step | Exact rule and worked input → output |
|---|---|
| 1 | Initial `licenses:"UNKNOWN"`; take `json.license || json.licenses || undefined`. Truthy nonempty array: map object to `type || name`, string unchanged, all other types to undefined; null object element throws; collapse exactly one element once. `[{type:"Public Domain"}]` → `Public Domain`; `[]` → initial `UNKNOWN`. |
| 2 | Truthy non-array object with truthy `type || name`: classify that value. Truthy string: classify it. Other truthy shapes leave current value. No truthy data: classify readme and assign only if truthy (classifier called twice on success). `license:"unmatched"` → `null`; absent license + README `A report uses MIT terms.` → `MIT*`. |
| 3 | Before README classification, if `json.path` is truthy, readme is falsy or contains `no readme data found` case-insensitively, and exact joined `README.md` exists, reload it. Truthy path plus placeholder and `README.md` = `ISC\n` → `ISC*`; falsy path with the same placeholder → no reload and `UNKNOWN`; truthy path with readme `MIT` → no reload and `MIT`. |
| 4 | In input directory order select first filename per regex lane: `/^LICENSE$/`, `/^LICENSE\-\w+$/`, `/^LICENCE$/`, `/^LICENCE\-\w+$/`, `/^COPYING$/`, `/^README$/`; test `path.basename(filename,path.extname(filename)).toUpperCase()`. Append matches in lane order. Example `['COPYING','LICENSE','README']` → `['LICENSE','COPYING','README']`; `['TODO']` → `[]`. |
| 5 | For each candidate in that order, lstat and process only regular files, never symlinks. Reclassify content iff `!licenses || licenses.indexOf('UNKNOWN') > -1 || licenses.indexOf('Custom:') === 0`. On arrays, indexOf checks elements, not substrings. `Custom: X` + file `Apache License` → `Apache*`; `MIT*` + `ISC\n` → `MIT*`; `['UNKNOWN','MIT']` allows reclassification, `['UNKNOWN*','MIT']` does not. A null result allows next candidate; `Undefined` blocks it. |
| 6 | Only original candidate index `0` can write included licenseFile, text, copyright, even if not regular. Primary path is absolute or root-relative per flag. Empty candidate 0 gives `Undefined`; directory candidate 0 plus `COPYING` at 1 can yield `GPL-2.0*` with no primary file. |
| 7 | For notices uppercase filename, then basename, then `.replace(path.extname(filename),'')`, compare `NOTICE`, lstat regular, update `noticeFile` each match; last wins, regardless of include. Example ordered `NOTICE`, `NOTICE.txt` → path to `NOTICE.txt`; no matching regular file → unchanged. |
| 8 | With included text and truthy custom format, when `_args && !_args.csv`, use `content.trim()`, otherwise `content.replace(/"/g,"'").replace(/\r?\n|\r/g," ").trim()`. Falsy cached content is reread. `a\n"b"\n` → `a\n"b"` non-CSV; CSV → `a 'b'`. False include or falsy custom → no generated text. |
| 9 | Copyright: normalize CRLF to LF, split on `\n\n`; retain paragraphs `value.startsWith('opyright',1)` but not `value.startsWith('opyright notice',1)` or `value.startsWith('opyright and related rights',1)`; then keep `index === 0 || value !== list[0]`. If any remain, first replace each `\n` with `. ` and trim, append `*` if more than one. `Copyright A\n\nCopyright A\n\nCopyright B` → `Copyright A*`; `Copyright notice X` alone → no assignment. Included + truthy custom are required. |

### Key Entities

- **License evidence**: manifest, README and ordered candidate file content leading to a scalar, array, null or unchanged initial sentinel.
- **Candidate**: path and original lane index, regular-file status, content and optional notice designation.
- **Custom format**: inclusion predicates and fallback values consumed from F-002/F-004.

## Source Test Cases

`R` denotes source project root; test names and values are the Analyzer inventory's exact assertions, not strengthened. For function-export rows, type assertions apply to the corresponding test seam. FR-001–FR-008 and Stories 1–3 cover these cases. [SA-04]

| ID | Source test name | Function or command under test | Exact input and exact expected value |
|---|---|---|---|
| TC-001 | should export a function | `licenseFiles` | `typeof licenseFiles` equals `'function'` |
| TC-002 | no files | `licenseFiles` | `[]` → `[]` |
| TC-003 | no license files | `licenseFiles` | `['.gitignore','.travis.yml','TODO']` → `[]` |
| TC-004 | one license candidate | `licenseFiles` | `['LICENSE','.gitignore','src']` → `['LICENSE']` |
| TC-005 | multiple license candidates detected in the right order | `licenseFiles` | `['COPYING','.gitignore','LICENCE','LICENSE','src','README']` → `['LICENSE','LICENCE','COPYING','README']` |
| TC-006 | extensions have no effect | `licenseFiles` | `['LICENCE.txt','.gitignore','src']` → `['LICENCE.txt']` |
| TC-007 | lower/upper case has no effect | `licenseFiles` | `['LiCeNcE','.gitignore','src']` → `['LiCeNcE']` |
| TC-008 | LICENSE-MIT gets matched | `licenseFiles` | `['LICENSE','.gitignore','LICENSE-MIT','src']` → `['LICENSE','LICENSE-MIT']` |
| TC-009 | only the first LICENSE-* file gets matched | `licenseFiles` | `['license-foobar.txt','.gitignore','LICENSE-MIT']` → `['license-foobar.txt']` |
| TC-010 | should export a function | `license` | `typeof license` = `'function'` |
| TC-011 | undefined check | `license` | `undefined` → `'Undefined'` |
| TC-012 | MIT check | `license` | `'asdf\nasdf\nasdf\nPermission is hereby granted, free of charge, to any'` → `'MIT*'` |
| TC-013 | MIT word check | `license` | `'asdf\nasdf\nMIT\nasdf\n'` → `'MIT*'` |
| TC-014 | Non-MIT word check | `license` | `'prefixMIT\n'` ≠ `'MIT*'` |
| TC-015 | GPL word check | `license` | `'GNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989'` → `'GPL-1.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991'` → `'GPL-2.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007'` → `'GPL-3.0*'` |
| TC-016 | Non-GPL word check | `license` | same three inputs prefixed `pre` → respectively ≠ `'GPL-1.0*'`, `'GPL-2.0*'`, `'GPL-3.0*'` |
| TC-017 | LGPL word check | `license` | `'GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, June 1991'` → `'LGPL-2.0*'`; `'GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, February 1999'` → `'LGPL-2.1*'`; `'GNU LESSER GENERAL PUBLIC LICENSE\nVersion 3, 29 June 2007'` → `'LGPL-3.0*'` |
| TC-018 | BSD check | `license` | `'asdf\nRedistribution and use in source and binary forms, with or without\nasdf\n'` → `'BSD*'` |
| TC-019 | BSD-Source-Code check | `license` | `'asdf\nRedistribution and use of this software in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nasdf\n'` → `'BSD-Source-Code*'` |
| TC-020 | BSD word check | `license` | `'asdf\nasdf\nBSD\nasdf\n'` → `'BSD*'` |
| TC-021 | Non-BSD word check | `license` | `'prefixBSD\n'` ≠ `'BSD*'` |
| TC-022 | Apache word check | `license` | `'asdf\nasdf\nApache License\nasdf\n'` → `'Apache*'` |
| TC-023 | Non-Apache word check | `license` | `'prefixApache License\n'` ≠ `'Apache*'` |
| TC-024 | WTF check | `license` | `'DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE'` → `'WTFPL*'` |
| TC-025 | WTF word check | `license` | `'asdf\nasdf\nWTFPL\nasdf\n'` → `'WTFPL*'` |
| TC-026 | Non-WTF word check | `license` | `'prefixWTFPL\n'` ≠ `'WTFPL*'` |
| TC-027 | ISC check | `license` | `'asdfasdf\nThe ISC License\nasdfasdf'` → `'ISC*'` |
| TC-028 | Non-ISC word check | `license` | `'prefixISC\n'` ≠ `'ISC*'` |
| TC-029 | ISC word check | `license` | `'asdf\nasdf\nISC\nasdf\n'` → `'ISC*'` |
| TC-030 | CC0-1.0 word check | `license` | `'The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n'` → `'CC0-1.0*'` |
| TC-031 | Public Domain check | `license` | `'Public Domain'`, `'public domain'`, `'Public domain'` → `'Public Domain'` each |
| TC-032 | License at URL check | `license` | `'http://example.com/foo'` and `'See license at http://example.com/foo'` → `'Custom: http://example.com/foo'`; `'https://example.com/foo'` → `'Custom: https://example.com/foo'` |
| TC-033 | License at file check | `license` | `'See license in LICENSE.md'`, `'SEE LICENSE IN LICENSE.md'` → `'Custom: LICENSE.md'` each |
| TC-034 | Check for null | `license` | `'this is empty, hi'` → `null` |
| TC-035 | SPDX licenses / should parse a basic SPDX license | `license` | `'MIT'`, `'LGPL-2.0'`, `'Apache-2.0'`, `'BSD-2-Clause'` → equal input each |
| TC-036 | SPDX licenses / should parse more complicated license expressions | `license` | `'(GPL-2.0+ WITH Bison-exception-2.2)'`, `'LGPL-2.0 OR (ISC AND BSD-3-Clause+)'`, `'Apache-2.0 OR ISC OR MIT'` → equal input each |
| TC-037 | should recognise a custom license at a url (should treat license file over custom urls) | `init` | historically installed `locale` under R/node_modules (manifest/content not indexed) → first row `licenses == 'MIT*'` |
| TC-038 | should recognise a custom license at a url (should treat URLs as custom licenses) | `init` | `tests/fixtures/custom-license-url`: `{"name":"custom-license","version":"0.0.0","license":"http://example.com/dummy-license"}` → any row licenses exactly `Custom: http://example.com/dummy-license` |
| TC-039 | should recognise a custom license in a file | `init` | `tests/fixtures/custom-license-file`: `{"name":"custom-license","version":"0.0.0","license":"See License in MY-LICENSE.md"}` → any row licenses exactly `Custom: MY-LICENSE.md` |
| TC-040 | as absolute paths (should output the location of the license files) | `init` | start R → each defined licenseFile starts with `path.join(__dirname,'../')` |
| TC-041 | as relative paths when using relativeLicensePath | `init` | start R, `relativeLicensePath:true` → each licenseFile first character is not `/` |
| TC-042 | should output copyright statements when configured in custom format | `init` | R, `{copyright:'',email:false,licenseFile:false,licenseText:false,publisher:false}` → has `abbrev@1.0.9` and its copyright `Copyright (c) Isaac Z. Schlueter and Contributors` |

## Success Criteria

- **SC-001**: Every source test case above passes its listed assertion.
- **SC-002**: Every classification rule and the fallback are exercised, including an overlapping-rule collision and an SPDX passthrough.
- **SC-003**: All twelve realistic fixture intermediate evidence rows and all three acceptance stories match exactly.
- **SC-004**: Both path modes, skipped first candidate, CSV/non-CSV text, and notice overwrite behavior match their worked examples.

## Assumptions and Open Questions

- The normalized manifest and resolved directory inputs come from F-004; paths and schema from F-001/F-002. F-007 owns complete report examples and all output sink bytes. [SA-01] [SA-02]
- Historical `locale` and `abbrev@1.0.9` fixture bytes were not recovered. For an assertion-preserving synthetic `locale` replacement use manifest `{"name":"locale","version":"0.1.0","license":"http://example.org/terms"}` and regular LICENSE `"Permission is hereby granted, free of charge, to any\n"`: `Custom: http://example.org/terms` → `MIT*`. Version and bytes are fixture assumptions, not recovered history. [SA-04]
- For the historical copyright assertion use synthetic manifest `{"name":"abbrev","version":"1.0.9","license":"ISC"}` and regular LICENSE `"Copyright (c) Isaac Z. Schlueter and Contributors\n"` with the source-test custom format: copyright → `Copyright (c) Isaac Z. Schlueter and Contributors`. This is not a claim about original bytes. The indexed private fixture README is exactly `"Module README\n"` (14 ASCII bytes); F-005 turns its private record into `UNLICENSED`. [SA-04]
- Failure wording and filesystem error numbers follow the explicit modern V8/POSIX baseline above; no source was run. The required EISDIR message is `Error: EISDIR: illegal operation on a directory, read`; its historical runtime form is marked **uncertain**. The filesystem enumeration order in the multi-NOTICE example is an input assumption, not a sorting guarantee. [SA-01] [SA-02]
- Untested worked examples above, including the ISC/MIT collision, e candidate index, g README collision, CSV transformation and repeated copyright, are **derived from code**. [SA-05]
