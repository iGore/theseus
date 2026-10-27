# F-009 Current Audit Evidence — 2026-10-27

This section supersedes checkpoint missing-owner/integration statements below.
Acceptance is static-compat-v1; no authenticated parity or workflow gate claim.

## 1. Implementation Scope

Actual implementation names are internal/orderedjson and internal/customformat,
not the plan's provisional config filenames. Root ParseJSON, loader adaptation,
Derive/NormalizeRecord and effective-format refresh into render/CLI exist. Reader
belongs to customformat, Projector to derive and ConfigLoader to scan. Shared
JSString/Value/Object/Node/Fault are reused; derive.Options now aliases the shared
carrier. No alternate decoder/model/defaulting layer was introduced.

## 2. Build Steps / 3. Test Evidence

Independently inspect typed decoder/loader/projector tests, normalized-node and
callable producers, coordinator order and actual executable format channels;
reconcile all remaining T003/T029/T031 evidence; rerun canonical uncached test/
race/vet/build and explicit binary help/version successfully. Exact commands,
toolchain and unchanged dependency pins are recorded in F001 current BUILD.

| Algorithm categories / FR901–909 | Actual test evidence |
|---|---|
| decode strings/keys/order/duplicates/indices/surrogates | orderedjson tests, model order/string tests, root TestPublicParseJSONValueChannelAndCWD |
| arbitrary JSON/ErrorValue, loading/no schema validation | TestLoadAnyJSONAndErrorValues, TestReplacementDoesNotValidate; model error-value seams |
| strict-false Include, primitive boxing/null failures | TestIncludeStrictFalseAndTiming, TestBoxedProjectionAndOrdinaryAssignment |
| projection truthy string/no-op versus exact typed default, slot/reference identity | TestProjectionTypesIdentityAndOrder; derive contracts/projection and integer/inherited-key tests |
| metadata before projection, actual path after, later README/license/file/text/copyright/NOTICE overrides | TestSourceDerivedProjectionStages, TestRealFileLoaderAndCustomFalseProjection; derive P producer and scan derivation seams |
| original csv versus nil/empty args, sorted normalize/private/unknown | derive.TestTextCopyrightAndOriginalCSV; scan coordinator tests; P-011/011-csv/P-006/P-001-unknown |
| effective customPath replacing caller bag and render columns | TestExecutableEffectiveCustomPath, TestExecutableEffectiveFormatValueChannels, root customPath tests |
| nested/custom renderer output/error timing | render custom/value/tree suites; integration.TestRenderingLoadedFormatAndSharedStyle |

This audits all algorithm 1–16 categories at their appropriate seams. Raw manifest
normalization is not certified by supplied normalized-node P inputs (F003 owns it).

## 3a. Golden-Output Parity Evidence

Actual P derivation/configuration inputs produce complete typed ordered maps
before comparison; integration callable producer matrix covers all 75 P mode
cells plus M-custom-false's independent real producer. M-custom-false is also
tested with real file loading. Existing M render-only rows remain render-only.
Results: identical committed report/stdout/stderr bytes at declared seams, six
unlisted tree/summary cells structurally compatible. Original report lengths and
SHA256 are checked before documented `<ROOT>`/`<CASE>` substitutions. No trim,
reordering, newline/CR conversion, ANSI stripping or target-authored expected data.
All25 carrier/unsupported-CLI-format behavior is independently owned/tested in args.

## 4. Residual Risks / 5. Traceability

No remaining F009 execution tasks. Typed ErrorValue is not an automatic callback/
terminal error; null remains observable until an actual property operation fails.
Native error decorations/runtime JS compatibility remain declared limits. F003's
full selected raw-normalizer/profile and typed raw-envelope tests now pass at
their independent upstream seams, not by inference from this projection audit.
F001's final all-nine BUILD records uncached/race/reference-toolchain validation,
25 installed cells/50 stdout-out invocations and pending commit/Verifier approval.
T003 maps shared-contract rows; T029 maps all categories
above and real consumer joins; T031 maps current checklists/evidence. Source-derived
fixture provenance remains unauthenticated; maintainer differential is out of flow.

---
## Archived implementation checkpoints (not current status)

# F-009 Build Evidence

**Current (2026-10-27):** see appended “Callable / producing integration checkpoint”.
Public loader, actual P/M production and executable value-channel tests pass;
earlier absent-owner statements are historical. T003/T029/T031 audits stay open.

## Shared MODEL seam repair addendum (2026-10-26)

The assigned single Builder repaired residual items 1–2 below. Model now owns
`KeyString(JSString)` / `KeyJSString(string)` lossless WTF-8 property-key adapters;
JSCompare uses the inverse adapter. This Builder changed decoder KeyString only
to delegate to model (old public API retained), and changed loader errorValue
to `model.ErrorValueFromFault`, retaining IO/Parse category, operation, path and
original cause privately. Nonstring path errors retain their exact message with
a Type/configuration/path fault. ErrorData is inspectable via errors.As/Is but
is not Terminal; metadata stays nonenumerable. No diagnostic changes required.

Actual new tests under model/seam_test.go exercise real decode and projection,
surrogate key/value units, duplicate slots/order/reinsertion, exhaustive UTF-16
single-unit round trips, actual loader Type/Parse/IO faults, errors.As/Is, and
diagnostic inspection with path/category/cause. Full present-package test/race/
vet/build pass. Command build fails: cmd/license-checker directory absent.
No fixture changes, source execution/install, Git operations or delegation.
Items 1–2's missing shared contracts are resolved; downstream encoder conformance
and full producing-stage/report matrix remain open. This is append-only repair
evidence, not a retrospective claim that the initial leaf build covered them.

## 1. Implementation Scope

Implemented the independently buildable leaf slice; **full F-009 acceptance remains open**.

| Files | Requirements |
|---|---|
| `target/internal/orderedjson/decode.go`, `decode_test.go` | FR-901/903/906: ordered arbitrary JSON, duplicate slots, number conversion, surrogate values/keys, UTF-8 replacement, own `__proto__`, syntax failures |
| `target/internal/customformat/config.go`, `config_test.go` | FR-901/902/903: any-JSON loading, message-only error values, mutable path replacement, strict-false include, identity-preserving ordinary projection |
| `target/internal/customformat/fixtures_test.go` | FR-907 partial: actual loader/projector assertions using immutable M/P configurations and normalized nodes; not full derivation/finalization |

Explicit assignment uses `orderedjson`/`customformat`, superseding historical
`internal/config` destinations. No peer files, fixture oracles, module pins,
staged deletions or source-system files were changed. No nested delegation.

Exports for peer construction:

```go
orderedjson.DecodeJSON([]byte) (model.Value, error)
orderedjson.KeyString(model.JSString) string
customformat.DecodeJSON([]byte) (model.Value, error) // delegates to orderedjson
customformat.New(customformat.Reader) *customformat.Loader
// Reader: ReadFile(string) ([]byte, error)
(*customformat.Loader).Load(model.Value) model.Value
(*customformat.Loader).Replace(*model.Object) model.Value
customformat.Projector{}.Include(model.Value, string) (bool, error)
customformat.Projector{}.Project(model.Value, *model.Object, *model.Object) error
```

The second Project argument is the F-003 normalized metadata property view.
`Replace` is available to scan, but scan may perform the equivalent load/ordinary
assignment itself to retain stage ownership. There is one decoder implementation.
No `configuration.go` facade was added: Checker/root constructor was absent and
the assignment explicitly forbids fabricating missing peer dependencies.

## 2. Build Steps

1. Read SPEC/PLAN/TASKS, shared architecture and concrete F-002/F-008 contracts.
2. Query Context7 `/golang/go`: Decoder.Token/UseNumber and surrogate replacement.
   Confirmed stdlib decoding alone discards isolated surrogates.
3. Implement a raw-string token adapter followed by stdlib structural Token
   decoding; retain UTF-16 values and WTF-8 isolated-surrogate object keys.
4. Implement any-JSON loader, replacement and inclusion/projection against model.
5. Add table/fuzz-seed tests and immutable source-derived projection-stage tests.
6. Run leaf and repository-wide checks; preserve unresolved integration checklist.

## 3. Test Evidence

Actual toolchain: `go version go1.27.3 darwin/arm64` (environment-installed;
module directive remains 1.26.0, no toolchain/module edits).

Commands run from `target/`:

| Command | Observed result |
|---|---|
| `gofmt -w internal/orderedjson internal/customformat` | clean |
| `go test ./internal/orderedjson ./internal/customformat` | PASS |
| `go test ./...` | PASS for currently present packages |
| `go test -race ./...` | PASS for currently present packages |
| `go vet ./...` | exit 0 |
| `go build ./...` | exit 0 |
| `go build ./cmd/license-checker` | FAIL: command directory absent |

Table tests cover arbitrary JSON types/nesting, duplicate/order/index boundaries,
syntax/EOF/BOM failures, overflow/rounding/negative zero, escapes/surrogates,
invalid UTF-8 maximal-subpart replacement, nonstring path message, error-value
truthiness/empty keys, read and parse errors, direct config replacement by
null/false/zero/error, falsy path retention, null inclusion failure timing,
inherited false, arrays/functions/strings boxing, typed reference defaults,
all falsy node defaults, truthy nonstring no-ops and ordinary prototype assignment.
Fuzz seeds execute during ordinary tests; no timed fuzz campaign was run.

## 3a. Golden-Output Parity Evidence

**No completed report parity claim.** Existing immutable source-derived fixtures
are not authenticated captures; no source installation/execution or oracle edits.
Byte-level executable matrix tests remain blocked by absent peer stages/binary.
The existing shared integration harness verifies fixture hashes and stream
integrity; that passing harness does not establish target report equality.

| Case/mode/flag | Fixture used | Actual evidence/outcome |
|---|---|---|
| P-006/private, P-008/publisher, P-010/licenseFile, P-011/licenseText | `cases/<ID>/options.json`, `custom-format.json` when applicable, `normalized-node.json` | Actual projector runs; expected projection field asserted; finalization/overwrites and all five report modes still pending |
| M-custom-false/customPath and false keys | `cases/M-custom-false/custom-format.json` | Real file loaded; direct format replaced; actual projection yields fallback description, preserves initialized licenses and omits repository; final MIT derivation and all report bytes pending |
| P-001..013 plus variants × tree/JSON/CSV/Markdown/summary | manifest-listed committed expected bytes | Not yet asserted against producing stages; mandatory unchecked integration work |
| relevant M cells and G-003/004/005 fragments | manifest/report files and SPEC fragments | Not yet asserted against renderer/binary; mandatory unchecked integration work |

Normalization allowlist: **none** in current leaf tests. Fixture input paths are
resolved from the test source location; immutable expected report bytes are not
rewritten. Future integration must apply only documented ROOT/CASE symbolic
substitution, never whitespace/order/escaping normalization.

## 4. Residual Risks / Required Owner Handoffs

1. F-002 model object keys are Go strings, without a shared WTF-8-to-UTF-16 key
   adapter. Decoder preserves distinct isolated-surrogate keys losslessly, but
   `model.JSCompare`/future encoder must agree on decoding that representation.
   Integrated surrogate-key conformance remains open, not silently discarded.
2. F-008/F-002 `model.ErrorData` exposes only Message and enumerable Properties.
   Loader preserves message and value channel, but cannot retain nonenumerable
   structured category/path/cause in the current shared representation. Add a
   shared fault-bearing ErrorValue constructor/field before completing T013/14.
   Current `errorValue` constructs a Fault then stores its message only.
3. F-003 fileio/node view/scan/Checker were absent. Bind Reader, inject shared
   decoder into full normalizer, invoke projector via derive, and add public
   ParseJSON facade once Checker loader binding is available.
4. F-004 derive/finalization, F-006 renderer, F-007 delivery and F-001 binary were
   absent. Full P records/mutations and byte matrix cannot be honestly asserted
   by a loader/projector-only substitute; T012 and later integration stay open.
5. Existing full test success applies only to packages present at command time.
   Re-run complete/race/vet/build gates after integration, with producing-stage
   P/M report/stdout/stderr/status comparisons and original-option-sensitive text.

## 5. Traceability

FR-901 → Load/Replace plus scalar/error/path tests. FR-902 → Include/null timing
and strict-false tables. FR-903 → Project and type/order/identity/prototype tables.
FR-906 → shared decoder/UTF-16 adapter and number/UTF-8/order tests. FR-904/905 and
full FR-907 → pending peer composition, explicitly unchecked in PLAN/TASKS.
Architecture leaf direction is preserved: these packages import model/stdlib,
not derive, scan, render, CLI or root. No duplicate model/deriver/renderer exists.
# Callable / producing integration checkpoint — 2026-10-27

Supersedes historical absent collaborators and message-only error blockers;
**not a structural completeness/final audit**. No delegation, source execution/
installation, fixture modification or Git/index operation.

## 1. Implementation Scope

`target/configuration.go` forwards Checker.ParseJSON directly to existing c.loader.
No second loader/Checker/graph, implicit defaults, logging or fatal conversion.
Public configuration_test.go checks any-JSON/null/scalar/array/object, missing,
malformed, empty-string and nonstring paths using captured cwd and no output.
Read/parse/type faults remain ErrorValue data with the existing model metadata.

Added real normalized-P→Derive→finalize→public helpers→real renderer/delivery
matrix, an independent M-custom-false producer, parser/resolver/BasePath/original
bag test, and executable effective-format value-channel and selected export-color
tests. Actual implementation names remain orderedjson/customformat, not the
provisional internal/config paths. Checker construction and main were not edited.

## 2. Build Steps

Read shared architecture, all affected artifacts and actual F-003 loader contract;
Context7 public/internal module-layout guidance was consulted. Implemented thin
facade, tested direct value channels, materialized input copies from immutable
fixtures, derived real P/M records, verified helper/report/stream/file bytes and
actual CLI refreshed formats. Planned custom_format_* integration scenarios are
consolidated in test/integration/callable_matrix_test.go,
configuration_callable_test.go, root configuration/derivation/options-boundary
tests and existing scanner/derive/render/CLI suites; no duplicate harness.

## 3. Test Evidence

Canonical full tests/race/vet/build-all, actual cmd build and PATH discovery pass
on go1.27.3 darwin/arm64. Exact commands/counts/binary location are recorded in the
current checkpoint of `../license-metadata-file-derivation/BUILD.md`.
Targeted customformat/orderedjson/derive/render suites pass. 10s FuzzDecodeJSON:
1165062 executions, PASS. ErrorValue emits no output; null loaded configuration
is terminal only on use, without callback diagnostic. False/zero/empty/error
effective formats all reach the actual CLI renderer's default-column branch;
false-valued custom columns stay present. Existing scanner ordering tests prove
load replacement before policy/resolver and per-record normalization/selection.

### 3a. Golden-output parity evidence

TestCallableProducingAndRenderDeliveryMatrix produces P-001..P-013,
P-001-unknown and P-011-csv through actual public Derive/NormalizeRecord from
loaded configuration, normalized nodes and real trees (15 rows, **75 cells**).
Ordered map bytes and typed named record/mutatedNode/scanFinal assertions are
checked before rendering. Original options stay fixed and unchanged across
all modes. M-custom-false is separately produced; remaining M cases remain
explicit renderer-input seams, supplemented by leaf structural producer tests.

| Mode / flags | unchanged fixture mapping | cells | outcome |
|---|---|---:|---|
| tree / default/custom/edge | cases/<id>/expected/tree.{report,stdout,stderr} | 33 | identical static bytes |
| JSON / custom/edge | cases/<id>/expected/json.{report,stdout,stderr} | 37 | identical static bytes |
| CSV / custom/component/edge | cases/<id>/expected/csv.{report,stdout,stderr} | 37 | identical static bytes |
| Markdown / custom/edge | cases/<id>/expected/markdown.{report,stdout,stderr} | 37 | identical static bytes |
| summary / edge | cases/<id>/expected/summary.{report,stdout,stderr} | 35 | identical static bytes |
| absent mode cells | existing TestSixStructuralCells / coverage.json | 6 structural | compatible, no fabricated byte oracle |

Length/hash checks precede substitution; comparisons use bytes.Equal for
helper-derived reports, actual renderer reports, actual file bytes and stdout/
stderr. CSV helper has no terminal LF, Markdown adds CLI LF separately; delivery
adds exactly one console LF. G-003/G-004 and scoped G-005 fragment assertions
remain covered by TestRecordedFragmentsG002ThroughG006, not broadened captures.
F-001's real binary five-I × five-mode tests, twenty destination tests, effective
customPath and early/diagnostic/export tests all pass in the canonical run.

Normalization allowlist: **ROOT** and **CASE** substitution in copied inputs and
expected reports; existing dedicated export tests additionally substitute
DEST/IGNORED. No trimming, key sorting, newline repair, blanket ANSI removal,
binary decoding or fixture generation. Static-compat-v1 only, not authenticated
historical parity; no live source run was used or required.

## 4. Residual Risks

T003 complete shared-contract audit, T029 full structural branch audit and T031
final evidence/conformance handoff remain unchecked. Earlier shared UTF-16/error
metadata blockers are implemented and tested by model/seam_test.go; retaining
T003 does not claim those APIs are absent. All global F-003 exhaustive normalizer/
profile and overall completion gates remain with their owners, unmodified.

## 5. Traceability

FR-901→ParseJSON public value-channel and actual CLI effective formats;
FR-902/903/904→actual P/M production, typed projector/derive structural tests,
root BasePath/original-args tests; FR-905→179 helper/render/delivery cells,
component/custom/false-column and scoped fragment tests;
FR-906→existing model/seam, orderedjson and projection contracts;
FR-907→75 actual P report cells plus binary I/destination cases. T007/T012–T028
and T030 now checked by the named consolidated tests, not nominal file paths.

---
