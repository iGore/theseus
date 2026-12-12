# AGENTS.md

## Purpose

This repository is a starter for a subagent-based migration workflow.
It defines a spec-first pipeline implemented in OpenCode.

## Repository structure

- `.opencode/agents/`: Markdown agent profiles with YAML frontmatter
- `opencode.jsonc`: OpenCode configuration for MCP servers and default agent selection
- `.agents/skills/`: Agent Skills directories with `SKILL.md`
- `Dockerfile`, `docker-compose.yml`, `CGC.md`: CodeGraphContext bootstrap (image build, indexing, usage notes)
- `source/`: the pinned source system that CodeGraphContext indexes
- `README.md`: quickstart and MCP setup notes
- `specs/`: repository-root folder for all workflow artifacts (analysis, specs, plans, tasks, build notes)
- `target/`: repository-root folder for the generated Go application code only

## Canonical role order

Use the following flow unless there is a strong reason to deviate:

1. `Analyzer`
2. `Spec-Writer`
3. `Architect`
4. `Planner`
5. `Task Decomposer`
6. `Builder`

The `Orchestrator` coordinates handoffs, artifact gates, and retry decisions across the full flow. It must remain coordination-only and must not perform Analyzer, Spec-Writer, Architect, Planner, Task Decomposer, or Builder work itself.

## Phase model

- Phase 1 `Rekonstruktion`: `Analyzer -> Spec-Writer`
- Phase 2 `Transformationsplanung`: `Architect -> Planner`
- Phase 3 `Neuimplementierung`: `Task Decomposer -> Builder`

The Orchestrator spans all three phases, coordinates handoffs, and enforces the transition gates between them.

## Role intent

- `Analyzer`: reconstruct the bounded source module from repository structure, symbols, dependencies, build metadata, and supporting docs, and emit a complete functionality inventory with traceable checklist items
- `Spec-Writer`: condense one Analyzer functionality slice into one dedicated textual specification artifact in Markdown
- `Architect`: derive a Go target architecture, framework/library choices, and implementation structure from the specification using Context7-backed best practices
- `Planner`: translate specification and architecture decisions into an ordered Go reimplementation plan with work packages
- `Task Decomposer`: break the migration plan into small, implementation-ready Go coding tasks for the builder
- `Builder`: reimplement target code in Go from the specification and architecture decisions, then record technical verification evidence

## Artifact ownership

Each agent owns exactly the artifacts it produces. No agent may write another agent's artifacts.

| Agent | Produces | Location |
|---|---|---|
| Analyzer | `ANALYSIS.md`, `USE-CASES.md` | `specs/` |
| Spec-Writer | `SPEC.md` (one per ready item) | `specs/<slug>/` |
| Architect | `ARCHITECTURE.md` | `specs/` |
| Planner | `PLAN.md` (one per `SPEC.md`; work packages, order, dependencies) | `specs/<slug>/` |
| Task Decomposer | `TASKS.md` (one per matching `PLAN.md` and `SPEC.md`; executable coding tasks) | `specs/<slug>/` |
| Builder | Go source files + `BUILD.md` | `target/` + `specs/<slug>/` |
| Orchestrator | Handoffs and phase status (coordination only; no dedicated artifact) | — |
| Verifier | `VERIFIER REPORT` (ephemeral, not persisted) | — |

## MCP usage

- `CodeGraphContext`: primary MCP for reconstruction work — repository structure, symbol lookup, callers/callees, call chains, and code-intelligence tasks over the indexed code graph
- `Context7`: primary MCP for target-stack planning and implementation — framework, package, library, and best-practice documentation

Do not model these MCPs as skills. They are external context/access layers.

`CodeGraphContext` runs locally via Docker and needs no API key. Keep any secrets out of tracked repo files and use `opencode.local.jsonc` for local-only overrides.

## Working rules

- Keep the workflow spec-first: do not jump from analysis straight to implementation.
- Keep the migration slice bounded and explicit.
- Keep the Orchestrator focused on orchestration only: it routes work, enforces gates, and tracks handoffs and phase status without a dedicated specification index. It must not draft stage artifacts on behalf of specialist roles. Use the Analyzer-owned `USE-CASES.md` as the functionality index and discover specifications directly under `specs/<slug>/SPEC.md`.
- Have workflow artifacts live under the repository-root `specs/` folder unless the user explicitly requests a different location. All `specs/...` paths in this repository are relative to the repository root.
- Keep the two root folders strictly separated: `specs/` holds documentation artifacts only, `target/` holds the generated Go application only. Never write specs, plans, or task lists under `target/`, and never write Go source under `specs/`.
- Store `SPEC.md`, `PLAN.md`, `TASKS.md`, and `BUILD.md` under `specs/<use-case-slug>/` and store shared `ARCHITECTURE.md` under `specs/`.
- Each use-case folder contains one `SPEC.md`, one corresponding `PLAN.md`, and one corresponding `TASKS.md`. Multiple user stories inside a specification share that plan and task list. `PLAN.md` defines the work packages, order, dependencies, and verification strategy; `TASKS.md` decomposes those packages into small coding tasks with concrete files and acceptance checks.
- Treat Go as the default target reimplementation language unless the user explicitly requests another language.
- Use Context7 wherever current framework, package, library, or best-practice documentation is needed for planning or implementation.
- When `USE-CASES.md` defines multiple functionality items, let the Orchestrator fan out one `Spec-Writer` per functionality item in the background.
- After shared architecture is available, let the Orchestrator fan out one `Planner` per use-case folder containing `SPEC.md` in the background.
- After use-case-scoped plans are available, let the Orchestrator fan out one `Task Decomposer` per use-case-scoped plan in the background.
- Treat `PLAN.md` as a living checklist artifact: preserve traceability and do not silently delete unfinished work.
- Treat `TASKS.md` as the execution checklist; Builder should update checkboxes as implementation completes.
- Give each agent only the context and MCP access needed for its current phase.
- Prefer documented evidence over intuition.

## Parity verification: in-flow vs. manual

For behavior-replacing rewrites, parity is verified in two distinct places —
keep them separate:

- **In-flow (automated, test-driven):** the Analyzer captures example/golden
  outputs once from the pinned source version and commits them as fixture
  files. The Builder builds test-driven against them and commits byte-level
  golden tests across the recorded mode × flag matrix and edge set; the
  Verifier confirms those tests exist, are byte-level, cover the matrix, and
  pass (`go test ./...`). **No agent installs or runs the live source system.**
- **Manual (out-of-flow, done by the maintainers at the end):** a live
  differential run of the actually-installed source system vs. the target
  binary across the full matrix. This is a deliberate human step performed
  once before release. It is **not** a phase gate and must never be wired into
  the agent flow. The committed golden outputs exist precisely to make this
  final manual run cheap and likely to pass on the first try.
- Intentional, declared differences live in a `## Conformance Matrix`
  (`identical` / `compatible` / `out-of-scope`); claiming "same results" while
  undeclared `compatible`/`out-of-scope` rows exist is a defect.

## CodeGraphContext bootstrap

Build the image and index `source/` into the shared `cgc-data` volume:

```bash
docker compose up -d --build
```

The MCP server is registered in `opencode.jsonc` under the key `codegraphcontext`
and starts its own container against the same volume. Start OpenCode from the
repository root so the configured `./source` mount resolves. Re-index and reset
commands are documented in `CGC.md`.

## Context7 bootstrap

```bash
opencode mcp add context7 -- npx -y @upstash/context7-mcp
```
