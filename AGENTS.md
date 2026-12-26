# AGENTS.md

## Purpose

This repository is a starter for a subagent-based migration workflow.
It defines a spec-first pipeline implemented in OpenCode.

## Repository structure

- `.opencode/agents/`: Markdown agent profiles with YAML frontmatter
- `opencode.jsonc`: OpenCode configuration for MCP servers and default agent selection
- `.agents/skills/`: Agent Skills directories with `SKILL.md`
- `Dockerfile`, `docker-compose.yml`, `CGC.md`: CodeGraphContext bootstrap (image build, indexing, usage notes)
- `source/`: the pinned source system that CodeGraphContext indexes (license-checker 25.0.1, commit `de6e9a42513aa38a58efc6b202ee5281ed61f486`)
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

The phases run strictly one after another. Each phase ends with a Verifier gate; repairs happen inside the phase before that gate. Once a gate has passed, the phase is closed: its artifacts are frozen, its roles are not invoked again, and the workflow never restarts from Phase 1. A gap found later is resolved in the current phase or recorded as `Blocked:`. Frozen means the documents; Go code under `target/` stays open to the Builder of the current use case, including code an earlier use case wrote.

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
- Read the source CLI in `source/` only through the CodeGraphContext MCP. Do not read, list, or search files under `source/` with `grep`, `rg`, `find`, `glob`, `cat`, the `read` tool, or any other shell or file tool.
- Exception for the Builder: libraries the Architect marks `reimplement` are ported from their indexed code and data under `node_modules/`, read through the CodeGraphContext MCP. The source application's own code is still implemented from the artifacts only.
Do not model this MCP as a skill. It is an external context/access layer.

`CodeGraphContext` runs locally via Docker and needs no API key. Keep any secrets out of tracked repo files and use `opencode.local.jsonc` for local-only overrides.

## Working rules

- Keep the workflow spec-first: do not jump from analysis straight to implementation.
- Keep the migration slice bounded and explicit.
- Have workflow artifacts live under the repository-root `specs/` folder unless the user explicitly requests a different location. All `specs/...` paths in this repository are relative to the repository root.
- Keep the two root folders strictly separated: `specs/` holds documentation artifacts only, `target/` holds the generated Go application only. Never write specs, plans, or task lists under `target/`, and never write Go source under `specs/`.
- Store `SPEC.md`, `PLAN.md`, `TASKS.md`, and `BUILD.md` under `specs/<use-case-slug>/` and store shared `ARCHITECTURE.md` under `specs/`.
- Each use-case folder contains one `SPEC.md`, one corresponding `PLAN.md`, and one corresponding `TASKS.md`. Multiple user stories inside a specification share that plan and task list. `PLAN.md` defines the work packages, order, dependencies, and verification strategy; `TASKS.md` decomposes those packages into small coding tasks with concrete files and acceptance checks.
- Treat Go as the default target reimplementation language unless the user explicitly requests another language.
- The workflow is strictly serial: exactly one agent is active at a time, and the Orchestrator waits for it to return before invoking the next.
- Build bottom-up in the smallest possible steps: one task is one function with its test, starting with functions that depend on nothing else. Prefer more, smaller tasks over fewer, larger ones.
- Build test-first: the source repository's own test cases are reconstructed in `ANALYSIS.md`, carried into each `SPEC.md`, and rebuilt as Go tests before the function they exercise.
- Every use case wires its own stage into the executable as its last task. Placeholder implementations are allowed in test files only.
- Treat `PLAN.md` as a living checklist artifact: preserve traceability and do not silently delete unfinished work.
- Treat `TASKS.md` as the execution checklist; Builder should update checkboxes as implementation completes.
- Prefer documented evidence over intuition.
- A blocked task is noted with `Blocked: <reason>` in `TASKS.md` and skipped; it never ends the run.
- End your work with a reply of at most five lines: status, files written, open blockers. Do not repeat artifact contents in the reply.
- Run one Orchestrator session at a time. Two sessions writing `specs/` and `target/` concurrently leave no stable state to verify.

## Non-goals

These are out of scope. They are never tasks, blockers, or open risks:

- behaviour on platforms other than the one the target is built and tested on (for example Windows paths and shells)
- byte-exact reproduction of source-runtime artifacts: stack traces, runtime version banners, and the runtime's handling of invalid Unicode

This covers only what the runtime adds to a diagnostic from its own state: the call stack, source locations and source excerpts. What the executed code determines stays in scope, also when no application code handles the failure and the runtime is the one that prints it: the kind of failure, its message, the stream it is written to and the exit status. A runtime or library value that the application passes on as data into its own records or output is application behaviour and stays in scope.

## Parity verification (manual only)

Comparing the target with the original application is a manual step the
maintainers perform at the end. It is not part of the agent flow and not a
phase gate: no agent installs or runs the source system or writes
golden-output tests.

