# Feature Specification: License, Metadata and File Derivation (F-004)

**Created**: 2026-10-26  
**Status**: Draft — selected acceptance baseline `static-compat-v1`; historical byte parity not guaranteed  
**Input**: User description: "Write specs/license-metadata-file-derivation/SPEC.md F-004. Every unconditional override MUST be explicit FR owned here. No live source run/install; own SPEC only. Go."

## Scope and Evidence

Own R-004/T-04/UC-02,03 from [USE-CASES.md F-004](../USE-CASES.md): normalized package node → ordered metadata/license record, classifier and candidate helpers, file reads/README mutation, and scan-final sentinel normalization. Go is the target language, not a reason to change source semantics. F-003 supplies normalized logical nodes, traversal/dedup/pruning, root base path and lexical key sorting; F-002 supplies options; F-009 supplies effective ordered custom format. F-005 owns filtering (including onlyunknown and private exclusion), F-006 rendering/key coloring, F-007 delivery/export. This slice does not install/execute the source or implement a registry client.

Evidence IDs below refer to [ANALYSIS.md](../ANALYSIS.md): **E-004** index.js derivation/final normalization, **E-005** complete classifier/candidates, **E-006** classifier/candidate assertions, **E-007** metadata/custom tests, **G-006** static missing-field/classifier expectations, **P-001..013** source-derived override probes and complete expected records. Source pin: `de6e9a42513aa38a58efc6b202ee5281ed61f486` (25.0.1). CodeGraphContext `find_code(query='flatten',repo_path='/workspace')` reconfirmed `lib/index.js:27` and `init:261`, including metadata overrides and final normalization; graph source truncation is supplemented by Analyzer E-004/E-005 and pinned `source/lib/index.js:135-231`. Empty graph edges are not evidence of absent behavior.

Relevant files (references only; this stage owns this SPEC alone): `source/lib/{index,license,license-files}.js`, `source/tests/{license,license-files-test,test}.js`, [classifier-values.json](../fixtures/recorded/classifier-values.json), [asserted-lines.json](../fixtures/recorded/asserted-lines.json), [PROVENANCE.md](../fixtures/recorded/PROVENANCE.md), [override-probes.json](../fixtures/probes/override-probes.json).

Acceptance authority is [SPECS.md — Superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility), superseding historical strict-parity blocker language. Use [fixture README](../fixtures/source-derived/README.md), [manifest.json](../fixtures/source-derived/manifest.json), [coverage.json](../fixtures/source-derived/coverage.json) and Analysis “Source-derived compatibility fixture handoff”. Expectations are source-derived, never executed/authenticated captures or target-generated expectations. No phase PASS is implied.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Identify declared and inferred licenses (Priority: P1)

An auditor obtains exact SPDX expressions or explicitly guessed/custom/missing results without losing string-versus-array semantics.

**Why this priority**: License identity is the primary audit result.

**Independent Test**: Feed normalized isolated nodes and classifier inputs without invoking resolver/rendering; assert typed values and branch order.

**Acceptance Scenarios**:

1. **Given** classifier input `LGPL-2.0 OR (ISC AND BSD-3-Clause+)`, **When** classified, **Then** return that exact unchanged string, not `ISC*`. [E-005, G-006; FR-004]
2. **Given** classifier input `this is empty, hi`, **When** classified directly, **Then** return null; **Given** undefined input, **When** classified, **Then** return string `Undefined`. [G-006; FR-004]
3. **Given** license array `[{"type":"MIT"},"The ISC License"]` and no files, **When** derived, **Then** licenses is `["MIT","The ISC License"]`, not classified member-by-member; a sole `"MIT"` collapses to string `MIT`. [E-004; FR-005]
4. **Given** private true and declared MIT, **When** scan-final normalization runs with unknown false or true, **Then** licenses is `UNLICENSED` with color disabled in both cases. [P-001; FR-014]

### User Story 2 — Discover installed license and notice files (Priority: P2)

An auditor enriches records from installed files, including custom license URLs, text and copyright.

**Why this priority**: File-only evidence and provenance make audits useful beyond package declarations.

**Independent Test**: Materialize probe directories and feed their normalized nodes; compare file selection, record and mutated README without requiring the resolver.

**Acceptance Scenarios**:

1. **Given** readme `ERROR: No README data found!`, no metadata and disk README.md `Permission is hereby granted, free of charge, to any\n`, **When** derived, **Then** mutate node.readme to those exact bytes decoded as UTF-8 and set licenses `MIT*`. [P-003; FR-006]
2. **Given** license `http://example.com/license` and regular LICENSE containing `The ISC License\n`, **When** derived without flags, **Then** licenses becomes `ISC*` and licenseFile is `<ROOT>/LICENSE`. [P-004; FR-008, FR-009]
3. **Given** candidate LICENSE is a directory and LICENCE is a regular file containing `The ISC License`, initial licenses UNKNOWN and truthy custom format, **When** derived, **Then** licenses becomes `ISC*` but no candidate-derived licenseFile/licenseText/copyright is assigned. [E-004/E-005; FR-007..011]
4. **Given** regular LICENSE content `  "A"\r\nB\rC  ` and customFormat `{}`, **When** derived with original options csv true or with no `_args`, **Then** licenseText is `'A' B C`; with `_args={}` it is `"A"\r\nB\rC`. [E-004; FR-010]
5. **Given** regular NOTICE and customFormat `{"noticeFile":false,"private":"yes"}`, absent input private and declared MIT, **When** derived/finalized, **Then** noticeFile is `<ROOT>/NOTICE`, private is `yes`, licenses is `UNLICENSED` with color disabled. [P-006; FR-012, FR-014]

### User Story 3 — Preserve metadata precedence and custom projection (Priority: P3)

An auditor receives metadata in the source's mutation order, including flag-less overrides.

**Why this priority**: Integration consumers depend on provenance, types and stable output order.

**Independent Test**: Derive one normalized node with an ordered custom format and assert ordered field/value pairs.

**Acceptance Scenarios**:

1. **Given** url.web `https://first.example` and author.url `https://author.example`, **When** derived without flags, **Then** url is `https://author.example`. [P-002; FR-002]
2. **Given** real path `<ROOT>`, license MIT and format `{"path":"fake","licenses":false}`, **When** derived, **Then** path is `<ROOT>` and licenses is MIT despite suppression. [P-005; FR-003, FR-005]
3. **Given** repository.url `git+ssh://git@github.com/a/b.git`, **When** derived, **Then** repository is `https://github.com/a/b`; given absent repository/author and no format, **Then** no repository/publisher/email/url defaults are invented. [E-004, G-006; FR-002]
4. **Given** each P-001..013 normalized-node/tree/config input, **When** derivation and final normalization run with its fixed original options, **Then** the actual ordered record map equals its complete `input-records.json` and every `assertions.json` assertion holds at its named pre-final/final/mutation seam, rather than merely rendering the expected map. [E-004; Analysis override coverage audit; static-compat-v1 manifest]
5. **Given** P-011's file and projected text, **When** original options contain csv false, **Then** actual licenseText is `"A"\r\nB\rC`; **Given** P-011-csv's original csv true options, **When** derived, **Then** actual licenseText is `'A' B C`, overwriting `projected-text` in both cases. [E-004; P-011/P-011-csv; FR-010]

### Edge Cases

- Array `indexOf` is exact member search: `["MIT*","ISC"]` is not starred by final unknown replacement; `["*","ISC"]` is. Single-member arrays collapse first. [E-004]
- Missing metadata plus missing readme yields `Undefined`, not UNKNOWN; unrecognized string metadata yields null then final UNKNOWN unless file fallback succeeds. Empty metadata array is truthy and leaves initialized UNKNOWN; it is not readme fallback. [E-004/E-005]
- Candidate symlinks are not regular files; first candidate's type failure does not promote a later file to index 0. Last regular NOTICE in supplied directory order wins. [E-004/E-005]
- Unsupported nonstring classifier inputs can throw on `.replace`; null array members can throw on `.type`. Do not silently stringify or convert such failures into callback errors. Filesystem/type errors remain fatal-path inputs to F-008. [E-004/E-005]

## Requirements *(mandatory)*

### Functional Requirements

Every output FR references **G-006** and the source-derived `static-compat-v1` Output Contract below at their documented scopes. The fixture mapping binds producing-stage assertions to full records; fixtures do not authenticate historical outputs.

- **FR-001**: System MUST initialize ordered record `licenses:'UNKNOWN'`, then insert `private:true` iff input private is truthy; MUST preserve mutations/insertion order in Output Contract. Example `{private:1}` → initial `{licenses:'UNKNOWN',private:true}`. Traversal admission/deletion remains F-003. [E-004, G-006]
- **FR-002**: System MUST perform repository and author/url assignments in Algorithm Fidelity order, with strict-false include gates. Truthy author.url MUST overwrite prior url.web **without any flag**. Missing author/repository MUST NOT create defaults. Example url.web A + author.url B → B; repository `git@github.com:a/b.git` → `https://github.com/a/b`. [E-004, G-006, P-002]
- **FR-003**: System MUST consume F-009 strict-false include/projection semantics before actual path assignment, allowing custom strings/defaults to overwrite prior derived fields. Truthy string actual path MUST overwrite projected/default path when included, **without any flag**. Example format path `fake` + node.path `/real` → `/real`; format private `yes` + absent input private → private `yes`. Reassignments MUST NOT move existing keys. [E-004, G-006, P-005/P-006]
- **FR-004**: System MUST implement the complete ordered classifier below, including successful SPDX unchanged passthrough, case sensitivity, first-LF-only removal and null fallback. It MUST replicate `spdx-expression-parse ^3.0.0` validation using complete selected identifier/deprecated/exception tables and grammar, not common-license whitelisting or spdx-correct. Example `MIT` → `MIT`, `Apache 2` fails validation and yields null under heuristics, `The ISC License` → `ISC*`. B-002 selects static-compat-v1 with documentary parser reference 3.0.0; Architect MUST disclose full implementation/table versions, not claim recovered historical provenance. [E-005/E-006, G-006; Analysis Source-Dependency Contracts]
- **FR-005**: System MUST select `json.license || json.licenses || undefined`, apply metadata/array/readme rules below, and collapse only one-element resulting arrays. License assignments MUST ignore include(licenses); licenses:false MUST NOT suppress initialized, derived or final licenses. Example both license MIT and licenses ISC → MIT; `license:[]` → initialized UNKNOWN; `license:["MIT"]` → MIT even with format licenses:false. [E-004, G-006, P-005]
- **FR-006**: System MUST, **without any flag and even when declared license exists**, replace absent readme or readme containing case-insensitive `no readme data found` with existing `<path>/README.md` UTF-8 contents, mutating the input node before classification. It MUST use readme classification only without truthy metadata. Example P-003 → mutated README and MIT*; MIT metadata + same placeholder/file → readme mutates but licenses stays MIT. [E-004, G-006, P-003]
- **FR-007**: System MUST enumerate an existing path, select candidate groups/NOTICE names exactly as below and use lstat regular-file checks (not symlink following). Example entries `["LICENSE-z","LICENSE-a","README.md","LICENSE"]` → `["LICENSE","LICENSE-z","README.md"]`. No lexical sort, recursive walk or later-per-group retry. [E-004/E-005/E-006, G-006]
- **FR-008**: System MUST classify each regular candidate's UTF-8 content iff current licenses is falsy, indexOf('UNKNOWN') > -1, or indexOf('Custom:') === 0, **without any controlling CLI flag**. It MUST replace even with null; later candidates may retry. For arrays, indexOf is exact member search. Example Custom URL + ISC LICENSE → ISC*; known MIT + ISC LICENSE → MIT; `["UNKNOWN","MIT"]` permits replacement whereas `["UNKNOWN-extra","MIT"]` does not. [E-004, G-006, P-004]
- **FR-009**: System MUST attach licenseFile only for regular candidate **index 0**, when included, independently of whether classification was needed, overwriting any projected licenseFile without a controlling flag. Use path.relative(basePath,file) iff basePath truthy, otherwise joined file path. relativeLicensePath MUST affect licenseFile/noticeFile only, not path/dependencyPath. Example root `/p`, file `/p/LICENSE` → `LICENSE` with basePath `/p`, `/p/LICENSE` otherwise; projected `projected-file` → `<ROOT>/LICENSE` in P-010. [E-004/E-007, G-006, P-004/P-010]
- **FR-010**: System MUST derive licenseText from regular index-0 file iff customFormat truthy and include(licenseText), overwriting projected text without requiring a CLI flag, using exact branch below. Example `  "A"\r\nB  ` → `'A' B` in csv/no-_args branch, `"A"\r\nB` with noncsv original options. Empty custom object is truthy. P-011/P-011-csv explicitly replace `projected-text`. [E-004, G-006, P-011/P-011-csv]
- **FR-011**: System MUST derive copyright from the same regular index-0 file iff customFormat truthy and included, overwriting projected copyright without requiring a CLI flag when matching paragraphs exist, using the complete paragraph algorithm below. Example `Copyright A\nline\n\nCopyright B` → `Copyright A. line*`, replacing `projected-copyright` in P-012; `Copyright A\n\nCopyright A` → `Copyright A`; no matching paragraphs → no new assignment (retain any projected value). [E-004/E-007, G-006, P-012]
- **FR-012**: System MUST assign each regular NOTICE path in directory order, last wins, **ignoring include(noticeFile) and requiring no flag**. Example format noticeFile:false + NOTICE → `<ROOT>/NOTICE`; with entries NOTICE then NOTICE.txt, both regular, result `<ROOT>/NOTICE.txt`. [E-004/E-005, G-006, P-006]
- **FR-013**: System MUST add dependencyPath=json.path iff unknown truthy, even undefined, before projection. Example unknown:true + absent path → present undefined-valued dependencyPath internally (omitted in JSON); custom projection may subsequently overwrite it. [E-004, G-006]
- **FR-014**: After F-003 sorts records and before F-005 selects them, system MUST apply final normalization in order: truthy **record.private** → UNLICENSED; falsy licenses → UNKNOWN; unknown truthy and licenses != literal UNKNOWN and indexOf('*') > -1 → UNKNOWN. Each sentinel assignment invokes chalk.bold.red iff parsed color truthy; global chalk support is independently observable. Private override MUST apply with known license and no unknown/excludePrivatePackages flag, including custom-projected private. Examples P-001 and P-006 → UNLICENSED; null → UNKNOWN; MIT* + unknown true → UNKNOWN; `["MIT*","ISC"]` remains array. No include gate suppresses these writes. [E-004, G-006, P-001/P-006; chalk dependency contract]
- **FR-015**: System MUST preserve typed absent/undefined/null/string/array values, JS truthiness, Object.keys enumeration and filesystem UTF-8 decoding/path semantics at this boundary, not coerce all licenses to strings or use unordered Go-map emission. Example array unsupported number `17` maps to undefined (JSON array member null); two such members stay `[undefined,undefined]` internally. Throws and malformed configurations MUST NOT be silently normalized to empty objects. [E-004/E-005, G-006; Analysis builtins contract]

### Output Contract

**Golden baseline and limits**: G-006 and [classifier-values.json](../fixtures/recorded/classifier-values.json) contain static test expectations, **not authenticated captures**. Verbatim examples from that file:

```json
{"sourceLine":11,"inputKind":"undefined","expected":"Undefined"}
{"sourceLine":151,"input":"this is empty, hi","expected":null}
{"sourceLine":159,"input":"MIT","expected":"MIT"}
{"sourceLine":173,"input":"Apache-2.0 OR ISC OR MIT","expected":"Apache-2.0 OR ISC OR MIT"}
```

G-006 verbatim renderer substring is `"foo","",""` for `{foo:{}}`; it is **not** a scan record or a complete stream oracle. The selected complete-record baseline is now `fixtures/source-derived/cases/P-*`: source-derived expectations, **not authenticated historical goldens**. Verbatim P-011 `input-records.json`:

```json
{
  "probe-license-text@1.0.0": {
    "licenses": "MIT",
    "licenseText": "\"A\"\r\nB\rC",
    "path": "<ROOT>",
    "licenseFile": "<ROOT>/LICENSE"
  }
}
```

For every row below, paths are under [cases/](../fixtures/source-derived/cases/). Materialize the referenced normalized node, tree and ordered config from the manifest (fresh empty directory even for an empty tree); run actual derivation, then normalization; compare the complete ordered map to that case's `input-records.json` and test `assertions.json` at its named seam. Repeat cases P-001-unknown/P-011-csv use their manifest inputs/options and complete records, not a nonexistent assertions file. `<ROOT>` is a consistent symbolic POSIX root substitution in inputs and expected values/bytes, not observation normalization. Every FR inherits this complete baseline where applicable; G-006 and additional structural assertions cover branches without P fixtures. [Analysis fixture handoff/override coverage audit]

| Case | Actual producing-stage assertion (in addition to full record equality) | FRs |
|---|---|---|
| P-001; P-001-unknown | private known MIT → UNLICENSED with unknown false/true; repeat adds dependencyPath `<ROOT>` before path | 001,013,014 |
| P-002 | url.web overridden by author.url → `https://author.example` | 002 |
| P-003 | mutate readme to `Permission is hereby granted, free of charge, to any\n`; licenses MIT*, licenseFile `<ROOT>/README.md` | 004,006,007,009 |
| P-004 | Custom URL replaced by ISC* from LICENSE; licenseFile `<ROOT>/LICENSE` | 004,008,009 |
| P-005 | licenses:false still yields MIT; actual path `<ROOT>` follows projection (projection already copies node.path; not proof of changing literal fake) | 003,005 |
| P-006 | noticeFile:false still gets `<ROOT>/NOTICE`; projected private `yes` → UNLICENSED | 003,012,014 |
| P-007 | simultaneous license MIT and licenses ISC → MIT despite licenses:false | 005 |
| P-008 | absent node.publisher lets projected default `Projected Publisher` replace author-derived publisher | 002,003 |
| P-009 | one-element MIT array collapses to scalar MIT despite licenses:false | 005 |
| P-010 | regular index-0 LICENSE replaces projected-file with `<ROOT>/LICENSE` despite already-known MIT; earlier licenseFile slot retained before path | 003,007,009,015 |
| P-011 | noncsv original options: projected-text replaced by `"A"\r\nB\rC`; licenseText slot retained before path | 003,010,015 |
| P-011-csv | original csv true: projected-text replaced by `'A' B C` | 010 |
| P-012 | matching LICENSE replaces projected-copyright with `Copyright A. line*`; copyright slot retained before path | 003,011,015 |
| P-013 | truthy metadata `[""]` maps/collapses to empty string **before** final UNKNOWN, no private/unknown override; licenses:false cannot suppress either write | 005,014 |

Rendering the expected `input-records.json` alone MUST NOT satisfy any derivation assertion above. P cases use their fixed original derivation options, then F-006/F-007 test the resulting actual records against the manifest's five-mode `.report`/`.stdout`/`.stderr` bytes and status. Selecting the CSV renderer for noncsv P-011 does not retroactively set `_args.csv`; real CLI CSV derivation uses P-011-csv. Direct flatten without `_args` additionally MUST assert the same sanitized text branch. `M-classifier-sentinels` is a post-normalization rendering seam, not proof of classifier execution; test `recorded/classifier-values.json` directly. `M-relative` is not proof of path calculation: additionally derive `/p/LICENSE` with basePath `/p` → `LICENSE`, leaving path/dependencyPath unchanged. [README, manifest, coverage.json; FR-004/009/010/013]

| Emission/mutation position | Presence/type/value |
|---|---|
| 1 licenses | Always initialized string `UNKNOWN`; later classifier string/null, array, undefined or arbitrary projected value; final falsy→UNKNOWN/private→UNLICENSED |
| 2 private | Initial boolean true iff input truthy; projection may add/overwrite arbitrary type |
| 3 repository | Included object.url string, normalized; projection can overwrite |
| 4 url | Included json.url object → .web, even undefined |
| 5 publisher, 6 email, 7 url | Included truthy author members; url overwrites earlier slot or inserts here |
| 8 dependencyPath | unknown truthy → raw json.path, even undefined |
| 9 custom keys | Object.keys(format) order; strings copied/defaults arbitrary types; existing slots retained |
| 10 path | Included truthy string actual path overwrites projection |
| 11 licenseFile, 12 licenseText, 13 copyright | Regular candidate index 0, respective include gates; text/copyright also truthy customFormat; copyright only if match |
| 14 noticeFile | Last regular NOTICE, no include gate |

This is a mutation sequence, not a fixed schema: custom keys can preinsert any later field. Canonical integer-index property names enumerate first by JS Object.keys rules; overwriting never moves a slot. Top-level key `name@version` is supplied by F-003; final iteration is JS UTF-16 lexical key sort. No candidate or NOTICE sorting; no license-array sorting or deduplication; copyright removes repetitions of only its first retained paragraph. [E-004/E-005; Analysis Output Field Contract]

| Exact literal | Branch |
|---|---|
| `UNKNOWN` | initializer, final falsy, unknown replacement |
| `UNLICENSED` | final truthy record.private |
| `Undefined` | classifier falsy/absent after parser rejection |
| null | classifier unmatched; not string `null` |
| `Custom: ` + capture | URL first, else file reference |
| `ISC*`, `MIT*`, `BSD*`, `BSD-Source-Code*`, `WTFPL*`, `Apache*`, `CC0-1.0*`, `GPL-` + version + `*`, `LGPL-` + version + `*`, `Public Domain` | Ordered heuristics below |

**Whitespace/serialization seam**: F-004 returns records, not stdout; no record-level terminal LF or indentation is added. UTF-8 file text remains distinct from F-007 raw export bytes. licenseText/copyright whitespace rules below are mandatory. JSON consumer (F-006): two-space indentation, LF, undefined object properties omitted/undefined array elements null; CLI formatted JSON ends one LF and stdout delivery adds another LF. CSV helper has no terminal LF; CLI stdout adds one; Markdown CLI formatted string ends one LF, stdout adds another. F-006/F-007 own these delivery behaviors, not alternative F-004 serializations. Compare actual consumer bytes with committed manifest files, without trimming, sorting fields or rewriting CR/LF; hashes/lengths describe tokenized files before root substitution. Default profile is color disabled/non-TTY/debug off. Automatic ANSI/environment behavior remains compatible, not an authenticated byte guarantee; color/manifest.json and structural sentinel styling assertions supplement it. [Analysis Output Field Contract/fixture handoff, G-006, static-compat-v1 README]

### Algorithm Fidelity

#### Complete classifier rule table (first matching branch)

Regexes below are JavaScript syntax; no flags unless shown. Before heuristics: call `spdxExpressionParse(str || '')`; success returns **original str unchanged**. On failure, if truthy, perform `str.replace('\n','')` (first LF only). Falsy/undefined then returns `Undefined`; truthy nonstring may throw. [E-005; Analysis complete classifier]

| Order | Test | Result |
|---|---|---|
| 1 | `/The ISC License/` | `ISC*` |
| 2 | `/ermission is hereby granted, free of charge, to any/` | `MIT*` |
| 3 | `/edistribution and use in source and binary forms, with or withou/` | `BSD*` |
| 4 | `/edistribution and use of this software in source and binary forms, with or withou/` | `BSD-Source-Code*` |
| 5 | `/DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE/` | `WTFPL*` |
| 6 | `/\bISC\b/` | `ISC*` |
| 7 | `/\bMIT\b/` | `MIT*` |
| 8 | `/\bBSD\b/` | `BSD*` |
| 9 | `/\bWTFPL\b/` | `WTFPL*` |
| 10 | `/\bApache License\b/` | `Apache*` |
| 11 | CC0 regex below | `CC0-1.0*` |
| 12 | `/\bGNU GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i` | `GPL-` + capture (append `.0` iff length exactly 1) + `*` |
| 13 | `/(?:LESSER\|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i` (alternation `LESSER` or `LIBRARY`, not literal pipe) | `LGPL-` + same version rule + `*` |
| 14 | `/[Pp]ublic [Dd]omain/` | `Public Domain` |
| 15 | `/(https?:\/\/[-a-zA-Z0-9\/.]*)/` | `Custom: ` + capture 1 |
| 16 | `/SEE LICENSE IN (.*)/i` | `Custom: ` + capture 1 |
| 17 | No match | null |

Exact LGPL regex, outside the Markdown table to avoid pipe escaping: `/(?:LESSER|LIBRARY) GENERAL PUBLIC LICENSE\s*Version ([^,]*)/i`.

Exact CC0 regex:

```javascript
/The\s+person\s+who\s+associated\s+a\s+work\s+with\s+this\s+deed\s+has\s+dedicated\s+the\s+work\s+to\s+the\s+public\s+domain\s+by\s+waiving\s+all\s+of\s+his\s+or\s+her\s+rights\s+to\s+the\s+work\s+worldwide\s+under\s+copyright\s+law,\s+including\s+all\s+related\s+and\s+neighboring\s+rights,\s+to\s+the\s+extent\s+allowed\s+by\s+law.\s+You\s+can\s+copy,\s+modify,\s+distribute\s+and\s+perform\s+the\s+work,\s+even\s+for\s+commercial\s+purposes,\s+all\s+without\s+asking\s+permission./i
```

Version captures are not trimmed or constrained to numbers: `GNU GENERAL PUBLIC LICENSE Version X,` → `GPL-X.0*`. All branch examples present in classifier-values.json are required static value checks; additional rule-order tests are source-derived, not executed goldens. [E-005/E-006, G-006]

#### Complete derivation sequence

1. Initialize/admit record (FR-001; admission/traversal F-003).
2. `include(p) := customFormat===undefined || customFormat[p]!==false`. Repository object.url string: sequential first-occurrence replacements `'git+ssh://git@'→'git://'`, `'git+https://github.com'→'https://github.com'`, `'git://github.com'→'https://github.com'`, `'git@github.com:'→'https://github.com/'`, then terminal `/\.git$/→''`. No other URL validation/lowercasing. Included truthy json.url object assigns .web; included truthy author.name/email/url assigns publisher/email/url in that order. (FR-002)
3. Add dependencyPath iff unknown. For truthy format iterate Object.keys: included + truthy node value → copy iff string, otherwise **no-op**; included + falsy node value → assign exact format default; excluded → no-op. Then included truthy string actual path replaces projected path. (FR-003/013)
4. Select truthy license over licenses; refresh readme first (FR-006). Nonempty metadata array → object element type||name, string unchanged, other element undefined; null object element may throw. Else truthy metadata object with truthy type||name → classifier; string → classifier; unsupported truthy metadata (including empty array) → no assignment. Only no truthy metadata → classifier(readme); assign iff result truthy (source invokes classifier again on assignment). Collapse exactly length-1 resulting license array. (FR-004/005)
5. Existing json.path → readdir supplied runtime order. For each regex group in order `[/^LICENSE$/, /^LICENSE\-\w+$/, /^LICENCE$/, /^LICENCE\-\w+$/, /^COPYING$/, /^README$/]`, scan entries in their order, remove extname from basename and uppercase; append first matching entry only. No match → empty list. NOTICE separately uppercases filename, removes extname from basename, compares exactly `NOTICE`. (FR-007)
6. Visit candidate indices in order; only lstat regular files proceed. Classify/read under FR-008 guard; replace with classifier result including null. Only index 0 assigns licenseFile if included, then text, then copyright under gates. (FR-008/009)
7. Text: `_args && !_args.csv` → `content.trim()`; else `content.replace(/"/g,"'").replace(/\r?\n|\r/g,' ').trim()`. No other whitespace collapse. Original scan options are `_args` even for callable init; missing `_args` is the sanitized branch of the derivation seam, not all callable scans. (FR-010)
8. Copyright: `content.replace(/\r\n/g,'\n').split('\n\n')`; retain `value.startsWith('opyright',1)` AND NOT startsWith `opyright notice` at 1 AND NOT startsWith `opyright and related rights` at 1. Retain index 0 or `value!==list[0]` (not global unique). If any remain assign first `.replace(/\n/g,'. ').trim()`; if >1 append `*`. First character is unrestricted; leading whitespace usually prevents matching. (FR-011)
9. Each regular NOTICE assigns path relative to truthy basePath else joined path, ignoring include. F-003 then recurses/deletes invalid current identity. (FR-012)
10. After F-003 lexical sort run private/falsy/unknown passes FR-014 before F-005 onlyunknown/filter/policy. [All steps: E-004/E-005, Analysis derivation sequence]

**Source dependencies to preserve**: Analysis Source-Dependency Contracts `spdx-expression-parse (^3.0.0)` (AST/throw acceptance, precedence AND before OR, parentheses, plus/WITH, identifier/deprecated/exception tables; AST discarded), `chalk (^2.4.1)` (sentinel styling/support), Node builtins (UTF-8, path.relative, lstat, trim/truthiness/Object.keys/undefined). FR-004/014/015 apply whether Go libraries are adopted or behavior reimplemented. Selected profile is static-compat-v1, documentary parser 3.0.0/chalk 2.4.1 and POSIX/UTF-8/LF/non-TTY defaults, not a recovered dependency lock. Architect MUST document complete package/table choices and faithful implementation decisions; no tiny SPDX allowlist or classifier subset is permitted. Test nested AND/OR precedence, parentheses, plus/WITH, deprecated IDs, complete selected identifier/exception table acceptance and malformed-expression rejection; fixtures are not the entire accepted language. Resolver/read-package-json normalization belongs to F-003; feeding raw package.json is not evidence of normalized-node equivalence. No legacy architecture decision is inherited. [B-002; Analysis Source-Dependency Contracts/compatibility baseline]

### Key Entities

- **Normalized PackageNode**: resolver result carrying name/version, arbitrary typed metadata, private/path/readme and logical children; readme is mutable.
- **Ordered PackageRecord**: insertion-preserving typed field bag; licenses is not an enum or guaranteed scalar; includes provenance paths/text.
- **Effective CustomFormat**: F-009 ordered arbitrary key/default bag, strict false include gates; not a field whitelist.
- **Candidate/NOTICE entries**: ordered filesystem names plus lstat types; content UTF-8, export bytes outside this slice.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All committed classifier-values cases pass exact typed equality, plus one independently verifiable test per classifier rule/order/fallback; no representative-subset replacement. [FR-004, G-006]
- **SC-002**: All P-001..013 plus P-001-unknown/P-011-csv pass actual normalized-node/files derivation tests against complete ordered expected records, including every named pre-final/final/readme-mutation assertion in the mapping; renderer-only tests do not count. Tests retain source-derived provenance and fixed original options. [FR-001..015; static manifest]
- **SC-003**: Tests cover every candidate group/no-match, index-0 directory/symlink, repeated NOTICE, both text branches, copyright first-only duplicate removal and excluded boilerplate, arrays/undefined/null, strict-false exceptions and field order. Each asserted output has a cited source or explicitly source-derived design. [FR-001..015]
- **SC-004**: Actual derived records passed to F-006/F-007 MUST produce bytes identical to committed static expectations for every manifest mode cell of P-001..013/P-001-unknown/P-011-csv, with explicit symbolic-root substitution only. Test raw `.report` versus `.stdout` extra LF separately, preserving field order and intentional CR/LF. This is byte-level differential comparison **against source-derived static-compat-v1 expectations**, not authenticated historical source parity. Additional coverage.json limitations require structural/type/order assertions, not functionality omission or regenerated expected bytes. No source execution/live differential is an automated gate.

## Assumptions and Open Decisions

- Inputs at this seam are normalized F-003 nodes. Filesystem directory order is an explicit test input, not assumed lexical order. `<ROOT>` in probes is harness substitution, not observed-output normalization.
- **B-001 — waived authenticated-parity gate, not authenticated/resolved provenance**: Superseding user approval accepts source-derived expectations without guaranteed historical byte parity. No executed source capture exists; fixture compliance cannot establish it. No further maintainer captures are required to proceed under this acceptance baseline, and no phase PASS is claimed.
- **B-002 — chosen baseline, not recovered lockfile**: static-compat-v1 selects source application rules plus versioned documentary contracts, POSIX/UTF-8/LF, non-TTY, color/debug off by default. Historical Node/transitive normalizer/SPDX tables remain unknown. Architect's full implementation/table selection remains required, not an unresolved request for historical provenance; complete functionality is mandatory.
- No source execution/installation or mutation of Analyzer/Architect/fixture artifacts is authorized. Static worked examples beyond existing assertions are source-derived designs only. Resolver-integrated tests remain separately necessary; seam tests alone prove no resolver parity.

## Conformance Matrix

| Surface | Conformance | Acceptance / limit |
|---|---|---|
| Complete classifier/candidates, all metadata/file overrides, final normalization | identical to reconstructed application rules | FR-001..015 complete ordered algorithms plus value/type/branch assertions; no tiny SPDX subset |
| P-001..013, P-001-unknown, P-011-csv actual ordered records and downstream manifest bytes | identical to committed static compatibility fixtures | Producing-stage tests plus byte comparison; not authenticated original outputs |
| Full SPDX validation/table profile and upstream normalization/runtime behavior | compatible under static-compat-v1 | Full selected grammar/tables required and disclosed by Architect; historical transitive versions unknown |
| relative paths, JS undefined/order, file UTF-8/types and directory order | compatible runtime profile; source rules retained | Additional structural assertions per coverage.json; supplied entry order, not invented sorting |
| Sentinel styling and environment auto-color, malformed/type/filesystem fatal paths | compatible | Preserve branch, category, timing/stream and fields; complete historic ANSI/stack/errno bytes not guaranteed |
| Full historical mode × flag × edge byte identity | compatible target baseline only | B-001 expressly waived; manual maintainer differential is separate/out-of-flow |
| Installation/network/maintenance; renderer/delivery implementation in this slice | out-of-scope for F-004 | Prior excluded surfaces or owned by F-006/F-007; no reconstructed functionality silently dropped |
