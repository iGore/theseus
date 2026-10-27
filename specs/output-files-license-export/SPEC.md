# Feature Specification: Output Files and License Export (F-007)

**Created**: 2026-10-26  
**Status**: Draft — source-derived `static-compat-v1` acceptance; historical byte parity explicitly waived  
**Input**: User description: "Write specs/output-files-license-export/SPEC.md F007. Files>out>stdout formatting semantics mkdir/copy/warnings/scoped unsafe names/cwd reads, no unauthorized hardening changes. Go target."

## Scope

Implement only [USE-CASES.md F-007](../USE-CASES.md): delivery of an already rendered report or export of original per-package license bytes. CLI rendering precedes delivery; the callable `asFiles(records, outDir)` helper performs export without rendering. F-006 owns rendering, mode selection, color/key mutation and field layout; F-004 supplies records and `licenseFile`; F-002 owns parsed path options. F-008 owns broader diagnostics/error presentation. This Go rewrite MUST preserve these composition boundaries and the observable delivery behavior below. [SA-001..005]

No installer, source execution, new security policy, license-text normalization, NOTICE export, report schema redesign, or atomic/transactional output is in scope.

### Source references

All paths refer to pinned source commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`.

| ID | Evidence |
|---|---|
| SA-001 | [ANALYSIS.md](../ANALYSIS.md), F-007/F-008/F-009 delivery paragraph; E-002, `source/bin/license-checker:74-104`: render before destination, precedence and writes |
| SA-002 | Analysis E-004, `source/lib/index.js:610-627`: complete `asFiles` algorithm; independently confirmed by CodeGraphContext `find_code('asFiles', repo_path='/workspace')` on 2026-10-26 |
| SA-003 | Analysis Input-Field Inventory rows `export input record.licenseFile` and `cwd`; Output Field Contract / Whitespace / encoding / output channels |
| SA-004 | Analysis Source-Dependency Contracts / mkdirp (^0.5.1), builtins: recursive directories, umask, existing directories, errors, raw Buffer vs UTF-8 strings |
| SA-005 | Analysis F-006 algorithms, Output Field Contract ordering, `source/bin/license-checker:74-94,107-109`: renderer/key-mutation seam |
| SA-006 | Analysis E-007, `source/tests/test.js:669-685`: normal export filename assertion; Golden Output Snippets G-002..005 and files/out coverage gap |
| SA-007 | Analysis Gaps/Risk Map/Open Questions B-001, B-002, Q4; R-007, R-010, R-011; USE-CASES F-007 |
| SA-008 | [SPECS.md — Superseding user decision](../SPECS.md#superseding-user-decision--source-derived-compatibility); explicit approval of source-derived fixtures without guaranteed historical byte parity supersedes earlier strict-parity blocker text |
| SA-009 | Analysis Compatibility Baseline/Fixture Coverage, [fixture README](../fixtures/source-derived/README.md), [report manifest](../fixtures/source-derived/manifest.json), [coverage matrix](../fixtures/source-derived/coverage.json): `static-compat-v1`, raw `.report` versus `.stdout` bytes and additional structural assertions |
| SA-010 | [Export manifest](../fixtures/source-derived/exports/manifest.json), binary `exports/input/LICENSE.bin` and `exports/expected/@scope/pkg@1.0.0-LICENSE.txt`; [missing-export diagnostic manifest](../fixtures/source-derived/diagnostics/D-missing-export/manifest.json) and its `stdout`/`stderr` files; source-derived, not executed captures |

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Deliver the selected report (Priority: P1)

An operator saves a report without stdout's extra newline, or prints it when no destination is selected.

**Why this priority**: Destination selection and bytes define the basic report-delivery contract.

**Independent Test**: Inject deterministic rendered strings and options; compare file bytes and stdout bytes without scanning packages.

**Acceptance Scenarios**:

1. **Given** rendering returns CSV string `"module name","license","repository"` and truthy `out=nested/report.csv` with no `files`, **When** delivery occurs, **Then** missing parent directories exist, the file contains exactly that string with no LF, and no report is written to stdout. [SA-001, SA-003, SA-006]
2. **Given** formatted JSON is `{}\n` and neither destination is truthy, **When** delivery occurs, **Then** stdout bytes are `{}\n\n`. Here and below `\n` denotes byte `0A`, not two literal characters. [SA-001, SA-003]
3. **Given** `files=licenses`, `out=report.json`, and a renderer that fails, **When** the CLI pipeline runs, **Then** rendering is attempted first and fails before either export or report writing begins. [SA-001]
4. **Given** both `files` and `out` are truthy and rendering succeeds, **When** delivery occurs, **Then** only license export runs, `out` is neither created nor overwritten, and report stdout is empty. [SA-001]
5. **Given** any mode cell listed in the source-derived report manifest and its committed `.report` bytes with `<ROOT>` substituted consistently, **When** delivery uses only `out`, or neither destination, **Then** the file equals `.report` byte-for-byte with empty report stdout, or stdout equals the paired `.stdout` byte-for-byte respectively; the latter is exactly `.report` plus `0A`, and stderr/status match that cell. [SA-009]

### User Story 2 — Export original license files (Priority: P2)

An operator collects original bytes under package-derived filenames, including scoped packages, without substituting derived `licenseText`.

**Why this priority**: Original license evidence is useful independently of any report format.

**Independent Test**: Call the export seam on an ordered record set and temporary files containing binary/CRLF bytes; compare paths and bytes.

**Acceptance Scenarios**:

1. **Given** `abbrev@1.0.9` has an existing license file containing hex `00 FF 0D 0A 41`, **When** exported to `licenses`, **Then** `licenses/abbrev@1.0.9-LICENSE.txt` contains exactly `00 FF 0D 0A 41`, replacing any old content, with no appended LF. [SA-002, SA-004, SA-006]
2. **Given** key `@scope/pkg@1.0.0` and an existing license file, **When** exported to `licenses`, **Then** necessary directories are created and bytes are written to `licenses/@scope/pkg@1.0.0-LICENSE.txt`. [SA-002]
3. **Given** cwd is `C`, scan root is `C/project`, and `licenseFile` is `LICENSE`, with different contents at `C/LICENSE` and `C/project/LICENSE`, **When** export runs, **Then** bytes come from `C/LICENSE`. [SA-002, SA-003]
4. **Given** an empty record set and nonexistent output directory, **When** callable export runs, **Then** the directory is still created and there are no license writes or missing-file warnings. [SA-002, SA-004]
5. **Given** the export manifest's scoped record, substituted `<CASE>` and `<DEST>`, its binary input and both destination options, **When** the CLI renders successfully then delivers, **Then** `<DEST>/@scope/pkg@1.0.0-LICENSE.txt` equals both committed binary input and committed expected file byte-for-byte, `<IGNORED>` stays absent, stdout/stderr are empty and status is `0`. [SA-001, SA-010]

### User Story 3 — Preserve partial success and missing-file diagnostics (Priority: P3)

An operator receives warnings for absent license paths while other packages continue exporting.

**Why this priority**: Sparse license discovery must not suppress usable evidence.

**Independent Test**: Export ordered records with absent paths, dangling links and valid files; capture stderr and side effects. Inject synchronous filesystem failures separately.

**Acceptance Scenarios**:

1. **Given** ordered keys `a@1`, `b@1`, `c@1` where `a` lacks `licenseFile`, `b` names a nonexistent file, and `c` names an existing file, **When** export runs, **Then** stderr is exactly `no license file found for: a@1\nno license file found for: b@1\n`, `c` is copied and no placeholder files are written for `a` or `b`. [SA-002]
2. **Given** the first record has already been copied and reading a later existing path fails, **When** export reaches that path, **Then** the error propagates, subsequent records are not processed, and the first copy remains; the failure is not converted to a missing-file warning. [SA-002, SA-004]
3. **Given** `D-missing-export`'s `alpha@1.0.0` record with no `licenseFile`, **When** exporting, **Then** stdout equals its empty `stdout` fixture, stderr equals its committed `stderr` bytes `no license file found for: alpha@1.0.0\n`, status is `0`, and no license file is synthesized. [SA-010]

### Edge Cases

- Truthy existing directory as `licenseFile`: existence check passes; a read failure propagates rather than warning. Symlinks follow source `existsSync`/read behavior; a dangling link takes the missing branch. [SA-002, SA-004]
- Unsanitized key `../escape@1` with output `sandbox/licenses` yields `sandbox/escape@1-LICENSE.txt`. Test only inside a disposable sandbox; do not sanitize, reject, flatten, or enforce containment without Q4 approval. [SA-002, SA-007]
- Export consumes keys after F-006 key mutation, not original identities. CLI color eligibility remains `args.color && !args.out && !(args.csv || args.json || args.markdown)`; `files` alone does not disable it. Scoped key splitting/deletion/ANSI quirks are F-006 behavior and MUST NOT be repaired at delivery. Use `color/manifest.json` for selected mutation assertions; automatic environment color and full styled filenames remain compatible-only, not historical byte claims. [SA-005, SA-007, SA-009]
- An initial mkdir failure prevents processing; a later mkdir/write failure leaves earlier changes intact. No cleanup/rollback. [SA-002, SA-004]

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: CLI MUST complete F-006 rendering before evaluating destinations, including when exporting licenses; MUST choose first truthy `files`, else truthy `out`, else stdout. Example: `files=L,out=R` selects only `L`; renderer failure produces no delivery side effects. [SA-001]
- **FR-002**: Report-file delivery MUST recursively create `dirname(out)` and write the formatted string as UTF-8, replacing existing content and adding no bytes. Stdout MUST append exactly one LF to that same string. Example: `{}\n` becomes file `{}\n` or stdout `{}\n\n`. Preserve all F-006 indentation, order, escapes and embedded newlines; compare each manifest mode cell against its committed `.report`/`.stdout` files under the substitution contract below. [SA-001, SA-003, SA-009; G-002..005]
- **FR-003**: Callable export MUST create `outDir` even for zero records, then traverse records using source `Object.keys` order. For each truthy existing `licenseFile`, MUST read raw bytes, form `path.join(outDir, key + "-LICENSE.txt")`, create its parent directories and overwrite that path with unchanged bytes. Example: `@scope/pkg@1` maps to `L/@scope/pkg@1-LICENSE.txt`; `00 FF` remains `00 FF`. Export manifest input and expected binary files are the normative byte-equality baseline. [SA-002, SA-004, SA-006, SA-010]
- **FR-004**: For a falsy `licenseFile` or failed existence check, export MUST emit exactly `no license file found for: ` + key + LF on stderr and continue. Example: `{ "a@1": {} }` produces `no license file found for: a@1\n` and no copy. No synthesized license bytes or fallback to `licenseText`/NOTICE. Compare `D-missing-export` streams/status exactly. [SA-002, SA-010; diagnostic literal static baseline below]
- **FR-005**: Relative export reads MUST use cwd, not scan root; output paths MUST retain source join/normalization and unsanitized keys, including nested scoped names and `..`. Example: cwd `C`, `licenseFile=LICENSE` reads `C/LICENSE`; key `../x@1`, destination `sandbox/L` writes `sandbox/x@1-LICENSE.txt`. Delivery MUST NOT undo F-006 key mutation or add hardening without explicit Q4 approval. [SA-002, SA-003, SA-005, SA-007]
- **FR-006**: Directory creation MUST match Analysis mkdirp contract: recursive creation, existing-directory no-op, default permissions `0777 & (~umask)`, synchronous failure propagation. Reads/writes MUST propagate failures, stop processing, and leave earlier side effects intact. Example: success for `a` followed by read failure for `b` leaves `a` and never processes `c`. Go dependency/reimplementation selection belongs to Architect; `static-compat-v1` tests error category, timing and partial effects, not exact historic Node errno/stack text. [SA-002, SA-004, SA-007, SA-009]

### Output Contract

**Golden baseline and provenance**: `static-compat-v1` committed expected bytes are normative compatibility goldens, not authenticated source captures. The report manifest pins per-mode `.report`, `.stdout`, `.stderr`, byte lengths and SHA256; export and diagnostic manifests pin binary paths and stream/status expectations. B-001 is waived as an authenticated-parity gate, not authenticated or resolved. These fixtures supersede the earlier absence of delivery fixtures, not their provenance. Analysis G-002..005 remain static renderer fragments; G-002 verbatim:

```text
"module name","license","repository"
"abbrev@1.0.9","ISC","https://github.com/isaacs/abbrev-js"
```

Source test `tests/test.js:684` asserted only the normal filename. The newly committed source-derived fixtures now supply compatibility byte expectations without pretending that an original execution occurred. Every output FR uses SA-009/SA-010's baseline plus the source rules. These are exact static literals from that algorithm:

```javascript
outFileName = moduleName + "-LICENSE.txt";
console.warn("no license file found for: " + moduleName);
```

| Baseline | Required comparison / precedence |
|---|---|
| Every `manifest.json` case/mode cell actually listed | `out` file = `cases/<id>/expected/<mode>.report`; no-destination stdout = paired `<mode>.stdout` = report bytes + `0A`; paired stderr/status as specified |
| `exports/manifest.json` | `<DEST>/@scope/pkg@1.0.0-LICENSE.txt` = `exports/input/LICENSE.bin` = `exports/expected/@scope/pkg@1.0.0-LICENSE.txt` byte-for-byte: hex `22 72 61 77 22 0D 0A 00 FF 0A`; `files` wins over `out=<IGNORED>`; ignored report absent, stdout/stderr `''`, status `0` |
| `diagnostics/D-missing-export/manifest.json` | stdout = committed `stdout` (`''`); stderr = committed `stderr` (`no license file found for: alpha@1.0.0\n`); status `0` |

Resolve paths relative to `fixtures/source-derived/`; substitute `<ROOT>` consistently in inputs and expected bytes, `<CASE>` with fixture directory, `<DEST>` with temporary export destination and `<IGNORED>` with the ignored report path. Manifest hashes describe original tokenized bytes; compare substituted copies, never regenerate expectations from target output. No trimming, key sorting, CR/LF conversion, UTF-8 decoding of binary fixtures, or blanket ANSI removal. Fixture coverage is a practical matrix, not an exhaustive Cartesian or executed-source coverage claim. [SA-008..010]

| Output | Exact presence/order/value |
|---|---|
| Report file | Only `!files && out`; entire F-006 formatted string, unchanged; no new fields |
| Report stdout | Only `!files && !out`; formatted string followed by `0A` |
| License file | Only `files` and truthy existing path; name `<key>-LICENSE.txt`; bytes equal input bytes |
| Missing warning | Each missing branch, in record enumeration order; `no license file found for: <key>` + `0A`; stderr |
| Export report | Absent; no report stdout or report-file write; independent F-008 diagnostics may still occur |

Field order/presence and sentinels such as `UNKNOWN`/`UNLICENSED` are unchanged F-006 input/output, not export-generated fields. Export has no record schema, indentation or aggregation; keys use JS own enumeration (canonical integer keys first numerically, then other strings in insertion order), with no new sort. [SA-002, SA-003, SA-005]

| Mode | Formatted string / report file ending | Stdout ending |
|---|---|---|
| JSON | two-space indentation; one terminal LF | two terminal LFs |
| CSV | LF between rows; no terminal LF | one appended LF |
| Markdown | helper LF joins; CLI adds one terminal LF | two terminal LFs |
| Tree / summary | LF per rendered line; empty result `''` | append LF; nonempty normally two terminal LFs; empty `0A` |
| License export | original bytes, including any CRLF/NUL/invalid UTF-8; no conversion or appended bytes | no report stdout |

This table is the Analysis line-ending contract and is exercised by the paired committed static files, not authenticated runtime captures. [SA-003, SA-009]

### Algorithm Fidelity

The complete ordered delivery/export rule table is normative; there is no classification or normalization of license text in this slice. [SA-001..005]

| Step | Condition | Action / fallback |
|---|---|---|
| 1 | CLI path | Receive post-color records; render via F-006 first (JSON > CSV > Markdown > summary > tree) |
| 2 | truthy `files` | Run export steps 5–9; ignore `out`; no report stdout |
| 3 | otherwise truthy `out` | mkdir parent, UTF-8 write formatted string; finish |
| 4 | otherwise | stdout formatted string + LF; finish |
| 5 | export, including callable helper | mkdir `outDir`; obtain `Object.keys(records)` |
| 6 | each key | read `record.licenseFile`; evaluate truthy path then existence |
| 7 | truthy and exists | read bytes; append `-LICENSE.txt` to full key; join destination; mkdir parent; write bytes |
| 8 | otherwise | warn literal prefix + key + LF on stderr; no file |
| 9 | each successful/missing branch | continue in order; synchronous mkdir/read/write failure instead propagates immediately, no rollback |

Replicated dependencies: `mkdirp.sync`, Node `fs.existsSync`/Buffer reads/writes, `path.join`/`dirname`, `Object.keys`, and console newline behavior; contracts are Analysis Source-Dependency Contracts / mkdirp, builtins and Output Field Contract. FR-002..006 and Stories 1..3 exercise them. Architect MUST record its Go implementation choices and any compatibility limits; no architecture decision or hardening approval is supplied here. [SA-004, SA-007]

### Key Entities

- **Ordered record set**: post-filter/post-color package-key-to-record collection; optional `licenseFile` is the only per-record export input.
- **Formatted report**: F-006 string, including its already chosen line endings.
- **Delivery options**: parsed `files` and `out` paths with presence/truthiness preserved; cwd is process environment, not scan root.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All independently testable scenarios pass, including binary bytes, scoped/escaping keys confined to a test sandbox, cwd mismatch, empty records, missing warnings, overwrite and partial failure.
- **SC-002**: For each of the five modes, test destination combinations neither/files/out/both; verify renderer-before-delivery, suppression and exact newline operation. Default/custom/component renderer variants use F-006 fixtures without reinterpretation.
- **SC-003**: Target output MUST be byte-identical to every applicable committed `static-compat-v1` mode cell's report/stdout/stderr expectations and to the scoped binary export and missing-warning expectations. Include missing fields, private records, file-only discovery and uncommon license records supplied by the report matrix without changing their bytes. This is differential equality against **source-derived compatibility fixtures**, not guaranteed parity with historical source execution. Never regenerate expected bytes from target output. [SA-008..010]
- **SC-004**: Additional tests MUST cover cwd-versus-scan-root reads, missing/dangling paths, existing-directory read errors, recursive mkdir/overwrite, empty export, record enumeration, sandboxed escaping keys, partial IO failures and render-before-delivery across the five modes and neither/files/out/both destinations. The compact export fixture does not waive these structural assertions or full functionality. No agent installs/runs source; final live differential remains manual/out of flow, not a gate. [SA-001..005, SA-007..010]

## Conformance Matrix

| Surface | Required target conformance | Current evidence status |
|---|---|---|
| All listed report mode cells, `out` vs stdout | identical to committed static expectations | `.report`/`.stdout`/`.stderr` manifest bytes; historical parity waived |
| Scoped binary export, files-over-out, missing warning | identical to committed static expectations | export and D-missing-export manifests; binary equality and exact streams/status |
| Full destination/order/cwd/unsanitized-path/mkdir/partial-failure functionality | compatible source behavior required | source rules plus structural assertions; fixture subset does not reduce scope |
| Native errors, runtime paths, F-006 styled-key/environment seam | compatible under `static-compat-v1` | POSIX, UTF-8 reports, LF, non-TTY/color false/debug off except explicit fixtures; documentary mkdirp 0.5.1 and builtin contracts, not recovered runtime; no exact historical errno/stack or full ANSI guarantee |
| Historical mode×flag×edge byte identity | compatible baseline only; unproven | B-001 authenticated-parity gate explicitly waived; B-002 historical installation unknown |
| Export sanitization/containment/atomicity additions | out-of-scope change, not approved | Q4 remains open; source quirks preserved |

Compatibility acceptance is explicitly authorized by SA-008; none of these rows authorizes dropping functionality or silently hardening export paths. Architect MUST document package/reimplementation choices against the Analysis Source-Dependency Contracts; historical installation provenance is not a prerequisite to this selected baseline.

## Assumptions and Open Decisions

- Upstream stages supply ordered records and formatted strings; delivery adds no scan defaults or new record fields. Callable export need not run a renderer. [SA-001..005]
- **B-001 (waived, not authenticated)**: The explicit superseding approval accepts source-derived fixtures without guaranteed historical byte parity; earlier strict blocker statements in coordination/inventory text are historical. No captures were recovered and no phase PASS is implied. No further approval is needed for this acceptance basis. [SA-007..010]
- **B-002 (chosen baseline, not recovered installation)**: `static-compat-v1` selects POSIX paths, UTF-8 reports, generated LF, non-TTY, color false and debug disabled except explicit fixtures. Versioned documentary dependencies are contract references, not a recovered Node/dependency lock. Architect must document full implementation choices and listed compatibility limits; historical error/styled bytes remain unproven, not a planning blocker. [SA-007, SA-009]
- **Q4 (security decision)**: No permission to harden unsanitized names or cwd-relative reads. Any proposed containment/rejection or name correction requires an explicit declared behavioral difference, not a silent Go port fix. [SA-007]
