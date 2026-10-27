# static-compat-v1 fixtures

**Source-derived expectations, not executed or authenticated source captures.**
Source: license-checker 25.0.1, commit
`de6e9a42513aa38a58efc6b202ee5281ed61f486`.
User expressly approved proceeding without guaranteed byte parity, documented
in `specs/SPECS.md` under “Superseding user decision”. The source was neither
installed nor executed; target output was never used to author expected bytes.

## Files and test contract

- `manifest.json`: report cases, evidence, inputs, expected paths/lengths/SHA256.
- `coverage.json`: all 25 flags, fixture coverage and explicit compatible limits.
- `cases/P-001` … `P-013`: complete ordered expected scan records, normalized
  resolver-output input, options/config, physical regular-file inputs and tree
  manifest, branch assertions, five-mode raw report/stdout/stderr bytes.
- `cases/P-001-unknown`: repeat private override with unknown/dependencyPath.
- `cases/P-011-csv`: repeat licenseText derivation with original `_args.csv=true`,
  including quote substitution and CR/LF flattening.
- `cases/M-*`: rendering, custom fields, filters, sentinels, absent fields,
  arrays, quote/newline nonescaping, sanitized licenseText and path variants.
- `cases/I-*` plus `installed/basic`: minimal actual installed tree; all,
  production, development, both flags, direct profiles across five modes.
- `diagnostics/*/manifest.json`: independent fixed stream/status expectations.
- `parser/manifest.json`, `color/manifest.json`: typed defaults/paths and key
  mutation/ANSI profile assertions. These are value assertions, not captured
  CLI streams.
- `exports/manifest.json`: binary source bytes including CR/LF/NUL/invalid UTF-8,
  scoped output path and files-over-out precedence. Compare bytes, not text.

`input-records.json` is the renderer input and **expected final scan record map**,
not a raw package manifest. For P cases build the normalized-node/files input,
test derivation/normalization against that map, then render. `assertions.json`
also tests pre-final state (notably P-013 empty license and P-003 readme mutation).
For selection M cases use `selection-input-records.json` to test the selection
stage before comparing to `input-records.json`. For I cases materialize the
installed tree and scan it. Renderer-only tests are not scan/selection tests.
Other M cases are deliberately render seams and need additional producing-stage
assertions where `coverage.json` says so.

Each report's `.report` is the CLI's formattedOutput, written raw by `--out`.
`.stdout` adds one console LF, `.stderr` is empty, status 0 for these cases.
For Markdown helper tests remove the CLI-added last LF; CSV/tree/summary helpers
return the report unchanged. JSON is a CLI mode, not an exported source helper.
Do not assert that warning/error cases use these empty stderr files; use their
independent manifests or structural diagnostics assertions.

Create fresh empty directories even when `tree-manifest.json` has zero entries.
Replace `<ROOT>` with the chosen absolute POSIX fixture root **in inputs and
expected bytes**. `<CASE>` means case directory and `<DEST>` export destination.
These are symbolic static parameters, not normalization of runtime observations.
Expected hashes describe the original tokenized bytes; compare a substituted
copy against actual output. Do not trim, sort JSON fields, normalize line endings
or regenerate expectations from target output. Config key order is significant.
P-011's licenseText has intentional CR/LF. CSV/Markdown contain intentionally
unescaped quote/newline values.

P cases derive with the **fixed original options** in their manifest, then render
that resulting record through each helper/mode. Merely selecting a different
renderer in this seam must not retroactively alter derivation options. In a real
CLI CSV scan `_args.csv=true` changes licenseText derivation: use P-011-csv, not
P-011's noncsv derivation expected record, for that integration assertion. Direct
callable flatten without `_args` follows the same sanitization branch as CSV.

## Chosen compatibility baseline (B-002)

- POSIX paths, UTF-8 report encoding, LF generated line endings; non-TTY;
  parsed color false and debug disabled except explicit assertion cases.
- Source application ordering/rules are authoritative. Dependency contracts use
  the versioned documentary references in ANALYSIS.md: read-installed 4.0.3,
  nopt 4.0.1, treeify 1.1.0, chalk 2.4.1, debug 3.1.0, mkdirp 0.5.1,
  spdx-correct 3.0.0, spdx-expression-parse 3.0.0, spdx-satisfies 4.0.0.
  These are **contract reference versions, not an installed lockfile**.
- Stable first-appearance order for summary count ties is an explicit selected
  rule. It is not a claim about the unpinned historic Node sort.
- Full dependency-graph, normalization and SPDX functionality remains required;
  the compact fixture tree is not permission to implement physical-only walking,
  tiny SPDX allowlists or a subset of the classifier. Architect must document
  full dependency/table choices and implement all reconstructed branches.
- Exact historic Node inspection/stack/errno text, debug timestamps/durations,
  environment auto-color, transitive normalization/ID versions, platform readdir
  order and nested-tree formatting are **compatible**, not authenticated identical
  cells. Assert error category, timing, stream, fields and ordering as appropriate.
- No feature is silently out of scope. Only the already excluded installation,
  network and maintenance surfaces are out of scope.

## Provenance and independent review

`../generate_static.py` is an inspectable Analyzer authoring script. It uses
explicit hand-derived expected P/I records and limited scalar render
transcriptions from source index.js:475–591 and bin:84–104. This may itself have
reconstruction defects; committed results are compatibility acceptance fixtures,
not evidence that running the original produced them. Byte testing against these
files proves target compliance with the selected baseline only. It cannot prove
historic source parity. B-001 authenticated-parity gate is **waived, not resolved**.
Manual maintainer differential verification is separate and never an agent gate.

The original `../recorded/*` files and `../probes/override-probes.json` are
preserved with their original fragment/design provenance. They must not be
relabelled as captures. The manifest plus `coverage.json` is a practical matrix,
not an exhaustive Cartesian product or an executed coverage claim.
