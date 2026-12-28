# Feature Specification: Render or copy results

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-007 — Render or copy results

## Scope

Render the F-005 ordered records after F-006 policy succeeds, or copy license bytes; route output, decorate keys and report callback errors. F-001 owns parsing and early exits; F-002 configuration loading; F-004 record formation; F-005 selection; F-006 policy exits. [SA-01]

Evidence: [SA-01] `specs/ANALYSIS.md` Stream, dispatch and exit contract, Output Field Contract and realistic fixture; [SA-02] Source-Dependency Contracts, treeify and terminal formatting; [SA-03] Source Test Inventory and Untested behaviour; [SA-04] dependency specs `cli-invocation`, `custom-format`, `result-selection`, `license-policy`.

## User Scenarios & Testing

### User Story 1 — Render a report (Priority: P1)

A user reads selected package results in a chosen format. **Why**: reports are the primary deliverable. **Independent Test**: format the supplied twelve-record fixture in each format without scanning. [SA-01]

1. **Given** the fixture and no color, **When** JSON is selected, **Then** stdout is exactly the JSON fixture below plus one LF; stderr is empty and exit is 0. [SA-01]
2. **Given** the fixture with both CSV and Markdown selected, **When** rendering, **Then** CSV wins and has the exact CSV fixture bytes plus one stdout LF. [SA-01]
3. **Given** `{foo:[1,2],bar:null}`, **When** treeify renders it, **Then** raw output is `├─ foo\n│  ├─ 0: 1\n│  └─ 1: 2\n└─ bar\n`; empty map renders `""`. [SA-02]
4. **Given** the fixture with `--packages 'absent@9.0.0'`, **When** Markdown is selected, **Then** helper result is `""`, file output is `"\n"`, and stdout is `"\n\n"`. [SA-01]

### User Story 2 — Save output or copy licenses (Priority: P2)

A user writes a report or copies license files. **Why**: reports must be usable by other tools. **Independent Test**: supply the fixture map and a writable output directory. [SA-01]

1. **Given** fixture cwd `/audit/desk`, **When** `--files /audit/copies` is selected, **Then** the two files and ten ordered warnings below result, stdout is empty and exit 0. [SA-01]
2. **Given** `--files /audit/copies --out /audit/report`, **When** invoked, **Then** the formatter still runs, files win and `/audit/report` is not written; `--out` still disables key decoration. [SA-01]
3. **Given** `/audit/occupied` is a regular file, **When** Markdown is written to `/audit/occupied/report.md`, **Then** mkdirp retains the original EEXIST, stdout is empty and exit is 1, with the exact stderr below. [SA-01]
4. **Given** the realistic fixture and the paired layouts below with both `--files` and `--out`, **When** tree formatting encounters the shadowed `hasOwnProperty` field, **Then** neither sink starts and the complete specified TypeError is emitted; **when** the ordinary layout is used, files are copied and the report file is not created. [SA-01] [SA-02]
5. **Given** the realistic directory-copy fixture below, **When** its first record's `licenseFile` points to an existing directory, **Then** the base is created, no warning or copy occurs, and the specified EISDIR diagnostic and exit 1 result. [SA-01]

### User Story 3 — Diagnose callback error and coloring (Priority: P3)

A user sees recoverable scan errors and source-compatible coloring. **Why**: errors and key identity must remain observable. **Independent Test**: render an empty callback result and separately exercise the coloring seam. [SA-01]

1. **Given** callback `(Error("No packages found in this path.."),{})`, **When** JSON is selected with debugging disabled, **Then** stdout is `"{}\n\n"`, stderr is `"Found error\nError: No packages found in this path..\n"`, and exit is 0. [SA-01] [SA-04]
2. **Given** parsed color true, no out and no CSV/JSON/Markdown, but Chalk disabled by `FORCE_COLOR=0`, **When** key `foo@1` is rewritten, **Then** its identity rewrite deletes it; when color is false it remains. [SA-02]
3. **Given** the two-version scoped-key fixture below and disabled Chalk, **When** key rewriting runs, **Then** `@team/a` survives with the later version-2 MIT record and the complete specified tree output. [SA-01] [SA-02]

### Edge Cases

- Empty report: JSON raw `"{}\n"`; CSV raw `"\"module name\",\"license\",\"repository\""`; Markdown raw `"\n"`; tree and summary raw `""`; stdout adds one LF. [SA-01]
- Scoped names split at `@`: `@team/a@1.0.0` loses its version during key decoration; collisions can overwrite records. No coloring for out even if files wins. [SA-01]
- `licenseFile` falsy or missing → warning; path exists but is directory or inaccessible → uncaught I/O error. [SA-01]

## Requirements

### Functional Requirements

- **FR-001**: MUST apply key rewrite then format precedence JSON > CSV > Markdown > summary > tree, then sink precedence files > out > stdout. Example both JSON and CSV → JSON, while CSV still affects upstream licenseText transformation. [SA-01]
- **FR-002**: MUST reproduce exact JSON, CSV, Markdown, tree and summary contracts and examples below; no CSV or Markdown escaping beyond specified JS string conversion. [SA-01]
- **FR-003**: MUST reproduce treeify 1.1.0 contract [SA-02], including own-key enumeration, null, arrays, circular markers, raw LF and empty-key prefix; Story 1 scenario 3 covers this dependency. [SA-02]
- **FR-004**: MUST copy raw bytes and warn for every missing license file in record order, resolving relative input paths against cwd; create directory even for an empty map. Fixture yields d and g copies and ten warnings below. [SA-01]
- **FR-005**: MUST render before sink choice; `--out` recursively creates parent and overwrites formatted UTF-8 bytes with no additional LF, successful file/copy modes silent on stdout. Example JSON file ends in one LF; stdout ends in two. [SA-01]
- **FR-006**: MUST emit callback error `Found error` and Error on stderr in separate writes then continue rendering, preserving exit 0; empty example in Story 3. [SA-01]
- **FR-007**: MUST reproduce Chalk 2.4.2 / ansi-styles 3.2.1 key styling and gate below, independently of parsed color; e.g. disabled Chalk + true gate deletes identity key. [SA-02] [SA-04]
- **FR-008**: MUST propagate filesystem and formatter exceptions, with stderr error type/message and exit 1; runtime stack/source excerpt excluded. Preserve prior warnings and completed copies; do not roll back. Exact examples are below. [SA-01]
- **FR-009**: MUST satisfy all source test cases below with cooperating slices. [SA-03]
- **FR-010**: MUST reproduce mkdirp 0.5.6 recursive ENOENT retry, directory check and original-error propagation as specified below. For an existing regular `/audit/occupied`, `--out /audit/occupied/report.md` fails with `Error: EEXIST: file already exists, mkdir '/audit/occupied'`; an existing directory instead is accepted. [SA-01] [SA-02]

### Output Contract

Input: ordered F-005 map of package keys to typed records, schema and arguments; JSON fields are exactly F-005/F-004 first-assignment order in the fixture below. Own integer-index keys precede other insertion-ordered keys; undefined object fields omitted in JSON, undefined array elements null. Sentinels: `UNKNOWN`, `UNLICENSED`, `Undefined`, `Custom: ` and guessed trailing `*` pass through; no replacement by serializers. [SA-01]

| Format | Exact raw contract |
|---|---|
| JSON | `JSON.stringify(records,null,2) + "\n"`; two-space indentation; file 1 terminal LF, stdout 2. |
| CSV | `"module name","license","repository"` default; truthy prefix prepends `"component"`; nonempty custom schema instead emits `"module name"` then every schema key including disabled ones, in own-key order. Each field is concatenated between `"` without escaping; absent ordinary value `""`, absent custom value `"undefined"`, array comma-joins. LF joins lines, no raw terminal LF, stdout adds 1. |
| Markdown | Default `[key](repository) - licenses`, absent repository `undefined`. Nonempty custom schema: ` - **[key](repository)**`, then `    - key: value` for every schema key including disabled ones; no escaping. Helper joins with LF and adds no terminator; CLI appends LF, stdout adds another. Embedded CRLF remains unchanged. |
| Tree | No heading; `├─ ` / `└─ ` and `│  ` / `   ` ancestor prefixes. Object/null no scalar value; scalar `: ` plus JS value; arrays have numeric child keys; each raw line LF, stdout adds LF. |
| Summary | Count truthy licenses after JS property-key conversion, descending count; tie stable insertion order, numeric-index keys enumerate first; same tree output. `['MIT','ISC']` counts key `MIT,ISC`. |
| Files | `<recordKey>-LICENSE.txt` joined to output dir, scoped slash creates subdirectory; source bytes exactly, no newline added. |

### Algorithm Fidelity

Ordered operations: (1) if `color && !out && !(csv || json || markdown)`, snapshot keys; each split on `@`, use only parts 0 and 1, assign `chalk.blue(parts[0])+chalk.dim('@')+chalk.green(parts[1])`, then delete original; identical destination deletes, collision overwrites. (2) Select formatter JSON, CSV, Markdown, summary, tree in that order. (3) select files, out, stdout in that order; files discards formatter result. [SA-01]

Chalk styles stringify values (`undefined` → `undefined`), return unchanged if disabled, level ≤ 0 or empty, reopen embedded closing escapes and close/reopen across CRLF/LF. ANSI open/close: blue `\x1b[34m`/`\x1b[39m`, dim `\x1b[2m`/`\x1b[22m`, green `\x1b[32m`/`\x1b[39m`. Example `foo@1` with enabled Chalk → `\x1b[34mfoo\x1b[39m\x1b[2m@\x1b[22m\x1b[32m1\x1b[39m`; disabled → same original then deleted. [SA-02]

`mkdirp.sync` resolves its path absolute and calls mkdir with mode `0777` (subject to umask); on ENOENT recursively create the parent and retry. For another error, ignore it only if `statSync` succeeds and identifies a directory, following symlinks; otherwise rethrow the original mkdir error, not the stat error. For `--out`, mkdirp the output dirname then overwrite the UTF-8 output file. For `--files`, mkdirp the base before iterating, then for each record test the source path, read its raw Buffer, mkdirp the destination parent, and write the Buffer without transcoding. There is no destination existence check, temporary file, cleanup or rollback. Existing regular output files are truncated under the POSIX Node `w`-flag assumption. [SA-01] [SA-02]

**Field-order verification**, derived from indexed first writes [SA-01]. Let `C` be `name, description, licenseModified, licenseText, copyright`: `path:false` is skipped. `licenseText` and `copyright` are overwritten in place when file evidence is found. Exact per-row order:

| Rows | Field order |
|---|---|
| `@team/a@1.0.0` | `licenses, url, C` |
| `b@1.0.0`, `c@1.0.0`, `e@1.0.0`, `extra@1.0.0`, `h@1.0.0`, `i@1.0.0` | `licenses, C` |
| `d@1.0.0` | `licenses, C, licenseFile, noticeFile` |
| `desk@1.0.0` | `licenses, repository, url, publisher, email, C` |
| `dev@1.0.0` | `licenses, email, url, C` |
| `f@1.0.0` | `licenses, private, C` |
| `g@1.0.0` | `licenses, C, licenseFile` |

With `unknown`, absolute `dependencyPath` is inserted immediately before C and a later custom assignment can overwrite it without moving it. Add schema entries `"10":"ten","2":"two"` in that order: JS enumeration puts `"2","10"` before `licenses` in JSON/tree and before `name` in custom CSV/Markdown; e.g. CSV header starts `"module name","2","10","name"`. Custom CSV/Markdown iterate schema rather than row fields, so `path` remains `undefined` there while omitted from JSON/tree. [SA-01]

**Markdown helper and sink examples**, derived from code; all use the realistic fixture. JSON string notation shows exact text. With `--packages 'desk@1.0.0'` and no custom schema, helper returns `"[desk@1.0.0](https://github.com/org/desk) - MIT OR ISC"`, file is that string plus `"\n"`, stdout plus `"\n\n"`. With `--packages 'i@1.0.0'` and baseline schema the helper returns `" - **[i@1.0.0](undefined)**\n    - name: i\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none"`; file and stdout append one and two LFs respectively. Append schema field `"tail":"end\r\n"`: helper adds `"\n    - tail: end\r\n"`, file ends `end\r\n\n`, stdout ends `end\r\n\n\n`. With nonexistent selector helper `""`, file `"\n"`, stdout `"\n\n"`. For all these successful invocations stderr is `""` and exit 0. The d example retains interior CRLF in its licenseText; upstream trim removes its last CRLF, not the Markdown formatter. [SA-01]

### Complete realistic fixture outputs

All examples **derived from code**, not source execution. Exact input is ANALYSIS.md § Realistic fixture, cwd `/audit/desk`, `--no-color --relativeLicensePath --customPath /audit/layout.json`, no debug or policy flags. It includes all 12 records, including undeclared installed `extra` and `dev`; `missing` and `opt` absent. Format selection is individually `--json`, `--csv`, `--markdown`, default tree, `--summary`. Each block is a JSON string literal encoding the **entire raw formatted UTF-8 text**: decode escapes exactly, including embedded CR/LF and terminal LF. For stdout append exactly one LF to the decoded string; stderr empty; exit 0. For `--out`, write decoded bytes unchanged and emit nothing to stdout. [SA-01]

**JSON**

```json
"{\n  \"@team/a@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"url\": \"https://a.example\",\n    \"name\": \"@team/a\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"b@1.0.0\": {\n    \"licenses\": [\n      \"BSD-3-Clause\",\n      \"MIT\"\n    ],\n    \"name\": \"b\",\n    \"description\": \"B data\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"c@1.0.0\": {\n    \"licenses\": \"Public Domain\",\n    \"name\": \"c\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"d@1.0.0\": {\n    \"licenses\": \"Apache*\",\n    \"name\": \"d\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"Copyright D\\r\\nSecond line\\r\\n\\r\\nCopyright D\\r\\nSecond line\\r\\n\\r\\nCopyright Other\\r\\n\\r\\nApache License \\\"notice\\\"\",\n    \"copyright\": \"Copyright D. Second line*\",\n    \"licenseFile\": \"node_modules/d/LICENSE\",\n    \"noticeFile\": \"node_modules/d/NOTICE\"\n  },\n  \"desk@1.0.0\": {\n    \"licenses\": \"MIT OR ISC\",\n    \"repository\": \"https://github.com/org/desk\",\n    \"url\": \"https://ada.example\",\n    \"publisher\": \"Ada\",\n    \"email\": \"ada@example.org\",\n    \"name\": \"desk\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"dev@1.0.0\": {\n    \"licenses\": \"ISC\",\n    \"email\": \"dev@example.org\",\n    \"url\": \"https://dev.example\",\n    \"name\": \"dev\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"e@1.0.0\": {\n    \"licenses\": \"GPL-2.0*\",\n    \"name\": \"e\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"extra@1.0.0\": {\n    \"licenses\": \"BSD-2-Clause\",\n    \"name\": \"extra\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"f@1.0.0\": {\n    \"licenses\": \"UNLICENSED\",\n    \"private\": true,\n    \"name\": \"f\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"g@1.0.0\": {\n    \"licenses\": \"MIT*\",\n    \"name\": \"g\",\n    \"description\": \"A report uses MIT terms.\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"ISC\",\n    \"copyright\": \"none\",\n    \"licenseFile\": \"node_modules/g/LICENSE\"\n  },\n  \"h@1.0.0\": {\n    \"licenses\": \"Custom: https://example.org/terms\",\n    \"name\": \"h\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  },\n  \"i@1.0.0\": {\n    \"licenses\": \"UNKNOWN\",\n    \"name\": \"i\",\n    \"description\": \"n/a\",\n    \"licenseModified\": \"no\",\n    \"licenseText\": \"none\",\n    \"copyright\": \"none\"\n  }\n}\n"
```

**CSV**

```json
"\"module name\",\"name\",\"description\",\"licenseModified\",\"path\",\"licenseText\",\"copyright\"\n\"@team/a@1.0.0\",\"@team/a\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"b@1.0.0\",\"b\",\"B data\",\"no\",\"undefined\",\"none\",\"none\"\n\"c@1.0.0\",\"c\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"d@1.0.0\",\"d\",\"n/a\",\"no\",\"undefined\",\"Copyright D Second line  Copyright D Second line  Copyright Other  Apache License 'notice'\",\"Copyright D. Second line*\"\n\"desk@1.0.0\",\"desk\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"dev@1.0.0\",\"dev\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"e@1.0.0\",\"e\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"extra@1.0.0\",\"extra\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"f@1.0.0\",\"f\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"g@1.0.0\",\"g\",\"A report uses MIT terms.\",\"no\",\"undefined\",\"ISC\",\"none\"\n\"h@1.0.0\",\"h\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\"\n\"i@1.0.0\",\"i\",\"n/a\",\"no\",\"undefined\",\"none\",\"none\""
```

**Markdown**

```json
" - **[@team/a@1.0.0](undefined)**\n    - name: @team/a\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[b@1.0.0](undefined)**\n    - name: b\n    - description: B data\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[c@1.0.0](undefined)**\n    - name: c\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[d@1.0.0](undefined)**\n    - name: d\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\n    - copyright: Copyright D. Second line*\n - **[desk@1.0.0](https://github.com/org/desk)**\n    - name: desk\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[dev@1.0.0](undefined)**\n    - name: dev\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[e@1.0.0](undefined)**\n    - name: e\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[extra@1.0.0](undefined)**\n    - name: extra\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[f@1.0.0](undefined)**\n    - name: f\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[g@1.0.0](undefined)**\n    - name: g\n    - description: A report uses MIT terms.\n    - licenseModified: no\n    - path: undefined\n    - licenseText: ISC\n    - copyright: none\n - **[h@1.0.0](undefined)**\n    - name: h\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n - **[i@1.0.0](undefined)**\n    - name: i\n    - description: n/a\n    - licenseModified: no\n    - path: undefined\n    - licenseText: none\n    - copyright: none\n"
```

**Tree**

```json
"├─ @team/a@1.0.0\n│  ├─ licenses: ISC\n│  ├─ url: https://a.example\n│  ├─ name: @team/a\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ b@1.0.0\n│  ├─ licenses\n│  │  ├─ 0: BSD-3-Clause\n│  │  └─ 1: MIT\n│  ├─ name: b\n│  ├─ description: B data\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ c@1.0.0\n│  ├─ licenses: Public Domain\n│  ├─ name: c\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ d@1.0.0\n│  ├─ licenses: Apache*\n│  ├─ name: d\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\n│  ├─ copyright: Copyright D. Second line*\n│  ├─ licenseFile: node_modules/d/LICENSE\n│  └─ noticeFile: node_modules/d/NOTICE\n├─ desk@1.0.0\n│  ├─ licenses: MIT OR ISC\n│  ├─ repository: https://github.com/org/desk\n│  ├─ url: https://ada.example\n│  ├─ publisher: Ada\n│  ├─ email: ada@example.org\n│  ├─ name: desk\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ dev@1.0.0\n│  ├─ licenses: ISC\n│  ├─ email: dev@example.org\n│  ├─ url: https://dev.example\n│  ├─ name: dev\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ e@1.0.0\n│  ├─ licenses: GPL-2.0*\n│  ├─ name: e\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ extra@1.0.0\n│  ├─ licenses: BSD-2-Clause\n│  ├─ name: extra\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ f@1.0.0\n│  ├─ licenses: UNLICENSED\n│  ├─ private: true\n│  ├─ name: f\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n├─ g@1.0.0\n│  ├─ licenses: MIT*\n│  ├─ name: g\n│  ├─ description: A report uses MIT terms.\n│  ├─ licenseModified: no\n│  ├─ licenseText: ISC\n│  ├─ copyright: none\n│  └─ licenseFile: node_modules/g/LICENSE\n├─ h@1.0.0\n│  ├─ licenses: Custom: https://example.org/terms\n│  ├─ name: h\n│  ├─ description: n/a\n│  ├─ licenseModified: no\n│  ├─ licenseText: none\n│  └─ copyright: none\n└─ i@1.0.0\n   ├─ licenses: UNKNOWN\n   ├─ name: i\n   ├─ description: n/a\n   ├─ licenseModified: no\n   ├─ licenseText: none\n   └─ copyright: none\n"
```

**Summary**

```json
"├─ ISC: 2\n├─ BSD-3-Clause,MIT: 1\n├─ Public Domain: 1\n├─ Apache*: 1\n├─ MIT OR ISC: 1\n├─ GPL-2.0*: 1\n├─ BSD-2-Clause: 1\n├─ UNLICENSED: 1\n├─ MIT*: 1\n├─ Custom: https://example.org/terms: 1\n└─ UNKNOWN: 1\n"
```

**Individual copies**, same fixture and `--files /audit/copies`: `/audit/copies/d@1.0.0-LICENSE.txt` bytes are `"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"\r\n"`; `/audit/copies/g@1.0.0-LICENSE.txt` bytes are `"ISC\n"`. stdout `""`; exit `0`; complete stderr is the following string (each `\n` is an LF):

```json
"no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nno license file found for: desk@1.0.0\nno license file found for: dev@1.0.0\nno license file found for: e@1.0.0\nno license file found for: extra@1.0.0\nno license file found for: f@1.0.0\nno license file found for: h@1.0.0\nno license file found for: i@1.0.0\n"
```

**Error examples**, derived from code, no earlier debug or warning output, runtime stack excluded: empty scan plus JSON → stdout `"{}\n\n"`, stderr `"Found error\nError: No packages found in this path..\n"`, exit `0`. A tree value with own string property `hasOwnProperty` causes stdout `""`, stderr `"TypeError: obj.hasOwnProperty is not a function\n"`, exit `1`. For an inaccessible output path, POSIX example `--out /audit/denied/report`, denied mkdir `/audit/denied` → stdout `""`, stderr `"Error: EACCES: permission denied, mkdir '/audit/denied'\n"` **uncertain**, exit `1`. The exact error of other I/O operations is native error type/message and must not be masked. [SA-01] [SA-02]

**Filesystem failure and partial-progress vectors**, derived from indexed operations, with POSIX Node diagnostic text **uncertain** as stated in the Analyzer. Use the realistic fixture, no earlier debug or policy warning; for copy cases keep no color. For each row stdout is `""`, exit is `1`, and stderr is exactly the listed string; runtime stack/source excerpts are excluded. [SA-01]

| Setup and invocation | Complete stderr |
|---|---|
| `/audit/occupied` is a regular file; `--markdown --out /audit/occupied/report.md` | `"Error: EEXIST: file already exists, mkdir '/audit/occupied'\n"` |
| Same regular file; `--files /audit/occupied`, including an empty map | `"Error: EEXIST: file already exists, mkdir '/audit/occupied'\n"` |
| `/audit/desk` is an existing directory; `--markdown --out /audit/desk` | `"Error: EISDIR: illegal operation on a directory, open '/audit/desk'\n"` |
| `/audit/secure` is an existing directory; denied open, `--markdown --out /audit/secure/report.md` | `"Error: EACCES: permission denied, open '/audit/secure/report.md'\n"` |
| Denied creation of `/audit/secure/sub`; `--markdown --out /audit/secure/sub/report.md` | `"Error: EACCES: permission denied, mkdir '/audit/secure/sub'\n"` |
| `--files /audit/copies`, absolute source paths; remove d's license after successful existence check | `"no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nError: ENOENT: no such file or directory, open '/audit/desk/node_modules/d/LICENSE'\n"` |
| Same, but deny d's license open after existence check | `"no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nError: EACCES: permission denied, open '/audit/desk/node_modules/d/LICENSE'\n"` |
| A single-record copy map `{x:{licenseFile:"/audit/existing-directory"}}`, path is an existing directory | `"Error: EISDIR: illegal operation on a directory, read\n"` **uncertain**; the most likely diagnostic has no path suffix. |
| Baseline copy, existing directory at `/audit/copies/g@1.0.0-LICENSE.txt` | `"no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nno license file found for: desk@1.0.0\nno license file found for: dev@1.0.0\nno license file found for: e@1.0.0\nno license file found for: extra@1.0.0\nno license file found for: f@1.0.0\nError: EISDIR: illegal operation on a directory, open '/audit/copies/g@1.0.0-LICENSE.txt'\n"` |

In the last row d's file has already been copied and remains; g has been read but not copied, h/i warnings never run. Before d read failures the base exists but d's destination parent is not created by that copy. A simple absent source at `existsSync` instead warns and continues; a readable symlink is followed. With baseline relative paths but cwd `/elsewhere`, no copy is made, stdout is `""`, exit `0`, and complete stderr is: [SA-01]

```json
"no license file found for: @team/a@1.0.0\nno license file found for: b@1.0.0\nno license file found for: c@1.0.0\nno license file found for: d@1.0.0\nno license file found for: desk@1.0.0\nno license file found for: dev@1.0.0\nno license file found for: e@1.0.0\nno license file found for: extra@1.0.0\nno license file found for: f@1.0.0\nno license file found for: g@1.0.0\nno license file found for: h@1.0.0\nno license file found for: i@1.0.0\n"
```

**Complete fixture: formatter failure before either sink**, derived from code. Start with the entire realistic `/audit/desk` fixture and baseline `/audit/layout.json`, cwd `/audit/desk`. Create `/audit/bad-layout.json` with the exact contents `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none","hasOwnProperty":"value"}`. Assume both `/audit/fail-copies` and `/audit/fail-report` do not exist; disable debug and policy flags. Invoke:

```text
license-checker --start /audit/desk --no-color --relativeLicensePath --customPath /audit/bad-layout.json --files /audit/fail-copies --out /audit/fail-report
```

Default tree formatting traverses the first record, whose custom field shadows `hasOwnProperty` with the string `"value"`; treeify throws before sink selection. Complete stdout `""`; complete application-determined stderr `"TypeError: obj.hasOwnProperty is not a function\n"`; exit `1`; neither `/audit/fail-copies` nor `/audit/fail-report` is created. The diagnostic is the modern V8 baseline; runtime stack excerpts are excluded. [SA-01] [SA-02]

**Paired successful invocation**: same full fixture, cwd, disabled debug/policy flags and initially absent destinations, but use baseline `/audit/layout.json`:

```text
license-checker --start /audit/desk --no-color --relativeLicensePath --customPath /audit/layout.json --files /audit/fail-copies --out /audit/fail-report
```

Tree formatting succeeds, then the files sink wins; `/audit/fail-report` is not created. `/audit/fail-copies/d@1.0.0-LICENSE.txt` and `/audit/fail-copies/g@1.0.0-LICENSE.txt` contain exactly the respective d and g bytes in **Individual copies** above. Complete stdout `""`, complete stderr is exactly the ten-warning JSON string in **Individual copies**, and exit `0`. The presence of `--out` gates key recoloring in both invocations, although `--files` would win the sink. [SA-01]

**Complete fixture: directory-copy failure**, derived from code. Start with the entire realistic fixture and cwd `/audit/desk`; `/audit/existing-directory` is an existing directory, `/audit/directory-copies` does not exist. Create `/audit/directory-layout.json` with contents `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none","licenseFile":"/audit/existing-directory"}`. All other fixture files remain unchanged; disable debug and policy flags. Invoke:

```text
license-checker --start /audit/desk --no-color --json --relativeLicensePath --customPath /audit/directory-layout.json --files /audit/directory-copies
```

The fallback `licenseFile` on the first record `@team/a@1.0.0` is `/audit/existing-directory`; there is no regular license candidate for that record to overwrite it. JSON formatting completes and is discarded, the copy base is created, `existsSync` succeeds, then reading the directory fails before any warning or copy. Complete stdout `""`; complete stderr `"Error: EISDIR: illegal operation on a directory, read\n"` **uncertain**, exit `1`; `/audit/directory-copies` exists but contains no copied license files. The selected POSIX Node baseline is the Analyzer's most likely diagnostic without a path suffix; filesystem diagnostic wording is a native-runtime assumption, not an observed source run. [SA-01]

**Scoped-key collision**, derived from code at the post-policy coloring seam, not a claim about resolver scheduling. Use the full twelve-record realistic fixture map and insert a second selected row immediately after `@team/a@1.0.0`, before `b@1.0.0`: key `@team/a@2.0.0`, exact ordered record `{"licenses":"MIT","url":"https://a.example","name":"@team/a","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}`. Set `color:true`, `out` absent, CSV/JSON/Markdown false, and Chalk disabled (e.g. original `--color` with `FORCE_COLOR=0`); choose tree stdout and no debug. Both scoped keys rewrite to `@team/a`: the second overwrites the first. Every other original key rewrites identically and is then deleted. The sole surviving key is `@team/a` and its record is **exactly the version-2 row just specified**, not the ISC row. The complete raw tree and stdout respectively are:

```json
"└─ @team/a\n   ├─ licenses: MIT\n   ├─ url: https://a.example\n   ├─ name: @team/a\n   ├─ description: n/a\n   ├─ licenseModified: no\n   ├─ licenseText: none\n   └─ copyright: none\n"
```

```json
"└─ @team/a\n   ├─ licenses: MIT\n   ├─ url: https://a.example\n   ├─ name: @team/a\n   ├─ description: n/a\n   ├─ licenseModified: no\n   ├─ licenseText: none\n   └─ copyright: none\n\n"
```

Complete stderr `""`, exit `0`. With `color:false`, neither scoped key is rewritten and both remain. [SA-01] [SA-02]

### Key Entities

- **Record map**: ordered package IDs and typed fields, supplied by F-005 and cleared by F-006.
- **Report**: selected format's raw text, optionally written to a file or stdout.
- **License copy**: raw input bytes copied under the package-derived name.

## Source Test Cases

`R` denotes the historical source project root; `D={name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}`. All rows covered by FR-009. Historical fixture content beyond the assertions is not reconstructed. [SA-03]

| ID | Source test name | Function or command | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should exit 0 | executable | `node <R>/bin/license-checker`, cwd R, stdio ignored | exit `0` |
| TC-002 | should load print | `typeof checker.print` | exported `print` | `function` |
| TC-003 | and convert to CSV | `asCSV` | historical map from `init`, start R | line 0 `"module name","license","repository"`; line 1 `"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"` |
| TC-004 | and convert to MarkDown | `asMarkDown` | historical map from `init`, start R | line 0 `[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC` |
| TC-005 | and convert to CSV (custom) | `asCSV` | historical map, schema D | line 0 `"module name","name","description","pewpew"`; line 1 `"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"` |
| TC-006 | and convert to CSV with component prefix | `asCSV` | historical map, D, prefix `main-module` | line 0 `"component","module name","name","description","pewpew"`; line 1 `"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"` |
| TC-007 | and convert to MarkDown (custom) | `asMarkDown` | historical map, D | line 0 ` - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**` |
| TC-008 | print a tree | `print` | `[{}]`, console.log stub | logged value truthy and contains `└─` |
| TC-009 | a tree | `asTree` | `[{}]` | result truthy and contains `└─` |
| TC-010 | as csv | `asCSV` | `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` | truthy and contains `"foo","MIT","/path/to/foo"` |
| TC-011 | as csv with partial data | `asCSV` | `{foo:{}}` | truthy and contains `"foo","",""` |
| TC-012 | as markdown | `asMarkDown` | `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` | truthy and contains `[foo](/path/to/foo) - MIT` |
| TC-013 | as summary | `asSummary` | `{foo:{licenses:'MIT',repository:'/path/to/foo'}}` | truthy and contains `└─` |
| TC-014 | as files | `asFiles` | `{foo:{licenses:'MIT',repository:'/path/to/foo',licenseFile:<R LICENSE>},bar:{licenses:'MIT'}}`, out `path.join(require('os').tmpdir(),'lc')` | first listed filename `foo-LICENSE.txt` |

## Success Criteria

- **SC-001**: All 14 source assertions pass with historical fixture or explicitly assertion-preserving fixture equivalents.
- **SC-002**: All five full fixture outputs and both raw copied files match decoded bytes, with exact streams and status.
- **SC-003**: All precedence, empty, color and callback examples meet stated outcomes.
- **SC-004**: The Markdown newline, filesystem failure and field-order vectors below match their exact specified outcomes.

## Assumptions and Open Questions

- POSIX paths and permissions; no debug enabled unless stated; stable modern JS sort for equal counts. Runtime stack/source excerpts are excluded. [SA-01]
- Native Node/libuv error text and the `w` write flag are baseline assumptions; filesystem diagnostics above are marked **uncertain**, while indexed operation order and error propagation are established. Ordinary Node console appends one LF for the single string passed to it. JS own-property ordering follows the supported ECMAScript baseline. [SA-01]
- Analyzer's indexed evidence resolves the prior Markdown newline, filesystem sink and fixture field-order blockers; no source execution was used. [SA-01]
- Historical source test installation bytes and root LICENSE contents are unavailable; TC-014 asserts filename only, not bytes. [SA-03]
