# Go Target Architecture — license-checker

## 1. Summary

Reimplement the complete bounded license-checker 25.0.1 application (source commit
`de6e9a42513aa38a58efc6b202ee5281ed61f486`) as an offline Go CLI and callable Go
library. The binary remains `license-checker`; it scans **already installed** npm
projects. No installer, registry client, server, database, JS runtime, source
execution or lockfile-derived replacement graph is introduced.

This document **replaces**, rather than inherits approval from, the preserved
legacy architecture. Authority is [SPECS.md](SPECS.md), its superseding user
decision and Conformance Matrix, all nine current SPECs below, [ANALYSIS.md](ANALYSIS.md),
and the [fixture README](fixtures/source-derived/README.md),
[manifest](fixtures/source-derived/manifest.json) and [coverage](fixtures/source-derived/coverage.json).
The dispatch reports Phase 1 Verifier PASS 198/198; this is handoff information,
not an architecture verification result. Historical FAIL entries still in the
coordination index are not a reason to reinstate the superseded parity gate.
No previous PASS, dependency choice, unknown-argument override or approval carries over.

Acceptance is **static-compat-v1**: all modes/flags are historically **compatible**,
not authenticated source-identical. Exact equality to the committed deterministic
fixture bytes is mandatory, but those source-derived fixtures are **not executed
or authenticated source captures**. B-001's historical parity guarantee is waived,
not proven or resolved; B-002 is a selected target profile, not a recovered Node or
transitive dependency lock. Full functionality remains required beyond the fixtures.

| Slice | Input specification | Target owner |
|---|---|---|
| F-001 | [Invocation](cli-invocation-help-version/SPEC.md) | CLI dispatch, composition root, integrated executable acceptance |
| F-002 | [Arguments](argument-parsing-defaults/SPEC.md) | Presence-sensitive nopt port, shared value/options foundation |
| F-003 | [Installed graph](installed-dependency-graph/SPEC.md) | Logical resolver, complete normalizer, traversal/coordinator, library construction |
| F-004 | [Derivation](license-metadata-file-derivation/SPEC.md) | Classifier, SPDX validation/data, metadata/files, final normalization |
| F-005 | [Filtering/policy](filtering-license-policy/SPEC.md) | Selection, SPDX correction/satisfaction, terminal policy |
| F-006 | [Rendering](report-rendering-color/SPEC.md) | Five modes, ordered JSON encoding, tree, ANSI/key mutation |
| F-007 | [Delivery](output-files-license-export/SPEC.md) | Report destinations, byte export, partial effects |
| F-008 | [Diagnostics](diagnostics-debug-errors/SPEC.md) | Diagnostic events, debug, fatal/callback/policy distinction |
| F-009 | [Custom format](custom-format-configuration/SPEC.md) | Ordered JSON decoding, error-as-value loading, include/projection |

## 2. Technical Context

- **Language:** Go. Future `target/go.mod`: module `theseus.local/licensechecker`,
  `go 1.26.0`; reference build toolchain **go1.26.7**. This documented stable
  selection is not a latest-version claim. Builder records its actual toolchain.
- **Framework:** none. Small consumer-owned interfaces and concrete constructors;
  stdlib plumbing. Neither Go `flag` nor a CLI framework supplies nopt's complete
  unknown/abbreviation/cooking/presence semantics.
- **Storage:** existing local installed directories, ordered manifests, README,
  license/NOTICE and custom JSON; in-memory graph and records; output files only.
  No persistent cache, background worker, service or network call at runtime.
- **Platform:** POSIX Darwin/Linux acceptance, UTF-8 reports, generated LF,
  non-TTY/color false/debug off except explicit cases. Windows behavior is not a
  release acceptance claim; use isolated platform adapters, not POSIX byte claims
  for native Windows paths. No global chdir or environment mutation.
- **Testing:** stdlib `testing`, table-driven and fuzz tests, injected filesystem
  listings/errors, temporary installed trees, subprocess CLI tests in
  `target/test/integration/`. From `target/`: `go test ./...`,
  `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`.
  Test assertions use original immutable fixtures under repository `specs/`.
- **Concurrency:** sequential production scanning and output. Context is first
  argument of IO/orchestration APIs; check cancellation between operations.
  Independent Checker instances share immutable tables only. A mutable option
  bag/graph belongs to one scan; concurrent reuse of the same bag is unsupported.
- **Repository constraint:** this stage writes only this document. All future
  application code/data/notices go under `target/`; workflow documentation stays
  under `specs/`. User-owned staged target deletions must not be restored,
  unstaged, committed or used as implementation/oracle evidence.

## 3. Structure Decision

### Layout, dependencies and integration ownership

The following are future paths, not files created by Architect:

```text
target/
  go.mod, go.sum
  checker.go, parser.go, derivation.go, rendering.go, export.go, configuration.go
  model/                         # public shared contracts, not internal aliases
  cmd/license-checker/main.go
  internal/
    cli/                         # F-001 production constructors and Run
    args/                        # F-002 schema/nopt/defaults
    installed/                   # F-003 resolver + manifest normalization
    npmsemver/                   # F-003 npm range/version adapter
    scan/                        # F-003 traversal + init coordinator
    fileio/ nodepath/             # F-003 shared native IO/path adapters
    legacy/                      # F-003 Stack helper only, never scan dependency
    derive/                      # F-004 classifier/metadata/files/finalize
    spdxcompat/                   # F-004 parser/data, F-005 correction/satisfaction
      data/                      # embedded complete pinned JSON tables
    policy/                      # F-005 tokenizer/filter/policy
    render/ style/               # F-006 helpers/ordered JSON/ANSI
    deliver/                     # F-007 report/export writes
    diagnostic/                  # F-008 debug/inspection/fixed event formatting
    config/                      # F-009 ordered decode/load/include/project
  test/integration/
```

Root package `licensechecker` is an intentionally reusable thin facade; `model`
is public so external callers can construct ordered values/options/results.
No artificial `pkg/`, service locator or framework is needed. Dependency direction:
`cmd -> cli -> scan/render/deliver`; root facade -> same concrete components;
`scan -> installed/derive/policy/config`; leaf packages -> model/stdlib/adapters.
`installed` never imports derive; derive never imports render; internal packages
never import the root facade. Cycle-free consumer interfaces, not mutual feature
imports, implement cross-slice contracts.

**One writer for each shared file:** F-002 owns `model/value.go`, `object.go`,
`options.go`, `environment.go` and parser facade. F-003 owns `model/graph.go`,
`result.go`, `derivation_options.go`, fileio/nodepath, `checker.go` construction
and Stack facade. F-008 owns `model/errors.go` and diagnostic contracts.
F-004 owns parser/data/classifier and `derivation.go`; F-005 adds only
`spdxcompat/correct*.go`, `satisf*.go`, `compare*.go` and their tests; it does not
rewrite F-004 tables/parser. F-006 owns rendering facade and encoder; F-007 export
facade; F-009 configuration facade/decoder. F-001 owns main/cli and final wiring.
F-003 must depend on F-009 decoding, not invent another unordered JSON reader.
F-001 is integration owner: it reconciles constructor signatures and executable
acceptance using these contracts; other Planners reference them, not redefine them.

**Definitive bootstrap and carrier ownership (supersedes conflicting PLAN text):**

- F-001 is the sole writer of `target/go.mod` and `target/go.sum`, including
  initial creation and subsequent pin/checksum maintenance. Its **early bootstrap**
  precedes F-002's foundation: initialize module `theseus.local/licensechecker`,
  directive `go 1.26.0`, and the exact semver/term/sys pins in §4; obtain their
  checksums through Go module tooling, not invented sum entries. Do not run an
  early tidy that removes pins before their consumers exist. This work requires
  no model, parser, Checker, production constructors or executable. Dependency
  slice owners supply requirements/evidence to F-001, not competing module edits.
  F-001's existing model-dependent contract/harness work and callable/CLI final
  integration remain later gates; they must not gate this bootstrap.
- F-007, **not F-002**, owns `target/internal/deliver/options.go`, declaring
  `deliver.DeliveryOptions struct { Files, Out model.Value }`. This is the
  delivery consumer's view type, not a `model.DeliveryOptions` definition or a
  CLI-owned duplicate. F-007 publishes it immediately after F-002's model
  foundation, without waiting for IO/path adapters, diagnostics, export engine,
  Checker or CLI integration. F-007 owns its constructor/Deliver implementation
  later; `(*deliver.Writer).Deliver(context.Context, string, *model.Object,
  deliver.DeliveryOptions) error` is the canonical delivery method signature.
- F-006 correspondingly owns `render.RenderOptions` in
  `target/internal/render/options.go` with the fields listed below. F-002 owns
  `target/internal/args/inputs.go`: `args.CLIInputs` carries Options/Help/Version/
  Scan plus `Render render.RenderOptions` and `Delivery deliver.DeliveryOptions`;
  `args.Inputs(model.ParseOptions) CLIInputs` projects the unchanged bag into
  those views (missing fields stay Undefined). This is a **late** projection
  handoff, separate from early model foundation and parser grammar/defaults.
  F-001 calls `args.Inputs` after Parse and refreshes effective CustomFormat after
  Scan. Public parser facade completion still waits for F-003's Checker.
- Import direction for these handoffs is `cli -> args -> render/deliver -> model`;
  neither render nor deliver imports args/cli/root, and model imports none of
  them. Thus the scheduling edges are early F-001 bootstrap -> F-002 foundation
  -> F-007/F-006 option declarations -> F-002 projection -> late F-001 wiring,
  not a cycle. F-002 never waits for delivery implementation to release model.

This split follows Context7 `/websites/go_dev_doc`, queried 2026-10-26 for module
initialization and mixed library/command/internal layout
([module layout](https://go.dev/doc/modules/layout),
[module initialization](https://go.dev/doc/code)). Stdlib-only type declarations
need no framework; keeping consumer views out of model avoids inward imports.

### Shared ordered values and coercion

`model.Value` is tagged: Undefined (zero), Null, Boolean, Number (IEEE-754 including
Infinity/NaN), String, Array, Object, ErrorValue, Function. Objects, arrays and
opaque functions have reference identity. Function carries display/source text
and enumerable properties for helper/tree/coercion tests; **no JS execution** is
required or permitted. This retains function-valued tree helpers rather than
excluding them. Strings preserve UTF-16 code units, including isolated surrogates,
through a `JSString` representation; Go UTF-8 strings are adapter inputs/outputs,
not the storage oracle for JS indexing or lexical comparison.

`model.Object` stores insertion sequence plus lookup index. Required operations:
`NewObject`, `Set(key,Value)`, `Get(key) Value`, `Lookup(key)(Value,bool)`,
`Delete(key)`, `Keys()`. Absent Get returns Undefined; Lookup distinguishes
present Undefined. Overwrite keeps position; delete/reinsert moves position.
Keys enumerates canonical indices 0..4294967294 numerically first, then ordinary
strings in insertion order; `01`, `-0`, `4294967295` are ordinary strings.
`Records` is an ordered object whose values are ordered record objects, not a
fixed struct or `map[string]string`. No Go-map iteration controls visible order.

Shared operations (F-002) are `Truthy`, `StrictEqual`, `ToString`, `IndexOf`,
`OwnKeys`, `Property`, `JSCompare` and UTF-16 substring/length/trim helpers.

| Operation | Required contract |
|---|---|
| Truthiness | undefined/null/false/zero/NaN/empty string false; empty arrays/objects/errors/functions true |
| ToString | missing `undefined`; null `null`; arrays recursive comma join with null/undefined slots empty; plain object `[object Object]`; ErrorValue `Error: message`; JS numeric spelling, not fmt defaults |
| IndexOf | String substring in UTF-16 units; array strict whole-element equality; unsupported receiver is typed fatal error, not stringify |
| OwnKeys / boxing | Strings expose UTF-16 index keys, arrays indices and explicit enumerable properties; length is nonenumerable; primitive numbers/bools have no own keys; null/undefined own-key/property access errors where source would fail |
| Strict equality | Arrays/objects/functions identity, not structural equality; no array-to-string policy equivalence |
| Sort | Default package-key sort compares UTF-16 units; summary count ties use stable first appearance, then integer-key enumeration still applies |

Ordinary-object semantics must not silently become sanitized dictionaries.
Provide explicit own-property storage plus `OrdinaryGet/OrdinarySet` for the
application's `{}` operations, including inherited `constructor`, `toString`,
`hasOwnProperty` and the `__proto__` accessor behavior needed by summary and
record-key assignments. JSON parsing creates **own data properties**, including
`__proto__`; ordinary assignment follows the selected JS accessor rule.
Prototype-like summary keys therefore exercise the literal get/`||0`/increment/
set/enumerate procedure, not a Go-map count. Built-in function values can remain
opaque: coercion and inherited/own distinctions are modeled; no evaluator or
arbitrary user-code invocation is introduced. Assert these paths structurally
under the compatible baseline, without claiming a complete JavaScript VM ABI.

F-009's `DecodeJSON([]byte)(Value,error)` is the **shared** ordered decoder:
stdlib tokenization with an isolated UTF-16 string-token adapter for surrogate
preservation, JS Number values, duplicate keys update original position, exactly
one complete value and EOF. Do not parse maps then attempt to recover order.
Manifest BOM handling belongs to installed normalizer, not blanket configuration
BOM tolerance. UTF-8 file decoding follows Node replacement semantics; binary
exports bypass text decoding entirely.

F-006's `EncodeJSON(Value, indent)` recursively enumerates this model. Undefined
and Function object fields omitted, array slots null, nonfinite numbers null;
ErrorValue own properties only; null preserved; circular ancestors fail.
Two-space indentation, JSON.stringify-style number/string encoding, no HTML
escaping; U+2028/U+2029 handling is explicit, not assumed fixed by
SetEscapeHTML(false). A narrow adapter over stdlib quoting/tokenization handles
these differences. No alphabetical map marshal. JSON CLI appends one LF;
stdout delivery appends a separate LF.

### Options, outcomes and public callable mapping

`ParseOptions` and `ScanOptions` are distinct wrappers `{Values *model.Object}`.
The full bag preserves unknowns, absence and arbitrary caller values.
`Environment` contains CWD, two-prefix current Argv, copied Env map, stdout/stderr
io.Writer, stdout/stderr TTY, injected clock. Values are snapshots; options stay
mutable because customPath must replace the caller's customFormat.

Public root facade contracts (types exported/aliased from model):

| API | Contract |
|---|---|
| `New(Environment) *Checker` | Construct concrete components without running/defaulting a scan |
| `(*Checker).Scan(ctx, ScanOptions) (ScanResult,error)` | Second return is terminal; ScanResult contains Records, CallbackErr, effective CustomFormat. No automatic defaults; callback-error and usable records coexist |
| `Raw(argv) (RawResult,error)` | nil uses current Environment.Argv; supplied empty slice remains supplied; default slice 2. RawResult has Values and Original/Cooked/Remain; raw Values includes equivalent argv bookkeeping |
| `Parse(argv) (ParseOptions,error)` | Raw -> clean argv bookkeeping -> ordered Defaults |
| `Defaults(*Object) (ParseOptions,error)` | nil means omitted input/clean current argv; supplied object mutates in place on every call, including direct 0 -> Infinity |
| `Has(name) (bool,error)` | Always reparse **current** Environment.Argv, not a supplied earlier bag; cooked exact --name/--no-name |
| `Known`, `Shorts` | Copies of ordered 25-key schema and exactly h/v aliases |
| `Classify(Value)(Value,error)`, `LicenseFiles([]string)[]string` | Complete classifier and candidates; null and `Undefined` remain distinct |
| `Derive(ctx,*Node,DeriveOptions)(*Object,error)` | Current-node only, no recursion/finalization; `NormalizeRecord(record, unknown, color) error` provides final scan pass |
| `ParseJSON(path Value) Value` | Any JSON value or ErrorValue, never an automatic fatal/callback error |
| `AsTree`, `AsSummary`, `AsCSV`, `AsMarkdown` | Ordered records -> string/error; CSV also format/prefix, Markdown format; no CLI defaults or key coloring |
| `Print(writer, records) error` | AsTree plus exactly one console LF |
| `AsFiles(ctx, records, outDir) error` | Export without rendering, creates directory even when empty |
| `NewStack`, `Stack.Add/Test/Done` | Retain the legacy indexed aggregator as ancillary callable helper; not used by scans |

`DeriveOptions{CustomFormat Value; Unknown Value; BasePath Value;
OriginalArgs *Object; Color Value}` preserves nil OriginalArgs versus an object.
Scan forwards its **original mutated options bag**; direct Derive with nil
OriginalArgs takes the sanitized licenseText branch. Unknown/color remain Values
so caller truthiness is not silently lost. No helper fabricates license fields.

`ScanResult{Records *Object; CallbackErr error; CustomFormat Value}` is the normal
completion envelope. Consumer-owned interfaces use `(result,error)` explicitly;
they never overload CallbackErr as terminal failure. `model.Fault` (F-008) carries
Kind (Type/Parse/IO/Cancelled/Policy), Stage, Operation, Path, Message, Cause and
Unwrap. `PolicyExit` includes Code=1 and Emitted=true. Recoverable resolver error
is separate pending input error. Use `%w`, errors.Is/As, not panics for expected
malformed data/IO. Fatal returns stop immediately, preserving prior side effects.

Fixed diagnostic emission has **one owner**: diagnostic. Policy produces a
PolicyExit event through injected diagnostic sink, emits once to stderr, then
returns terminally (no callback/report). For callable Go consumers this terminal
return is the idiomatic mapping of source process.exit; it is **not** a successful
callback, and does not kill the embedding process. Main alone calls os.Exit.
CLI does not print the policy event twice. Other fatal CLI errors emit compatible
category/message/available fields and one final LF to stderr, status 1, without
inventing `Found error`. CallbackErr emits debug before completion; CLI emits
`Found error\n` then inspected error + LF and **continues**, ultimately status 0
if rendering/delivery succeed. ParseJSON ErrorValue is neither of these channels.

### Stage seams and constructors

Interfaces live at the listed consumer; producers return concrete types. Shared
option structs are views of Values, never replacement lossy schemas.

| Consumer seam | Concrete construction | Required methods / responsibility |
|---|---|---|
| cli.Parser | `args.New(args.Context)` -> Parser | Parse; full current argv/cwd/home/support/warning injection |
| cli.Scanner | `scan.New(resolver,deriver,selector,loader,logger)` -> Scanner | Scan(ctx,ScanOptions)(ScanResult,error) |
| scan.Resolver | `installed.New(fs,normalizer,versions)` -> Resolver | Resolve(ctx,ResolveOptions)(*Node,error); graph with error allowed |
| installed reader | `installed.NewNormalizer(fs,config.DecodeJSON,versions)` -> Normalizer | Read(ctx,path)(Value,error), full selected normalization |
| scan.Deriver | `derive.New(fs,classifier,projector,styler)` -> Deriver | Derive and NormalizeRecord; no traversal or filtering |
| derive classifier | `derive.NewClassifier(spdx)` -> Classifier | Classify(Value)(Value,error), catches parser rejection only |
| scan.Selector | `policy.New(spdx,diagnostics)` -> Selector | PreparePolicies, PrepareExclude, KeepUnknown, ApplyRestrictions, Enforce; **separate timing seams** |
| scan.ConfigLoader | `config.New(fs)` -> Loader | Load(Value)Value, including ErrorValue |
| derive.Projector | `config.Projector{}` | Include(Value,key)(bool,error), Project(format,node,record)error |
| cli.Renderer | `render.New(styler)` -> Renderer | Format(records,RenderOptions)(string,error), CLI mutation then selection |
| cli.Deliverer | `deliver.New(fs,stdout,diagnostics,cwd)` -> Writer | Deliver(ctx,formatted,records,DeliveryOptions)error |
| scan logger / diagnostic sinks | `diagnostic.New(ConfigFrom(env,styler))` -> Logger | DebugLog, DebugError, Emit(event), InspectError; streams fixed |
| shared expression engine | `spdxcompat.New(BaselineData())` -> Engine | Parse(string)(*Expr,error), Correct(Value)(Value,error), Satisfies(string,string)(bool,error) |
| installed version adapter | `npmsemver.New()` -> Adapter | Clean, ValidRange, Satisfies using npm-loose rules |

ResolveOptions has `Start Value; Depth Value; Dev bool; Log func(string,...Value)`.
Nonnumber Depth becomes Infinity inside resolver, then max(0,depth); **not** in
the scan adapter. RenderOptions has Value fields JSON/CSV/Markdown/Summary/Color/
Out/CustomFormat/CSVComponentPrefix, owned by F-006 as `render.RenderOptions`.
F-007's `deliver.DeliveryOptions` has Files/Out Values as defined above.
PolicyOptions has Values OnlyUnknown/Exclude/Packages/ExcludePackages/
ExcludePrivatePackages/FailOn/OnlyAllow; compiled policies and prepared tokens
are per-scan state. KeepUnknown runs immediately after each normalized record.

For independent F-003/F-005 planning, the Selector methods are fixed as follows
(concrete argument types owned by policy; model types remain shared):

- `Preflight(*model.Object) error`: CLI-only conflict/warning emission;
  a conflict returns emitted PolicyExit, warning returns nil.
- `PreparePolicies(*model.Object) (PreparedPolicies,error)`: before resolver;
  preserves callable failOn priority and terminal type failures.
- `PrepareExclude(model.Value) (PreparedExclude,error)`: after flatten, including
  on empty data; retains falsy-disabled versus truthy token list, no null-match
  recovery. PreparedExclude holds tokens, not yet SPDX partitions.
- `KeepUnknown(*model.Object,model.Value) (bool,error)`: one already-normalized
  record plus onlyunknown flag; no whole-collection normalization or empty check.
- `ApplyRestrictions(*model.Object,PreparedExclude,PolicyOptions)
  (*model.Object,error)`: after coordinator's empty-error assignment; performs
  SPDX partition/exclusion and package/private selection, no policy emission.
- `Enforce(*model.Object,PreparedPolicies) error`: restricted order; emit first
  violation once and return terminal PolicyExit. Empty prepared lists do nothing.

F-003 alone owns pending CallbackErr, key sort, per-record normalization/KeepUnknown
loop, empty replacement and callback reachability. F-005 never receives or rewrites
the resolver error; this prevents a whole-selector API from hiding required order.

### Complete installed resolver and normalizer

`model.Node` holds ordered `Manifest *Object`, Path/RealPath/RealName, Parent,
Root/Extraneous/Link/Invalid/PeerInvalid, Depth, saved declarations, and ordered
Edges. Edge has name and **either** Node pointer **or** unmet Value string.
Annotations are reflected into the metadata property view for arbitrary custom
projection. Dependencies are logical object references, not copied manifest
strings or fabricated nested folders. Physical realpath caching and application
name@version dedup are different mechanisms.

Implement every F-003 resolver rule (its complete table is normative):

1. Shallow-copy options; normalize depth/log/dev as above. Inventory scoped
   node_modules, ignoring dot names and enumeration errors; read normalized
   manifests, lstat/realpath. Root manifest error yields synthetic root with ANY
   requirements per installed name; `next` failure follows callback(null,[]) rule,
   not an invented valid package. Invalid/unusable graph can later fail flatten.
2. Save `_dependencies`; ANY becomes actual version. Folder/name mismatch and
   valid-loose-range mismatch annotate invalid; URL/tag/non-range requirements
   are presumed valid **at call site**, not deemed semver-valid by adapter.
   Initialize extraneous, use existing path or folder, preserve realPath/link;
   parent only for nonlinks; cache **before** child recursion and assign depth.
3. On child expansion retain source's **parent depth > limit** branch, clearing
   dependencies and returning parent as callback child. Do not replace with
   conventional child depth >= limit. Computed dev `rv` is not passed as a
   different requirement. Installed nodes replace/append by realName, preserving
   declaration slot order. Remove optional only if remaining edge is string.
4. Find-unmet children-first, recurse object edges then current node. FindDep
   searches current dependencies, realName self, ancestors, stopping at links.
   Replace found string edge with the **same Node**, annotate invalid/log on
   range mismatch, retain unfound string edges. Cycles use identity visited sets.
5. Root peers use own children; nonroot peers use ancestors with link stops.
   Missing peers remain strings; incompatible targets become peerInvalid.
6. Mark root and unmark extraneous via saved required and peers, root/link dev
   only if Dev=true. Default scan Dev=`!(production || development)`; separate
   production/development traversal prune predicates still both apply.
7. Flatten current first, identity `name+'@'+version` via shared coercion, dedup
   before deriving/recursing (first subtree wins), prune before children, derive,
   recurse Object.keys edge order, delete falsy-identity current record **after**
   children. Unmet strings yield temporary undefined@undefined, not fake packages.

**Repeated-scan decision:** all resolver realpath/findUnmet/riSeen and normalizer
warning-suppression state is **per Scan**, including repeated calls on one Checker.
Do not retain read-installed 4.0.3's module-global riSeen leak. This is an explicit
compatible lifetime choice under static-compat-v1, not historical identity.
Sequential scheduling replaces historic asynchronous arrival order; retain input
listing order and mutation slots. Test two scans after filesystem changes and
independent Checker instances, shared references within a scan, no cross-scan
stale nodes/warning suppression, and cancellation without leaked state.

**Pinned full normalizer profile:** read-package-json **2.0.0** plus
normalize-package-data **2.0.0**, hosted-git-info **2.1.4**, readdir-scoped-modules
**1.0.0**, glob **5.0.3** matching/order profile, npm semver **5.5.0** grammar.
These are deliberately selected compatible transitive profiles, not a claim
that their ranges reconstruct an old installation (normalize-package-data 2.0.0
declared semver 2/3/4; this target consistently selects npm 5.5.0 behavior).

Port **all** observable read-json.js extras and normalize/fixer rules, not only
author/repository/license. Ordered raw parsing strips manifest BOM and supports
the `/**package ... **/` data fallback from index.js without evaluating it.
Extras: gypfile/install, server.js/start, scriptpath cleanup, AUTHORS contributors,
preferred README and readmeFilename, man/bin expansion, gitHead/ref reads and bin
reference warnings. Run extras in declared order (selected deterministic schedule),
then fixer order name/version/description/repository/modules/scripts/files/bin/man/
bugs/keywords/readme/homepage/dependencies/people/typos and `_id`. Preserve arbitrary
untouched fields/types/order. Optional declarations override dependencies;
author/contributor strings normalize name/email/url, repository shorthands use
**all** hosted templates (GitHub/Bitbucket/GitLab/gist), missing README sentinel
is `ERROR: No README data found!`. Preserve validation/warning/error branches.
Port complete fixer/description/typo/core-module and hosted URL/template data.
Glob support is scoped to **all patterns actually used by this profile**, with
glob 5.0.3 dot/directory/mark/nocase/order/symlink behavior, not a shell invocation
or a new generic glob product. Tests cover every extra/fixer and arbitrary custom
projection from its results. Bare JSON parsing or physical walking is insufficient.

**Stack disposition:** retain complete separately callable indexed aggregator,
not an out-of-scope cut. F-003 ports source `lib/stack.js` add/test/done behavior,
indexed result/error order and `finished >= total` callback timing, including
zero total and repeated completions. Expose typed Go callback equivalent through
facade; sequential semantics, no invented concurrency or integration into scan.
`Add(fn func([]Value)(Value,error))` returns a callback taking the original Value
arguments: truthy first argument occupies that index in sparse errors, finished
increments, fn runs with all arguments, result occupies the same index, then Test.
An fn terminal error stops before result assignment/Test, matching a thrown fn.
`Done(callback,data Value)` stores callback/data then immediately calls Test;
callback receives null if errors length is zero, otherwise sparse error array
(holes Undefined), ordered results and data. Do not add an exactly-once guard:
repeated completion/Test can invoke Done's callback repeatedly as source does.

## 4. Package Decisions

### Current documentation evidence and adopted modules

Context7 was actively resolved/queried for this revision on 2026-10-26, not
inherited from the old artifact. Resolved IDs and retrieved contracts:

| Evidence | Context7 library / documentation | Decision supported |
|---|---|---|
| C7-GO | `/golang/go/go1.26.7`, `/golang/go`, `/websites/go_dev_doc`; [module layout](https://go.dev/doc/modules/layout), [json](https://pkg.go.dev/encoding/json), [os](https://pkg.go.dev/os) | Mixed public library + cmd/internal layout; stdlib JSON token/escaping adapters, directory APIs, stable sort. Docs explicitly show os.ReadDir sorted and map JSON sorted; neither may determine source order |
| C7-SEM | `/masterminds/semver`; [README](https://github.com/Masterminds/semver/blob/v3.5.0/README.md), constraints reference | Caret/tilde/hyphen/wildcards/OR and prerelease support; extra !=/=>/=</comma grammar and prerelease policy differ from npm, require adapter |
| C7-TERM | `/golang/term`; [IsTerminal](https://pkg.go.dev/golang.org/x/term#IsTerminal) | FD-based portable detection; does not implement chalk styles/support policy |
| C7-CLI | `/alecthomas/kong`; Negatable and NoDefaultHelp docs | Kong handles negation/manual help but does not establish equivalent nopt unknown/cooked/abbreviation contract; do not adopt |
| C7-SPDX | `/git-pkgs/spdx`; Parse, Valid, Normalize, Satisfies docs | Parse normalizes `mit OR apache 2` to MIT OR Apache-2.0; Valid rejects Apache 2 but modern data/limits differ; Normalize has different transforms; Satisfies(expression,allowed []string) is not legacy two-expression ranges |
| C7-NPM | `/npm/cli` npm-ls/Arborist docs; resolver search also returned `/sanathkr/go-npm` | Logical graph overlays physical tree; go-npm distributes Go binaries, not a matching resolver. Modern Arborist is JS/different peer/link semantics, not adopted |

Context7 searches for treeify/chalk/debug equivalents returned the JS projects,
not a documented matching Go implementation. This is **not proof of absence**;
full static ports are chosen because exact selected rules are available and
the documented candidates do not remove the compatibility adapters.

| Chosen package | Reason / alternatives |
|---|---|
| Go stdlib context/errors/fmt/io/os/filepath/encoding/json/regexp/sort/testing/embed | Sufficient generic plumbing; explicit errors/context and small tests. Ordered/UTF-16/path adapters required. No testify or framework necessary |
| `github.com/Masterminds/semver/v3 v3.5.0` | Maintained comparison/range primitives behind npm adapter, not homemade suffix comparison; x/mod/semver lacks full npm ranges. Proxy metadata checked: version v3.5.0, commit 8b89c86cb53c57cfd5d07c13de12bc4d78954e99 |
| `golang.org/x/term v0.47.0`, transitive `golang.org/x/sys v0.49.0` | Official TTY probe rather than shell/character-device guesses. Read-only version go.mod verified go1.26.0 and x/sys pin |
| Internal complete selected-rule ports and embedded tables | Needed for nopt, logical normalization/resolution, classifier, SPDX correction/satisfaction, treeify, chalk/debug semantics. No downloaded code runs; target runtime remains pure Go |

Builder pins exact versions/go.sum; no `latest` at build/runtime. No encoding/csv
(would add escaping), Markdown package (would repair raw templates), Go SPDX SBOM
document framework (wrong contract), JS VM, npm/node subprocess or registry client.
Dependencies/data may be read over HTTP **statically** during implementation;
never install or execute source/JS. Builder records exact URLs, retrieved hashes,
attribution and licenses in BUILD.md and target notices; data is immutable and
embedded. Failed retrieval is an implementation blocker, not permission for a
tiny dictionary. No module/toolchain upgrade without a recorded architecture delta.

### npm semver adapter

Use Masterminds primitives behind `npmsemver`, with full npm 5.5.0 loose
valid/clean/range grammar. Normalize loose prefixes/spacing, parse comparator
sets, exact/inequality/partial/x/*/tilde/caret/hyphen/space-AND/`||`, empty range
as `*`. Gate Masterminds-only !=/=>/=</comma syntax by the selected npm grammar;
do not indiscriminately broaden acceptance. Each prerelease must be admitted by
a prerelease comparator on the **same major.minor.patch tuple in that OR set**,
not any prerelease anywhere in the constraint. Never toggle module-global
coercion settings. Tests include ^0.2.3, ~1.2.3, 1.2 - 1.4.5, 1.x, OR, metadata,
loose cleaning, invalid versions/ranges, prerelease tuple boundaries. Mismatches
annotate invalid/peerInvalid, not remove records; non-range tags/URLs bypass
range checking at resolver call sites. This is an adapter/full grammar obligation,
not a claim that Masterminds by itself is npm-compatible.

## Dependency Decisions

Every Analysis Source-Dependency Contract is evaluated below. “Faithful port”
means the **complete selected** algorithm/tables, not approximation on fixtures.
All examples are static documentation/source expectations, never executed captures.

| Source dependency | Relied-on behavior | Decision / Go library | Contract differences | Pinning example(s) |
|---|---|---|---|---|
| read-installed ~4.0.3 | Logical shared graph, annotations/depth/links/optional/peers | Faithful 4.0.3 port, internal/installed; C7-NPM comparison | Sequential listing order and per-scan state explicitly compatible, not historic async/global cache | root/foo/asdf/bar/baz shared references; all five I-producing cases; deep direct and cycle assertions |
| read-package-json + normalize-package-data + scoped readdir/hosted-git/glob | Complete arbitrary metadata normalization/extras | Faithful selected profiles above; no matching Go resolver found via C7-NPM | Selected 2.0.0/2.0.0/1.0.0/2.1.4/5.0.3 rules, deterministic extras; not historic lock | author `A <a@b> (https://x)` -> name/email/url; repository shorthand -> object URL; optional override; README sentinel/extras tests |
| semver declaration ^5.5.0 and resolver transitive semver | Loose range/clean/version compatibility | Adopt Masterminds v3.5.0 plus full npm adapter, C7-SEM | Grammar guards and prerelease tuple admission, legacy normalizer range difference disclosed | ^/~/*/hyphen/OR/prerelease cases above; mismatches mark invalid |
| nopt ^4.0.1 (+ abbrev/path expansion) | All 25 schema keys, grammar/presence/bookkeeping | Faithful 4.0.1 port, internal/args; reject Kong/flag based on C7-CLI | Native warning inspection compatible; no old unknown-next-token override | --blatzk=1000 -> number; --blatzk 1000 -> true + positional; --prod -> production; --json false; five parser cases |
| spdx-expression-parse ^3.0.0 | Strict parser/unchanged passthrough | Faithful 3.0.0 scanner/parser + full data below, internal/spdxcompat; C7-SPDX alternatives rejected | Modern Parse accepts informal Apache 2; Valid modern limits/data differ; no automatic normalization here | BSD-2-Clause valid; Apache 2 invalid; LGPL-2.1+ plus; AND tighter OR; WITH exceptions; original string retained |
| spdx-correct ^3.0.0 | Complete ordered corrections and identity partition | Faithful 3.0.0 full port; not git-pkgs Normalize | 22 transformations and ordered transpositions/last-resorts/upgrades, null vs error; modern Normalize different table/order/error | mit -> MIT; Apache 2 -> Apache-2.0; No idea what license -> null; GPL-2.0 -> GPL-2.0-only, hence identity=false |
| spdx-satisfies ^4.0.0 + compare/ranges | Two-expression recursive range/exception satisfaction | Faithful 4.0.0 + compare 1.0.0 + ranges 2.0.0 port | Modern allowed-list API is not this contract; preserve selected legacy suffix bug | All nine F-005 pairs, especially GPL-1.0+ vs GPL-2.0+ true; WITH mismatch false; AND example false |
| treeify ^1.1.0 | Ordered nested tree/arrays/null/functions/circulars/blank keys/LF | Faithful 1.1.0 port in render | Generic tree printer not equivalent; full helper functionality despite six structural cells | apples/gala then oranges/mandarin exact LF; M-array nested indices; ancestor-only circular marker |
| chalk ^2.4.1 | Global support independent of parsed color, styles/resets | Faithful used 2.4.1 rules in style + x/term | Detection/platform bytes historically compatible; supported application styles complete | enabled normal-key ANSI bytes; disabled pkg@1 deleted; scoped version lost; bold.red sentinels |
| debug ^3.1.0 | Namespace selectors/streams/env/inspection | Faithful selection/control port in diagnostic | Native inspection/date/duration layout compatible, no fake Node stack | DEBUG=*,-license-checker:log; scanning %s stdout; errors stderr before callback |
| mkdirp ^0.5.1 | Recursive dirs/umask/sync errors | Adopt os.MkdirAll(0777) | Unused first-created return omitted; native errors retain category/partial effects | empty export creates dir; existing dir no-op; parent file fails |
| Node fs/path/console/JSON/process + JS operations | Text vs binary, paths, ordering/coercion, console LF, terminal/callback | Adopt stdlib plus explicit value/path/ordered-JSON/diagnostic adapters | JS VM ABI not promised; typed terminal Go return for process.exit; no semantic failure collapse | UNKNOWN vs Undefined/null; 10-byte binary export; {}\n file vs {}\n\n stdout; fixed help/version statuses |

### Complete classifier and SPDX data provenance

F-004 ports **every** classifier branch/regex in its SPEC's “Complete classifier
rule table” and Analysis verbatim source: strict parse original passthrough;
remove **first LF only**; falsy -> `Undefined`; ordered ISC/MIT/BSD/BSD-Source-Code/
WTFPL text then token patterns, Apache, exact CC0, GPL/LGPL, Public Domain, URL
before SEE LICENSE IN, else **null**. Preserve JS ASCII word boundaries and
whitespace/case semantics with explicit adapters where Go RE2 differs; do not
blindly translate `\s`/`\b`/capture replacements. GPL version is everything up
to comma, append `.0` iff UTF-16 length exactly one, no trim/numeric restriction.
All recorded classifier values and one test per branch/order are mandatory;
`Apache 2` classifier null is distinct from correct('Apache 2') -> Apache-2.0.

Pin static source/data URLs using base `https://unpkg.com/`:

| Port/data | Exact version and files | Target responsibility |
|---|---|---|
| Parser | `spdx-expression-parse@3.0.0/{index.js,scan.js,parse.js}` | F-004 all scanner/parser rules and AST |
| Active/deprecated IDs | `spdx-license-ids@3.0.0/{index.json,deprecated.json}` | F-004 embed **entire** lists in data/; both accepted as selected parser does |
| Exceptions | `spdx-exceptions@2.1.0/index.json` | F-004 complete list, not a Bison-only subset |
| Correction | `spdx-correct@3.0.0/index.js` | F-005 complete ordered transforms/transpositions/last-resorts/GPL upgrades |
| Satisfaction | `spdx-satisfies@4.0.0/index.js` | F-005 full recursion and normalization quirks |
| Comparison/range families | `spdx-compare@1.0.0/index.js`, `spdx-ranges@2.0.0/index.json` | F-005 comparison using **complete** range/equivalence groups |
| Normalization | `read-installed@4.0.3/read-installed.js`, `read-package-json@2.0.0/read-json.js`, `normalize-package-data@2.0.0/lib/` | F-003 full selected static code profiles plus fixer/description/typo/warning data |
| Hosted/scoped/glob | `hosted-git-info@2.1.4/{index.js,git-host.js,git-host-info.js}`, `readdir-scoped-modules@1.0.0`, `glob@5.0.3` | F-003 selected host/template, scope inventory, actual normalizer-pattern semantics |
| Parser/style/log/tree | `nopt@4.0.1/lib/nopt.js`, `treeify@1.1.0/treeify.js`, `chalk@2.4.1`, `debug@3.1.0` | Corresponding slice full used rule profile; read only, never execute |

Actual spdx parser/correct/satisfies and normalizer package metadata and selected
algorithm sources were read over HTTP for this architecture revision. Parser
3.0.0 declares IDs ^3.0.0/exceptions ^2.1.0; satisfies 4.0.0 declares compare
^1.0.0/ranges ^2.0.0. Exact lower bounds above are **target selections**. Builder
hashes actual retrieved assets/rules, retains upstream notices and independently
checks complete-table counts/content. No runtime downloading or refresh-to-latest.

AST: `Expr{License,Exception string; Plus bool; Op; Left,Right *Expr}`. Parser
retains exact 3.0.0 scanner rules: ASCII-space handling, token order, identifiers,
DocumentRef/LicenseRef syntax, colon/plus adjacency, parentheses/AND-before-OR,
WITH exception lookup and complete consumption. Catch validation rejection only
inside classifier; invalid satisfaction operands propagate terminal errors.

Correction: full 3.0.0 order: nonstring/blank throws; strip one terminal plus,
trim; strict parse -> GPL upgrade; each of **22 independent** transformations;
ordered transpositions with validation/transforms; ordered substring last resorts
plus one-version families derived from the full selected active-ID table;
transposition+last-resort; otherwise null. Preserve duplicate transpositions,
first replacement semantics and exact case/order. No uppercase/dictionary shortcut.

Satisfaction: port full recursive operand handling (first AND both, OR either;
when only second compound, selected operand-swap recursion), exact exceptions,
atom equality, one-plus rank comparison, both-plus family compatibility.
Port compare/equivalence tables, never numeric-suffix guessing. Preserve 4.0.0's
`endsWith` predicate `indexOf(substring) === string.length - 1` and its GPL
normalization replacement behavior, **not** strings.HasSuffix modernization.
Unit assertions cover all F-005 pairs, both-plus families, exceptions, references,
deprecated IDs, nested operands, identity-correction partitions and `(  )` throws.
Passing nine examples alone does not establish complete engine functionality.

### nopt and native IO compatibility choices

Implement full selected nopt 4.0.1 schema/cooking/abbreviation/validation rules.
Known repeated scalar values take last valid value; repeated unknowns accumulate
in order according to nopt's unknown clean behavior. Ambiguous abbreviations
stay unknown, not an arbitrary known flag. Unknown without equals is true and
**never consumes adjacent operand**; equals allows numeric/true/false/null
coercion. Preserve repeated no- toggles, terminator, aliases, original/cooked/remain,
known Boolean false, string/path distinctions and HOME expansion. Invalid known
values warn/remove at parser timing. The unusual `customFormat:{}` schema is
not JSON decoding: selected nopt validation warns/drops unsupported CLI values;
typed callable values/customPath remain fully supported. Detailed malformed
warning bytes remain compatible. The legacy architecture's opposite unknown
adjacent-value override is explicitly rejected by current F-002.

`fileio.OS` implements only consumer-required ReadFile/Lstat/Stat/ReadDirNames/
Realpath/MkdirAll/WriteFile. ReadDirNames uses open File.ReadDir(-1) order, not
sorted os.ReadDir; tests inject listings. Nodepath adapts basename/extname/join/
dirname/resolve/relative for POSIX (same-path relative `''`, not Go `'.'`), resolves
relative IO against snapshotted cwd, never chdir. Dir mode 0777, files 0666, umask
applies; truncate/overwrite, no atomic rename/rollback. Exists follows stat and
returns false on failure; candidate lstat excludes symlinks. Export stat/read
follows links and copies original bytes; relative file is **cwd**, not scan root.
Unsanitized keys including scoped paths and `..` retain source join behavior;
tests must confine escapes to a disposable sandbox. No unapproved hardening.

Style preserves independent parsed Color and global Support/Enabled/Level.
Support is false or ordered support object with level/hasBasic/has256/has16m;
defaults uses exact injected value, not just bool. Detection includes current
argv, FORCE_COLOR, TERM, TTY/platform; port used chalk/support rules. Implement
blue/dim/green/bold.red plus nested reset/newline behavior; no blanket ANSI strip.
Debug supports comma/space selectors, wildcard, overriding exclusions, formatting,
TTY color/elapsed vs non-TTY date, injected clock and DEBUG_* inspection controls.
Generic DEBUG_* values map into an inspection-options bag; named depth/colors/
showHidden/hideDate change inspection/presentation. Error fields/cause/operation/
path remain available; native inspection/stack bytes are compatible, not invented
Node stack frames. Report stdout may legitimately contain debug log output.

## Composition Root

### Entrypoint and concrete constructor order

`target/cmd/license-checker/main.go` declares `package main` and `func main()`:
snapshot Environment/TTY/clock, construct context and production App, call Run,
cleanup, then os.Exit(status). No business logic in main. Native Go os.Args has
one prefix: adapter builds `[os.Args[0], "license-checker"] + os.Args[1:]` before
nopt's two-prefix helper boundary. Do not drop two user arguments.

F-001 owns `target/internal/cli/production.go`, `NewProduction(env) *App`, ordered:

1. `fs := fileio.OS{CWD:env.CWD}`; `versions := npmsemver.New()`;
   `spdx := spdxcompat.New(spdxcompat.BaselineData())` (immutable complete data).
2. `styler := style.New(style.Detect(env))`;
   `logger := diagnostic.New(diagnostic.ConfigFrom(env,styler))`.
3. `loader := config.New(fs)`; `projector := config.Projector{}`;
   `classifier := derive.NewClassifier(spdx)`;
   `deriver := derive.New(fs,classifier,projector,styler)`.
4. `manifest := installed.NewNormalizer(fs,config.DecodeJSON,versions)`;
   `resolver := installed.New(fs,manifest,versions)`;
   `selector := policy.New(spdx,logger)`;
   `scanner := scan.New(resolver,deriver,selector,loader,logger)`.
5. `parser := args.New(args.Context{CWD:env.CWD,Argv:env.Argv,
   Home:env.Env["HOME"],ColorSupport:styler.Support(),Warnings:env.Stderr})`;
   `renderer := render.New(styler)`;
   `output := deliver.New(fs,env.Stdout,logger,env.CWD)`;
   return `cli.New(parser,scanner,selector,renderer,output,logger,env)`.

Root `licensechecker.New(env)` (F-003) uses the same component construction recipe
for callable APIs, **without CLI dispatch or defaults**. It must not import cli
or run a scan at construction. Immutable data may be shared; mutable resolution,
selection and formatting state is per invocation. Interfaces in the stage table
allow tests to inject resolver errors/graphs and stage-failure spies.

### Ordered concrete execution stages

Mirrors [Analysis End-to-End Pipeline](ANALYSIS.md#end-to-end-pipeline):

1. **F-002 args.Parser** Raw -> clean -> Defaults **once**; F-001 cli.App help
   truthy -> exact manual stderr/status 0; else version -> `25.0.1\n` stderr/**1**.
2. **F-005 selector.Preflight / F-008 logger** CLI conflict first then comma
   warning; no scan on conflict, warning continues. Callable Scan bypasses this.
3. **F-003 scan.Scanner** debug scanning payload first; **F-009 loader** truthy
   customPath replaces caller options.customFormat with data **or ErrorValue**;
   **F-005 PreparePolicies** onlyAllow then failOn priority, split/trim semicolons.
4. **F-003 resolver** logical normalization/resolution; keep pending resolver
   error even with usable graph. Flatten current-first using **F-004 deriver /
   F-009 projector**, actual files/README mutation before children, then invalid
   identity deletion. BasePath = root.path only if relativeLicensePath truthy;
   OriginalArgs = original scan options. Do not return early just on resolver err.
5. **F-005 PrepareExclude** immediately **after flatten**, before lexical sort,
   final normalization/onlyunknown/empty check, including zero records. Exact
   unusual JS regex; no matches -> terminal Type-category failure on null.map;
   no callback or empty-error creation. This fixes the stale legacy early-tokenizer
   wiring; it must not be moved before resolution or deferred to exclusion.
6. **F-003 sorted loop** JS key sort; for each **F-004 NormalizeRecord** private,
   falsy, unknown-star pass immediately followed by **F-005 KeepUnknown**. Empty
   resulting set replaces pending input error with `No packages found in this path..`.
7. **F-005 ApplyRestrictions / Enforce** partition prepared exclusions by
   correction identity (BSD transform first), SPDX exclude, whitelist, blacklist
   rebuilt from license-filtered (not whitelist), private removal, then policy.
   UNKNOWN early insertion is not undone by another matched array member.
   No empty-after-filter error; partition/parse failures are terminal even empty.
8. **F-008 logger.DebugError** on surviving pending error **before** ScanResult
   completion. CLI CallbackErr prints `Found error\n` then inspection and continues;
   terminal errors/policy never produce a completed callback or enter rendering.
9. **F-006 renderer.Format** key mutation eligibility Color && !Out &&
   !(CSV||JSON||Markdown); snapshot keys, split '@', assign then **unconditionally
   delete original**, preserving same-key deletion/scoped truncation/collisions.
   Mode priority JSON > CSV > Markdown > Summary > Tree. Format even with Files.
10. **F-007 output.Deliver** Files > Out > stdout. Export post-color keys/raw bytes;
    out raw formatted bytes; stdout formatted + exactly one LF. Stop on sync IO
    failure, no rollback; missing-export warning continues. Successful continuation
    returns 0 despite CallbackErr. No business process exit outside main.

No generic “selector.Apply” may collapse stages 5–7 or move normalization out of
its per-record loop. Fatal tests must instrument this order, not just match final
records. parseJson error-as-value must survive until actual property/file behavior.

### All 25 flags: carrier-to-stage propagation

F-002 produces `CLIInputs{Options ParseOptions; Help,Version Value;
Scan ScanOptions; Render RenderOptions; Delivery DeliveryOptions}` views. Scan
retains **the full bag**, including renderer flags. After Scan, CLI refreshes
Render.CustomFormat from `ScanResult.CustomFormat` (also mutated options), not a
stale pre-scan snapshot. Capitalized view fields below correspond to exact source
keys; no Go zero-value collapse of omission/false/null.

| # | Input | Exact carrier and consuming stage |
|---|---|---|
| 1 | production | Scan.Values.production -> Resolve.Dev=false if truthy; flatten production prune |
| 2 | development | Scan.Values.development -> Resolve.Dev=false if truthy; flatten development prune, both can apply |
| 3 | json | Render.JSON + full original bag; args structured color override; JSON first mode |
| 4 | csv | Render.CSV + Derive.OriginalArgs.csv; structured color override and **derivation** text sanitation branch |
| 5 | csvComponentPrefix | Render.CSVComponentPrefix; CSV truthy component header/value only |
| 6 | markdown | Render.Markdown + original bag; structured color override, third mode |
| 7 | out | Delivery.Out + Render.Out; typed cwd path; suppress key mutation even when files wins |
| 8 | unknown | Scan.Values.unknown -> Derive.Unknown dependencyPath and final NormalizeRecord unknown-star |
| 9 | onlyunknown | Scan.Values.onlyunknown -> Policy.OnlyUnknown / KeepUnknown in sorted loop before empty check |
| 10 | version / -v | CLIInputs.Version -> early cli stderr/status 1, after help |
| 11 | color / --no-color | Scan.Values.color -> Derive.Color/final sentinels; Render.Color -> key eligibility; **not** global style state |
| 12 | start | Scan.Values.start -> Resolve.Start unchanged String; args start||cwd fallback only |
| 13 | help / -h | CLIInputs.Help -> first early cli branch stderr/status 0 |
| 14 | relativeLicensePath | Scan.Values.relativeLicensePath -> Derive.BasePath=root.path; licenseFile/NOTICE only |
| 15 | exclude | Scan.Values.exclude -> Policy.Exclude -> PrepareExclude after flatten, later BSD/correction/satisfaction |
| 16 | customPath | Scan.Values.customPath typed cwd path -> loader.Load before resolver; replaces caller format |
| 17 | customFormat | Scan.Values.customFormat -> Derive.CustomFormat/include/project and refreshed Render.CustomFormat; arbitrary typed bag/ErrorValue |
| 18 | files | Delivery.Files typed cwd path -> export after formatting; beats Out; **does not suppress coloring** |
| 19 | summary | Render.Summary -> aggregation/tree; no args color override or key suppression |
| 20 | failOn | Scan.Values.failOn -> CLI preflight + PreparePolicies/Policy.FailOn strict whole-value membership |
| 21 | onlyAllow | Scan.Values.onlyAllow -> CLI preflight + PreparePolicies/Policy.OnlyAllow substring/member any-match |
| 22 | direct | Scan.Values.direct -> Resolve.Depth **Value unchanged**; CLI Defaults truthy -> number 0 else Infinity; callable boolean -> nonnumber fallback Infinity |
| 23 | packages | Scan.Values.packages -> Policy.Packages split ';' exact/no trim |
| 24 | excludePackages | Scan.Values.excludePackages -> Policy.ExcludePackages new object from filtered, replacing whitelist |
| 25 | excludePrivatePackages | Scan.Values.excludePrivatePackages -> Policy.ExcludePrivatePackages truthy private deletion before policy |

| Other input | Carrier and consumer |
|---|---|
| Abbreviations/negations/repeats/unknowns/--/positionals | args Raw Values/Cooked/Original/Remain; Has uses current cooked; clean removes bookkeeping only. Unknowns survive bag with no invented application effect; no consumed positional/subcommand/stdin |
| CWD | Environment -> defaults/start, typed path resolution, native relative IO and export, never replaced by scan root |
| HOME | args.Context.Home -> typed path ~/ expansion; start is not path-typed |
| TTY, TERM, FORCE_COLOR, current argv color switches | style.Detect -> Support/Enabled/Level; independent of structured parsed color override |
| DEBUG | diagnostic.Config selector; log namespace stdout/error namespace stderr |
| DEBUG_HIDE_DATE, DEBUG_COLORS, DEBUG_DEPTH, DEBUG_SHOW_HIDDEN, generic DEBUG_* | diagnostic inspection-options/control bag; date/color/depth/hidden and generic inspect effects; no app rc file |
| Config-file arbitrary keys/default values | config.DecodeJSON/Projector -> ordered derivation/defaults, renderer columns even when false |

### Acceptance references and original-option seams

[Analysis Golden Output Snippets](ANALYSIS.md#golden-output-snippets-and-matrix)
G-002..006 and [recorded provenance](fixtures/recorded/PROVENANCE.md) pin fragments
only; G-001 is historical README illustration, not current order or full stream.
The authoritative complete selected report baseline is the current source-derived
manifest: **37 cases, 179 byte cells** (33 tree, 37 JSON, 37 CSV, 37 Markdown,
35 summary), **537 report/stdout/stderr files**, status 0 at successful render seam.
Enumerate actual manifest files, **not** a fabricated 37x5 path product.

The **six unlisted structural cells** are retained functionality:

| Cell | Required assertion |
|---|---|
| M-missing-fields/tree | sole foo node, no invented children |
| M-array/tree | dual@1 -> licenses -> ordered indices 0: MIT, 1: ISC, not flattening |
| M-quotes-newlines/tree | licenses MIT before description, retain quote and embedded LF |
| M-quotes-newlines/summary | exactly MIT count 1, no description group |
| M-sanitized-text/tree | licenses MIT before licenseText `'A' B C`, no re-derivation |
| M-sanitized-text/summary | exactly MIT count 1, no text group |

Each structural cell also asserts per-line LF and stdout=formatted+one LF;
additional F-006 nested/function/null/blank/circular/prototype/surrogate/ANSI
assertions supplement rather than replace the 179 byte cells.

Acceptance must test **producers**, not just feed expected records to renderers:

- F-004/F-009: P-001..013 plus P-001-unknown/P-011-csv actual normalized-node/file
  derivation -> complete ordered maps + named pre-final/README assertions -> every
  listed mode. Fresh directories even when empty. These are **not** raw manifests.
- Original `_args` is fixed **before** rendering: P-011 noncsv retains CR/LF even
  when later rendered CSV; actual CSV scan uses P-011-csv sanitized bytes. Direct
  Derive nil OriginalArgs also sanitizes. Renderer selection never changes scan
  derivation inputs retrospectively.
- F-003: installed/basic -> actual resolver/normalizer/traversal -> all five
  I-case ordered maps -> 25 integrated mode cells. Separately test hoist/share/
  cycles/links/optional/peer/unmet/deep depth/invalid identity and normalization
  extras; minimal fixture is not the whole resolver.
- F-005: seven selection M cases from selection-input-records/options -> actual
  selected ordered map -> five modes; additionally full SPDX/tokenizer/failure
  order, arrays/policy/blacklist semantics. Renderer-only tests do not count.
- F-002 parser manifest's five typed cases plus all schema/helper/nopt assertions;
  color manifest exact normal-key/disabled-global values plus structural styling.
- F-001/F-005/F-007/F-008: six independent diagnostics manifests exact streams/
  status at each declared seam. Their injected policy/export records do not prove
  resolver parsing; CLI invocation integration and debug/callback/fatal assertions
  are additional. Report empty stderr files are not failure-case oracles.
- F-007 exports manifest exact scoped binary 10 bytes `22 72 61 77 22 0D 0A 00 FF 0A`,
  files-over-out and missing warning, plus cwd mismatch, empty/missing/dangling/
  directory/partial error/unsafe-name sandbox assertions. Across five modes test
  no destination/out/files/both; render failure prevents all delivery side effects.

Test harness reads immutable fixtures outside target (`../../../specs/...` from
test/integration, resolved relative to test source/repo, not arbitrary cwd), checks
original hashes/lengths first, substitutes **only** documented `<ROOT>`, `<CASE>`,
`<DEST>`, `<IGNORED>` in inputs and expected copies, then compares bytes. Hashes
apply before substitution. Never trim, reorder fields, normalize CR/LF, strip ANSI
or regenerate expectations from target output. No source execution/install or
automated live differential; final maintainer live comparison remains manual and
out-of-flow, not a phase gate.

## 5. Implementation Order

Practical dependency order for nine independent Planners; this is architecture
guidance, not a PLAN.md/TASKS.md replacement:

0. F-001 early module bootstrap: sole writer initializes go.mod/go.sum and exact
   §4 pins before any foundation build; no dependency on final CLI/callable work.
1. F-002 shared Value/Object/JSString/options/environment foundation and F-008
   error/event definitions. Integration owner F-001 agrees the contracts above;
   establish test fixture reader/integrity checks without changing expectations.
   After model release, F-007/F-006 publish consumer option declarations for
   F-002's late CLIInputs projection; no delivery implementation prerequisite.
2. F-009 ordered decoder/include/project/load; F-003 IO/path/graph/result and
   npm adapter; F-004 complete SPDX data/parser and classifier; F-008 diagnostic
   sink/debug; F-006 styler may proceed on stable foundation interfaces.
3. F-003 **full normalizer/resolver** with structural graph tests; F-004 actual
   derivation/finalization and P-producing assertions with F-009; F-005 full
   correction/satisfaction, tokenizer/selection/policy on F-004 parser/data.
   F-002 completes parser grammar and all five typed cases. Retain Stack separately.
4. F-006 ordered encoder/tree/summary/CSV/Markdown/color; test 179 byte cells and
   six structural cells from supplied records. F-007 destinations/export and
   binary/partial-side-effect tests can proceed on the same ordered model.
5. F-003 coordinator/facade composes timed selection seams and actual producing
   stage tests (I/P/M). F-001 wires concrete App/main; refreshed effective format,
   original-option propagation, diagnostic statuses and renderer-before-delivery.
6. F-001 integration tests cover all flags and combined precedence; F-008 covers
   debug/error-with-data/fatal order; all slice owners record technical BUILD
   evidence. Run build/test/race/vet on target, audit declared compatible cells
   against coverage.json. A fixture seam pass cannot substitute another producer.

Planners may parallelize only packages with settled interfaces and distinct files.
Do not let parallel Builders create competing Value, Options, logger, SPDX data,
normalizer or coordinator definitions. Deep profile ports are first-class work,
not “helpers later” or fixture-specific switch statements.

## 6. Risks

| Risk | Required control |
|---|---|
| Missing historical execution/provenance | Every claim remains static-compat-v1, no byte-parity guarantee or inherited PASS; never label fixtures authenticated |
| Full resolver/normalizer port cost | Budget every F-003 table/extra/fixer; raw-manifest/physical-only shortcuts are architectural defects |
| SPDX breadth/data licensing | Embed complete pinned IDs/deprecated/exceptions/ranges; full correction/satisfaction; hashes/attribution/notices; no tiny/common-license table |
| Semver subtle differences | npm grammar/prerelease guards around Masterminds, no global switches, table/fuzz tests |
| Ordered dynamic model complexity | One owner, shared UTF-16/undefined/coercion/prototype contracts; no map-based renderer or scalar-license assumptions |
| Async/shared-state departure | Sequential input-order processing, deterministic extras, per-scan riSeen/warnings explicitly compatible; repeat-scan and reference tests |
| Wrong failure sequencing | Exclude preparation after flatten/before sorted loop; empty before exclusions; debug before callback; typed terminal policy; no catch-all callback recovery |
| Callable process exit mapping | Terminal PolicyExit emits once and bypasses completion; embedding process not killed; main returns exact explicit status 1 |
| Color mutation/data loss | Preserve same-key delete, scoped truncation, collisions, independent global support/parsed color and upstream sentinels |
| IO security quirks | Preserve unsanitized paths/cwd reads/no rollback; sandbox tests; any hardening requires separate explicit approval |
| Fixture authoring limits | 179 exact byte cells + six structural, not 185 byte cells; producer tests and coverage limitations mandatory; no regenerate-to-pass |
| Staged deletion/user ownership | No restore of legacy target; only this architecture is stage-owned output |

### Conformance Matrix

All [SPECS.md mode/flag rows](SPECS.md#conformance-matrix) and all 25 propagation
rows above remain **compatible** historically. Exact fixture equality is a test
obligation within that classification, not a historical `identical` promotion.

| Surface / explicit choice | Classification / evidence |
|---|---|
| Tree/JSON/CSV/Markdown/summary and every flag | compatible; 179 committed byte cells, six structural cells and producing assertions as specified |
| CLI/help/version/policies/export fixed outputs | compatible historically; exact independent fixture bytes/status and literals required |
| Complete graph/normalizer/SPDX profile | compatible; full selected static algorithms/tables and structural tests, historical transitive identity unknown |
| Summary ties, sequential directory/extras order | compatible selected stable-first-appearance/listing profile; not historic async/Node sort identity |
| Repeated-scan riSeen/warning state | compatible explicit per-scan lifetime instead of module-global retention; repeated calls tested |
| Stack helper | compatible retained full ancillary callable helper; no runtime scan dependency, not silently excluded |
| Go callable API and terminal process-exit mapping | compatible conceptual interface, no Node ABI; terminal return/no callback rather than killing embedding host |
| JS ordering/coercion/prototype/UTF-16/JSON/tree/color/debug/native errors | compatible complete specified observable contracts; structural/type/order/fields tests for non-byte cells; runtime bytes unproven |
| Authenticated historical byte identity | unproven/explicitly waived, never an in-flow claim |
| Installation/network/maintenance, live source execution by agents | out-of-scope/prohibited as already agreed; manual maintainer release differential separate |

No feature is cut because a fixture is absent. This document records architecture
decisions only; it asserts no target implementation, passing target tests, phase
gate or recovered source-output authentication.
