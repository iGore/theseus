# Feature Specification: License classification and filename candidates

**Created**: 2026-12-26  
**Status**: Draft  
**Input**: F-004 — License classifier and filename candidates.

## Scope

Two independent functions: classify a supplied license value, and select candidate filenames from an ordered list. No file reading, record construction, CLI report rendering, private override, filtering, policy, or file delivery; those belong to F-006–F-010. [SA-001: ANALYSIS §Function Inventory, §Value-Transformation Tables]

## User Scenarios & Testing

### User Story 1 - Classify license text (Priority: P1)

A caller obtains the unchanged valid SPDX expression or the first applicable text guess. **Why**: this establishes the license value. **Independent Test**: call classifier directly on the cases below. [SA-001]

1. **Given** `MIT OR ISC`, **When** classified, **Then** the result is exactly `MIT OR ISC`. [SA-002: ANALYSIS §Source-Dependency Contracts, SPDX transformations]
2. **Given** `The ISC License MIT`, **When** classified, **Then** `ISC*` wins over `MIT*`. [SA-001]
3. **Given** `this is empty, hi`, **When** classified, **Then** the result is null. [SA-003: ANALYSIS §Source Test Inventory, Classifier unit tests]
4. **Given** `LGPL-2.0 OR (ISC AND BSD-3-Clause+)`, **When** classified, **Then** it is returned unchanged. [SA-002, SA-003]
5. **Given** truthy numeric input `42`, **When** SPDX validation fails and replacement is attempted, **Then** a TypeError occurs; the function does not convert it to a string. [SA-004: ANALYSIS §Diagnostics and Exit Codes]

### User Story 2 - Select candidate names (Priority: P2)

A caller gets at most one filename for each ordered name category. **Why**: later extraction needs deterministic candidates. **Independent Test**: supply a list without accessing a filesystem. [SA-001]

1. **Given** `["COPYING","LICENCE","LICENSE","README"]`, **When** selected, **Then** `["LICENSE","LICENCE","COPYING","README"]` is returned. [SA-005: ANALYSIS §Source Test Inventory, Filename unit tests]
2. **Given** `["license-foobar.txt","LICENSE-MIT"]`, **When** selected, **Then** `["license-foobar.txt"]` is returned; input order breaks the bucket tie. [SA-005]

### Edge Cases

- Empty, undefined and other falsy inputs classify as `Undefined`; no-match truthy strings classify as null. [SA-001]
- Exactly the first LF is removed, with no trim; file matching removes only the final extension, and matches case-insensitively by uppercasing. The first matching entry wins even if a later consumer discovers it is not a regular file. [SA-001, SA-006: ANALYSIS §Record construction]
- Exceptions from the SPDX parser are swallowed; an invalid truthy non-string lacking `replace` throws TypeError. Exact native error spelling is runtime-dependent; the helper itself emits no stdout/stderr and specifies no exit code. [SA-002, SA-004]

## Requirements

### Functional Requirements

- **FR-001**: Implement the complete ordered classifier table below, including first valid SPDX passthrough, first-LF removal, first-match precedence, falsy handling and null fallback. All classifier test rows TC-010–TC-036 apply. [SA-001, SA-003]
- **FR-002**: Preserve the observable acceptance behavior of indexed `spdx-expression-parse` 3.0.1 and its indexed SPDX identifier, deprecated identifier and exception data: `node_modules/spdx-license-ids/index.json` and `node_modules/spdx-license-ids/deprecated.json` (spdx-license-ids 3.0.24), and `node_modules/spdx-exceptions/index.json` (spdx-exceptions 2.5.0), including scanner/parser quirks described in ANALYSIS §Source-Dependency Contracts / SPDX transformations. Do not silently substitute correction for validation. Example `MIT OR ISC` → `MIT OR ISC`; `Public Domain` → `Public Domain` via fallback. [SA-002]
- **FR-003**: Apply the six filename bucket rules below in order; retain the first matching supplied name per bucket, preserving its original spelling. All filename tests TC-001–TC-009 apply. [SA-001, SA-005]
- **FR-004**: A truthy value without a callable `replace` after parser rejection MUST raise a TypeError; it MUST NOT be converted to `Undefined` or null. Example `42` → TypeError. [SA-004]

### Output Contract

Classifier returns a single string or null, or raises TypeError for the specified invalid type; filename selector returns an array of original input names, ordered by the six buckets, max six entries. Neither function emits a report, headers, fields, streams, newline, or process exit; those are downstream. Examples: `"MIT"` → `"MIT"`; `"unrecognized terms"` → null; `["COPYING","LICENSE"]` → `["LICENSE","COPYING"]`. [SA-001, SA-003, SA-005]

### Algorithm Fidelity

The complete source table follows; regexes use JavaScript semantics. [SA-001]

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


### Worked examples (derived from code)

- Rule collision: `"The ISC License MIT"` → `"ISC*"`; `"MIT"` → `"MIT"` because valid SPDX is checked before heuristics. Invalid `"MIT text"` → `"MIT*"`.
- First-LF: `"MI\nT"` → `"MIT*"` after replacement (the original is not valid SPDX); `"MI\n\nT"` → null because only one LF is removed.
- URL precedence: `"SEE LICENSE IN file http://example.com/a"` → `"Custom: http://example.com/a"`; `"SEE LICENSE IN file"` → `"Custom: file"`.
- Candidate fixture: `["COPYING","LICENCE.txt","LICENSE-MIT","LICENSE","README.md","license-other.txt","LICENCE-APACHE","unrelated"]` → `["LICENSE","LICENSE-MIT","LICENCE.txt","LICENCE-APACHE","COPYING","README.md"]`; `[]` → `[]`.
- Realistic ANALYSIS fixture classification inputs/results, in package-ID order: alpha `"MIT OR ISC"` → `"MIT OR ISC"`; app `"MIT"` → `"MIT"`; deep `"BSD-3-Clause"` → unchanged; gamma `"Apache-2.0"` → unchanged; kappa README `"Apache License\n\nAutomatic detection.\n"` → `"Apache*"`; letter `"See license in MY-LICENSE.md"` → `"Custom: MY-LICENSE.md"`; local URL `"https://license.example/terms"` → `"Custom: https://license.example/terms"`, later candidate text `"Permission is hereby granted, free of charge, to any\n"` → `"MIT*"`; mono `"unrecognized terms"` → null; shared `"ISC"` → `"ISC"`; spare `"Public Domain"` → `"Public Domain"`; theta `"unknown declaration"` → null, COPYING `"The ISC License\n"` → `"ISC*"`. Beta and devtool declaration arrays bypass this classifier; they are owned by F-006. Private override and final UNKNOWN are F-007. Candidate selections: alpha `["LICENSE","NOTICE.txt","package.json"]` → `["LICENSE"]`; kappa `["README.md","package.json"]` → `["README.md"]`; local `["LICENSE","package.json"]` → `["LICENSE"]`; theta `["LICENSE","COPYING","package.json"]` → `["LICENSE","COPYING"]` even though LICENSE is a directory. [SA-001, SA-006, SA-007: ANALYSIS §Output Field Contract realistic fixture]

### Key Entities

- **License value**: JavaScript value supplied to the classifier; ordinarily text, returns string or null. [SA-001]
- **Candidate list**: ordered input filenames, mapped to at most one original name per pattern bucket. [SA-001]

## Source Test Cases

Each row is covered by FR-001 or FR-003, including export function checks; `≠` preserves the source's weaker assertion rather than inventing an exact source-test assertion. No source was run. [SA-003, SA-005]


All assertions are `assert.deepEqual(licenseFiles(input), expected)` unless noted.

| ID | Source test name | Exact input → asserted value (function identified by section) |
|---|---|---|
| TC-001 | should export a function | `assert.equal(typeof licenseFiles, 'function')` |
| TC-002 | no files | `[] → []` |
| TC-003 | no license files | `['.gitignore','.travis.yml','TODO'] → []` |
| TC-004 | one license candidate | `['LICENSE','.gitignore','src'] → ['LICENSE']` |
| TC-005 | multiple license candidates detected in the right order | `['COPYING','.gitignore','LICENCE','LICENSE','src','README'] → ['LICENSE','LICENCE','COPYING','README']` |
| TC-006 | extensions have no effect | `['LICENCE.txt','.gitignore','src'] → ['LICENCE.txt']` |
| TC-007 | lower/upper case has no effect | `['LiCeNcE','.gitignore','src'] → ['LiCeNcE']` |
| TC-008 | LICENSE-MIT gets matched | `['LICENSE','.gitignore','LICENSE-MIT','src'] → ['LICENSE','LICENSE-MIT']` |
| TC-009 | only the first LICENSE-* file gets matched | `['license-foobar.txt','.gitignore','LICENSE-MIT'] → ['license-foobar.txt']` |

### Classifier unit tests (`tests/license.js`, F-004)

Inputs below are JS string literals (`\n` is an actual LF at runtime). Each arrow is `assert.equal(license(input),expected)`, or `assert.notEqual` where `≠` shown.

| ID | Source test name | Exact input → asserted value (function identified by section) |
|---|---|---|
| TC-010 | should export a function | `assert.equal(typeof license,'function')` |
| TC-011 | undefined check | `undefined → 'Undefined'` |
| TC-012 | MIT check | `'asdf\nasdf\nasdf\nPermission is hereby granted, free of charge, to any' → 'MIT*'` |
| TC-013 | MIT word check | `'asdf\nasdf\nMIT\nasdf\n' → 'MIT*'` |
| TC-014 | Non-MIT word check | `'prefixMIT\n' ≠ 'MIT*'` |
| TC-015 | GPL word check | `'GNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989' → 'GPL-1.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991' → 'GPL-2.0*'`; `'GNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007' → 'GPL-3.0*'` |
| TC-016 | Non-GPL word check | `'preGNU GENERAL PUBLIC LICENSE \nVersion 1, February 1989' ≠ 'GPL-1.0*'`; `'preGNU GENERAL PUBLIC LICENSE \nVersion 2, June 1991' ≠ 'GPL-2.0*'`; `'preGNU GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007' ≠ 'GPL-3.0*'` |
| TC-017 | LGPL word check | `'GNU LIBRARY GENERAL PUBLIC LICENSE\nVersion 2, June 1991' → 'LGPL-2.0*'`; `'GNU LESSER GENERAL PUBLIC LICENSE\nVersion 2.1, February 1999' → 'LGPL-2.1*'`; `'GNU LESSER GENERAL PUBLIC LICENSE \nVersion 3, 29 June 2007' → 'LGPL-3.0*'` |
| TC-018 | BSD check | `'asdf\nRedistribution and use in source and binary forms, with or without\nasdf\n' → 'BSD*'` |
| TC-019 | BSD-Source-Code check | `'asdf\nRedistribution and use of this software in source and binary forms, with or without modification, are permitted provided that the following conditions are met:\nasdf\n' → 'BSD-Source-Code*'` |
| TC-020 | BSD word check | `'asdf\nasdf\nBSD\nasdf\n' → 'BSD*'` |
| TC-021 | Non-BSD word check | `'prefixBSD\n' ≠ 'BSD*'` |
| TC-022 | Apache word check | `'asdf\nasdf\nApache License\nasdf\n' → 'Apache*'` |
| TC-023 | Non-Apache word check | `'prefixApache License\n' ≠ 'Apache*'` |
| TC-024 | WTF check | `'DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE' → 'WTFPL*'` |
| TC-025 | WTF word check | `'asdf\nasdf\nWTFPL\nasdf\n' → 'WTFPL*'` |
| TC-026 | Non-WTF word check | `'prefixWTFPL\n' ≠ 'WTFPL*'` |
| TC-027 | ISC check | `'asdfasdf\nThe ISC License\nasdfasdf' → 'ISC*'` |
| TC-028 | Non-ISC word check | `'prefixISC\n' ≠ 'ISC*'` |
| TC-029 | ISC word check | `'asdf\nasdf\nISC\nasdf\n' → 'ISC*'` |
| TC-030 | CC0-1.0 word check | `'The person who associated a work with this deed has dedicated the work to the public domain by waiving all of his or her rights to the work worldwide under copyright law, including all related and neighboring rights, to the extent allowed by law.\n\nYou can copy, modify, distribute and perform the work, even for commercial purposes, all without asking permission.\n' → 'CC0-1.0*'` |
| TC-031 | Public Domain check | `'Public Domain'`, `'public domain'`, `'Public domain'` → `'Public Domain'` each |
| TC-032 | License at URL check | `'http://example.com/foo'` and `'See license at http://example.com/foo'` → `'Custom: http://example.com/foo'`; `'https://example.com/foo' → 'Custom: https://example.com/foo'` |
| TC-033 | License at file check | `'See license in LICENSE.md'`, `'SEE LICENSE IN LICENSE.md'` → `'Custom: LICENSE.md'` each |
| TC-034 | Check for null | `'this is empty, hi' → null` |
| TC-035 | SPDX licenses / should parse a basic SPDX license | `'MIT'`, `'LGPL-2.0'`, `'Apache-2.0'`, `'BSD-2-Clause'` each → input unchanged |
| TC-036 | SPDX licenses / should parse more complicated license expressions | `'(GPL-2.0+ WITH Bison-exception-2.2)'`, `'LGPL-2.0 OR (ISC AND BSD-3-Clause+)'`, `'Apache-2.0 OR ISC OR MIT'` each → input unchanged |

## Success Criteria

- **SC-001**: Every source test assertion in the table passes against the corresponding helper.
- **SC-002**: All 17 ordered classification branches and all six filename buckets have deterministic test coverage, including fallback and collision.
- **SC-003**: The realistic fixture transformations above reproduce every listed result exactly.

## Assumptions

- Evidence is the indexed source snapshot and its installed dependency versions, not a claim that the historical dependency set was locked or executed. [SA-002: ANALYSIS §Dependency Notes]
- Filename inputs are directory entries as supplied by the caller; selector does not check file type or read file contents. [SA-001, SA-006]
- Native runtime diagnostic spelling is not pinned; the TypeError kind and failure condition are the contract. [SA-004]

## Open Questions / Analyzer Gate

- No open Analyzer gate for the SPDX tables: ANALYSIS §Source-Dependency Contracts and §Dependency Notes identify the indexed data paths and versions above. [SA-002]
- The complete CC0 regex is shown above as captured in ANALYSIS. Source-specific JS regex matching and path basename/extname semantics must be preserved; no external source execution is implied. [SA-001]
