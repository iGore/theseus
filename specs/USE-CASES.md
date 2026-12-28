# license-checker — Analyzer dispatch

Source: `license-checker` 25.0.1, commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`. Evidence and tests: [ANALYSIS.md](ANALYSIS.md). Stable IDs are dependency-ordered; checkboxes are reserved for downstream completion.

## Functionality Checklist

- [ ] **F-001 — CLI invocation and argument parsing** — Status: `ready`; Slug: `cli-invocation`; Depends on: none. Source files: `bin/license-checker`, `lib/args.js`, `package.json`. Source test files: `tests/bin-test.js`, `tests/failOn-test.js`, `tests/test.js`. Evidence: `raw`, `clean`, `setDefaults`, `parse`; executable's help/version/conflict/comma branches; ANALYSIS.md records nopt's exact stderr debug calls and supports-color's ordered raw-argv/env/TTY detection, distinct from the parsed color gate.
- [ ] **F-002 — Load a custom format** — Status: `ready`; Slug: `custom-format`; Depends on: F-001. Source files: `lib/index.js`, `customFormatExample.json`. Source test files: `tests/test.js`. Evidence: `init` customPath assignment and `parseJson` including error-as-data. Field projection is owned by F-004.
- [ ] **F-003 — Identify license evidence** — Status: `ready`; Slug: `license-evidence`; Depends on: F-001. Source files: `lib/license.js`, `lib/license-files.js`, `lib/index.js`. Source test files: `tests/license.js`, `tests/license-files-test.js`, `tests/test.js`. Evidence: SPDX passthrough, ordered regexes, `flatten` manifest/readme/files sequence and copyright/text transformations.
- [ ] **F-004 — Resolve installed packages and assemble records** — Status: `ready`; Slug: `package-records`; Depends on: F-001, F-002, F-003. Source files: `lib/index.js`, `lib/args.js`. Source test files: `tests/test.js`. Evidence: `init` → read-installed → `flatten`/`include`; normalize and project paths/metadata/keys; custom field override and resolver contracts.
- [ ] **F-005 — Sort, normalize and restrict results** — Status: `ready`; Slug: `result-selection`; Depends on: F-004. Source files: `lib/index.js`. Source test files: `tests/test.js`, `tests/packages-test.js`. Evidence: `init` sorted/restricted maps, sentinel overrides, onlyunknown/exclusions, private/package selectors and empty-scan callback error.
- [ ] **F-006 — Enforce license policy** — Status: `ready`; Slug: `license-policy`; Depends on: F-001, F-005. Source files: `lib/index.js`, `bin/license-checker`. Source test files: `tests/test.js`, `tests/failOn-test.js`. Evidence: init’s semicolon list prep, postrestriction check and exit on first failure; CLI conflict/warning bytes owned by F-001.
- [ ] **F-007 — Render or copy results** — Status: `ready`; Slug: `report-output`; Depends on: F-001, F-002, F-005, F-006. Source files: `bin/license-checker`, `lib/index.js`. Source test files: `tests/test.js`, `tests/bin-test.js`, `tests/packages-test.js`. Evidence: executable color/formatter/sink precedence and callback error messages, `asTree`, `print`, `asSummary`, `asCSV`, `asMarkDown`, `asFiles`.

## Status

Seven ready items. No non-ready in-scope items identified. Runtime-derived details and historical fixture gaps are documented, not treated as blockers.

## Slug

Every inline slug above maps to `specs/<slug>/`; dispatch one `SPEC.md` per entry in checklist order.

## Evidence Summary

Normalized args/schema → installed package graph + discovered evidence → ordered record map/restrictions → policy gating → render/copy. The complete fixture and record field-order contract are in ANALYSIS.md. Do not treat package graph discovery as a directory walk or the README's historical examples as modern emission order.

## Open Questions

Historical dev fixture bytes, runtime Error enumerable ordering, and the host Node console's inspection/wrapping of nopt debug objects are not fully verifiable from the index. The analysis separates exact nopt arguments and capability rules from host formatting assumptions; nothing needs a user decision before Spec-Writer dispatch.
