# Implementation Tasks: Enforce license policy

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full F-006; successful report serialization remains F-007.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 14 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| Story phases | 7 |
| Validation | 5 |
| Polish / cross-cutting | 0 |
| Final wiring and executable validation | 2 |
| Parallel opportunities | 2 |
| MVP scope (P1 stories) | 3 |

Every numbered task is test-first; its `Test:` names the test file and concrete inputs and expectations. Story labels refer to the specification. Dependencies on existing prior-use-case code are identified in the relevant `Depends:` notes.

## Phase 1 — Setup

None: F-001 owns the existing module and command scaffolding.

## Phase 2 — Foundation

None: shared packages are owned by earlier use cases.

## Phase 3 — Story: Reject forbidden licenses (Priority: P1)

- [x] T001 [US1] Implement `SplitTokens(raw string) []string` in `target/internal/policy/tokens.go`, including its private JS-trim helper, preserving semicolon order and duplicates.
  Depends: none.
  Test: `target/internal/policy/tokens_test.go`: TC-002 token input `"MIT;ISC"` → `["MIT","ISC"]`; `" MIT ;; ISC ;MIT "` → `["MIT","ISC","MIT"]`; `" ; "` → `[]`; `"MIT,ISC"` → `["MIT,ISC"]`; `"\uFEFFMIT\uFEFF;\u0085ISC\u0085"` → `["MIT","\u0085ISC\u0085"]`.
  Acceptance: PLAN WP01; SPEC FR-001 and algorithm rule 2; JS whitespace, not Go's Unicode whitespace.

- [x] T002 [US1] Implement `Prepare(failOn, onlyAllow string) Lists` and the `Lists` type in `target/internal/policy/policy.go`, selecting only the final truthy option.
  Depends: T001; existing F-001 option values in `target/internal/cli/defaults.go`.
  Test: `target/internal/policy/policy_test.go`: TC-002 input `("MIT;ISC","")` → fail `["MIT","ISC"]`, allow `[]`; `("MIT","ISC")` → fail `["MIT"]`, allow `[]`; `("","ISC")` → fail `[]`, allow `["ISC"]`; `(""," ; ")` → both empty.
  Acceptance: PLAN WP03; SPEC FR-001, FR-008, algorithm rules 1–2.

- [x] T003 [US1] Implement `CheckRecord(key string, licenses jsvalue.Value) (string, error)` as a method on `Lists` in `target/internal/policy/check.go`, returning an empty diagnostic for pass and a separate fatal error.
  Depends: T002; existing `jsvalue.IndexOf` and `jsvalue.ToString` in `target/internal/jsvalue/indexof.go` and `target/internal/jsvalue/value.go`.
  Test: `target/internal/policy/check_test.go`: TC-008 fail `["ISC"]`, key `"x@1"`, scalar `"ISC"` → `Found license defined by the --failOn flag: "ISC". Exiting.` and nil error; license `["ISC"]` → `""`, nil; license `"isc"` → `""`, nil; colored `"\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m"` with fail `["UNLICENSED"]` → `""`, nil. Compare whole license values by JS strict equality against string tokens, not element membership.
  Acceptance: PLAN WP02/WP04; SPEC FR-002, FR-006 and US1 scenarios 1–3.

## Phase 4 — Story: Permit listed licenses (Priority: P2)

- [x] T004 [US2] Extend `Lists.CheckRecord(key string, licenses jsvalue.Value) (string, error)` in `target/internal/policy/check.go` with the allow-token loop and JS diagnostic interpolation.
  Depends: T003; existing `jsvalue.IndexOf` and `jsvalue.ToString` in `target/internal/jsvalue/`.
  Test: `target/internal/policy/check_test.go`: TC-003 equivalent allow `["MIT","ISC"]`, license `"BSD"` → `Package "x@1" is licensed under "BSD" which is not permitted by the --onlyAllow flag. Exiting.`; allow `["MIT"]`, `"MIT OR ISC"` → pass; `["MIT OR ISC","BSD"]` → refusal; allow `["ISC","MIT"]`, `["BSD-3-Clause","MIT"]` → pass; allow `["ISC"]`, same array → `Package "b@1.0.0" is licensed under "BSD-3-Clause,MIT" which is not permitted by the --onlyAllow flag. Exiting.` Evaluate every token even after an earlier match.
  Acceptance: PLAN WP02/WP04; SPEC FR-003/006 and US2 scenarios 1–3.

- [x] T005 [US2] Implement `Check(set *records.Set) (string, error)` as a method on `Lists` in `target/internal/policy/check.go`, walking `set.Keys()` without sorting or mutation and stopping at the first refusal or fatal.
  Depends: T004; existing `records.Set` in `target/internal/records/set.go` and `selection.Result` in `target/internal/selection/select.go`.
  Test: `target/internal/policy/check_test.go`: TC-004 equivalent ordered `a:ISC,b:MIT`, allow `ISC` → b refusal; TC-006 equivalent `x:"Apache License, Version 2.0"` with that fail token → fail diagnostic naming that license; TC-007 equivalent `a:MIT,b:ISC` with fail `MIT; ISC` → MIT diagnostic; empty set with allow `ISC` → `""`, nil; retain exact set and record pointers.
  Acceptance: PLAN WP05; SPEC FR-004/005/007 and algorithm rules 3–6.

## Phase 5 — Story: Handle policy edge cases (Priority: P3)

- [x] T006 [US3] Verify and, if necessary, implement `func (*IndexOfError) Error() string` and its `IndexOfError` type in `target/internal/policy/check.go`.
  Depends: none.
  Test: `target/internal/policy/check_test.go`: `(&IndexOfError{}).Error()` → `"TypeError: restricted[item].licenses.indexOf is not a function"`.
  Acceptance: PLAN WP02/WP04; SPEC FR-003 and numeric-license diagnostic. Existing implementation is present; add its direct test rather than recreate it.

- [x] T007 [US3] Verify and, if necessary, extend `Lists.CheckRecord(key string, licenses jsvalue.Value) (string, error)` in `target/internal/policy/check.go` to translate invalid allow-list `indexOf` receivers into the policy-specific typed fatal error, without panic.
  Depends: T005, T006; existing `jsvalue.IndexOf` in `target/internal/jsvalue/indexof.go`.
  Test: `target/internal/policy/check_test.go`: allow `["MIT"]`, numeric `7` → empty refusal and `errors.As` identifies `*IndexOfError`, whose error is `TypeError: restricted[item].licenses.indexOf is not a function`; allow `[]`, numeric `7` → `""`, nil; colored scalar `"\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m"` with allow `["UNLICENSED"]` → `""`, nil.
  Acceptance: PLAN WP02/WP04; SPEC FR-003/006, US3 scenarios 1, 2 and 4.

## Phase 6 — Validation

- [x] T008 Add `TestPolicySourceAssertions(t *testing.T)` in `target/internal/policy/source_cases_test.go` exercising `Lists.Check` against explicitly named assertion-preserving synthetic equivalents, not historical fixture R.
  Depends: T007; existing `records.NewSet`, `Set`, `Get` and `Keys` in `target/internal/records/set.go`.
  Test: `target/internal/policy/source_cases_test.go`: TC-003 `MIT; ISC` with one `"BSD"` record → refusal/status 1; TC-004 `ISC` with `"MIT"` → 1; TC-005 SPEC complete-list string with records `"MIT"`, `"ISC"`, `"Apache License, Version 2.0"` → pass/status 0; TC-006 that Apache token with matching record → 1; TC-007 `MIT; ISC` with `"MIT"` → 1; TC-008 `ISC` with `"ISC"` → 1. For pass, retain identical set and pending-error pointers at the caller; for failure, no callback. Run `go test ./...`, `go test -race ./...`, and `go build ./cmd/license-checker` from `target/` after integration.
  Acceptance: PLAN validation gates and WP05; SPEC TC-003–008, SC-001/003; the synthetic equivalents preserve assertions only and never emulate continued production execution after exit.

- [x] T009 Verify the `commandStages` type in `target/cmd/license-checker/main.go` provides typed `layout`, `prepare`, `resolve`, `afterSelect`, `logError`, and `callback` injection fields; reuse the existing type.
  Depends: T008; existing F-002 layout, F-004 resolver, F-005 selection and F-006 policy types.
  Test: `target/cmd/license-checker/main_test.go`: construct `commandStages{prepare: func(fail, allow string) policy.Lists { return policy.Prepare(fail, allow) }}`, call its `prepare("ISC","")` → fail `["ISC"]`, allow `[]`; zero-value fields → nil.
  Acceptance: PLAN WP06; architecture composition and testable stage boundaries. This task covers the type only, not a second function.

- [x] T010 Verify `runWithStages(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector, stages commandStages) cli.Result` in `target/cmd/license-checker/main.go` supplies the injected seam and executes actual policy before delivery; reuse its existing implementation.
  Depends: T009; existing `policy.Prepare`, `Lists.Check`, `selection.Selector.Select` and `selection.Deliver`.
  Test: `target/cmd/license-checker/main_test.go`: `--help` with zero-value stages → status 0, stdout `""`, stderr `cli.HelpText()`, collector calls 0; realistic fixture with `--no-color --failOn ISC` and zero-value stages → status 1, stdout `""`, stderr `Found license defined by the --failOn flag: "ISC". Exiting.\n`.
  Acceptance: PLAN WP06; SPEC FR-004/005/008; use real stage defaults when hooks are nil.

- [x] T011 Add `TestRunPolicyPendingSuppression(t *testing.T)` in `target/cmd/license-checker/main_test.go` using the command's injected post-selection seam to observe the real policy-before-delivery path.
  Depends: T010; existing `selection.Result`, `selection.Deliver` and `policy.Lists.Check`.
  Test: `target/cmd/license-checker/main_test.go`: inject selected set containing `x@1` license `"ISC"` and pending sentinel error `"pending"`, fail list `["ISC"]` → status 1, stdout `""`, stderr `Found license defined by the --failOn flag: "ISC". Exiting.\n`, log calls 0, callback calls 0; with fail list `["MIT"]` → status 0, stdout `""`, stderr `""`, log calls 1 with the identical sentinel and callback calls 1 with the identical sentinel and set. Also inject numeric `7` with allow `["MIT"]` → status 1, stderr `TypeError: restricted[item].licenses.indexOf is not a function\n`, log and callback calls 0.
  Acceptance: PLAN WP06 and validation gates; SPEC FR-004/005 and edge-case pending error precedence. Test the actual command path, not a separately recreated policy branch.

- [x] T012 Add `TestRunPolicyPreparationOrder(t *testing.T)` in `target/cmd/license-checker/main_test.go` with instrumented layout, preparation and resolver boundaries on the command execution path.
  Depends: T010; existing `policy.Prepare`.
  Test: `target/cmd/license-checker/main_test.go`: normal invocation with `failOn:"ISC"` → exact event sequence `["layout","prepare:ISC:","resolve"]`, preparation count 1, resolver count 1; `--help` → event sequence `[]`, preparation count 0, resolver count 0, exit 0. Production defaults must invoke the real layout loader, `policy.Prepare`, and resolver; no test-only CLI flags.
  Acceptance: PLAN WP06 and validation gates; SPEC FR-001 and architecture composition steps 1–5. Observe execution order dynamically, not by inspecting source text.

## Phase 7 — Polish & Cross-Cutting

None.

## Phase 8 — Executable wiring and validation

- [x] T013 Verify `runWithCollector(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector) cli.Result` in `target/cmd/license-checker/main.go` wires the executable path to `runWithStages` with zero-value production stages.
  Depends: T011, T012; existing `run` and process entry point in `target/cmd/license-checker/main.go`.
  Test: `target/cmd/license-checker/main_test.go`: realistic fixture with `--no-color --failOn ISC` → stdout `""`, stderr `Found license defined by the --failOn flag: "ISC". Exiting.\n`, status 1; same fixture with `--failOn NOT-IN-FIXTURE` → stdout `""`, stderr `""`, status 0, 12 selected records and nil pending error. No report or sink is fabricated.
  Acceptance: PLAN WP06; SPEC FR-004/005/008; architecture composition steps 3–8. Existing wrapper is present; preserve earlier warning/debug writes.

- [x] T014 Verify `TestPolicyExecutable(t *testing.T)` in `target/cmd/license-checker/policy_executable_test.go` after wiring: build the real executable and run against real temporary input files reproducing the SPEC realistic fixture and its numeric variant, adapting `/audit` paths.
  Depends: T013; existing fixture contract in `specs/ANALYSIS.md` § Realistic fixture and `specs/result-selection/SPEC.md`; no source execution.
  Test: `target/cmd/license-checker/policy_executable_test.go`: realistic `--no-color --json --relativeLicensePath --customPath <layout> --failOn ISC` → stdout `""`, stderr `Found license defined by the --failOn flag: "ISC". Exiting.\n`, exit 1; same with `--onlyAllow ISC` → stdout `""`, stderr `Package "b@1.0.0" is licensed under "BSD-3-Clause,MIT" which is not permitted by the --onlyAllow flag. Exiting.\n`, exit 1; numeric-i variant `--packages i@1.0.0 --onlyAllow MIT` → stdout `""`, stderr `TypeError: restricted[item].licenses.indexOf is not a function\n`, exit 1. Assert no output file is created. TC-001 `--failOn MIT` and TC-002 `--failOn 'MIT;ISC'` on explicitly named fixture equivalents → exit 1. Run with debug disabled.
  Acceptance: PLAN WP06 and validation gates; SPEC complete realistic failure examples, numeric variant, TC-001/002 and SC-002. There is no complete successful report example owned by F-006.

## Implementation Strategy

- **Recommended start**: T009; completed T001–T008 and the pre-existing command-boundary tests retain their existing evidence. Execute each new test before implementation.
- **Critical path**: Follow the `Depends:` notes; final wiring and real-binary verification are T013 and T014.
- **Risk areas**: JS trim must remove U+FEFF but not U+0085; F-005's gate closed under the three-run rule with that prior risk. Existing ELOOP, NOTICE-race and resolver-diagnostic risks remain; do not claim these are resolved by policy tests. Prior warning/debug bytes are not retracted. Historical R's bytes are unknown.
- **Handoff checklist**:
  - [x] P1 tasks T001–T003 complete.
  - [x] Repaired validation and executable tests pass; build and race commands recorded.
  - [x] Builder starts BUILD.md evidence.
  - [x] No unresolved NEEDS CLARIFICATION items.

**Story counts**: US1 3, US2 2, US3 2. **MVP**: T001–T003 provide P1 primitives; T004–T014 are required for the full, reachable F-006 milestone. **Format validation**: all fourteen numbered tasks include an exact path, sequential ID, `Depends:`, concrete `Test:` and `Acceptance:`. **Unresolved items**: none.
