# Feature Specification: CLI Invocation, Help and Version

**Created**: 2026-12-26  
**Status**: Draft  
**Input**: F-001 — CLI invocation, help and version.

## Scope

The `license-checker [options]` entry point and its early help/version exits. Parsing and defaults belong to F-002; policy validation to F-008; scanning to F-005–F-007; report rendering and callback diagnostics to F-009 and F-010. There are no subcommands, required positional arguments or positional configuration. [SA-001]

## User Scenarios & Testing

### User Story 1 - Discover usage (Priority: P1)

A user requests help and receives the source's complete usage text without starting a scan.

**Why this priority**: Usage discovery is the primary entry point.

**Independent Test**: Invoke with `--help` and compare the complete streams and status below.

**Acceptance Scenarios**:

1. **Given** the realistic `/scan` fixture in `ANALYSIS.md` § Realistic fixture, **When** invoked with `--start /scan --help`, **Then** stdout is empty, stderr is exactly the help example below, and exit status is `0`. [SA-002]
2. **Given** the same fixture, **When** invoked with `--help --version --failOn MIT --onlyAllow ISC`, **Then** the identical help output is emitted and status is `0`; neither the version output nor the conflicting-policy error is emitted. [SA-001] [SA-002]
3. **Given** the same fixture, **When** invoked as `license-checker --start /scan -h`, **Then** stdout is empty, stderr is exactly the complete help bytes below, and exit status is `0`. [SA-001] [SA-002]

### User Story 2 - Identify version (Priority: P2)

A user requests the release version without scanning.

**Why this priority**: Version discovery helps identify the executable.

**Independent Test**: Invoke with `--version` and check both streams and status.

**Acceptance Scenarios**:

1. **Given** the realistic `/scan` fixture, **When** invoked with `--start /scan --version`, **Then** stdout is empty, stderr is `25.0.1\n`, and exit status is `1`. [SA-002]
2. **Given** the same fixture, **When** invoked with `--version --failOn MIT --onlyAllow ISC`, **Then** stdout is empty, stderr is `25.0.1\n`, and exit status is `1`, without a policy-conflict diagnostic. [SA-001] [SA-002]
3. **Given** the same fixture, **When** invoked as `license-checker --start /scan -v`, **Then** stdout is empty, stderr is exactly the complete version bytes below (`25.0.1\n`), and exit status is `1`. [SA-001] [SA-002]

### User Story 3 - Invoke the scanner (Priority: P3)

A user invokes the command normally and execution proceeds to the scanner.

**Why this priority**: This establishes the invocation boundary; scanner behavior is specified in its owning slices.

**Independent Test**: Reproduce TC-001 with the source test's working directory and installed fixture.

**Acceptance Scenarios**:

1. **Given** the source root and its test-time installed graph, **When** `node <bin>` is spawned with cwd `ROOT` and `stdio: 'ignore'`, **Then** the exit status is `0`. [SA-003]
2. **Given** `/scan` and the realistic fixture, **When** invoked with `--help` following a discarded positional argument `ignored`, **Then** the output and status are exactly the help example below. This is derived from code. [SA-001] [SA-002]

### Edge Cases

- Help takes precedence if both help and version are true; version takes precedence over policy validation. [SA-001]
- `-h` and `-v` are shorthand for help and version; shorthand parsing and termination by `--` are owned by F-002. [SA-001]
- Without an early exit, callback error reporting and continued rendering are owned by F-010, not this slice. [SA-002]

## Requirements

### Functional Requirements

- **FR-001**: Expose the single command `license-checker [options]`; do not require a subcommand or positional configuration. [SA-001]
- **FR-002**: After parsing, if help is truthy, emit the exact help contract below to stderr, emit nothing to stdout, and exit `0`; do so before version, policy validation, file reads and scanning. [SA-001] [SA-002]
- **FR-003**: Otherwise, if version is truthy, emit `25.0.1\n` to stderr, emit nothing to stdout, and exit `1`, before policy validation, file reads and scanning. [SA-001] [SA-002]
- **FR-004**: If neither early guard applies, continue the regular invocation pipeline; preserve TC-001's observed exit status for its stated fixture. [SA-003]
- **FR-005**: Recognize the help and version shorthand results `-h` and `-v` as the corresponding parsed flags; the parsing mechanics are specified by F-002. [SA-001]

### Output Contract

- Help fields in emission order: version line `license-checker@25.0.1`, blank line, the 21 option lines shown below with a blank line before `--version`, then the whitespace suffix described below. No dynamic record fields, sentinels, or collection sorting apply. [SA-002]
- Help uses LF line endings and exactly three leading spaces on each option line. After the final `:)`, the exact suffix is `\n \n\n` (one space between the first and second LF); all bytes go to stderr, stdout is empty, exit `0`. [SA-002]
- Version is exactly `25.0.1\n` on stderr, empty stdout, exit `1`. Neither early exit writes a report file. [SA-001] [SA-002]

### Complete output examples

For `/scan` as defined in `ANALYSIS.md` § Realistic fixture, `license-checker --start /scan --help` yields empty stdout, exit `0`, and stderr consisting of the following text **followed by** `\n \n\n` (the fenced text itself excludes that suffix):

```text
license-checker@25.0.1

   --production only show production dependencies.
   --development only show development dependencies.
   --unknown report guessed licenses as unknown licenses.
   --start [path of the initial json to look for]
   --onlyunknown only list packages with unknown or guessed licenses.
   --json output in json format.
   --csv output in csv format.
   --csvComponentPrefix column prefix for components in csv file
   --out [filepath] write the data to a specific file.
   --customPath to add a custom Format file in JSON
   --exclude [list] exclude modules which licenses are in the comma-separated list from the output
   --relativeLicensePath output the location of the license files as relative paths
   --summary output a summary of the license usage
   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list
   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list
   --direct look for direct dependencies only
   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list
   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list
   --excludePrivatePackages restrict output to not include any package marked as private

   --version The current version
   --help  The text you are reading right now :)
```

For the same fixture, `license-checker --start /scan --version`: stdout `""`; stderr `"25.0.1\n"`; exit `1`. This nonzero exit is intentional. Both examples are derived from code, not executed. [SA-002]

## Source Test Cases

| ID | Source test name | Command under test | Exact input | Exact expected value |
|---|---|---|---|---|
| TC-001 | `tests/bin-test.js` · `should exit 0` | executable `bin/license-checker` | `spawn('node',[bin],{cwd:ROOT,stdio:'ignore'})`; `ROOT = path.join(__dirname,'../')` | `code == 0`; streams ignored by the test. [SA-003] |

## Success Criteria

- **SC-001**: All help and version acceptance scenarios match stderr byte-for-byte, stdout and exit status.
- **SC-002**: TC-001 passes in the stated test environment.

## Assumptions

- The source identity is `license-checker` version `25.0.1`, pinned source snapshot `de6e9a42513aa38a58efc6b202ee5281ed61f486`. [SA-001]
- The realistic fixture is the static, unexecuted `/scan` fixture specified in `ANALYSIS.md`; early help/version output does not depend on its records. [SA-001] [SA-002]
- The historical source test's installed graph is environment-specific; its exit assertion is not a claim that all normal invocations succeed. [SA-003]

## Evidence

- **SA-001**: `specs/ANALYSIS.md` § Entry Points, § Inputs and Outputs, § End-to-End Pipeline; `specs/USE-CASES.md` F-001.
- **SA-002**: `specs/ANALYSIS.md` § Diagnostics and Exit Codes, including Verbatim help lines.
- **SA-003**: `specs/ANALYSIS.md` § Source Test Inventory, Executable tests.
