---
name: orchestrator-completion
description: >
  Final completion checklist for the whole workflow. Only the Orchestrator
  loads it, once, before declaring the workflow complete. Phase gates are the
  Verifier's own checklist; the Verifier does not load this skill.
---

# Orchestrator Completion

## Purpose

The Orchestrator operates in a self-referential completion loop. Believing
the work is done is not the same as the work being done. This skill provides
the Verifier checklist that must pass before the Orchestrator may stop.

A subjective "I think this phase is complete" is a **completion promise** —
not a completion fact. This checklist (run by the Verifier) must confirm the promise
before the Orchestrator proceeds or stops.

## Completion Loop Protocol

When you believe a phase is complete, have the Verifier run that phase's
checklist below. Treat the phase as complete only when every item passes.
Route each failing item back to the role that owns the artifact, then re-run
the checklist. The workflow is complete when the Phase 3 checklist passes.

Phases run strictly one after another. A phase whose checklist has passed is
closed: its artifacts are frozen and its roles are not invoked again. Only
documents are frozen; Go code under `target/` stays open to the current use case. Repair
only inside the current phase, and never restart from Phase 1.

The `steps` parameter in the agent profile ensures enough iterations to
complete this loop without premature termination.

## Phase 1 Checklist — Rekonstruktion

Invoke the Verifier for Phase 1. The Verifier checks each step granularly:

- ANALYSIS.md exists and has all required sections (Scope, Entry Points, Function Inventory, Risk Map)
- ANALYSIS.md contains `## Use Cases` and `## Requirements Task List` sections (non-empty)
- ANALYSIS.md contains a `## Source Test Inventory` with every source test case (input and asserted values) mapped to an item, and its Function Inventory gives called functions and a level per function
- For source tools that consume external data beyond CLI arguments, ANALYSIS.md contains an `## Input-Field Inventory` section (see `cli-analyzer` skill) listing, for every externally-supplied input field, its default path, every conditional override with source-line reference and triggering condition, and an explicit `unconditional` marker for overrides that no CLI flag, env var, or config key controls.
- Every unconditional override identified in the Input-Field Inventory is surfaced as an explicit FR in the SPEC.md of the slice that owns the affected output field, not only in the slice that owns a flag of the same name
- USE-CASES.md exists, every item has an ID, slug, and explicit status
- Every `ready` item has a SPEC.md with Gherkin scenarios, FR entries with source references, and Success Criteria
- Every SPEC.md has a `## Source Test Cases` table, and every FR has an example with exact input and exact expected output

**Checklist result**: Verifier returns PASS → Phase 1 complete. Any FAIL → continue Phase 1.

## Phase 2 Checklist — Transformationsplanung

Invoke the Verifier for Phase 2. The Verifier checks each step granularly:

- ARCHITECTURE.md exists with Technical Context, Structure Decision, Package Decisions (each with documented reason), and Implementation Order
- For CLI-oriented target systems, ARCHITECTURE.md additionally contains a `## Composition Root` section with entry-point path, ordered stage sequence, concrete stage constructors, and a flag-to-stage propagation table (see `go-architect` skill)
- Every `ready` item has a `PLAN.md` with bottom-up ordered work packages, explicit dependencies, named functions and test cases, and a last work package that wires the use case's stage into the executable

**Checklist result**: Verifier returns PASS → Phase 2 complete. Any FAIL → continue Phase 2.

## Phase 3 Checklist — Neuimplementierung

Invoke the Verifier for Phase 3. The Verifier checks each step granularly:

- Every use-case folder has a TASKS.md with correct format, story labels, and no unchecked boxes other than tasks carrying a `Blocked:` note (list those in the final status)
- Every use-case folder has a BUILD.md with verification evidence
- Every task has a `Test:` note, covers one function, and the last tasks of each use case wire its stage into the executable and test the built executable
- `go build ./...`, `go vet ./...` and `go test ./...` pass from `target/`
- No placeholder implementation is selected in `target/cmd/`, and every built package is reachable from it
- The built executable reproduces a worked example from each use case's SPEC.md (stdout, stderr, exit code, byte for byte)
- For CLI-oriented target systems, an end-to-end binary exists and is verifiable:
  - `target/cmd/<tool>/main.go` is present, derived from the Composition Root section of ARCHITECTURE.md
  - `go build -o /tmp/cli-bin ./cmd/...` from `target/` produces an executable file
  - The binary responds to the standard discovery flags it declares (typically `--help` and `--version`) with the exit codes and output channels defined in the corresponding SPEC.md
  - A pure library build without a `cmd/` entry point counts as FAIL — passing `go build ./...` on packages alone is not sufficient when the migration targets a CLI tool

Comparing the target with the original application is a manual
step the maintainers perform after the flow; it is not part of this checklist.

**Checklist result**: Verifier returns PASS → workflow complete. Any FAIL → continue Phase 3.

## Guardrails

- Do not declare a phase complete if any checklist item is unverified
- Do not assume a run produced its artifact — confirm the artifact exists on disk
- If a required artifact is missing, route the work back to the responsible role of the current phase rather than skipping the gate
- Do not substitute a summary or status note for an actual artifact check
- A completion promise without a passing Verifier checklist has no effect — keep working
