# Build: license policy

## 1. Implementation Scope

- T001–T014: `target/internal/policy/` provides token preparation, policy decisions and assertion-preserving synthetic tests. `target/cmd/license-checker/main.go` prepares policy after layout and before resolver I/O, checks the selected set before delivery, and writes refusal/fatal diagnostics. Injectable stage seams let tests observe the same command path; production defaults invoke the real stages. `policy_executable_test.go` exercises the real target executable.
- SPEC FR-001–008 and ordered policy rules: JS whitespace, option precedence, strict whole-value failure matching, string/array allow matching, ordered first refusal, type error and pass-through.

## 2. Build Steps

1. Implement and test token splitting and list preparation.
2. Implement and test per-record fail/allow checks, ordered set traversal and typed invalid receiver.
3. Exercise TC-003–008 using assertion-preserving synthetic records and wire policy between selection and delivery.
4. Build and execute the target on the realistic policy failure cases, numeric variant, and assertion-preserving TC-001/002 equivalents; check sink suppression.
5. Add typed-error verification and instrument command stages to test pending-error suppression, identity-preserving delivery, and layout → preparation → resolver ordering, including help's early exit.

## 3. Test Evidence

- Added `tokens_test.go`, `policy_test.go`, `check_test.go`, `source_cases_test.go`, and `TestRunPolicy` in command tests.
- `go test ./...` from `target/`: passed after each task and after the warning case.
- `go test -race ./...`: passed after integration.
- `go build -o /private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/license-checker-f006 ./cmd/license-checker`: passed.
- Ran the built target against a synthetic single-package ISC manifest with `--no-color --failOn ISC`: exit 1, empty stdout, exact specified failOn stderr line.
- `TestRunPolicy` exercises realistic-fixture fail and allow diagnostics, passing selected set, and preservation of an earlier comma warning.
- T014 `TestPolicyExecutable` builds the target and checks exact stdout, stderr and exit 1 for both realistic failure examples, numeric-i fatal, and synthetic MIT equivalents for TC-001/002. It repeats each realistic failure with `--out` and verifies no file was created; debug environment variables are excluded.
- Earlier executable validation ran `go test ./...`, `go test -race ./...`, and `go build -o /private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/license-checker-f006-t009 ./cmd/license-checker` successfully from `target/`; the suffix refers to the previous task numbering.
- Gate repair: `TestIndexOfErrorMessage` and `errors.As` confirm the existing typed error; `TestRunPolicyPendingSuppression` exercises refusal, pass and fatal with a sentinel pending error and observed real `selection.Deliver` calls; `TestRunPolicyPreparationOrder` wraps real stage implementations and verifies exact normal and help sequences.
- Gate repair test-first runs initially failed to compile because the injectable seams were absent; adding them made `go test ./...` pass. `go test ./cmd/license-checker -run '^TestPolicyExecutable$' -count=1 -v`, `go test -race ./...`, and `go build -o /private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/license-checker-f006-repair ./cmd/license-checker` passed after wiring.
- Gate retry: `TestCommandStages` verifies nil zero-value fields and real preparation; `TestRunWithStagesDefaults` verifies the help early exit and real-stage refusal; `TestRunWithCollectorPolicy` verifies refusal and the 12-record pass through the production wrapper. `go test ./...` passed after each added test. The uncached `TestPolicyExecutable`, `go test -race ./...`, and `go build -o /private/var/folders/cc/8xs_6tpd45l28zwpk7gmb05m0000gn/T/opencode/license-checker-f006-gate-retry ./cmd/license-checker` passed.

## 4. Residual Risks

- Existing F-005 JS-trim, ELOOP, NOTICE-race and resolver-diagnostic risks are not resolved here. Historical fixture R remains unknown; synthetic equivalents preserve assertions only.
- Tests and implementation were added in the same edit per builder instruction; an independent initial red run was not captured.

## 5. Traceability

- T001–T002 → WP01/WP03, FR-001/008.
- T003–T007 → WP02/WP04/WP05, FR-002–006.
- T008 → FR-007, TC-003–008.
- T009–T010 → stage type and real default seam; T011–T012 → pending-error precedence and preparation ordering.
- T013 → production wrapper, WP06 and architecture composition steps 3–8; successful reporting remains F-007.
- T014 → WP06, SPEC complete failure examples and numeric variant, TC-001/002 and SC-002.
