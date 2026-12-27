# Feature Specification: Output Delivery and Callback Diagnostics

**Created**: 2026-12-27  
**Status**: Draft  
**Input**: F-010 — Output delivery and callback diagnostics.

## Scope

Consume F-002 options, the F-007 selected map and callback error after F-008 policy, transform keys where required, request the F-009 report, then deliver it or copy license bytes. F-009 owns renderer algorithms and F-008 owns pre-callback policy exits; F-001 owns help/version. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Deliver a report (Priority: P1)

An auditor prints a report or writes it to a file. **Why this priority**: it makes scan results available. **Independent Test**: use the `/scan` fixture and compare every byte in the complete examples below.

1. **Given** `/scan`, JSON and no output path, **When** the callback succeeds, **Then** stdout is the complete JSON example below with two final LF bytes, stderr is empty and exit is 0. [SA-002] [SA-003]
2. **Given** the same invocation and `--out /export/report.json`, **When** delivered, **Then** the file is that exact JSON with one final LF, stdout and stderr are empty, and exit is 0. [SA-002] [SA-003]
3. **Given** an empty pre-exclusion selection and `--json --no-color`, **When** the callback receives `Error('No packages found in this path..')` and `{}`, **Then** stdout is `"{}\n\n"`, stderr is `"Found error\nError: No packages found in this path..\n"`, exit 0. [SA-002]
4. **Given** the default and prefixed `/scan` inputs in the complete delivery examples below, **When** using stdout or `--out`, **Then** each sink contains exactly its specified report bytes and the specified streams and status. [SA-003]

### User Story 2 - Gather license files (Priority: P2)

An auditor copies available license bytes while being warned about missing sources. **Why this priority**: copied evidence is useful independently of report output. **Independent Test**: compare all copied bytes and ten warnings in the `/scan` example below.

1. **Given** `/scan` and `--files /export --out /export/report.json`, **When** delivered, **Then** three exact files and ten warnings match the copy example, no report file is created, stdout is empty, exit 0. [SA-003]
2. **Given** cwd `/other`, relative `licenseFile:"node_modules/alpha/LICENSE"` and no such file under `/other`, **When** copying, **Then** stderr is `"no license file found for: alpha@1.0.0\n"` and no copy is written even if `/scan/node_modules/alpha/LICENSE` exists. With cwd `/scan`, it is copied. [SA-002]
3. **Given** key `@scope/pkg@1.0.0`, source `/scan/node_modules/alpha/LICENSE`, and output `/export`, **When** copied without key coloring, **Then** `/export/@scope/pkg@1.0.0-LICENSE.txt` contains the exact alpha bytes in the fixture, with scope directory created. [SA-002]

### User Story 3 - Preserve color and failure semantics (Priority: P3)

An auditor receives the same styled keys and diagnostics as the source. **Why this priority**: formatting and error behavior must not silently change the set of records. **Independent Test**: use the deterministic key and sink-error examples below.

1. **Given** `{ "alpha@1.0.0": {licenses:"MIT"} }`, `color:true`, no `out`, no JSON/CSV/Markdown and enabled Chalk, **When** keys are transformed, **Then** the sole key is `"\u001b[34malpha\u001b[39m\u001b[2m@\u001b[22m\u001b[32m1.0.0\u001b[39m"`. With `out` truthy it stays `"alpha@1.0.0"`. [SA-002] [SA-004]
2. **Given** that map, `color:true`, no `out` or format flag, but Chalk disabled, **When** keys are transformed, **Then** the result is `{}` because assignment and deletion use the same key. `files` alone does not inhibit this transformation. [SA-002]
3. **Given** the controlled directory failure below, **When** delivering to `/export/report.json`, **Then** stdout is empty and the process fails with the specified system error, without a report. [SA-002] [SA-005]
4. **Given** the controlled copy-read failure below, **When** copying reaches kappa, **Then** alpha's earlier copy and five warnings remain, stderr and exit match the complete example, and local is not visited. [SA-005]
5. **Given** the controlled copy-write failure below, **When** copying reaches kappa, **Then** alpha's earlier copy remains, kappa's target remains a directory, stderr and exit match the complete example, and local is not visited. [SA-005]
6. **Given** the controlled report-write failure below, **When** the report target is an existing directory, **Then** the parent is accepted, stdout remains empty, and stderr and exit match the complete example. [SA-005]
7. **Given** the named color-enabled `/scan` summary fixture below, **When** delivering to stdout or `--out`, **Then** the complete ANSI bytes, streams, and exit match the examples below. [SA-002] [SA-004]

### Edge Cases

- Report rendering precedes all sinks, even `files`; a renderer exception prevents sink creation. [SA-002]
- Empty `files` map still creates the destination directory; a missing file warns and processing continues. Existing destination files are replaced, without transaction or rollback. [SA-002] [SA-005]
- Callback error is not an early return. A later renderer or sink failure can follow the two error lines; debug messages are separate and may already have appeared. [SA-002]

## Requirements

### Functional Requirements

- **FR-001**: MUST, for truthy callback error, emit `Found error\n` then the error through `console.error` semantics, and continue; falsy error emits neither. The no-packages example above is exact. [SA-002]
- **FR-002**: MUST rekey only when `color && !out && !(csv || json || markdown)`; summary and files do not suppress it. Snapshot keys, split each at `@`, apply Chalk blue to part 0, dim to `@`, green to part 1, assign new key then delete old, sequentially; preserve collisions and order effects. Examples below cover enabled, disabled and scoped cases. [SA-002] [SA-004]
- **FR-003**: MUST compute the complete F-009 report before sink dispatch even when copying. `--json --csv` selects JSON but CSV affects upstream license text; see `specs/report-rendering/SPEC.md` § Mixed flags. [SA-003]
- **FR-004**: MUST choose first truthy `files`, else `out`, else stdout. For stdout, console logging appends exactly one LF to the report; for `out`, recursively create dirname and write report UTF-8 verbatim, replacing existing file. Examples and every format's complete output are below. [SA-002] [SA-003]
- **FR-005**: MUST match indexed mkdirp 0.5.6: resolve destination, recursively create with mode `0777` subject to umask, accept existing directories, rethrow original error when creation/stat cannot establish a directory. Example `/export` already a directory succeeds; regular file fails as below. [SA-005]
- **FR-006**: MUST create `files` directory first, visit `Object.keys` order, check each truthy `licenseFile` with exists, read source as bytes, create destination parent, write unchanged bytes to `path.join(files,moduleName + "-LICENSE.txt")`, replacing files. Resolve relative source from cwd. Missing/falsy path emits exact warning and continues; input bytes and outcomes are below. [SA-002] [SA-006]
- **FR-007**: MUST propagate mkdir/read/write errors without application-authored replacement or rollback, retaining prior successful writes and warnings; copy existence is not a readability or regular-file check. Preserve the controlled mkdir, report-write, copy-read, copy-write and permission-denial outcomes below. [SA-002] [SA-005]
- **FR-008**: MUST preserve both source assertions TC-001 and TC-002 under their historical inputs; TC-002 does not assert source bytes. [SA-007]
- **FR-009**: MUST match Chalk 2.4.2/supports-color 5.5.0 key styling and capability behavior in `ANALYSIS.md` § Source-Dependency Contracts, Chalk, including independent `args.color` and library-enabled state; see key examples. F-007 sentinel coloring is not suppressed by `out`. [SA-004]

### Output Contract

Report fields and exact order are F-009: outer package ID, then `licenses`, optional `private`, `repository`, `url`, `publisher`, `email`, `dependencyPath`, custom keys, `path`, `licenseFile`, `licenseText`, `copyright`, `noticeFile`, as conditionally inserted by F-007; integer keys enumerate first. Sentinels include `UNKNOWN`, `UNLICENSED`, `Apache*`, `MIT*`, `ISC*`, `undefined` where F-009 specifies them. The complete format examples at the end of this file are normative, including every field and line. [SA-002] [SA-003]

| Renderer | File report ending | stdout ending | Order |
|---|---|---|---|
| JSON | `\n`, indentation 2 spaces | `\n\n` | selected/rekeyed own-key order |
| CSV | no final LF | `\n` | selected/rekeyed own-key order; header and fields shown below |
| Markdown | `\n` | `\n\n` | selected/rekeyed own-key order |
| Tree | each line `\n` | one extra `\n` | selected/rekeyed own-key order |
| Summary | each line `\n` | one extra `\n` | count descending, ties initial JS enumeration with stable sort; integer keys may re-enumerate first |

Empty JSON file `"{}\n"`, stdout `"{}\n\n"`; empty CSV still emits the selected header, with no report terminal LF and one stdout LF: default `"\"module name\",\"license\",\"repository\""`, prefixed default `"\"component\",\"module name\",\"license\",\"repository\""`, custom `"\"module name\",\"description\",\"audit\",\"licenseModified\",\"publisher\""`, prefixed custom `"\"component\",\"module name\",\"description\",\"audit\",\"licenseModified\",\"publisher\""`. Empty Markdown file `"\n"`, stdout `"\n\n"`; empty tree/summary file `""`, stdout `"\n"`. Warnings are stderr, never included in files. Copy file bytes are untouched, including terminal LF. [SA-002] [SA-003]

### Algorithm Fidelity

1. Log callback error if truthy and continue. [SA-002]
2. If the FR-002 predicate holds, snapshot `Object.keys(json)`, then for each key `parts=key.split('@')`, `newKey=chalk.blue(parts[0])+chalk.dim('@')+chalk.green(parts[1])`, set `json[newKey]=json[key]` then delete `json[key]`. No alternate scoped-name handling. If condition false, identity. [SA-002]
3. Select and compute F-009 report in order JSON, CSV, Markdown, summary, tree; no sink bypasses this step. [SA-003]
4. If `files` truthy, call `asFiles`; otherwise if `out` truthy create parent and write exact report; otherwise print report plus LF. A nonempty `out` prevents key coloring even when `files` wins. [SA-002]
5. `asFiles` creates output directory before iterating; for each own key in current order: truthy existing source → read bytes, join destination, create parent and write bytes; otherwise emit `no license file found for: <key>\n`. Exceptions escape and stop iteration. [SA-006]

**Derived collision examples:** with disabled Chalk, `{"a@1":{licenses:"MIT"}}`, `color:true,files:"/export"` → empty map and no copies/warnings; adding `out:"/export/report"` inhibits rekey even though files wins, so `a@1` is visited and warns if no license file. With enabled Chalk, `@scope/pkg@1` splits to `["","scope/pkg","1"]`, so the new key is `"\u001b[2m@\u001b[22m\u001b[32mscope/pkg\u001b[39m"`: version is lost; `@scope/pkg@2` maps to the same key and the later assignment overwrites the earlier. The empty blue input produces no escape. [SA-002] [SA-004]

### Controlled sink failures

These are **derived from code**, not executed. Use canonical `/scan` input with `--start /scan --relativeLicensePath --customPath /scan/format.json --json --no-color`. The named diagnostic profile is modern Node 22-style errno formatting on Linux x86-64, ordinary local POSIX filesystem, English libuv error text, exact syscall label and quoted path when supplied. A directory can be opened read-only, but reading its bytes fails with `EISDIR` at `read` without an attached path; opening a directory for writing fails with `EISDIR`; `mkdir` over a file fails with `EEXIST`. Use an unprivileged user, accessible paths and writable non-conflicting destination parents, no concurrent filesystem changes, debug, color, preload, or uncaught-exception handler; scan callback succeeds. Exclude runtime-owned stack, excerpts and banner. Exact stderr below is conditional on this profile, not an application-authored or historical runtime-pinned message. [SA-005]

In every row stdout is `""`, exit is `1`, there is no `Found error` line, and the complete report was computed but discarded. Define `W` as the following exact stderr prefix including the LF after the final line:

```text
no license file found for: app@1.0.0
no license file found for: beta@1.0.0
no license file found for: deep@1.0.0
no license file found for: devtool@1.0.0
no license file found for: gamma@1.0.0
```

| Case and exact setup | Complete stderr under the named profile | Exact side effects |
|---|---|---|
| **Report parent mkdir**: cwd `/scan`; `/export` is a regular file; `--out /export/report.json`, no `--files`. | `"Error: EEXIST: file already exists, mkdir '/export'\n"` | `/export` unchanged; no report write attempted. `mkdirp` rethrows original `mkdir` error after stat finds a non-directory. `--files /export` instead gives identical stderr before any copy warnings. |
| **Report write**: cwd `/scan`; `/export` writable directory; `/export/report.json` is an existing directory; `--out /export/report.json`, no `--files`. | `"Error: EISDIR: illegal operation on a directory, open '/export/report.json'\n"` | Parent accepted; target remains a directory; no report written and no stdout fallback. |
| **Copy read**: cwd `/other`, `/scan` fixture unchanged; `/other/node_modules/alpha/LICENSE` bytes `"alpha from cwd\n"`; `/other/node_modules/kappa/README.md` is a searchable directory; `/export` initially empty/writable; `--files /export`, no `--out`. | `W + "Error: EISDIR: illegal operation on a directory, read\n"` | `/export/alpha@1.0.0-LICENSE.txt` remains exactly `"alpha from cwd\n"`; kappa exists check succeeds, no kappa warning or destination construction/write; local and later records are not visited. |
| **Copy write**: cwd `/scan`; `/export` writable and initially contains only directory `/export/kappa@1.0.0-LICENSE.txt`; source kappa README readable and regular; `--files /export`, no `--out`. | `W + "Error: EISDIR: illegal operation on a directory, open '/export/kappa@1.0.0-LICENSE.txt'\n"` | Alpha copy remains exactly `"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n"`; kappa target stays a directory; no kappa warning; local and later records are not visited. |
| **Copy read denied**: same as copy read but kappa is a regular file mode `000`; effective UID is unprivileged, no DAC override capability or ACL grants, parent directories searchable. | `W + "Error: EACCES: permission denied, open 'node_modules/kappa/README.md'\n"` | Same alpha copy, warnings and iteration cutoff as copy read. The diagnostic uses the relative string passed to the read, not `/scan/...`. If kappa is absent rather than unreadable, emit its missing-file warning and continue. |

Portable tests MUST assert error kind, failing operation and supplied path where applicable, the empty stdout, exit, earlier warnings and side effects; byte-assert native stderr only under the named profile. [SA-005]

### Key Entities

- **Report**: F-009 string, already terminated according to its renderer. [SA-003]
- **Copy source**: record `licenseFile`; path may be relative to process cwd. [SA-006]
- **Delivery destination**: `files` directory or `out` filename; `files` takes precedence. [SA-002]

## Complete Examples — Realistic Fixture

All examples are derived from code, not executed. Inputs are exactly `specs/ANALYSIS.md` § Realistic fixture, cwd `/scan`, `--start /scan --relativeLicensePath --customPath /scan/format.json --no-color`, no policy/filter/debug. Records are alpha, app, beta, deep, devtool, gamma, kappa, letter, local, mono, shared, spare, theta, each `@1.0.0`; installed undeclared shared and spare occur, ghost and unmet do not. For each complete report block below, `--out` writes exactly the block content, with the terminal newline specified by the table above; stdout adds one LF. No stderr; exit 0. [SA-003]

### License copy example

Add `--files /export --out /export/report.json`; assume `/export` absent, writable parent, no preexisting report. After successful rendering: stdout `""`, exit 0, `/export/report.json` absent; exact created files are:

| Path | Exact bytes (JSON string notation) |
|---|---|
| `/export/alpha@1.0.0-LICENSE.txt` | `"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"\n"` |
| `/export/kappa@1.0.0-LICENSE.txt` | `"Apache License\n\nAutomatic detection.\n"` |
| `/export/local@1.0.0-LICENSE.txt` | `"Permission is hereby granted, free of charge, to any\n"` |

Complete stderr, each line including last terminated by LF:

```text
no license file found for: app@1.0.0
no license file found for: beta@1.0.0
no license file found for: deep@1.0.0
no license file found for: devtool@1.0.0
no license file found for: gamma@1.0.0
no license file found for: letter@1.0.0
no license file found for: mono@1.0.0
no license file found for: shared@1.0.0
no license file found for: spare@1.0.0
no license file found for: theta@1.0.0
```

Theta's COPYING classified the license, but its first candidate is a directory, so no `licenseFile` is recorded. [SA-003]

### Fixture-backed callback error

**Derived from code:** use the canonical `/scan` fixture, retaining all files and directory types except replacing the following four complete manifest bodies, each UTF-8 with exactly one LF after the closing brace, as in `specs/record-selection/SPEC.md` § Empty-result fixture variants: [SA-002] [SA-003]

```text
node_modules/kappa/package.json
{"name":"kappa","version":"1.0.0","license":"MIT"}
node_modules/local/package.json
{"name":"local","version":"1.0.0","license":"MIT"}
node_modules/mono/package.json
{"name":"mono","version":"1.0.0","license":"MIT"}
node_modules/theta/package.json
{"name":"theta","version":"1.0.0","license":"MIT"}
```

With cwd `/scan`, debug off, no policy, preload or handler, invoke `--start /scan --json --no-color --relativeLicensePath --customPath /scan/format.json --onlyunknown`. All four formerly guessed/unknown records now retain declared `MIT`, and no other record matches `onlyunknown`; F-007 supplies `(Error("No packages found in this path.."), {})` at the pre-filter empty check. Complete stdout is `"{}\n\n"`; stderr, excluding runtime-owned stack lines, excerpts and banner, is `"Found error\nError: No packages found in this path..\n"`; exit `0`; no file is created. With `--out /export/empty.json` and writable parent, exact file bytes are `"{}\n"`, stdout `""`, the same stderr, and exit `0`. This is a callback failure followed by successful delivery, not a sink failure. [SA-002] [SA-003]

### Colored `/scan` summary delivery

**Derived from code:** canonical `/scan` fixture, cwd `/scan`, `--start /scan --relativeLicensePath --customPath /scan/format.json --summary --color`, no JSON/CSV/Markdown, filters, policy, debug or `files`. Assume Chalk is actually enabled at level 1, for example `FORCE_COLOR=1` before loading it. All 13 unscoped IDs are rekeyed before summary, preserving their visit order; summary groups values rather than printing package IDs. The `private` and missing-license sentinel assignments are bold red; other values are not. Stderr is `""`, exit `0`. The complete report below uses `ESC` to denote the single byte `0x1b`, not three literal letters; every displayed line ends byte `0x0a` and there is no BOM. [SA-002] [SA-004]

```text
├─ ISC: 2
├─ MIT OR ISC: 1
├─ MIT: 1
├─ BSD-3-Clause,Public Domain,MIT: 1
├─ BSD-3-Clause: 1
├─ ESC[1mESC[31mUNLICENSEDESC[39mESC[22m: 1
├─ Apache*: 1
├─ Custom: MY-LICENSE.md: 1
├─ MIT*: 1
├─ ESC[1mESC[31mUNKNOWNESC[39mESC[22m: 1
├─ Public Domain: 1
└─ ISC*: 1
```

For stdout delivery the exact stdout is this report plus **one additional LF**, and no file is written. Instead add `--out /export/summary.txt` with writable parent: key recoloring is suppressed, but sentinel coloring remains enabled; `/export/summary.txt` contains exactly the same displayed report bytes with only the final line's one LF, stdout `""`, stderr `""`, exit `0`. [SA-002] [SA-004]

## Source Test Cases

`ROOT=path.join(__dirname,'../')`; source graph and root LICENSE bytes are historical and not recovered. Both cases are covered by FR-008. [SA-007]

| ID | Source test name | Function or command under test | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | `tests/bin-test.js` · should exit 0 | `spawn` | `spawn('node',[bin],{cwd:ROOT,stdio:'ignore'})` | exit code `0` |
| TC-002 | `tests/test.js` · should export / as files | `asFiles` | `{foo:{licenses:'MIT',repository:'/path/to/foo',licenseFile:path.join(__dirname,'../LICENSE')},bar:{licenses:'MIT'}}`, directory `path.join(require('os').tmpdir(),'lc')`; list and rimraf | `files[0] == 'foo-LICENSE.txt'` |

## Success Criteria

- **SC-001**: Both source test predicates and every acceptance scenario pass under their stated inputs.
- **SC-002**: All five complete fixture reports, three copied byte strings and ten warnings match exactly.
- **SC-003**: Every sink precedence, key-color predicate and missing/existing copy branch has a deterministic test.

## Assumptions

- The fixture is static CodeGraphContext-backed derivation, not a source execution; POSIX paths and writable destinations are controlled. [SA-003]
- Debugging is off in examples; ANSI examples explicitly control Chalk independently from parsed color. [SA-004]
- Existing graph and exact root LICENSE in the historical tests are unavailable; assertions are preserved without inventing file contents. [SA-007]
- Sink error examples assume the explicitly named Node 22-style Linux x86-64 diagnostic profile and filesystem conditions above; native wording is not pinned by the source. [SA-005]

## Open Questions / Analyzer Gate

- The earlier sink-diagnostic gate is resolved by the controlled examples and named native profile above. Runtime-dependent wording is not a portable byte guarantee. [SA-005]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-010 and dependency specs `flag-parsing`, `record-selection`, `license-policy`, `report-rendering`.
- **SA-002**: CodeGraphContext-backed `specs/ANALYSIS.md` §§ Diagnostics and Exit Codes, Output Field Contract, End-to-End Pipeline; indexed `bin/license-checker:shouldColorizeOutput`.
- **SA-003**: `specs/ANALYSIS.md` § Realistic fixture; `specs/report-rendering/SPEC.md` § Complete Examples — Realistic Fixture.
- **SA-004**: `specs/ANALYSIS.md` § Source-Dependency Contracts, Chalk 2.4.2/supports-color 5.5.0.
- **SA-005**: `specs/ANALYSIS.md` § F-010: Controlled native sink failures and exact diagnostic streams; § Source-Dependency Contracts, mkdirp 0.5.6; § Diagnostics and Exit Codes.
- **SA-006**: CodeGraphContext indexed `lib/index.js:asFiles`; `specs/ANALYSIS.md` § Output Field Contract.
- **SA-007**: `specs/ANALYSIS.md` § Source Test Inventory, Executable and Main integration and helper tests.

## Complete Report Bytes — Realistic Fixture

The blocks below are the complete F-009 report strings delivered by F-010; apply the exact per-format terminal LF rules in Output Contract. Derived from code. [SA-003]

### JSON

```text
{
  "alpha@1.0.0": {
    "licenses": "MIT OR ISC",
    "repository": "https://code.example/alpha",
    "url": "https://author.example",
    "email": "a@example.org",
    "description": "n/a",
    "audit": "checked",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha",
    "licenseFile": "node_modules/alpha/LICENSE",
    "licenseText": "Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\"",
    "copyright": "Copyright (c) Alpha*",
    "noticeFile": "node_modules/alpha/NOTICE.txt"
  },
  "app@1.0.0": {
    "licenses": "MIT",
    "description": "Root application",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan"
  },
  "beta@1.0.0": {
    "licenses": [
      "BSD-3-Clause",
      "Public Domain",
      "MIT"
    ],
    "url": "https://beta.example",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/beta"
  },
  "deep@1.0.0": {
    "licenses": "BSD-3-Clause",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha/node_modules/deep"
  },
  "devtool@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "licenseModified": "no",
    "path": "/scan/node_modules/devtool"
  },
  "gamma@1.0.0": {
    "licenses": "UNLICENSED",
    "private": true,
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/gamma"
  },
  "kappa@1.0.0": {
    "licenses": "Apache*",
    "description": "Apache License",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/kappa",
    "licenseFile": "node_modules/kappa/README.md",
    "licenseText": "Apache License\n\nAutomatic detection."
  },
  "letter@1.0.0": {
    "licenses": "Custom: MY-LICENSE.md",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/letter"
  },
  "local@1.0.0": {
    "licenses": "MIT*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/local",
    "licenseFile": "node_modules/local/LICENSE",
    "licenseText": "Permission is hereby granted, free of charge, to any"
  },
  "mono@1.0.0": {
    "licenses": "UNKNOWN",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/mono"
  },
  "shared@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/shared"
  },
  "spare@1.0.0": {
    "licenses": "Public Domain",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/spare"
  },
  "theta@1.0.0": {
    "licenses": "ISC*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/theta"
  }
}
```

### Mixed flags: complete collision output

Evidence: indexed `bin/license-checker` callback, `lib/args.js:setDefaults`, and `lib/index.js:flatten` (first candidate's `licenseText`), `init` (passes the same parsed options through `_args`). Use the canonical `/scan` fixture, `--start /scan --relativeLicensePath --customPath /scan/format.json --no-color`, no debug, filters, policy flags, or license copies. **Static derivation; not executed.** `--json --csv --markdown --summary` selects JSON but there are **two** changed data values relative to JSON alone, not one:

| Record | JSON alone, decoded `licenseText` | With any truthy `csv`, decoded `licenseText` |
|---|---|---|
| `alpha@1.0.0` | `"Copyright (c) Alpha\n\nCopyright (c) Other\n\nLicense \"body\""` | `"Copyright (c) Alpha  Copyright (c) Other  License 'body'"` |
| `kappa@1.0.0` | `"Apache License\n\nAutomatic detection."` | `"Apache License  Automatic detection."` |
| `local@1.0.0` | `"Permission is hereby granted, free of charge, to any"` | identical (only terminal LF, trimmed after either transform) |

`flatten` uses `content.trim()` if `_args && !_args.csv`, else `content.replace(/"/g,"'").replace(/\r?\n|\r/g," ").trim()`; it does not inspect the selected renderer or whether the format will print the field. The `kappa` README is an index-0 regular license candidate even though its inferred license was already found from readme metadata. `theta` has no such text because its index-0 candidate was a directory. No other record has license text. `copyright` reuses original `content`, not `moduleInfo.licenseText`, so alpha's `copyright` and `*` remain unchanged. No key order, inclusion, license, or other field changes on this fixed, color-disabled fixture. The entire JSON report for the collision (one LF after `}` as shown by file/report string semantics; stdout adds another):

```json
{
  "alpha@1.0.0": {
    "licenses": "MIT OR ISC",
    "repository": "https://code.example/alpha",
    "url": "https://author.example",
    "email": "a@example.org",
    "description": "n/a",
    "audit": "checked",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha",
    "licenseFile": "node_modules/alpha/LICENSE",
    "licenseText": "Copyright (c) Alpha  Copyright (c) Other  License 'body'",
    "copyright": "Copyright (c) Alpha*",
    "noticeFile": "node_modules/alpha/NOTICE.txt"
  },
  "app@1.0.0": {
    "licenses": "MIT",
    "description": "Root application",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan"
  },
  "beta@1.0.0": {
    "licenses": [
      "BSD-3-Clause",
      "Public Domain",
      "MIT"
    ],
    "url": "https://beta.example",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/beta"
  },
  "deep@1.0.0": {
    "licenses": "BSD-3-Clause",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/alpha/node_modules/deep"
  },
  "devtool@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "licenseModified": "no",
    "path": "/scan/node_modules/devtool"
  },
  "gamma@1.0.0": {
    "licenses": "UNLICENSED",
    "private": true,
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/gamma"
  },
  "kappa@1.0.0": {
    "licenses": "Apache*",
    "description": "Apache License",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/kappa",
    "licenseFile": "node_modules/kappa/README.md",
    "licenseText": "Apache License  Automatic detection."
  },
  "letter@1.0.0": {
    "licenses": "Custom: MY-LICENSE.md",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/letter"
  },
  "local@1.0.0": {
    "licenses": "MIT*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/local",
    "licenseFile": "node_modules/local/LICENSE",
    "licenseText": "Permission is hereby granted, free of charge, to any"
  },
  "mono@1.0.0": {
    "licenses": "UNKNOWN",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/mono"
  },
  "shared@1.0.0": {
    "licenses": "ISC",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/shared"
  },
  "spare@1.0.0": {
    "licenses": "Public Domain",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/spare"
  },
  "theta@1.0.0": {
    "licenses": "ISC*",
    "description": "n/a",
    "audit": "unset",
    "licenseModified": "no",
    "path": "/scan/node_modules/theta"
  }
}
```

Equivalent dispositions cover every Boolean combination, in precedence order:

| Truthy flags after nopt | Renderer and remaining output effects |
|---|---|
| `json`, `csv` (Markdown and summary immaterial) | Exact collision JSON above. |
| `json`, not `csv` (Markdown and summary immaterial) | Same JSON bytes except restore both text values from the JSON-alone column as JSON strings (escape quote/LFs); no Markdown/summary effect. |
| not `json`, `csv` (Markdown and summary immaterial) | CSV wins; two text values are transformed upstream but not among this fixture's custom columns. `csvComponentPrefix` only affects the selected CSV renderer: adds `"component",` to header and the quoted prefix plus comma to every row when truthy. |
| neither `json` nor `csv`, `markdown` (summary immaterial) | Markdown wins with unflattened text internally; no changes to custom columns or strings in the Markdown-only example. |
| none of JSON/CSV/Markdown, `summary` | Summary only, unflattened text internally, license groups/counts unchanged. |
| all four report flags falsy | Tree only, unflattened text; prefix flag ignored. |

Absent explicit `--no-color`, **any** of JSON/CSV/Markdown being true disables color in `setDefaults`; summary/tree alone do not. Mode combinations can then differ in sentinel styling/rekeying upstream (F-007/F-010), not in extra renderer transformations. `--out` and `--files` are sinks, not format flags; rendering still runs before delivery, and a renderer exception prevents copy or report writes.


### Tree

```text
├─ alpha@1.0.0
│  ├─ licenses: MIT OR ISC
│  ├─ repository: https://code.example/alpha
│  ├─ url: https://author.example
│  ├─ email: a@example.org
│  ├─ description: n/a
│  ├─ audit: checked
│  ├─ licenseModified: no
│  ├─ path: /scan/node_modules/alpha
│  ├─ licenseFile: node_modules/alpha/LICENSE
│  ├─ licenseText: Copyright (c) Alpha

Copyright (c) Other

License "body"
│  ├─ copyright: Copyright (c) Alpha*
│  └─ noticeFile: node_modules/alpha/NOTICE.txt
├─ app@1.0.0
│  ├─ licenses: MIT
│  ├─ description: Root application
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan
├─ beta@1.0.0
│  ├─ licenses
│  │  ├─ 0: BSD-3-Clause
│  │  ├─ 1: Public Domain
│  │  └─ 2: MIT
│  ├─ url: https://beta.example
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/beta
├─ deep@1.0.0
│  ├─ licenses: BSD-3-Clause
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/alpha/node_modules/deep
├─ devtool@1.0.0
│  ├─ licenses: ISC
│  ├─ description: n/a
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/devtool
├─ gamma@1.0.0
│  ├─ licenses: UNLICENSED
│  ├─ private: true
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/gamma
├─ kappa@1.0.0
│  ├─ licenses: Apache*
│  ├─ description: Apache License
│  ├─ audit: unset
│  ├─ licenseModified: no
│  ├─ path: /scan/node_modules/kappa
│  ├─ licenseFile: node_modules/kappa/README.md
│  └─ licenseText: Apache License

Automatic detection.
├─ letter@1.0.0
│  ├─ licenses: Custom: MY-LICENSE.md
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/letter
├─ local@1.0.0
│  ├─ licenses: MIT*
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  ├─ path: /scan/node_modules/local
│  ├─ licenseFile: node_modules/local/LICENSE
│  └─ licenseText: Permission is hereby granted, free of charge, to any
├─ mono@1.0.0
│  ├─ licenses: UNKNOWN
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/mono
├─ shared@1.0.0
│  ├─ licenses: ISC
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/shared
├─ spare@1.0.0
│  ├─ licenses: Public Domain
│  ├─ description: n/a
│  ├─ audit: unset
│  ├─ licenseModified: no
│  └─ path: /scan/node_modules/spare
└─ theta@1.0.0
   ├─ licenses: ISC*
   ├─ description: n/a
   ├─ audit: unset
   ├─ licenseModified: no
   └─ path: /scan/node_modules/theta
```

### Summary

```text
├─ ISC: 2
├─ MIT OR ISC: 1
├─ MIT: 1
├─ BSD-3-Clause,Public Domain,MIT: 1
├─ BSD-3-Clause: 1
├─ UNLICENSED: 1
├─ Apache*: 1
├─ Custom: MY-LICENSE.md: 1
├─ MIT*: 1
├─ UNKNOWN: 1
├─ Public Domain: 1
└─ ISC*: 1
```

### CSV custom

```text
"module name","description","audit","licenseModified","publisher"
"alpha@1.0.0","n/a","checked","no","undefined"
"app@1.0.0","Root application","unset","no","undefined"
"beta@1.0.0","n/a","unset","no","undefined"
"deep@1.0.0","n/a","unset","no","undefined"
"devtool@1.0.0","n/a","undefined","no","undefined"
"gamma@1.0.0","n/a","unset","no","undefined"
"kappa@1.0.0","Apache License","unset","no","undefined"
"letter@1.0.0","n/a","unset","no","undefined"
"local@1.0.0","n/a","unset","no","undefined"
"mono@1.0.0","n/a","unset","no","undefined"
"shared@1.0.0","n/a","unset","no","undefined"
"spare@1.0.0","n/a","unset","no","undefined"
"theta@1.0.0","n/a","unset","no","undefined"
```

### Markdown custom

```text
 - **[alpha@1.0.0](https://code.example/alpha)**
    - description: n/a
    - audit: checked
    - licenseModified: no
    - publisher: undefined
 - **[app@1.0.0](undefined)**
    - description: Root application
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[beta@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[deep@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[devtool@1.0.0](undefined)**
    - description: n/a
    - audit: undefined
    - licenseModified: no
    - publisher: undefined
 - **[gamma@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[kappa@1.0.0](undefined)**
    - description: Apache License
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[letter@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[local@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[mono@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[shared@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[spare@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
 - **[theta@1.0.0](undefined)**
    - description: n/a
    - audit: unset
    - licenseModified: no
    - publisher: undefined
```


## Complete Default and Prefixed Sink Examples

For each of the four complete `/scan` reports below, use the exact input and output flag stated in its heading. With no `--out` and no `--files`, stdout is the displayed report bytes plus exactly one LF, stderr is `""`, exit is `0`, and no output file is written. With `--out /export/report` instead, assume writable `/export`: `/export/report` is replaced with exactly the displayed report bytes (CSV has no terminal LF; Markdown has one LF after the last line), stdout and stderr are both `""`, and exit is `0`. No copy destination is selected. All examples are derived from code, not executed. [SA-003]

### Default CSV and Markdown; prefix variants

These are complete reports for the same `/scan` fixture and record set, **derived from code, not executed**. For default mode omit `--customPath` and supply no programmatic custom format; use `--start /scan --relativeLicensePath --no-color` plus the indicated format flag, with no filters, policies, debug, or copies. Other extracted custom fields and license text are not projected in these layouts. The displayed CSV report has no terminal LF; stdout adds exactly one LF. Markdown's CLI report has one terminal LF after the last line; stdout adds one more. [SA-002] [SA-003]

**Default CSV**, `--csv`, report bytes:

```text
"module name","license","repository"
"alpha@1.0.0","MIT OR ISC","https://code.example/alpha"
"app@1.0.0","MIT",""
"beta@1.0.0","BSD-3-Clause,Public Domain,MIT",""
"deep@1.0.0","BSD-3-Clause",""
"devtool@1.0.0","ISC",""
"gamma@1.0.0","UNLICENSED",""
"kappa@1.0.0","Apache*",""
"letter@1.0.0","Custom: MY-LICENSE.md",""
"local@1.0.0","MIT*",""
"mono@1.0.0","UNKNOWN",""
"shared@1.0.0","ISC",""
"spare@1.0.0","Public Domain",""
"theta@1.0.0","ISC*",""
```

**Default Markdown**, `--markdown`, report bytes:

```text
[alpha@1.0.0](https://code.example/alpha) - MIT OR ISC
[app@1.0.0](undefined) - MIT
[beta@1.0.0](undefined) - BSD-3-Clause,Public Domain,MIT
[deep@1.0.0](undefined) - BSD-3-Clause
[devtool@1.0.0](undefined) - ISC
[gamma@1.0.0](undefined) - UNLICENSED
[kappa@1.0.0](undefined) - Apache*
[letter@1.0.0](undefined) - Custom: MY-LICENSE.md
[local@1.0.0](undefined) - MIT*
[mono@1.0.0](undefined) - UNKNOWN
[shared@1.0.0](undefined) - ISC
[spare@1.0.0](undefined) - Public Domain
[theta@1.0.0](undefined) - ISC*
```

**Default CSV with truthy prefix**, `--csv --csvComponentPrefix local-audit`, report bytes; no terminal LF, stdout adds one LF:

```text
"component","module name","license","repository"
"local-audit","alpha@1.0.0","MIT OR ISC","https://code.example/alpha"
"local-audit","app@1.0.0","MIT",""
"local-audit","beta@1.0.0","BSD-3-Clause,Public Domain,MIT",""
"local-audit","deep@1.0.0","BSD-3-Clause",""
"local-audit","devtool@1.0.0","ISC",""
"local-audit","gamma@1.0.0","UNLICENSED",""
"local-audit","kappa@1.0.0","Apache*",""
"local-audit","letter@1.0.0","Custom: MY-LICENSE.md",""
"local-audit","local@1.0.0","MIT*",""
"local-audit","mono@1.0.0","UNKNOWN",""
"local-audit","shared@1.0.0","ISC",""
"local-audit","spare@1.0.0","Public Domain",""
"local-audit","theta@1.0.0","ISC*",""
```

**Custom CSV with truthy prefix**, retain `/scan/format.json` and invoke `--csv --csvComponentPrefix local-audit --customPath /scan/format.json`; report bytes have no terminal LF and stdout adds one LF:

```text
"component","module name","description","audit","licenseModified","publisher"
"local-audit","alpha@1.0.0","n/a","checked","no","undefined"
"local-audit","app@1.0.0","Root application","unset","no","undefined"
"local-audit","beta@1.0.0","n/a","unset","no","undefined"
"local-audit","deep@1.0.0","n/a","unset","no","undefined"
"local-audit","devtool@1.0.0","n/a","undefined","no","undefined"
"local-audit","gamma@1.0.0","n/a","unset","no","undefined"
"local-audit","kappa@1.0.0","Apache License","unset","no","undefined"
"local-audit","letter@1.0.0","n/a","unset","no","undefined"
"local-audit","local@1.0.0","n/a","unset","no","undefined"
"local-audit","mono@1.0.0","n/a","unset","no","undefined"
"local-audit","shared@1.0.0","n/a","unset","no","undefined"
"local-audit","spare@1.0.0","n/a","unset","no","undefined"
"local-audit","theta@1.0.0","n/a","unset","no","undefined"
```

