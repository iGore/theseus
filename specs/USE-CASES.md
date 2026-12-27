# license-checker migration dispatch

Source: `license-checker` 25.0.1, commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`. Process in checklist order; each item owns one `specs/<slug>/SPEC.md`. `Depends on` names upstream contracts, not all transitively related items. `ready` means the item can be specified from the recorded static evidence; it does not mean implemented, verified against the source executable, or checked off.

## Functionality Checklist

- [ ] F-001 — CLI invocation, help and version | **Status:** ready | **Slug:** `cli-invocation` | **Depends on:** none | **Source:** `bin/license-checker`, `package.json` | **Tests:** `tests/bin-test.js` | **Evidence:** manifest bin/name/version, bin's help/version guards, Analysis §Entry Points and §Diagnostics and Exit Codes.
- [ ] F-002 — Flag parsing and defaults | **Status:** ready | **Slug:** `flag-parsing` | **Depends on:** F-001 | **Source:** `lib/args.js` | **Tests:** `tests/test.js` | **Evidence:** `raw`, `has`, `clean`, `setDefaults`, `parse`, nopt contract and args tests.
- [ ] F-003 — Custom format loading | **Status:** ready | **Slug:** `custom-format` | **Depends on:** F-002 | **Source:** `lib/index.js`, `customFormatExample.json` | **Tests:** `tests/test.js` | **Evidence:** `parseJson`, `init` customPath assignment, custom JSON fixtures; record projection is F-006.
- [ ] F-004 — License classifier and filename candidates | **Status:** ready | **Slug:** `license-classification` | **Depends on:** none | **Source:** `lib/license.js`, `lib/license-files.js` | **Tests:** `tests/license.js`, `tests/license-files-test.js` | **Evidence:** full ordered regex/candidate tables and SPDX parser contract.
- [ ] F-005 — Installed npm dependency graph | **Status:** ready | **Slug:** `installed-graph` | **Depends on:** F-002 | **Source:** `lib/index.js` | **Tests:** `tests/bin-test.js`, `tests/test.js` | **Evidence:** `init` reader options/callback, indexed read-installed, normalized node fields and realistic graph trace.
- [ ] F-006 — Extract package license records | **Status:** ready | **Slug:** `package-records` | **Depends on:** F-003, F-004, F-005 | **Source:** `lib/index.js` | **Tests:** `tests/test.js` | **Evidence:** `flatten`, `include`, Input-Field Inventory, Record Construction and ordered field contract. Includes custom fields, repository/author overrides, README and license evidence files, notices and copyright.
- [ ] F-007 — Normalize and select records | **Status:** ready | **Slug:** `record-selection` | **Depends on:** F-006 | **Source:** `lib/index.js` | **Tests:** `tests/test.js`, `tests/packages-test.js` | **Evidence:** `init` callback before policy loop, Selection and Policy steps 1–4, SPDX correction/satisfaction trace and license exclusion fixtures. Explicit separate FR: a private record becomes `UNLICENSED` even without `--excludePrivatePackages`.
- [ ] F-008 — License policy and early failure | **Status:** ready | **Slug:** `license-policy` | **Depends on:** F-002, F-007 | **Source:** `bin/license-checker`, `lib/index.js` | **Tests:** `tests/failOn-test.js`, `tests/test.js` | **Evidence:** both flags preflight, comma warning, `init` semicolon lists and policy loop, diagnostics.
- [ ] F-009 — JSON, tree, summary, CSV and Markdown | **Status:** ready | **Slug:** `report-rendering` | **Depends on:** F-002, F-003, F-007 | **Source:** `bin/license-checker`, `lib/index.js` | **Tests:** `tests/test.js`, `tests/packages-test.js` | **Evidence:** bin format precedence/JSON, renderer functions, treeify rules and output field/whitespace contract.
- [ ] F-010 — Output delivery and callback diagnostics | **Status:** ready | **Slug:** `output-delivery` | **Depends on:** F-002, F-007, F-008, F-009 | **Source:** `bin/license-checker`, `lib/index.js` | **Tests:** `tests/bin-test.js`, `tests/test.js` | **Evidence:** bin callback and `shouldColorizeOutput`, log/output separation, `asFiles`, `files`/`out`/stdout precedence, LF and copy semantics.

## Status

Ten items ready; no blocked dispatch items. No source installation, execution, or parity run. See `ANALYSIS.md` for test-by-test evidence, fixture, graph assumptions and open uncertainties.

## Slug

The `Slug` on each checklist row is the unique folder name, with no case-specific suffix or secondary index.

## Evidence Summary

Manifest and README provide version, CLI surface and documented examples; whole indexed CLI and library code supplies control/data contract; six indexed test files constrain historical examples; indexed dependencies supply resolver, SPDX, argument parsing, ANSI and tree semantics. `ANALYSIS.md` separates documented samples, source assertions and derived realistic output.

## Open Questions

Historical dev graph and some bytes referenced by source tests are absent from the index. Native Node error-message details are not fully pinned. None prevents dispatch; preserve these evidence boundaries and do not claim those inputs/outputs were run or fully recovered.
