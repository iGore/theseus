# Feature Specification: Report Rendering

**Created**: 2026-12-27  
**Status**: Draft  
**Input**: F-009 — JSON, tree, summary, CSV and Markdown.

## Scope

Render the selected ordered package map as JSON, tree, summary, CSV or Markdown. F-002 supplies flags, F-003 the format value, F-007 selected records. F-010 owns key recoloring, stream/file delivery, copies and callback diagnostics; F-008 owns policy failures. The CLI's report selection and report-string newlines are in scope. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Render records (Priority: P1)

An auditor exports a report with all selected records. **Why this priority**: the main report is the product of the scan. **Independent Test**: feed the selected realistic fixture directly to each renderer and compare the complete output examples below.

1. **Given** the realistic fixture and `json:true,csv:true,markdown:true,summary:true`, **When** selecting a renderer, **Then** JSON wins and the complete file report equals the mixed-flags JSON example below; alpha and kappa licenseText are both transformed; with `json:false,csv:true`, CSV wins. [SA-002]
2. **Given** the realistic fixture and its four-key custom format, **When** rendered as CSV or Markdown, **Then** every line equals the corresponding complete example below, including `publisher: undefined`; when rendered as tree, every branch equals the tree example. [SA-002] [SA-003]
3. **Given** `{foo:{licenses:'MIT',repository:'/path/to/foo'}}`, **When** calling `asCSV`, **Then** return `"module name","license","repository"\n"foo","MIT","/path/to/foo"` (quotation marks are literal, no terminal LF). [SA-003] [SA-004]
4. **Given** the `/scan` fixture without a custom format, **When** rendering default CSV or Markdown, **Then** the complete report equals the corresponding default example; **When** CSV has prefix `local-audit`, **Then** the complete report equals the prefixed default example. With `/scan/format.json`, the prefixed CSV equals the custom prefix example. [SA-002] [SA-003]

### User Story 2 - Summarize licenses (Priority: P2)

An auditor counts licenses without losing multi-license grouping. **Why this priority**: summary supports review of large sets. **Independent Test**: render the realistic fixture without other format flags.

1. **Given** the realistic fixture, **When** summary is selected, **Then** the report equals the complete summary example below: `ISC` has count 2 and the beta array is one comma-joined key. [SA-002] [SA-003]
2. **Given** `{a:{licenses:'MIT'},b:{licenses:'ISC'},c:{licenses:'MIT'}}`, **When** summarizing, **Then** return `├─ MIT: 2\n└─ ISC: 1\n`; input `{a:{licenses:'MIT'},b:{licenses:'ISC'}}` instead yields `├─ MIT: 1\n└─ ISC: 1\n`. Derived from code. [SA-003]

### User Story 3 - Preserve helper behavior (Priority: P3)

A caller uses individual renderers and the print helper. **Why this priority**: existing helper tests exercise their direct contracts. **Independent Test**: run TC-001–TC-013 on the listed inputs.

1. **Given** `[{}]`, **When** calling `asTree`, **Then** return `└─ 0\n`; `print([{}])` passes that string to `console.log`, which adds a further LF. [SA-003] [SA-004]
2. **Given** `{foo:{}}`, **When** calling CSV and Markdown with no custom format, **Then** return `"module name","license","repository"\n"foo","",""` and `[foo](undefined) - undefined`, respectively. [SA-003]

### User Story 4 - Preserve renderer failures (Priority: P2)

A caller sees failures rather than silently receiving an incomplete report. **Why this priority**: malformed renderer input must not create misleading output. **Independent Test**: use the `/render-error` fixture and direct helper cases below. [SA-005]

1. **Given** `/render-error/package.json` contains `{"name":"edge","version":"1.0.0","licenses":["hasOwnProperty"]}\n`, no other files, debug off and no filters or policy flags, **When** invoked with `--start /render-error --summary --no-color`, **Then** stdout is `""`, stderr has the TypeError diagnostic specified in Renderer failures, and status is `1`, with no report or `Found error`. [SA-005]
2. **Given** `r={}; r.self=r`, **When** calling `asTree(r)`, **Then** it returns `"└─ self (circular ref.)\n"`; for shared non-ancestor references both branches are rendered in full as in the treeify examples. [SA-005]
3. **Given** `{a:{licenses:"constructor"},b:{licenses:"toString"}}` and standard unmodified `Object.prototype`, **When** calling `asSummary`, **Then** it returns `"├─ constructor: NaN\n└─ toString: NaN\n"`. [SA-005]
4. **Given** the `/scan` beta mutation in Realistic fixture renderer error and JSON success, **When** selecting summary, **Then** stdout is empty, the controlled stderr diagnostic and exit code are exactly those specified there, and no destination is created; **When** selecting JSON instead, **Then** stdout is the complete specified 13-record JSON with two trailing LFs, stderr empty, and exit 0. [SA-002] [SA-005]

### Edge Cases

- Empty records: JSON file `{}\n`, stdout `{}\n\n`; CSV helper returns its header, no LF, stdout adds one LF; Markdown helper `""`, CLI report `"\n"`, stdout `"\n\n"`; tree/summary helper `""`, stdout `"\n"`. [SA-002]
- `csv` influences licenseText extraction even when JSON wins; its input record changes independently of output precedence. [SA-002]
- Unescaped quotes, commas, pipes, newlines and links may yield invalid CSV/Markdown; never repair them. [SA-002] [SA-003]

## Requirements

### Functional Requirements

- **FR-001**: MUST select first truthy in order JSON, CSV, Markdown, summary, tree fallback; e.g. JSON+CSV renders JSON while CSV alone renders CSV. [SA-002]
- **FR-002**: MUST serialize the whole map with JavaScript JSON.stringify(value,null,2) semantics, preserving JS own-key order, omitting undefined object members, mapping undefined array members to null, and CLI report suffix LF. Example `{a:{x:undefined,y:[undefined]}}` → `{\n  "a": {\n    "y": [\n      null\n    ]\n  }\n}\n`. [SA-002]
- **FR-003**: MUST match indexed treeify 1.1.0 semantics in the algorithm and examples; `asTree({foo:{licenses:'MIT'}})` → `└─ foo\n   └─ licenses: MIT\n`. `print` calls console.log with this string. [SA-003]
- **FR-004**: MUST count each truthy license value as one JS-coerced key and apply the exact stable count sorting and JS object enumeration described below; use the complete fixture summary. [SA-003]
- **FR-005**: MUST produce CSV and Markdown according to the ordered table below, including custom false fields, JavaScript coercion, prefix and no escaping. `asCSV({foo:{}},{x:false})` → `"module name","x"\n"foo","undefined"`. [SA-003]
- **FR-006**: MUST preserve all source assertions TC-001–TC-013; historical graph-dependent cases retain their exact predicates rather than an invented full graph. [SA-004]
- **FR-008**: MUST propagate renderer exceptions without an application-authored message or partial report; CLI failure precedes file/copy creation, with controlled streams and status as specified under Renderer failures. [SA-005]
- **FR-007**: MUST retain the preexisting selected record field order and values, including private `UNLICENSED`, guessed stars and relative vs absolute paths; projection and selection are upstream. [SA-002]

### Output Contract

Own-key order is JS `Object.keys`: integer index keys ascending first, other keys insertion order. F-007 typically sorts package IDs by UTF-16 lexical order; F-010 may recolor/reinsert keys first. The exact record order is `licenses`, optional `private`, `repository`, `url`, `publisher`, `email`, `dependencyPath`, custom keys, `path`, `licenseFile`, `licenseText`, `copyright`, `noticeFile`, subject to insertion/overwrite and omission rules in F-007. Numeric keys precede others. [SA-002]

| Format | Field order, literals, order, whitespace |
|---|---|
| JSON | Outer package ID → record fields in own-key order; string and JSON values exactly as supplied; 2-space indent, LF; report has one final LF; stdout adds another. Undefined object properties omitted, undefined array slots `null`. No `<>&` escaping. |
| Tree | Every own key in order, labels `├─ ` / `└─ `, ancestry `│  ` / `   `, scalar suffix `: <value>`, no suffix for objects/null. Each emitted line ends LF; stdout adds one. |
| Summary | License coerced to one key; count descending, ties initial JS key enumeration in stable-sort runtime; final object JS key enumeration can reorder integer keys. Same tree layout and LF as tree. |
| CSV | Optional `"component",` then `"module name","license","repository"`, or `"module name"` followed by all custom keys quoted in order. Values quoted, comma-separated without escaping. Default missing/falsy licenses and repository `""`; custom missing `"undefined"`, null `"null"`, arrays comma-joined. LF between lines; no report final LF; stdout adds one. |
| Markdown | Default `[<id>](<repository>) - <licenses>`; custom ` - **[<id>](<repository>)**` then `    - <key>: <value>` in custom key order. `undefined` literal for absent; array comma-joined; no escaping. Lines joined LF; CLI report adds LF and stdout adds another. |

### Algorithm Fidelity

Ordered renderer rules, with fallback; keys and values use JS semantics. [SA-002] [SA-003]

1. If JSON, use JSON serialization and append LF; else if CSV use `asCSV(records,customFormat,prefix)`; else if Markdown use `asMarkDown(records,customFormat)` plus LF; else if summary use `asSummary(records)`; else use `asTree(records)`.
2. CSV custom mode iff format truthy and `Object.keys(format).length > 0`, otherwise default. Prefix is included iff truthy; custom columns include every own key, even `false`; default fields use `value || ''`; custom uses `module[item]` without fallback. Wrap each raw JS-coerced value in `"`, join with `,`, records with LF. No quote doubling. Example custom `{x:false}` with `{foo:{x:'a"b'}}` → `"module name","x"\n"foo","a"b"`; absent format with `{foo:{}}` → `"module name","license","repository"\n"foo","",""`.
3. Markdown same custom-mode condition. Custom key blocks always include repository even when undefined and each format key, regardless of its format value; otherwise one default line per record. Join LF; no escaping. Example `{foo:{repository:'/x',licenses:['MIT','ISC']}}, {x:false}` → ` - **[foo](/x)**\n    - x: undefined`; without format → `[foo](/x) - MIT,ISC`.
4. Summary uses the complete ordinary-object counting, coercion and ordering rules and worked special-key cases under Summary special keys below. [SA-005]
5. treeify 1.1.0 uses the exact traversal and worked cases under Treeify traversal below. [SA-005]

### Treeify traversal

[SA-005] Evidence: indexed `/workspace/node_modules/treeify/treeify.js` (`makePrefix`, `filterKeys`, `growBranch`, `asTree`) and its `package.json` **1.1.0**; indexed `/workspace/lib/index.js` (`asTree`, `asSummary`, `print`). Both source call paths pass `showValues=true` and **do not** pass `hideFunctions`. The library's unrelated `asLines` API is not the application path.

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

Realistic fixture follows these same steps: first branches start `├─ alpha@1.0.0\n│  ├─ licenses: MIT OR ISC\n`; beta license list becomes child keys `0`,`1`,`2`; alpha/kappa license text literals contain unindented continuation lines; final `└─ theta@1.0.0` ends with `   └─ path: /scan/node_modules/theta\n`. Summary has the separate complete fixture output below. Reconstruction risk **moderate**, especially prototype collisions, ancestry and newer versus unpinned legacy JS enumeration.

### Summary special keys

**Summary uses two normal `{}` objects**, not clean dictionaries. For each truthy `.licenses`, perform JS property-key coercion, then `counts[key] = counts[key] || 0; counts[key]++`. Thus numeric/index-looking keys may reorder at both `Object.keys` passes, and symbols used as count keys never enter the sorted entries. Arrays group by their whole coercion: ordinary string array yields comma-joined value with empty slots for null/undefined; a truthy empty array groups under the empty string, giving an empty-key tree glyph. Comparator is exactly `b.count - a.count`; no explicit secondary comparator (ties stable on modern Node, and NaN comparator results act as 0). Do not replace inherited properties such as `constructor` with a zero default. The following examples assume unmodified standard `Object.prototype` and current ECMAScript own-key order:

| Direct summary input | Exact output or failure |
|---|---|
| `{a:{licenses:"__proto__"}}` | `""`; first assignment goes through inherited setter, increment converts inherited prototype object to NaN and primitive write does not create an own property; no count key survives. |
| `{a:{licenses:"constructor"},b:{licenses:"toString"}}` | `"├─ constructor: NaN\n└─ toString: NaN\n"`; inherited functions are truthy initial values; conversion on increment makes own `NaN` counts; results compare as tie. |
| `{a:{licenses:"hasOwnProperty"}}` | Own count becomes `NaN`, copied as own into sorted count object, then treeify tries to invoke it as predicate; native TypeError at `obj.hasOwnProperty(branch)`. |
| `{a:{licenses:[]}}` | `"└──┐: 1\n"`; coerced count key `""`, not falsy empty input license. |
| `{a:{licenses:"10"},b:{licenses:"2"},c:{licenses:"MIT"},d:{licenses:"MIT"}}` | `"├─ 2: 1\n├─ 10: 1\n└─ MIT: 2\n"`; sort places MIT count first logically but final object reenumerates integer keys first. |


### Renderer failures

[SA-005] **Renderer boundary.** Neither CLI renderer selection nor the render helpers introduce an explicit error message, `catch`, or `process.exit`. Direct helper native errors **throw to caller**; no streams unless caller chooses to print, and `print` invokes `console.log` only after `asTree` returns. In CLI callback, a renderer exception escapes **before** `asFiles`, output-directory creation, report writes, or stdout report; in a plain Node subprocess with no handler it appears on stderr and exits **1**. If an earlier callback error existed, CLI has already printed `Found error` and that error, and optional debug can already have emitted lines; those are not renderer diagnostics. No exception below is converted into `Found error` by rendering. Use semantic class/trigger plus representative modern wording; Node patch/version isn't pinned and native text/stack can vary. Stack, location excerpts and version banner stay out of scope.

| Renderer / triggering input | Throw point and controlled expectation |
|---|---|
| Tree or summary with shadow/absent `hasOwnProperty` and any enumerable key | Native TypeError at exact expression `obj.hasOwnProperty(branch)`; modern diagnostic `TypeError: obj.hasOwnProperty is not a function`. Tree may have accumulated internal strings, but never returns or writes a partial report. Empty null-prototype object is not a failure. |
| CSV, Markdown or summary direct helper called with `sorted=null`/`undefined` | `Object.keys(sorted)` throws native TypeError (modern `Cannot convert undefined or null to object`). No return even if CSV already built internal header. Tree on these inputs returns empty instead. |
| Input map `{foo:null}` to direct helper | CSV default hits `.licenses`; CSV custom hits first selected `module[item]` (no fallback); Markdown both layouts hit `.repository`; summary hits `.licenses`. These are native TypeErrors, e.g. modern `Cannot read properties of null (reading 'licenses')` for CSV default/summary. Tree/JSON do not reject null record values for this reason. |
| Symbol used as concatenated value in tree, CSV, or Markdown | Native TypeError at `': ' + root` or format concatenation (modern `Cannot convert a Symbol value to a string`). Distinct from summary's symbol-as-key omission. Likewise an object without a usable primitive conversion can throw in concatenation or summary key coercion (modern `Cannot convert object to primitive value`). Runtime getter/proxy/override exceptions are not caught. |
| JSON formatter injected with an enumerable cycle or a BigInt without serializing `toJSON` | `JSON.stringify(records,null,2)` throws native TypeError (modern headings `Converting circular structure to JSON` and `Do not know how to serialize a BigInt`). No report LF appended and no writes. Shared *acyclic* reference is not a cycle. Native serialization intentionally calls `toJSON` when callable; exceptions propagate. These adversarial JS values are not manufactured by ordinary acyclic manifest/config JSON files. |
| Tree recursion on sufficiently deep acyclic (or before reaching a distant cyclic backedge) input | Native `RangeError` at stack exhaustion (modern `Maximum call stack size exceeded`); no deterministic source-level depth threshold or partial write. |

**Reachable CLI failure fixture (derived, not executed):** `/render-error` exists and has only `package.json` = `{"name":"edge","version":"1.0.0","licenses":["hasOwnProperty"]}\n` (no `node_modules`). Invoke `--start /render-error --summary --no-color` with debug off, no filters or policy flags. `flatten` takes raw array member and unwraps to string `"hasOwnProperty"`; post-selection retains it unchanged. `asSummary` creates own property `"hasOwnProperty":NaN` as above; treeify throws before delivery. Stdout exactly `""`, stderr native TypeError diagnostic with the semantic message above, no application-authored `Found error` or other renderer diagnostic, ordinary Node exit **1**. Adding `--out /render-error/report` or `--files /render-error/copies` does not bypass rendering, and neither destination is written/created by this invocation. `--json --summary` instead selects JSON and emits the license string. This is separate from the canonical successful `/scan` fixture and from F-003 null-config, F-007 selection, F-008 policy and F-010 sink errors.


**Controlled CLI stderr example:** For the `/render-error` fixture above, assume a modern Node/V8 variant that renders the diagnostic line as shown, no preloads/handlers, debug off, and no earlier callback error. Excluding runtime-owned stack, source excerpts and banner, complete stderr is `"TypeError: obj.hasOwnProperty is not a function\n"`, stdout is `""`, and exit status is `1`. Exact native wording varies with unpinned Node versions. The same conditions with `--json --summary --no-color` instead produce stdout `"{\n  \"edge@1.0.0\": {\n    \"licenses\": \"hasOwnProperty\",\n    \"path\": \"/render-error\"\n  }\n}\n\n"`, stderr `""`, exit `0`; JSON takes precedence. [SA-005]

### Realistic fixture renderer error and JSON success

**Derived from code, not executed.** Start with the complete `/scan` fixture; change only `node_modules/beta/package.json` to the following complete UTF-8 bytes with one terminal LF:

```json
{"name":"beta","version":"1.0.0","url":{"web":"https://beta.example"},"licenses":["hasOwnProperty"]}
```

Run from `/scan` with `--start /scan --relativeLicensePath --customPath /scan/format.json --summary --no-color`; no filters, policy flags, debug output, preloads, or exception handler. Beta's single array member unwraps to the string `"hasOwnProperty"`; the other 12 records remain present with their original values. The inherited normal-object `hasOwnProperty` is counted as a truthy function, incremented to `NaN`, and becomes an own non-callable property; treeify attempts `obj.hasOwnProperty(branch)` and throws before stdout, output-directory creation, report writes or file copies. No `Found error` is printed. [SA-002] [SA-005]

Under the explicitly controlled modern Node/V8 diagnostic spelling, complete stdout is `""`; complete stderr excluding runtime-owned stack, source excerpts and banner is `"TypeError: obj.hasOwnProperty is not a function\n"`; exit status is `1`. Native wording is not pinned, but the error class and failure operation are. Adding `--out /export/report` or `--files /export/copies`, assuming each destination absent, creates neither destination. [SA-005]

**Opposite-format success:** On the same mutated fixture and conditions, replace `--summary` with `--json`; exit status `0`, stderr `""`, and stdout is the complete JSON below plus **two LF characters** after its last `}` (the first is the report LF and the second is stdout's added LF). With `--out /export/report.json` instead, file bytes are this same JSON plus one LF and stdout is `""`. Both branches retain beta's URL and all 13 records. [SA-002] [SA-005]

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
    "licenseText": "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"",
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
    "licenses": "hasOwnProperty",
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
    "licenseText": "Apache License\n\nAutomatic detection."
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

### Key Entities

- **Selected record map**: ordered package IDs mapped to dynamic records from F-007. [SA-002]
- **Format value**: F-003 value; own enumerable keys drive custom columns, not their truthiness. [SA-003]
- **Report string**: chosen renderer's complete output before F-010 delivery. [SA-002]

## Complete Examples — Realistic Fixture

All examples are **derived from code, not executed**. Input is exactly `ANALYSIS.md` § Realistic fixture, cwd `/scan`, `--relativeLicensePath --customPath /scan/format.json`, color disabled, no filters or policy flags. All 13 records occur: alpha, app, beta, deep, devtool, gamma, kappa, letter, local, mono, shared, spare, theta; installed but undeclared shared and spare are included, ghost and unmet omitted. Each block below is the complete report destined for `--out`; stdout adds exactly one LF to each report. JSON, tree, summary and Markdown report strings end in one LF after the last displayed line; CSV does not. UTF-8 and LF, no BOM. CSV's independent flag transforms both alpha and kappa internal licenseText but those fields are not among the CSV columns. [SA-002]

### JSON

```text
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
    "licenseText": "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"",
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
    "licenseText": "Apache License\n\nAutomatic detection."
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

### Mixed flags: complete collision output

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


### Tree

```text
├─ alpha@1.0.0
│  ├─ licenses: MIT OR ISC
│  ├─ repository: https://code.example/alpha
│  ├─ url: https://author.example
│  ├─ email: a@example.org
│  ├─ description: n/a
│  ├─ audit: checked
│  ├─ licenseModified: no
│  ├─ path: /scan/node_modules/alpha
│  ├─ licenseFile: node_modules/alpha/LICENSE
│  ├─ licenseText: Copyright (c) Alpha

Copyright (c) Other

License "body"
│  ├─ copyright: Copyright (c) Alpha*
│  └─ noticeFile: node_modules/alpha/NOTICE.txt
├─ app@1.0.0
│  ├─ licenses: MIT
│  ├─ description: Root application
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan
├─ beta@1.0.0
│  ├─ licenses
│  │  ├─ 0: BSD-3-Clause
│  │  ├─ 1: Public Domain
│  │  └─ 2: MIT
│  ├─ url: https://beta.example
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/beta
├─ deep@1.0.0
│  ├─ licenses: BSD-3-Clause
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/alpha/node_modules/deep
├─ devtool@1.0.0
│  ├─ licenses: ISC
│  ├─ description: n/a
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/devtool
├─ gamma@1.0.0
│  ├─ licenses: UNLICENSED
│  ├─ private: true
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/gamma
├─ kappa@1.0.0
│  ├─ licenses: Apache*
│  ├─ description: Apache License
│  ├─ audit: unset
│  ├─ licenseModified: no
│  ├─ path: /scan/node_modules/kappa
│  ├─ licenseFile: node_modules/kappa/README.md
│  └─ licenseText: Apache License

Automatic detection.
├─ letter@1.0.0
│  ├─ licenses: Custom: MY-LICENSE.md
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/letter
├─ local@1.0.0
│  ├─ licenses: MIT*
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  ├─ path: /scan/node_modules/local
│  ├─ licenseFile: node_modules/local/LICENSE
│  └─ licenseText: Permission is hereby granted, free of charge, to any
├─ mono@1.0.0
│  ├─ licenses: UNKNOWN
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/mono
├─ shared@1.0.0
│  ├─ licenses: ISC
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/shared
├─ spare@1.0.0
│  ├─ licenses: Public Domain
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/spare
└─ theta@1.0.0
   ├─ licenses: ISC*
   ├─ description: n/a
   ├─ audit: unset
   ├─ licenseModified: no
   └─ path: /scan/node_modules/theta
```

### Summary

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

### CSV custom

```text
"module name","description","audit","licenseModified","publisher"
"alpha@1.0.0","n/a","checked","no","undefined"
"app@1.0.0","Root application","unset","no","undefined"
"beta@1.0.0","n/a","unset","no","undefined"
"deep@1.0.0","n/a","unset","no","undefined"
"devtool@1.0.0","n/a","undefined","no","undefined"
"gamma@1.0.0","n/a","unset","no","undefined"
"kappa@1.0.0","Apache License","unset","no","undefined"
"letter@1.0.0","n/a","unset","no","undefined"
"local@1.0.0","n/a","unset","no","undefined"
"mono@1.0.0","n/a","unset","no","undefined"
"shared@1.0.0","n/a","unset","no","undefined"
"spare@1.0.0","n/a","unset","no","undefined"
"theta@1.0.0","n/a","unset","no","undefined"
```

### Markdown custom

```text
 - **[alpha@1.0.0](https://code.example/alpha)**
    - description: n/a
    - audit: checked
    - licenseModified: no
    - publisher: undefined
 - **[app@1.0.0](undefined)**
    - description: Root application
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[beta@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[deep@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[devtool@1.0.0](undefined)**
    - description: n/a
    - audit: undefined
    - licenseModified: no
    - publisher: undefined
 - **[gamma@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[kappa@1.0.0](undefined)**
    - description: Apache License
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[letter@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[local@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[mono@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[shared@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[spare@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[theta@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
```

### Default CSV and Markdown; prefix variants

These are complete reports for the same `/scan` fixture and record set, **derived from code, not executed**. For default mode omit `--customPath` and supply no programmatic custom format; use `--start /scan --relativeLicensePath --no-color` plus the indicated format flag, with no filters, policies, debug, or copies. Other extracted custom fields and license text are not projected in these layouts. The displayed CSV report has no terminal LF; stdout adds exactly one LF. Markdown's CLI report has one terminal LF after the last line; stdout adds one more. [SA-002] [SA-003]

**Default CSV**, `--csv`, report bytes:

```text
"module name","license","repository"
"alpha@1.0.0","MIT OR ISC","https://code.example/alpha"
"app@1.0.0","MIT",""
"beta@1.0.0","BSD-3-Clause,Public Domain,MIT",""
"deep@1.0.0","BSD-3-Clause",""
"devtool@1.0.0","ISC",""
"gamma@1.0.0","UNLICENSED",""
"kappa@1.0.0","Apache*",""
"letter@1.0.0","Custom: MY-LICENSE.md",""
"local@1.0.0","MIT*",""
"mono@1.0.0","UNKNOWN",""
"shared@1.0.0","ISC",""
"spare@1.0.0","Public Domain",""
"theta@1.0.0","ISC*",""
```

**Default Markdown**, `--markdown`, report bytes:

```text
[alpha@1.0.0](https://code.example/alpha) - MIT OR ISC
[app@1.0.0](undefined) - MIT
[beta@1.0.0](undefined) - BSD-3-Clause,Public Domain,MIT
[deep@1.0.0](undefined) - BSD-3-Clause
[devtool@1.0.0](undefined) - ISC
[gamma@1.0.0](undefined) - UNLICENSED
[kappa@1.0.0](undefined) - Apache*
[letter@1.0.0](undefined) - Custom: MY-LICENSE.md
[local@1.0.0](undefined) - MIT*
[mono@1.0.0](undefined) - UNKNOWN
[shared@1.0.0](undefined) - ISC
[spare@1.0.0](undefined) - Public Domain
[theta@1.0.0](undefined) - ISC*
```

**Default CSV with truthy prefix**, `--csv --csvComponentPrefix local-audit`, report bytes; no terminal LF, stdout adds one LF:

```text
"component","module name","license","repository"
"local-audit","alpha@1.0.0","MIT OR ISC","https://code.example/alpha"
"local-audit","app@1.0.0","MIT",""
"local-audit","beta@1.0.0","BSD-3-Clause,Public Domain,MIT",""
"local-audit","deep@1.0.0","BSD-3-Clause",""
"local-audit","devtool@1.0.0","ISC",""
"local-audit","gamma@1.0.0","UNLICENSED",""
"local-audit","kappa@1.0.0","Apache*",""
"local-audit","letter@1.0.0","Custom: MY-LICENSE.md",""
"local-audit","local@1.0.0","MIT*",""
"local-audit","mono@1.0.0","UNKNOWN",""
"local-audit","shared@1.0.0","ISC",""
"local-audit","spare@1.0.0","Public Domain",""
"local-audit","theta@1.0.0","ISC*",""
```

**Custom CSV with truthy prefix**, retain `/scan/format.json` and invoke `--csv --csvComponentPrefix local-audit --customPath /scan/format.json`; report bytes have no terminal LF and stdout adds one LF:

```text
"component","module name","description","audit","licenseModified","publisher"
"local-audit","alpha@1.0.0","n/a","checked","no","undefined"
"local-audit","app@1.0.0","Root application","unset","no","undefined"
"local-audit","beta@1.0.0","n/a","unset","no","undefined"
"local-audit","deep@1.0.0","n/a","unset","no","undefined"
"local-audit","devtool@1.0.0","n/a","undefined","no","undefined"
"local-audit","gamma@1.0.0","n/a","unset","no","undefined"
"local-audit","kappa@1.0.0","Apache License","unset","no","undefined"
"local-audit","letter@1.0.0","n/a","unset","no","undefined"
"local-audit","local@1.0.0","n/a","unset","no","undefined"
"local-audit","mono@1.0.0","n/a","unset","no","undefined"
"local-audit","shared@1.0.0","n/a","unset","no","undefined"
"local-audit","spare@1.0.0","n/a","unset","no","undefined"
"local-audit","theta@1.0.0","n/a","unset","no","undefined"
```

## Source Test Cases

`ROOT=path.join(__dirname,'../')`; source tests are `tests/test.js` unless noted. TC-002–TC-006 use historical installed root output, not a fully recovered graph. FR-006 covers every row. [SA-004]

| ID | Source test name | Function / exact input | Exact expected assertion |
|---|---|---|---|
| TC-001 | should load print | `typeof checker.print` | `"function"` |
| TC-002 | should parse local with unknown / and convert to CSV | INIT root, no unknown; `asCSV(output)` | first lines `"module name","license","repository"` and `"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"` |
| TC-003 | same / and convert to MarkDown | same INIT, `asMarkDown(output)` | line 0 `[abbrev@1.0.9](https://github.com/isaacs/abbrev-js) - ISC` |
| TC-004 | should parse local with unknown and custom format / and convert to CSV | INIT root, format `{name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}`; `asCSV(output,format)` | line 0 `"module name","name","description","pewpew"`; line 1 `"abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"` |
| TC-005 | same / and convert to CSV with component prefix | same output/format; `asCSV(output,format,'main-module')` | line 0 `"component","module name","name","description","pewpew"`; line 1 `"main-module","abbrev@1.0.9","abbrev","Like ruby's abbrev module, but in js","<<Should Never be set>>"` |
| TC-006 | same / and convert to MarkDown | same output/format; `asMarkDown(output,format)` | line 0 ` - **[abbrev@1.0.9](https://github.com/isaacs/abbrev-js)**` |
| TC-007 | should export / print a tree | `print([{}])` with stubbed console.log | captured data truthy and contains `└─` |
| TC-008 | should export / a tree | `asTree([{}])` | result truthy and contains `└─` |
| TC-009 | should export / as csv | `asCSV({foo:{licenses:'MIT',repository:'/path/to/foo'}})` | result truthy and contains `"foo","MIT","/path/to/foo"` |
| TC-010 | should export / as csv with partial data | `asCSV({foo:{}})` | result truthy and contains `"foo","",""` |
| TC-011 | should export / as markdown | `asMarkDown({foo:{licenses:'MIT',repository:'/path/to/foo'}})` | result truthy and contains `[foo](/path/to/foo) - MIT` |
| TC-012 | should export / as summary | `asSummary({foo:{licenses:'MIT',repository:'/path/to/foo'}})` | result truthy and contains `└─` |
| TC-013 | should restrict the output to the provided packages (`tests/packages-test.js`) | root CLI `--json --packages 'readable-stream@1.1.14;y18n@3.2.1'` | `Object.keys(JSON.parse(stdout))` exactly `['readable-stream@1.1.14','y18n@3.2.1']` |

## Success Criteria

- **SC-001**: All 13 source-test predicates and every Gherkin scenario pass under their stated conditions.
- **SC-002**: All five complete fixture outputs match every displayed byte and stated newline count.
- **SC-003**: Each precedence branch, default/custom branch, truthy/falsy prefix and empty result is independently covered.

## Assumptions

- The fixture and outputs are static CodeGraphContext-backed derivations, not source execution. [SA-002]
- Tests are on a POSIX host with color and debug disabled; file/stdout differences are stated above. F-010 owns enabling ANSI and output destinations. [SA-002]
- Summary tie example assumes stable JS sort as in the analysis, not a claim that the source pins a Node runtime. Special-key examples assume unmodified standard `Object.prototype` and current ECMAScript own-key order; historical dependency graph is not reconstructed. [SA-002] [SA-004] [SA-005]

## Open Questions

No blocking F-009 reconstruction questions remain. Runtime-owned exception wording, stack limits, Date timezone coercion, sort stability on legacy runtimes, and custom prototype/getter behavior are explicitly conditional on the runtime; the contracts and controlled examples above state those boundaries rather than inventing a pinned Node release. [SA-005]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-009 and dependency specs `flag-parsing`, `custom-format`, `record-selection`.
- **SA-002**: `specs/ANALYSIS.md` §§ Input-Field Inventory, Output Field Contract, Realistic fixture, Diagnostics and Exit Codes, Untested behaviour.
- **SA-003**: CodeGraphContext indexed `/workspace/lib/index.js` `asCSV`, `asMarkDown`, `asSummary`; `specs/ANALYSIS.md` § Source-Dependency Contracts, treeify 1.1.0.
- **SA-005**: `specs/ANALYSIS.md` § F-009 mixed flags and § Source-Dependency Contracts, F-009 treeify traversal, summary special keys and renderer-owned failures.
- **SA-004**: `specs/ANALYSIS.md` § Source Test Inventory, `tests/test.js` and `tests/packages-test.js`.
