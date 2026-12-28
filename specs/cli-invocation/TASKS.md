# Implementation Tasks: CLI invocation and argument parsing

**Date**: 2026-12-28 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)
**Scope**: Full F-001; normal scan output and TC-001's scan status remain at the F-007 integration gate.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 69 |
| Phase 1 (Setup) | 1 |
| Phase 2 (Foundation) | 28 |
| Story phases | 34 |
| Validation | 1 |
| Polish / cross-cutting | 5 |
| Parallel opportunities | 4 |
| MVP scope (P1 stories) | 5 |

Every task is test-first. Tasks are renumbered sequentially; the historical mapping below preserves BUILD.md evidence and prior checkboxes. New unchecked tasks require Builder verification. The final two tasks are executable composition and process verification; the latter also performs the build/test gates.

## Phase 1 — Setup

- [x] T001 Create module `theseus/license-checker` in `target/go.mod`.
  Depends: none
  Test: from `target/`, `go list -m` → `theseus/license-checker` and exit 0; this requires no later package.
  Acceptance: PLAN technical context and architecture §3.

## Phase 2 — Foundation

- [x] T002 Define `type Value` and implement `func Undefined() Value` in `target/internal/jsvalue/value.go`.
  Depends: T001
  Test: `target/internal/jsvalue/value_test.go`: `Undefined()` → kind UndefinedKind.
  Acceptance: WP01; architecture §3.

- [x] T003 Implement `func Null() Value` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: `Null()` → kind NullKind.
  Acceptance: WP01; original BUILD.md T002.

- [x] T004 Implement `func Bool(v bool) Value` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: `Bool(false)` → BooleanKind and false.
  Acceptance: WP01; original BUILD.md T002.

- [x] T005 Implement `func Number(v float64) Value` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: `Number(2)` → NumberKind and 2.
  Acceptance: WP01; original BUILD.md T002.

- [x] T006 Implement `func String(v string) Value` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: `String("false")` → StringKind and `"false"`.
  Acceptance: WP01; original BUILD.md T002.

- [x] T007 Implement `func Array(v []Value) Value` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: `Array(nil)` → ArrayKind with nil array.
  Acceptance: WP01; original BUILD.md T002.

- [x] T008 Implement `func ObjectValue(v *Object) Value` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: `ObjectValue(nil)` → ObjectKind with nil object.
  Acceptance: WP01; original BUILD.md T002.

- [x] T009 Implement `func NewObject() *Object` in `target/internal/jsvalue/object.go`.
  Depends: T002
  Test: `target/internal/jsvalue/object_test.go`: `NewObject()` → non-nil object with zero entries and no hidden properties.
  Acceptance: WP01; architecture §3. Historical evidence: BUILD.md T003–T006.

- [x] T010 Implement `func (o *Object) Set(key string, value Value)` in `target/internal/jsvalue/object.go`.
  Depends: T009
  Test: `target/internal/jsvalue/object_test.go`: set `a=1`, `b=2`, `a=3` → `a=3,b=2`, original slots retained.
  Acceptance: WP01; architecture §3; split from original T003, recorded in BUILD.md.

- [x] T011 Implement `func (o *Object) Get(key string) (Value, bool)` in `target/internal/jsvalue/object.go`.
  Depends: T010
  Test: `target/internal/jsvalue/object_test.go`: object `{a:false}`, get `a` → `(false,true)`; get `b` → `(undefined,false)`.
  Acceptance: WP01.

- [x] T012 Implement `func (o *Object) Delete(key string)` in `target/internal/jsvalue/object.go`.
  Depends: T010
  Test: `target/internal/jsvalue/object_test.go`: `{a:1,b:2}`, delete `a`, set `a=3` → keys `b,a`.
  Acceptance: architecture §3.

- [x] T013 Implement `func (o *Object) Keys() []string` in `target/internal/jsvalue/object.go`.
  Depends: T010, T012
  Test: `target/internal/jsvalue/object_test.go`: insertion `b,10,2,a` → keys `2,10,b,a`.
  Acceptance: WP01; architecture §3.

- [x] T014 Implement `func Truthy(v Value) bool` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: undefined, null, false, 0 and `""` → false; `"false"` and empty array → true.
  Acceptance: WP01; FR-004/006.

- [x] T015 Implement `func ToString(v Value) string` in `target/internal/jsvalue/value.go`.
  Depends: T002
  Test: `target/internal/jsvalue/value_test.go`: false → `"false"`; null → `"null"`; `[1,2]` → `"1,2"`.
  Acceptance: WP01; FR-003 path coercion.

- [x] T016 Implement `func HasFlag(argv []string, name string) bool` by porting has-flag 3.0.0 `index.js` in `target/internal/termstyle/flags.go`.
  Depends: T001
  Test: `target/internal/termstyle/flags_test.go`: `["node","app","---","--color"]`, `color` → true; `["node","app","--","--color"]` → false.
  Acceptance: WP02; FR-010.

- [x] T017 Implement `func ForceColor(argv []string, env map[string]string) *bool` by porting supports-color 5.5.0 force selection in `target/internal/termstyle/flags.go`.
  Depends: T016
  Test: `target/internal/termstyle/flags_test.go`: `--no-color --color=256`, no env → false; `--color`, `FORCE_COLOR=0abc` → false; `FORCE_COLOR=false` → true; absent inputs → nil.
  Acceptance: WP02; FR-010.

- [x] T018 Implement `func Level(argv []string, env map[string]string, tty bool) int` by porting supports-color 5.5.0 ordered POSIX capability branches in `target/internal/termstyle/capability.go`.
  Depends: T016, T017
  Test: `target/internal/termstyle/capability_test.go`: piped `TERM=xterm-256color` → 0; TTY same env → 2; piped `--color=256` → 2; TTY `CI="" CIRCLECI=""` → 1; forced old `TEAMCITY_VERSION=8.0` → 0.
  Acceptance: WP03; SPEC capability rows 1–14.

- [x] T019 Implement `func Capability(level int) Value` in `target/internal/termstyle/capability.go`.
  Depends: T002, T010
  Test: `target/internal/termstyle/capability_test.go`: 0 → false; 2 → ordered `{level:2,hasBasic:true,has256:true,has16m:false}`.
  Acceptance: WP03; FR-010.

- [x] T020 Implement `func NewState(argv []string, env map[string]string, stdoutTTY, stderrTTY bool) State` in `target/internal/termstyle/state.go`, porting Chalk 2.4.2 initialization.
  Depends: T018, T019
  Test: `target/internal/termstyle/state_test.go`: no flags, `TERM=xterm-256color`, stdout piped/stderr TTY → stdout false/disabled, stderr level 2/enabled.
  Acceptance: WP03; FR-010.

- [x] T021 Implement `func (s State) Wrap(style, text string) string` by porting reached Chalk 2.4.2 and ansi-styles 3.2.1 open/close/reopen behavior in `target/internal/termstyle/style.go`.
  Depends: T020
  Test: `target/internal/termstyle/style_test.go`: disabled bold `"x"` → `"x"`; enabled bold `"x"` → `"\x1b[1mx\x1b[22m"`; embedded close reopens.
  Acceptance: WP03; architecture dependency decisions.

- [x] T022 Implement `func Abbreviations(names []string) map[string]string` by porting abbrev 1.1.1 `abbrev.js` in `target/internal/cli/lookup.go`.
  Depends: T001
  Test: `target/internal/cli/lookup_test.go`: names `summary,start` → `summ` maps to `summary`, `s` has no mapping, exact `start` maps to itself.
  Acceptance: WP04; FR-003.

- [x] T023 Implement `func ResolveShorthand(token string, known []string) []string` in `target/internal/cli/lookup.go`, porting nopt 4.0.3 shorthand resolution.
  Depends: T022
  Test: `target/internal/cli/lookup_test.go`: `-vh` → `["--version","--help"]`; `--summ` → nil; exact `--summary` → nil. The outer parser, tested in T033, separately resolves `--summ` to `summary:true`.
  Acceptance: WP04; FR-002/003; BUILD.md T016 indexed nopt evidence.

- [x] T024 Implement `func NewHome(provider func() string) *Home` in `target/internal/cli/home.go`.
  Depends: T001
  Test: `target/internal/cli/home_test.go`: `NewHome(provider)` → non-nil Home; provider has not been called.
  Acceptance: WP04; original BUILD.md T017.

- [x] T025 Implement `func (h *Home) Get() string` in `target/internal/cli/home.go`, porting osenv 0.1.5 and indexed os-homedir POSIX home branches; its unversioned os-homedir version is the indexed version.
  Depends: T024
  Test: `target/internal/cli/home_test.go`: injected home `/home/a`, then provider changes to `/home/b` → both calls return `/home/a`.
  Acceptance: WP04; FR-003.

- [x] T026 Implement `func ResolvePath(value, cwd, home string) string` in `target/internal/cli/home.go`.
  Depends: T001
  Test: `target/internal/cli/home_test.go`: `("./report","/audit/desk","/home/a")` → `/audit/desk/report`; `("~/x","/audit/desk","/home/a")` → `/home/a/x`; `("false","/audit/desk","/home/a")` → `/audit/desk/false`.
  Acceptance: WP04; FR-003.

- [x] T027 Implement `func DebugEnabled(env map[string]string) bool` in `target/internal/cli/debug.go`.
  Depends: T001
  Test: `target/internal/cli/debug_test.go`: `DEBUG_NOPT=0` → true; `NOPT_DEBUG=false` → true; both empty → false.
  Acceptance: WP05; FR-009.

- [x] T028 Implement `func Format(args ...jsvalue.Value) string` for the specified JS console inspection and substitutions in `target/internal/console/format.go`.
  Depends: T002, T013, T015
  Test: `target/internal/console/format_test.go`: `("arg=%j shRes=%j","--help",null)` → `arg="--help" shRes=null`; `("val=%j",[true])` → `val=[true]`.
  Acceptance: WP05; SPEC nopt diagnostic calls and selected help baseline.

- [x] T029 Implement `func (OS) Getwd() (string, error)` and minimal `type OS struct{}` in `target/internal/localfs/os.go` as the WP10 process adapter.
  Depends: T001
  Test: `target/internal/localfs/os_test.go`: after setting cwd to a real temporary directory, `OS{}.Getwd()` → that absolute directory and nil error.
  Acceptance: WP10; architecture §3 and composition root. Extend this adapter only as needed by F-001; later slices own additional filesystem methods.

## Phase 3 — Story: Invoke and configure a scan (Priority: P1)

- [x] T030 [US1] Implement `func (c *Console) Error(args ...jsvalue.Value)` in `target/internal/console/console.go`.
  Depends: T028
  Test: `target/internal/console/console_test.go`: calls `("arg","--help")`, then `("val=%j",[true])` → stderr `arg --help\nval=[true]\n`, stdout empty.
  Acceptance: WP05; FR-009.

- [x] T031 [US1] Implement `func ValidateValue(key string, value jsvalue.Value, kind Kind, context Context) (jsvalue.Value, bool)` by porting nopt 4.0.3 reachable validators in `target/internal/cli/validate.go`.
  Depends: T015, T024, T026, T030
  Test: `target/internal/cli/validate_test.go`: boolean `"false"` → false; path false at `/audit/desk` → `/audit/desk/false`; path true → invalid; scalar `"x"` for customFormat → invalid; events follow SPEC validation order.
  Acceptance: WP06; FR-003/009.

- [x] T032 [US1] Implement `func CleanValues(raw *jsvalue.Object, context Context) *jsvalue.Object` by porting nopt 4.0.3 cleaning in `target/internal/cli/validate.go`.
  Depends: T011, T012, T013, T031
  Test: `target/internal/cli/validate_test.go`: `csvComponentPrefix:"  x  ",out:true,customFormat:"x"` → `{csvComponentPrefix:"x"}`; unknown repeated values retain an array; removal and per-key debug events follow SPEC.
  Acceptance: WP06; FR-003/009.

- [x] T033 [US1] Implement `func ParseRaw(inv Invocation) RawResult` by porting nopt 4.0.3 `lib/nopt.js` token loop and ordered diagnostic calls in `target/internal/cli/parse.go`.
  Depends: T023, T027, T030, T032
  Test: `target/internal/cli/parse_test.go`: `["node","app","--json=false","--","out"]` → json false and remain `["out"]`; `--summ` → summary true via outer-parser abbreviation; `--NO-json` → json false; `--no-JSON` → unknown JSON false; `-vh` → version/help true; repeated unknowns → array; raw original/cooked/remain and debug event order match SPEC.
  Acceptance: WP07; FR-001–003/009/011.

- [x] T034 [US1] Implement `func Clean(raw RawResult) Options` in `target/internal/cli/parse.go`.
  Depends: T033
  Test: `target/internal/cli/parse_test.go`: raw `--json=false -- out` → clean `{json:false}`, no `argv` or positional key.
  Acceptance: WP07; FR-001.

## Phase 4 — Story: Request usage or version (Priority: P2)

- [x] T035 [US2] Implement and independently test `func option(o Options, k string) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T011
  Test: `target/internal/cli/defaults_test.go`: `option({x:true}, "x")` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T036 [US2] Implement and independently test `func optionString(o Options, k string) string` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `optionString({x:"v"}, "x")` → "v".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T037 [US2] Implement and independently test `func Start(o Options) string` in `target/internal/cli/defaults.go`.
  Depends: T036
  Test: `target/internal/cli/defaults_test.go`: `Start({start:"/audit/desk"})` → "/audit/desk".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T038 [US2] Implement and independently test `func JSON(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `JSON({json:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T039 [US2] Implement and independently test `func CSV(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `CSV({csv:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T040 [US2] Implement and independently test `func Markdown(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Markdown({markdown:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T041 [US2] Implement and independently test `func Summary(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Summary({summary:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T042 [US2] Implement and independently test `func Production(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Production({production:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T043 [US2] Implement and independently test `func Development(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Development({development:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T044 [US2] Implement and independently test `func UnknownOption(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `UnknownOption({unknown:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T045 [US2] Implement and independently test `func OnlyUnknown(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `OnlyUnknown({onlyunknown:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T046 [US2] Implement and independently test `func RelativeLicensePath(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `RelativeLicensePath({relativeLicensePath:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T047 [US2] Implement and independently test `func ExcludePrivatePackages(o Options) bool` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `ExcludePrivatePackages({excludePrivatePackages:true})` → true.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T048 [US2] Implement and independently test `func Direct(o Options) float64` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Direct({direct:0})` → 0.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T049 [US2] Implement and independently test `func Color(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Color({color:false})` → false.
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T050 [US2] Implement and independently test `func CustomFormat(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `CustomFormat({customFormat:"x"})` → "x".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T051 [US2] Implement and independently test `func CustomPath(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `CustomPath({customPath:"/a"})` → "/a".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T052 [US2] Implement and independently test `func Out(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Out({out:"/a"})` → "/a".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T053 [US2] Implement and independently test `func Files(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Files({files:"/a"})` → "/a".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T054 [US2] Implement and independently test `func Exclude(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Exclude({exclude:"MIT"})` → "MIT".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T055 [US2] Implement and independently test `func FailOn(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `FailOn({failOn:"MIT"})` → "MIT".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T056 [US2] Implement and independently test `func OnlyAllow(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `OnlyAllow({onlyAllow:"ISC"})` → "ISC".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T057 [US2] Implement and independently test `func Packages(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `Packages({packages:"a@1"})` → "a@1".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T058 [US2] Implement and independently test `func ExcludePackages(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `ExcludePackages({excludePackages:"b@1"})` → "b@1".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T059 [US2] Implement and independently test `func CSVComponentPrefix(o Options) jsvalue.Value` in `target/internal/cli/defaults.go`.
  Depends: T035
  Test: `target/internal/cli/defaults_test.go`: `CSVComponentPrefix({csvComponentPrefix:"p"})` → "p".
  Acceptance: WP08; architecture input propagation; existing implementation recorded under original BUILD.md T026.

- [x] T060 [US2] Implement `func Defaults(options Options, cwd string, capability jsvalue.Value) Options` in `target/internal/cli/defaults.go`, including explicit unlimited direct representation.
  Depends: T014, T019, T034
  Test: `target/internal/cli/defaults_test.go`: TC-003/004 undefined color → detected capability and start `R`; TC-005 direct undefined → Infinity; TC-006 direct true → 0; TC-007/008/009 JSON/Markdown/CSV → color false and start `R`; TC-010 summary → detected color and start `R`; `{json:true,direct:true}`, cwd `/audit/desk`, capability true → `{json:true,direct:0,color:false,start:"/audit/desk",relativeLicensePath:false}`.
  Acceptance: WP08; FR-004; TC-003–TC-010.

- [x] T061 [US2] Implement `func HelpText() string` in `target/internal/cli/help.go`.
  Depends: T001
  Test: `target/internal/cli/help_test.go`: `HelpText()` → every byte of SPEC Output Contract help, including blank lines and trailing `" \n\n"`.
  Acceptance: WP09; Story 2 scenario 1.

## Phase 5 — Story: Diagnose conflicting or comma-separated policies (Priority: P3)

- [x] T062 [US3] Implement `func PolicyDiagnostic(options Options) (message string, terminal bool)` in `target/internal/cli/dispatch.go`.
  Depends: T014, T060
  Test: `target/internal/cli/dispatch_test.go`: failOn `MIT`, onlyAllow `ISC` → SPEC conflict plus LF, terminal true; TC-002 failOn `MIT,ISC` → exact SPEC warning plus LF, false; onlyAllow `MIT;ISC` → `""`, false; empty values → `""`, false.
  Acceptance: WP09; Story 3; FR-006.

- [x] T063 [US3] Implement `func Dispatch(options Options, stderr io.Writer) Result` in `target/internal/cli/dispatch.go`.
  Depends: T030, T060, T061, T062
  Test: `target/internal/cli/dispatch_test.go`: help+version+conflict → complete help stderr, status 0, terminal; version+conflict → `25.0.1\n`, status 1; conflict alone → exact conflict stderr, status 1; warning → exact warning and unchanged options, nonterminal.
  Acceptance: WP09; FR-005/006.

## Phase 6 — Validation

- [x] T064 Implement `func Parse(inv Invocation) Options` in `target/internal/cli/parse.go` to compose the actual clean/default boundary and snapshot without altering cached Chalk state.
  Depends: T020, T034, T060
  Test: `target/internal/cli/parse_test.go`: SPEC realistic full argv, cwd `/audit/desk`, piped/no env → ordered `{start:"/audit/desk",color:false,json:true,relativeLicensePath:true,customPath:"/audit/layout.json",direct:Infinity}`, stdout/stderr empty and both capabilities false; `--color` with `FORCE_COLOR=0` → parsed true, cached false.
  Acceptance: WP08/10; Story 1 scenarios 1, 4, 6.

## Phase 7 — Polish & Cross-Cutting

- [x] T065 Implement `func makeRealisticFixture(t *testing.T) string` in `target/cmd/license-checker/main_test.go`, constructing real temporary fixture files from the SPEC realistic invocation.
  Depends: T064
  Test: `target/cmd/license-checker/main_test.go`: fixture creation → readable `package.json` and `layout.json` under its returned absolute directory, containing valid JSON; it supplies the working directory and custom-path input to T069 without fabricating a scan report.
  Acceptance: WP10; SPEC realistic scan parse baseline; BUILD.md T025–T032 executable milestone.

- [x] T066 Repair `func makeRealisticFixture(t *testing.T) string` in `target/cmd/license-checker/main_test.go` to construct the complete 18-file realistic fixture, all bytes exactly as `specs/ANALYSIS.md` § Realistic fixture: root and dependency manifests, d/e/g license and notice/readme files, and sibling `layout.json`, plus the empty `node_modules/e/LICENSE` directory; do not create the missing dependency.
  Depends: T065
  Test: `target/cmd/license-checker/main_test.go`: enumerate recursively → exactly the 18 regular file paths and bytes specified in ANALYSIS lines 231–268, `node_modules/e/LICENSE` is a directory, `node_modules/missing` is absent, `desk` and sibling `layout.json` occupy the specified relative layout.
  Acceptance: SPEC realistic fixture [SA-06]; WP10; fixture repair required independently of earlier minimal-fixture evidence.

- [x] T067 Implement `func run(inv cli.Invocation, stdout, stderr io.Writer) cli.Result` in `target/cmd/license-checker/main.go` to snapshot capability, parse and dispatch; return the real options handoff on continuation, without a fake scan or report.
  Depends: T063, T064
  Test: `target/cmd/license-checker/main_test.go`: injected realistic argv → T064 exact options, no output; failOn `MIT,ISC` → exact warning before unchanged handoff; `-vh --failOn MIT --onlyAllow ISC` → complete help stderr, stdout empty, status 0, no handoff.
  Acceptance: WP10; architecture composition root and F-001 milestone; split from original T031, recorded in BUILD.md.

- [x] T068 Wire `func main()` in `target/cmd/license-checker/main.go` through `localfs.OS`, actual process argv, cwd, home, environment and Darwin per-FD ioctl TTY to `run`; `main` owns exit.
  Depends: T029, T067
  Test: `target/cmd/license-checker/main_test.go`: launch binary with `--version` in a temporary cwd → stdout `""`, stderr `25.0.1\n`, exit 1; process input uses `"node"` followed by actual `os.Args`.
  Acceptance: WP10; architecture composition root; original T031 implementation evidence is in BUILD.md.

- [x] T069 Add `func TestExecutableExamples(t *testing.T)` in `target/cmd/license-checker/main_test.go`: build and run the actual executable in a temporary realistic `/audit/desk`-equivalent fixture with real input files; assert complete stdout, stderr and status for every specified early-exit format, including enabled debug.
  Depends: T066, T068
  Test: `target/cmd/license-checker/main_test.go`: `-vh --failOn MIT --onlyAllow ISC` → stdout `""`, exact SPEC help stderr, exit 0; `--version --failOn MIT --onlyAllow ISC` → stdout `""`, stderr `25.0.1\n`, exit 1; `--failOn MIT --onlyAllow ISC` → stdout `""`, exact SPEC conflict stderr, exit 1; `DEBUG_NOPT=0 --help` launched using the built absolute binary with `exec.Command.Args[0]="license-checker"` → stdout `""`, exact selected SPEC debug trace followed by exact help, exit 0. Run `go test ./...`, `go test -race ./...`, `go build ./cmd/license-checker` → each exits 0.
  Acceptance: WP10 and validation gates; FR-005/009; no source execution or source-generated goldens.

## Implementation Strategy

- **Recommended start**: T001, then independent value, flag, and lookup leaves.
- **Critical path**: T002–T015, T028–T034, T060–T064, T068–T069.
- **Risk areas**: full nopt validation/debug event fidelity, host-dependent console inspection, capability precedence and the boundary between parsed color and cached capability.
- **Unresolved items**: none requiring clarification. BUILD.md records that setting `exec.Command.Args[0]` resolves the selected debug example without changing production semantics. The full realistic enabled-debug trace is not specified; assert structured events rather than inventing bytes. TC-001 and complete TC-002 scan behavior require F-004–F-007 and are deferred by PLAN.
- **Per-story tasks**: US1 5; US2 27; US3 2. P1 parser completion also requires the shared foundation and executable wiring.
- **Format validation**: all 69 tasks use sequential numeric IDs, exact paths, Depends, Test and Acceptance notes; story tasks carry their story labels.
- **Handoff checklist**: all P1 tasks complete; validation passes; Builder updates BUILD.md evidence for the new unchecked tasks.

## Historical task ID mapping

BUILD.md retains its original IDs. The table maps each pre-repair original task to current tasks; split suffix IDs are included under their original task.

| Prior task ID | Current task ID(s) |
|---|---|
| T001 | T001 |
| T002 | T002, T003, T004, T005, T006, T007, T008 |
| T003 | T009, T010 |
| T004 | T011 |
| T005 | T012 |
| T006 | T013 |
| T007 | T014 |
| T008 | T015 |
| T009 | T016 |
| T010 | T017 |
| T011 | T018 |
| T012 | T019 |
| T013 | T020 |
| T014 | T021 |
| T015 | T022 |
| T016 | T023 |
| T017 | T024, T025 |
| T018 | T026 |
| T019 | T027 |
| T020 | T028, T029 |
| T021 | T030 |
| T022 | T031 |
| T023 | T032 |
| T024 | T033 |
| T025 | T034 |
| T026 | T035, T036, T037, T038, T039, T040, T041, T042, T043, T044, T045, T046, T047, T048, T049, T050, T051, T052, T053, T054, T055, T056, T057, T058, T059, T060 |
| T027 | T061 |
| T028 | T062 |
| T029 | T063 |
| T030 | T064, T065, T066 |
| T031 | T067, T068 |
| T032 | T069 |
