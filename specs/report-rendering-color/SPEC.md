# Feature Specification: Report Rendering and Color (F-006)

**Created**: 2026-10-26  
**Status**: Draft — approved source-derived compatibility baseline `static-compat-v1`; authenticated historical parity not guaranteed  
**Input**: User description: "Specify F006 report rendering/color for a Go target, all five modes, exact coercion/order/whitespace/newline/ANSI behavior and custom formats; preserve missing-golden and runtime blockers. No source run/install."

## Scope and Evidence

Owns F-006 in [USE-CASES.md](../USE-CASES.md): ordered restricted records → optional CLI key mutation → selected report string; callable `asTree`, `asSummary`, `asCSV`, `asMarkDown`, and `print` behavior. Go interfaces/package choices belong to Architect, not this specification.

Consumes parsed options from F-002, ordered records/derived values from F-004/F-005, and effective custom format from F-009. Does not parse configuration, discover files/licenses, filter records, change policies, or implement delivery/export (F-007). Specifies the formatted-string/stdout-wrapper seam to prevent newline drift. F-004 owns sentinel derivation/styling; this slice MUST preserve those values, not re-derive them.

Evidence IDs below refer to [ANALYSIS.md](../ANALYSIS.md): **E-002** = `source/bin/license-checker:74-109`; **E-004** = `source/lib/index.js:471-591` (and `:318-338` for upstream sentinel styling); **R-006** = report fidelity; **G-001..006** = static fragments in Analysis and `../fixtures/recorded/`; **D-TREE**, **D-COLOR**, **D-NODE** below denote Analysis Source-Dependency Contracts for treeify, chalk, and Node builtins. **A-OUT** denotes Analysis Output Field Contract; **A-ALG** denotes its F-006 rendering algorithms. CodeGraphContext `find_code("asCSV")` confirmed `lib/index.js:508` and returned the complete helper, matching the pinned source read. Source commit: `de6e9a42513aa38a58efc6b202ee5281ed61f486` (25.0.1). No source execution or installation was performed.

**U-APP** = [SPECS.md, Superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility): explicit approval to proceed with source-derived fixtures without guaranteed byte parity. This supersedes historical strict-blocker statements, not the prohibition on source execution/install. **S-BASE** = [fixture README](../fixtures/source-derived/README.md), [manifest](../fixtures/source-derived/manifest.json), [coverage](../fixtures/source-derived/coverage.json); **S-COLOR** = [color manifest](../fixtures/source-derived/color/manifest.json). These are committed compatibility expectations, NOT authenticated source captures or target-generated expectations. CGC `find_code("asSummary")` reconfirmed `lib/index.js:479` aggregation/comparator/reinsertion; stable ties below are an explicit profile choice, not recovered Node behavior.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Read a complete report (Priority: P1)

As a consumer, I can select tree, JSON, CSV, Markdown, or summary without losing source ordering or changing the representation of missing values.

**Why this priority**: Reporting is the slice's primary usable output.

**Independent Test**: Supply an ordered in-memory record set to each helper/CLI formatter; compare the literal fragments below and source-derived contract tests without scanning dependencies.

**Acceptance Scenarios**:

1. **Given** the default CSV record `abbrev@1.0.9` with licenses `ISC` and repository `https://github.com/isaacs/abbrev-js`, **When** rendered without custom format, **Then** the header and first row equal G-002 below, with no terminal LF in the helper result. [G-002, E-004]
2. **Given** `{foo:{}}`, **When** rendered as default CSV, **Then** its data row is `"foo","",""`; **When** rendered as default Markdown, **Then** its helper result is `[foo](undefined) - undefined`. The Markdown expectation is statically derived, not an observed capture. [G-006, E-004]
3. **Given** all five mode flags truthy and coloring ineligible, **When** the CLI selects its report, **Then** it selects JSON only, using two-space indentation and one appended LF; the stdout wrapper adds a second LF. [E-002, D-NODE, S-BASE]
4. **Given** tree input `{apples:'gala',oranges:'mandarin'}`, **When** `asTree` runs, **Then** its result is `├─ apples: gala\n└─ oranges: mandarin\n` (escape notation); `print` adds one console LF. [D-TREE, E-004]
5. **Given** ordered records with licenses `MIT`, `MIT`, `ISC`, `['MIT','ISC']`, and `''`, **When** summarized, **Then** counts are `MIT:2`, `ISC:1`, `MIT,ISC:1`, the falsy license is omitted, and `ISC` precedes `MIT,ISC` under the selected stable first-appearance tie rule; no lexical tie-breaker is added. [A-ALG, E-004, D-NODE, S-BASE]
6. **Given** the 37 manifest cases with ordered `inputRecords`, fixed options and optional format, **When** tests enumerate the existing `files[<mode>.<channel>]` entries, **Then** all 179 listed case/mode cells match their `.report` and `.stdout` bytes after declared token substitutions, with empty listed stderr and status 0 at this successful report seam; the six unlisted case/mode cells pass the explicit structural assertions below instead of looking up nonexistent files. This proves compatibility with static expectations only. [S-BASE, U-APP, D-TREE, A-ALG]
7. **Given** P-011 and P-011-csv derived using their respective original options, **When** either final record is rendered through all five modes, **Then** it matches its own manifest files; selecting the CSV renderer alone does not retroactively sanitize P-011's record, while a real CSV scan uses P-011-csv's sanitized record. [S-BASE; F-004 seam]

### User Story 2 — Select custom report fields (Priority: P2)

As a report consumer, I can use arbitrary ordered format keys and an optional CSV component prefix, including fields whose configured inclusion value is false.

**Why this priority**: Custom columns make reports usable by downstream tooling without changing record derivation.

**Independent Test**: Render supplied records and format objects directly, without loading configuration files.

**Acceptance Scenarios**:

1. **Given** format keys `name,description,pewpew` in that order and the abbrev values below, **When** custom CSV is rendered, **Then** G-003's exact header/row are produced; with prefix `main-module`, G-004's header/row are produced instead. [G-003, G-004, E-004]
2. **Given** record `foo:{}` and format `{name:false}`, **When** rendered, **Then** CSV is `"module name","name"\n"foo","undefined"` and Markdown is ` - **[foo](undefined)**\n    - name: undefined`, with no helper terminal LF. These are source-derived expectations, not captured goldens. [E-004, A-ALG, F-009 seam]
3. **Given** custom value `['MIT','ISC']`, null, or an absent field, **When** rendered in custom CSV, **Then** its quoted cell is respectively `"MIT,ISC"`, `"null"`, or `"undefined"`; an embedded quote or LF is not escaped. Compare M-array, M-missing-fields and M-quotes-newlines's committed mode files where covered; additional typed inputs are contract assertions, not captures. [E-004, D-NODE, S-BASE]

### User Story 3 — Preserve styling and mutation behavior (Priority: P3)

As a CLI consumer, I receive source-compatible color behavior, including its destructive key-mutation quirks, rather than a silently corrected output.

**Why this priority**: Styling is observable and can change report contents, not merely presentation.

**Independent Test**: Supply ordered records/options and a controlled chalk-compatible enabled/disabled profile to the mutation seam.

**Acceptance Scenarios**:

1. **Given** key `pkg@1`, parsed color true, no out/json/csv/markdown, and disabled global chalk, **When** CLI key coloring runs, **Then** assignment recreates `pkg@1` followed by deletion of that same key, leaving no record. [E-002, D-COLOR]
2. **Given** key `@scope/name@1` under those same conditions, **When** key coloring runs, **Then** the resulting key is `@scope/name`, not the original versioned scoped key. [E-002, A-ALG]
3. **Given** parsed color true and summary or files enabled, **When** eligibility is evaluated, **Then** those flags do not suppress key mutation; a truthy out/json/csv/markdown does suppress it. [E-002]
4. **Given** an upstream `UNKNOWN` or `UNLICENSED` value already styled via `chalk.bold.red`, **When** rendered without key coloring, **Then** the value is not de-styled; JSON serializes any embedded ESC as `\u001b`. Full ANSI streams are compatible structural cells, not authenticated byte assertions. [E-004, D-COLOR, D-NODE, S-COLOR]
5. **Given** S-COLOR's `normal-key` input `a@1` and enabled global styling, **When** key mutation runs, **Then** its sole key is `\u001b[34ma\u001b[39m\u001b[2m@\u001b[22m\u001b[32m1\u001b[39m` (JSON escape notation); the disabled-global case yields `{}`. For `scoped-key`, assert the segments `['','@','s/p']` and discarded true version; do not pretend the manifest supplies a complete scoped ANSI stream. [S-COLOR, E-002]

### Edge Cases

- Empty records: tree/summary/Markdown helper `''`; default CSV header only; CLI Markdown `\n`; JSON formatted `'{}\n'`; stdout adds one LF to each. These are static call-contract deductions, not full-stream goldens. [E-002, E-004]
- Empty/falsy custom format uses default CSV/Markdown; truthy format with enumerable keys uses custom mode, even if values are false. Truthy string/array/error configuration follows JS `Object.keys`, not an invented schema; F-009 owns validation/error-as-value behavior. [A-ALG, E-004]
- Numeric-looking field/group names enumerate as JS canonical integer indices first; do not trust Go map order. Duplicate colored keys and collisions obey assignment/delete against the original key snapshot. [A-OUT, E-002, D-NODE]
- Blank keys, nested arrays/nulls, circular ancestor identity and functions must follow treeify's contract, not generic tree output. Prototype-like summary keys and nonordinary JS coercions require structural assertions of the literal operations below, not arbitrary Go-map behavior. No authenticated oracle is claimed; nested tree formatting and runtime-specific serialization remain declared compatible cells. [D-TREE, E-004, S-BASE]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The Go target MUST preserve the callable helper distinctions and first-truthy CLI mode order `json > csv > markdown > summary > tree`, after key mutation. Formatting MUST occur even when files delivery wins. Example: json+csv selects `JSON.stringify(records,null,2)+'\n'`, never a CSV header. [E-002, E-004, G-002, S-BASE]
- **FR-002**: JSON MUST match the source `JSON.stringify(records,null,2)` contract: two spaces, insertion/JS enumeration order, omission of undefined object fields, null for undefined array entries, source escaping, then one LF. Example: empty records → `'{}\n'` at the CLI formatter seam (M-empty-after-filter). No alphabetic field re-sort or Go default escaping policy may substitute for this contract. Special integer keys/surrogates require additional structural assertions under the compatible profile, not a historical serialization guarantee. [E-002, A-OUT, D-NODE, S-BASE]
- **FR-003**: CSV MUST follow every CSV rule below, including false-valued custom columns, default falsy fallbacks, component prefix truthiness, JS coercion, and no escaping/no terminal LF. Examples and limited baseline: G-002..004, G-006 and Story 2. [E-004, A-ALG]
- **FR-004**: Markdown MUST follow both templates below, including literal `undefined`, no escaping, and the helper/CLI newline distinction. Examples and limited baseline: G-005 and Story 1/2. [E-002, E-004, A-ALG]
- **FR-005**: Tree and summary MUST replicate treeify `asTree(value,true)` including nested traversal, blank keys, null, arrays, functions, circular markers, and per-line LF; summary MUST apply the count/coercion/sort/reinsertion procedure below with selected stable first-appearance ties. `print` MUST append one console LF to `asTree`. Examples: D-TREE apples/oranges and Story 1 summary; S-BASE supplies complete selected tree/summary fixtures, while G-001 is illustration only. [E-004, D-TREE, S-BASE]
- **FR-006**: Renderers MUST preserve upstream record property presence and mutation order, JS Object.keys integer-index behavior, license arrays and exact sentinel values, not hardcode a reduced schema. Example `{foo:{}}` produces G-006's CSV row, not synthesized `UNKNOWN`; missing Markdown repository produces `(undefined)`. [A-OUT, G-006, E-004]
- **FR-007**: CLI coloring MUST follow the eligibility, snapshot, split, assignment and deletion rules below without fixing scoped keys, collisions or same-key deletion. Example enabled eligibility + globally disabled chalk + `pkg@1` → deleted record; `@scope/name@1` → `@scope/name`. S-COLOR's exact normal-key bytes and disabled-global expected records MUST be asserted, with scoped segments asserted separately. [E-002, D-COLOR, S-COLOR]
- **FR-008**: Parsed color and global chalk enabled/level MUST remain distinct. Replication MUST preserve blue/dim/green key styles, bold.red upstream sentinel styles, nested/reset/platform behavior from the selected chalk-compatible dependency profile, and existing ANSI embedded in values. Example upstream styled sentinel remains styled even if `out` suppresses key mutation. S-COLOR pins selected ANSI value bytes, not complete CLI streams; terminal/environment detection, nested styling and full ANSI reports require structural assertions under the disclosed compatible profile. Do not remove this functionality or claim historic ANSI identity. [E-002, E-004, D-COLOR, S-COLOR, S-BASE]
- **FR-009**: Formatting MUST emit the exact helper/formatted/stdout boundary strings in the whitespace table, using UTF-8 and LF without universal CRLF conversion. Example G-002 helper rows have a single separating LF and no terminal LF; CLI stdout adds one LF. F-007 owns actual writes and exports. [A-OUT, E-002, G-002..005]
- **FR-010**: Tests MUST enumerate and consume the manifest's 179 existing case/mode cells at the `.report` and `.stdout` seams, using committed expected files and declared substitutions only; they MUST NOT assume every case lists every mode. The six unlisted cells MUST pass the structural assertions below, retaining full renderer functionality under the declared compatibility limits. Expected bytes MUST NOT be regenerated from target output, trimmed, field-sorted or newline-normalized. Structural assertions MUST supplement, not replace, existing byte fixtures for declared limited cells. No source execution/install is authorized. [S-BASE, U-APP, D-TREE, A-ALG]

### Output Contract

#### Acceptance baseline — committed static expectations, not authenticated streams

The authoritative selected report-byte baseline is S-BASE's 37-case manifest: each case names ordered inputs, options, optional format and existing `files[<mode>.<channel>]` paths/byte lengths/SHA256. Modes are `tree,json,csv,markdown,summary`; channels are `report,stdout,stderr`. Enumerate the actual file entries: tree has 33 cells, JSON 37, CSV 37, Markdown 37 and summary 35, totaling **179 case/mode cells (179 report/stdout pairs)**. The six unlisted cells require the structural assertions below, not fabricated file paths or new goldens. This is not an exhaustive Cartesian product or proof of historical parity. `.report` is CLI formattedOutput/raw-out seam; `.stdout` adds one LF; successful-case stderr is zero bytes and status 0. Hashes describe original tokenized bytes; substitute `<ROOT>` in both input and expected copies using a fresh absolute POSIX root before comparison. Do not rewrite committed fixtures. [S-BASE, U-APP]

| Case family / assertion | Required acceptance mapping |
|---|---|
| P-001..P-013, P-001-unknown, P-011-csv | All five mode files from final ordered records; private, UNKNOWN, guessed/file-only/uncommon values and custom projections stay intact. F-004 owns derivation assertions. |
| M-base, M-unknown, M-onlyunknown, M-private-filter, M-whitelist, M-blacklist-replaces, M-exclude, M-relative | All five modes; selection/path-producing assertions belong to F-005/F-004, not inferred from renderer tests. |
| M-custom-false, M-component-default, M-component-custom | All five modes; default/custom/component CSV and false-valued field inclusion. |
| M-missing-fields, M-array | JSON/CSV/Markdown/summary byte files; tree structural assertions below. |
| M-quotes-newlines, M-sanitized-text | JSON/CSV/Markdown byte files; tree and summary structural assertions below. |
| M-empty-after-filter, M-classifier-sentinels | All five modes; empty/sentinel edge bytes. |
| I-all, I-production, I-development, I-both, I-direct | All five modes at ordered-record seam; passing this seam alone does not establish graph resolution. |
| color/manifest.json | Exact disabled-global records and enabled normal-key value; scoped segments/version loss structural assertions. No complete ANSI stream fixture claimed. |
| Limited cells in coverage.json | Additional integer-key/surrogate/undefined/coercion, nested-tree/function/circular/blank-key, summary tie/prototype and color eligibility/collision/reset/environment assertions preserve full contracts; classification remains compatible, not historic identical. |

**Required structural acceptance for the six unlisted cells**: use each case's unchanged ordered input and fixed options. Assert the following tree/summary structure and values together with FR-009's per-line LF and stdout = formatted + one LF seam. These are D-TREE/A-ALG contract assertions, not full-stream byte goldens; nested-tree/runtime formatting retains Analysis B-002 and S-BASE/coverage.json's compatible status. No missing cell excludes functionality. [E-004, D-TREE, A-ALG, S-BASE, U-APP]

| Unlisted case/mode cell | Required structural assertions |
|---|---|
| M-missing-fields / tree | Emit the sole package node `foo` with no child fields; do not synthesize licenses, repository, or sentinel values. |
| M-array / tree | Emit `dual@1`, then its `licenses` array as a nested node with index children `0: MIT`, `1: ISC` in that order; do not flatten the tree array into `MIT,ISC`. |
| M-quotes-newlines / tree | Emit `a@1` with `licenses: MIT` before `description`; retain description value `a"b\nc` (escape notation) without escaping the quote or flattening its embedded LF. |
| M-quotes-newlines / summary | Aggregate one group `MIT` with count `1`; description contributes no group. |
| M-sanitized-text / tree | Emit `text@1` with `licenses: MIT` before `licenseText: 'A' B C`; preserve the supplied sanitized text, without re-derivation. |
| M-sanitized-text / summary | Aggregate one group `MIT` with count `1`; licenseText contributes no group. |

P-011 uses its fixed noncsv original derivation options, retaining intentional CR/LF in licenseText even for its CSV rendering-seam file. P-011-csv uses original `_args.csv=true` and the quote substitution/CR-LF flattening branch; direct callable flatten without `_args` also takes that sanitization branch. Rendering selection MUST NOT change the already-derived input. This flag-less/input seam remains owned by F-004, while F-006 preserves the supplied result unchanged. [S-BASE]

The following block bodies are verbatim from Analysis G-001..005. Block storage/newlines are not source stream captures; G-006 pins a substring only. These fragments remain supporting evidence alongside S-BASE, not authenticated goldens. Each output FR cites these and/or S-BASE/S-COLOR with worked examples above. [Analysis G-001..006, U-APP]

**G-001** (historical README tree, not current field-order evidence):
```text
└─ debug@2.0.0
   ├─ repository: https://github.com/visionmedia/debug
   └─ licenses: MIT*
```

**G-002** (asserted header/first row):
```text
"module name","license","repository"
"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"
```

**G-003** (asserted custom header/first row):
```text
"module name","name","description","pewpew"
"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"
```

**G-004** (asserted component custom header/first row):
```text
"component","module name","name","description","pewpew"
"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"
```

**G-005** (separate asserted first lines, default then custom):
```text
[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC
```
```text
 - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**
```

**G-006**: `{foo:{}}` → renderer substring `"foo","",""`. Classifier value examples `Undefined` and null are not renderer stream fixtures. [Analysis G-006]

#### Field order and presence [A-OUT, E-004]

| Output | Exact emission order / condition |
|---|---|
| Default CSV | `"component"` iff prefix truthy; `"module name","license","repository"` |
| Custom CSV | `"component"` iff prefix truthy; `"module name"`; each `Object.keys(customFormat)` key, even false-valued |
| Default Markdown | `[key](repository) - licenses` |
| Custom Markdown | ` - **[key](repository)**`; then `    - field: value` per format key |
| JSON/tree record | Existing JS enumeration order, not format-column order |
| Summary | Coerced truthy-license key → count, following aggregation below |

Upstream ordinary insertion sequence is `licenses`; conditional `private`; conditional `repository`; conditional `url` from url.web; conditional `publisher`, `email`, `url` from author; conditional `dependencyPath`; arbitrary custom keys in format order; conditional `path`; conditional `licenseFile`, `licenseText`, `copyright`; conditional `noticeFile`. Overwrite retains position; custom projection can insert later names early. Undefined properties can be present internally but omitted from JSON. These are input provenance constraints, not a request to rebuild fields in the renderer. Top-level F-005 inputs preserve JS UTF-16 lexical sort, subject to JS integer-index enumeration and subsequent key mutation. [A-OUT]

#### Sentinels and literal/coercion table [A-OUT, A-ALG]

| Input/branch | Exact renderer behavior |
|---|---|
| Upstream unknown/private | Preserve `UNKNOWN` / `UNLICENSED` (possibly already styled); no renderer classification |
| Guessed license | Preserve `MIT*` (G-001); do not strip `*` |
| Classifier values | No reinterpretation of `Undefined`, `Custom: ` + capture, null; F-004 owns normalization |
| Default CSV licenses/repository falsy | `""` via `value || ''` |
| Custom CSV missing / null / array `['MIT','ISC']` | `"undefined"` / `"null"` / `"MIT,ISC"` |
| Markdown missing / null / array | `undefined` / `null` / `MIT,ISC` in the template |
| Caller defaults `none`, `no`, `''` | Literal supplied values, not automatic defaults |

#### Whitespace and channels [A-OUT, E-002, D-TREE]

Escape notation `\n` below denotes byte LF; no implied terminal LF beyond the formula.

| Mode | Helper result | CLI formatted string (raw file seam) | CLI stdout seam |
|---|---|---|---|
| JSON | no source JSON helper | `JSON.stringify(records,null,2)+'\n'` | formatted + `\n` |
| CSV | quoted columns joined `,`, rows joined `\n`, no terminal LF | helper unchanged | formatted + `\n` |
| Markdown | lines joined `\n`, no terminal LF | helper + `\n` | formatted + `\n` |
| Tree/summary | each treeify line + `\n`; empty `''` | helper unchanged | formatted + `\n` |
| print | `asTree` through console.log | not CLI selection | tree helper + `\n` |

JSON indentation = 2 spaces. Custom Markdown heading prefix = 1 space + `- `; property prefix = 4 spaces + `- `. Tree ancestors use 3-character segments, with exact glyph rules below. Embedded quotes/newlines in CSV and Markdown are untouched by the renderer; upstream licenseText sanitation belongs to F-004. F-007 files delivery suppresses report stdout but formatting/key mutation still occurs first.

### Algorithm Fidelity

Complete ordered application rule table, including fallback branches [A-ALG, E-002, E-004]:

| Stage | Ordered rules |
|---|---|
| 1. Key eligibility | `args.color && !args.out && !(args.csv || args.json || args.markdown)`; otherwise skip mutation. Neither summary nor files disables it. |
| 2. Mutation | Snapshot `Object.keys(json)`. For each original key: `parts=key.split('@')`; `newKey=chalk.blue(parts[0])+chalk.dim('@')+chalk.green(parts[1])`; `json[newKey]=json[key]`; `delete json[key]` unconditionally. No scoped-key correction, collision guard or equal-key exemption. |
| 3. Mode | First truthy json → stringify + LF; else csv → asCSV; else markdown → asMarkDown + LF; else summary → asSummary; else asTree. |
| 4. CSV header | If customFormat truthy AND Object.keys length > 0: optional component header, module name, quoted format keys. Else optional component header, fixed module name/license/repository headers. |
| 5. CSV rows | Existing record order. Optional quoted prefix iff truthy. Custom: quoted key then quoted `module[field]` in format order. Default: quoted key, quoted `(licenses||'')`, quoted `(repository||'')`; source pushes the triple as an array then joins, preserving JS array-to-string behavior. Quote concatenation is not escaping. Columns join comma; rows join LF; no terminal LF. |
| 6. Markdown | Same custom predicate. Custom: heading template then each field template in format order. Else default template. Concatenation performs JS coercion. Join LF; empty records → `''`; no helper terminal LF. |
| 7. Tree | `treeify.asTree(sorted,true)`; hideFunctions unspecified. No additional sorting or schema filtering. |
| 8. Summary | Create ordinary `{}` licenseCountObj. Iterate record keys; iff licenses truthy, use licenses as JS property key: `obj[licenses]=obj[licenses]||0; obj[licenses]++`. Enumerate Object.keys into `{license,count}` array. Sort comparator exactly `b.count-a.count`, no lexical tie-breaker; static-compat-v1 explicitly selects stable first-appearance ties. Insert entries into new ordinary object in that order. Call treeify.asTree(obj,true). JS integer-index enumeration still applies after insertion. Falsy licenses: skip. |
| 9. print/delivery seam | print independently console.logs asTree. CLI passes formatted result to F-007, whose stdout branch adds one LF; raw file branch does not. |

**Dependency fidelity**:

- **D-TREE — treeify ^1.1.0**, Analysis Source-Dependency Contracts: own enumerable key traversal, no lexical sorting; arrays are objects; primitive suffix `': '+value` when showing values, null has no printed value; ancestor-identity circular suffix `' (circular ref.)'`; root `'.'` not emitted; branch last `└` else `├`; nonempty key prefix `─ `, empty key prefix `──┐`; each nonroot ancestor contributes `(last?' ':'│')+'  '`; append LF per emitted line; empty object → `''`. Preserve source hideFunctions default rather than forcing hiding. Worked documented contract: `{apples:'gala',oranges:'mandarin'}` → `├─ apples: gala\n└─ oranges: mandarin\n`. [D-TREE; FR-005]
- **D-COLOR — chalk ^2.4.1**, Analysis Source-Dependency Contracts: enabled/level can disable styles independently of parsed color; terminal/platform/argv/support and FORCE_COLOR affect support; style composition, later conflicting style precedence, space-separated multiargument calls, nested resets/newlines must match the selected full dependency profile. Application calls are blue(name), dim('@'), green(second split part), and upstream bold.red(sentinel). Disabled example is plain `pkg@1`, followed by the application's destructive delete. Selected normal-key ANSI bytes are pinned by S-COLOR (Story 3); scoped empty-style rendering, automatic detection and complete ANSI reports require compatible structural assertions, not invented historical captures. [D-COLOR, S-COLOR; FR-007/008]
- **D-NODE — Object.keys, JS truthiness/property coercion/concatenation, JSON.stringify, console.log**, Analysis Node builtins contract: preserve integer-index-first enumeration, UTF-16 lexical upstream ordering, missing vs null, array comma coercion and JSON omission/escaping. Example absent field → `"undefined"` custom CSV but omitted JSON object field; default CSV → `""`. Summary inherits ordinary-object semantics, not a sanitized dictionary. [D-NODE; FR-002..006/009]

Architect MUST record adopt/faithful-reimplementation/approximation decisions for these contracts in its owned `../ARCHITECTURE.md`; decisions are pending revalidation (Q5), not implied approval. Baseline references are treeify 1.1.0/chalk 2.4.1 documentary contracts, not a recovered installed lockfile. POSIX, UTF-8, LF, non-TTY, color false and debug disabled apply except explicit assertion cases. B-002 selects stable summary ties and disclosed compatible runtime/dependency behavior; it does not recover historic Unicode/JSON, tree or ANSI provenance. U-APP permits compatibility acceptance, not omitting full renderer/dependency functionality or replacing the rule table with fixture-only special cases. [S-BASE, U-APP]

### Key Entities

- **Ordered records**: ordered package keys → ordered fields, including absent/undefined/null/array/string values; may already contain ANSI.
- **Render options**: mode truthiness, color, out, files, csvComponentPrefix and effective customFormat; no helper automatically applies CLI defaults.
- **Report string**: helper output distinct from CLI formatted string and stdout stream; all are separate byte-test seams.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All 179 case/mode cells enumerated from the 37-case manifest pass byte-level comparisons against their committed `.report`/`.stdout` expectations after declared substitutions, with zero differences, no trimming and no line normalization. Successful-seam listed stderr/status expectations also pass. All six unlisted cells pass the explicit structural acceptance table; no missing file is treated as a skipped functionality test. This is target-versus-static-baseline differential compatibility, NOT authenticated source-system differential parity. [S-BASE, U-APP, R-010, D-TREE, A-ALG]
- **SC-002**: All callable helpers, default/custom/component branches and the listed limited cells have deterministic tests: missing/null/falsy/array, false fields, integer keys/surrogates, quote/LF, empty records, scoped keys, same-key deletion, collisions, stable summary ties, nested-tree details and independent global/parsed color. S-COLOR's exact selected values and structural assertions pass; additional assertions do not replace existing byte cells. [S-BASE, S-COLOR]
- **SC-003**: P-011 and P-011-csv pass independently under fixed original options; five-mode renderer tests preserve each input's derivation-specific licenseText. G-002..006 assertions remain byte-tested at their stated scope, and G-001 remains historical illustration. No fixture or passing test is relabelled an authenticated capture. [S-BASE, G-001..006]
- **SC-004**: Every dependency decision and departure has a conformance row and approval reference; zero unapproved format corrections, ANSI stripping, scoped-key fixes or CSV escaping additions are accepted. U-APP waives guaranteed historic byte parity only; no source install/execution or automated live-source comparison is a gate. [U-APP]

## Conformance Matrix

| Surface | Required status | Current evidence / limit |
|---|---|---|
| Default tree | compatible; exact selected fixture bytes mandatory | All 33 listed tree.report/tree.stdout pairs; four unlisted tree cells use the explicit structural table; nested formatting contract additionally structural, not historical identity |
| JSON / --json | compatible; exact selected fixture bytes mandatory | Every json.report/json.stdout; integer keys/surrogates/undefined serialization additionally structural |
| CSV / --csv | compatible; exact selected fixture bytes mandatory | Every csv.report/csv.stdout; M-quotes-newlines, P-011 versus P-011-csv distinction |
| CSV component/custom fields | compatible; exact selected fixture bytes mandatory | M-component-default/custom, M-custom-false; arbitrary keys/JS coercion additionally structural |
| Markdown / --markdown | compatible; exact selected fixture bytes mandatory | Every markdown.report/markdown.stdout; preserve nonescaping and undefined literals |
| Summary / --summary | compatible; exact selected fixture bytes mandatory | All 35 listed summary.report/summary.stdout pairs; two unlisted summary cells use the explicit structural table; stable first-appearance ties chosen, prototype/integer coercion additionally structural |
| Raw out / stdout / print seams | compatible; exact selected fixture bytes mandatory | .report versus .stdout = one added LF; print tree helper plus LF; actual delivery owned by F-007 |
| Color / --color | compatible | S-COLOR exact normal-key and disabled-global values; scoped segments, eligibility/collisions, nested/reset/platform/detection and complete ANSI reports structural, not authenticated byte cells |
| G-002..006 renderer assertions | compatible; exact assertion bytes mandatory | Original fragment provenance preserved; G-001 historical illustration only |
| Scan/filter/config/export internals | out-of-scope for this slice | F-002/F-004/F-005/F-007/F-009 own behavior; observable input/output seams remain required |

All compatible rows use U-APP's explicit approval, S-BASE and coverage.json. None claims authenticated source-identical output; no renderer/color functionality is excluded. The compact matrix is not exhaustive mode×flag×edge coverage. Binary export acceptance is defined by `../fixtures/source-derived/exports/manifest.json` and F-007, not by report rendering tests.

## Assumptions and Open Decisions

- Restricted records and effective customFormat arrive from owning slices with ordering/types intact. Renderers must not repair them. Go is the target language; no target library/design choice is imposed here.
- **B-001 — authenticated-parity gate waived, NOT resolved**: Complete authenticated historic source stdout/stderr/status/matrix captures remain unavailable. U-APP expressly approves proceeding without guaranteed byte parity using source-derived fixtures. Selected static bytes are now acceptance obligations; they are not evidence of original execution. No further parity-waiver answer is required for this slice. [U-APP, S-BASE, Analysis superseding decision]
- **B-002 — chosen baseline, NOT recovered history**: `static-compat-v1` selects POSIX/non-TTY/UTF-8/LF, color/debug off by default, stable first-appearance summary ties and versioned documentary contracts. Node, resolved/transitive installation and historic ANSI/serialization/tree identity remain unknown; compatible structural cells are explicitly listed above. Architect must disclose full implementation dependency choices without claiming a historic lockfile. [S-BASE, Analysis B-002]
- **Q5**: Existing shared architecture must be revalidated by its owner against this spec and dependency contracts; old PASS/approval text is not authority. Adoption vs faithful reimplementation decisions remain outstanding.
- Tests MUST use the approved static baseline now; the historical strict-parity gate is superseded, not passed by fabricated provenance. Live differential testing remains a maintainer-only, out-of-flow release activity; no source run/install or automated live-source gate is authorized. This spec does not assert a phase PASS. [U-APP, S-BASE]
