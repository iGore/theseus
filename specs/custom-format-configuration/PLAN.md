# Implementation Plan: Custom Format Configuration (F-009)

**Builder integration update 2026-10-27:** loader facade, real P/M production,
effective-format binary tests and specific QA/matrix gates now pass; see current
BUILD checkpoint. Provisional config paths are orderedjson/customformat and
planned integration files are consolidated in callable_matrix and public/CLI
tests. Earlier absent-owner paragraphs are historical; full shared/branch/final
audits remain unchecked.

**Date**: 2026-10-26 | **Spec**: [SPEC.md](SPEC.md) | **Architecture**: [shared ARCHITECTURE.md](../ARCHITECTURE.md)  
**Input**: `specs/custom-format-configuration/SPEC.md`, FR-901–907, R-009/T-09.

## Summary

Implement Go ordered JSON decoding, configuration loading with errors as values, strict-false inclusion and typed arbitrary-key projection. Compose these with normalized-node derivation, later unconditional replacements, scan finalization and custom rendering. Acceptance is **static-compat-v1**: producing-stage records/mutations, immutable committed byte fixtures and structural coverage. Historical source byte parity remains waived/unproven; no agent installs or runs source, and no live differential is a gate.

Only this plan is produced now. Future application files belong under `target/`; no other stage's artifacts or shared implementation files are owned by this slice.

## Progress Checklist

- [x] Scope confirmed against FR-901–907 and shared architecture.
- [x] Technical context and public/consumer APIs fixed below.
- [x] Work packages, dependencies, ownership and integration order recorded.
- [x] Validation baseline and compatible limits captured.
- [x] WP-901 shared-contract readiness verified.
- [x] WP-902 ordered decoder implemented and tested.
- [x] WP-903 loader/facade implemented and tested.
- [x] WP-904 inclusion/projector implemented and tested.
- [x] WP-905 derivation and scan seams integrated with their owners.
- [x] WP-906 renderer/CLI propagation integrated with their owners.
- [x] WP-907 producing-stage, byte and structural acceptance passed.

## Decision Log

- [x] Adopt architecture Go module, value model, constructors and ownership; do not revive deleted legacy target implementations.
- [x] F-009 supplies the **single shared decoder**, also injected into F-003 manifest normalization. No map-first parsing or string-only schema.
- [x] Preserve UTF-16 strings, typed defaults, missing/undefined/null distinctions, numeric-index enumeration, identity and ordinary-object behavior via F-002's model.
- [x] Parsing errors become `ErrorValue` only at the loader boundary; decoder errors remain ordinary Go errors. Null property access later returns a Type-category terminal error, not a panic or empty format.
- [x] Inclusion gates individual writes; neither projection nor rendering applies a final allowlist. Built-in example defaults are examples, not implicit global defaults.
- [x] Derivation uses the original mutable scan options; choosing another renderer never changes those options retroactively.
- [x] Context7 findings are recorded inline to honor the explicit single-file output restriction; no separate research/design artifacts are needed.
- [x] Builder allocation override: use `internal/orderedjson` and `internal/customformat` per explicit execution assignment instead of historical `internal/config` paths. Shared decoder exports exist in both packages; no second implementation is introduced.

## Open Questions

None blocking under SPEC DEC-901 and the shared architecture. Unavailable prerequisite APIs or contradictions found during implementation must be reported to the owning slice; do not invent substitute models or silently weaken semantics.

## Technical Context

**Language/Version**: Go module `theseus.local/licensechecker`, `go 1.26.0`, reference toolchain go1.26.7; record actual toolchain in downstream build evidence.  
**Primary Dependencies**: stdlib `encoding/json`, IO/errors/testing; shared `model`, fileio/nodepath and diagnostics contracts. No new third-party module, CLI framework, JS VM, `encoding/csv`, or Markdown library.  
**Storage**: Local UTF-8 configuration files and in-memory ordered values; injected read filesystem. No database/network runtime.  
**Testing**: stdlib table tests, decoder fuzzing, injected failures, temporary filesystem trees, producing-stage integration and CLI subprocess byte checks.  
**Target Platform**: POSIX Darwin/Linux, non-TTY, generated LF, color/debug off unless explicit.  
**Project Type**: Offline CLI plus callable Go library.  
**Performance Goals**: No numeric throughput/SLA specified; recursive decoding and indexed ordered-object updates, without order-destroying conversions.  
**Constraints**: Sequential scan-owned mutable options; no global chdir/environment mutation; context-first IO/orchestration where architecture specifies it. `Load(Value) Value` and public `ParseJSON(Value) Value` intentionally retain their fixed signatures.  
**Scale/Scope**: F-009 only, with all configuration-sensitive F-003/F-004/F-006 seams required; not ownership of resolver, full classifier, renderer or delivery.

### Planning research: Context7

On 2026-10-26 resolved Go to `/golang/go` and queried `/golang/go/go1.26.7` plus `/golang/go` for ordered decoding, Token/UseNumber and UTF-16 handling. Retrieved references: [encoding/json stream.go](https://github.com/golang/go/blob/master/src/encoding/json/stream.go), [decode.go](https://github.com/golang/go/blob/master/src/encoding/json/decode.go), and pinned [Go specification](https://github.com/golang/go/blob/go1.26.7/doc/go_spec.html). The unversioned source references support API conventions, not an upgrade to master.

`Decoder.Token` returns keys in observed order and does not track duplicates; `UseNumber` retains number spelling for deliberate JS Number conversion. Standard string decoding replaces isolated surrogates with U+FFFD, so it cannot be the sole string storage path. Therefore use stdlib structural tokenization with a narrow raw-string-token adapter preserving UTF-16 escapes for **keys and values**, then model insertion/lookup. Require one complete value followed by EOF. A rune conversion or a raw map decoder cannot recover lost surrogate units/order. Test invalid UTF-8 replacement separately against the selected Node-text contract; generic replacement-per-run helpers are not automatically equivalent. This confirms architecture's decoder-first integration order and does not reopen package selection.

## Constitution Check

- [x] Repository AGENTS.md: spec-first, bounded Go slice; shared architecture mandatory; docs under specs and application under target.
- [x] `.specify/extensions.yml`, `/memory/constitution.md`, repository `memory/constitution.md` and `.specify` setup/update scripts were absent at inspection. No executable before/after-plan hooks to surface or execute. No repository setup/agent-context update scripts were found in `.opencode` either; no script output required.
- [x] Respect one writer per shared file and user-owned staged deletions; no restoration or use of legacy target as oracle.
- [x] DEC-901 static acceptance replaces historic parity gate, not full functionality. No live source execution/installation or fixture regeneration.
- [x] Post-planning recheck: same gates satisfied; no clarification or approved exception required. This is a planning self-check, not a phase Verifier PASS.

## Project Structure

```text
specs/custom-format-configuration/
  SPEC.md
  PLAN.md                         # only artifact written in this run
  TASKS.md                        # later Task Decomposer-owned
  BUILD.md                        # later Builder-owned
target/
  configuration.go                # F-009 public facade
  internal/config/
    decode.go                     # DecodeJSON + raw string adapter
    loader.go                     # New(fs), Load
    projector.go                  # Projector.Include/Project
    decode_test.go
    loader_test.go
    projector_test.go
  test/integration/
    custom_format_test.go         # F-009-specific composition acceptance
```

**Structure Decision**: Public thin facade plus concrete internal/config; shared `target/model/` is public and F-002/F-003/F-008-owned. F-009 integration tests may import the root facade; internal packages must never import it. Coordinate test-harness ownership rather than duplicate shared fixture infrastructure. Future names above are implementation destinations, not existing evidence.

## Architecture APIs and Ownership

| Contract | Implementation / consumer obligation |
|---|---|
| `config.DecodeJSON([]byte) (model.Value,error)` | F-009 shared recursive ordered decoder; F-003 injects into `installed.NewNormalizer(fs,config.DecodeJSON,versions)` |
| `config.New(fs) -> Loader`; `Load(model.Value) model.Value` | F-009 consumer-owned minimal filesystem reader interface implemented by F-003 fileio; cwd-relative IO uses injected adapter |
| public `ParseJSON(path Value) Value` | F-009 `configuration.go` forwards to the configured loader using root construction recipe; no parsing/defaults/scan |
| `config.Projector{}`; `Include(Value,key)(bool,error)`; `Project(format,node,record) error` | F-009 implementation; F-004 owns consumer interface and calls after initial metadata/unknown writes. Use model's normalized property view, not a new raw manifest schema |
| `derive.New(fs,classifier,projector,styler)` | F-004 owns derive and `NormalizeRecord`; config must not import derive/render/scan |
| `scan.New(resolver,deriver,selector,loader,logger)` | F-003 mutates supplied options on truthy customPath before PreparePolicies/resolution; result retains effective CustomFormat |
| `DeriveOptions{CustomFormat,Unknown,BasePath,OriginalArgs,Color}` | F-003 owns type; preserve nil OriginalArgs versus empty object; F-004 consumes it |
| `ScanResult{Records,CallbackErr,CustomFormat}` | F-003 owns; F-001 refreshes Render.CustomFormat after scan instead of retaining pre-scan value |
| `render.New(styler)` and CSV/Markdown facade helpers | F-006 owns key enumeration/coercion/raw templates and CLI LF handling; all effective format keys are columns, including false-valued keys |

All Value/JSString/Object operations are F-002-owned: own-data parsing insertion must be distinct from `OrdinarySet` projection assignments; inherited property lookup and prototype-like keys must not become sanitized Go dictionaries. `model.Fault`/error categories are F-008-owned. F-009 does not edit those files to fill gaps unilaterally.

## Ordered Work Packages

### WP-901 — Establish shared contract readiness

**Depends**: F-002 shared Value/JSString/Object/options operations; F-008 Fault/ErrorValue representation; F-003 filesystem/path contracts.  
**Traceability**: FR-906, SC-904; architecture §§3 shared ordered values, stage seams, ownership.

- [x] Verify Truthy, OwnKeys, Property, ordinary access/assignment, typed constructors, number conversion, UTF-16 storage and object overwrite behavior; report missing primitives to F-002.
- [x] Confirm injected ReadFile behavior and cwd resolution, plus read/parse/type error fields and nonenumerable error message with F-008/F-003.
- [x] Agree consumer interface exact normalized-node view with F-004 without introducing a second Node/option type.
- [x] Prepare test tables covering absent vs present Undefined, numeric-index boundaries `0`, `01`, `-0`, `4294967294`, `4294967295`, and prototype-like keys.

**Exit**: One cycle-free shared contract ready; no duplicate model or unordered compatibility shim.

### WP-902 — Implement ordered arbitrary JSON decoding

**Depends**: WP-901; exposes decoder early to unblock F-003 normalizer.  
**Traceability**: FR-901/903/906, Story 1.4, Story 2.3, SC-901/904; architecture shared decoder contract.

- [x] Decode object/array/string/number/Boolean/null recursively without schema validation; exactly one JSON value and EOF, allowing legal trailing whitespace only.
- [x] Preserve input insertion slots and duplicate-key last value without moving slot; keys enumerate canonical indices numerically via model operations, not lexical sort.
- [x] Decode UTF-8 using selected Node replacement semantics; preserve escaped isolated surrogates and valid pairs in JSString keys/values with the raw string adapter. Configuration BOM is not tolerated merely because manifests strip it.
- [x] Convert legal JSON numbers to IEEE-754 JS numbers, including negative zero, precision rounding and overflow behavior; do not expose json.Number as a new public value kind.
- [x] Preserve JSON own `__proto__` data properties without invoking ordinary setters.
- [x] Test nested values, duplicates, malformed/truncated/empty/trailing input, BOM, invalid UTF-8, surrogate pairs/halves and large numbers. Fuzz syntax/termination/type/order invariants without target-generated expected bytes.

**Exit**: Shared DecodeJSON returns typed ordered values or parse errors; no loader error-as-value conversion yet.

### WP-903 — Implement loader and callable parser facade

**Depends**: WP-902, F-003 filesystem adapter/root constructor coordination.  
**Traceability**: FR-901/906/907, Story 2.1–5, algorithm rules 1–3; architecture ParseJSON and scan ConfigLoader.

- [x] `Load(nonstring)` returns ErrorValue with exact message `did not specify a path`; empty **string** is attempted as a read, not treated as nonstring.
- [x] Read text through injected filesystem, decode using WP-902; return any JSON success unchanged. Catch read/parse failures into ErrorValue with cause/category/path available, not thrown/fatal/callback.
- [x] Add thin public ParseJSON adapter; no CLI JSON parsing for customFormat, no defaults at helper construction.
- [x] Test all six Story 2 scalar/empty shapes, arbitrary nested objects, valid direct values, unreadable/missing/malformed files and nonstring values. Assert channel/category/timing for dynamic errors rather than Node errno/stack text.
- [x] Supply loader-spy tests for F-003: truthy customPath always replaces caller customFormat including error/null/false/zero; falsy path leaves it unchanged. Replacement occurs before policies/resolver.

**Exit**: ErrorValue remains usable as truthy configuration; no fatal validation or fallback `{}`.

### WP-904 — Implement strict inclusion and ordered projection

**Depends**: WP-901 (can develop alongside WP-903 after WP-902 contract is fixed).  
**Traceability**: FR-902/903/906, Story 1.1–4, algorithm rules 5–10; architecture Projector seam.

- [x] Include is exactly undefined-format OR property-not-strict-Boolean-false. Null property access returns Type fault at actual access, even though falsy null skips projection.
- [x] Skip projection only for falsy format; enumerate truthy format with OwnKeys (objects, arrays, boxed UTF-16 strings, errors/functions/direct values supported by model).
- [x] Included truthy normalized string copies unchanged; included falsy/absent field assigns typed default; truthy nonstring is a no-op, retaining any existing record field, with no fallback.
- [x] Assign through model's ordinary assignment operation; preserve existing slot order and identity of array/object defaults. A false exclusion never deletes earlier data.
- [x] Test strict false vs 0/empty/null defaults, empty truthy formats, ErrorValue with no keys, strings/arrays and inherited properties. Test `licenses:false` preserving initial licenses and numeric keys preceding ordinary keys.
- [x] Assert Story 1 exact records/types/order plus truthy object/array/number/Boolean no-ops, preexisting fields and absent/present Undefined.

**Exit**: Projection matches full table; no fixed field allowlist or final schema filter.

### WP-905 — Integrate scan and producing-stage derivation

**Depends**: WP-903/WP-904; F-003 coordinator/normalizer and F-004 complete derivation/finalization.  
**Traceability**: FR-904/907, Story 2.6, Story 3.3–7, algorithm rules 4/11–15, SC-901/903.

- [x] With F-003 verify order: scan debug → load/replace → PreparePolicies → resolver → flatten/derive; carry original mutated bag and effective format throughout. No unordered alternate manifest decoder.
- [x] With F-004 verify initial licenses/private/include-aware repository/url/author and independent unknown dependencyPath precede Project; actual included string path follows Project.
- [x] Preserve later metadata/classifier/README replacements regardless of include(licenses); index-0 license file controls, truthy-format text/copyright work, unconditional last regular NOTICE and basePath-relative file/NOTICE paths remain F-004-owned.
- [x] Verify source-exact text trim vs CSV/no-OriginalArgs sanitation and complete copyright paragraph rules; empty object OriginalArgs is not nil. Original mode flags remain fixed when rendering all fixture modes.
- [x] Verify sorted scan pass calls NormalizeRecord (truthy private → UNLICENSED; falsy licenses → UNKNOWN; unknown-star rules) then KeepUnknown, not a projector-owned final pass.
- [x] Materialize P-001..P-013 and P-001-unknown/P-011-csv with fresh temporary trees (including empty ones); derive from normalized-node/options/tree, not expected records. Apply shared base node/tree for variants as specified.
- [x] Assert ordered pre-final/final records and every assertions.json mutation: particularly P-003 README, P-006 private/NOTICE, P-008 publisher, P-010 file, P-011 text, P-012 copyright, P-013 empty then UNKNOWN.
- [x] Produce M-custom-false through actual customPath loading and normalized-node derivation; separately produce description fallback, quoted description and relative file paths for M coverage gaps.

**Exit**: Producing-stage assertions pass through real owner implementations; stubs/prebuilt record rendering do not satisfy this package.

### WP-906 — Integrate custom columns and effective-format propagation

**Depends**: WP-905 records, F-006 rendering/F-007 delivery, F-001 composition root.  
**Traceability**: FR-905/907, Story 3.1–2/7, output contract, SC-902/903; architecture flag propagation.

- [x] F-001 constructs loader/projector before deriver/normalizer/scanner as architecture requires; after Scan refresh Render.CustomFormat from ScanResult/effective options.
- [x] F-006 selects custom columns only for truthy nonempty OwnKeys; includes false-valued keys. Empty object/array/error and falsy formats select default columns while retaining their distinct derivation effects.
- [x] Assert CSV key order and optional component prefix, raw ToString (undefined/null/array/object), no escaping or terminal helper LF; Markdown raw repository/template/custom rows and no helper terminal LF.
- [x] Check original csv controls text production independently of mode selection: P-011 noncsv fixed record across modes, P-011-csv sanitized record, direct nil OriginalArgs sanitized versus empty object unsanitized.
- [x] Verify file/stdout newline layering with F-007 rather than adding newlines in projector/loader. ErrorValue itself must not emit diagnostics.

**Exit**: Callable helpers and CLI consume the same effective format, not stale direct config.

### WP-907 — Execute full slice acceptance and handoff

**Depends**: WP-902–906 and integrated F-001/F-003/F-004/F-006/F-007/F-008 target.  
**Traceability**: FR-907, SC-901–904, entire SPEC conformance matrix.

- [x] Read immutable `../fixtures/source-derived/manifest.json` and coverage mapping; verify expected path/length/hash integrity before substitution, without running authoring generators.
- [x] For each producing P case/variant render **actual derived records** into every listed mode; compare report/stdout/stderr bytes and status. Keep expected input-records only as oracle, never production input for P tests.
- [x] Compare every relevant listed M cell: custom-false, component-custom/default, quotes-newlines, missing-fields, array, sanitized-text, relative. M renderer inputs remain renderer tests; complementary WP-905 producing assertions are separately mandatory.
- [x] Substitute `<ROOT>`/`<CASE>` consistently in inputs/expectations with absolute POSIX sandbox paths; compare untrimmed bytes, no sorting/newline/escaping normalization. CSV helper equals report; Markdown helper is report minus the CLI-added LF; stdout is report plus one LF. Valid cells use their empty stderr/status 0; failures do not inherit that expectation.
- [x] Reproduce G-003/G-004 lines and G-005 first-line assertion only within original fragment scope; label rule-derived tests/static fixtures accurately.
- [x] Close structural gaps: arbitrary typed defaults and key boundaries, scalars/arrays/null/error inclusion, surrogate strings, ordinary/prototype-like keys, nested-tree output with F-006, path calculations, error channels/timing and original-option branches. Compact fixtures never justify omitting these behaviors.
- [x] From `target/` run `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./cmd/license-checker`; record actual toolchain/results and fixture/provenance limits in Builder-owned BUILD.md.
- [x] Report all fixture cells and structural branches checked; any unavailable peer implementation leaves this package open rather than claiming renderer-only completion.

**Exit**: Static-compat-v1 compliance evidence only. No claim of recovered historical normalization/runtime provenance or authenticated parity; optional maintainer live differential remains out-of-flow.

## Dependencies and Execution Order

```text
F-002 model + F-008 errors + F-003 IO contracts
  → WP-901 → WP-902 shared decoder → F-003 full normalizer
                     ├→ WP-903 loader/facade ─┐
                     └→ WP-904 projector ────┴→ WP-905 producing integration
F-004 derivation + F-003 scan ──────────────────┘
F-006 render + F-007 delivery + F-001 CLI → WP-906 → WP-907
```

Decoder delivery unblocks normalization before complete CLI integration. Loader/projector work may proceed independently after shared contracts. Producing-stage tests wait for complete F-004 algorithms; configuration must not approximate those algorithms to bypass dependencies. Final CLI tests wait for F-001 wiring. Shared file changes are performed only by their designated owner; F-009's tests and API handoff make requirements executable.

## Validation and Conformance Summary

| Surface | Acceptance | Required proof |
|---|---|---|
| Decoder/loader/projector | Compatible semantics, full table | Typed ordered structural tests, any JSON, error-as-value, null failure and surrogate/index cases |
| P cases and variants | Identical to committed static bytes | Actual derivation/finalization, pre-final mutations, then every listed mode/stream/status |
| Relevant M cases | Identical to listed static bytes | Renderer cells plus separate producing-stage assertions where specified |
| G-003/004/005 | Identical only at recorded assertion scope | Exact original lines/first line; no invented complete captures |
| Historic runtime/normalizer/error ABI | Compatible, provenance not recovered | Error category/channel/timing and structural limits documented; no source runtime gate |
| Other features | Outside F-009 ownership, not omitted | Explicit owner integration above; do not claim F-009 complete with missing seams |

No complexity exception is required. This plan supplies interface contracts and validation walkthrough inline; no research.md/data-model.md/quickstart.md/contracts or TASKS.md is created by this run.
