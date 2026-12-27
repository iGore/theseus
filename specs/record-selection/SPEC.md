# Feature Specification: Normalize and Select Records

**Created**: 2026-12-27  
**Status**: Draft  
**Input**: F-007 — Normalize and select records.

## Scope

Normalize F-006 records, sort and select them by unknown, license, package and private options, and return the selected map and scan error to F-008. F-006 owns extraction, F-008 owns policy failures, and F-009/F-010 own rendering and delivery. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Normalize records (Priority: P1)

An auditor receives sorted records with private and missing licenses normalized. **Why this priority**: all downstream reports depend on these values. **Independent Test**: pass the input in the collision example below and compare the entire map. [SA-002]

1. **Given** `{"p@1":{"licenses":"Apache-2.0","private":true},"q@1":{"licenses":null}}` and no flags, **When** selected, **Then** the map is `{"p@1":{"licenses":"UNLICENSED","private":true},"q@1":{"licenses":"UNKNOWN"}}`. [SA-002]
2. **Given** `{"p@1":{"licenses":"MIT","private":false}}` without private exclusion, **When** selected, **Then** the map remains `{"p@1":{"licenses":"MIT","private":false}}`. [SA-002]
3. **Given** the realistic fixture below, **When** no selection flags are supplied, **Then** the entire selected map is the complete post-selection map in Output Contract below, including undeclared `shared@1.0.0` and `spare@1.0.0` and excluding unmet `ghost` and `unmet`. [SA-003]

### User Story 2 - Find uncertain licenses (Priority: P2)

An auditor focuses on guessed and unknown licenses. **Why this priority**: these need manual review. **Independent Test**: apply the flags to the named realistic fixture. [SA-002] [SA-003]

1. **Given** the realistic fixture and `onlyunknown:true`, **When** selected, **Then** the exact keys are `["kappa@1.0.0","local@1.0.0","mono@1.0.0","theta@1.0.0"]`, with licenses respectively `"Apache*"`, `"MIT*"`, `"UNKNOWN"`, `"ISC*"`. [SA-003]
2. **Given** `{"a@1":{"licenses":["MIT*","ISC"]},"b@1":{"licenses":"MIT*"},"c@1":{"licenses":"Undefined"}}` and `unknown:true,onlyunknown:true`, **When** selected, **Then** the result is `{"b@1":{"licenses":"UNKNOWN"}}`: array `indexOf("*")` does not match `"MIT*"`. [SA-002]

### User Story 3 - Restrict records (Priority: P3)

An auditor excludes licenses or packages. **Why this priority**: focused reports avoid irrelevant records. **Independent Test**: apply each restriction to the fixture and compare the complete key list and unchanged records. [SA-002]

1. **Given** the realistic fixture and `exclude:"MIT, BSD"`, **When** selected, **Then** the exact keys are `["devtool@1.0.0","gamma@1.0.0","kappa@1.0.0","letter@1.0.0","mono@1.0.0","shared@1.0.0","spare@1.0.0","theta@1.0.0"]`; every record is exactly its corresponding record in the complete fixture map. This exercises SPDX expression satisfaction and BSD expansion. [SA-003] [SA-004]
2. **Given** the realistic fixture with `packages:"app@1.0.0;gamma@1.0.0",excludePackages:"alpha@1.0.0",excludePrivatePackages:true`, **When** selected, **Then** the keys are `["app@1.0.0","beta@1.0.0","deep@1.0.0","devtool@1.0.0","kappa@1.0.0","letter@1.0.0","local@1.0.0","mono@1.0.0","shared@1.0.0","spare@1.0.0","theta@1.0.0"]`, with records unchanged: blacklist supersedes whitelist, then private removal applies. [SA-003]
3. **Given** `{"a@1":{"licenses":["MIT","UNKNOWN"]},"b@1":{"licenses":"MIT"}}` and `exclude:"MIT"`, **When** selected, **Then** the result is `{"a@1":{"licenses":["MIT","UNKNOWN"]}}`; the UNKNOWN member inserts the record despite the MIT match. [SA-002]
4. **Given** the indexed SPDX correction tables and `en-US` stable collation, **When** correcting `MTI`, `terms for CERN-OHL-P`, and `terms for libselinux`, **Then** the respective results are `"MIT"`, `"CERN-OHL-P-2.0"`, and `null`. These are correction-library results, not primary license classifications. [SA-004]
5. **Given** the post-flatten map `{"a@1":{"licenses":42}}`, `unknown:true` and `exclude:","`, **When** selection starts, **Then** tokenization throws on null `.map` before normalization can call `42.indexOf`; with `exclude` absent, normalization instead throws because `licenses.indexOf` is not a function. Derived from code; this is a controlled selection-stage input, not a claim about a particular manifest. [SA-002]
6. **Given** the modified `/scan` fixture in the error table below, **When** scanning with `--exclude MIT`, **Then** the undefined member of beta's multi-element license array causes an uncaught TypeError, stdout is empty and exit status is 1. [SA-002] [SA-005]
7. **Given** the unchanged `/scan` fixture, **When** `--onlyunknown --packages missing@1.0.0` is used, **Then** the post-filter result is empty without a no-packages error; with the `/scan` pre-filter fixture variant below and `--onlyunknown`, the same empty report is accompanied by the no-packages error. [SA-002] [SA-003]

### Edge Cases

- `onlyunknown` producing an empty sorted selection creates a no-packages error; a later license or package filter producing empty output does not create one. [SA-002]
- `exclude:","` fails on `.map` of null; an invalid-only exclusion can fail parsing `"(  )"` when a nonmatching record has a correctable license. Undefined array members can fail on `.indexOf`. [SA-005]
- Scoped IDs are exact keys: input `{"@scope/a@1":{"licenses":"MIT"},"a@1":{"licenses":"ISC"}}`, `packages:"@scope/a@1"` yields `{"@scope/a@1":{"licenses":"MIT"}}`. [SA-002]

## Requirements

### Functional Requirements

- **FR-001**: MUST perform the ordered normalization and sorting below with JavaScript truthiness, string/array `indexOf`, UTF-16 lexical sorting and property order. Example `licenses:null` → `"UNKNOWN"`; `"Undefined"` remains `"Undefined"`. [SA-002]
- **FR-002**: MUST unconditionally override `licenses` on any truthy resulting record `private` with `"UNLICENSED"` before all filters, even if a valid declared or inferred license exists and `excludePrivatePackages` is absent. Example `{licenses:"MIT",private:"yes"}` → `{licenses:"UNLICENSED",private:"yes"}`; `{licenses:"MIT",private:false}` stays unchanged. [SA-002] [SA-006]
- **FR-003**: MUST implement `unknown` and `onlyunknown` exactly as below; `{"a@1":{"licenses":"ISC*"}}` with both true → `{"a@1":{"licenses":"UNKNOWN"}}`. [SA-002]
- **FR-004**: MUST implement the complete exclusion rule below, matching indexed `spdx-correct` 3.2.0 and `spdx-satisfies` 4.0.1 including parser tables, correction ordering, upgrades, recursive comparison and quirks in `specs/ANALYSIS.md` § SPDX transformations. Example `"MIT OR ISC"` is excluded by `"MIT, BSD"`; `"ISC"` is retained. [SA-002] [SA-004]
- **FR-005**: MUST apply exact semicolon package lists without trimming, the blacklist-from-filtered override, then private exclusion. Example `packages:"a@1",excludePackages:"b@1"` on `a@1,b@1,c@1` yields `a@1,c@1`, not just `a@1`. [SA-002]
- **FR-006**: MUST preserve the pre-exclusion empty error and unchecked errors in the error examples; MUST NOT invent an error after subsequent filters empty the result. [SA-002] [SA-005]
- **FR-007**: MUST satisfy the source assertions TC-001–TC-014 with the historical fixture qualifications below. [SA-007]
- **FR-008**: MUST tokenize a truthy exclusion after flatten but before sorting, license normalization and the sorted-empty check; MUST defer SPDX classification and application until after that check. Empty mapped tokens are retained, and token classification executes even when the sorted map is empty. Example `exclude:","` throws on `.map` before `unknown:true` can inspect a truthy numeric license; `exclude:" "` tokenizes to `[""]`, then correction throws `Error("Invalid argument. Expected non-empty string.")` after the empty check. [SA-002] [SA-004]

### Output Contract

Input is the F-006 ordered map, resolver error, and optional `color`, `unknown`, `onlyunknown`, `exclude`, `packages`, `excludePackages`, `excludePrivatePackages`. Output is `(error or null, restricted ordered map)` passed onward after F-008; no independent successful stream, rendered format, separator, indentation, or newline belongs to this slice. Selection does not project fields. Record field order and conditional presence are exactly `specs/package-records/SPEC.md` § Output Contract: `licenses`, optional `private`, `repository`, `url`, `publisher`, `email`, `dependencyPath`, custom keys, `path`, `licenseFile`, `licenseText`, `copyright`, `noticeFile`, subject to insertion and overwrite rules there; integer-index own keys precede other keys. Rewrites retain existing field position. [SA-002] [SA-006]

Keys sort by JS UTF-16 `Object.keys(data).sort()` before normalization; subsequent filtered maps preserve visit order, with mixed UNKNOWN arrays inserted on the UNKNOWN visit. Exact sentinel values are `"UNLICENSED"` for truthy private, `"UNKNOWN"` for falsy license or qualifying guessed license under `unknown`, and `"Undefined"` remains distinct. If color is active, only sentinel assignments use `chalk.bold.red` and its actual capability, not other values. [SA-002]

**Realistic fixture:** all `/scan` inputs and exact bytes are in `specs/ANALYSIS.md` § Realistic fixture; options are `start:/scan`, `relativeLicensePath:true`, custom format `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}`, no color or selection flags. The following is the complete **post-selection** map, sorted by UTF-16 package ID. In the F-006 input gamma has `licenses:"Apache-2.0"` and mono has `licenses:null`; F-007 rewrites them to `"UNLICENSED"` and `"UNKNOWN"` respectively without moving fields. Includes installed undeclared shared and spare, excludes ghost and unmet. It is an in-memory object, not rendered text: no header or newline. Derived from code. [SA-003] [SA-006]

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


**Controlled errors** (debug off, no handler; runtime-owned stack/excerpts/banner excluded): [SA-005]

| Input | stdout | stderr semantic line | Exit |
|---|---|---|---|
| Empty `/empty`, `--json --no-color`, no filters | `"{}\n\n"` | `"Found error\nError: No packages found in this path..\n"` | 0 |
| `/scan` realistic fixture, `--json --no-color --exclude ','` | `""` | modern Node: `"TypeError: Cannot read properties of null (reading 'map')\n"` | 1 |
| `/scan` fixture, `--json --no-color --exclude 'Public Domain'` | `""` | modern Node: `"TypeError: Cannot read properties of null (reading 'type')\n"` | 1 |
| `/scan` undefined-member mutation below, `--start /scan --json --no-color --exclude MIT` | `""` | modern Node: `"TypeError: Cannot read properties of undefined (reading 'indexOf')\n"` | 1 |
| API-only call `checker.init({start:"/empty",exclude:" "}, callback)` below | `""` | `"Error: Invalid argument. Expected non-empty string.\n"` | 1 |

Native TypeError spelling is runtime-dependent; these are representative modern-Node semantic lines, not universal byte claims. The invalid-only example reaches correctable alpha before any matching invalid term. For post-filter emptiness, input `{"a@1":{"licenses":"MIT"}}`, `exclude:"MIT"` → callback `(null,{})`; no no-packages error. [SA-002] [SA-004] [SA-005]

**Undefined-member mutation, derived from code:** keep every `/scan` fixture file unchanged except replace `node_modules/beta/package.json` with the exact UTF-8 bytes `{"name":"beta","version":"1.0.0","url":{"web":"https://beta.example"},"licenses":["ISC",42]}\n`. Invoke `--start /scan --json --no-color --relativeLicensePath --customPath /scan/format.json --exclude MIT`, debug off. F-006 maps beta's declaration to `["ISC",undefined]` without singleton unwrapping; no beta evidence file changes it. Alpha and app are excluded normally; beta's first member does not match MIT, and its second member throws on `.indexOf`. No callback or report occurs. The exact stream/status contract is the corresponding error-table row; runtime-owned stack/excerpts/banner are excluded. [SA-002] [SA-003] [SA-005]

**API-only whitespace exclusion, derived from code:** in a plain Node subprocess with debug disabled, no uncaught-exception handler or preloads, invoke `checker.init({start:"/empty",exclude:" "}, function (err, records) { console.log("CALLBACK", err, records); })`, where `/empty` exists and has no files or installed modules. The callback is not invoked. Tokenization yields `[""]`, then sorting sets the no-packages error, then correction of the empty exclusion token throws before the callback. Stdout `""`; stderr semantic heading `"Error: Invalid argument. Expected non-empty string.\n"`; exit `1`, excluding runtime stack/excerpts/banner. This is a direct library call, not a CLI invocation; CLI parsing trims the whitespace option. [SA-002] [SA-004] [SA-005]

**Empty-result fixture variants, derived from code:** use the unchanged `/scan` fixture and argument vector `["--start","/scan","--json","--no-color","--relativeLicensePath","--customPath","/scan/format.json","--onlyunknown","--packages","missing@1.0.0"]`: four records survive the pre-filter, then package selection removes all; callback `(null,{})`, stdout `"{}\n\n"`, stderr `""`, exit 0. For a runnable pre-filter-empty variant, keep all `/scan` files and directory types unchanged except replace these four complete UTF-8 manifest bodies, each followed by exactly one LF:

```text
node_modules/kappa/package.json
{"name":"kappa","version":"1.0.0","license":"MIT"}
node_modules/local/package.json
{"name":"local","version":"1.0.0","license":"MIT"}
node_modules/mono/package.json
{"name":"mono","version":"1.0.0","license":"MIT"}
node_modules/theta/package.json
{"name":"theta","version":"1.0.0","license":"MIT"}
```

Run argument vector `["--start","/scan","--json","--no-color","--relativeLicensePath","--customPath","/scan/format.json","--onlyunknown"]`, debug off, no policy or handler. The four former guessed/unknown records now retain declared `"MIT"`; their evidence files do not override it. No other record matches `onlyunknown`, including private gamma normalized to `"UNLICENSED"`; callback `(Error("No packages found in this path.."),{})`, stdout `"{}\n\n"`, semantic stderr `"Found error\nError: No packages found in this path..\n"`, exit `0`, excluding runtime stack/excerpts/banner. [SA-002] [SA-003] [SA-005]

### Algorithm Fidelity

Execute all steps in order; no match means identity unless stated. [SA-002]

1. After flatten, tokenize truthy `exclude` with `options.exclude.match(/([^\\\][^,]|\\,)+/g).map(...)`; for each match apply `.replace(/\\,/g,',').replace(/^\s+|\s+$/g,'')` in order, retaining mapped empty strings. A null match throws at `.map`; no sorting, normalization, empty check or SPDX operation has occurred. Falsy `exclude` bypasses tokenization.
2. Sort `Object.keys(data)` in UTF-16 lexical order. For each record, truthy `private` assigns optionally `chalk.bold.red("UNLICENSED")`; then falsy `licenses` assigns optionally `chalk.bold.red("UNKNOWN")`. Then if `unknown && licenses && licenses !== "UNKNOWN" && licenses.indexOf("*") > -1`, assign optionally red `"UNKNOWN"`. If `onlyunknown`, keep iff `licenses.indexOf("*") > -1 || licenses.indexOf("UNKNOWN") > -1`; else keep. String `indexOf` is substring; array `indexOf` is whole-element equality. If this sorted map is empty, replace resolver error with `Error("No packages found in this path..")`; do not test emptiness again.
3. If tokenized `exclude` is falsy, use the sorted map unchanged. Otherwise, even with no sorted records, run `exclude.map(transformBSD).filter(spdxIsValid)` for valid tokens, then independently `exclude.map(transformBSD).filter(invert(spdxIsValid))` for invalid tokens. `transformBSD` replaces exact `"BSD"` with `"(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"`; strict validity is `spdxCorrect(s) === s`. Create `"( " + valid.join(" OR ") + " )"` even when valid is empty.
4. Visit records in sorted order. If licenses is falsy keep. Otherwise visit every member of `[].concat(licenses)`. If member contains `"UNKNOWN"`, insert the record immediately and never remove that insertion. Otherwise if member contains `"*"`, drop its final character, whether or not that character is `*`; then expand exact `"BSD"` as above. If the transformed member exactly matches an invalid token, set matched. Otherwise, if `spdxCorrect(member)` is truthy and `spdxSatisfies(spdxCorrect(member),spdxExcluder)` is truthy, set matched. Visit remaining members even after a match. If never matched, insert the record. An invalid-only excluder can throw in SPDX parsing; do not silently make it an empty match.
5. If truthy `packages`, build a map of exact keys found in `packages.split(";")`, without trimming. If truthy `excludePackages`, **replace** that result with a new selection from the license-filtered map excluding exact `excludePackages.split(";")` keys, also without trimming. Finally if `excludePrivatePackages`, iterate filtered keys and delete entries with truthy `private` from current selection if present.
6. Pass the original resolver error unless replaced in step 2, plus the selected map, to F-008; on success callback receives `(err || null, restricted)`.

**Dependency fidelity:** Apply the complete indexed SPDX parser/identifier/exception tables and the `spdx-correct` and `spdx-satisfies` contract in `specs/ANALYSIS.md` § SPDX transformations, including correction ordering, upgrade rules, noncanonical `endsWith`, exact exceptions and recursive AND/OR order. `mit` corrects to `MIT` but fails strict token validity; `Apache*` is shortened to `Apache` then corrects to `Apache-2.0`; `Public Domain` corrects to null; `UNLICENSED` corrects to `Unlicense`. These are not a replacement for the complete indexed data and algorithm. [SA-004]

**Correction pipeline:** Input must be a nonempty string after trimming, otherwise throw `Error("Invalid argument. Expected non-empty string.")`. Try parsing as-is, then after removing terminal `+`, then the 27 transformations below, then transpositions with parse and transformations, then direct fallback, then transpositions with fallback; on no match return `null`. Unless `upgrade:false`, append `-only` to exact `GPL-1.0`, `LGPL-1.0`, `AGPL-1.0`, `GPL-2.0`, `LGPL-2.0`, `AGPL-2.0`, `LGPL-2.1`; replace final `+` by `-or-later` for exact `GPL-1.0+`, `GPL-2.0+`, `GPL-3.0+`, `LGPL-2.0+`, `LGPL-2.1+`, `LGPL-3.0+`, `AGPL-1.0+`, `AGPL-3.0+`; append `-or-later` to exact `GPL-3.0`, `LGPL-3.0`, `AGPL-3.0`. All other values remain unchanged. [SA-004]

#### Complete spdx-correct ordered tables [SA-004]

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

Indexed evidence: `/workspace/node_modules/spdx-correct/index.js` (installed **3.2.0**) and `/workspace/node_modules/spdx-license-ids/index.json` (installed **3.0.24**). The latter is the **current** 708-ID table; deprecated IDs and exception names are not inputs to fallback table generation. Both files were fetched in full through CodeGraphContext. The lists below were derived from the returned literals/data, not by executing the source module.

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


**Worked edge examples, derived from code:** [SA-002] [SA-004]

- Collision: `{licenses:"MIT*",private:true}` with `unknown:true` → `"UNLICENSED"`, not `"UNKNOWN"`; private runs first. With private false the same input → `"UNKNOWN"`.
- `exclude:"BSD, Public Domain"` on the realistic fixture removes beta, deep, spare; exact remaining keys are `alpha, app, devtool, gamma, kappa, letter, local, mono, shared, theta` each with suffix `@1.0.0`, in that order. With `exclude:"MIT"` beta and alpha are removed, while deep remains.
- `exclude:"Apache License\\, Version 2.0"` and a sole record `{licenses:"Apache License, Version 2.0"}` → `{}` by exact invalid-token match; the same record with `exclude:"MIT"` remains. For `"MIT*x"` with `exclude:"MIT"`, the final `x` is removed, not `*`, before correction; it is not equivalent to dropping the star.
- Input `{"a@1":{"licenses":"MIT"},"b@1":{"licenses":"ISC"}}`, `packages:"a@1; b@1"` → only `a@1`; `packages:"a@1;b@1"` → both. Input `{"p@1":{"licenses":"MIT","private":true}}`, `excludePrivatePackages:true` → `{}` with null error; false retains `p@1` with `"UNLICENSED"`.
- Empty input, no flags → `(Error("No packages found in this path.."),{})`; input `{"a@1":{"licenses":"MIT"}}` with `onlyunknown:true` has the same result. Input with `licenses:"UNKNOWN"` and `onlyunknown:true` retains that record and does not create this error.

### Key Entities

- **Package record:** F-006 dynamic ordered fields, keyed by exact package ID. [SA-006]
- **License exclusion:** escaped-comma token list partitioned into strict-valid and invalid SPDX terms. [SA-002]
- **Selection:** ordered map and possibly pre-filter error carried to policy. [SA-002]

## Source Test Cases

`ROOT=path.join(__dirname,'../')`; `INIT=checker.init`; relative fixture paths are source literals. Historical installed graph and package bytes are unavailable; predicates below are assertions, not a claim of replay. FR-007 covers all rows. [SA-007]

| ID | Source test name | Function or command | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should restrict the output to the provided packages | spawnSync | root `--json --packages 'readable-stream@1.1.14;y18n@3.2.1'` | parsed stdout keys exactly `['readable-stream@1.1.14','y18n@3.2.1']` |
| TC-002 | should exclude provided excludedPackages from the output | spawnSync | root `--json --excludePackages 'readable-stream@1.1.14;spdx-satisfies@4.0.0;y18n@3.2.1'` | each of those three IDs is absent |
| TC-003 | should exclude private packages from the output | spawnSync | cwd `tests/fixtures/privateModule`, `--json --excludePrivatePackages` | parsed key count `0` |
| TC-004 | should parse local without unknown / should give us results | INIT | `{start:ROOT,unknown:true}` | output truthy and key count `> 20` |
| TC-005 | should parse local with unknown and excludes / should exclude MIT and ISC licensed modules from results | `parseAndExclude` | `('../',"MIT, ISC",result)`, no unknown flag | no truthy `.licenses === "MIT"` or `"ISC"` |
| TC-006 | should parse local with excludes containing commas / should exclude a license with a comma from the list | INIT | start `./fixtures/excludeWithComma`, exclude `"Apache License\\, Version 2.0"` | no truthy `.licenses === "Apache License, Version 2.0"` |
| TC-007 | should parse local with BSD excludes / should exclude BSD-3-Clause | INIT | start `./fixtures/excludeBSD`, exclude `"BSD"` | no truthy `.licenses === "BSD-3-Clause"` |
| TC-008 | should parse local with Public Domain excludes / should exclude Public Domain | INIT | start `./fixtures/excludePublicDomain`, exclude `"Public Domain"` | no truthy `.licenses === "Public Domain"` |
| TC-009 | should not exclude Custom if not specified in excludes / should exclude Public Domain | INIT | start `./fixtures/custom-license-file`, exclude `"MIT"` | at least one truthy `.licenses === "Custom: MY-LICENSE.md"` |
| TC-010 | should parse local and handle private modules / should reconise private modules | INIT | start `./fixtures/privateModule`, no private flag | some truthy license has `.indexOf("UNLICENSED") >= 0` |
| TC-011 | error handler / should init without errors | INIT | `{start:ROOT,development:true}` | `err == null` |
| TC-012 | error handler / should init with errors (npm packages not found) | INIT | `{start:'C:\\'}` | `util.isError(err)` truthy |
| TC-013 | should only list UNKNOWN or guessed licenses successful / so we check if there is no license with a star or UNKNOWN found | INIT | `{start:ROOT,onlyunknown:true}` | every record has truthy licenses and `.indexOf('UNKNOWN') !== -1` or `.indexOf('*') !== -1` |
| TC-014 | should only list UNKNOWN or guessed licenses with errors (argument missing) / so we check if there is no license with a star or UNKNOWN found | INIT | `{start:ROOT,production:true}`, no onlyunknown | same all-record predicate equals `false` |

## Success Criteria

- **SC-001**: All 14 source assertion predicates are preserved; controlled examples produce the exact selected maps and errors specified.
- **SC-002**: The realistic fixture retains all 13 records without flags and exactly the listed records for each specified filter.
- **SC-003**: Tests cover each rule, collision, opposite branch and error example above without executing the source.

## Assumptions

- Fixture records and derived outcomes are static CodeGraphContext-backed analysis, not a source execution. [SA-003]
- The reference ordering of equal-length correction patterns assumes stable sort and `en-US` collation; source `localeCompare` leaves locale and options implicit, and Node/ICU are not pinned. Implementations targeting a different collation must preserve the actual source comparator rather than silently substitute bytewise sorting. [SA-004]
- Fallback generation uses the indexed current `spdx-license-ids` 3.0.24 708-ID table, excluding deprecated IDs and exception names; no live SPDX registry is assumed. [SA-004]
- F-006 supplies the exact preselection fields and preserves JS property identity and order; `unknown` may already have caused `dependencyPath` insertion there. [SA-006]
- Controlled CLI stream examples use debug disabled, no preload or exception handler and no policy flags; Node version is not pinned. [SA-005]
- Historical graph-dependent source tests are preserved as predicates; missing historical bytes are not substituted by the current dependency installation. TC-012 is a historical path assertion, not a cross-platform target requirement. [SA-007]

## Open Questions / Analyzer Gate

- Native TypeError wording and complete runtime stack differ across Node versions; preserve failure kind and application-determined operation, not a guessed universal byte string. [SA-005]
- Full historical installed graph and package bytes needed for literal replay of TC-001/002/004/005/011/013/014 are unavailable. [SA-007]
- The previously reported SPDX table gate is resolved by the complete tables and comparison rules above; locale-dependent ordering remains the explicit assumption below. [SA-004]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-007.
- **SA-002**: CodeGraphContext-backed `specs/ANALYSIS.md` §§ Selection and policy, Output Field Contract.
- **SA-003**: `specs/ANALYSIS.md` § Realistic fixture and its selection traces.
- **SA-004**: `specs/ANALYSIS.md` § Source-Dependency Contracts, SPDX transformations.
- **SA-005**: `specs/ANALYSIS.md` §§ Diagnostics and Exit Codes, F-005 diagnostics, SPDX transformations.
- **SA-006**: `specs/package-records/SPEC.md` §§ Output Contract, Algorithm Fidelity; `specs/ANALYSIS.md` § Input-Field Inventory.
- **SA-007**: `specs/ANALYSIS.md` §§ Source Test Inventory, Untested behaviour.
