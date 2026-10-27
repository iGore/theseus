# F-002 Current Validation / Coverage Audit — 2026-10-27

This current section supersedes checkpoint blocker/status prose below. No
historical parity, source execution, fixture modification or workflow completion
is claimed. Shared acceptance remains static-compat-v1.

## 1. Implementation Scope

model, internal/args and root parser facade are present and cycle-free. All 25
schema entries, h/v-only aliases and unknown/presence bookkeeping survive into
the concrete CLI; direct defaults are applied once, never inside callable Scan.
No parser behavior change was needed in this audit. T032/T033 were closed only
after inspecting tests, rerunning them and auditing notices.

## 2. Build Steps

Inspect schema/Raw/Defaults/Has/Inputs and all model consumers; check actual
callable facade and native CLI prefix; rerun canonical quality checks; reconcile
owned checklists. See F001 current BUILD for exact commands, toolchain and pins.

## 3. Test Evidence / Traceability

| Requirements | Actual independent assertions |
|---|---|
| FR001–003 schema/raw grammar | TestCompleteSchema, TestGrammar, TestEveryBooleanExplicitLiterals, TestPathsAndMalformedValues, TestUnknownNumberGrammar, TestRepeatsCookingWarnings |
| FR004–006 clean/defaults/Has | defaults_test.go, parser_test.go, root TestPublicParserFacade; missing/supplied empty/current argv and repeated direct default distinctions |
| FR007–008 carrier/helper boundaries | TestInputsAllSchemaAndIdentity, cli.TestAll25FlagCarriers; full bag identity, all views, unknowns and unsupported customFormat CLI path |
| FR009 / SC001–004 | five parser manifest cases in fixtures_test.go; model and consumer contracts; actual CLI flags/aliases/terminator integration |

All package tests, full uncached test/race, vet and executable build pass in the
current validation run (commands/pins in F001 BUILD). Model imports no facade or
internal application package; root facades delegate rather than duplicate logic.
Actual test identifiers are defined in the listed source files; these grouped
rows map requirements, not an assertion that arbitrary input space is exhausted.

## 3a. Golden-Output Parity Evidence

The five parser manifest cases assert typed Values/Original/Cooked/Remain at their
parser seam; report-byte tests are not parser evidence. Help/version fixture bytes
are independently checked by executable invocation tests. Every Boolean schema row
has true/false and negation assertions; string/path/unsupported types have separate
malformed-value tests. Normalization: only documented fixture path tokens; no
bookkeeping rewriting or ignored warning failures. Historical classification is
compatible even where committed static values are identical.

## 4. Residual Risks

No remaining F002 execution tasks. Native warning inspection/model/runtime bytes
remain compatible, not a recovered Node runtime; no complete source-history claim.
The independent F003 full-profile/raw-envelope audit is now implemented and
tested; see its latest BUILD and F001's final all-nine audit. All owner suites
passed final uncached/race/reference-toolchain runs; no commit or Verifier PASS
is implied. Comparison substitutions are only ROOT/CASE/DEST, never byte cleanup.

## 5. Attribution / Handoff

Upstream nopt@4.0.1/LICENSE has recorded SHA256
4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b.
The distributed internal/args/LICENSE.nopt retains all ISC terms but has a port
header and different line wrapping; its actual SHA256 is
d0288015fa102d1ca3a2ea79aba59eab7c406d41ff0b15962a3cb9bcd78dafce.
It is not byte-identical to the upstream file. Final audit corrected that
description in THIRD_PARTY_NOTICES.md without changing the license file/terms.
THIRD_PARTY_NOTICES.md now indexes this license and the shared source BSD notice.
All existing exact parser rule hashes/provenance below are retained. Go module
pins remain unchanged; no new dependency or parallel model/parser was added.

---
## Archived implementation checkpoints (not current status)

# F-002 bounded foundation build — static-compat-v1

**Current (2026-10-27):** see appended “Callable integration checkpoint”. Public
facade and executable validation now pass; earlier missing-owner statements are
historical. Final T032/T033 audit/attribution remains open.

## Late leaf/projection and numeric handoff (2026-10-27 — current)

This addendum supersedes earlier projection deferral statements, not historical
test evidence. No delegation, source installation/execution, fixture modification,
Git operation, sibling-file edit, Checker or CLI implementation was performed.

### 1. Implementation scope

Added `internal/args/inputs.go`, `inputs_test.go`, `model/number.go`,
`number_test.go`, `number_fuzz_test.go`; `internal/args/nopt.go` now delegates its
number grammar to model instead of maintaining a second implementation. Existing
sparse array code is unchanged. F-002 PLAN/TASKS track actual leaf progress.

Concrete handoff, available now to F-001/F-003:

```go
func args.Inputs(options model.ParseOptions) args.CLIInputs
type CLIInputs struct {
    Options model.ParseOptions
    Help, Version model.Value
    Scan model.ScanOptions
    Render render.RenderOptions
    Delivery deliver.DeliveryOptions
}
func model.ToNumber(model.Value) (float64, error)
func model.StringToNumber(model.JSString) (float64, bool)
```

Options.Values and Scan.Values are the **same original pointer**, including nil,
unknowns, all 25 fields, present Undefined, arbitrary callable values and numeric
direct. Nothing is defaulted/copied/deleted. Help/Version and every consumer field
remain Values, not truthiness bools. Out reaches Render.Out and Delivery.Out even
with Files. Policy is deliberately **not** another carrier: F-003 consumes
`policy.OptionsFrom(in.Scan.Values)` at its existing timed scan seam. CLI preflight
receives the full bag; projection never splits/validates policies or chooses modes.

RenderOptions is a **pre-scan value snapshot**. Scan may replace the original
bag's customFormat when customPath loads; F-001 must set
`in.Render.CustomFormat = result.CustomFormat` after successful Scan. Do not
reparse/redefault or assume the initial view follows bag mutation. This retains
original CSV/other flags for derivation while rendering the effective loaded format.

F-003 still owns the sole Checker and constructor. Neither checker.go nor a
Checker definition exists at this handoff; T021 cannot bind receiver methods
without inventing that other owner's contract. No competing public NewParser,
second Checker, or CLI dependency was introduced. Native two-prefix adaptation,
actual Scan no-default assertions and runnable cmd remain F-001/F-003 work.

### 2. Bounded build steps

Read mandatory F-002 artifacts, shared architecture, actual render/deliver,
policy.OptionsFrom, scan/model contracts and F-006's open T004 numeric audit.
CGC CLIInputs lookup returned no indexed match; local target inspection supplied
the current contracts. Context7 resolved `/golang/go` and queried strconv
shortest formatting, ParseFloat grammar/range behavior and big-number conversion.
This documentation establishes Go primitives, not an executed JS oracle.

Wrote tests first: `go test ./model ./internal/args` failed on absent Inputs /
ToNumber (and corrected the new test's initially nonexistent package-level Known
call to the actual Parser.Known method). Implemented projection and one shared
StringNumericLiteral grammar; formatted and ran canonical checks and fuzzing.

Numeric coverage includes Undefined->NaN, null/false->0, true->1, IEEE numbers,
JS whitespace, signed decimal/zero/exponent, radix integers beyond 53 bits,
round-to-nearest, overflow/underflow, exact Infinity, invalid signs/radices,
Go-only underscores/hex-float rejection, isolated UTF-16 units, recursive arrays,
holes, null slots, cycles, opaque objects/functions/errors, inherited summary
constructor/toString/hasOwnProperty/__proto__ -> NaN. Numeric spelling boundary
tests include smallest subnormal, 1e-6/1e21, max finite and
1000000000000000128 -> `1000000000000000100`. F-006 can consume ToNumber; its
currently tested restricted summary conversion remains valid for reachable states.
No sibling renderer changes are needed to publish this API.

### 3. Actual test evidence

Toolchain: go1.27.3 darwin/arm64. All commands from canonical target/, no modfile.

| Command | Observed result |
|---|---|
| `go test ./model ./internal/args` | PASS |
| `go test ./...` | PASS all 19 current packages |
| `go test -race ./...` | PASS all current packages |
| `go vet ./...` | PASS exit 0 |
| `go build ./...` | PASS current libraries |
| `go build ./cmd/license-checker` | FAIL: directory not found; outstanding ECLI |
| `go test ./model -run '^$' -fuzz '^FuzzNumberConversion$' -fuzztime=3s` | PASS 1,351,339 executions |
| `go test ./model -run '^$' -fuzz '^FuzzSparseArray$' -fuzztime=3s` | PASS 1,094,348 executions |
| `go test ./model -run '^$' -fuzz '^FuzzObjectMutation$' -fuzztime=3s` | PASS 866,022 executions |
| `go test ./internal/args -run '^$' -fuzz '^FuzzRawDeterminism$' -fuzztime=3s` | PASS 1,000,675 executions |

New named evidence: TestInputsAllSchemaAndIdentity, TestInputsMissingAndExplicitValues,
TestParsedInputsConsumerSeams (actual policy.OptionsFrom, exact unsplit strings,
simultaneous true modes/production/development and numeric Infinity depth),
TestToNumber, TestNumberStringBoundaries, TestSparseNumericCoercion,
TestInheritedSummaryNumericDomain, FuzzNumberConversion. Roundtrip fuzz asserts
IEEE equality (NaN category; -0 stringifies to 0), not historical JS byte parity.
`go list` confirms args -> render/deliver/model; render -> model;
deliver -> diagnostic/nodepath/model; model -> stdlib only. No cycles/root imports.

### 3a. Golden/coverage evidence

No new stream output belongs to this leaf handoff. Existing immutable five
parser fixture tests and full report golden tests pass unchanged. The existing
per-flag/five-fixture tables below remain applicable; **all 25 schema rows and
unknown keys additionally pass full-Scan pointer/value retention** in
TestInputsAllSchemaAndIdentity. Help/version; JSON/CSV/Markdown/Summary/Color/Out/
CustomFormat/CSVComponentPrefix; Delivery.Files/Out each have explicit view checks.
Missing/nil/present Undefined/null/false/zero/empty/function cases and effective
customFormat replacement have dedicated assertions. No normalization is applied
to new tests. Existing parser allowlist remains only documented ROOT substitution
and typed Infinity-sentinel decoding; no fixture edits or new parity claim.

### 4. Residual risks / true incomplete tasks

- T021 facade blocked by absent F-003 Checker; T022 projection tests pass but
  its combined facade gate is still open. T025 actual constructor/Scan no-default
  integration is not certifiable before that owner publication.
- T031 final executable build cannot pass; T032 complete facade/integrated audit
  and T033 shared root notices/final handoff remain open. No runnable CLI exists,
  so neither whole F-002 nor application/phase completion is claimed.
- General numeric API covers the **selected model domain**, not arbitrary
  valueOf/toString getter/function execution, Symbols/BigInts or JS VM descriptors.
  Sparse coercion reads holes without restoring them; existing bounded slice
  allocation limits remain unchanged. Opaque reference conversion uses existing
  model ToJSString, preserving the architecture's no-evaluator boundary.
- static-compat-v1 only: B-001 waived/unproven; B-002 selected, not historic lock.

### 5. Traceability

Inputs maps to FR-007/008, SC-001/002, T020/T022, WP-04, definitive carrier
ownership and all-25 handoff table. Numeric primitives map to shared architecture
coercion/prototype operations and F-002 T005/T008/WP-01; they unblock F-006 T004's
missing-primitive concern but do not check off that other owner's consumer audit.
T023/T024/T026–T030 now record completed consolidated leaf tests; missing facade,
constructor, executable and legal-finalization gates remain visibly unchecked.

## Maintenance addendum — sparse array own slots (2026-10-27)

### Implementation scope / APIs

Assigned F-002 maintenance: `target/model/value.go` and new `array_test.go`,
`array_fuzz_test.go`, `array_seam_test.go`. No F-003 or sibling implementation
modified. Architecture's own-key/strict-indexOf contracts require distinguishing
holes from **present Undefined**; neither can be inferred from the value alone.

- `(*Array).LookupIndex(int) (Value,bool)` distinguishes own presence; absent,
  deleted, negative and beyond-length return Undefined/false.
- `(*Array).SetIndex(int,Value) error` restores own presence even for Undefined,
  extends length with absent gaps. Negative/non-array indices and nil receiver
  return Type/model Fault. `DeleteIndex(int)` creates a hole without shrinking
  length, releases old values; absent deletes are no-ops.
- OwnKeys skips holes, retains present Undefined and integer-first extras, excludes
  length. Property reads holes as Undefined (or falls through to the existing
  extras/prototype view). IndexOf skips holes. Join/coercion keeps separators
  and treats holes as empty. Identity/UTF-16/object/error semantics unchanged.
- Elements remains the dense compatibility surface: constructor/direct append
  values, including Undefined, are **present**. Sparse producers must use methods;
  assigning Undefined directly is not deletion. Do not truncate/reslice/reorder
  sparsely mutated Elements or store array-index keys in Properties (non-index
  extras bag). This is bounded slice-backed storage, not efficient huge sparse
  allocations or a general JavaScript descriptor/prototype VM.

### Build steps / test evidence

Read architecture, F-001/F-002 TASKS/BUILD/PLAN/SPEC, F-003 BUILD/current uses.
CGC OwnKeys search returned no indexed match; inspected actual target code.
Wrote regression tests first: `go test ./model` failed compilation on missing
LookupIndex/SetIndex/DeleteIndex. Implemented private hole tracking, then gofmt
and canonical checks. No new dependency; Context7 `/golang/go` queried for the
concurrent module repair. Array rules follow existing shared architecture.

Actual go1.27.3 darwin/arm64; from `target/`, no isolated modfile:

| Command | Observed result |
|---|---|
| `go test ./...` | PASS all 14 present library/test packages |
| `go test -race ./...` | PASS all present packages |
| `go vet ./...` | PASS exit 0 |
| `go build ./...` | PASS libraries only |
| `go build ./cmd/license-checker` | FAIL directory absent |
| `go test ./model -run '^$' -fuzz '^FuzzSparseArray$' -fuzztime=3s` | PASS 364665 executions |
| `go test ./model -run '^$' -fuzz '^FuzzObjectMutation$' -fuzztime=3s` | PASS 441922 executions |
| `go test ./internal/orderedjson -run '^$' -fuzz '^FuzzDecodeJSON$' -fuzztime=3s` | PASS 1222612 executions |
| `go test ./internal/args -run '^$' -fuzz '^FuzzRawDeterminism$' -fuzztime=3s` | PASS 806168 executions |
| `go test ./internal/npmsemver -run '^$' -fuzz '^FuzzAdapter$' -fuzztime=3s` | PASS 88277 executions |

New tests: TestSparseArrayPresence (lookup table, delete/restore, extension gaps,
length/keys/indexOf/coercion); TestDenseArrayCompatibility (zero-value/dense
append/identity); TestArrayExtraKeys (noncanonical indices, inherited versus own
Undefined); TestDecodedArrayIsDense (actual orderedjson null/zero/empty/false
own slots followed by sparse mutation); FuzzSparseArray (independent bounded
presence map/length/key-order/first-present-Undefined oracle).

### Golden evidence / traceability / residual owner handoff

No report-byte output or new parity claim applies to this foundation repair.
Full suite includes immutable parser/config and five actual installed-producing
record-map golden tests, passing unchanged. New tests apply **no normalization**.
No fixture/source/Git/index/staged deletion touched; no delegation. Concurrent
F-001 sole-writer tooling repaired canonical checksums; see its BUILD.

Maps to architecture shared values table, F-002 T003/T005/T008 and WP-01.
No future Inputs/facade/CLI/integration task is newly complete. F-003's model
representation blocker is removed, but its existing consumers require owner work:

1. `internal/installed/properties.go` still deletes by assigning Undefined.
   Replace indexed writes/deletes with SetIndex/DeleteIndex. Recognize only
   canonical decimal indices 0..4294967294, not Atoi alone (`01`, `-0` and
   `4294967295` are ordinary extras). Handle SetIndex errors.
2. `internal/legacy/stack.go` put still appends explicit Undefined gaps. Use
   SetIndex for out-of-order results/errors; add OwnKeys/LookupIndex assertions.
   Existing element-value tests cannot prove sparse presence.
3. Audit normalizer map/filter-like loops for hole skipping versus length
   preservation. Representation alone does not certify F-003 FR-305.

F-003 code/artifact ownership was not taken over. Whole F-002/application remain
incomplete: projection, Checker facade, executable wiring and producing-report
matrix/branch certification remain open. Historical parity stays waived/unproven.

## Addendum — assigned shared MODEL seam repair (2026-10-26)

Scope: `model/keys.go`, `model/value.go`, `model/errors.go`,
`model/seam_test.go`; minimal aligned F-009 callsites in
`internal/orderedjson/decode.go` and `internal/customformat/config.go`.
This assignment explicitly includes F-008's error carrier seam. Diagnostic code,
fixtures, module files, source system and Git/index were untouched; no delegation.

Contracts for F-004/F-006:

- `model.KeyString(JSString) string` is canonical WTF-8 for opaque property keys.
  `model.KeyJSString(string) JSString` reverses it losslessly. Ordinary valid UTF-8
  keys remain unchanged. `JSCompare` now decodes this shared representation before
  UTF-16 comparison. Object Set/Keys/Lookup preserve opaque names, duplicate slots
  and integer-first enumeration. `orderedjson.KeyString` delegates to model.
- Encoders must quote `KeyJSString(key).Units()` (escaping isolated surrogates),
  never range over keys as Go runes or marshal opaque key strings via encoding/json.
  For values use `Value.JSString()` / `ToJSString`; `.String()` remains the explicit
  lossy UTF-8 display boundary. No schema shortcut or replacement storage added.
- `ErrorValueFromFault(*Fault) Value` retains the exact typed fault/cause privately.
  `ErrorData.Error/Unwrap` allow errors.Is/As; ErrorData has no Terminal marker.
  `DiagnosticProperties` returns only its explicit enumerable bag. Metadata does
  not become JavaScript properties or serialized record fields. Own message data
  now shadows the default nonenumerable message in Property lookup. Existing
  message-only `ErrorValue(string)` remains supported.

Sequence: read mandatory artifacts and current F-009 gaps; query Context7
`/golang/go` for utf8/utf16 replacement and errors.As/Unwrap; write regression tests
first (observed compile failure on absent adapters/constructor/error methods), then
implement shared adapters/error carrier and minimally align decoder/loader.
No external package or architecture change.

Actual commands from target/: gofmt on changed Go files; `go test ./...` PASS,
`go test -race ./...` PASS, `go vet ./...` exit 0, `go build ./...` exit 0.
`go build ./cmd/license-checker` FAIL: directory absent. Toolchain remains
go1.27.3 darwin/arm64. This proves present leaf packages only, not CLI completion.

Named regression evidence: TestLosslessKeyDecodeProjection (duplicate surrogate
keys distinct from U+FFFD, integer-first order, reinsert, actual F-009 projection,
isolated value retention); TestKeyUnitRoundTrips (all 65,536 units plus paired,
reversed and mixed units); TestErrorValueFaultInspection (actual loader IO fault,
errors.As/Is and diagnostic inspection, empty own keys, no terminal marker or
projection leakage); TestErrorValueCategories (Parse/Type metadata remains hidden).

Golden-output evidence: no report bytes produced by this bounded shared model;
existing immutable parser/config fixtures still pass in the full suite. No new
fixture or report-parity claim, and no normalization applied to new tests. F-009
report matrix and F-006 surrogate JSON encoding remain producing-stage obligations.
Traceability: ARCHITECTURE shared ordered values/UTF-16/errors; F-002 T003–005/008;
F-009 FR-901/903/906 carrier repair. Late Inputs/facade, executable and remaining
integration acceptance remain unchecked. Historical parity remains waived/unproven.

## 1. Implementation Scope

2026-10-26 early handoff **validated and released for sibling consumption**:
F-008's `target/model/errors.go` / `model.Fault` now exists. Full current-target
tests, race, vet and build pass after two test-oracle repairs described below.
Whole F-002 is not complete. No Fault substitute, consumer option declarations, root facade, CLI entry point,
module edits, fixture changes, source execution/install, git/index operations or
subagent delegation were performed.

Written files:

- `target/model/{value,object,options,environment}.go` and corresponding tests,
  plus `model/fuzz_test.go` (F-002-owned foundation only).
- `target/internal/args/{context,schema,nopt,defaults}.go`, structural schema,
  raw grammar, parser/defaults, compatibility, immutable fixture and fuzz tests;
  `internal/args/LICENSE.nopt` retains the retrieved ISC notice.
- This BUILD.md and actual progress annotations in PLAN.md/TASKS.md.

Scope maps to FR-001..007/009 and the non-defaulting wrappers of FR-008. Actual
Scan construction/Scan default boundaries remain F-003/integration work. No
executable is appropriate to this narrower early library handoff: F-001 owns
the later runnable `cmd/license-checker/main.go`. This does not claim whole
F-002 CLI-oriented completion.

### Exported contracts written

- `model.Kind`: UndefinedKind (zero), NullKind, BoolKind, NumberKind, StringKind,
  ArrayKind, ObjectKind, ErrorKind, FunctionKind.
- `model.Value` accessors: `Kind/Bool/Number/String/JSString/Array/Object/Function/Error`.
  Constructors: `Undefined`, `Null`, `Bool`, `Number`, `String`, `StringValue`,
  `ArrayValue`, `ObjectValue`, `FunctionValue`, `ErrorValue`.
- `JSString`: `NewJSString(string)`, `JSStringFromUnits([]uint16)`, copying
  `Units`, UTF-8 `String` adapter (isolated-unit replacement only at boundary),
  unit-based `Len/Substring/Trim/Compare`. `JSCompare(string,string) int` uses
  UTF-16 ordering, not Go rune order.
- `NewArray(...Value) *Array` with `Elements []Value`, `Properties *Object`;
  `NewFunction(display,source string) *Function` with Display/Source/Properties;
  `ErrorData{Message,Properties}` is an error-as-value, not terminal Go error.
- `NewObject`, own `Set/Get/Lookup/Delete/Keys`, `OrdinaryGet/OrdinarySet`.
  Set creates own data even for `__proto__`; OrdinarySet follows the accessor.
- `Truthy`, `StrictEqual`, `ToJSString(Value)(JSString,error)`,
  `ToString(Value)(string,error)`, `IndexOf(Value,Value)(int,error)`,
  `OwnKeys(Value)([]string,error)`, `Property(Value,string)(Value,error)`.
  Unsupported receivers/null access construct F-008 `Fault{Kind:"Type",
   Stage:"model", Operation, Message}` using the published E008 contract.
- Distinct `ParseOptions` / `ScanOptions` each contain `Values *Object`, without
  defaults/copying. `RawResult{Values; Original,Cooked,Remain []string}`.
- `Environment{CWD,Argv,Env,Stdout,Stderr,StdoutTTY,StderrTTY,Clock}`;
  `Environment.Snapshot()` copies argv/env and retains injected capabilities.
- `args.New(Context{CWD,Argv,Home,ColorSupport,Warnings}) *Parser`; concrete
  `Raw([]string)(model.RawResult,error)`, `Parse([]string)(model.ParseOptions,error)`,
  `Defaults(*model.Object)(model.ParseOptions,error)`, `Has(string)(bool,error)`,
  `Known() []Option`, `Shorts() map[string][]string`.
  `Option{Name string; Type OptionType}` uses BooleanType/StringType/PathType/
  UnsupportedType (`{}`). Known and Shorts return independent copies.

## 2. Build Steps

1. Read SPEC/PLAN/TASKS/shared ARCHITECTURE. Verified bootstrap read-only:
   module `theseus.local/licensechecker`, Go directive 1.26.0, semver 3.5.0,
   term 0.47.0, sys 0.49.0; go.sum has the three module metadata checksums.
   Actual host toolchain: **go1.27.3 darwin/arm64**. Missing errors.go is E008,
   not permission to duplicate an error definition.
2. Loaded go-craftsman. Context7 `/golang/go` queried for utf16 surrogate/unit
   adapters and strconv shortest-roundtrip formatting. CGC find_code for
   ParseOptions returned no existing definitions; target had only bootstrap/harness.
3. Read nopt and transitive abbreviation/home rules strictly as HTTP text.
   Wrote structural tests before corresponding production implementations.
4. Implemented model followed by all-schema parser, bookkeeping and ordered
   defaults without imports from sibling consumers/root.
5. Added expanded grammar/defaults/isolation tests, five immutable typed fixture
   cases and deterministic fuzz seeds; gofmt applied to owned Go files.
6. Initial commands were blocked by E008 (recorded below). In the bounded repair,
   read current SPEC/PLAN/TASKS/BUILD/shared ARCHITECTURE and current target; verified
   published E008 read-only. Reproduced two failing assertions and repaired the
   assertions, not production semantics. Released early model/parser/defaults;
   late consumer/facade and full integration tasks remain unchecked.

### Bounded repair rationale

- `defaults_test.go` incorrectly used JS `===` to assert preservation of NaN in
  unrelated `extra`. Both JS and Go make NaN unequal to itself. The test now
  requires own-property presence, NumberKind and `math.IsNaN` for that one case;
  all other values still require StrictEqual and the supplied object identity.
  The model's separate NaN strict-inequality assertion remains unchanged.
- `nopt_test.go` incorrectly expected `-j` to remain unknown. The schema has no
  explicit j alias, but nopt 4.0.1 `resolveShort` then `abbrevs[arg]` resolves a
  unique prefix regardless of dash count. Thus `-j` sets json, with cooked `-j`
  unchanged. Added dedicated j/c/s tests: j resolves; c and s are ambiguous and
  stay unknown; h/v remain the only explicit aliases. No production change.
- Re-read pinned nopt source as static HTTP text at
  `https://cdn.jsdelivr.net/npm/nopt@4.0.1/lib/nopt.js` (same asset recorded below).
  CGC `find_code(setDefaults,/workspace)` reconfirmed ordered defaults and parse
  composition. Context7 `/golang/go` reconfirmed math.IsNaN/IEEE equality; no
  external implementation, source execution, fixture edit or Git operation.
- Strengthened early handoff coverage with `TestOperationFaultContract`
  (`errors.As` verifies F-008 Type/model/operation/message for all three failing
  model operations) and `TestUndefinedColorUsesExactSupport` (missing and present
  Undefined both use exact injected false/true/object support). Re-ran full
  test/race/vet/build and coverage after these additions; results below unchanged.

### Selected full grammar and compatible edge behavior

- Always slice two prefixes; nil means snapshotted current argv, non-nil empty
  remains supplied. No native one-prefix adaptation, cwd/env mutation or IO.
- Exact schema names are case-sensitive; unique prefixes resolve; ambiguous
  prefixes stay unknown. Only h/v explicit aliases; concatenations consisting
  entirely of h/v expand in sequence (including nopt's multiple-dash form).
   No explicit -j/-c/-s aliases: -j still uniquely abbreviates json; -c and -s
   are ambiguous unknowns. Cooked abbreviations retain their original spelling.
- Equals splits into two cooked tokens; alias expansion splices cooked tokens.
  Repeated case-insensitive `no-` prefixes toggle negation. Known Booleans consume
  explicit true/false and invert that literal for odd negation.
- Bare unknowns **never consume adjacent operands, even true/false** (binding
  architecture rule; intentionally stronger than nopt's literal-Boolean exception).
  Unknown equals values trim then coerce true/false/null, decimal/exponent,
  unsigned hex/binary/octal, empty numeric zero, Infinity; other strings remain.
  Repeated unknowns become identity-bearing arrays in occurrence order.
- Known scalar repetitions retain last valid occurrence. String payloads retain
  exact whitespace (SPEC overrides upstream clean's blanket trim). Missing String
  or a separate next option produces empty String without consuming that option;
  equals allows leading hyphens in String payloads. Typed path missing values warn
  and drop; paths otherwise retain nopt's consumption of a next nonterminator token.
- POSIX path clean/resolve uses explicit cwd; `~/` expands only with injected Home.
  start is a String, not a path. No separate public nodepath adapter introduced.
- `customFormat:{}` remains in schema but CLI occurrences warn/drop, never JSON
  decode. Known invalid values emit `nopt invalid value for --name (type)` to the
  injected Warnings writer at occurrence timing; writer errors propagate/wrap.
  These warning bytes are a selected target format, not historical evidence.
- Runs of two or more dashes normalize to cooked `--` and stop parsing. Original
  retains unsplit input; remain retains positionals. Values.argv holds independent
  equivalent remain/cooked/original arrays (no JS callable argv.toString ABI).
- Has searches all cooked tokens exactly, including after a terminator; it never
  infers presence from values, abbreviation expansion or earlier supplied bags.
- Defaults uses ordinary object get/set and exact injected support Value, clean
  removes only argv, direct is deliberately non-idempotent (0 then Infinity).

## 3. Test Evidence

Commands run from target/, actual observed outcomes:

| Command | Observed result |
|---|---|
| `go version` | `go version go1.27.3 darwin/arm64` |
| `gofmt -w` on owned model/args files | completed |
| `go test ./model ./internal/args` (twice) | **FAIL compilation**, `model/value.go:286:10: undefined: Fault`; no test body executed |
| `go vet ./model ./internal/args` | **FAIL**, same undefined Fault |
| `go build ./model ./internal/args` | **FAIL**, same undefined Fault |
| repair baseline `go test ./...` | reproduced TestDefaultsAllBranches NaN assertion and TestGrammar/no_invented_alias failures; model/diagnostic/integration passed |
| repaired `go test ./...` | PASS: args, diagnostic, model, test/integration (all currently present packages) |
| `go test -race ./...` | PASS: all currently present packages |
| `go vet ./...` | PASS, no diagnostics |
| `go build ./...` | PASS, current libraries/tests only; no cmd exists yet |
| `go test ./model ./internal/args -cover` | PASS; statement coverage model 67.6%, args 92.6%, not a full-branch coverage claim |
| `go test ./internal/args -run '^$' -fuzz '^FuzzRawDeterminism$' -fuzztime=3s` | PASS; 519728 executions, 147 new interesting inputs |
| `go test ./model -run '^$' -fuzz '^FuzzObjectMutation$' -fuzztime=3s` | PASS; 380140 executions, 32 new interesting inputs |
| `go build ./cmd/license-checker` | not run: ECLI entry point absent, outside bounded early handoff |

Tests below now pass on the current target (initial compile failures above are historical):

| Area | Test functions |
|---|---|
| tags/truthiness/identity/recursive arrays/nonfinite and numeric spelling | TestValues |
| UTF-16 supplementary/isolated units/copying/substring/trim/sort/IndexOf/errors | TestUTF16Operations |
| presence/index boundaries/reinsert/prototype/inherited names/own keys | TestObjectOrderPresenceAndPrototype |
| bag identity/no defaults, copied environment inputs | TestOptionsDoNotDefaultOrCopy, TestEnvironmentSnapshot |
| full ordered schema/defensive copies/type positive/absence/negation | TestCompleteSchema |
| every known Boolean separate/equals true/false | TestEveryBooleanExplicitLiterals |
| coercion, abbreviation, toggles, paths, strings, unknowns/terminator | TestGrammar, TestUnknownNumberGrammar, TestPathsAndMalformedValues |
| repeats/cooked/invalid warnings, warning-writer failure | TestRepeatsCookingWarnings, TestWarningIOError |
| raw/clean/parse/has/current vs supplied/empty vs nil/context immutability | TestParserBoundaries, TestIsolationAndCookedExactHas |
| all default branches/support identity/truthy typed values/direct repeats | TestDefaultsAllBranches |
| five immutable typed fixtures | TestStaticCompatibilityFixtures |
| deterministic token/object mutations | FuzzRawDeterminism, FuzzObjectMutation (seeds and bounded sessions passed) |
| single-dash prefix versus explicit alias distinction | TestSingleDashPrefixesAreNotAliases |
| typed sibling Fault integration; Undefined support branches | TestOperationFaultContract, TestUndefinedColorUsesExactSupport |

### 3a. Golden/fixture evidence and coverage mapping

This slice has **no historical stream-byte golden contract**. SPEC explicitly
selects typed static-compat-v1 assertions and compatible warnings/bookkeeping;
no report modes/binary belong to this early slice. No fixture was copied, edited,
regenerated, installed or executed. `fixtures_test.go` reads the committed parser
manifest via runtime.Caller, along with README/coverage limits. Parser manifest
does not supply per-case hashes/lengths; none were invented. It asserts exact
field presence and tagged typed equality, not JSON indentation/map ordering.

| Committed parser fixture | Comparison | Outcome |
|---|---|---|
| defaults | exact four typed fields; positive Infinity | PASS, compatible contract |
| direct | numeric 0; no argv | PASS, compatible contract |
| structured-color | json true/color false | PASS, compatible contract |
| paths | exact relative start/absolute out | PASS, compatible contract |
| repeated-defaults | direct 0 -> positive Infinity | PASS, compatible contract |

Normalization allowlist: **only `<ROOT>` substitution in copied fixture inputs/
expected Strings**; `<Infinity>` is decoded as the expected positive Number
infinity sentinel, not output normalization. No whitespace, key, newline, warning
or token normalization is applied by tests.

Per-flag coverage (all listed structural tests executed and passed):

| Flag(s) | Structural assertion / fixture linkage |
|---|---|
| production, development | TestCompleteSchema, TestEveryBooleanExplicitLiterals, simultaneous TestParserBoundaries |
| json, csv, markdown | same Boolean tables; TestDefaultsAllBranches; json structured-color |
| csvComponentPrefix | TestCompleteSchema exact whitespace String |
| out | TestCompleteSchema/TestPathsAndMalformedValues, paths fixture |
| unknown, onlyunknown | full Boolean tables |
| version, help | full Boolean tables; -hv TestRepeatsCookingWarnings |
| color | Boolean tables; defaults/structured-color fixtures and injected support branches |
| start | String table, malformed/repeated String, paths/defaults fixtures |
| relativeLicensePath | Boolean tables, typed truthiness branches, paths fixture |
| exclude | String table exact semicolon/space payload |
| customPath, files | path table, malformed values and all POSIX/HOME cases |
| customFormat | schema {} assertion, warning/removal/cooked/IO error tests |
| summary | Boolean tables; no color override branch |
| failOn, onlyAllow | String table (policy interpretation out of F-002 scope) |
| direct | Boolean tables, typed truthiness/non-idempotence, direct/repeated-defaults fixtures |
| packages | String table and repeated/malformed exact whitespace test |
| excludePackages | String table |
| excludePrivatePackages | Boolean tables |

## 4. Residual Risks / Outstanding Work

1. E008 is resolved: published Fault has the expected fields/error contract;
   model/parser and current diagnostic consumers compile and pass together.
2. Late T020–T022/T025: consumer CLIInputs/Inputs, single Checker facade and
   no-default constructor/scan integration tests remain deliberately untouched.
3. T023/T024/T026–T030 early assertions, five fixture cases and fuzz sessions now
   pass; their formal late facade/Inputs dependency gates remain open. Early
   SC-001..004 model/grammar/defaults coverage is usable, not full F-002 acceptance.
4. T031–T033: integrated race/build/CLI evidence, complete carrier coverage audit,
   root THIRD_PARTY_NOTICES coordination remain unchecked. Local legal notice is
   present, but this assignment does not own the shared root notice file.
5. Model is selected compatible observable semantics, not a JS VM: no arbitrary
   function execution, getter evaluator, full property descriptors or prototype
   mutation API. Cyclic prototype assignment is ignored, array string cycles join
   as empty elements; functions/errors carry own enumerable bags. Intrinsic
   function identity anchors are shared and model operations never mutate them;
   callers must not mutate returned intrinsic records or the intrinsic prototype.
6. Five fixtures alone do not establish full parser acceptance, historical parity,
   executable wiring or release readiness. B-001 is waived, not authenticated;
   B-002 is selected, not a recovered dependency lock.

## 5. Traceability / Static Port Provenance

Model operations/wrappers follow ARCHITECTURE §3 and PLAN WP-01; parser schema/
grammar/context follow SPEC FR-001/002/006/007 and WP-02; helper/default ordering
follows FR-003..005 and WP-03. Consumer/view/Checker work WP-04 is not included.
Immutable fixture tests follow FR-009/SC-004; SC-001..003 map to tables above.
Imports are model -> stdlib, args -> model/stdlib only.

Static assets actually retrieved and SHA-256 of original HTTP bytes below.
Base for every asset in this table: `https://cdn.jsdelivr.net/npm/`.
Initial nopt algorithm/metadata inspection also succeeded at
`https://unpkg.com/nopt@4.0.1/{lib/nopt.js,package.json}`. Some unpkg license/
transitive requests and the initial Python unpkg request timed out; jsDelivr
retrieval succeeded. No retrieval failure was hidden or replaced by executing JS.

| Asset | SHA-256 |
|---|---|
| nopt@4.0.1/lib/nopt.js | 8333d3efb66d6bf1cd3676f6b9e141caceb6416a0db3eb94a3707eedaa6a202f |
| nopt@4.0.1/package.json | 225d0bb9ccd278a48510657ee1b246ba7e3cd96db05460985891f206f8a242b8 |
| nopt@4.0.1/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| abbrev@1.1.0/abbrev.js | 77e68ed8bb552a11a5ece29800e0afe34bcc098d14a1b88dd44273f68be43943 |
| abbrev@1.1.0/package.json | 6cb52486d339e09b8c78e4161664b19845dff6d27950def4505f32452dde0a0e |
| abbrev@1.1.0/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| osenv@0.1.4/osenv.js | 282b3264cd414b3b5b6bfb2a6eb3d96e93aae049825b0948f3d94090f482958e |
| osenv@0.1.4/package.json | 608eb673423bf1fb35ff48b0437f70e11c1a391634270bb3805feacf02d3ca8b |
| osenv@0.1.4/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| os-homedir@1.0.0/index.js | 83f3abb97146d4f488fe8d6b09dc2f67c1b9dbf8d81d603221385cff72f1557c |
| os-homedir@1.0.0/package.json | 3fc3ec6b99f1f9645fedf00956b6f2ea60b73ab293ece4db63577161b1ff6315 |
| os-homedir@1.0.0/license | 6fb9754611c20f6649f68805e8c990e83261f29316e29de9e6cedae607b8634c |

nopt selects abbrev `1`, osenv `^0.1.4`; target documentary selections are
abbrev 1.1.0 and osenv 0.1.4, with os-homedir 1.0.0 inspection. Only POSIX `~/`
recognition/resolve and injected Home are used; OS home detection/other osenv
helpers/os-tmpdir are not runtime parser dependencies. os-homedir MIT source was
inspected for context, not copied/ported: no ambient HOME/user/platform fallback
is implemented here. The nopt/abbrev/osenv ISC notice is retained locally.
# Callable integration checkpoint — 2026-10-27

Supersedes historical missing-Checker/CLI blockers below; **not final audit**.

## 1. Implementation Scope

`target/parser.go` now exposes Raw/Parse/Defaults/Has/Known/Shorts through the
existing c.parser; RawResult and schema types are publicly nameable aliases.
No duplicate Checker, graph, defaults pass or constructor IO was introduced.
F-003 checker.go and F-001 CLI/main/module files were not edited.

## 2. Build Steps

Wrote external parser facade tests first (failed on missing API), implemented
forwarders, then added root options_boundary_test.go exercising actual
Parse→customPath loading→normalizer/resolver→Derive→public CSV→raw export.
Captured argv is isolated from later caller mutation; nil versus empty argv,
Has reparsing, repeated direct defaults, schema/alias defensive copies and no
ordinary helper output are asserted. Empty callable Scan inserts no defaults.
Existing Inputs tests assert all 25 schema projections/identity; F-001
TestAll25FlagCarriers and executable grammar/flag tests exercise actual consumers.
Context7 module-layout documentation was queried for public/internal boundaries.

## 3. Test Evidence

All common commands and exact bounded fuzz counts are recorded in the current
checkpoint of `../license-metadata-file-derivation/BUILD.md`: canonical
`go test -count=1 ./...`, `go test -race ./...`, `go vet ./...`, `go build ./...`
and actual cmd build/discovery pass on go1.27.3 darwin/arm64. Explicit version
discovery prints `25.0.1\n` with expected status 1. Targeted model/args tests
pass; `FuzzRawDeterminism -fuzztime=10s` passes, 809886 executions.

### 3a. Golden-output evidence

Existing five parser/manifest.json typed cases remain asserted by
TestStaticCompatibilityFixtures, not replaced with renderer tests. Real binary
TestExecutableInvocationGoldens/TestExecutableGrammarAndModePriority and
TestExecutableInstalled25GoldenCells pass against unchanged fixtures, covering
early help/version/conflict, mode priority and five installed flag variants.
The shared new matrix also asserts 179 immutable render/delivery cells and 75
actually produced P cells; it is complementary, not parser parity evidence.
ROOT-only substitution applies to parser cases; no trim/coercion/oracle update.
All conformance/provenance limits remain static-compat-v1, not historical parity.

## 4. Residual Risks

T032 full branch/schema/ownership audit and T033 final attribution/handoff remain
unchecked; no global final audit, F-003 normalizer/profile or phase completion
is claimed. No source execution/install, fixture edits, Git/index operations or
delegation occurred.

## 5. Traceability

FR-001..005→public parser snapshot/schema/default tests plus existing leaf tests;
FR-006/007→grammar/Inputs/all-25 carriers and binary flag tests; FR-008→actual
empty Scan bag and constructed current-node APIs; FR-009→unchanged fixture
provenance/normalization limits. T021/T022/T025/T031 are now checked.

---
