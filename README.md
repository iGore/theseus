# theseus

Starter repository for the Theseus migration setup.

The OpenCode agent definitions are now written in a `spec-kit`-inspired prompt-template style so each role has explicit inputs, outputs, and handoff gates.

## Original-software reference

The repository-root [`reference/`](reference/README.md) folder holds the one-time
capture of the pinned original application: input fixtures, exact invocations,
raw outputs, exit codes, generated files, and source/runtime/dependency provenance.
Keep this baseline fixed. Comparison with the rewritten application is a later
step and is not part of reference generation.

Check the saved reference's integrity without running either application:

```bash
python3 scripts/record-reference.py verify --output reference
```

Measure how much of the original and its libraries the reference cases execute
(runs the original in a temporary copy, needs `source/node_modules`):

```bash
python3 scripts/measure-source-usage.py
```

Compare run time, memory and output stability of the original and the Go target on
seven large public projects (downloads about 10 GB into the given folder):

```bash
python3 scripts/measure-performance.py /tmp/license-checker-performance
```

## MCP Setup

The repo uses one MCP across Codex and OpenCode:

- `CodeGraphContext` for repository and code-intelligence access via a locally built Docker image (`cgc:local`)

Current project assets:

- `.codex/agents/` for Codex agent definitions such as `analyzer.toml`, `spec-writer.toml`, and `architect.toml`
- `.opencode/agents/` for OpenCode agent definitions that mirror the Codex role set in Markdown frontmatter format
- `opencode.jsonc` for OpenCode MCP and default-agent configuration
- `.agents/skills/` for reusable Agent Skills directories (`skill-name/SKILL.md`)
- `Dockerfile`, `docker-compose.yml`, `CGC.md` for the CodeGraphContext bootstrap setup (image build, indexing, usage notes)
- `specs/` for all workflow artifacts (created by the agents)
- `target/` for the generated Go application (created by the Builder)

## CodeGraphContext check

Build the image and index `source/`:

```bash
docker compose up -d --build
```

Verify the index:

```bash
docker compose run --rm cgc list
```

## Current subagent flow

`Analyzer -> Spec-Writer -> Architect -> Planner -> Task Decomposer -> Builder`

- This now mirrors the full conceptual model from the report: a migration pipeline coordinated by one `Orchestrator` across reconstruction, transformation planning, and re-implementation.
- The `Orchestrator` is coordination-only: it delegates to specialist roles, enforces handoff gates, and may maintain coordination artifacts, but it must not take over analysis, specification, planning, decomposition, or build work itself.
- Phase 1 `Rekonstruktion`: `Analyzer -> Spec-Writer`
- Phase 2 `Transformationsplanung`: `Architect -> Planner`
- Phase 3 `Neuimplementierung`: `Task Decomposer -> Builder`
- `Analyzer` reconstructs the bounded source module from code, repository metadata, and supporting docs, then writes a complete functionality inventory with traceable checklist items.
- `Spec-Writer` produces one dedicated textual specification artifact per functionality item selected by the Orchestrator.
- `Architect` plans the Go target architecture and selects suitable packages from their documentation and best practices.
- `Planner` derives an ordered Go reimplementation plan with work packages from the specification and architecture.
- `Task Decomposer` turns that plan into implementation-ready Go coding tasks.
- `Builder` reimplements in Go from the specification, architecture outputs, and decomposed work packages, then records build/test evidence.

## OpenCode setup

The repo now ships the same migration roles for OpenCode under `.opencode/agents/`:

- `orchestrator.md` as the primary agent
- `analyzer.md` as a subagent
- `spec-writer.md` as a subagent
- `architect.md` as a subagent
- `planner.md` as a subagent
- `task-decomposer.md` as a subagent
- `builder.md` as a subagent

These prompts now follow a more template-oriented structure inspired by `github/spec-kit/templates`, with named stage artifacts such as `ANALYSIS.md`, `OVERVIEW.md`, `USE-CASES.md`, `SPEC.md`, `ARCHITECTURE`, `PLAN.md`, `TASKS.md`, and `BUILD.md`.

`ANALYSIS.md`, `OVERVIEW.md`, `USE-CASES.md`, and `ARCHITECTURE.md` are intended to live under the repository-root `specs/` folder, while the generated Go application lives under the repository-root `target/` folder. Each functionality item gets its own use-case folder under `specs/<use-case-slug>/` containing `SPEC.md`, `PLAN.md`, `TASKS.md`, and `BUILD.md`. The Analyzer-owned `USE-CASES.md` is the functionality index; the Orchestrator discovers specifications directly in those folders and tracks handoffs without a separate specification index.

The workflow is strictly serial. The Orchestrator invokes one `Spec-Writer` per functionality item from `USE-CASES.md` in dependency order, then the Architect, then one `Planner` per use case. In Phase 3 it finishes one use case at a time: `Task Decomposer`, `Builder`, and a Verifier check that also runs the built executable. Phases are closed once their gate has passed; the workflow never goes back to an earlier phase. Tasks are cut to one function each, ordered bottom-up, and built test-first from the reconstructed source tests. `PLAN.md` is the living checklist for planning progress, while `TASKS.md` is the execution checklist for the Builder. Go is the default target reimplementation language across Architect, Planner, Task Decomposer, and Builder.

The textual specification is the main handoff artifact between reconstruction and implementation. `AGENTS.md` acts as the shared rule layer across all roles, matching the thesis' emphasis on a persistent instruction artifact for build hints, conventions, and workflow guardrails.

OpenCode MCP configuration is tracked in `opencode.jsonc`. `CodeGraphContext` is already configured in `opencode.jsonc` and starts its MCP container via `docker run` against the shared `cgc-data` volume, so it sees the same graph as the CLI. Start OpenCode from the repository root so the configured `./source` mount resolves.

For local OpenCode-only overrides, copy `opencode.local.jsonc.example` to the ignored `opencode.local.jsonc` and fill in local credentials there.
`CodeGraphContext` runs entirely locally and needs no API key.
