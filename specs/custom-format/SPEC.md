# Feature Specification: Load a custom format

**Created**: 2026-12-28  
**Status**: Draft  
**Input**: F-002 — Load a custom format

## Scope

Load a JSON value from `customPath`, or retain a directly supplied `customFormat`, and hand the resulting value to package traversal. F-001 owns argument parsing and absolute CLI path resolution; F-004 owns field inclusion, projection, and unchecked access; F-007 owns report formatting and observable CLI streams. Thus this slice emits an intermediate value, not a report or process exit. Realistic multi-record report examples and the null-schema process failure belong to those downstream slices. [SA-01] [SA-02]

Evidence: [SA-01] `specs/ANALYSIS.md` Input-Field Inventory, Function Inventory, custom configuration dependency contract and Source Test Inventory; [SA-02] `specs/USE-CASES.md` F-002 and `specs/cli-invocation/SPEC.md`; [SA-03] CodeGraphContext `lib/index.js:261` `init` and `:593` `parseJson`; [SA-04] ANALYSIS realistic fixture and Source fixtures; [SA-05] ANALYSIS Untested behaviour and custom Error contract.

## User Scenarios & Testing

### User Story 1 — Load a custom layout (Priority: P1)

A user supplies a JSON layout file and the scanner receives its exact parsed value.

**Why this priority**: File-based configuration is the primary purpose of this slice.

**Independent Test**: Load `/audit/layout.json` from the realistic fixture without running a package scan.

**Acceptance Scenarios**:

1. **Given** `/audit/layout.json` contains the exact fixture JSON in the output contract, **When** `customPath` is `/audit/layout.json`, **Then** the loaded value is the exact ordered object shown there. [SA-03] [SA-04]
2. **Given** direct `customFormat` is `{"name":"old"}` and `/audit/layout.json` has the fixture content, **When** both are supplied, **Then** the file object replaces the direct object completely, including its `name:"none"` value. [SA-03] [SA-04]
3. **Given** `customPath` is absent or `""` and `customFormat` is `{"name":"old"}`, **When** scan initialization begins, **Then** the existing object remains `{"name":"old"}` and no custom file is read. [SA-03]
4. **Given** the two directly supplied records and schema D in the FR-006 boundary example, **When** initialization loads `/audit/custom-d.json` and hands the result to a recording consumer, **Then** the consumer receives exactly the schema D object shown in that example, with the supplied records unchanged. [SA-01] [SA-03]

### User Story 2 — Preserve load failures as data (Priority: P2)

A caller receives a failure value as the configuration, rather than a thrown load exception or a replacement empty object.

**Why this priority**: Error shape affects downstream field selection and must not be hidden.

**Independent Test**: Load a nonexistent file and inspect the returned error and its enumerable fields.

**Acceptance Scenarios**:

1. **Given** `/audit/missing.json` does not exist, **When** that string is loaded, **Then** the returned value is an Error with `code:"ENOENT"`, `syscall:"open"`, `path:"/audit/missing.json"` and `errno:-2` **uncertain**, with enumerable key order `["errno","code","syscall","path"]` **uncertain**; it is assigned as `customFormat`, not thrown. [SA-03] [SA-05]
2. **Given** a file contains `{`, **When** it is loaded, **Then** the result is a truthy SyntaxError object with message `Unexpected end of JSON input` **uncertain**, and `Object.keys(result)` equal to `[]` under the Error-descriptor assumption, not `null` or `{}`. [SA-03] [SA-05]
3. **Given** a direct loader input of `null`, **When** it is loaded, **Then** the returned value is an Error whose message is exactly `did not specify a path` and whose enumerable keys are `[]`. [SA-03] [SA-05]
4. **Given** an unprivileged process is denied opening `/audit/layout.json`, **When** it is loaded, **Then** the returned Error has message `EACCES: permission denied, open '/audit/layout.json'` and ordered enumerable pairs `[["errno",-13],["code","EACCES"],["syscall","open"],["path","/audit/layout.json"]]` under the POSIX baseline assumption, **uncertain**; no exception is thrown by the loader. [SA-05]
5. **Given** `tests/config/custom_format_broken.json` has the exact bytes in TC-005, **When** it is loaded, **Then** the SyntaxError message is `Unexpected token ' in JSON at position 16` under the legacy baseline assumption, **uncertain**, and its enumerable keys are `[]`. [SA-05]

### User Story 3 — Preserve non-object JSON (Priority: P3)

A caller can pass syntactically valid JSON without an imposed schema.

**Why this priority**: Rejecting primitive or null configurations would change source behavior.

**Independent Test**: Load `null`, an array, a string and a number from files and compare values exactly.

**Acceptance Scenarios**:

1. **Given** file contents `null`, `["x","y"]`, `"ab"` and `42` respectively, **When** each is loaded, **Then** the values are respectively null, the two-element array, string `ab` and number `42`; none is rejected or coerced. [SA-03] [SA-05]
2. **Given** file contents `{"z":1,"2":"two","1":"one","a":false}`, **When** loaded, **Then** JavaScript own-key enumeration is `["1","2","z","a"]`, with values unchanged. [SA-01] [SA-03]

### Edge Cases

- An empty string is falsy as `customPath` in `init`, but `parseJson("")` directly attempts to read it and returns the resulting filesystem Error. [SA-03]
- JSON `null` is a successfully loaded null value, distinct from an absent custom format; F-004 owns the resulting unchecked property access. A malformed document produces a truthy Error rather than null. [SA-01] [SA-05]
- Errors are not callback scan errors merely because loading failed; their values are passed onward, where enumerable properties may affect output. [SA-03] [SA-05]

## Requirements

### Functional Requirements

- **FR-001**: Before dependency traversal, after the optional `scanning %s` debug call, initialization MUST check JavaScript truthiness of `customPath`; when truthy it MUST synchronously call the loader and assign its result to `options.customFormat`, replacing any existing value, before resolver invocation. When falsy it MUST retain the existing value, including absence. Example collision: direct `{"name":"old"}` plus fixture file → fixture object; absent path plus that object → `{"name":"old"}`. [SA-03]
- **FR-002**: The loader MUST accept only a string path; any other value MUST return a new Error with message `did not specify a path`, not throw. Example `null` → Error(message=`did not specify a path`, enumerable keys `[]`). [SA-03] [SA-05]
- **FR-003**: For a string path, the loader MUST read the complete file synchronously as UTF-8 and apply native `JSON.parse` semantics without schema validation. Example fixture path → the exact six-field object below; file bytes `["x","y"]` → array `["x","y"]`. [SA-03] [SA-04]
- **FR-004**: The loader MUST catch file-read and JSON-parse errors and return the actual Error as data, preserving its type, message, and enumerable properties rather than replacing it with an empty map or throwing. Example missing `/audit/missing.json` → ENOENT Error with the properties in Story 2, **uncertain**. Denied open and malformed JSON MUST preserve the exact baseline values in the error fixtures below. Do not apply the package-manifest parser's enhanced error wrapper. [SA-03] [SA-05]
- **FR-005**: The returned value MUST preserve JSON types, values, own-property ordering and falsy values. Examples `null` → null; `false` → false; `{"a":false,"b":null}` → object with keys `["a","b"]` and exact values false and null. Do not equate null, Error, an empty object, or an absent custom format. [SA-01] [SA-03]
- **FR-006**: Hand the loaded or directly supplied custom-format value unchanged to the consumer before record projection. The exact independently testable boundary example follows. TC-001 through TC-003 also exercise the consumer's integration with F-004; their historical assertions are preserved in the source test table, without making F-004 a prerequisite for implementing or testing this loader. [SA-01] [SA-03]

**FR-006 boundary example — derived from code.** Supply the following two records directly to a recording consumer as test inputs, not to the loader or a resolver. There are no other records. They are test context, not a purported F-002-produced record map. [SA-01] [SA-03]

```json
[
  {"name":"demo","version":"1.0.0","license":"MIT"},
  {"name":"abbrev","version":"1.0.9","license":"ISC","description":"Like ruby's abbrev module, but in js"}
]
```

Let `/audit/custom-d.json` contain exactly `{"name":"<<Default Name>>","description":"<<Default Description>>","pewpew":"<<Should Never be set>>"}` and call the F-002 initialization boundary with `customPath:"/audit/custom-d.json"`. The consumer captures the loader-produced `customFormat`, exactly:

```json
{
  "name": "<<Default Name>>",
  "description": "<<Default Description>>",
  "pewpew": "<<Should Never be set>>"
}
```

The consumer's record inputs remain exactly the two objects above, in the same order. No record projection or serialization is performed by F-002. The captured custom-format keys are exactly `["name","description","pewpew"]`; no keys are added or removed. This boundary example uses the same schema D as TC-001/TC-002 without claiming to reproduce historical `R` or requiring F-004. [SA-01] [SA-03]

### Output Contract

The loader returns one value, not a serialized text stream: no report header, indentation, delimiter, trailing newline, output file, stdout, stderr or exit status is produced by `parseJson`. An Error is an object value, not an error exit. Debug output from surrounding `init` is a separate optional call; output routing and scan effects belong to F-007. [SA-03]

**Realistic fixture, complete intermediate output**: cwd `/audit/desk`; `/audit/layout.json` contents:

```json
{"name":"none","description":"n/a","licenseModified":"no","path":false,"licenseText":"none","copyright":"none"}
```

Returned value: object with exact own key order `["name","description","licenseModified","path","licenseText","copyright"]` and exact respective values `["none","n/a","no",false,"none","none"]`. No sorting or aggregation occurs. The loaded value has all six fields; `path:false` is not deleted. F-004 determines the records, including installed-but-undeclared `extra@1.0.0`; F-007 renders the complete report. [SA-04]

**Error-as-data fixtures**: these are returns, not stderr text or exit codes. All runtime-derived values are baseline assumptions and **uncertain**. `message` and `stack` are non-enumerable own properties and `name` is inherited. [SA-03] [SA-05]

| Input | Type and exact message | Enumerable ordered pairs |
|---|---|---|
| direct `null` | Error: `did not specify a path` | `[]` |
| missing `/audit/layout.json` | Error: `ENOENT: no such file or directory, open '/audit/layout.json'` | `[["errno",-2],["code","ENOENT"],["syscall","open"],["path","/audit/layout.json"]]` |
| denied open `/audit/layout.json` | Error: `EACCES: permission denied, open '/audit/layout.json'` | `[["errno",-13],["code","EACCES"],["syscall","open"],["path","/audit/layout.json"]]` |
| readable TC-005 malformed fixture | SyntaxError: `Unexpected token ' in JSON at position 16` | `[]` |
| readable empty file or file containing `{` | SyntaxError: `Unexpected end of JSON input` | `[]` |

TC-005's first invalid single quote is UTF-16 offset 16, line 3 column 2. A modern V8 alternative is `Expected double-quoted property name in JSON at position 16 (line 3 column 2)`; the selected exact example uses the historical legacy baseline, not a normalization performed by the source. Never add the unrelated parser wrapper's `position`, `code`, or `systemError`. [SA-05]

### Algorithm Fidelity

Complete ordered rules for loading and assignment [SA-03]:

| Order | Condition | Action and worked example |
|---|---|---|
| 1 | At `init`, `customPath` truthy | Assign `options.customFormat = parseJson(options.customPath)` even if another format exists or the result is an Error. `customPath:"/audit/layout.json"` plus `customFormat:{"name":"old"}` → fixture object. |
| 2 | At `init`, `customPath` falsy or absent | Leave `customFormat` unchanged. `customPath:""` plus `customFormat:{"name":"old"}` → `{"name":"old"}`. |
| 3 | Loader input not a string | Return new Error `did not specify a path`. `null` → Error, not thrown. |
| 4 | Loader input string, read succeeds and native JSON parsing succeeds | Return parsed JSON as-is. File `false` → Boolean false; file `{"a":1}` → object `{"a":1}`. |
| 5 | Loader input string, read or parse fails | Catch and return the actual Error object. Missing `/audit/missing.json` → ENOENT Error; file `{` → SyntaxError. |

Dependency to replicate: native `fs.readFileSync` with `{encoding:'utf8'}` followed by native `JSON.parse`; successful parsing must retain JSON number, Boolean, string, null, array and object distinctions, and JS own-property enumeration order including ascending integer-index keys before other insertion-ordered keys. A replacement MUST match this contract; Story 3 exercises type and ordering. Error enumerable properties are part of the downstream data contract. [SA-03] [SA-05]

### Key Entities

- **Custom format value**: arbitrary JSON value, direct option, or returned Error; it is passed unchanged to traversal.
- **Custom path**: string path or absent/falsy option; F-001 resolves CLI path arguments.

## Source Test Cases

All tests are from `tests/test.js`; `R` is the project root and `D` is `{name:'<<Default Name>>',description:'<<Default Description>>',pewpew:'<<Should Never be set>>'}`. Exact assertions, including weak comparisons, are preserved. FR-006 covers TC-001–003; FR-002–004 cover TC-004–007. [SA-01] [SA-04]

| ID | Source test name | Function or command | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | and give us results (should parse local with unknown and custom format) | `init` | start R, `customFormat:D` | `Object.keys(output).length > 70`; `output['abbrev@1.0.9'].description` = `Like ruby's abbrev module, but in js` |
| TC-002 | should create a custom format using customFormat successfully | `init` | start R, `customFormat:D` | Each row's `name`, `description`, `pewpew` not equal undefined; each `pewpew` = `<<Should Never be set>>` |
| TC-003 | should create a custom format using customPath | parse argv then `init` | `--customPath ./customFormatExample.json`, start R; example file = `{"name":"","version":"","description":"","licenses":"","copyright":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}` | Separately parsed schema is not undefined or null; for every row and schema key, value is not equal to literal string `'undefined'`. |
| TC-004 | should parse json successfully (File exists + was json) | `parseJson` | `./tests/config/custom_format_correct.json` = `{"name":"","version":"","description":"","licenses":"","licenseFile":"none","licenseText":"none","licenseModified":"no"}` | Result not undefined or null; `licenseModified` = `no`; `licenseText` truthy. |
| TC-005 | should parse json with errors (File exists + no json) | `parseJson` | `./tests/config/custom_format_broken.json`, exact contents below | Result `instanceof Error` is true. |
| TC-006 | should parse json with errors (File not found) | `parseJson` | `./NotExitingFile.json`, missing | Result `instanceof Error` is true. |
| TC-007 | should parse json with errors (null passed) | `parseJson` | `null` | Result `instanceof Error` is true. |

TC-005 bytes: `"{\n\t\"name\": \"\",\n\t'version': \"\",\n\t\"description\": \"\",\n\t\"licenses\": \"\"\n\t\"licenseFile\": \"none\",\n\t\"licenseModified\": \"no\"\n"`; no closing brace.

## Success Criteria

- **SC-001**: All seven source test assertions pass when their historical fixture and downstream dependencies are available.
- **SC-002**: All acceptance scenarios produce the exact intermediate value and key order specified.
- **SC-003**: The six realistic fixture fields survive loading in order, and loading failures remain Error values rather than becoming thrown load failures.

## Assumptions and Open Questions

- Standard Node Error descriptors make `message` and `stack` nonenumerable and `name` inherited; POSIX `open` errors use `errno:-2` for ENOENT and `errno:-13` for EACCES, with key order `errno,code,syscall,path`. Error values and ordering are **uncertain** baseline assumptions, not source-test assertions. An actual denied open by an unprivileged process is required for the EACCES example; EPERM is distinct. [SA-05]
- Historical test `R` denotes the source test installation; its more-than-70-record dependency fixture is not reconstructed by this slice. [SA-01]
- Historical Node 6/8 legacy V8 diagnostics are the selected baseline for malformed JSON examples above; newer V8 wording differs and is **uncertain**. Source code passes the native error through without wrapping or normalization. Other filesystem origins may carry different properties; report projection remains F-004/F-007. [SA-05]
- Untested worked examples, **derived from code**: `{"name":"old"}` plus the realistic path → exact six-field fixture object; file `null` → null; file `"ab"` → `ab`; malformed `{` → truthy SyntaxError with `[]` enumerable keys under the stated assumption. Actual suppression and report effects are owned by F-004/F-007. [SA-03] [SA-05]
