# Feature Specification: CLI Invocation, Help and Version

**Created**: 2026-10-26  
**Status**: Draft — implementation-ready under `static-compat-v1`; authenticated historical byte parity waived, not established  
**Input**: User description: "Write specs/cli-invocation-help-version/SPEC.md for F-001 from specs/USE-CASES.md."

## Scope

Exactly **F-001 / R-001 / T-01 / UC-01**: discoverable invocation, manual help, version, ordered early exits and callable-surface boundaries. Source is license-checker **25.0.1**, commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`. Go application code belongs in `target/`; documentation belongs in `specs/`. [SA-001, SA-005]

In scope: `license-checker [options]`, no subcommands, no consumed positional argument or stdin; Boolean `help`/`version` and aliases `-h`/`-v`; parser-to-dispatch and dispatch-to-scan contracts. Out of scope: parser grammar/default implementation (F-002), graph/coordinator internals (F-003), policies (F-005), report rendering (F-006), file delivery (F-007), general diagnostics/debug (F-008), configuration (F-009). Shared dependencies are contracts, not blockers to writing this specification. [SA-001..SA-005]

### Evidence and relevant files

| ID | Evidence |
|---|---|
| SA-001 | [ANALYSIS.md — Scope and Entry Points](../ANALYSIS.md#entry-points); `source/package.json:2,5,91-94`, `source/bin/license-checker:1-17,65-109` |
| SA-002 | [ANALYSIS.md — CLI option inventory](../ANALYSIS.md#cli-option-inventory); `source/lib/args.js:9-98`: all optional, only explicit aliases `-h`/`-v`, manual help omits supported options |
| SA-003 | [ANALYSIS.md — delivery/diagnostics rules](../ANALYSIS.md#f-007f-008f-009--delivery-diagnostics-and-configuration); `source/bin/license-checker:17-63`: literal help, version, checks and statuses |
| SA-004 | [ANALYSIS.md — Entry Points](../ANALYSIS.md#entry-points), library helper inventory: `source/lib/index.js`, classifier/candidate modules and args exports |
| SA-005 | [USE-CASES.md — F-001](../USE-CASES.md#functionality-checklist); [ANALYSIS.md — Feature Slices](../ANALYSIS.md#feature-slices), B-001/B-002 and Open Questions |
| SA-006 | [SPECS.md — Superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility); [ANALYSIS.md — Source-derived compatibility fixture handoff](../ANALYSIS.md#source-derived-compatibility-fixture-handoff), Conformance Matrix and updated B-001/B-002; USE-CASES Acceptance handoff. This decision supersedes earlier strict-parity blockers, including stale coordination entries. |
| FX-001 | [Fixture README](../fixtures/source-derived/README.md), [manifest](../fixtures/source-derived/manifest.json) (`profile: static-compat-v1`, `sourceExecuted: false`, `targetUsedToGenerateExpected: false`), [coverage](../fixtures/source-derived/coverage.json) entries `help`, `version`, `failOn`, `onlyAllow`, `out`, `files` and runtimeLimitations; independent [D-help](../fixtures/source-derived/diagnostics/D-help/manifest.json), [D-version](../fixtures/source-derived/diagnostics/D-version/manifest.json), [D-conflict](../fixtures/source-derived/diagnostics/D-conflict/manifest.json) manifests and their sibling `stdout`/`stderr` files. These are source-derived compatibility expectations, not authenticated captures. |
| CGC-001 | This specification used the `codegraphcontext` skill and read-only MCP: `list_indexed_repositories` confirmed `/workspace`; `find_code(query="license-checker", repo_path="/workspace")` returned zero matches. This is an index/search limitation, not proof of absent code. Analyzer CGC-backed reconstruction and direct read of pinned `source/bin/license-checker` ground the exact top-level statements. No application was run. |

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Discover invocation and options (Priority: P1)

An operator requests the original manual help without scanning a project.

**Why this priority**: Invocation guidance must work independently of project availability.

**Independent Test**: Invoke help in an empty working directory, capture stdout/stderr/status and verify no scan or output-file operation is requested.

**Acceptance Scenarios**:

1. **Given** `--help` or `-h`, **When** parsed options reach dispatch, **Then** stdout is empty, stderr follows H below and exit status is `0`, without calling scan/render/delivery. [SA-002, SA-003]
2. **Given** both help and version are truthy and both `failOn` and `onlyAllow` are truthy, **When** dispatch runs, **Then** only help is emitted and status is `0`; neither version-only output nor policy diagnostics occur. [SA-003]
3. **Given** help and `--out report.txt` or `--files licenses`, **When** dispatch runs, **Then** help still goes to stderr, with no report file or export directory created by delivery. [SA-001, SA-003]

### User Story 2 — Identify pinned version (Priority: P2)

An operator queries the program version without scanning.

**Why this priority**: The version identifies the compatibility baseline; preserving its unusual failure status matters to scripts.

**Independent Test**: Invoke version alone and with conflicting policies, without any installed project.

**Acceptance Scenarios**:

1. **Given** `--version` or `-v` and no truthy help, **When** dispatch runs, **Then** stdout is empty, stderr is exactly `25.0.1\n` and exit status is `1`. [SA-002, SA-003]
2. **Given** truthy version, false help and conflicting policy arguments, **When** dispatch runs, **Then** only `25.0.1\n` is emitted to stderr, status is `1`, and policy validation and scanning are skipped. [SA-003]

### User Story 3 — Continue normal invocation (Priority: P3)

An operator invokes the scanner without an early informational request.

**Why this priority**: Establishes a testable boundary for composition with other slices without implementing them here.

**Independent Test**: Supply parsed options and stub policy/scan collaborators; inspect call order and the passed options.

**Acceptance Scenarios**:

1. **Given** false/absent help and version and nonconflicting policies, **When** dispatch runs, **Then** no help/version bytes are emitted and scan initialization receives the parsed options after CLI policy validation. [SA-001, SA-003]
2. **Given** false/absent help and version and truthy `failOn` and `onlyAllow`, **When** dispatch runs, **Then** the F-005 conflict diagnostic in D below goes to stderr, status is `1`, and scan is not called. [SA-003]

### Acceptance mapping — `static-compat-v1`

All scenarios above remain required. Read each diagnostic manifest at its **early CLI** seam: its `argv` is input, sibling `stdout` and `stderr` are immutable expected bytes and `expectedStatus` is the expected integer. Report-rendering fixtures are not invocation or parser oracles. [FX-001]

| Scenarios / additional inputs | Required checks | Baseline / assertion seam |
|---|---|---|
| Story 1.1, `--help`; repeat `-h` | byte-equal stdout/stderr; status `0` | D-help; F-002 alias assertion plus F-001 dispatch |
| Story 1.2; `--help --version --failOn MIT --onlyAllow ISC` | same D-help bytes/status; no policy/scan/render/delivery calls | parsed-option dispatch spy; integration after F-002 |
| Story 1.3; help plus `--out report.txt` or `--files licenses`, absent scan root | same D-help bytes/status; no created files/directories or scan calls | early CLI plus filesystem/collaborator assertions |
| Story 2.1, `--version`; repeat `-v` | byte-equal stdout/stderr; status `1` | D-version; F-002 alias assertion plus F-001 dispatch |
| Story 2.2; version plus conflicting or comma-containing policy values | same D-version bytes/status; no policy warning/scan/render/delivery | early CLI plus call-order assertions |
| Help plus comma-containing policy value | same D-help bytes/status; no warning or downstream calls | early CLI plus dispatch assertion |
| Story 3.1; `{help:false, version:false}` including F-002 negated flags | no F-001 output; policy then scan, with parsed options unchanged | typed-option/call-order assertion; downstream report bytes not required empty |
| Story 3.2; `--failOn MIT --onlyAllow ISC` | D-conflict byte-equal streams/status `1`; no scan | D-conflict / F-005 shared preflight |
| Parser failures before dispatch | preserve failure category, stream and ordering; no guarantee malformed argv reaches help | F-002 contract; historic nopt/Node diagnostic bytes compatible, not asserted identical |

These checks prove compliance with committed static expectations, **not** authenticated source-output equality. Alias, precedence, false-value and no-side-effect assertions supplement rather than invent new captured fixtures. Neither Builder nor tests may generate expected output from target execution, trim bytes or normalize line endings. [SA-006, FX-001]

### Edge Cases

- Presence alone is not the branch test: parsed false help/version do not terminate; nopt negation, abbreviations and malformed-option handling belong to F-002. [SA-002]
- Parsing happens before help/version, so no promise is made that malformed argv bypasses parser failures. Initial module loading also precedes help; no claim is made that source works without its required installed dependencies. [SA-001, SA-002]
- An empty/unavailable scan root must not trigger scan work on an early-exit branch. No consumed positional argument means a positional token is not a source-defined subcommand or scan-root selector; raw token handling belongs to F-002. [SA-001]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST expose `license-checker [options]` without adding subcommands, consumed positional arguments or stdin input. [SA-001]
- **FR-002**: System MUST consume F-002's parsed options, recognizing optional Boolean `help` (`-h`) and `version` (`-v`); it MUST NOT replace parser truthiness with raw-token presence tests. F-002 owns all 25 schema keys, parsing and defaults. [SA-002]
- **FR-003**: System MUST evaluate parsed truthy help before version and emit H with status `0`; it MUST preserve the manual help's order, spaces, omissions and misspellings, not generate it from schema. Static golden requirement: H / D-help byte equality, including aliases and precedence inputs in the acceptance mapping. [SA-002, SA-003, FX-001]
- **FR-004**: With no truthy help, system MUST evaluate truthy version and emit V with status `1`, not conventional success `0`. Static golden requirement: V / D-version byte equality. [SA-003, FX-001]
- **FR-005**: Help/version MUST bypass policy validation, scan initialization, report rendering and delivery, even when output-path or conflicting policy options are present. With neither flag truthy, system MUST validate CLI policy arguments before invoking the scan coordinator with the parsed options. F-005 owns policy semantics and D. [SA-001, SA-003]
- **FR-006**: Callable entry `init(options, callback)` MUST remain a distinct conceptual interface: callback `(inputError, restrictedRecords)`, no argument-default application or CLI help/version dispatch. Discoverable helper contracts are `print`, `asTree`, `asSummary`, `asCSV`, `asMarkDown`, `parseJson`, `asFiles`, direct classifier/candidate modules and args exports; implementations belong to their owning slices. Go API/package mapping is an explicit architecture decision, not an invented Node import ABI requirement. [SA-001, SA-004]
- **FR-007**: The target MUST reproduce the source's two-argument help `console.error` spacing and newline behavior rather than merely equivalent visible text. Replacement of this runtime formatting dependency MUST satisfy H / D-help and V / D-version byte tests now, against committed source-derived files. ANALYSIS Source-Dependency Contracts (Node builtins) and delivery/diagnostics rules define the source calls; Architect MUST document their replacement and F-002's selected nopt contract mapping. No selected implementation or fixture establishes full historical runtime identity. [SA-003, SA-005, SA-006, FX-001]

### Output Contract

**Golden baseline:** committed `diagnostics/D-help/{stdout,stderr}`, `D-version/{stdout,stderr}` and shared `D-conflict/{stdout,stderr}` under [source-derived fixtures](../fixtures/source-derived/README.md), with statuses in each manifest, are the exact static acceptance files. H/V/D below transcribe their source-defined construction and literals from ANALYSIS delivery/diagnostics. They are **not observed output or authenticated goldens**. B-001's authenticated-parity gate is expressly waived, not resolved; B-002 selects `static-compat-v1`, not a recovered runtime/lockfile. There are no report fields, records, sentinels or collection aggregation in this slice. [SA-003, SA-006, FX-001]

**Profile:** POSIX paths, UTF-8, generated LF, non-TTY, color false and DEBUG disabled by default. Source application order and the versioned documentary contracts in ANALYSIS remain authoritative (F-002 nopt reference `4.0.1`); these are selected contract references, not an installed dependency lock. Summary first-appearance tie order and other dependency profiles are shared baseline choices, not F-001 transformations. Runtime inspection/stack/errno, debug decoration and automatic color remain compatible limitations owned by their slices, with structural assertions rather than invented historical bytes. [SA-006, FX-001]

H is defined using the exact source usage array U (each quoted entry is one string):

```text
[
  '',
  '   --production only show production dependencies.',
  '   --development only show development dependencies.',
  '   --unknown report guessed licenses as unknown licenses.',
  '   --start [path of the initial json to look for]',
  '   --onlyunknown only list packages with unknown or guessed licenses.',
  '   --json output in json format.',
  '   --csv output in csv format.',
  '   --csvComponentPrefix column prefix for components in csv file',
  '   --out [filepath] write the data to a specific file.',
  '   --customPath to add a custom Format file in JSON',
  '   --exclude [list] exclude modules which licenses are in the comma-separated list from the output',
  '   --relativeLicensePath output the location of the license files as relative paths',
  '   --summary output a summary of the license usage',
  '   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list',
  '   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list',
  '   --direct look for direct dependencies only',
  '   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list',
  '   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list',
  '   --excludePrivatePackages restrict output to not include any package marked as private',
  '',
  '   --version The current version',
  '   --help  The text you are reading right now :)',
  ''
]
```

| Branch / worked input | stdout | Exact stderr contract (escaped LF) | Status |
|---|---|---|---|
| H: `--help --version` | `''` | `'license-checker@25.0.1\n' + U.join('\n') + ' ' + '\n' + '\n'` | `0` |
| V: `-v` | `''` | `'25.0.1\n'` | `1` |
| D: `--failOn MIT --onlyAllow ISC`, no help/version | `''` | `'--failOn and --onlyAllow can not be used at the same time. Choose one or the other.\n'` | `1` |
| Normal: no help/version and valid policies | no F-001 bytes | no F-001 bytes; downstream output is not constrained to empty | downstream |

H emission order: banner first, then joined U. The first and last empty U entries are significant; each option has exactly three leading ASCII spaces; `--help` has two spaces before `The`. H ends in `\n \n\n` after the last nonempty usage line. No ANSI, sorting, localization, file redirect or platform-newline substitution is specified by these calls. Help intentionally omits `markdown`, `files`, `color`, `customFormat`. D is an F-005/F-008 shared literal, not a second policy implementation. All examples are source-derived, unexecuted. [SA-002, SA-003]

### Algorithm Fidelity

Complete ordered application dispatch table (after parser/default processing): [SA-001, SA-003]

| Order | Condition | Action / next state |
|---|---|---|
| 1 | truthy `help` | emit H; exit `0` |
| 2 | otherwise truthy `version` | emit V; exit `1` |
| 3 | otherwise truthy `failOn` AND truthy `onlyAllow` | F-005 emits D; exit `1` |
| 4 | otherwise selected `failOn || onlyAllow` truthy and contains `,` | F-005/F-008 warning, then continue |
| 5 | fallback, including after warning | invoke coordinator; downstream callback diagnostics/render/delivery |

Step 4 warning is exactly `'Warning: As of v17 the --' + argName + ' argument takes semicolons as delimeters instead of commas (some license names can contain commas)\n'`, where `argName` is `failOn` if truthy, otherwise `onlyAllow`; this is a shared diagnostic contract, not a warning emitted on help/version. Source dependencies: nopt parsing is owned by F-002; Node `console.error` formatting and `process.exit` semantics underlie H/V. No license classification/normalization algorithm belongs to F-001. Target dependency choices remain with Architect and must implement the selected B-002 compatibility contracts rather than assume historical versions. [SA-002, SA-003, SA-005, SA-006]

## Success Criteria *(mandatory)*

- **SC-001**: All independently listed dispatch scenarios pass with exact statuses, stream routing and zero downstream scan/render/delivery calls on early exits. [SA-003]
- **SC-002**: Manual-help transcription covers all 24 U entries in exact order, including all empty entries and supported-option omissions; both aliases and both long spellings are covered by tests. [SA-002, SA-003]
- **SC-003**: All deterministic cells in the acceptance mapping MUST compare actual target stdout/stderr byte-for-byte against the committed D-help/D-version/D-conflict files, with exact manifest statuses, including the listed aliases, precedence, policy and destination edge inputs. False/negated flags, normal dispatch and declared parser/runtime limitations MUST pass typed-value, stream, order, category and side-effect assertions at their defined seams. This is the measurable byte-level **static compatibility** baseline, not a differential historical-parity claim. No expected bytes may be authored from target output. [SA-006, FX-001]

## Assumptions

- The source package version `25.0.1`, not the future Go application's release version, is the compatibility value specified by V and H; any branding/version change requires an explicit conformance decision. [SA-001, SA-003]
- Valid parsed-option fixtures can test F-001 independently; integration with F-002 and later slices is reconciled through shared contracts, not fabricated implementations. [SA-005]
- No source installation, execution or source-test execution is authorized. Static transcriptions do not authenticate runtime captures; live differential remains a maintainer-only, out-of-flow step. [SA-005]

## Declared Limitations and Architecture Handoff

1. **B-001 — authenticated-parity gate waived, not resolved:** User expressly approved source-derived fixtures without guaranteed byte parity. Authenticated captures remain absent; no additional capture or user answer is required for compatible implementation. Historical byte identity remains unproven. [SA-006, FX-001]
2. **B-002 — selected baseline, not recovered provenance:** `static-compat-v1` and the acceptance mapping now define implementation acceptance. Exact historic Node/resolved dependencies remain unknown. Architect must document implementation choices and compatible limitations; a selected profile is not a recovered lockfile or proof of historical identity. [SA-006, FX-001]
3. **Go callable surface:** Architect must map the discoverable callable contracts into a Go package/API and document conformance, rather than silently dropping them or promising Node ABI compatibility. This does not block writing F-001 or prescribe another slice's implementation. [SA-001, SA-004]

### Conformance Matrix

| Behavior | Intended conformance | Current evidence / decision |
|---|---|---|
| Help/-h, version/-v, both flags, policy combinations and output destinations | compatible to historical source; identical to static fixtures at early CLI seam | D-help/D-version byte checks plus status, precedence and no-side-effect assertions; aliases additionally tested through F-002 |
| No early flags / false or negated flags; policy conflict | identical application behavior contracts; compatible historical runtime | Typed/call-order assertions; D-conflict fixed bytes/status shared with F-005 |
| Callable boundary | identical conceptual behavior contracts; compatible Go surface | Composed with owning slices; Go surface mapping remains Architect's explicit decision |
| Parser dependency/runtime identity and malformed argv diagnostics | compatible under static-compat-v1 | B-002 documentary profile, not recovered lockfile; assert category/stream/timing, not historic stack bytes; no functionality dropped |
| Source installation or live differential by agents | out-of-scope | Prohibited; manual maintainer step only |

This explicitly approved compatibility baseline supersedes obsolete strict-parity blockers. It establishes neither historical byte parity, inherited architecture approval nor a phase PASS. Source installation/execution remains forbidden; any final live differential is manual and out-of-flow. [SA-006]
