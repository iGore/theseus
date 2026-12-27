# Feature Specification: Installed npm Dependency Graph

**Created**: 2026-12-26  
**Status**: Draft  
**Input**: F-005 — Installed npm dependency graph.

## Scope

Resolve the installed npm graph at `start`, including normalized manifest data, dependency references, resolver depth, extraneous marking, and the graph passed to record extraction. F-002 owns argument parsing and defaults; F-003 owns custom-format loading; F-006 owns flattening and record construction; F-007 owns post-flatten selection and empty-result errors; F-009/F-010 own report formatting and delivery. The mode-dependent traversal gates in F-006 are stated here to make graph-mode examples independently verifiable. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Discover installed packages (Priority: P1)

A user scans an installed project, including physically installed packages that were not declared.

**Why this priority**: The complete graph is the basis for all later license reports.

**Independent Test**: Resolve the named `/scan` fixture and inspect graph edges and the emitted ID set without relying on a historical npm installation.

**Acceptance Scenarios**:

1. **Given** the exact realistic fixture in `ANALYSIS.md` § Realistic fixture and parsed options `start:"/scan", direct:Infinity`, with production and development absent, **When** resolving and traversing the graph, **Then** the exact sorted IDs are `alpha@1.0.0, app@1.0.0, beta@1.0.0, deep@1.0.0, devtool@1.0.0, gamma@1.0.0, kappa@1.0.0, letter@1.0.0, local@1.0.0, mono@1.0.0, shared@1.0.0, spare@1.0.0, theta@1.0.0`; `spare` appears despite not being declared, `unmet` does not appear and missing optional `ghost` is removed. Derived from code. [SA-002]
2. **Given** that fixture, **When** resolving alpha's `alpha:"*"`, `deep:"1.0.0"` and `shared:"1.0.0"`, **Then** they reference alpha itself, `/scan/node_modules/alpha/node_modules/deep`, and the hoisted `/scan/node_modules/shared` respectively; alpha's cycle and the shared node do not produce duplicate records. Derived from code. [SA-002]
3. **Given** the historical source test environment, **When** executing TC-001 through TC-005, **Then** their exact assertions hold; do not treat their installation-specific counts as universal. [SA-004]
4. **Given** the complete `/graph` fixture in Algorithm Fidelity, **When** resolving it with depth `Infinity` and no mode flags, **Then** the complete `A`, `C`, `W`, `V` graph shown there results, including the root self-reference, the `broken` string, the missing peer, and both invalid nodes. Derived from code. [SA-002]
5. **Given** the `/normal` fixture and README in Algorithm Fidelity, **When** resolving with `dev:true`, **Then** the exact dependency maps, normalized repository, author, description and version in that worked example result; peer requirements overwrite dev requirements in the snapshot. Derived from code. [SA-002]
6. **Given** the complete `/scan` fixture and default scope, **When** the resolver finishes, **Then** its complete graph has the node fields and references in the `/scan` graph contract below, including root `_dependencies.devtool:"1.0.0"` after the dev merge. [SA-002]
7. **Given** the `/normal` fixture with its `repositories` property removed and all other inputs unchanged, **When** normalizing the repository, **Then** `repository` is `{type:"git",url:"https://ignored.example/old.git"}` and no `repositories` property exists; the nonhosted URL supplies neither inferred `bugs` nor `homepage`. Derived from code. [SA-002]
8. **Given** `/bom/package.json` consists of exactly two consecutive UTF-8 BOMs (`EF BB BF EF BB BF`) followed by `{"name":"bom","version":"1.0.0","license":"MIT"}\n`, with `/bom` an existing directory and no other files or installed children, **When** resolving at `/bom`, **Then** both BOMs are removed in separate passes and the callback graph root has `name:"bom"`, `version:"1.0.0"`, `_id:"bom@1.0.0"` and `root:true`. **Given** instead three consecutive BOMs before the same JSON, **When** resolving, **Then** the third BOM remains, JSON parsing fails, and with no embedded fallback the resolver returns a synthetic root with no name or version; downstream records are `{}` and callback error message is `No packages found in this path..`. Derived from code. [SA-002]

### User Story 2 - Limit dependency scope (Priority: P2)

A user restricts scans to production, development, or direct installed packages.

**Why this priority**: Scope changes which packages are audited.

**Independent Test**: Run graph resolution and traversal on the same `/scan` fixture with each mode below.

**Acceptance Scenarios**:

1. **Given** the realistic fixture, **When** `production:true`, **Then** the sorted record IDs are `alpha@1.0.0, app@1.0.0, beta@1.0.0, deep@1.0.0, gamma@1.0.0, kappa@1.0.0, letter@1.0.0, local@1.0.0, mono@1.0.0, shared@1.0.0, theta@1.0.0`. [SA-002]
2. **Given** the same fixture, **When** `development:true`, **Then** the sorted IDs are `app@1.0.0, devtool@1.0.0, spare@1.0.0`; **when** both modes are true, **then** the sole ID is `app@1.0.0`. Derived from code. [SA-002]
3. **Given** the same fixture, **When** direct is numeric `0` and neither mode is enabled, **Then** the IDs are the P1 scenario 1 set except `deep@1.0.0`; physically installed `shared`, `devtool`, and `spare` remain. Derived from code. [SA-002]

### User Story 3 - Handle an absent scan root (Priority: P3)

A user receives the source's empty-scan diagnostic rather than a fabricated package.

**Why this priority**: Missing paths and empty directories must not silently become real packages.

**Independent Test**: Scan a controlled nonexistent path with debug disabled, JSON enabled, and no policy or custom-format options.

**Acceptance Scenarios**:

1. **Given** `/does-not-exist` does not exist, **When** invoking `--start /does-not-exist --json --no-color`, **Then** the resolver returns a root array with `dependencies:{}`, `peerDependencies:{}`, `root:true`, `extraneous:false`; no package record survives, and the downstream callback gets `Error("No packages found in this path..")` and `{}`. Derived from code. [SA-002] [SA-003]
2. **Given** an existing empty directory `/empty` with no manifest, `index.js`, or installed children, **When** scanning it under the same options, **Then** the synthetic root has no package ID, downstream records are `{}`, and the callback error message is `No packages found in this path..`. Derived from code. [SA-002]
3. **Given** programmatic `init({start:42}, callback)` with debug disabled and no custom path, **When** resolving, **Then** a native `TypeError` for a numeric first path segment occurs before callback; stdout is empty, the process exits 1 if uncaught, and neither `Found error` nor the no-packages message is emitted. Derived from code. [SA-002]
4. **Given** the realistic `/scan` fixture is removed entirely before invocation so `/scan` does not exist, cwd is a separate existing directory, and debug, filters, policy and custom format are disabled, **When** invoking `--start /scan --json --no-color`, **Then** stdout is `"{}\n\n"`, stderr after removing runtime-owned stack lines is `"Found error\nError: No packages found in this path..\n"`, and exit is `0`. Derived from code. [SA-002]
5. **Given** the realistic `/scan` fixture with only `/scan/package.json` replaced by the exact UTF-8 bytes `null\n`, debug disabled, and no custom format or exception handler, **When** invoking `--start /scan --json --no-color`, **Then** stdout is `""`, no report or `Found error` is emitted, the process exits `1`, and the semantic stderr line under the modern runtime assumption is `TypeError: Cannot read properties of null (reading 'bundledDependencies')\n`. Derived from code. [SA-002]
6. **Given** the same `/scan` fixture but its root manifest is replaced by the malformed bytes `{\n` and no `/scan/index.js` embedded package exists, **When** resolving, **Then** syntax parsing fails through the reader callback, the root is synthesized with `path:"/scan"` and object sentinel `ANY={}` requirements for installed names; it does not take the uncaught null-property branch. The downstream records include installed children but no root `app@1.0.0` record. Derived from code. [SA-002]

### Edge Cases

- The cutoff is checked inside the installed-child mapper: a package beyond the limit with no installed children does not execute that check. [SA-002]
- Missing optional requirements are deleted; missing required requirements remain strings and do not produce a package record. [SA-002]
- An invalid installed version is marked, not removed merely for mismatch; a cached realpath preserves shared object identity. [SA-002]
- A bad or absent root manifest can synthesize a root; a missing root directory instead yields the mutated empty array. [SA-002]

## Requirements

### Functional Requirements

- **FR-001**: Receive F-002 options and call the resolver with `folder=options.start`, `log=debugLog`, `depth=options.direct`, and `dev=true` unless either `production` or `development` is truthy, in which case `dev=false`. Programmatic `init` receives values as supplied, not a second application of parser defaults. [SA-003]
- **FR-002**: Match indexed `read-installed` 4.0.3, `read-package-json` and `normalize-package-data` graph and normalized manifest behavior described in the algorithm below and `ANALYSIS.md` § Source-Dependency Contracts, Resolution and manifest producers. This includes realpath identity, cycles, hoisted dependencies, constraints, peers, missing entries, scoped directory enumeration and failures. [SA-002]
- **FR-003**: Feed the resolved root and its object references, not a directory-only listing, into F-006. For relative paths, the base is `json.path` when `relativeLicensePath` is truthy, otherwise `null`. Preserve the exact traversal gates and duplicate handling shown below. [SA-002] [SA-003]
- **FR-004**: Preserve the empty-root and no-packages behavior in story 3, including the downstream error's exact message; do not replace the error with a successful empty scan. F-007 and F-010 own final callback and CLI presentation. [SA-002] [SA-003]
- **FR-005**: Preserve all source test assertions TC-001–TC-005 and the derived fixture examples, without assuming the historical installed graph exists in every environment. [SA-004]
- **FR-006**: Use the scan debug namespace and resolver log callback: with `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=0`, `start:"/scan"` produces exactly `license-checker:log scanning /scan\n` on stdout; with debug disabled it produces no scan log. Version mismatch logging uses the exact text below. [SA-002] [SA-003]
- **FR-007**: Match every ordered read, extra, fixer, dependency merge and hosted URL rule in the complete manifest normalization decision order below, including errors, fallback and collisions. Preserve arbitrary unaffected manifest fields and the derived `/normal` result. [SA-002]
- **FR-008**: Preserve the `/graph` and `/linkscan` graph results and completion-order behavior below; `slide` consumes empty child arrays without creating an `undefined` dependency. [SA-002]
- **FR-009**: For invalid programmatic path type, preserve the native TypeError boundary and diagnostic semantics in story 3 scenario 3; do not turn it into a callback error. [SA-002]
- **FR-010**: Preserve all `/scan` graph node values and reference identity in the complete fixture contract, including the dev-augmented `_dependencies` snapshot and asynchronous completion-order qualification. [SA-002]
- **FR-011**: Preserve the `/normal` absent-legacy-repository counterpart and the controlled missing-`/scan` mutation in the acceptance scenarios. [SA-002]
- **FR-012**: Strip at most one leading BOM in `read-package-json` and then at most one further leading BOM in `safeJSON`, in that order. Preserve the two- versus three-BOM results in story 1 scenario 8. [SA-002]
- **FR-013**: Preserve the distinction between syntactically valid `null` manifest, whose first extra throws before resolver callback, and malformed JSON, whose reader callback error permits root synthesis. Preserve story 3 scenarios 5–6 and their stream and exit behavior. [SA-002]

### Output Contract

The graph is an in-memory object graph, not JSON and not an independently emitted report. References, cycles, `undefined` values and parent links are significant; do not serialize it as a tree. Installed-name collection is lexical after scope expansion, but asynchronous child results are appended in callback completion order; new keys and colliding assignments may depend on that order. Normalized manifest property enumeration precedes resolver assignments, and overwriting a property preserves its position. Output report record IDs are sorted by F-007, not by graph discovery order. No field separator, indentation, or trailing newline applies to the graph itself. [SA-002]

Resolver fields, in assignment order after normalized manifest fields: conditional `invalid:true`, `realName`, `dependencies`, `_dependencies`, conditional `invalid:true` again, `extraneous:true`, `path`, `realPath`, `link` (own undefined when not a symlink), conditional `parent`, `depth`; public wrapper then supplies `root:true`, peer processing, and required closure changes `extraneous` to `false`. Existing fields retain their original property positions. `dependencies` values are graph references or unmet range strings, not necessarily raw manifest values. [SA-002]

Controlled nonexistent-root CLI example, debug disabled, `--start /does-not-exist --json --no-color`, no custom format or filters: stdout exactly `"{}\n\n"`; stderr exactly `"Found error\nError: No packages found in this path..\n"` after removing runtime-owned stack lines; exit `0`. Runtime-added stack lines are excluded by workspace rule, not application-authored text. The empty existing `/empty` fixture produces the same output. Its complete graph root is `{dependencies:{},path:"/empty",realName:undefined,_dependencies:{},extraneous:false,realPath:"/empty",link:undefined,depth:0,peerDependencies:{},root:true}`; the absent root is an array of length zero with own keys `dependencies:{},peerDependencies:{},root:true,extraneous:false` in that order and no `path`. [SA-002]

Controlled invalid API input `start:42`, no callback handler and debug disabled: stdout `""`; exit `1`; stderr has a native TypeError identifying the first path segment, expected string and received number 42. Under a modern Node runtime assumption, the representative semantic diagnostic line is exactly `TypeError [ERR_INVALID_ARG_TYPE]: The "paths[0]" argument must be of type string. Received type number (42)\n` after removing runtime-owned stack/excerpts; this spelling is not universal or application-authored. [SA-002]

Numeric `start:42` is **API-only**: F-002's CLI `--start` is a string option, so `--start 42` supplies `"42"` and is not this TypeError example. The controlled `/scan` missing-root mutation has the same exact graph shape, output, and exit as the nonexistent-root example above, with `/scan` as the missing folder. [SA-001] [SA-002]

For the `/scan/package.json` `null\n` mutation in story 3 scenario 5, stdout is exactly `""`, no report is generated, and uncaught exit status is `1`. The semantic stderr line on a modern Node runtime is exactly `TypeError: Cannot read properties of null (reading 'bundledDependencies')\n` after removing runtime-owned stack lines and excerpts. This is native runtime wording, not an application-authored message; other Node versions may phrase the same TypeError differently. The `bundledDependencies` access and null receiver are invariant. Neither `Found error` nor `No packages found in this path..` is written. In contrast, the syntax-error variant reaches the resolver's synthetic-root fallback rather than this uncaught exception. [SA-002]

The scan log is an independent optional output: the exact enabled fixture log is `license-checker:log scanning /scan\n` on stdout before any F-009/F-010 report; no scan log when disabled. Mismatch log call arguments are `"unmet dependency"` and `"<obj.path> requires <dep>@'<range>' but will load\n<found.path>,\nwhich is version <found.version>"`; debug formatting depends on debug settings. [SA-002]

### Algorithm Fidelity

Ordered resolver contract, derived from the indexed dependencies and `ANALYSIS.md` § Resolution and manifest producers: [SA-002]

1. Coerce `dev` to Boolean; nonnumeric depth becomes `Infinity`, otherwise use `Math.max(0,depth)` (`NaN` remains `NaN`); nonfunction log becomes noop. Set per-read realpath cache and unmet tracking.
2. Read installed names, manifest and lstat/realpath. Treat every `@`-leading entry as a scope without a file-type gate, remove the scope entry, append each inner name except `.`, `..`, or empty as `scope/name`, concatenate non-scoped names, sort; skip final strings beginning `.` (not inner `@scope/.hidden`). A directory-list read error gives an empty list; a scope listing error empties the combined list. Root manifest failure creates `{dependencies:{},path:folder}` with the internal object sentinel `ANY={}` for each installed name, not `"*"`; for `reqver === ANY` use the child's actual version. Its copied snapshot contains ordinary empty objects. Root lstat failure and nonroot stat/read failure return `[]`; `slide` consumes the nonroot empty array as no entries.
3. Load normalized manifest including its extras; copy normalized keys recursively (arrays via map), then assign resolver fields in Output Contract order. Name/version absent become `""`; invalid name or version causes manifest read failure. A truthy manifest `path` overrides the scanned folder. Cache by realpath before recursion; reuse cached object for the same realpath; concurrently reached uncached aliases can race.
4. Preserve `_dependencies` as the recursively copied logical requirements snapshot. Optional requirements override required entries, missing optional strings are deleted, bundled array entries may seed `*`, and installed packages overwrite by `realName`. Sorted enumeration launches reads, but `slide` appends results in callback completion order; a later assignment to the same key wins. Remaining unmet requirements stay strings. Physical reading passes `obj.dependencies[pkg]`, not the computed dev fallback, so an otherwise dev-only range is not physically validated there.
5. Test `depth > opts.depth` inside each installed-child mapping, after reading the current package and listing folders; when true clear dependencies and return the current object in place of each such child. No installed children means no mapper check. `direct:0` thus is not equivalent to traversing only declared direct dependencies.
6. `resolveInheritance` calls `findUnmet` for every dependency value, recurses object values or debug-logs remaining ranges, then calls `findUnmet` on the node itself. Resolve strings using object dependencies first and same `realName` second at each node, searching parent chain up to the last reached link. Each value is visited once per read. On an incompatible valid semver constraint, retain the found object, set `invalid:true`, and invoke log with the exact two arguments in Output Contract only when found in `findUnmet`; the initial physical mismatch only marks. A nonrange such as `latest` skips this invalid flag.
7. `findUnmet` sets `peerDependencies = peerDependencies || {}`. For a root-like node (no parent, including links), check its own dependencies; otherwise search parent dependencies outward through the last reached link. Missing/falsy peer appends its range to local dependencies, overwriting an unresolved local range; found mismatched peer sets `peerInvalid:true` without a validRange guard, though assignment to a string does not persist. Do not add a local edge solely for an ancestor-resolved peer. Set root flag, then unmark extraneous using `_dependencies`, root/link dev requirements only if `opts.dev`, and finally peer requirements (last writer). Mutate `_dependencies` with these additions; recurse only into objects found by `findDep` while still extraneous.
8. F-006 computes `name + '@' + version`; an already-present ID prunes its entire subtree. It also prunes without recursion when `(production && extraneous) || (development && !extraneous && !root)`; otherwise it inserts before traversing children and finally deletes a record whose name or version is falsy. Both gates apply together when both flags are true.

Normalization additionally preserves the reader's BOM stripping, `index.js` embedded package fallback, README-derived first nonheading paragraph for missing descriptions, first legacy repository, hosted URL and person normalization. An absent README becomes `ERROR: No README data found!`; e.g. fixture kappa has `readmeFilename:"README.md"` and description `"Apache License"`, whereas alpha's author becomes `{name:"A. Dev",email:"a@example.org",url:"https://author.example"}`. [SA-002]

Mode collision example: `production:true,development:true` on the realistic fixture sets `dev:false`; the two traversal gates jointly retain root `app@1.0.0` and exclude both required alpha and extraneous spare. Neither mode alone has that result. [SA-002]

#### Complete canonical `/scan` graph

For the complete fixture in `ANALYSIS.md` § Realistic fixture, resolve `start:"/scan"` with `dev:true`, depth `Infinity`, and no production or development flags. This is derived from code, not executed. The tables specify **all own string-keyed fields and values**, not an emission order: asynchronous extras and child completions can alter insertion order. Every `@name` is an object reference, not a string or copy; `R` is the exact string `"ERROR: No README data found!"`. `undefined` means an existing own property. No other node properties exist. Paths are absolute strings. Root `dependencies` has exactly the mappings shown, but its three physically discovered undeclared keys `devtool`, `shared`, `spare` can appear in any callback completion order; declared keys keep their existing slots. [SA-002]

```text
@app = {
 name:"app",version:"1.0.0",description:"Root application",license:"MIT",
 dependencies:{alpha:@alpha,beta:@beta,gamma:@gamma,kappa:@kappa,letter:@letter,local:@local,mono:@mono,theta:@theta,unmet:"1.0.0",devtool:@devtool,shared:@shared,spare:@spare},
 devDependencies:{devtool:"1.0.0"},optionalDependencies:{ghost:"1.0.0"},
 readme:R,_id:"app@1.0.0",realName:"app",
 _dependencies:{alpha:"1.0.0",beta:"1.0.0",gamma:"1.0.0",kappa:"1.0.0",letter:"1.0.0",local:"1.0.0",mono:"1.0.0",theta:"1.0.0",unmet:"1.0.0",ghost:"1.0.0",devtool:"1.0.0"},
 extraneous:false,path:"/scan",realPath:"/scan",link:undefined,depth:0,
 peerDependencies:{},root:true
}
@alpha = {
 name:"alpha",version:"1.0.0",repository:{type:"git",url:"https://code.example/alpha.git"},
 url:{web:"https://web.example/alpha"},author:{name:"A. Dev",email:"a@example.org",url:"https://author.example"},
 license:"MIT OR ISC",licenses:["BSD-3-Clause"],audit:"checked",
 dependencies:{alpha:@alpha,deep:@deep,shared:@shared},
 readme:R,_id:"alpha@1.0.0",realName:"alpha",
 _dependencies:{alpha:"*",deep:"1.0.0",shared:"1.0.0"},
 extraneous:false,path:"/scan/node_modules/alpha",realPath:"/scan/node_modules/alpha",
 link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@beta = {
 name:"beta",version:"1.0.0",url:{web:"https://beta.example"},
 licenses:[{type:"BSD-3-Clause",url:"https://ignored.example"},{name:"Public Domain"},"MIT"],
 readme:R,_id:"beta@1.0.0",realName:"beta",dependencies:{},_dependencies:{},
 extraneous:false,path:"/scan/node_modules/beta",realPath:"/scan/node_modules/beta",
 link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@deep = {
 name:"deep",version:"1.0.0",license:{name:"BSD-3-Clause"},readme:R,_id:"deep@1.0.0",
 realName:"deep",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/alpha/node_modules/deep",realPath:"/scan/node_modules/alpha/node_modules/deep",
 link:undefined,parent:@alpha,depth:2,peerDependencies:{}
}
@devtool = {
 name:"devtool",version:"1.0.0",licenses:[{type:"ISC"}],audit:9,readme:R,_id:"devtool@1.0.0",
 realName:"devtool",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/devtool",realPath:"/scan/node_modules/devtool",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@gamma = {
 name:"gamma",version:"1.0.0",private:true,license:"Apache-2.0",readme:R,_id:"gamma@1.0.0",
 realName:"gamma",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/gamma",realPath:"/scan/node_modules/gamma",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@kappa = {
 name:"kappa",version:"1.0.0",readme:"Apache License\n\nAutomatic detection.\n",
 readmeFilename:"README.md",description:"Apache License",_id:"kappa@1.0.0",
 realName:"kappa",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/kappa",realPath:"/scan/node_modules/kappa",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@letter = {
 name:"letter",version:"1.0.0",license:"See license in MY-LICENSE.md",readme:R,_id:"letter@1.0.0",
 realName:"letter",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/letter",realPath:"/scan/node_modules/letter",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@local = {
 name:"local",version:"1.0.0",license:"https://license.example/terms",readme:R,_id:"local@1.0.0",
 realName:"local",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/local",realPath:"/scan/node_modules/local",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@mono = {
 name:"mono",version:"1.0.0",license:"unrecognized terms",readme:R,_id:"mono@1.0.0",
 realName:"mono",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/mono",realPath:"/scan/node_modules/mono",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@shared = {
 name:"shared",version:"1.0.0",license:{type:"ISC"},readme:R,_id:"shared@1.0.0",
 realName:"shared",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/shared",realPath:"/scan/node_modules/shared",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@spare = {
 name:"spare",version:"1.0.0",license:"Public Domain",readme:R,_id:"spare@1.0.0",
 realName:"spare",dependencies:{},_dependencies:{},extraneous:true,
 path:"/scan/node_modules/spare",realPath:"/scan/node_modules/spare",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
@theta = {
 name:"theta",version:"1.0.0",license:"unknown declaration",readme:R,_id:"theta@1.0.0",
 realName:"theta",dependencies:{},_dependencies:{},extraneous:false,
 path:"/scan/node_modules/theta",realPath:"/scan/node_modules/theta",link:undefined,parent:@app,depth:1,peerDependencies:{}
}
```

The root's mutable dependencies delete missing optional `ghost`; its snapshot retains `ghost` and, after root dev closure is merged, adds `devtool`. The `unmet` string remains, alpha's self-cycle points to the same `@alpha`, and alpha's hoisted `shared` points to the same `@shared` held by the root. The physical `spare` node is included despite being undeclared and remains extraneous. [SA-002]

#### Exact edge-case graph fixture

The following is derived from code, not executed. `/graph` is its own realpath; no files other than those below exist, `broken` has no `index.js` fallback, all JSON files end in LF, and `/graph/node_modules/alias` is a directory symlink to `/graph`. The root is cached before child reads. Resolve with `start:"/graph"`, no production/development, depth `Infinity`. [SA-002]

```text
/graph/package.json
{"name":"app","version":"1.0.0","license":"MIT","dependencies":{"alias":"1.0.0","broken":"1.0.0","client":"1.0.0","wire":"1.0.0","wrong":"^1.0.0"}}
/graph/node_modules/broken/package.json
{
/graph/node_modules/client/package.json
{"name":"client","version":"1.0.0","license":"ISC","dependencies":{"wrong":"^3.0.0"},"peerDependencies":{"absent":"^1.0.0"}}
/graph/node_modules/wire/package.json
{"name":"renamed","version":"1.0.0","license":"MIT"}
/graph/node_modules/wrong/package.json
{"name":"wrong","version":"2.0.0","license":"MIT"}
```

Resolver callback is `(null,@A)`. `@A`, `@C`, `@W`, `@V` are references, not strings; `README` means the exact string `"ERROR: No README data found!"`, and `undefined` is an own key. Keys not displayed are absent; order is significant. [SA-002]

```text
A = {
  name:"app", version:"1.0.0", license:"MIT",
  dependencies:{alias:"1.0.0",broken:"1.0.0",client:@C,wire:@W,wrong:@V,app:@A},
  readme:README, _id:"app@1.0.0", realName:"app",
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

Alias cache reuse writes key `app` rather than `alias`; the alias range remains. The broken child is consumed as an empty result, so the declared `broken` range remains, no `undefined` key appears and no resolver error is returned; an undeclared broken child adds no edge. `wire` has a name mismatch, while `wrong` has an incompatible physical version and a second incompatible inherited requirement from `client`. The missing peer stays a range. Expected sorted IDs are `["app@1.0.0","client@1.0.0","renamed@1.0.0","wrong@2.0.0"]`. With `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=0` and no other debug namespace, pre-report stdout has exactly these four lines, each terminated by LF: [SA-002]

```text
license-checker:log scanning /graph
license-checker:log unmet dependency /graph/node_modules/client requires wrong@'^3.0.0' but will load
/graph/node_modules/wrong,
which is version 2.0.0
```

Without debug no scan or mismatch log is emitted. Physical validation, the name mismatch, missing peer, alias reuse and broken manifest do not independently log a mismatch. [SA-002]

Uncached link example: `/linkscan/package.json` is `{"name":"linkscan","version":"1.0.0","license":"MIT","dependencies":{"linked":"1.0.0"}}`; `/linkscan/node_modules/linked -> /external/linked`; `/external/linked/package.json` is `{"name":"linked","version":"1.0.0","license":"ISC"}`, with no other files or directories. Root `dependencies:{linked:@L}`, `_dependencies:{linked:"1.0.0"}`; node `L` in order is `{name:"linked",version:"1.0.0",license:"ISC",readme:README,_id:"linked@1.0.0",realName:"linked",dependencies:{},_dependencies:{},extraneous:false,path:"/linkscan/node_modules/linked",realPath:"/external/linked",link:"/external/linked",depth:1,peerDependencies:{}}`; no `parent`. Concurrent independent aliases can race, and the first usable read wins representation. Derived from code. [SA-002]

#### Complete manifest normalization decision order

The complete ordered read, extras, final fixer, dependency merge and hosted URL producer contract is incorporated **normatively and in full** from `specs/ANALYSIS.md` § F-005 complete manifest normalization decision order, including its tables and data sources; FR-007 requires every row and fallback, not merely the examples below. In particular, extras run `bundleDependencies`, `gypfile`, `serverjs`, `scriptpath`, `authors`, `readme`, `mans`, `bins`, `githead`; final fixers run name, version, description, repository, modules, scripts, files, bin, man, bugs, keywords, readme, homepage, license, dependencies, people, typos and `_id`. Async extras have no guaranteed relative write order. The exact bundled/optional/required/dev/peer ordering is illustrated below. [SA-002]

Reader uses UTF-8; first `read-package-json` removes **one** initial U+FEFF if present, then `safeJSON` removes **one more** initial U+FEFF if present. Neither pass removes an arbitrary run: two consecutive UTF-8 BOMs followed by valid JSON succeed; three leave one U+FEFF and fail JSON parsing. On missing manifest attempt sibling `index.js` embedded package; if the directory itself is not a directory report `ENOTDIR`, otherwise failed fallback returns the original read error. Parse failure attempts the embedded `/**package ... **/` block before returning `Error('Failed to parse json\n' + ex.message)` with `code:'EJSONPARSE'` and `file`; resolver handles that error. Successful `null` is not object-guarded and throws in the first extra. The normal-object raw-text cache is effectively inert because its clone branches do not return their created values; JSON newline/indent symbols do not survive resolver copying. [SA-002]

| Ordered extra | Decision and exact mutation |
|---|---|
| bundleDependencies | If legacy `bundledDependencies !== undefined`, fill canonical only if canonical is undefined, then delete legacy. Canonical false deletes; true becomes `Object.keys(data.dependencies || {})` before objectification; defined nonarray deletes; array remains. |
| gypfile | Existing truthy install/preinstall bypasses; otherwise glob `*.gyp`, propagate glob error, bypass if `gypfile === false`; any match sets `scripts.install:'node-gyp rebuild'` and `gypfile:true`. |
| serverjs | Truthy `scripts.start` bypasses; otherwise glob `server.js`; match sets `scripts.start:'node server.js'`; errors propagate. |
| scriptpath | For truthy scripts delete nonstring values and strip one `/^(\.[/\\])?node_modules[/\\].bin[\\/]/` prefix from string values. |
| authors | Truthy contributors bypasses; otherwise read `AUTHORS`, ignore read errors, split `/\r?\n/g`, replace `/^\s*#.*$/` with empty string, trim and remove empties. |
| readme | Truthy readme bypasses; glob `'{README,README.*}'` with `nocase:true,mark:true`; propagate glob error, discard directory names ending `/`; first `/\.m?a?r?k?d?o?w?n?$/i` match wins, else last case-sensitive `/README$/` candidate, else candidate 0. Read UTF-8, ignore read error; on success assign contents and basename `readmeFilename`. |
| mans | Truthy `man` or absent/falsy `directories.man` bypasses; otherwise glob `**/*.[0-9]` under that directory, map to absolute resolved paths; errors propagate. |
| bins | Normalize bin: delete falsy or unsupported value; string requires truthy name and becomes `{[name]:value}`; array reduces by basename, last duplicate wins; object passes to sanitizer. Sanitizer converts `\` and `:` in keys to `/`, basename then `join('/',base).substr(1)`; skip empty keys or nonstring destinations. Destination is `join('/',value).replace(/\\/g,'/').substr(1)`; skip empty, last sanitized key wins; delete bin if none. If absent and `directories.bin` truthy, glob `**`, keep truthy non-dot-leading match, key basename, target `path.join(directories.bin || '.', match)`, normalize again. Nonstring array entries can throw `basename` TypeError; later reference stat checks only warn. |
| githead | Truthy `gitHead` bypasses; otherwise read `.git/HEAD`, ignoring errors. Trim detached value, or for `ref: ` read `.git/<ref>` and strip/trim the same prefix; missing/empty ref file tries `.git/packed-refs`, matching first `/^([0-9a-f]{40}) (.+)$/` with exact trimmed ref. No match leaves absent. |

Final fixers run with `strict=false`; truthy `scripts.install === 'node-gyp rebuild'` without truthy preinstall sets `gypfile:true` first. Normalization errors return to resolver; synchronous extra throws are outside `final`'s catch. [SA-002]

| Order | Fixer: full decision |
|---|---|
| 1 | Name: falsy → `""`; truthy nonstring → `Error("name field must be a string.")`; otherwise trim. Reject leading `.`, invalid encoding, or case-insensitive `node_modules`/`favicon.ico` with `Error("Invalid name: " + JSON.stringify(name))`. Scoped names have exactly two nonempty slash-separated components, both already `encodeURIComponent`-identical; unscoped names forbid `/ @ whitespace + % :` and must be encoding-identical. Builtin names only warn. |
| 2 | Version: falsy → `""`; if `semver.valid(version,true)` is false return `Error('Invalid version: "' + data.version + '"')`; otherwise `semver.clean(version,true)` removes leading `=`, `v`, whitespace and build metadata. Loose semver 5.7.3 ranges use `validRange` and `satisfies`, not string equality. |
| 3 | Description: delete truthy nonstring. If readme truthy and description falsy, extract first nonheading paragraph: trim/split LF, skip initial truthy lines matching `/^(#|$)/` after trim, extend until blank subsequent line, join with spaces and trim. No data or exact `ERROR: No README data found!` produces undefined; delete undefined. |
| 4 | Repository: truthy `repositories` unconditionally sets `repository=repositories[0]`; preserve legacy field. Falsy repository warns; string wraps as `{type:"git",url:<string>}`. Truthy URL through hosted parser: shortcut → `.https()`, recognized nonshortcut → `.toString()`, unknown unchanged. Duplicate `.git.git` warning only. |
| 5 | Modules: truthy → delete. |
| 6 | Scripts: falsy unchanged; truthy nonobject deletes; object deletes nonstring values. Missing start/test only warns, no renaming. |
| 7 | Files: truthy nonarray deletes; truthy array retains only truthy strings in order. |
| 8 | Bin: falsy unchanged; surviving string wraps under unscoped package basename or full name, though extra normally already handled it. |
| 9 | Man: truthy string → singleton array; other types unchanged. |
| 10 | Bugs: if falsy and repository URL is recognized hosted, infer `{url:hosted.bugs()}` when truthy. Truthy string matching `/^.+@.*\..+$/` → `{email:old}`; otherwise a string with parsed URL protocol → `{url:old}`, else warn. For truthy nonstring, legacy `web`/`name` fill missing canonical `url`; build a new object with only a string protocol URL and/or regex-valid string email; delete bugs if neither. |
| 11 | Keywords: string splits on `/,\s+/` (not bare comma); truthy nonarray deletes; array keeps truthy strings. |
| 12 | Readme: falsy → `"ERROR: No README data found!"`; otherwise retain. |
| 13 | Homepage: when falsy and repository URL is hosted, assign truthy `.docs()`; if still falsy return; truthy nonstring deletes; string lacking parsed protocol gets `"http://"` prefix. |
| 14 | License: warnings only for missing, nonstring, empty or invalid; never replace/delete; do not rewrite `licenses`. |
| 15 | Dependencies: run the four ordered merging rules below. |
| 16 | People: for truthy author and array maintainers/contributors, unparse string unchanged or concatenate `(name || "")`, optional `email || mail` in ` <...>`, optional `url || web` in ` (...)`; parse `/^([^\(<]+)/`, `/<([^>]+)>/`, `/\(([^\)]+)\)/`, emitting nonempty trimmed name then email then URL. Array elements have no per-element truthiness gate; null can throw. |
| 17 | Own top-level typo keys warn only, never translate; assign `_id = name + "@" + version` preserving any existing key position. |

Dependency merging in order: (1) objectify truthy `dependencies`, `devDependencies`, `optionalDependencies`: strings trim and split `/[\n\r\s\t ,]+/`; arrays keep string items, split each trimmed string on `/(:?[@\s><=])/`, shift name, rejoin and trim rest, remove only leading `@` from value, assign last value per name; nonarrays otherwise stay unchanged. Thus `"@scope/name@1"` becomes `{"":"scope/name@1"}`. (2) Assign each optional own key into `dependencies || {}`, optional wins even if invalid. (3) Copy truthy legacy bundled map only if no truthy canonical, then delete legacy; delete truthy canonical nonarray; filter array to nonempty strings, keep duplicates, seed `"*"` only for names not already own keys. (4) In `dependencies`, then `devDependencies` if present, delete falsy/nonobject whole values and nonstring entries, otherwise normalize recognized hosted ranges via `.toString()`. Optional/peer maps are not directly sanitized. [SA-002]

Hosted URL behavior, full contract: `hosted-git-info` 2.8.9 accepts string only, caches by input plus JSON options, accepts unqualified owner/repo matching `/^[^:@%/\s.-][^:@%/\s]*[/][^:@\s/%]+(?:#.*)?$/` as GitHub, and corrects legacy gist no-path form. Parse scp-like `/^([^@]+)@([^:/]+):[/]?((?:[^/]+[/])?[^/]+?)(?:[.]git)?(#.*)?$/` as git+ssh, otherwise legacy URL parsing with WHATWG auth re-encoding where available. Require exactly one match among GitHub, Bitbucket, GitLab, Gist; shortcuts extract host/owner/project and strip final `.git`; other forms use protocol/domain or `www.` alias and the indexed host-specific path regexes, decoding owner/project/fragment with URIError ignored. Preserve auth only for git/https/git+https/http/git+http; protocol mapping `git+ssh:/ssh:→sshurl`, `git+https:→https`, `git:→git`, otherwise protocol sans colon, unsupported → sshurl. Default host path accepts `/user/project` with optional `.git` or `/`; GitLab allows nested project path excluding archive and `/-/`; Gist requires lowercase alphanumeric ID length at least 32. Templates encode path/project componentwise, leave auth and fragment raw, default required committish to `"master"` and omit absent optional fragments. For `github:team/tool`, `.https()` gives `git+https://github.com/team/tool.git`, `.bugs()` `https://github.com/team/tool/issues`, `.docs()` `https://github.com/team/tool#readme`, and dependency `.toString()` gives `github:team/tool`. Indexed `git-host-info.js` is the authoritative host-specific template data. [SA-002]

**Worked normalization collision, derived from code.** `/normal/package.json` is the following object with a terminal LF; `/normal/README.md` is `"# Title\n\nFirst line.\nSecond line.\n\nOther paragraph.\n"` (actual LFs). No other files or installed modules; resolve with `dev:true`, default depth. [SA-002]

```json
{"name":"tool","version":"v1.2.3+pkg","license":{"type":"MIT"},"repository":"https://ignored.example/old.git","repositories":["github:team/tool"],"author":{"name":" Dev ","mail":"dev@example.test","web":"https://author.example"},"dependencies":["combo@^1.0.0","carry@~1.0.0","drop@latest"],"devDependencies":"combo@^4.0.0 other@2.0.0","optionalDependencies":{"combo":"^2.0.0","opt":"1.0.0","drop":9},"bundleDependencies":["combo","bundle","drop",3,""],"bundledDependencies":["legacy"],"peerDependencies":{"combo":"^3.0.0","missing":"*"}}
```

Canonical bundle wins over legacy; optional overwrites required, including invalid `drop:9`; the bundle array becomes `["combo","bundle","drop"]`, but invalid own `drop` prevents a `*` seed before it is deleted. Normalized required dependencies are `{combo:"^2.0.0",carry:"~1.0.0",opt:"1.0.0",bundle:"*"}` and dev dependencies are `{combo:"^4.0.0",other:"2.0.0"}`. After missing-optional cleanup and peer processing mutable dependencies are `{carry:"~1.0.0",bundle:"*",combo:"^3.0.0",missing:"*"}`; the final snapshot is `{combo:"^3.0.0",carry:"~1.0.0",opt:"1.0.0",bundle:"*",other:"2.0.0",missing:"*"}`. Dev writes `combo:"^4.0.0"` and peer overwrites it with `"^3.0.0"` without moving its key. Root is `extraneous:false`, with no invalid or peerInvalid flags. [SA-002]

Other exact results: `version:"1.2.3"`, `_id:"tool@1.2.3"`, `license:{type:"MIT"}`, `readmeFilename:"README.md"`, `description:"First line. Second line."`, `repositories:["github:team/tool"]`, `repository:{type:"git",url:"git+https://github.com/team/tool.git"}`, `bugs:{url:"https://github.com/team/tool/issues"}`, `homepage:"https://github.com/team/tool#readme"`, `author:{name:"Dev",email:"dev@example.test",url:"https://author.example"}`. As contrasting bundle inputs, `bundleDependencies:true` with object dependencies `{"a":"1","b":"2"}` becomes `["a","b"]`; with array `["a@1","b@2"]` it becomes `["0","1"]`, later seeding `"0":"*","1":"*"` before `a,b` in integer-key enumeration. [SA-002]

**No-legacy-repository counterpart:** use precisely the same `/normal` input and files, except remove the entire `"repositories":["github:team/tool"]` property from the manifest. With no legacy array to override it, normalized `repository` is exactly `{type:"git",url:"https://ignored.example/old.git"}`; `repositories`, inferred `bugs`, and inferred `homepage` are absent. The nonhosted URL remains unchanged. The dependency maps, version, README-derived description and author results above are unchanged. This contrasts with the collision in which the legacy first entry wins. Derived from code. [SA-002]

### Key Entities

- **Resolver node**: normalized package fields plus location, reference edges, requirement snapshot, identity, validity, depth and extraneous state.
- **Requirement**: declared package name and range, later a matching node reference or unresolved string.
- **Physical installation**: folder entry and realpath, which can be shared through symlinks.

## Source Test Cases

`ROOT = path.join(__dirname,'../')`. All rows are from `tests/test.js`; these are source assertions, not claims about a reconstructed historical fixture. Covered by FR-005 and story 1 scenario 3. [SA-004]

| ID | Source test name | Function | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should load init | `checker.init` | `typeof checker.init` | `'function'` |
| TC-002 | should parse local with unknown / and give us results | `init` | `{start:ROOT}`, no `unknown` | `Object.keys(output).length > 70 === true`; `output['abbrev@1.0.9'].licenses === 'ISC'` under the source assertions' `assert.equal` semantics |
| TC-003 | error handler / should init without errors | `init` | `{start:ROOT,development:true}` | `err == null` |
| TC-004 | error handler / should init with errors (npm packages not found) | `init` | `{start:'C:\\'}` | `util.isError(err)` is truthy; on the source's POSIX context this is a path string, not a Windows-platform requirement |
| TC-005 | should only list UNKNOWN or guessed licenses with errors (argument missing) / so we check if there is no license with a star or UNKNOWN found | `init` | `{start:ROOT,production:true}`, without `onlyunknown` | `onlyStarsFound == false` using the test's predicate |

## Success Criteria

- **SC-001**: All five source assertions and all controlled acceptance scenarios pass under their stated fixture conditions.
- **SC-002**: Each of the four scope combinations and the direct cutoff returns the exact fixture ID set specified above.
- **SC-003**: Resolver graph references retain self-cycle and hoisted-node identity; missing optional and required entries follow the stated distinct branches.

## Assumptions

- `/scan` fixture files, directory types and exact bytes are those in `ANALYSIS.md` § Realistic fixture; the fixture is static and was not executed. [SA-002]
- Indexed `read-installed` 4.0.3 describes the available indexed dependency, not a historically locked dependency set. [SA-002]
- TC-002–TC-005 depend on the source's historical installed graph and environment; the counts are not universal properties of the project. [SA-004]
- Debug is disabled in controlled examples except where explicitly enabled. [SA-002]

## Open Questions

No unresolved Analyzer blockers. Exact native TypeError wording depends on the unpinned Node runtime; the controlled modern-runtime example is explicitly conditional, while the error kind, argument semantics, stream and status are requirements. Runtime stack lines and source excerpts are excluded by workspace rule. [SA-002]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-005 and `specs/flag-parsing/SPEC.md`.
- **SA-002**: `specs/ANALYSIS.md` §§ Input-Field Inventory, Record construction, Diagnostics, Realistic fixture, Source-Dependency Contracts: Resolution and manifest producers, debug, and Untested behaviour.
- **SA-003**: CodeGraphContext indexed `lib/index.js:init` and `node_modules/read-installed/read-installed.js:readInstalled`.
- **SA-004**: `specs/ANALYSIS.md` § Source Test Inventory, Main integration and helper tests.
