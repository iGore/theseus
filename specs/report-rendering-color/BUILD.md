# F006 Current Audit Evidence — 2026-10-27

This current section supersedes earlier integration blockers below. Static-compat-v1
only; no historical authentication, source execution or overall completion claim.

## 1. Implementation Scope

Actual render/style code, consumer contracts, root helpers and CLI/delivery joins
were inspected. No rendering behavior change was needed. T004's existing real
value_contract_test.go covers presence/null/undefined, canonical integer ordering,
slot mutations, boxed OwnKeys/truthiness/coercion and inherited ordinary properties.
F004 now also verifies real shared-style sentinel enablement, not only a spy.

## 2. Build Steps / 3. Test Evidence

Inspect every FR and pending consumer/integration task; re-run all packages with
uncached tests and race detector, vet and executable build; audit producer joins
and reconcile only supported checklist entries. Exact commands/pins/toolchain are
in F001 current BUILD; all listed final checks pass.

FR001/007 mode/color dispatch: TestKeyMutation, TestCollisionAndOutEligibility,
CLI mode-priority/export-color tests. FR002/006 model and JSON: TestOrderedJSON,
TestModelConsumerContract, custom/structural suites. FR003/004: TestCustomHelpers,
recorded G002–006 fragments, component/custom manifest rows. FR005: TestTreeIdentity,
TestSummaryOrdinaryObjects, nested/function/blank/circular and six structural cells.
FR008: full style/detect suites and real sentinel test. FR009/010: TestEmptyBoundaries,
manifest/delivery pairs and complete immutable-integrity checks.

## 3a. Golden-Output Parity Evidence

| Mode/flags | Fixture coverage | Outcome |
|---|---|---|
| tree | 33 listed cells | identical report/stdout/stderr bytes |
| json | 37 listed cells | identical bytes |
| csv, customFormat, csvComponentPrefix | 37 listed cells | identical bytes |
| markdown, customFormat | 37 listed cells | identical bytes |
| summary | 35 listed cells | identical bytes |
| six unlisted tree/summary cells | TestSixStructuralCells, LF/stdout wrapper assertions | compatible structural; not new goldens |
| selected color values | TestColorManifest | identical selected values; scoped/detection/reset structural |

TestManifest179 and integration callable matrix assert 179 cells/537 files; P
records are actually produced for 75 cells, selection maps for 35 cells in the new
selection test, installed input for 25 executable cells. Remaining render-only
M rows stay labeled as such. Fixed P-011/P-011-csv inputs retain distinct original
derivation semantics across modes. Normalization: documented `<ROOT>`/`<CASE>`
path-copy substitutions only after original report hashes/lengths; no trimming,
field sorting, CR/LF rewriting or ANSI stripping. Actual export still formats first.

## 4. Residual Risks / 5. Traceability

No remaining F006 execution/handoff items. Runtime/platform/summary-tie/style
limits remain compatible per architecture. F003's independent raw-envelope/full
selected profile audit is now implemented and tested, not inferred from renderer
fixtures. F001's final BUILD records all-nine validation and pending commit/
independent verification. T004 maps to the existing
consumer contract test; T033 to current matrix, owner integration and checklists.
Prior exact MIT port attribution/hashes in THIRD_PARTY_NOTICES_F006 are retained.

---
## Archived implementation checkpoints (not current status)

# F006 Build — report rendering and color

**Current (2026-10-27):** see appended “Callable / producing integration checkpoint”.
Receiver helpers and actual executable/delivery integration pass; earlier missing
integration statements are historical. T004/T033 audit gates remain unchecked.

Date: 2026-10-27. **Leaf implemented; executable/delivery integration NOT complete.**
Profile: static-compat-v1, approved source-derived compatibility expectations,
not authenticated historical captures. No source installation/execution, fixture
regeneration, git/index changes or delegation occurred.

## 1. Implementation Scope

- `target/internal/render/{options,render,json,csv,markdown,tree,summary}.go`:
  five modes, UTF-16-aware ordered JSON (including opaque lone-surrogate keys via
  `model.KeyJSString`), custom-field boxing/coercion, literal nonescaping templates,
  tree identity traversal, ordinary-object summary counts, destructive key coloring.
- `target/internal/style/{style,detect}.go`: injected support profile, blue/dim/
  green/bold.red, composition/reset/newline handling, simple-Windows profile and
  supports-color 5.5.0 selected detection. x/term is only exposed for FD probing.
- `target/rendering.go`: package-level callable `AsTree`, `AsSummary`, `AsCSV`,
  `AsMarkdown`, `Print`; no defaults, scanning, coloring or delivery. Print detects
  short writes and adds exactly one console LF.
- Adjacent render/style tests, root `rendering_test.go`, and
  `target/test/integration/rendering_test.go` cover concrete F009 loaded-format /
  shared-style consumer seams. They do not stand in for a CLI or actual delivery.
- `target/THIRD_PARTY_NOTICES_F006`: disjoint legal attribution/hash file; no
  competing edits to peers' notice files or shared architecture.
- FR-001–010 have leaf implementations and acceptance tests. Late lifecycle
  assertions remain with F001/F007. No CLI entrypoint was created: F001 exclusively
  owns `target/cmd/license-checker/main.go`; this slice cannot be declared complete
  while that executable integration is absent.

### Published owner handoffs

```go
render.RenderOptions struct {
    JSON, CSV, Markdown, Summary, Color, Out model.Value
    CustomFormat, CSVComponentPrefix model.Value
}
render.New(styler).Format(*model.Object, render.RenderOptions) (string, error)
// Styler: Blue(string) string; Dim(string) string; Green(string) string
render.EncodeJSON(model.Value, indent string) (string, error)
render.AsTree(*model.Object) (string, error)
render.Tree(model.Value) (string, error)
render.AsSummary(*model.Object) (string, error)
render.AsCSV(*model.Object, format, prefix model.Value) (string, error)
render.AsMarkdown(*model.Object, format model.Value) (string, error)

style.New(style.Detect(model.Environment)) *style.Styler
style.Profile{Enabled bool; Level int; Platform, Term string}
// Styler: Support() model.Value; Enabled() bool; Level() int
// Blue / Dim / Green / BoldRed(string) string
// Apply([]string, ...string) string
style.DetectPlatform(env, platform, windowsRelease) style.Profile
style.IsTerminal(fd int) bool
```

F002 can project its late `args.Inputs` into RenderOptions immediately. Files is
intentionally absent. F001 must refresh CustomFormat from ScanResult, format
before delivery even for Files, and pass the same mutated records to F007.
F004's existing `BoldRed(string) string` consumer is satisfied directly. F008's
Support consumer also matches. Root helpers are package-level until F003 owns
Checker construction; no checker.go or peer production file was edited.

F009's **actual published** decoder is `internal/orderedjson.DecodeJSON`, also
exported by `internal/customformat`; tests use it, not an invented config reader.

## 2. Build Steps

1. Read SPEC/PLAN/TASKS and complete shared architecture/model/API contracts.
   Published options carrier first; added manifest and six structural tests before
   renderer production implementations. Initial test run failed on the illustrative
   missing `internal/config`; corrected the consumer import to actual F009 API.
2. Implemented ordered JSON, helpers/tree/summary, CLI formatting and mutation;
   immutable manifest runner then passed every existing report cell.
3. Added shared styles/detection, exact color manifest comparisons and supplementary
   value/identity/boxing/prototype/escaping/fragment tests, public writer tests,
   loaded-format integration seam and bounded fuzz properties.
4. Read selected dependency code/licenses over static HTTPS only; recorded hashes
   and attribution. Updated PLAN/TASKS without claiming missing CLI work completed.

Context7: actively resolved Go `/golang/go`, queried `/golang/go/go1.26.7` on
io.Writer/short-write/error contracts. Response exposed API/spec signatures but
not a matching ordered JSON implementation; no stdlib JSON-default parity inferred.
Ordered encoder explicitly adapts strings, keys, numbers and identity as specified.

## 3. Test Evidence

Actual preinstalled toolchain: **go1.27.3 darwin/arm64**; module remains
`go 1.26.0` with F001-owned pins unchanged. No toolchain installation/upgrade.

Commands run from `target/`:

| Command | Observed result |
|---|---|
| `gofmt -w internal/render internal/style rendering.go rendering_test.go test/integration/rendering_test.go` | completed |
| `go test ./internal/render ./internal/style` | PASS |
| `go test ./...` | PASS, including root and loaded-format integration seam |
| `go test -race ./...` | PASS |
| `go vet ./...` | PASS, no diagnostics |
| `go build ./...` | PASS, existing packages only |
| `go build ./cmd/license-checker` | **FAIL**: directory not found; F001 handoff, not a library success relabelled CLI success |
| `go test ./internal/render -run '^$' -fuzz '^FuzzJSONRoundtrip$' -fuzztime=2s` | PASS; 318,437 executions |
| `go test ./internal/render -run '^$' -fuzz '^FuzzUTF16Keys$' -fuzztime=2s` | PASS; 744,489 executions |
| `go test ./internal/render -run '^$' -fuzz '^FuzzReferenceGraphs$' -fuzztime=2s` | PASS; 131,681 executions |
| `go test ./internal/render -run 'TestManifest179\|TestSixStructuralCells\|TestColorManifest' -v` | PASS; 179 byte cells, six structural cells, three separate color cases |

Supplementary tests cover exact G-002–006 literals; G-001 remains historical
illustration only. JSON tests cover integer enumeration, controls/ESC, literal
HTML/U+2028/U+2029, surrogate pair/isolated units and keys, undefined/functions,
nonfinite/negative-zero/exponent numbers, cycles/shared identity and ErrorValue
own properties. Tree tests retain null/blank/function display and ancestor-only
cycles (functions are not descended into, matching selected treeify typeof rule).
Summary tests retain stable ties, array keys, inherited NaN and __proto__ omission.
Color tests include snapshot collisions, disabled deletion, scoped truncation,
missing versions, Out/structured-mode suppression and preserved sentinel ANSI.

### 3a. Golden-Output Parity Evidence

Authoritative immutable fixtures remain under `specs/fixtures/source-derived/`.
They preexist this implementation and are source-derived, **not authenticated
source streams or target-generated goldens**. `TestManifest179` enumerates actual
manifest file entries, checks original byte lengths/SHA256, decodes ordered input
using F009 and compares report/stdout bytes with `bytes.Equal`; listed stderr is
empty and listed status is 0 at the successful **render seam**. No target binary
is available yet; binary-level validation is explicitly pending F001.

**Normalization allowlist (one entry only):** replace literal `<ROOT>` in copied
input/expected buffers with a fresh absolute POSIX `t.TempDir()` path. Original
hashes are checked before substitution. No trim, line normalization, field sort,
HTML escaping, ANSI removal or target-output rewriting is allowed.

All paths in this table are relative to `specs/fixtures/source-derived/`.
For each case ID below, byte cells assert exactly
`cases/<ID>/expected/<mode>.{report,stdout,stderr}`. `all` means tree/json/csv/
markdown/summary; it does not fabricate files for limited rows. Outcome for each
listed cell: **identical to its immutable static fixture**; historical conformance
remains **compatible**, as SPEC Conformance Matrix/U-APP require.

| Cases / fixed input flag context | Byte modes / fixture mapping | Count |
|---|---|---:|
| P-001, P-002, P-003, P-004 | all, per-ID paths above | 20 |
| P-005, P-006, P-007, P-008, P-009 (custom projections) | all, per-ID | 25 |
| P-010, P-011, P-012, P-013 | all, per-ID | 20 |
| P-001-unknown (unknown) | all, per-ID | 5 |
| P-011-csv (original derivation csv) | all, per-ID | 5 |
| M-base | all, per-ID | 5 |
| M-unknown (unknown) | all, per-ID | 5 |
| M-onlyunknown (onlyunknown) | all, per-ID | 5 |
| M-private-filter (excludePrivatePackages) | all, per-ID | 5 |
| M-whitelist (packages) | all, per-ID | 5 |
| M-blacklist-replaces (packages/excludePackages) | all, per-ID | 5 |
| M-exclude (exclude) | all, per-ID | 5 |
| M-relative (relativeLicensePath) | all, per-ID | 5 |
| M-custom-false (customFormat/customPath) | all, per-ID | 5 |
| M-component-default (csvComponentPrefix) | all, per-ID | 5 |
| M-component-custom (csvComponentPrefix/customFormat) | all, per-ID | 5 |
| M-missing-fields | json/csv/markdown/summary, per-ID | 4 |
| M-array | json/csv/markdown/summary, per-ID | 4 |
| M-quotes-newlines (customFormat) | json/csv/markdown, per-ID | 3 |
| M-empty-after-filter | all, per-ID | 5 |
| M-sanitized-text | json/csv/markdown, per-ID | 3 |
| M-classifier-sentinels | all, per-ID | 5 |
| I-all (start), I-production, I-development, I-both, I-direct | all, per-ID | 25 |
| **Total: 37 cases** | **tree 33, JSON 37, CSV 37, Markdown 37, summary 35** | **179** |

Each byte cell includes .report and .stdout equality plus listed empty .stderr;
there are 537 integrity-checked channel files. The cases' fixed original options
and optional custom formats are loaded unchanged except declared root replacement;
only mode-selection fields change for each rendering-seam cell. P-011 retains
its original unsanitized CR/LF even when rendered CSV; P-011-csv independently
retains the sanitized original-CSV derivation. Passing these cells proves neither
F004 derivation nor scanner/filter/graph correctness.

The six unlisted cells are separate **compatible structural** assertions in
`TestSixStructuralCells`, never new byte fixtures:

| Cell | Structure checked | Outcome |
|---|---|---|
| M-missing-fields/tree | sole foo, no invented children | compatible/pass |
| M-array/tree | dual@1/licenses/0: MIT/1: ISC, ordered nested indices | compatible/pass |
| M-quotes-newlines/tree | a@1, licenses before literal quote/LF description | compatible/pass |
| M-quotes-newlines/summary | sole MIT count 1 | compatible/pass |
| M-sanitized-text/tree | text@1, licenses before supplied `'A' B C` text | compatible/pass |
| M-sanitized-text/summary | sole MIT count 1 | compatible/pass |

Additional flags: JSON > CSV > Markdown > Summary > Tree priority and empty/helper/
formatted newlines are table-tested. Out key-suppression and raw/stdout formula
are seam-tested, not actual F007 IO. Color's `color/manifest.json` disabled and
normal-key expected records are compared exactly through ordered encoding; scoped
segments/version loss and terminal detection are compatible structural tests.
Files/no-destination/actual export destinations await the F001/F007 executable.
No complete ANSI historical stream identity is claimed.

## 4. Residual Risks and Open Owner Handoffs

- **F001/F002/F007:** late args.Inputs projection, production shared-styler wiring,
  ScanResult format refresh, callback/policy lifecycle, Format-before-Files, same
  post-mutation object delivery and real stdout/out/export/error propagation need
  the concrete CLI/delivery implementation. T029/T031/T033 remain unchecked.
- **F002 T004:** general numeric conversion is not currently published. Summary
  counts are a fresh ordinary object and can only read numbers or inherited
  intrinsic functions/Object.prototype; the latter coerce to NaN. The implementation
  handles exactly this reachable domain, not a second general value model. Complete
  shared numeric API/consumer audit remains open; other model consumer assertions pass.
- Runtime/dependency/terminal history is not recovered. Windows detection has an
  injected release profile (Node>=8 selected branch); native Windows acceptance is
  not claimed. No evaluator/user-code invocation or JS ABI is introduced.
- Root helpers are usable now; Checker receiver additions, if desired by the
  integration owner, must be coordinated with F003, not duplicate construction.
- No feature is omitted for a missing fixture. These tests do not certify the
  source system or replace maintainer-only out-of-flow live release comparison.

## 5. Traceability and Dependency Profile

| Spec requirement | Implementation / tests |
|---|---|
| FR-001, FR-009 | render.go, render_test.go, manifest report/stdout seams, public Print short-write test |
| FR-002 | json.go, json_test.go, custom_format_test.go, UTF-16 fuzz, all 37 JSON cells |
| FR-003–004 | csv.go/markdown.go, fragments_test.go, custom_format_test.go, all 74 CSV/Markdown cells |
| FR-005 | tree.go/summary.go, render_test.go graph/prototype/tie tests, 68 byte + six structural cells |
| FR-006 | shared ordered model/F009 decoder, value_contract_test.go, arbitrary property/undefined/error tests |
| FR-007–008 | render.go mutation, color_test.go, style tests/detection matrix, loaded-format/shared-profile integration seam |
| FR-010 / SC-001 | manifest_test.go integrity/count/byte runner, structural_test.go; immutable fixture paths above |
| SC-002–004 | helper/contract/fuzz/profile tests; executable completion remains explicitly open |

Architecture adopted: leaf packages, consumer-owned Styler, public ordered model,
F009-only decoding, F006-only encoding; no extra dependency, source subprocess,
map marshal, CSV repair, scoped-key correction or CLI-owned Files duplicate.

Faithful selected-rule ports read statically from `https://unpkg.com/`:

| Asset | SHA256 |
|---|---|
| treeify@1.1.0/treeify.js | c6b2ecfa3ee6f7c6105fe1a6bbd3bac1edb86d92e816ba3e215131f7408a11fe |
| chalk@2.4.1/index.js | 28860645f073d2fad163a8ddcfef92ed17633df0c817361ae13350f71a22ecf7 |
| supports-color@5.5.0/index.js | 2626aab9a13dc645b1746d6ff1c919b7d27adee60729825404f24e70d982acb3 |
| ansi-styles@3.2.1/index.js | c902228053a3a64c6e8f5a651f4d2a960f04fb6ae579f799287bd38007144d86 |
| has-flag@3.0.0/index.js | dc0f89bdb136779f9ec062e0a2963a3ec89f45731eec9e8028907ae9f9e9034d |

treeify LICENSE SHA256:
`83927d1555a8e1d5ed9896991fbb2b4cdfb64f45f5e12b7446c3bff5cea538d3`.
Each other `/license` SHA256:
`48da2f39e100d4085767e94966b43f4fa95ff6a0698fba57ed460914e35f94a0`.
MIT notices retained in the disjoint target notice file. These versions are
selected compatible profiles, not recovered historical installed transitive pins.
# Callable / producing integration checkpoint — 2026-10-27

This supersedes historical absent CLI/Checker/delivery blockers, not the final
audit. No source execution/install, fixture edits, Git/index changes or delegation.

## 1. Implementation Scope

Added Checker receiver AsTree/AsSummary/AsCSV/AsMarkdown/Print in rendering.go;
they reuse c.renderer helper methods without CLI defaults/coloring or a new
collaborator graph. Existing package-level helpers are preserved unchanged.
Receiver Print also propagates short writes. No Checker/main/module edits.

## 2. Build Steps

Used F-003's concrete collaborator contract and Context7 public/internal layout
guidance; added receiver forwards plus real producer→helper→renderer→delivery
acceptance in test/integration/callable_matrix_test.go. Existing F-001 lifecycle
tests prove callback→render→delivery, terminal/render-error stop, same effective
format, and suppressed duplicate policy diagnostics. New executable
configuration_callable_test.go tests refreshed false/zero/empty/ErrorValue/null
formats; export_color_test.go tests selected destructive-key/export rules.

## 3. Test Evidence

Canonical full tests/race/vet/build and runnable binary discovery pass on
go1.27.3 darwin/arm64; exact commands/counts are in the current checkpoint of
`../license-metadata-file-derivation/BUILD.md`. Targeted render/style tests pass.
10s fuzz runs PASS: JSONRoundtrip 814269; ReferenceGraphs 2550202;
UTF16Keys 4316732 executions. Receiver and package Print short writes are tested.

### 3a. Golden-output parity evidence

TestCallableProducingAndRenderDeliveryMatrix adds byte equality for public
helpers, actual renderer and raw file/stdout delivery against every unchanged
`cases/<id>/expected/<mode>.{report,stdout,stderr}`:

| mode / flags | listed cells | outcome |
|---|---:|---|
| tree / default/custom/edge | 33 | identical static bytes |
| JSON / custom/edge | 37 | identical static bytes |
| CSV / custom/component/edge | 37 | identical static bytes |
| Markdown / custom/edge | 37 | identical static bytes |
| summary / edge | 35 | identical static bytes |
| six missing cells | 6 structural, existing TestSixStructuralCells | compatible as declared, no new byte oracles |

P-001..013 plus two repeats are actual loaded-format/current-node producers,
not expected-record injection: 75 cells, fixed original options including both
P-011 text branches. M-custom-false is independently produced. Other M rows are
explicitly renderer-input seams. Original length/hash checks precede ROOT/CASE
substitution; no trim, sort, newline repair or ANSI stripping.
F-001 binary installed 25-cell, delivery 20-cell, export/diagnostic/early tests
all pass; selected color filenames are compatible structural rules, not a full
historical ANSI claim. Existing section 3a's mode coverage table remains valid.

## 4. Residual Risks

T004 full shared consumer-contract acceptance and T033 final conformance audit
remain unchecked. Static-compat-v1 is not authenticated historical parity and
bounded fuzz is not an exhaustive proof. No overall completion assumption.

## 5. Traceability

FR-001/006/009→receiver methods/public helper bytes/Print short writes;
FR-007/008→existing style/manifest tests plus new actual binary export colors;
SC-003/004→actual P producing matrix, effective configuration and executable
destination/terminal/lifecycle tests. T029/T031 now checked, with planned tests
consolidated in callable_matrix/configuration_callable/export_color_test.go and
existing F-001 lifecycle/delivery tests rather than duplicate scaffolding.

---
