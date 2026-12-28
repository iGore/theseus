# Feature Specification: Resolve installed packages and assemble records

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-004 — Resolve installed packages and assemble records

## Scope

Resolve the local installed npm graph, normalize manifests and flatten accepted nodes into an unsorted package-keyed record map. F-001 supplies options, F-002 supplies the custom value, and F-003 supplies license and file evidence. F-005 owns sorting, final private/unknown sentinel overrides, restrictions and callback error selection; F-006 owns policy; F-007 owns complete serialized reports and sinks. This slice does not run npm, contact a registry, or render reports. [SA-01] [SA-02]

Evidence: [SA-01] `specs/ANALYSIS.md` Input-Field Inventory and F-003/F-004 Value-Transformation Tables; [SA-02] Feature Slices and Output Field Contract; [SA-03] Source-Dependency Contracts, read-installed and manifest normalization; [SA-04] Source Test Inventory and fixtures; [SA-05] realistic fixture and Untested behaviour; [SA-06] `specs/{cli-invocation,custom-format,license-evidence}/SPEC.md`. Source evidence was reconstructed using CodeGraphContext.

[SA-07] CodeGraphContext indexed `node_modules/read-installed/read-installed.js`, `node_modules/readdir-scoped-modules/readdir.js`, `node_modules/debuglog/debuglog.js`; `specs/ANALYSIS.md` Source-Dependency Contracts, debug 3.2.7. These describe diagnostics, not a source execution.

## User Scenarios & Testing

### User Story 1 — Resolve installed package records (Priority: P1)

A user scans a project and obtains records for resolved installed packages, including undeclared installed packages when scope permits.

**Why this priority**: Records are the basis for all later selection and reports.

**Independent Test**: Resolve the realistic fixture in [SA-05] and compare the complete intermediate record set below without formatting it.

**Acceptance Scenarios**:

1. **Given** the realistic fixture and default scope, **When** its graph is flattened, **Then** the twelve records in the output contract exist, including `extra@1.0.0` and `dev@1.0.0`, but not unresolved `missing` or absent optional `opt`. [SA-03] [SA-05]
2. **Given** that fixture, **When** production is enabled, **Then** `dev` and `extra` are pruned; **when** development is enabled instead, **then** only `desk`, `dev` and `extra` remain; **when** both are enabled, only `desk` remains. [SA-05]
3. **Given** the fixture augmented with `b` declaring `j:"1.x"` and nested `node_modules/b/node_modules/j/package.json` containing `{"name":"j","version":"1.0.0","license":"MIT"}`, **When** scanning normally, **Then** `j@1.0.0` is present; **when** direct depth is `0`, **then** it is absent. [SA-05]
4. **Given** the same resolved `b` object is reached by two graph edges, **When** the first encounter inserts `b@1.0.0`, **Then** the second encounter does not replace it or traverse its descendants again. [SA-01] [SA-03]
5. **Given** fixture a has a nested `b@1.0.0` with license `Apache-2.0`, **When** root declares `@team/a` before `b`, **Then** nested b wins with `Apache-2.0`; **when** root declares `b` first, **Then** hoisted b wins with `["BSD-3-Clause","MIT"]`. [SA-03]
6. **Given** hoisted b declares itself as dependency `"b":"1.x"`, **When** resolution and flattening complete, **Then** its b edge refers to itself and exactly one `b@1.0.0` record is retained. [SA-03]
7. **Given** `/audit/desk/package.json` is a regular file, **When** it is used as start with `--no-color --json` and debug disabled, **Then** stdout is empty, the fatal diagnostic is `Error: ENOTDIR: not a directory, scandir '/audit/desk/package.json'`, and exit is `1`, under POSIX assumptions. [SA-03]
8. **Given** the realistic fixture with only its root manifest removed, **When** resolved and flattened with baseline options, **Then** the complete intermediate map is the baseline map without `desk@1.0.0`, as specified below. [SA-03] [SA-05]
9. **Given** the realistic fixture with its entire `node_modules` tree removed, **When** resolved and flattened with baseline options, **Then** its complete intermediate map contains only the unchanged `desk@1.0.0` record shown below. [SA-03] [SA-05]
10. **Given** the inherited mismatch fixture and `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=no`, **When** a requires b `2.x`, **Then** stdout includes the exact scanning and mismatch writes in the diagnostic contract; **when** DEBUG is absent, neither write occurs and b remains marked invalid in both cases. [SA-03] [SA-07]
11. **Given** the zero-installed-child fixture but with an empty `node_modules` directory, **When** `NODE_DEBUG=rds` is enabled, **Then** stderr includes the two exact RDS calls below; **when** NODE_DEBUG is absent, neither is written, and both cases yield the same one-record map. [SA-07]

### User Story 2 — Project metadata and custom fields (Priority: P2)

A user configures fields while retaining source-compatible metadata, defaults and precedence.

**Why this priority**: Accurate metadata and custom defaults are needed to identify and inspect records.

**Independent Test**: Flatten normalized nodes with an explicitly ordered schema and compare typed fields and field order.

**Acceptance Scenarios**:

1. **Given** fixture desk with `url.web:"https://desk.example"`, author URL `https://ada.example` and repository `org/desk`, **When** assembled, **Then** `repository` is `https://github.com/org/desk` and `url` is `https://ada.example`, in the positions shown below. [SA-01] [SA-03]
2. **Given** unknown enabled and schema `{"dependencyPath":"schema path"}` on a resolved node lacking that manifest property, **When** flattened, **Then** `dependencyPath` is `"schema path"` in its original early position; the later custom fallback wins. Without that schema it is the node's absolute path. [SA-01] [SA-05]
3. **Given** schema `{"path":"fallback"}` and normalized `path:"/audit/desk"`, **When** flattened, **Then** `path` is `/audit/desk`; **given** `{"path":false}`, **then** no native path field is inserted. [SA-01]
4. **Given** schema `null`, **When** the first record tests inclusion of `repository`, **Then** an uncaught `TypeError: Cannot read properties of null (reading 'repository')` occurs, stdout is empty and exit is 1 under the stated runtime assumption. [SA-01]

### Edge Cases

- Duplicate keys and scope rejection prune the whole subtree, not just the current record; missing names or versions are deleted only after descendants have been visited. [SA-01]
- A truthy non-string custom manifest value is not exported and does not receive the fallback; a falsy value receives its exact schema default, including null. [SA-01]
- A schema Error from F-002 is truthy and its enumerable keys become custom keys; it is not automatically a scan error. [SA-03]
- Resolver failure can reach flatten with an undefined graph and throw before F-005's recoverable empty-scan diagnostic; the conditional injected examples below give its baseline wording. [SA-02] [SA-03]

## Requirements

### Functional Requirements

- **FR-001**: Invoke read-installed-compatible resolution with folder `options.start` and resolver options `{depth: options.direct, dev: !options.production && !options.development, log: <license-checker debug logger>}`; pass the existing logger as `log`. Thus dev reachability is enabled only when neither scope flag is truthy and disabled when either or both are truthy. With fixture start `/audit/desk`, direct `Infinity`, neither flag → resolver input `("/audit/desk",{depth:Infinity,dev:true,log:<logger>})`; production or development or both → same input with `dev:false`; direct `0` → depth `0`. Preserve subsequent production/development pruning and all graph semantics below. Fixture default → twelve named records; production → ten; development → three; both → one. [SA-01] [SA-03] [SA-05]
- **FR-002**: Flatten in the ordered table below, deduplicate on `<name>@<version>`, stop descending on duplicate or rejected nodes, and delete nameless/versionless records after recursion. Example: missing unresolved `"1.x"` creates no final record. [SA-01]
- **FR-003**: Apply `include(property) = customFormat === undefined || customFormat[property] !== false` exactly; do not treat absent, null, false and Error schemas as equivalent. Example `{path:false}` suppresses path, `{path:null}` includes it; `null` throws as in Story 2. [SA-01]
- **FR-004**: Normalize and emit repository, URL and author fields in the ordered table below, independently of any URL flag. Example `org/desk` plus author URL produces the desk record below; `https://example.org/repo.git` → `https://example.org/repo`. [SA-01] [SA-03]
- **FR-005**: Apply custom values and subsequent native path/evidence overwrites in their exact order and preserve first-assignment property positions. Example `{name:"none",path:false}` with desk → `name:"desk"` and no `path`; missing name → `"none"`. [SA-01]
- **FR-006**: Invoke F-003 evidence acquisition and retain its intermediate result, including `null`, `UNKNOWN`, `MIT`, arrays and notice fields; do not prematurely apply F-005 overrides. Example f → `licenses:"MIT",private:true`; i → `licenses:null`. [SA-01] [SA-06]
- **FR-007**: Preserve every source test assertion in the table below, including historical fixture-dependent assertions and error behavior; no source system execution is needed. [SA-04]
- **FR-008**: Replicate read-installed 4.0.3 and its indexed manifest-normalization dependency contract, including realpath identity, hoisting, optional, peer, dev, symlink, semver, synthetic-root and depth semantics in Algorithm Fidelity. Story 1 exercises the dependency contract. [SA-03]
- **FR-009**: Propagate unchecked null-schema and resolver/manifest failures rather than silently replacing them with empty data; the exact null diagnostic is in Story 2. Missing root and resolver failures must follow the dependency contract, not an unconditional empty-result policy. [SA-01] [SA-03]
- **FR-010**: For a returned F-002 EACCES Error, enumerate `errno,code,syscall,path` in that order and apply normal projection; fixture desk becomes the exact EACCES record below, **uncertain** as to native Error shape. A truthy string manifest `code:"own"` would replace `EACCES`, whereas truthy numeric `code:7` suppresses assignment. [SA-03]
- **FR-011**: Preserve exact resolver error branch outcomes and graph-edge examples below, including swallowed errors, cycle identity and first-encounter collision. Example missing `/audit/not-present` produces an empty graph rather than resolver ENOENT; an existing file used as start instead raises the ENOTDIR diagnostic below. [SA-03]
- **FR-012**: Preserve separately the application `DEBUG` namespace logger on stdout and resolver/scoped-discovery `NODE_DEBUG` diagnostics on stderr, including their activation conditions, call sites and messages in the diagnostic contract. A replacement MUST match the debug 3.2.7 and indexed debuglog/native util.debuglog behaviors described there; logging MUST NOT change graph, error, record or status. Paired enabled/disabled examples below are mandatory. [SA-07]

### Output Contract

Output is an in-memory map, not a serialized stream. Keys are `<normalized name>@<normalized version>`; insertion is traversal order, not lexical sort; integer-index property keys enumerate before other own keys. Each record first assigns `licenses:"UNKNOWN"`, then optional `private:true`, `repository`, `url`, `publisher`, `email`, author `url`, `dependencyPath` if unknown, custom keys in JS `Object.keys` order, `path`, then F-003 `licenseFile`, `licenseText`, `copyright`, `noticeFile`. Existing fields retain their first position when overwritten. Undefined properties remain in-memory but disappear in JSON; undefined array entries serialize as null. `private` and `licenses` are not suppressible with `false`; notice is not gated by include. No sort, aggregation, header, whitespace, trailing LF, stdout or output file is produced by this slice. F-005/F-007 own those operations. [SA-01] [SA-02]

Exact intermediate sentinels: initial `UNKNOWN`; F-003 can return `null`, `Undefined`, `Apache*`, `GPL-2.0*`, `MIT*`, `Custom: https://example.org/terms`; private `UNLICENSED` and replacement of null by `UNKNOWN` occur only in F-005. [SA-01] [SA-06]

**Realistic fixture**, derived from code: exact manifest and file inputs are the complete `/audit/desk` fixture in `specs/ANALYSIS.md` § Realistic fixture, lines 194–235; schema is `{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}`, relative paths on, unknown off. The complete **record set** follows, sorted only for display; each compact JSON line specifies all fields and their exact order. For `i`, null is deliberately pre-F-005; for `f`, MIT is deliberately pre-F-005. JSON here is notation for typed intermediate values, not an output format produced by F-004. [SA-05] [SA-06]

Actual permanent insertion order is `["desk@1.0.0","@team/a@1.0.0","b@1.0.0","c@1.0.0","d@1.0.0","e@1.0.0","f@1.0.0","g@1.0.0","h@1.0.0","i@1.0.0","dev@1.0.0","extra@1.0.0"]` if dev completes before extra; otherwise the final two entries are `extra@1.0.0`, `dev@1.0.0`. This is a completion-order input, not a required deterministic schedule. Missing temporarily creates `undefined@undefined`, which is deleted; opt is never visited. Root launches physical jobs in order `["@team/a","b","c","d","dev","e","extra","f","g","h","i"]`, not necessarily their completion order. [SA-03] [SA-05]

```text
@team/a@1.0.0 {"licenses":"ISC","url":"https://a.example","name":"@team/a","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
b@1.0.0 {"licenses":["BSD-3-Clause","MIT"],"name":"b","description":"B data","licenseModified":"no","licenseText":"none","copyright":"none"}
c@1.0.0 {"licenses":"Public Domain","name":"c","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
d@1.0.0 {"licenses":"Apache*","name":"d","description":"n/a","licenseModified":"no","licenseText":"Copyright D\r\nSecond line\r\n\r\nCopyright D\r\nSecond line\r\n\r\nCopyright Other\r\n\r\nApache License \"notice\"","copyright":"Copyright D. Second line*","licenseFile":"node_modules/d/LICENSE","noticeFile":"node_modules/d/NOTICE"}
desk@1.0.0 {"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","name":"desk","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
dev@1.0.0 {"licenses":"ISC","email":"dev@example.org","url":"https://dev.example","name":"dev","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
e@1.0.0 {"licenses":"GPL-2.0*","name":"e","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
extra@1.0.0 {"licenses":"BSD-2-Clause","name":"extra","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
f@1.0.0 {"licenses":"MIT","private":true,"name":"f","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
g@1.0.0 {"licenses":"MIT*","name":"g","description":"A report uses MIT terms.","licenseModified":"no","licenseText":"ISC","copyright":"none","licenseFile":"node_modules/g/LICENSE"}
h@1.0.0 {"licenses":"Custom: https://example.org/terms","name":"h","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
i@1.0.0 {"licenses":null,"name":"i","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}
```

EACCES custom configuration variant, desk record, derived from code under POSIX Error-shape assumption (**uncertain**):

```json
{"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","errno":-13,"code":"EACCES","syscall":"open","path":"/audit/desk"}
```

**Null schema error**: fixture unchanged except `/audit/layout.json` contains `null`; debug disabled, no CLI warnings. stdout `""`; stderr application-determined diagnostic `TypeError: Cannot read properties of null (reading 'repository')\n`; exit `1` under modern V8 assumption. Runtime stack/source excerpts are excluded. F-003 lists evidence acquisition failures; F-005/F-007 own callback error display. [SA-01] [SA-06]

**Resolver failure and recovery fixtures**, derived from code, no debug or prior warnings. Successful examples stop at the F-004 resolver/flatten boundary: no stdout, stderr, process exit, or formatted report is produced by that boundary. Diagnostic lines for uncaught failures exclude runtime stack and excerpts. F-005/F-007 own subsequent no-package callback and CLI rendering. [SA-03]

| Exact input or resolver seam | F-004 outcome |
|---|---|
| start `/audit/not-present`, path absent; direct `Infinity`, neither scope flag | Resolver returns `(null, graph)` where graph is an Array carrying `dependencies:{}`, `peerDependencies:{}`, `root:true`, `extraneous:false`; flatten returns the complete empty record map `{}`. The resolver error is `null`, not ENOENT. F-005 owns the subsequent empty-scan error. |
| `--start /audit/desk/package.json --no-color --json`, start is regular file | Synthetic node has path `/audit/desk/package.json`; flatten calls readdir on that file. stdout `""`, stderr `Error: ENOTDIR: not a directory, scandir '/audit/desk/package.json'\n`, exit `1`, no `Found error` prefix. POSIX native wording assumed. |
| Inject resolver callback `(Error("injected"), undefined)`, no relative paths | `flatten` dereferences `json.name`; stdout `""`, stderr `TypeError: Cannot read properties of undefined (reading 'name')\n`, exit `1`. With relative paths, first dereference is `json.path`, giving `TypeError: Cannot read properties of undefined (reading 'path')\n`. Modern V8 assumed; this is a conditional seam, not a claimed natural trigger. |
| Zero-byte readable root manifest, no embedded fallback, no children | Manifest reader error message `Failed to parse json\nUnexpected end of JSON input while parsing empty string`, code `EJSONPARSE`, file `/audit/desk/package.json` under native empty-input assumption; resolver swallows it, creates synthetic root and flatten returns `{}` with no propagated resolver error. |
| Zero-byte readable child manifest, no fallback | Same reader error with that child path; resolver swallows it, contributes no child object, and an existing declared range can remain a string; no manifest error is printed. E.g. replace b's manifest with empty bytes in baseline: no `b@1.0.0` record; other fixture records remain. |
| Add regular file `/audit/desk/node_modules/@bad` | Assuming scoped directory scan raises `ENOTDIR`, resolver substitutes empty root installed list; valid root manifest remains, only `desk@1.0.0` is assembled, no resolver error printed. Subsequent JSON formatting belongs to F-007. |

An invalid version `not-a-version` causes reader error `Invalid version: "not-a-version"` and is swallowed at the same root/child boundaries, without an `EJSONPARSE` wrapper. [SA-03]

#### Resolver diagnostics contract

These are side effects of this slice, separate from rendered reports. No debug mode adds a header to the record map. The ordered calls within each synchronous callback are fixed; callbacks from independent filesystem operations may interleave. Diagnostic output does not change resolver edges or F-004 records. [SA-07]

- **Application logger**: `init` calls `license-checker:log` with `("scanning %s", start)` before custom-format loading and resolver invocation. A mismatch calls the same logger with the exact two arguments in the inherited-version-mismatch graph row below. It runs only when a valid semver range exists, a dependency is found and its version fails that range; physical initial mismatch and peer mismatch do not make that call. `DEBUG` is split on `[\s,]+`, `*` expands to `.*?`, namespace expressions are anchored and leading `-` excludes take precedence over inclusions. Disabled namespace emits nothing. The logger routes to stdout. Uncolored format is `<ISO timestamp> license-checker:log <formatted message>\n`, omitting timestamp when `DEBUG_HIDE_DATE` is truthy. `DEBUG_COLORS=no` disables colors; with colors enabled debug formats each line with a namespace color and elapsed-time suffix. `DEBUG_*` options affect inspection/prefix as specified by [SA-07]. Error namespace `license-checker:error` is stderr and belongs to F-005's callback error path, not this mismatch.
- **Resolver internal logger**: `NODE_DEBUG` controls `debuglog("read-installed")` independently of `DEBUG`. When enabled, it writes to stderr and logs `realpath(%j) = %j` after realpath callback; `next` with installed list, object type, name, realpath; `unmet dep! %s %s@%s` for unresolved non-object edges; `find unmet parent=%s obj=` with parent name and node name or object; dependency map; `finding dep %j` plus found name/object; and `not extraneous` with `_id` and requirements. Disabled → no resolver-internal calls are written. Objects are formatted using the supported Node `util.format` / inspection implementation, including its circular-object handling.
- **Scoped discovery logger**: `NODE_DEBUG` controls `debuglog("rds")` independently. Successful `readdir` writes `dir=%j, kids=%j`, then `scopes=%j`; for each scope it writes `root=%j scope=%j scopedir=%j`, and after a successful scoped read `scope=%j scopekids=%j kids=%j`. A failed initial `readdir` returns before the first of these calls; a failed scoped read returns before its successful-scope call. Disabled → no RDS calls are written.
- `debuglog` selects Node `util.debuglog` if available; indexed fallback snapshots `NODE_DEBUG` at module load, caches loggers by uppercase set, tests `new RegExp('\\b' + set + '\\b','i')`, and when enabled calls `console.error('%s %d: %s', set, process.pid, util.format(...))`. For the ordinary supported Node baseline use `NODE_DEBUG=read-installed` to enable resolver, `NODE_DEBUG=rds` to enable scoped discovery, or `NODE_DEBUG=read-installed,rds` to enable both. Prefix is respectively `READ-INSTALLED <pid>: ` or `RDS <pid>: `, followed by formatted message and LF; `<pid>` is the actual decimal process ID, not a literal placeholder in emitted bytes. Node native `util.debuglog` behavior is the governing dependency where present, including its environment matching and caching. `DEBUG` does not itself enable these loggers and `NODE_DEBUG` does not itself enable the application namespace. [SA-07]

**Paired worked examples**, derived from indexed code, no other enabled diagnostics. `PID` below denotes the same actual decimal process ID on each line:

1. Baseline fixture, with a's b range changed from `1.x` to `2.x`, and `DEBUG=license-checker:log DEBUG_HIDE_DATE=1 DEBUG_COLORS=no`, `NODE_DEBUG` absent: stdout's complete F-004 diagnostic contribution, in order, is exactly `license-checker:log scanning /audit/desk\nlicense-checker:log unmet dependency /audit/desk/node_modules/@team/a requires b@'2.x' but will load\n/audit/desk/node_modules/b,\nwhich is version 1.0.0\n`; stderr contribution is `""`. With `DEBUG` absent instead, F-004 contributes `""` to each stream. In both, a points to hoisted b, `b.invalid=true`, and the intermediate record map is the baseline map. Other report bytes are F-007's responsibility.
2. Zero-installed-child mutation, but create an **empty** `/audit/desk/node_modules` directory, `NODE_DEBUG=rds`, `DEBUG` absent: stderr's complete RDS contribution is `RDS PID: dir="/audit/desk/node_modules", kids=[]\nRDS PID: scopes=[]\n`; stdout contribution is `""`. Nested calls do not occur because no child is installed. With `NODE_DEBUG` absent, both contributions are `""`. In both cases F-004 produces exactly the one-record desk map above.
3. Same empty-directory fixture, `NODE_DEBUG=read-installed`, `DEBUG` absent: after successful realpath, stderr includes `READ-INSTALLED PID: realpath("/audit/desk") = "/audit/desk"\n`; the resolver also emits its other applicable `next`, inheritance, dependency-map and reachability calls listed above, in callback-dependent order. With `NODE_DEBUG` absent none of these calls is written. Both outcomes return the identical one-record map. This example fixes the realpath call's bytes, not a fabricated universal full asynchronous trace. [SA-07]

**Complete realistic fixture mutations**, independently testable at the F-004 boundary, derived from code. Both use baseline `/audit/desk` fixture and schema above, no production/development flag, `direct:Infinity`, `relativeLicensePath:true`, unknown off. Unchanged files retain the exact baseline bytes, and there is no embedded `index.js` package fallback. JSON notation describes typed records, not serialized output. [SA-03] [SA-05]

- **Absent-root-manifest mutation**: remove only `/audit/desk/package.json`; retain `/audit/desk`, all eleven installed package directories and their files, and `/audit/layout.json`. Resolver suppresses the root manifest error, creates synthetic root with path `/audit/desk`, and seeds `ANY` declarations for installed names; synthetic root has no name/version and its own temporary record is deleted. The complete result is **exactly the eleven baseline records shown above except `desk@1.0.0`**, with every field and value unchanged, including `f` as `MIT`, `i` as null, `extra`, `dev`, and relative d/g file paths. No `missing` or `opt` root declarations remain. Record insertion order follows physical completion and depth-first first encounter; e.g. if root installed callbacks complete `["@team/a","b","c","d","dev","e","extra","f","g","h","i"]`, surviving insertion keys are `["@team/a@1.0.0","b@1.0.0","c@1.0.0","d@1.0.0","dev@1.0.0","e@1.0.0","extra@1.0.0","f@1.0.0","g@1.0.0","h@1.0.0","i@1.0.0"]`. Other callback completion orders may change insertion order, not this record set. Resolver callback error is `null`.
- **Zero-installed-child mutation**: retain the original valid root manifest and `/audit/layout.json` exactly, remove the entire `/audit/desk/node_modules` tree; all root declarations remain in the manifest. Resolver sees an empty installed list, unresolved nonoptional dependency strings yield no records and optional `opt` is pruned. Resolver error is `null`; complete F-004 record map, in its sole-key insertion order, is:

```json
{"desk@1.0.0":{"licenses":"MIT OR ISC","repository":"https://github.com/org/desk","url":"https://ada.example","publisher":"Ada","email":"ada@example.org","name":"desk","description":"n/a","licenseModified":"no","licenseText":"none","copyright":"none"}}
```

### Algorithm Fidelity

Ordered application rules [SA-01]:

| Order | Condition and exact operation; worked example |
|---|---|
| 1 | Form key `name + '@' + version`, initialize `{licenses:"UNKNOWN"}` and add `private:true` if truthy. Existing truthy `data[key]` → return without descending. Two nodes `x@1.0.0` → first wins. |
| 2 | Reject and do not descend if `(production && extraneous) || (development && !extraneous && !root)`; otherwise insert before recursion. Root survives both flags; a non-root non-extraneous node fails development. |
| 3 | For included truthy object repository with string `.url`, apply first occurrence replacements in order `git+ssh://git@` → `git://`, `git+https://github.com` → `https://github.com`, `git://github.com` → `https://github.com`, `git@github.com:` → `https://github.com/`, then remove `/\.git$/`. Example `git+ssh://git@github.com/org/desk.git` → `https://github.com/org/desk`. No match leaves input unchanged. |
| 4 | Included truthy object `url` assigns its `.web`, even undefined; included author `name`, `email`, `url` assign truthy publisher, email, url respectively. `url.web:"https://desk.example"` plus author.url `"https://ada.example"` → latter wins without moving `url`. No author URL leaves initial URL. |
| 5 | If unknown, assign `dependencyPath` from node path even if undefined. Iterate custom own keys in JS order: included truthy manifest string → that string; truthy non-string → no assignment; falsy → exact schema value. Example `description:"B data"` wins `"n/a"`; missing description receives `"n/a"`; `description:7` yields no assignment. |
| 6 | If included and node path is a nonempty string, assign path, overriding an earlier custom default without moving its position. `path:false` suppresses it; `path:"fallback"` with `/audit/desk` → `/audit/desk`. Invoke F-003 for README, license and file assignments; these can overwrite custom licenseFile/text/copyright; notice ignores include. |
| 7 | Visit `Object.keys(dependencies)` in enumeration order, skipping keys already in data. After visiting, delete this node's key if name or version falsy. A nameless parent can still relay valid descendants; a rejected parent cannot. |

Dependency contract [SA-03], all rules apply:

1. Resolver clones options; numeric depth defaults to Infinity and clamps at zero; `dev` is Boolean. Scoped directory expansion sorts names and filters resulting names beginning with `.`, and absent installed list is empty. Async child completion can determine insertion and duplicate winner; do not sort before flatten.
2. A root missing or invalid manifest can yield synthetic `{dependencies:{},path:folder}` with `ANY` declarations for installed names; under-parent read errors contribute `(null,[])`, lstat errors take empty-array route. Realpaths reuse node identity; symlinks have `link`, no parent, and stop upward parent navigation. Mismatched names or valid range versions mark invalid, not reject; URLs/tags not semver ranges are presumed valid.
3. Child loop checks `depth > opts.depth`, not `>=`; at that point it clears dependencies and yields the node in that async-map slot, but no child-loop iteration means no clearing. Reconciliation can add that node under its own `realName` as a self-edge. Root and direct children remain for depth 0; already discovered nodes may still resolve as edges. Although the loop computes `rv` from regular/dev specs, it calls `readInstalled_` with `obj.dependencies[pkg]`, not `rv`: a dev range alone does not trigger initial loose-range validation.
4. Preserve normalized manifest and `invalid`, `realName`, `dependencies`, `_dependencies`, `extraneous`, `path`, `realPath`, `link`, nonlink `parent`, `depth`, default peer map, root and peerInvalid flags as specified in [SA-03]. A truthy manifest path overrides physical folder path. Resolve strings by first object dependency matching name or realName up through self; keep unresolved nonoptional strings, remove unresolved optional strings. Peer lookup begins at parent, or root's own dependencies; absent peer remains string, mismatches mark peerInvalid. Identity-seen guards prevent cycles. Mark root and transitively original required dependencies, root/link dev requirements when dev enabled, and peers non-extraneous. No lockfile or registry lookup.
5. Reader strips BOM and parses package JSON; missing or invalid JSON may use `index.js` `/**package` block ending `**/` at line end. It discovers case-insensitive README candidates, selects first matching `/\.m?a?r?k?d?o?w?n?$/i`, otherwise last exact uppercase basename README or first match; optional AUTHORS, scripts, gyp, directories, bin, bundle alias and gitHead extras are as in [SA-03]. Manifest parse errors use `Failed to parse json\n` plus native message with `code:"EJSONPARSE"` and `file`; resolver may swallow them.
6. Normalize in exact order name, version, description, repository, modules, scripts, files, bin, man, bugs, keywords, readme, homepage, license, dependencies, people, typos, then `_id`. Trim name, default missing name/version to `""`, reject invalid name/version, semver-clean valid loose version (`v1.0.0` → `1.0.0`). Derive absent description from first non-heading README paragraph; absent README sentinel is `ERROR: No README data found!`. Normalize dependency strings and arrays, overlay optionals, add bundle keys as `*`, drop non-string dependency/dev values and normalize hosted URL ranges. Normalize author aliases `mail`/`web` via source string parse. Truthy `repositories[0]` overrides repository; hosted `org/desk` becomes `git+https://github.com/org/desk.git` before application rewrite; non-hosted URLs remain until application rewrite. Full dependency behavior and regexes in [SA-03] are normative; fallback behavior is not a plain filesystem walk.

#### Graph examples — derived from code

Each is an independent change to the realistic fixture. These exact object identity and projected effects are requirements. [SA-03]

| Input change | Expected result |
|---|---|
| Add `@team/a/node_modules/b/package.json` with `{"name":"b","version":"2.0.0","license":"Apache-2.0"}`; a still requires b `1.x` | a's edge points to nested b2 with `invalid:true`, while root points to hoisted b1; both `b@2.0.0` and `b@1.0.0` appear. This physical mismatch does not log an unmet dependency. |
| No nested b; change a's b range to `2.x` | a points to hoisted b1 and marks it invalid; records remain baseline. Resolver calls logger with exactly `"unmet dependency"` and `"/audit/desk/node_modules/@team/a requires b@'2.x' but will load\n/audit/desk/node_modules/b,\nwhich is version 1.0.0"`. Range `latest` still resolves b but does not invoke that mismatch logger. |
| Replace a's ordinary b dependency with `optionalDependencies:{"b":"1.x"}`, without a local b | `a.dependencies.b` is removed while still a string; `a._dependencies.b` remains `"1.x"` and may unmark hoisted b. Root's installed b remains present once. A local installed optional replaces the string before pruning and survives. |
| a has no ordinary dependencies and `peerDependencies:{"b":"2.x","z":"1.x"}` | Parent b has `peerInvalid:true`; peer check adds no `a.dependencies.b` and no mismatch log. `a.dependencies.z` is `"1.x"` and produces no z row. Peers enter `_dependencies` for reachability; a truthy non-object ancestor range can stop nonroot peer search without proving installation. |
| Add b's self-dependency `"b":"1.x"` | `b.dependencies.b` is b itself; resolver's identity guard and flatten's key guard terminate traversal, leaving one b record. Similarly a dependency `"desk":"1.x"` can refer to root by realName. |
| Add `devDependencies:{"extra":"1.x"}` to ordinary a | Nonroot nonlink dev requirements do not unmark extra; `extra.extraneous` remains true. |
| Root adds `linkdep:"*"`, symlink `/audit/desk/node_modules/linkdep` → `/audit/linked`; target manifest `{"name":"linkdep","version":"1.0.0","devDependencies":{"inner":"1.x"}}`, target `node_modules/inner/package.json` `{"name":"inner","version":"1.0.0","license":"ISC"}` | Assuming canonical realpath `/audit/linked` and no alias, linkdep `path` is symlink install path, `link` and `realPath` are `/audit/linked`, parent absent, depth 1. inner's parent is linkdep. Default dev unmarks inner; production leaves it extraneous and skips its record. |
| Two undeclared symlinks `alias-a`, `alias-b` have the same canonical external target, with no earlier cached alias | The first ready candidate supplies shared object's `realName`, `path`, and link; root reconciles both under that winning realName. Launch order alone does not determine winner. An explicitly declared losing name can remain an unresolved string. |
| Undeclared p and q manifests each declare `dup:"*"`; p's nested `dup@1.0.0` has `MIT`, q's has `ISC` | Default scan visits both even if extraneous. Completion order p then q yields single dup license `MIT`; q then p yields `ISC`. Later lexical sorting must not change the winner. |

### Key Entities

- **Resolved node**: normalized package metadata, physical and logical paths, reachability flags and dependency edges.
- **Record**: ordered typed fields, including F-003 evidence; keyed by name and version.
- **Custom schema**: arbitrary F-002 value with inclusion gates and fallback data.

## Source Test Cases

All rows are `tests/test.js`; `R` is historical source project root, `D={name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}`. Assertions are not strengthened. FR-007 covers every row. [SA-04]

| ID | Source test name | Function or command | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | should load init | `typeof checker.init` | checker export | `'function'` |
| TC-002 | and give us results (should parse local with unknown) | `init` | start R, no unknown flag | `Object.keys(output).length > 70` is true; `output['abbrev@1.0.9'].licenses == 'ISC'` |
| TC-003 | and give us results (should parse local with unknown and custom format) | `init` | start R, customFormat D | count > 70; abbrev description `Like ruby's abbrev module, but in js` |
| TC-004 | should give us results (should parse local without unknown) | `init` | start R, `unknown:true` | output truthy; count > 20 |
| TC-005 | should recognise a custom license at a url (should treat license file over custom urls) | `init` | historical installed locale under R/node_modules | first row licenses `MIT*` |
| TC-006 | should recognise a custom license at a url (should treat URLs as custom licenses) | `init` | `tests/fixtures/custom-license-url`: `{"name":"custom-license","version":"0.0.0","license":"http://example.com/dummy-license"}` | some row licenses `Custom: http://example.com/dummy-license` |
| TC-007 | should recognise a custom license in a file | `init` | `tests/fixtures/custom-license-file`: `{"name":"custom-license","version":"0.0.0","license":"See License in MY-LICENSE.md"}` | some row licenses `Custom: MY-LICENSE.md` |
| TC-008 | should init without errors | `init` | start R, `development:true` | `err == null` |
| TC-009 | should init with errors (npm packages not found) | `init` | `start:'C:\\'` | `util.isError(err)` truthy |
| TC-010 | should create a custom format using customFormat successfully | `init` | start R, customFormat D | each row name, description, pewpew not equal undefined; each pewpew `<<Should Never be set>>` |
| TC-011 | should create a custom format using customPath | parse argv then `init` | `--customPath ./customFormatExample.json`, start R; file `{"name":"","version":"","description":"","licenses":"","copyright":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}` | schema not undefined or null; for every record/schema key value not equal literal string `'undefined'` |
| TC-012 | as absolute path (should output the module location) | `init` | start R | each `.path` begins `path.join(__dirname,'../')` |
| TC-013 | as absolute paths (should output the location of the license files) | `init` | start R | each defined `.licenseFile` begins `path.join(__dirname,'../')` |
| TC-014 | as relative paths when using relativeLicensePath | `init` | start R, `relativeLicensePath:true` | each `.licenseFile.substr(0,1)` not equal `/` |
| TC-015 | should output copyright statements when configured in custom format | `init` | start R, `{copyright:'',email:false,licenseFile:false,licenseText:false,publisher:false}` | has `abbrev@1.0.9`; its copyright `Copyright (c) Isaac Z. Schlueter and Contributors` |

## Success Criteria

- **SC-001**: All 15 source assertions pass against their specified fixtures and cooperating slices.
- **SC-002**: All twelve intermediate fixture records and their field orders match the output contract, before F-005 transformations.
- **SC-003**: Scope, duplicate, direct-depth, custom fallback and metadata-collision examples match exactly.
- **SC-004**: Null-schema diagnostic and status match the stated baseline.

## Assumptions and Open Questions

- Historical R's exact install, locale and abbrev 1.0.9 file bytes are not recovered. Assertion-preserving synthetic replacements are documented in [SA-04] and `license-evidence/SPEC.md`; they are not historical originals.
- POSIX and modern V8 are assumed for the null error; native Error enumerable fields in the EACCES example are **uncertain**. No source was run. [SA-03]
- Baseline fixture assumes POSIX, the listed regular package paths, no aliases or races and JS own-key ordering. The two exact permitted tail orders reflect actual callback completion; neither is presumed universal. [SA-05]
- Native ENOTDIR and modern V8 TypeError messages above are baseline assumptions; runtime stack and excerpts are outside parity. The undefined-graph branch has no established natural trigger and is specified using an injected callback, not asserted to occur for ordinary missing input. [SA-03]
- Link and alias cases assume successful filesystem operations and canonical realpath equality as stated. Historical TC-009's `C:\` is a typically nonexistent POSIX path, not a Windows-platform requirement. [SA-03] [SA-04]
- Untested behavior examples above, including metadata collisions, scope and nested direct-depth behavior, are **derived from code**. [SA-05]
