---
name: cli-analyzer
description: >
  Use this skill when the source module under analysis is a command-line tool.
  It extends the CodeGraphContext skill with CLI-specific reconstruction focus:
  entry points, flag and argument parsing, subcommand dispatch, environment
  variables, exit codes, and dependency-ordered requirements. Use it to ensure
  the USE-CASES.md captures the CLI surface in the order downstream
  Spec-Writers need.
---

# CLI Analyzer

## Purpose

Extend the standard Analyzer reconstruction with CLI-specific depth.
A CLI tool's surface contract (entry points, flags, args, exit codes) is
often the most important behavioral specification and must be captured
before any internal logic can be meaningfully decomposed.

## When to use

- Source module is a CLI tool (has a `bin/`, `cmd/`, or executable entry point)
- Reconstruction must capture flag and argument contracts, not just internal logic
- Requirements ordering matters for downstream Spec-Writer sequence

## CLI-Specific Reconstruction Focus

### 1. Entry Point Mapping

- Locate the executable entry point (e.g. `bin/`, `main.js`, `cmd/root.go`)
- Identify the command dispatch pattern: single command, subcommand tree, or plugin-based
- Record the full invocation signature: `tool [global-flags] <command> [command-flags] [args]`

### 2. Flag and Argument Inventory

For every flag and positional argument, record:
- Name and aliases (short/long form)
- Type (string, boolean, integer, enum)
- Default value and whether it is required
- Mutual exclusion or dependency with other flags
- Description as documented in help text or source comments

Group flags by scope: global flags vs. subcommand-local flags.

### 3. Subcommand Structure

- Map every subcommand and its own flag/arg surface
- Note which subcommands share flags via parent inheritance
- Record aliases and hidden/deprecated commands

### 4. Environment Variables and Config Files

- List every environment variable the tool reads, with fallback precedence
- Note any config file paths and their loading order relative to flags

### 5. Exit Codes and Stderr Contract

- Document known exit codes and their semantics
- Note what goes to stdout vs. stderr (output vs. diagnostic)
- Record any structured output formats (JSON, CSV, plain text) activated by flags

### 6. Value-Transformation Tables

When an output field is the
result of a classification/normalization function, ANALYSIS.md MUST
include the function's *complete, ordered* rule table with the verbatim
output literal of every branch and the no-match/fallback branch — copied
from source, not summarized. The first matching rule wins, so an omitted
earlier rule changes results. Record any third-party transformation the
source delegates to (SPDX validator, tree/CSV/markdown formatter) and the
exact behavior a stdlib-only target must replicate.

### 7. Input-Field Tracing (Data-Flow Reconstruction)

The CLI surface (entry points, flags, exit codes) captures the
*control-flow contract* of the tool, but it does not capture the
*data-flow contract*: how each externally-supplied input field is read,
transformed, and possibly overridden before reaching output. A flag-
centric reconstruction systematically misses behaviour that lives as a
flag-less side effect on a single input field — for instance an input
marker that silently rewrites a sibling field before rendering, an
auxiliary descriptor that suppresses a diagnostic, or a configuration
key that overrides a CLI flag under one undocumented condition. These
defects are invisible to a CLI-first reading and only surface in
differential testing against the source system.

To close this class, ANALYSIS.md MUST contain a section titled
`## Input-Field Inventory` that enumerates, for every input field the
source tool reads from external data sources (configuration files,
manifest or descriptor files, environment variables, stdin, network
responses, or any other input outside the CLI argument vector):

- **Field name and source**: the exact key and where it is read from,
  using the source-system's own naming for both the file or stream and
  the key path within it
- **Default path**: how the field flows through the pipeline when no
  special condition applies — which stage reads it, which fields it
  populates in the in-memory model, which output property it surfaces
  through
- **Conditional overrides**: every code location that assigns this
  field a value different from the one read, regardless of whether a
  CLI flag triggers it. For each override, record: source file and line
  number, the triggering condition expressed in domain terms, the new
  value, and whether any CLI flag, env var, or configuration key
  controls it. An override with no controlling input is an
  *unconditional override* and MUST be called out explicitly as such
- **Test coverage reference**: the test in the source repository that
  exercises each override, if one exists. Tests whose grouping label
  (e.g. `describe` block, test class, or fixture name) suggests a flag
  while the test body actually exercises a flag-less override MUST be
  cross-referenced here, not only under the flag they appear to
  belong to

For every unconditional override identified, the
Spec-Writer downstream MUST surface each override as an explicit FR
in the slice that owns the affected output field, not in the slice
that owns the surface flag whose name the field happens to share.

Skipping this section is permitted only when the source tool consumes
no external data beyond its CLI arguments — a rare case in practice.

### 8. End-to-End Behaviour as an Architectural Anchor

The end-to-end behaviour of the tool (invoke → parse → load → process →
render → exit) is not itself a functionality and MUST NOT be added as a
synthetic entry in USE-CASES.md. It is an architectural
concern and is propagated to ARCHITECTURE.md by the Architect.

ANALYSIS.md MUST therefore contain a dedicated `## End-to-End Pipeline`
subsection that names, for the source system, the ordered sequence of
internal stages between CLI invocation and output rendering, and links
each stage to the functionality slice that implements it. This ordered
sequence is the input the Architect needs to define the Composition
Root of the target system.

### 9. Source-Dependency Behavior Contracts (I/O contract + examples)

When the source delegates non-trivial behavior to a third-party library, the
output identity of the whole tool depends on that library's exact semantics.
Reconstructing the *calling code* is not enough — the Analyzer MUST also
reconstruct the *library's contract*, because a stdlib-only reimplementation
that re-derives it by hand is the dominant cause of divergence.

ANALYSIS.md MUST contain a section titled `## Source-Dependency Contracts`
that lists every dependency whose behavior shapes observable output
(examples of such categories, abstractly: dependency-graph/resolution
libraries, standardized-identifier validators or expression parsers,
output/tree/table formatters, escaping or serialization helpers, path or
URL normalizers). For each one, record:

- **Name, version, and role**: the package as pinned in the source manifest,
  and the one behavior the tool relies on.
- **Input contract**: accepted input shapes/types and relevant options,
  taken from the library itself — not guessed from the call site. Cite the
  source (see "Where library evidence comes from" below).
- **Output contract**: return shape, ordering guarantees, escaping
  rules, sentinel/error values, and any whitespace/formatting it controls.
- **Worked example (mandatory)**: at least one concrete `input → output`
  example for the relied-upon behavior, copied from the library's docs or
  derived by tracing the library's indexed code on a minimal input (do not
  install or run it). Edge inputs
  (empty, malformed, multi-value) should each get an example when they change
  the result. These examples are the contract the target must reproduce.
- **Re-derivation risk**: a one-line note on how hard the behavior is to
  reproduce faithfully (trivial / moderate / standardized-and-deep). This
  feeds the Architect's replacement decision (see the `go-architect` skill).

**Where library evidence comes from**, in this order:

1. **The library's code in the graph.** The source's installed dependencies
   (`source/node_modules/`) are indexed by CodeGraphContext at the pinned
   versions: `File.source` holds each file's full text (including the
   package's README and `package.json`), `Function.source` each function's
   full body. Read the exact implementation the source calls.
2. **The library's documentation** for the version pinned in the source
   manifest: the README in the graph.

Cite which one each contract entry rests on (`code: node_modules/<pkg>/<file>`
or `docs: <source>`).

Trace each such library by hand for the realistic fixture of the `Output Field Contract`, not only for the minimal inputs of the source tests, and record the complete result.

**A library contract never blocks a functionality item.** If the documentation
is thin or missing, derive the contract from the indexed library code and mark
the entry `derived from code`. Only if neither code nor docs are available,
record the call-site behavior, mark the entry `call-site only` with its
re-derivation risk, and keep the item `ready`; list the gap under Open
Questions instead of blocking.

This section gives the Architect the evidence to decide whether to adopt an
equivalent target-language library or reimplement, and gives the Spec-Writer
concrete example I/O to attach to every transformation requirement.

## Dependency-Ordered Requirements

When producing USE-CASES.md for a CLI tool, order functionality
items so that downstream Spec-Writers can work in dependency sequence:

1. **Entry point and invocation model** — must be specified first; all other
   slices depend on knowing how the tool is invoked
2. **Flag and argument parsing** — must come before any behavioral slice
   because every behavioral requirement references specific flags
3. **Core domain logic slices** — in dependency order; a slice that produces
   data another slice consumes must be specified first
4. **Output and rendering** — depends on core logic producing its input
5. **Error handling and exit codes** — cross-cutting, but specify after
   the happy path is clear
6. **Configuration loading** — specify after the flag surface is clear,
   since config often mirrors or overrides flags

Mark each item in USE-CASES.md with its upstream dependency IDs
so the Orchestrator can enforce ordering in Spec-Writer sequence.

## Guardrails

- Do not reconstruct internal logic before the CLI surface is fully mapped
- Do not invent flag semantics — derive from help text, source, or tests only
- Read the source repository's test files and fixtures completely and record every test case (input, asserted values) in the `Source Test Inventory`; scenarios and success criteria are derived from them first, from code second
- If a flag's behavior is ambiguous, record it as an open question rather than guessing
- Keep CLI surface reconstruction separate from internal domain reconstruction
- Do not summarize classification/transformation logic — transcribe the full
  ordered rule table including the fallback branch and verbatim output literals
- Do not install or run the source system;
  comparing the target with the original is a manual step outside this flow
- Read `source/` only through the CodeGraphContext MCP; never with `grep`,
  `rg`, `find`, `glob`, `cat` or the `read` tool
