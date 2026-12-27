# Feature Specification: Custom Format Loading

**Created**: 2026-12-26  
**Status**: Draft  
**Input**: F-003 — Custom format loading.

## Scope

Load a JSON value synchronously from a custom format path and pass the selected value to record construction. F-002 owns argv parsing and path resolution; F-006 owns projection and its downstream null failure; F-009 and F-010 own report formatting and delivery. This slice returns an in-memory value rather than emitting a report. [SA-001] [SA-002]

## User Scenarios & Testing

### User Story 1 - Load a custom format (Priority: P1)

A caller supplies a file to control the fields available to the record construction stage.

**Why this priority**: File-based configuration is the CLI entry to custom formats.

**Independent Test**: Provide a controlled UTF-8 file and inspect the selected format before scanning.

**Acceptance Scenarios**:

1. **Given** `/scan/format.json` contains exactly `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}` followed by LF, **When** `parseJson("/scan/format.json")` is called, **Then** it returns exactly `{description:"n/a",audit:"unset",licenseModified:"no",publisher:false}` in that property order. [SA-002] [SA-003]
2. **Given** that file and options `{customPath:"/scan/format.json",customFormat:{audit:"old"}}`, **When** initialization selects the format, **Then** the old format is replaced with `{description:"n/a",audit:"unset",licenseModified:"no",publisher:false}` before graph reading and the same value is supplied to record construction. Derived from code. [SA-002]
3. **Given** options `{customPath:"",customFormat:{audit:"old"}}`, **When** initialization selects the format, **Then** `customFormat` remains `{audit:"old"}` and no format file is read. Derived from code. [SA-002]

### User Story 2 - Preserve failures and JSON values (Priority: P2)

A caller receives the actual parsed JSON value or the error value produced by loading, without a fabricated successful configuration.

**Why this priority**: Failure and non-object roots affect downstream behavior.

**Independent Test**: Invoke the loader with a non-string, a missing path, invalid JSON, and valid primitive JSON.

**Acceptance Scenarios**:

1. **Given** input `null`, **When** calling `parseJson(null)`, **Then** it returns an `Error` whose message is exactly `did not specify a path`, rather than throwing it. [SA-002] [SA-004]
2. **Given** a nonexistent `/scan/missing.json`, **When** calling `parseJson("/scan/missing.json")`, **Then** it returns the filesystem `Error` value, with code `ENOENT`, rather than throwing it; initialization passes that value as `customFormat` and does not report it as the scan callback error. Derived from code. [SA-002] [SA-004]
3. **Given** `/scan/broken.json` contains exactly `{`, **When** calling `parseJson("/scan/broken.json")`, **Then** it returns the original JSON parser `SyntaxError` value, not a thrown error. Derived from code. [SA-002]
4. **Given** `/scan/null.json` contains exactly `null` and options `{customPath:"/scan/null.json",customFormat:{audit:"old"}}`, **When** initialization selects the format, **Then** it assigns actual `null`, not the old object or an error. Derived from code. [SA-002]
5. **Given** `/scan/array.json` contains exactly `["x",false]` or `/scan/number.json` contains exactly `42`, **When** each is loaded, **Then** the respective value is `["x",false]` or `42`, with no root-type validation. Derived from code. [SA-002]
6. **Given** the exact correct source fixture below, **When** calling `parseJson("./tests/config/custom_format_correct.json")` from the source root, **Then** the complete result is `{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}` in that order. [SA-004]
7. **Given** the exact broken source fixture below, **When** calling `parseJson("./tests/config/custom_format_broken.json")` from the source root, **Then** the returned value is a `SyntaxError` caused by the single quote at byte offset 16, not a file-read error. [SA-003] [SA-004]
8. **Given** the controlled null-root CLI fixture below and the stated modern-V8 diagnostic assumption, **When** scanning it, **Then** stdout is empty, the diagnostic line is `TypeError: Cannot read properties of null (reading 'repository')\n`, and exit status is 1. [SA-003]
9. **Given** the canonical correct fixture bytes below, **When** loading them unchanged and then loading a second file consisting of bytes `EF BB BF` followed by those same bytes under the named `Native-JSON` diagnostic profile, **Then** the first returns the seven-field ordered object specified below and the second returns a `SyntaxError` value without throwing or printing it. [SA-002] [SA-003] [SA-004]

### Edge Cases

- An empty string is a string for direct `parseJson` and is passed to the filesystem; a falsy `customPath` in `init` is not loaded. [SA-002]
- Invalid JSON, absent files, unreadable files and non-string direct input return errors as values. A truthy non-string `customPath` also overwrites the existing format with `Error("did not specify a path")`. [SA-002]
- A loaded `null` is passed onward; with an eligible record F-006 dereferences `repository` on null and fails. Runtime diagnostic spelling is not pinned. [SA-003]
- Arbitrary JSON object keys and values are retained; F-006, not this slice, determines their effect on records. [SA-003]

## Requirements

### Functional Requirements

- **FR-001**: `parseJson` MUST return a fresh `Error` with message `did not specify a path` for every non-string argument, including `null`, without reading a file. [SA-002]
- **FR-002**: For a string, `parseJson` MUST synchronously read the specified path as UTF-8, call standard JavaScript `JSON.parse` without a reviver, and return the resulting value unchanged; valid object, array, string, number, Boolean and null roots MUST all be accepted. For example `{"audit":"unset"}` → `{audit:"unset"}`, and `false` → `false`. [SA-002]
- **FR-003**: The loader MUST catch and return the actual filesystem or JSON parse exception as a value, preserving its error kind, message and available native properties; it MUST NOT replace it with an empty object or print it. For `/scan/missing.json`, absent file → filesystem `Error` with `code:"ENOENT"`; for `{` → `SyntaxError`. Native message spelling is runtime-dependent. [SA-002] [SA-003]
- **FR-004**: Before graph reading, initialization MUST mutate `options.customFormat` to the `parseJson(options.customPath)` result when `customPath` is truthy, even when it is an error, primitive, array or null; otherwise preserve the previous field and its absence. Pass the selected value unchanged into flatten. Collision example: `{customPath:"/scan/format.json",customFormat:{audit:"old"}}` with fixture file → fixture object, not `{audit:"old"}`. [SA-002]
- **FR-005**: The custom-load error value MUST NOT itself be printed or be passed as the scan callback error. Other pipeline errors and debug streams remain owned by their respective slices. [SA-003]
- **FR-006**: Preserve all source-test assertions TC-001–TC-005, including their limited predicates, without treating historical runner state or installed graph as fixed. [SA-004] [SA-005]
- **FR-007**: Preserve standard JSON parsing semantics, including object insertion order, duplicate key last value without moving its existing position, and invalid input yielding a parser error. Example `{"a":1,"b":2,"a":3}` → `{a:3,b:2}`. [SA-002]
- **FR-008**: Do not trim or strip a BOM before JSON parsing. Error objects are truthy values: retain their native enumerable own properties for downstream `Object.keys` and do not inject `message` or `stack` as custom defaults; downstream projection and file-field gates are owned by F-006. Example: a plain `Error("did not specify a path")` has no application-added enumerable defaults and still activates truthy-format gates. [SA-003]

### Output Contract

| Case | Exact output and observable behavior |
|---|---|
| Successful load | One in-memory JSON value; no envelope, no application-added fields, no sorting. Own-key enumeration follows JavaScript: integer-index keys ascending, then other keys in insertion order. |
| Non-string input | `Error` value, message `did not specify a path`; no throw. |
| File/read failure | Returned original filesystem error; e.g. missing file has `code:"ENOENT"`. |
| Invalid JSON | Returned original `SyntaxError`. |
| Loading stage streams | With debug disabled, stdout `""`, stderr `""`; no process exit is initiated by the loader. No indentation or trailing newline is added to an in-memory value. |
| Selected value | `options.customFormat` is overwritten only when `customPath` is truthy; its value is passed to flatten unchanged. |

Realistic fixture complete loader output, derived from code: input file `/scan/format.json` is the four-field file in `ANALYSIS.md` § Realistic fixture; output is exactly `{description:"n/a",audit:"unset",licenseModified:"no",publisher:false}`. This is the entire output of this slice, not a rendered report. The later report includes installed but undeclared `spare@1.0.0` and `shared@1.0.0`; its complete record contract belongs to F-006/F-009. [SA-003]

**Controlled null-root error example**, derived from code: use the realistic `/scan` fixture, replace `/scan/format.json` with `null\n`, disable debug and Node preloads/exception handlers, then invoke `--start /scan --json --no-color --customPath /scan/format.json`. On the explicitly assumed modern V8/Node diagnostic variant, stdout is exactly `""`; stderr, excluding runtime-owned stack, source excerpts and banner, is exactly `TypeError: Cannot read properties of null (reading 'repository')\n`; exit code is `1`. This illustrative wording is not pinned or claimed as observed in the source environment. The invariant is an uncaught TypeError at the `repository` lookup before the callback, not a custom-loading diagnostic or `Found error`. [SA-003]

### Algorithm Fidelity

Execute these rules in order, preserving JavaScript truthiness and standard JSON parsing: [SA-002]

| Order | Condition | Result |
|---|---|---|
| 1 | `typeof jsonPath !== "string"` | return `Error("did not specify a path")` |
| 2 | string path | synchronously read as UTF-8 |
| 3 | read succeeds | parse all text with `JSON.parse`; return any resulting JSON value |
| 4 | read or parse throws | catch and return the same exception object |
| 5 | `init` and truthy `options.customPath` | assign returned value to `options.customFormat`, replacing prior value |
| 6 | `init` and falsy or absent `options.customPath` | do not modify `options.customFormat` |
| 7 | either init branch | pass selected value to flatten |

Dependency: native `fs.readFileSync` UTF-8 decoding and `JSON.parse` semantics in `lib/index.js:parseJson` are the source contract. Implementations MUST match their observable result and error categories; F-002 defines CLI path normalization. There is no source report formatter in this slice. [SA-002] [SA-005]

### Key Entities

- **Custom path**: string path after F-002 parsing, or a programmatically supplied value.
- **Custom format value**: any parsed JSON value or returned error, attached to options and handed to F-006.

## Source Test Cases

All tests are `tests/test.js`; source paths and original assertion predicates are preserved. [SA-004] [SA-005]

| ID | Source test name | Function or command | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | custom formats / should create a custom format using customPath | `parse` / `init` | Append `--customPath ./customFormatExample.json` to existing process argv; parse; set start to source root; pop appended arguments; invoke init; independently read root `customFormatExample.json`. | File content `!= undefined` and `!= null`; for each output record and each format key, `filtered[licenseItem][definedItem] != 'undefined'` (the string). Historical argv, cwd and records are not fixed. |
| TC-002 | json parsing / should parse json successfully (File exists + was json) | `parseJson` | `./tests/config/custom_format_correct.json` | Result `!= undefined`, `!= null`; `licenseModified == 'no'`; `licenseText` truthy. |
| TC-003 | json parsing / should parse json with errors (File exists + no json) | `parseJson` | `./tests/config/custom_format_broken.json` | Result `instanceof Error`. |
| TC-004 | json parsing / should parse json with errors (File not found) | `parseJson` | `./NotExitingFile.json` | Result `instanceof Error`. |
| TC-005 | json parsing / should parse json with errors (null passed) | `parseJson` | `null` | Result `instanceof Error`. |

TC-001 is also F-002 TC-001/TC-010; those are not distinct source tests. The controlled F-002 example uses cwd `/fixture`, preexisting argv `["/node","/runner","./tests/test.js"]`, and obtains `customPath:"/fixture/customFormatExample.json"`; it is not a capture of the test runner. [SA-005]

### Exact source fixture bytes

Each code block is a JSON string encoding the complete ASCII file bytes, not the file's parsed value. Decode `\t` and `\n`; each file has the displayed final LF, no BOM and no CR. [SA-004]

`tests/config/custom_format_correct.json` (143 bytes):

```json
"{\n\t\"name\": \"\",\n\t\"version\": \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\",\n\t\"licenseFile\": \"none\",\n\t\"licenseText\": \"none\",\n\t\"licenseModified\": \"no\"\n}\n"
```

Its complete result is `{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}`. This is derived from the bytes, not a stronger historical test assertion.

**FR-008 exact paired test, `Native-JSON` diagnostic profile:** Let `B` be precisely the 143 decoded bytes above. With `/scan/canonical.json = B`, `parseJson("/scan/canonical.json")` returns the complete ordered object `{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}`. With `/scan/bom.json = EF BB BF || B` (146 bytes, `||` denotes byte concatenation), `parseJson("/scan/bom.json")` returns the native `SyntaxError` produced when `JSON.parse` encounters the leading decoded U+FEFF; it does not return the object. For each direct call stdout and stderr are exactly `""`, and no exit is initiated. Under this named profile, error class and offending leading character are fixed; the native message, stack and extra error properties are deliberately not fixed because the source does not pin the Node/V8 version. This is a static derivation, not an observed runtime capture. [SA-002] [SA-003] [SA-004]

`tests/config/custom_format_broken.json` (116 bytes):

```json
"{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"
```

The first invalid quote is byte/UTF-16 offset 16, line 3 column 2. Later defects are a missing comma and final brace; the parser returns only the first encountered error. The exact native message is runtime-dependent. [SA-003]

`customFormatExample.json` (161 bytes):

```json
"{\n\t\"name\": \"\",\n\t\"version\": \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\",\n\t\"copyright\": \"\",\n\t\"licenseFile\": \"none\",\n\t\"licenseText\": \"none\",\n\t\"licenseModified\": \"no\"\n}\n"
```

Its complete parsed result is `{"name":"","version":"","description":"","licenses":"","copyright":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}`. TC-001's actual report remains runner- and graph-dependent. [SA-004]

For TC-004, assume a POSIX host, accessible parent, and absent `./NotExitingFile.json`. The returned native error has `code:"ENOENT"`, `syscall:"open"`, and `path:"./NotExitingFile.json"`; its message, errno and property order depend on Node and OS. Direct calls do not apply nopt path resolution. Both TC-003 and TC-004 return their errors without printing or exiting; stdout and stderr are `""` for the isolated calls. [SA-003]

## Success Criteria

- **SC-001**: All five source assertions and all acceptance scenarios pass under their stated conditions.
- **SC-002**: Each of the seven ordered branches has a positive example and no format-loading failure is silently replaced by an empty object.

## Assumptions

- The pinned source is license-checker 25.0.1; fixture `/scan` and file contents are controlled, static derivations, not an execution of the source. [SA-001] [SA-003]
- Debugging is disabled for the isolated stream contract; F-002 and F-010 own their respective diagnostics. [SA-003]
- The unpinned Node version can change native exception message wording and enumerable error properties; do not treat an invented wording as source evidence. [SA-003]
- For the worked null-root diagnostic only, assume a modern V8/Node variant with the stated plural `properties` message. This is a chosen illustrative runtime family, not a pinned source release or an execution result. Error stack, excerpts and banners are outside the workspace contract. [SA-003]

## Open Questions

None blocking this slice. Native error message wording and native enumerable properties are runtime-dependent, not application-authored; the controlled examples state their assumptions and preserve the error boundary. [SA-003]

## Evidence

- **SA-001**: `specs/USE-CASES.md` F-003 and dependencies.
- **SA-002**: CodeGraphContext indexed `/workspace/lib/index.js`, `parseJson` and `init`.
- **SA-003**: `specs/ANALYSIS.md` §§ Input-Field Inventory, Diagnostics and Exit Codes, Output Field Contract, Realistic fixture, Untested behaviour and Open Questions.
- **SA-004**: `specs/ANALYSIS.md` § Source Test Inventory, custom formats and JSON parsing; § Source test fixtures (contents).
- **SA-005**: `specs/flag-parsing/SPEC.md`, source test and deterministic runner reconstruction.
