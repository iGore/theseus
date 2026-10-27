# Migration coordination index

Source: license-checker 25.0.1, commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`.
Inputs: [ANALYSIS.md](ANALYSIS.md), [USE-CASES.md](USE-CASES.md).
Target language: Go. Application: root `target/`. Documentation: root `specs/`.

## Requirement dispatch

All Spec-Writers dispatched; completeness awaits the Phase 1 Verifier gate.

| ID | Requirement artifact |
| --- | --- |
| F-001 | [CLI invocation](cli-invocation-help-version/SPEC.md) |
| F-002 | [Argument parsing](argument-parsing-defaults/SPEC.md) |
| F-003 | [Dependency graph](installed-dependency-graph/SPEC.md) |
| F-004 | [License derivation](license-metadata-file-derivation/SPEC.md) |
| F-005 | [Filtering and policy](filtering-license-policy/SPEC.md) |
| F-006 | [Rendering](report-rendering-color/SPEC.md) |
| F-007 | [File export](output-files-license-export/SPEC.md) |
| F-008 | [Diagnostics](diagnostics-debug-errors/SPEC.md) |
| F-009 | [Custom format](custom-format-configuration/SPEC.md) |

## Gates and retry routing

1. Reconstruction: all nine specifications produced. Phase 1 Verifier returned FAIL (2026-10-26): 121/130 checks passed. Analyzer corrections dispatched for inventory anchors/classifications and tokenizer timing; Spec-Writer corrections dispatched for F-003/F-005/F-008 sequencing. Authenticated override goldens remain externally blocked. Reverification required after role corrections; no phase transition authorized.
2. Planning: not started. Architect revalidates preserved legacy architecture after all specifications and Phase 1 gate pass. Parallel Planners then produce per-folder PLAN.md; Phase 2 gate required.
3. Implementation: not started. Task Decomposers follow completed plans; Builder follows completed task packages. Phase 3 golden, build, vet and test gates required.

### Phase 1 retry status

Reverification at 2026-10-26T18:38:53Z: FAIL, 130/143 checks passed. Inventory anchors, unconditional classifications, all nine basic specification checks and tokenizer sequencing corrections passed. Seven additional unconditional paths need static probe designs; Analyzer dispatched to extend its owned probe inventory. Authenticated captures for all override paths remain unavailable. No transition to Phase 2 authorized; rerun Phase 1 verification after probe-design correction.

### Current gate — externally blocked

Reverification at 2026-10-26T18:42:54Z: FAIL, 123/137 checks passed (expanded/restructured checks). All static reconstruction, nine specifications, inventory, tokenizer consistency and P-001–P-013 probe-design checks passed. No remaining substantive agent-actionable Phase 1 reconstruction defect identified. Thirteen authenticated override goldens and exact Node/resolved-dependency baseline remain missing. Earlier retry assignments are resolved; no phase completion or transition authorized.

Resume input from maintainers: authenticated fixtures for P-001–P-013 plus recorded mode/flag/edge coverage, exact stdout/stderr/status and report/export bytes; reproducible input trees and invocation/environment metadata; provenance linking pinned commit to exact Node and direct/transitive dependency versions, OS/TTY/color/debug settings; explicit volatile-value normalization allowlist if needed. Static seam assertions cannot replace captures. Route supplied evidence to Analyzer for incorporation, then rerun the Phase 1 Verifier before Architect.

### Superseding user decision — source-derived compatibility

The user explicitly approved proceeding with source-code-derived test fixtures **without guaranteed byte parity**, after being informed that agents cannot run the original and such fixtures are not authenticated original outputs. This supersedes the earlier strict-parity choice, not the source-execution prohibition. Scope remains all nine reconstructed functionalities and Go as target. No functionality is silently dropped.

Route to Analyzer: generate provenance-labelled static fixture inputs and source-derived expected bytes/assertions and choose/document an explicit compatibility baseline rather than pretending to recover a historic installation. Route all specifications to their owners for consistent acceptance language. Verifier must distinguish static fixture completeness from authenticated source parity, report the latter as explicitly waived under this decision, and check a per-mode/flag Conformance Matrix. The previous strict Phase 1 failure remains historical; no new phase PASS is assumed.

## Conformance Matrix

Baseline: `static-compat-v1`. Every row below is **compatible**, not authenticated source-identical. The authoritative detailed fixture mapping and per-cell limitations are [coverage.json](fixtures/source-derived/coverage.json); fixture provenance, seam contracts and symbolic paths are [README](fixtures/source-derived/README.md). Exact expected fixture bytes remain test obligations; structural assertions cover declared limited surfaces. No feature is implicitly excluded.

| Mode or flag | Classification |
| --- | --- |
| Default tree | compatible |
| JSON / --json | compatible |
| CSV / --csv | compatible |
| Markdown / --markdown | compatible |
| Summary / --summary | compatible |
| --production | compatible |
| --development | compatible |
| --csvComponentPrefix | compatible |
| --out | compatible |
| --unknown | compatible |
| --onlyunknown | compatible |
| --version / -v | compatible |
| --color | compatible |
| --start | compatible |
| --help / -h | compatible |
| --relativeLicensePath | compatible |
| --exclude | compatible |
| --customPath | compatible |
| --customFormat | compatible |
| --files | compatible |
| --failOn | compatible |
| --onlyAllow | compatible |
| --direct | compatible |
| --packages | compatible |
| --excludePackages | compatible |
| --excludePrivatePackages | compatible |
| DEBUG diagnostics and variable runtime error text | compatible |

Analyzer supplied source-derived fixtures (manifest, coverage, report bytes and independent parser/color/diagnostics/export contracts). All nine specifications updated. Latest Phase 1 compatibility gate: FAIL, 148/149 checks passed (2026-10-26T19:11:55Z). Only F-006 incorrectly counts 185 instead of 179 existing mode cells and blanket-requires six declared structural-only cells. Correction routed to F-006 Spec-Writer; reverification required. Prior strict-parity blocker reports are historical, not current approval to skip verification.

## Open coordination blockers

## Current stage status

Latest Phase3 independent gate (2026-10-27T11:22:36Z): FAIL145/149 solely commitment gate; all implementation/artifact/executable/coverage checks PASS under static-compat-v1. No substantive implementation blocker. Build/vet/uncached test/race and exact help/version independently pass. User explicitly authorized **Target vollständig ersetzen**: commit fresh target replacement, specs/tests/fixtures, including92 unrecreated legacy target deletions and7 recreated replacements; exclude all unrelated edits. Route scope-isolated commit to Builder, then final Verifier on committed artifacts and executable. Workflow not yet declared complete.

Phase 1 reverified PASS, 198/198 checks, 2026-10-26, under explicitly approved `static-compat-v1`. Historical parity is waived, not authenticated. F-006 matrix correction verified; all prior role-owned reconstruction defects closed. Architect dispatched with all nine SPEC.md inputs and shared fixture/baseline contracts; expected output `specs/ARCHITECTURE.md`. Phase 2 in progress, not complete. After architecture delivery, dispatch one Planner per listed folder, then run Phase 2 gate. Fixture/test commitment remains required at final gate.

Architect delivered revised `ARCHITECTURE.md`; input artifact exists and includes layout, package/data decisions, composition root and 25-flag propagation. Nine background Planners dispatched, each with matching SPEC and shared architecture; expected per-folder `PLAN.md`. Collect all nine before Phase 2 Verifier. No task decomposition or implementation authorized yet.

All nine plans delivered. Phase 2 Verifier FAIL225/228: DeliveryOptions ownership, unassigned bootstrap, export fixture length. Architect corrected length to10 bytes and decided F001 sole module bootstrap owner, F007 sole deliver.DeliveryOptions owner after F002 foundation. F001/F002/F007 Planners dispatched to align plans; foundation remains independent, final CLI integration late. Reverify after all three return. Phase 3 not started.

Phase 2 corrections reverified PASS279/279 at 2026-10-26T19:36:42Z. Phase 2 complete. Phase 3 started: nine Task Decomposers dispatched, each receives matching PLAN.md/SPEC.md and shared ARCHITECTURE.md; expected TASKS.md per folder. Wait for all packages before Builder. No target code generated yet. Current acceptance remains compatible static fixtures, not authenticated source parity.

All nine TASKS.md delivered by owners. Builder dispatched for fresh Go implementation in target/, task execution and per-folder BUILD.md evidence. Required immutable fixture acceptance179 byte mode cells plus6 structural cells and producing-stage/integration tests. Builder must preserve unrelated edits and user-owned staged deletions; no broad Git commit authorized. Phase3 completion requires independent build/vet/test/executable/fixture verification and safe commitment of owned tests/fixtures without sweeping unrelated staged changes. Implementation in progress, no completion claim.

Initial Builder delivered only module bootstrap and fixture-integrity harness (F001 T001/T003), not production rewrite or CLI. Tests/race/vet infrastructure pass; executable entrypoint missing. Nested delegation hit depth limit. Retry path: coordinator dispatches bounded sibling Builders sequentially, without nested delegation, beginning F002 model/parser foundation, followed by diagnostic foundation and dependency-ordered leaf slices. All unfinished tasks remain unchecked; no Phase3 gate claim.

- B-001: authenticated source-output matrix unavailable; historical byte-parity guarantee explicitly waived by superseding user approval. Static fixture compliance remains mandatory; no claim of authenticated outputs.
- B-002: `static-compat-v1` chosen as compatibility baseline, not recovered historical Node/dependency provenance. Architect must document full target dependency/table choices.
- F-006 fixture-count and structural-cell acceptance consistency: corrected and verified PASS; no current reconstruction gate defect.
- Existing staged target deletions belong to user; do not silently restore old implementation.
- Preserved legacy architecture claims and prior approvals/PASS claims do not carry over.

Only Phase 1 is verified complete under the compatible scope. Agents must not install or execute live source; final live differential verification is manual and outside this workflow.
