---
name: codegraphcontext
description: >
  Use this skill for repository reconstruction with the CodeGraphContext MCP:
  symbol lookup, callers/callees, call chains, dependency and dead-code
  analysis over the indexed source/ graph.
---

# CodeGraphContext

## Purpose

Use this skill when a role needs repository reconstruction, symbol lookup, call-graph tracing, dependency analysis, or code-intelligence support from CodeGraphContext (CGC).

This skill is a usage guide for the CodeGraphContext MCP. It does not replace CodeGraphContext as an external access layer.

CGC indexes a local repository into a queryable code graph. Evidence therefore comes from graph queries over indexed code, not from full-text search over a hosted repository.

## When to use

- reconstruct a bounded source module
- inspect repository structure and module boundaries
- locate definitions, references, callers, callees, and class hierarchies
- trace call chains from an entry point through the stages that produce output
- detect dead code or complexity hotspots that shape the migration slice
- gather traceable repository evidence for `ANALYSIS.md` or `SPEC.md`
- trace requirements back to concrete code locations

## Preconditions

- The repository under analysis is mounted at `/workspace` inside the CGC container and indexed into the shared `cgc-data` volume.
- If a query returns nothing, verify the index first with `list_indexed_repositories` before concluding that the code does not exist.
- Bootstrap and re-index commands live in `CGC.md`.

## Required inputs

- bounded module or migration slice
- repository or path scope when known
- concrete question to answer
- target artifact that will consume the evidence

## Tool map

Use the narrowest tool that answers the question:

| Need | Tool |
|---|---|
| confirm what is indexed | `list_indexed_repositories`, `get_repository_stats` |
| index or refresh a path | `add_code_to_graph`, `check_job_status`, `watch_directory` |
| find code by keyword or symbol | `find_code` |
| callers, callees, class hierarchy, dependencies | `analyze_code_relationships` |
| precise or unusual graph question | `execute_cypher_query` (read-only) |
| full text of a file (top-level code, README, `package.json`) | `execute_cypher_query`: `MATCH (f:File) WHERE f.path ENDS WITH 'bin/license-checker' AND NOT f.path CONTAINS 'node_modules' RETURN f.source` |
| unused code in the slice | `find_dead_code` |
| complexity hotspots | `calculate_cyclomatic_complexity`, `find_most_complex_functions` |
| third-party package semantics | `add_package_to_graph` |

### Reading whole files

Long tool results are cut before you see them. A result that ends with a note such as `last line cut` or `full output saved to` is incomplete, and what follows the cut was never read.

- Read one file per query. Never combine several files, and never match by bare file name (`ENDS WITH 'README.md'` also returns every dependency's README).
- For the application's own files add `AND NOT f.path CONTAINS 'node_modules'`; for a dependency name its folder: `f.path ENDS WITH 'node_modules/<library>/<file>'`.
- A query that returns no rows means the path filter is wrong, not that the file is missing: list paths with `MATCH (f:File) RETURN f.path` and retry.
- When a result was cut, or the file is large (`RETURN size(f.source)` above 20000), read it in parts until the end: `RETURN substring(f.source, 0, 20000)`, then `substring(f.source, 20000, 20000)`, and so on.
- Do not write an artifact from a partially read file, and do not report the code as unavailable: finish reading first.

## Workflow

### 1. Bound the search

- confirm the slice, package, directory, or symbol to inspect
- confirm the repository is indexed before querying
- avoid whole-repository exploration unless the task explicitly requires it

### 2. Collect structure evidence

- use `find_code` and `get_repository_stats` to map the relevant files
- identify likely entry points, interfaces, models, and tests

### 3. Collect symbol and relationship evidence

- locate definitions for key functions, classes, types, routes, or commands with `find_code`
- use `analyze_code_relationships` to trace callers, callees, and inheritance
- follow the call chain from the entry point to the observable output for behavior-replacing rewrites
- fall back to `execute_cypher_query` only when the higher-level tools cannot express the question
- every `File` node carries its complete text in `source`, and every `Function` node its complete body; read them before declaring code unavailable

### 4. Record evidence

- capture file paths, symbols, and short factual notes
- distinguish direct evidence from inferred conclusions
- keep evidence tied to the current bounded slice

### 5. Handoff cleanly

- summarize only the evidence needed by the downstream artifact
- include unresolved ambiguities as open questions

## Expected outputs

Provide compact, traceable evidence with:

- bounded scope
- key files and symbols
- dependency or call-flow notes
- source references
- open questions or ambiguity notes

## Guardrails

- prefer CodeGraphContext evidence over intuition
- read `source/` only through CodeGraphContext tools; never with `grep`, `rg`, `find`, `glob`, `cat`, the `read` tool, or other shell or file tools
- do not invent behavior that is not visible in the repository context
- treat an empty result as "not indexed or not matched", never as proof of absence
- keep `execute_cypher_query` read-only; never mutate the graph to make a query fit
- do not install or run the live source system to answer a reconstruction question
- do not expand scope beyond the agreed migration slice
- use Context7 separately for external package or framework documentation
