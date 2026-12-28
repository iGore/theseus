# Implementation Tasks: Sort, normalize and restrict results

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full; report rendering and policy enforcement remain F-007 and F-006.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 31 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 0 |
| US1 (P1) | 4 |
| US2 (P2) | 19 |
| US3 (P3) | 2 |
| Validation | 3 |
| Polish / cross-cutting | 0 |
| Executable wiring and process test | 3 |
| Parallel opportunities | 3 independent leaf groups |
| MVP scope (P1 stories) | 4, plus prerequisite existing F-001–F-004 |

Every numbered item is test-first. `Depends:` is the authoritative dependency list; prior-use-case dependencies refer to code already present, not permission to recreate it. Run the snapshot checks before SPDX behavior tests. Port indexed third-party code and data through CodeGraphContext only; do not run or install the source. Tests of historical installed R use explicitly synthetic equivalents and retain the stated assertion strength, not invented original bytes.

## Phase 1 — Setup

None; the Go module and shared packages already exist.

## Phase 2 — Foundation

None; shared packages are owned by earlier use cases. F-005 extends them only for this feature.

## Phase 3 — US1: Normalize and order records (P1)

- [x] T001 [US1] Implement `func CompareUTF16(a, b string) int` in `target/internal/jsvalue/compare.go`.
  Depends: none.
  Test: `target/internal/jsvalue/compare_test.go`: `CompareUTF16("a","b") → -1`; `CompareUTF16("a","a") → 0`; `CompareUTF16("😀","\uE000") → -1`.
  Acceptance: WP02; FR-001 JavaScript UTF-16 lexical order.

- [x] T002 [US1] Implement `func IndexOfSelection(v, needle Value) (int, error)` in `target/internal/jsvalue/indexof.go` as a wrapper around the existing `IndexOf`, preserving its behavior and translating invalid receiver errors for selection.
  Depends: F-001/F-003 existing `jsvalue.IndexOf`.
  Test: `target/internal/jsvalue/indexof_test.go`: `"MIT*".indexOf("*") → 3`; `["MIT*","ISC"].indexOf("*") → -1`; `["*","ISC"].indexOf("*") → 0`; numeric license element → `TypeError: license.indexOf is not a function` at selection boundary.
  Acceptance: WP02; FR-002/008; TC-010/012/013 indirect. Do not change F-003's existing `moduleInfo.licenses.indexOf` diagnostic.

- [x] T003 [US1] Implement `func NormalizeRecord(record *jsvalue.Object, unknown bool, style termstyle.State, color bool) error` in `target/internal/selection/normalize.go`.
  Depends: T002; F-001 `termstyle.State`, F-004 `records.Set`.
  Test: `target/internal/selection/normalize_test.go`: `{licenses:"MIT*",private:true}`, unknown true, no color → `{licenses:"UNLICENSED",private:true}`; same private false → `{licenses:"UNKNOWN",private:false}`; `{licenses:null}` → `{licenses:"UNKNOWN"}`; `["MIT*","ISC"]` unchanged; `["*","ISC"]` → `"UNKNOWN"`; enabled color and capability → `"\u001b[1m\u001b[31mUNLICENSED\u001b[39m\u001b[22m"`.
  Acceptance: WP08; FR-001/002; TC-004/010 indirect; retain license property position and initial plain UNKNOWN.

- [x] T004 [US1] Implement `func OnlyUnknown(in *records.Set) (*records.Set, error)` in `target/internal/selection/normalize.go`.
  Depends: T001, T002, T003.
  Test: `target/internal/selection/normalize_test.go`: ordered licenses `"MIT*"`, `"UNKNOWN"`, `"Undefined"`, `["MIT*","ISC"]`, `["*","ISC"]` → retain respectively first, second, fifth in input enumeration order; no matches → empty set, no fatal error.
  Acceptance: WP08; FR-002/006; TC-012/013.

## Phase 4 — US2: Restrict package results (P2)

- [x] T005 [US2] Port the `spdx-ranges` 2.1.1 indexed ordered data as `target/internal/spdx/ranges.json` with embedded accessor `func Ranges() []RangeFamily` in `target/internal/spdx/ranges.go`.
  Depends: F-003 `spdx` pinned IDs and exceptions.
  Test: `target/internal/spdx/ranges_test.go`: compact JSON FNV-1a `a64106b1`; 36 families, 10 nested groups, 143 occurrences, 141 distinct IDs; `MPL-1.0` and `MPL-1.1` each occur in multiple families.
  Acceptance: WP01; FR-009; copy complete snapshot and preserve attribution and nested group order.

- [x] T006 [US2] Implement `func VerifySnapshot() error` in `target/internal/spdx/snapshot.go` against existing F-003/F-004 data and T005 without duplicating them.
  Depends: T005; F-003 parser datasets; F-004 correction data.
  Test: `target/internal/spdx/snapshot_test.go`: active `708/a1012c3c`, deprecated `26/86c8945a`, active exceptions `66/bbb5b183`, deprecated exception `1/9452600e`, ranges `36/a64106b1` → nil; all range IDs in 734 license IDs, sets disjoint, generated correction fallback count `93`; a changed checksum → non-nil.
  Acceptance: WP01; FR-009. Deprecated exception is negative-test data and must not enter scanner.

- [x] T007 [US2] Implement `func SplitExclusions(raw string) ([]string, error)` in `target/internal/selection/exclusions.go` as the specified JavaScript regex behavior, not a naive Go regex translation.
  Depends: none.
  Test: `target/internal/selection/exclusions_test.go`: `Apache License\\, Version 2.0 → ["Apache License, Version 2.0"]` (TC-006); `"MIT, BSD, Public Domain" → ["MIT","BSD","Public Domain"]`; `"," → TypeError: Cannot read properties of null (reading 'map')`.
  Acceptance: WP03; FR-003/008.

- [x] T008 [US2] Verify and correct `func SplitExclusions(raw string) ([]string, error)` in `target/internal/selection/exclusions.go` to reproduce the source regex's single negated character class, escaped commas, and no-match behavior.
  Depends: T007.
  Test: `target/internal/selection/exclusions_test.go`: `"M" → ["M"]`; `"MIT" → ["MIT"]`; `"BSD" → ["BSD"]`; `"," → TypeError: Cannot read properties of null (reading 'map')`; `"Apache License\\, Version 2.0" → ["Apache License, Version 2.0"]` (TC-006).
  Acceptance: WP03; SPEC Algorithm Fidelity rule 1, FR-003/008; retain escaped-comma and trimming behavior without a naive comma split.

- [x] T009 [US2] Correct `func SplitExclusions(raw string) ([]string, error)` in `target/internal/selection/exclusions.go` to exclude literal `[`, `]`, and `^` as well as backslash and comma from the ordinary character class while retaining the escaped-comma alternative.
  Depends: T008.
  Test: `target/internal/selection/exclusions_test.go`: each of `"["`, `"]"`, `"^"`, `"[]^"` → `TypeError: Cannot read properties of null (reading 'map')`; `"M" → ["M"]`; `"MIT" → ["MIT"]`; `"BSD" → ["BSD"]`; `"Apache License\\, Version 2.0" → ["Apache License, Version 2.0"]` (TC-006).
  Acceptance: WP03; SPEC Algorithm Fidelity rule 1, FR-003/008; preserve no-match, exact tokenization, unescaping and trimming semantics.

- [x] T010 [US2] Implement `func ExpandBSD(s string) string` in `target/internal/selection/exclusions.go`.
  Depends: none.
  Test: `target/internal/selection/exclusions_test.go`: `"BSD" → "(0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause)"`; `"BSD-3-Clause" → "BSD-3-Clause"` (TC-007).
  Acceptance: WP03; FR-003.

- [x] T011 [US2] Port `spdx-compare` 1.0.0 family lookup as `func FindRank(family RangeFamily, id string) int` in `target/internal/spdx/compare.go`.
  Depends: T005, T006.
  Test: `target/internal/spdx/compare_test.go`: `["GPL-1.0",["GPL-2.0","GPL-2.0-only"]]`, `"GPL-2.0-only" → 1`; `"MIT" → -1`; duplicate members select first rank.
  Acceptance: WP04; FR-010; preserve separate overlapping families.

- [x] T012 [US2] Port `spdx-compare` 1.0.0 `func Compare(op, left, right string) (bool, error)` in `target/internal/spdx/compare.go`.
  Depends: T011; F-003 `spdx.Parse`.
  Test: `target/internal/spdx/compare_test.go`: `gt("Apache-2.0","Apache-1.1") → true`; `lt("Apache-1.1","Apache-2.0") → true`; `eq("GPL-2.0","GPL-2.0-only") → true`; `eq("MIT","MIT") → false`; `gt("MIT OR ISC","MIT") → Error: "MIT OR ISC" is not a simple license identifier`.
  Acceptance: WP04; SPEC range vectors including OLDAP and PHP.

- [x] T013 [US2] Port `spdx-satisfies` 4.0.1 `func SatisfiesNodes(a, b *Expression) (bool, error)` in `target/internal/spdx/satisfies.go`, including indexed pseudo-suffix defects.
  Depends: T012.
  Test: `target/internal/spdx/satisfies_test.go`: parsed `"MIT AND ISC"` vs `"ISC AND MIT" → true`; `"MIT AND ISC"` vs `"MIT" → false`; `"MPL-2.0+"` vs `"MPL-2.0-no-copyleft-exception+" → false`; `"MIT WITH LLVM-exception"` vs `"MIT" → false`.
  Acceptance: WP07; FR-004/010; recursive association, exceptions and both-plus range contracts.

- [x] T014 [US2] Port `spdx-satisfies` 4.0.1 `func Satisfies(a, b string) (bool, error)` in `target/internal/spdx/satisfies.go`.
  Depends: T013; F-003 `spdx.Parse`.
  Test: `target/internal/spdx/satisfies_test.go`: `("Apache-2.0","Apache-1.1+") → true`; `("Apache-1.0","Apache-1.1+") → false`; `("MIT OR ISC","( MIT )") → true`; `("ISC","(  )") → TypeError: Cannot read properties of null (reading 'type')`.
  Acceptance: WP07; SPEC range/satisfaction table; TC-005–007 indirect.

- [x] T015 [US2] Implement `func CompileExclusions(tokens []string) (Exclusions, error)` in `target/internal/selection/exclusions.go` using the existing shared `spdx.Correct`.
  Depends: T007, T010; F-004 `spdx.Correct`.
  Test: `target/internal/selection/exclusions_test.go`: `["MIT","BSD","Public Domain"] → valid "( MIT OR (0BSD OR BSD-2-Clause OR BSD-3-Clause OR BSD-4-Clause) )", invalid ["Public Domain"]`; `["Public Domain"] → valid "(  )", invalid ["Public Domain"]`.
  Acceptance: WP09; FR-003/004; TC-005–009 indirect.

- [x] T016 [US2] Implement `func matchLicenseElement(v jsvalue.Value, x Exclusions) (unknown, match bool, err error)` in `target/internal/selection/filter.go`.
  Depends: T002, T010, T014, T015; F-004 `spdx.Correct`.
  Test: `target/internal/selection/filter_test.go`: `"UNKNOWN"` with MIT → `(true,false,nil)`; `"MIT"` with MIT → `(false,true,nil)`; `"Public Domain"` with its invalid literal → `(false,true,nil)`; number `7` → `TypeError: license.indexOf is not a function`; `"MIT*x"` removes final `x` before correction.
  Acceptance: WP10; FR-003/008; TC-005–009 indirect.

- [x] T017 [US2] Implement `func FilterLicenses(in *records.Set, x Exclusions) (*records.Set, error)` in `target/internal/selection/filter.go`.
  Depends: T016.
  Test: `target/internal/selection/filter_test.go`: exclude MIT: `["MIT","UNKNOWN"]` and `["UNKNOWN","MIT"]` survive in original order; `["MIT","ISC"]` is removed; `["UNKNOWN",7] → TypeError: license.indexOf is not a function`, no result; scalar `"ISC"` against empty valid expression → null-type error.
  Acceptance: WP10; FR-003/008; TC-005–009; continue after UNKNOWN, no reinsertion.

- [x] T018 [US2] Implement `func RestrictPackages(filtered *records.Set, packages, excluded string) *records.Set` in `target/internal/selection/packages.go`.
  Depends: F-004 `records.Set`.
  Test: `target/internal/selection/packages_test.go`: keys `["desk@1.0.0","f@1.0.0"]`, whitelist `" desk@1.0.0" → []`; whitelist `"desk@1.0.0" → ["desk@1.0.0"]`; whitelist `"desk@1.0.0;f@1.0.0"` plus blacklist `"desk@1.0.0" → ["f@1.0.0"]` (TC-001/002).
  Acceptance: WP11; FR-005; blacklist rebuilds from filtered input rather than whitelist.

- [x] T019 [US2] Implement `func DeletePrivate(filtered, restricted *records.Set) *records.Set` in `target/internal/selection/packages.go`.
  Depends: T018; F-001 JS truthiness.
  Test: `target/internal/selection/packages_test.go`: filtered/restricted keys `["a","b"]`, a `private:true`, b `private:false` → `["b"]`; only private row → `[]` (TC-003).
  Acceptance: WP11; FR-005; preserve ordering and no final-empty error.

- [x] T020 [US2] Implement `func pendingAtBoundary(in *records.Set, prior error) error` in `target/internal/selection/select.go`.
  Depends: T004; F-004 resolver error.
  Test: `target/internal/selection/select_test.go`: empty set plus `Error("resolver") → Error("No packages found in this path..")`; nonempty set plus same prior → identical error object; nonempty plus nil → nil.
  Acceptance: WP08/12; FR-006; TC-011.

- [x] T021 [US2] Verify existing `type Result struct { Records *records.Set; Pending error }` in `target/internal/selection/select.go` as the pre-policy pair.
  Depends: F-004 `records.Set`.
  Test: `target/internal/selection/select_test.go`, independently run `go test ./internal/selection -run '^TestResultPairIdentity$'`: `Result{Records: set, Pending: err}` → identical `set` and `err` pointers; zero value → nil records and nil pending.
  Acceptance: WP12; FR-006; no callback, logging, or fatal error is embedded in the pair.

- [x] T022 [US2] Implement `func (s Selector) Select(in *records.Set, pending error, opts Options) (Result, error)` in `target/internal/selection/select.go`.
  Depends: T004, T008, T015, T017, T018, T019, T020, T021; F-004 records and corrector; F-001 color state.
  Test: `target/internal/selection/select_test.go`: realistic fixture, onlyunknown → `["d@1.0.0","e@1.0.0","g@1.0.0","i@1.0.0"]`; exclude BSD → all baseline keys except b and extra; packages `"not-installed@1.0.0" → (nil,{})`; exclude `"," →` null-map fatal and no result.
  Acceptance: WP12; FR-001–008; compile raw exclusions before sorting, normalize/filter before empty boundary, then exclusions and package restrictions; no logger/callback at seam.

- [x] T023 [US2] Implement `func TestRealisticSelection(t *testing.T)` in `target/internal/selection/realistic_test.go`, using the actual F-004 fixture assembly and selection seam.
  Depends: T022; F-004 real resolver and assembler.
  Test: `target/internal/selection/realistic_test.go`: unrestricted no-color fixture → exact twelve ordered maps and field positions in SPEC Output Contract; exclude `"MIT, BSD, Public Domain" → ["@team/a@1.0.0","d@1.0.0","dev@1.0.0","e@1.0.0","f@1.0.0","h@1.0.0","i@1.0.0"]`; exclude `"Apache-1.1+"` removes only d; `"(GPL-2.0+)"` removes only e.
  Acceptance: WP12; SC-002/003; both UNKNOWN array orders retain b with original array and lexical order.

## Phase 5 — US3: Diagnose empty and invalid selection (P3)

- [x] T024 [US3] Implement `func Deliver(result Result, logError func(error), callback func(error, *records.Set))` in `target/internal/selection/deliver.go`.
  Depends: T022, T020; F-004 `diag.Loggers` error namespace.
  Test: `target/internal/selection/deliver_test.go`: nonnil pending → exactly `["log","callback"]` and identical error and set pointers; nil pending → `["callback"]`; enabled `DEBUG=license-checker:error`, `DEBUG_HIDE_DATE=1`, `DEBUG_COLORS=no`, controlled stack `"Error: No packages found in this path.."` → stderr `"license-checker:error Error: No packages found in this path..\n"`; disabled namespace → stderr `""`.
  Acceptance: WP13; FR-006; no policy termination may invoke delivery.

- [x] T025 [US3] Implement `func TestEmptyAndFatalSelection(t *testing.T)` in `target/internal/selection/select_test.go`.
  Depends: T022, T020, T024.
  Test: `target/internal/selection/select_test.go`: no-guesses fixture with onlyunknown → `(Error("No packages found in this path.."),{})`; same fixture whitelist `"not-installed@1.0.0" → (nil,{})`; realistic malformed b `["UNKNOWN",7]`, exclude BSD → `TypeError: license.indexOf is not a function`, zero callbacks; fixture exclude `"Public Domain" → TypeError: Cannot read properties of null (reading 'type')`, zero callbacks.
  Acceptance: WP12/13; FR-006/008; SPEC US3 scenarios 1–6.

## Phase 6 — Validation

- [x] T026 Repair only `func TestSelect(t *testing.T)` in `target/internal/selection/select_test.go` so failure reporting checks the returned error and nil records before calling `Keys`.
  Depends: T022.
  Test: `target/internal/selection/select_test.go`: simulated selection failure `(Result{}, Error("boom"))` → test failure reports `boom` without a nil-pointer panic; BSD successful case → keys `["a@1.0.0","d@1.0.0","e@1.0.0","g@1.0.0","i@1.0.0"]`.
  Acceptance: WP12 validation; preserve all selection assertions and diagnose failures without crashing.

- [x] T027 Repair only `func TestRealisticSelection(t *testing.T)` in `target/internal/selection/realistic_test.go` so all record accesses check errors and nil records first, including the exclusion-loop failure message.
  Depends: T023.
  Test: `target/internal/selection/realistic_test.go`: simulated selection failure `(Result{}, Error("boom"))` → test failure reports `boom` without a nil-pointer panic; realistic exclusion `"BSD"` → baseline keys except b and extra, with no error.
  Acceptance: WP12 validation; preserve exact twelve-record and ordered exclusion assertions.

- [x] T028 Implement `func TestPinnedDependencyVectors(t *testing.T)` in `target/internal/spdx/snapshot_vectors_test.go`.
  Depends: T006, T012, T014; F-003 `spdx.Parse`; F-004 `spdx.Correct`.
  Test: `target/internal/spdx/snapshot_vectors_test.go`: all 734 standalone IDs → matching `{license:id}`; all 66 `MIT WITH <exception>` → matching license/exception; `MIT WITH Nokia-Qt-exception-1.1 → Error: Unexpected \`N\` at offset 9`; `!MIT → Error: Unexpected \`T\` at offset 3`; `correct("GPL-2.0+") → "GPL-2.0-or-later"`; `correct("Public Domain") → null`; `satisfies("MPL-1.1+","MPL-2.0+") → true`; every family rank and equal group → SPEC comparison results.
  Acceptance: WP01/04/07 and validation gate; FR-004/009/010; additionally execute every parser, correction, comparison and satisfaction vector in SPEC tables. Run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker` in `target/`; do not run source.

## Phase 7 — Polish & Cross-Cutting

None; no documentation tasks.

## Phase 8 — Executable composition and verification

- [x] T029 Verify existing `type Result struct` in `target/internal/cli/dispatch.go` has the F-005 typed pending-error and restricted-record fields while preserving prior fields.
  Depends: T021; F-001 `cli.Result`, F-004 `records.Set`.
  Test: `target/internal/cli/dispatch_test.go`, independently run `go test ./internal/cli -run '^TestResultSelectionPairAndHelp$'`: `Result{Records: set, Pending: err}` → identical `set` and `err` pointers; `Dispatch` with help → status 0 and terminal true.
  Acceptance: WP14; architecture typed command-test seam; no fabricated report.

- [x] T030 Wire F-005 selection and no-policy delivery into existing `func runWithCollector(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector) cli.Result` in `target/cmd/license-checker/main.go`, exposing the actual typed result through the existing `cli.Result` seam.
  Depends: T022, T020, T024, T025, T028, T029; F-004 actual resolver and assembler; F-001 `cli.Parse`/`Dispatch`.
  Test: `target/cmd/license-checker/main_test.go`: fixture no restrictions → exact twelve-record SPEC map, status 0; no-guesses onlyunknown → pending error and `{}`; whitelist missing name → nil pending and `{}`; `--exclude ,` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'map')\n"`, status 1; `--help` retains F-001 early exit.
  Acceptance: WP14; architecture composition steps 5–8; preserve resolver pending error separately from fatal errors, emit no fabricated F-007 report, log/deliver only after selection succeeds.

- [x] T031 Implement `func TestExecutableF005(t *testing.T)` in `target/cmd/license-checker/main_test.go` to build the actual Go executable and run it against the SPEC realistic fixture as real temporary input files.
  Depends: T009, T026, T027, T030.
  Test: `target/cmd/license-checker/main_test.go`: complete realistic fixture, b manifest `{"name":"b","version":"1.0.0","licenses":["UNKNOWN",{"type":7}],"description":"B data"}`, `--exclude BSD`, no debug/color/policy → stdout `""`, stderr `"TypeError: license.indexOf is not a function\n"`, exit 1; same realistic fixture `--json --exclude ,` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'map')\n"`, exit 1; `--json --exclude "Public Domain"` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'type')\n"`, exit 1; `--json --exclude M` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'type')\n"`, exit 1. For each of `"["`, `"]"`, `"^"`, `"[]^"`, run the built executable on the realistic fixture with `--json --exclude <input>` → stdout `""`, stderr `"TypeError: Cannot read properties of null (reading 'map')\n"`, exit 1. No source runtime stacks are asserted.
  Acceptance: WP14; SPEC complete fatal examples and SC-004; JSON report assertions TC-001–003 await F-007, not fabricated here.

## Implementation Strategy

- **Recommended start**: complete unchecked T009, then rerun the real executable test T031 and the full validation gates.
- **Critical path**: Follow each task’s `Depends:` notes in numeric order.
- **Risks and gates**: F-004 gate closed under the three-run rule; preserve its task expectation/dependency order and NODE_DEBUG structured-format risk. F-003 NOTICE race remains blocked; F-002 ELOOP remains a risk. Do not claim complete NODE_DEBUG trace parity. Existing F-004 race and resolver scheduling evidence must not be overwritten. Report-dependent executable cases remain F-007 work.
- **Handoff checklist**: all P1 tasks complete; validation and process tests pass; Builder starts BUILD.md evidence; no unresolved clarification.
