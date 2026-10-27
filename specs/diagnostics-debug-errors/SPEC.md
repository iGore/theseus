# Feature Specification: Diagnostics, Debug Logging and Error Boundaries (F-008)

**Created**: 2026-10-26  
**Status**: Draft — specified for `static-compat-v1` acceptance; historical byte parity expressly waived  
**Input**: User description: "Update ONLY specs/diagnostics-debug-errors/SPEC.md F008. Source-derived fixtures approved without historical byte parity; fixed diagnostics exact fixture equality, variable Node errno/inspection/debug structural compatibility. Preserve failure timing and all stream/status semantics. No source run/install."

## Scope and Traceability

Own only F-008 from [USE-CASES.md](../USE-CASES.md): fixed diagnostics, debug selection/routing, and error-category behavior. Traceability: R-008/T-08/UC-04,07; R-010/011 also apply. Source pin: `de6e9a42513aa38a58efc6b202ee5281ed61f486` (license-checker 25.0.1). Go is the target, not permission to substitute Go's default error formatting.

Contract dependencies: F-001 early help/version ordering; F-003 resolver/coordinator callback and normalized data; F-005 policy decisions; F-007 export warnings/delivery. Rendering schemas, policy matching algorithms, resolver implementation, parser defaults and configuration projection remain with their owning slices. Their failure boundaries are composed here, not redesigned.

### Evidence IDs

| ID | Source-backed artifact |
|---|---|
| D-001 | ANALYSIS E-002; `source/bin/license-checker:17-71,74-104`: early checks, callback diagnostics, continued render/delivery |
| D-002 | ANALYSIS E-004; `source/lib/index.js:21-25,261-275,298-355,460-467`: namespaces, scan/resolver logging, error replacement and callback |
| D-003 | ANALYSIS E-004; `source/lib/index.js:277-296,437-455`: callable policy selection, stderr and exit 1 |
| D-004 | ANALYSIS delivery rules/E-004; `source/lib/index.js:610-627`: missing-export warning and synchronous IO |
| D-005 | ANALYSIS Source-Dependency Contracts, `debug (^3.1.0)` and Node builtins; E-008 `source/README.md:158-175`: selectors, inspection, decoration and routing |
| D-006 | ANALYSIS Risk Map, Open Questions, Conformance Matrix and Source-Derived Compatibility Fixture Pack: B-001 waiver, B-002 selected profile; IO exception/callback distinctions |
| D-007 | CodeGraphContext `find_code(query="init", repo_path="/workspace")`, 2026-10-26: `lib/index.js:261`, scan format, resolver `log: debugLog`, flatten-before-error-check and empty-map replacement; result truncates later function body, completed by D-002 direct source reads |
| D-008 | [SPECS.md — Superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility); USE-CASES Status/Acceptance handoff: source-derived acceptance supersedes historical strict-parity blockers, including stale coordination bullets |
| D-009 | [Fixture README](../fixtures/source-derived/README.md), [coverage.json](../fixtures/source-derived/coverage.json), [report manifest](../fixtures/source-derived/manifest.json) and independent `diagnostics/*/manifest.json`: exact fixed stream/status seams and explicit structural-only limitations |

All references below point to these entries and [ANALYSIS.md](../ANALYSIS.md). CGC init evidence was rechecked for this revision. Neither source execution nor dependency installation was performed. This specification creates no fixtures and changes no other artifact. Source-derived expected bytes are not observed/authenticated source output. B-001 is waived, not authenticated or resolved; B-002 selects `static-compat-v1`, not a recovered Node/dependency installation. [D-006..009]

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Receive scan errors without discarding available results (Priority: P1)

As a caller or CLI user, I receive diagnostics and available restricted records without every error becoming a process failure.

**Why this priority**: Preserves the callable error/data contract and prevents false CI failures or lost reports.

**Independent Test**: Inject an error with a valid resolver graph and inspect callback arguments, streams, delivery calls and status without running the source.

**Acceptance Scenarios**:

1. **Given** a resolver error E with a valid nonempty graph, debug disabled, no policy violation and successful rendering/delivery, **When** a callable scan completes, **Then** its callback receives E and restricted records together, with no CLI `Found error` diagnostic and no error-triggered process exit. [D-002,D-007]
2. **Given** the same scan through the CLI with otherwise normal completion and initial success status, **When** its callback receives E, **Then** stderr receives exactly `Found error\n` followed by a compatible error representation retaining E's message and available error fields plus a final LF, the selected report destination still receives its output, and callback error alone does not change success status to failure. Inspection/stack bytes are structurally tested, not historical-byte-compared. [D-001,D-005,D-006,D-009]
3. **Given** a valid graph producing zero records after `onlyunknown` and an incoming resolver error E, **When** the scan reaches its empty check, **Then** the callback error instead has message `No packages found in this path..` and the restricted map is still returned if subsequent processing succeeds. [D-002,D-007]
4. **Given** a nonempty map before exclusions and no incoming error, **When** later package/license filters remove every record, **Then** no `No packages found in this path..` error is created merely because the final map is empty. [D-002]

### User Story 2 — Distinguish warnings, policy termination and fatal failures (Priority: P1)

As an automation user, I can distinguish continued work from explicit policy stops and uncaught failures.

**Why this priority**: Exit status and callback reachability are observable interfaces, not interchangeable error handling strategies.

**Independent Test**: Exercise preflight and policy branches in a process harness; inject synchronous IO/type failures separately.

**Acceptance Scenarios**:

1. **Given** CLI `failOn` and `onlyAllow` are both truthy and neither help nor version wins, **When** preflight runs, **Then** stderr is exactly `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n`, exit status is 1, and scanning never begins. [D-001]
2. **Given** only `failOn="MIT,ISC"` is selected, **When** preflight runs, **Then** stderr receives the exact comma-warning line in OC-02 and scanning continues with the original argument, without converting commas into semicolons. [D-001]
3. **Given** a restricted record `p@1` has string license `MIT` and `failOn="MIT"`, **When** policy runs, **Then** stderr receives OC-04, exit status is 1, and neither callback nor report delivery occurs. [D-003]
4. **Given** `p@1` has string license `ISC` and `onlyAllow="MIT"`, **When** policy runs, **Then** stderr receives OC-05, exit status is 1, and neither callback nor report delivery occurs. [D-003]
5. **Given** an export map includes `p@1` with no existing license file, **When** export runs, **Then** stderr receives `no license file found for: p@1\n` and export continues to later records without a warning-imposed failure status. [D-004]
6. **Given** flattening encounters an invalid resolver graph, or a synchronous render/write fails, **When** that failure occurs outside a source catch boundary, **Then** it is fatal with stderr error detail and nonzero CLI termination rather than converted into the recoverable callback path; no later stages execute and prior effects are not rolled back. No `Found error` is invented for the fatal exception itself (an earlier recoverable callback may already have printed it). Exact Node errno/stack text is compatible, not byte-identical. [D-001,D-002,D-004,D-006,D-009]
7. **Given** an empty flattened map and truthy malformed `exclude="x"` whose tokenizer produces no matches, **When** exclusion preparation runs, **Then** a type-category fatal failure occurs before normalization/onlyunknown/empty-map error creation, no callback or report is reached, and the CLI terminates nonzero on stderr without a fabricated `No packages found in this path..` diagnostic. [D-002,D-007,D-009]
8. **Given** each independent diagnostics manifest D-conflict, D-failOn, D-onlyAllow or D-missing-export with its declared seam input and debug disabled, **When** that seam is exercised, **Then** stdout and stderr match its committed files byte-for-byte and status equals `expectedStatus`; help/version use their separate early-CLI fixtures and F-001 dispatch contract. [D-001,D-003,D-004,D-009]

### User Story 3 — Select debug namespaces and preserve their distinct streams (Priority: P2)

As an investigator, I enable debug information separately from ordinary diagnostics.

**Why this priority**: Debug logging is opt-in but may intentionally coexist with report stdout, including machine-readable reports.

**Independent Test**: Set environment selectors in isolated process cases and inject resolver log/error events; capture stdout and stderr separately.

**Acceptance Scenarios**:

1. **Given** `DEBUG` is unset and a successful scan, **When** init starts, **Then** no scan debug event is emitted. Ordinary warnings/errors remain independent of this setting. [D-002,D-005]
2. **Given** `DEBUG=license-checker:log` and `start="/project"`, **When** init starts and the resolver logs, **Then** the scan payload is `scanning /project` and both scan and resolver debug events use stdout, even with a file destination or JSON mode; the error namespace is not enabled by this selector. Assert namespace/payload/stream/event order structurally, not a bare undecorated line or historical decoration bytes. [D-002,D-005,D-007,D-009]
3. **Given** `DEBUG=license-checker*,-license-checker:log` and surviving resolver error E, **When** the coordinator reaches error dispatch, **Then** scan/resolver log events are suppressed, the error debug event goes to stderr before callback invocation, and CLI callback diagnostics are additionally emitted on stderr if the CLI is the caller. [D-001,D-002,D-005]
4. **Given** `static-compat-v1` and cases for comma/space selectors, wildcard/exclusion selectors, TTY/non-TTY and inspection controls, **When** equivalent events are formatted, **Then** the replacement preserves namespace selection, exclusions overriding inclusion, stream override, `%s` substitution, non-TTY date versus TTY color/elapsed presentation and inspection-control effects; compare selected events and fields structurally, not historic timestamp/duration/ANSI/stack bytes. Default profile disables debug and color but does not remove enabled functionality. [D-005,D-006,D-009]

### Edge Cases

- Help precedes version, both precede policy conflict/warnings and init: help exits 0; version emits `25.0.1\n` on stderr and exits 1. Full help text belongs to F-001. [D-001]
- Callable both-policy options do not use CLI conflict validation: F-005 chooses `failOn`; library policy violations still terminate with 1 rather than becoming callback errors. [D-003]
- A policy stop may occur before a pending resolver error reaches debug/callback handling. Earlier scan debug output may already exist. [D-002,D-003]
- A resolver error does not short-circuit flattening; invalid graph access may fail before any callback. [D-002,D-007]
- Configuration parse errors can be returned as values by `parseJson`; do not universally reclassify them as fatal. Later type/IO operations can fail uncaught. F-009 owns the configuration contract. [D-006; ANALYSIS delivery/configuration rules]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The CLI MUST emit fixed diagnostics exactly as OC-01..06, without debug gating, additional prefixes, spelling corrections, indentation or wrapping; MUST preserve early help/version precedence. [D-001,D-003,D-004; baselines OC-01..06]
- **FR-002**: Preflight MUST test simultaneous truthy policies before the comma warning, issue at most the selected policy's comma warning, and continue without rewriting its value. Policy selection/matching remains F-005. [D-001; OC-01..02]
- **FR-003**: Coordinator MUST preserve surviving resolver error plus restricted data in callback, initialize callback error to null when none survives, replace error on empty pre-exclusion sorted map with message `No packages found in this path..`, and not create that error for empty-after-exclusion alone. It MUST perform debugError before callback when error survives. [D-002,D-007; OC-03, OC-07]
- **FR-004**: CLI MUST print callback diagnostics in order, then proceed through existing color/render/delivery stages; MUST NOT assign failure status solely because callback error is truthy. Successful subsequent work and otherwise normal completion yield normal success; later fatal failure is not masked. [D-001; OC-03]
- **FR-005**: Policy violations MUST emit OC-04/05 to stderr and terminate with 1 before callback/delivery, including callable entry; missing-export OC-06 MUST warn and continue. Warnings themselves MUST NOT set error status. [D-003,D-004; OC-04..06]
- **FR-006**: Go implementation MUST retain recoverable callback, explicit policy termination and uncaught synchronous fatal categories and failure timing; MUST NOT wrap all errors as `(error, empty map)` callbacks or automatically fail callback errors. Fatal CLI failures MUST emit error detail to stderr and terminate nonzero, without generic Go logger prefixes, fabricated callback diagnostics, later work or rollback. Native errno/stack wording and runtime-selected fatal code are compatible; explicit exit 0/1 branches remain exact. [D-001,D-002,D-004,D-006,D-009; OC-03..05, OC-08]
- **FR-007**: Debug implementation MUST preserve `license-checker:log` → stdout via console-log override and `license-checker:error` → stderr. Init scan payload MUST apply `scanning %s` to `options.start`, and resolver's log function MUST use the same log namespace. It MUST NOT suppress debug stdout merely to protect a report or because `--out`/`--files` is selected. [D-002,D-005,D-007; OC-07]
- **FR-008**: Whether adopted or reimplemented, debug MUST preserve the complete documented `debug@3.1.0` contract: `DEBUG` comma/space selectors, wildcard inclusion, `-` exclusion, `%s` formatting, TTY/non-TTY decoration and `DEBUG_HIDE_DATE`, `DEBUG_COLORS`, `DEBUG_DEPTH`, `DEBUG_SHOW_HIDDEN`, plus generic `DEBUG_*` inspection options. These are dependency inputs, not new application flags. Under selected `static-compat-v1`, Architecture MUST document implementation choices and variable-format compatibility; selection/routing, inspected message/available fields, control effects and final console LF MUST be tested structurally. Exact historical inspection/decoration bytes are not required. [D-005,D-006,D-008,D-009; OC-03, OC-07..08]
- **FR-009**: Tests MUST compare deterministic diagnostics manifest streams byte-for-byte and statuses exactly at their documented seams; MUST add the callback, comma-warning, fatal-order and debug structural assertions below rather than treating report fixtures' empty stderr as diagnostics coverage. Expected bytes MUST NOT be derived from target output. [D-009; OC-01..08]

### Output Contract

**Selected golden baseline**: committed [source-derived diagnostics](../fixtures/source-derived/diagnostics/) supply independent fixed `stdout`, `stderr`, `expectedStatus` via each `manifest.json`. These are compatibility oracles, **not authenticated captures**. ANALYSIS delivery/diagnostics, F-005 rules and debug contract supply the exact literals/call contracts below for additional assertions. G-001..006 and report cases are not diagnostic oracles. `\n` denotes one LF. B-001's authentication gate is expressly waived; deterministic equality remains mandatory. [D-001..006,D-008,D-009]

| Fixture manifest (relative to `../fixtures/source-derived/diagnostics/`) | Exact seam | stdout | stderr | Status |
|---|---|---|---|---|
| `D-conflict/manifest.json` | early CLI, `--failOn MIT --onlyAllow ISC` | empty | OC-01 | 1 |
| `D-failOn/manifest.json` | policy, `alpha@1.0.0`, license `MIT`, `--failOn MIT` | empty | `Found license defined by the --failOn flag: "MIT". Exiting.\n` | 1 |
| `D-onlyAllow/manifest.json` | policy, `alpha@1.0.0`, license `MIT`, `--onlyAllow ISC` | empty | `Package "alpha@1.0.0" is licensed under "MIT" which is not permitted by the --onlyAllow flag. Exiting.\n` | 1 |
| `D-missing-export/manifest.json` | export, `alpha@1.0.0`, no licenseFile, `--files <DEST>` | empty | `no license file found for: alpha@1.0.0\n` | 0 |
| `D-version/manifest.json` | early CLI, `--version` | empty | `25.0.1\n` | 1 |
| `D-help/manifest.json` | early CLI, `--help` | empty | entire committed `D-help/stderr`, owned by F-001 | 0 |

Policy/export fixtures inject their declared records; they do not prove resolution or parsing. Apply only documented `<DEST>` substitution. Additional comma warnings use the exact OC-02 literal, not an invented fixture. Additional callback/debug/fatal cases use OC-03/07/08 structural assertions. [D-009]

| ID | Input/branch → exact fixed output or known payload | Stream/status |
|---|---|---|
| OC-01 | Both policies truthy → `--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n` | stderr; exit 1 |
| OC-02 | `failOn="MIT,ISC"` → `Warning: As of v17 the --failOn argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n`; selected `onlyAllow="MIT,ISC"` → same exact line with `--onlyAllow` | stderr; continue |
| OC-03 | Callback truthy E → `Found error\n`, then `console.error(E)`; no additional fixed application prefix | stderr; no automatic failure status; message/available fields and final LF structural, inspection bytes compatible |
| OC-04 | `licenses="MIT"`, matched failOn → `Found license defined by the --failOn flag: "MIT". Exiting.\n` | stderr; exit 1 |
| OC-05 | `item="p@1"`, `licenses="ISC"`, rejected onlyAllow → `Package "p@1" is licensed under "ISC" which is not permitted by the --onlyAllow flag. Exiting.\n` | stderr; exit 1 |
| OC-06 | missing license file, key `p@1` → `no license file found for: p@1\n` | stderr; continue |
| OC-07 | scan `start="/project"` → payload `scanning /project`; surviving error E → `debugError(E)`; pre-exclusion empty map → Error message `No packages found in this path..` | enabled log stdout; enabled error stderr; namespace/payload/control effects/order structural, decoration bytes compatible |
| OC-08 | uncaught read/type/render/write exception → no application-authored replacement diagnostic | stderr fatal detail, nonzero CLI termination; error category, operation/path where available, timing and partial effects structural; errno/stack bytes compatible |

Source templates for variable diagnostics: failOn inserts `licenses` by JS string concatenation; onlyAllow inserts `item`, then `licenses`; missing export inserts key. Array licenses concatenate comma-joined, not JSON: rejection of `p@1` with `['ISC','BSD']` inserts `ISC,BSD` in OC-05. No escaping or quoting beyond template quotes is added. [D-003,D-004; ANALYSIS Node builtin contract]

- **Field order/presence**: no structured diagnostic fields. OC-03 always precedes inspection when callback error is truthy. Error debug precedes callback diagnostic. Scan debug precedes config load/resolution; preflight diagnostics precede scan. Export warnings follow report formatting. No total interleaving order across independently captured OS streams is asserted. [D-001..005]
- **Sentinels/literals**: preserve `Found error`, `No packages found in this path..`, `delimeters`, namespace spelling and every space/quote in OC-01..07. No invented `ERROR:`, timestamps or Go logger prefixes. [D-001..005]
- **Sort/aggregation**: no diagnostic aggregation. Policy stops on first violating restricted record in F-005 order; export warnings follow supplied record key order. [D-003,D-004]
- **Whitespace/destination**: fixed console diagnostics have zero indentation and one console LF. Node inspection may contain embedded newlines; its final console LF is added. Debug decoration, ANSI, elapsed/date and inspection layout are compatible, not historically byte-guaranteed; message/fields and control effects remain required. Ordinary diagnostics stay stderr regardless of report stdout/file/export destination; debug log remains stdout. No diagnostics are appended to report files by this slice. [D-001..006,D-009]

### Algorithm Fidelity

Ordered dispatch rules (not a new catch-all error algorithm):

1. F-001 help → stderr/help, exit 0; else version → stderr/version, exit 1.
2. Both CLI policies truthy → OC-01, exit 1; else selected policy containing comma → OC-02 and continue; otherwise no preflight diagnostic.
3. Init attempts log-namespace scan event; pass same logger to resolver. Debug selection may suppress each event; it does not suppress ordinary diagnostics.
4. Resolver callback attempts flatten even with err (`index.js:298-309`), then prepares F-005 exclusion tokens (`313-315`) **before** sorted normalization/onlyunknown (`323-351`) and the empty check (`353-355`). Uncaught failure stays fatal: malformed exclude tokenization therefore fails before empty-map error replacement, not after it, and never reaches callback error dispatch. If preparation and normalization succeed, an empty sorted map replaces err with the fixed Error message; otherwise retain err. [D-002,D-007; ANALYSIS F-005 tokenizer]
5. Apply the prepared F-005 exclusions, package/private filters and policies after the empty check. First policy violation → OC-04/05, exit 1; no callback fallback.
6. Surviving truthy err → enabled error-namespace event, callback(err, restricted); otherwise callback(null, restricted).
7. CLI truthy callback err → OC-03, then normal color/render/delivery; falsy err → render/delivery without OC-03. A later uncaught failure remains fatal.
8. F-007 exports: missing/nonexistent license file → OC-06 and continue; existing file → normal copy; synchronous mkdir/read/write failure remains fatal. No rollback or fabricated callback recovery.

[D-001..007; ANALYSIS End-to-End Pipeline, F-005 and delivery rules]

Replicated dependencies: ANALYSIS `debug (^3.1.0)` uses documentary `debug@3.1.0` and Node builtins inspection/console contracts under selected `static-compat-v1`, not a recovered installation. `read-installed` log-event contents depend on F-003's documentary 4.0.3 profile; forward events rather than invent messages. Architect records implementation choices under this already selected baseline, not a reopened parity decision. All selector, routing, environment, substitution and inspection branches above remain required; absent historic formatting bytes are declared compatible, not guessed exact tables or omitted functionality. [D-005,D-006,D-008,D-009]

### Key Entities

- **Scan completion**: nullable error and ordered restricted record map returned together.
- **Diagnostic event**: fixed application message or dependency-formatted debug/error value, destination stream and execution point.
- **Termination category**: continuing warning, recoverable callback error, explicit policy/early exit, or uncaught fatal failure; categories must not be collapsed.

## Success Criteria *(mandatory)*

- **SC-001**: All fixed OC-01..06 strings and their status/continuation assertions pass byte comparisons and branch tests, including both warning-policy names, array coercion and callable/CLI distinctions.
- **SC-002**: Tests cover surviving error with data, empty-before-filter error replacement, empty-after-filter non-error, invalid-graph fatal, export warning continuation and synchronous delivery failure as separate cases.
- **SC-003**: Namespace tests cover disabled, log-only, error-only, wildcard and exclusion selection, comma/space selectors, stdout file-mode coexistence, and each named inspection environment control under the selected dependency profile.
- **SC-004**: Target stdout/stderr MUST be byte-identical to all six committed independent diagnostic fixture pairs and status MUST equal each manifest's `expectedStatus` at its declared seam. This differential comparison proves `static-compat-v1` fixture compliance, **not authenticated original-output or historical-runtime parity**. In-flow tests also cover every additional limited cell listed in D-009 by structural assertions. No source execution/install or target-generated expectations; live differential verification remains manual/out-of-flow. [D-006,D-008,D-009]

## Assumptions and Open Decisions

- The source pin and static dependency documentation remain authoritative; prior architecture/PASS claims do not carry over. Go API representation and dependency choices belong to Architect but must preserve the specified distinctions. [D-006,D-008]
- **B-001 — expressly waived authentication gate, not resolved**: no authenticated complete source-output captures exist. The superseding user decision approves source-derived fixtures without guaranteed historical parity. Do not relabel static fixtures as captures or wait for unavailable captures as an automated gate. [D-008,D-009]
- **B-002 — selected baseline, not recovered provenance**: use `static-compat-v1`: POSIX/LF/UTF-8, non-TTY, color/debug disabled by default; explicit enabled cases preserve documented `debug@3.1.0` behavior and Node error categories/fields/timing/streams structurally. Historic Node, resolved transitive versions, errno/stack/inspection and timestamp/duration bytes remain unknown and compatible. [D-006,D-009]
- No remaining user clarification is needed for this acceptance change. No Node stack, resolver trace, ANSI sequence or timestamp is invented as an exact oracle. Compatibility does not authorize changed failure timing, swallowed errors, changed explicit statuses or missing debug functionality. [D-008,D-009]

## Conformance Matrix

| Surface | Required conformance | Current evidence status |
|---|---|---|
| D-conflict/D-failOn/D-onlyAllow/D-missing-export; D-help/D-version cross-slice | identical to committed compatibility fixtures | exact independent stdout/stderr/status seam tests; not authenticated captures |
| OC-02 comma warnings, OC-03 fixed prefix, OC-01..06 other substitutions | identical fixed literals | byte assertions against source literals; array coercion and warning continuation tested separately |
| Callback-with-data, policy-before-callback, malformed-exclude timing, fatal boundaries and partial effects | identical reconstructed behavior | structural/order/reachability tests; explicit 0/1 exits exact, fatal CLI nonzero |
| All five report modes plus out/files: ordinary stderr, log stdout, error stderr | identical routing/continuation | separate diagnostics/debug seam tests; report fixtures alone do not prove this |
| Debug selection/env controls/payloads; Node inspection/fatal errno/stack and TTY decoration | compatible under static-compat-v1 | structural category/message/available-fields/control-effects/order tests; variable bytes not historical oracles |
| Full historical stdout/stderr/status byte identity | compatible selected baseline only | authenticated identity unproven; B-001 expressly waived, B-002 selected not recovered |

No diagnostics functionality is out of scope. The matrix and coverage.json define deterministic versus structural acceptance; they are a practical matrix, not a full Cartesian-product or executed-coverage claim. Compliance must not be described as historical byte parity, and this spec revision declares no phase PASS. [D-008,D-009]
