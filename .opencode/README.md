# Theseus OpenCode Starter

Minimal starter for the spec-first migration workflow described in the report, adapted to OpenCode's agent format.

The OpenCode agent prompts are now structured in a `spec-kit`-inspired template style: each role has explicit required inputs, a single named output artifact, and a repeatable output format.

## Structure

- `.opencode/agents/`: agent profiles as Markdown files with YAML frontmatter
- `.agents/skills/`: reusable cross-agent skill directories
- `opencode.jsonc`: project-local OpenCode configuration with MCP setup

## Included Roles

- `orchestrator.md`: primary agent that coordinates stage order, artifact gates, and retry paths without taking over specialist stage work itself
- `analyzer.md`: subagent for reconstruction of the bounded source module plus a complete functionality inventory
- `spec-writer.md`: subagent for one textual specification artifact per functionality item
- `architect.md`: subagent for target architecture and package planning from the spec
- `planner.md`: subagent for the ordered migration plan and work-package sequence
- `task-decomposer.md`: subagent for turning the plan into implementation-ready coding tasks
- `builder.md`: subagent for target-code implementation from specification and architecture artifacts

## Prompt Template Style

The agent files intentionally mirror patterns from `github/spec-kit/templates`:

- explicit `Required Input`
- one named artifact per stage
- template-shaped output sections
- explicit gates and retry rules

This keeps the prompts reusable and makes stage handoffs easier to audit.

## Quick Start

1. Describe the source system and target system in one task.
2. Choose a bounded demonstration module for the PoC.
3. Start `orchestrator` as the primary agent and keep the order Analyzer -> Spec-Writer -> Architect -> Planner -> Task Decomposer -> Builder.
4. Keep `orchestrator` coordination-only: it should route, gate, and hand off work, not author stage artifacts for the specialist roles.
5. Persist each stage result as an artifact (Markdown or JSON), with `USE-CASES.md` as the dispatch list for the Spec-Writer runs and the textual specification as the main handoff between reconstruction and implementation.

## Three phases from the report

- Phase 1 `Rekonstruktion`: `Analyzer -> Spec-Writer`
- Phase 2 `Transformationsplanung`: `Architect -> Planner`
- Phase 3 `Neuimplementierung`: `Task Decomposer -> Builder`

## Configured MCPs

- `Context7`: documentation and library reference context for authoring, orchestration, and implementation support
- `CodeGraphContext`: code-intelligence and repository context for reconstruction and specification, backed by a local code graph over `source/`

Add `Context7` with:

```bash
opencode mcp add context7 -- npx -y @upstash/context7-mcp
```

`CodeGraphContext` is also preconfigured in `opencode.jsonc` and starts its MCP container locally:

```bash
docker compose up -d --build
```
