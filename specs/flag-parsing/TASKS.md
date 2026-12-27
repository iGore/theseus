# Implementation Tasks: Flag parsing and defaults (F-002)

**Date**: 2026-12-27 | **Plan**: [PLAN.md](PLAN.md) | **Spec**: [SPEC.md](SPEC.md)  
**Scope**: Full. Test first; port only reachable dependency behavior, never run the source.

## Task Summary

| Metric | Count |
|---|---:|
| Total tasks | 53 |
| Phase 1 (Setup) | 0 |
| Phase 2 (Foundation) | 23 |
| Story phases | 15 |
| Validation | 13 |
| Polish / cross-cutting | 2 |
| Parallel opportunities | 4 |
| MVP scope (P1 stories) | 6 |

## Task Format Rules

Each task has a sequential ID, exact implementation and test paths, dependencies, concrete test inputs and expected results, and an acceptance reference. Source TC assertions retain their original scope; worked examples are additional independent tests. Signatures below specify intended types; package-local supporting types are introduced with their constructor and may use idiomatic Go names.

## Phase 1 — Setup

No tasks: the module and command exist.

## Phase 2 — Foundation

- [x] T001 Define `func NewValue(x any) Value` and the tagged value/type representation in `target/internal/jsvalue/value.go`.
  Depends: none
  Test: `target/internal/jsvalue/value_test.go`: `NewValue(nil)` → null; `NewValue(false)` → Boolean false; `NewValue(math.Inf(1))` → numeric positive infinity; represent missing and owned undefined distinctly.
  Acceptance: PLAN WP1; SPEC FR-004.
- [x] T002 Implement `func Truthy(v Value) bool` in `target/internal/jsvalue/value.go`.
  Depends: T001
  Test: `target/internal/jsvalue/value_test.go`: undefined, null, false, 0 and "" → false; "false", empty object and Infinity → true.
  Acceptance: PLAN WP1; SPEC defaults and TC-004–005.
- [x] T003 Implement `func ToString(v Value) string` in `target/internal/jsvalue/value.go`.
  Depends: T001
  Test: `target/internal/jsvalue/value_test.go`: true → "true"; null → "null"; ["a",null,"b"] → "a,,b".
  Acceptance: PLAN WP1; SPEC cleanup.
- [x] T004 Implement `func CompareUTF16(a, b string) int` in `target/internal/jsvalue/value.go`.
  Depends: none
  Test: `target/internal/jsvalue/value_test.go`: CompareUTF16("a","b") → -1; CompareUTF16("😀","\ue000") → -1; equal strings → 0.
  Acceptance: PLAN WP1; architecture §3.
- [x] T005 Implement ordered object constructor `func NewObject() *Object` in `target/internal/jsvalue/object.go`.
  Depends: T001
  Test: `target/internal/jsvalue/object_test.go`: new object → zero own keys and distinct identity from a second object.
  Acceptance: PLAN WP1; architecture §3.
- [x] T006 Implement `func (o *Object) Set(key string, v Value)` in `target/internal/jsvalue/object.go`.
  Depends: T005
  Test: `target/internal/jsvalue/object_test.go`: set a=1, b=2, a=3 → a retains first slot and value 3; preserve applicable JS special-property behavior.
  Acceptance: PLAN WP1; SPEC token pass.
- [x] T007 Implement `func (o *Object) Get(key string) (Value, bool)` in `target/internal/jsvalue/object.go`.
  Depends: T006
  Test: `target/internal/jsvalue/object_test.go`: own a=undefined → (undefined,true); missing z → (undefined,false); direct prototype lookup follows SPEC token-pass contract.
  Acceptance: PLAN WP1; SPEC FR-001/004.
- [x] T008 Implement `func (o *Object) Delete(key string)` in `target/internal/jsvalue/object.go`.
  Depends: T006
  Test: `target/internal/jsvalue/object_test.go`: set a=1,b=2; delete a; set a=3 → key order [b,a].
  Acceptance: PLAN WP1; SPEC cleanup.
- [x] T009 Implement `func (o *Object) OwnKeys() []string` in `target/internal/jsvalue/object.go`.
  Depends: T006, T008
  Test: `target/internal/jsvalue/object_test.go`: insert b,10,2,a → ["2","10","b","a"].
  Acceptance: PLAN WP1; architecture §3.
- [x] T010 Port abbrev 1.1.1 `func BuildAbbreviations(names []string) map[string]string` in `target/internal/argv/abbrev.go`.
  Depends: T004
  Test: `target/internal/argv/abbrev_test.go`: ["production","packages"] → pr=production, pa=packages, p absent; complete SPEC descriptor table → csvC=csvComponentPrefix, excludeP absent, excludePr=excludePrivatePackages.
  Acceptance: PLAN WP2; SPEC token step 4.
- [x] T011 Implement `func SplitEquals(s string) (name, value string, found bool)` in `target/internal/argv/lex.go`.
  Depends: none
  Test: `target/internal/argv/lex_test.go`: "--x=hello=world" → ("--x","hello=world",true); "--x=" → ("--x","",true); "--x" → ("--x","",false).
  Acceptance: PLAN WP2; SPEC token step 2.
- [x] T012 Implement `func IsTerminator(s string) bool` in `target/internal/argv/lex.go`.
  Depends: none
  Test: `target/internal/argv/lex_test.go`: "--" and "---" → true; "-" and "--x" → false.
  Acceptance: PLAN WP2; SPEC token step 1.
- [x] T013 Implement `func StripNegations(s string) (name string, negated bool, present bool)` in `target/internal/argv/lex.go`.
  Depends: none
  Test: `target/internal/argv/lex_test.go`: "No-no-start" → ("start",false,true); "no-json" → ("json",true,true); "json" → ("json",false,false).
  Acceptance: PLAN WP2; SPEC token step 4.
- [x] T014 Port nopt 4.0.3 `func ResolveShorthand(arg string, abbreviations map[string]string) []string` in `target/internal/argv/lex.go`.
  Depends: T010
  Test: `target/internal/argv/lex_test.go`: "--hv" → ["--help","--version"]; "--no-v" → nil; "--pr" resolves production without shorthand; expansion causes reprocessing and resets hadEq.
  Acceptance: PLAN WP2; SPEC token step 3.
- [x] T015 Port has-flag `func HasFlag(flag string, argv []string) bool` in `target/internal/ansi/capability.go`.
  Depends: none
  Test: `target/internal/ansi/capability_test.go`: ("color",["--color"]) → true; ("color",["--","--color"]) → false.
  Acceptance: PLAN WP3; architecture §4 supports-color.
- [x] T016 Port supports-color 5.5.0 `func DetectLevel(input Inputs) int` in `target/internal/ansi/capability.go`.
  Depends: T015
  Test: `target/internal/ansi/capability_test.go`: no TTY, empty env → 0; FORCE_COLOR="0" with --color → 0; FORCE_COLOR="1" with no TTY → 1; --color=256 → 2. Cover ordered environment and terminal branches in ANALYSIS Chalk contract.
  Acceptance: PLAN WP3; SPEC FR-004.
- [x] T017 Port chalk 2.4.2 `func New(input Inputs) Capability` in `target/internal/ansi/capability.go`.
  Depends: T016
  Test: `target/internal/ansi/capability_test.go`: level 0 → supportsColor false; level 1 → capability object with level 1 and basic-color support, not Boolean true; retain distinct styling enablement.
  Acceptance: PLAN WP3; SPEC TC-002–003.
- [x] T018 Port chalk 2.4.2 and ansi-styles `func (c Capability) Style(text string, styles ...Style) string` in `target/internal/ansi/style.go`.
  Depends: T017
  Test: `target/internal/ansi/style_test.go`: enabled bold/red "UNKNOWN" → "\x1b[1m\x1b[31mUNKNOWN\x1b[39m\x1b[22m"; blue "a\x1b[39mb\x1b[39mc" → "\x1b[34ma\x1b[34mb\x1b[34mc\x1b[39m"; disabled → unchanged; verify LF and CRLF close/reopen.
  Acceptance: PLAN WP3; architecture acceptance baseline.
- [x] T019 Implement `func NewConsole(stdout, stderr io.Writer, profile Profile) *Console` in `target/internal/diag/console.go`.
  Depends: none
  Test: `target/internal/diag/console_test.go`: two independent buffer pairs and profiles → each console retains its own writers and profile, with no writes at construction.
  Acceptance: PLAN WP3; SPEC FR-007.
- [x] T020 Implement `func (c *Console) Format(args ...any) string` in `target/internal/diag/console.go`.
  Depends: T019
  Test: `target/internal/diag/console_test.go`: shallow Node-26 profile ([nonempty object,nonempty object,nonempty array,2]) → "[Object] [Object] [Array] 2"; ("parse",[],{},[]) → "parse [] {} []"; port reached nopt format strings and values.
  Acceptance: PLAN WP3; SPEC diagnostics.
- [x] T021 Implement `func (c *Console) Error(args ...any)` in `target/internal/diag/console.go`.
  Depends: T020
  Test: `target/internal/diag/console_test.go`: Error("parse",[],{},[]) → stderr "parse [] {} []\n", stdout "".
  Acceptance: PLAN WP3; SPEC FR-007.
- [x] T022 Implement `func ParserDebugEnabled(env map[string]string) bool` in `target/internal/argv/debug.go`.
  Depends: none
  Test: `target/internal/argv/debug_test.go`: {} → false; {DEBUG_NOPT:"0"} → true; {NOPT_DEBUG:"false"} → true; {DEBUG_NOPT:""} → false; snapshot at parser construction.
  Acceptance: PLAN WP3; SPEC diagnostics.
- [x] T023 Implement Darwin `func isTTY(fd uintptr) bool` using TIOCGETA in `target/cmd/license-checker/tty_darwin.go`.
  Depends: none
  Test: `target/cmd/license-checker/tty_darwin_test.go`: descriptor of an ordinary temporary file → false; injected terminal input in command tests must remain separately controllable.
  Acceptance: PLAN WP3; architecture §4.

## Phase 3 — Story: Parse flags (Priority: P1)

- [x] T024 [US1] Port osenv/os-homedir `func Home(native func() (string,error), env map[string]string) func() string` in `target/internal/argv/path.go`.
  Depends: none
  Test: `target/internal/argv/path_test.go`: native returns "/home/analyst" → first and second calls return it with one native call; absent native function with HOME="/Users/a" → "/Users/a"; present native function returning an error → propagate the native failure, not the environment fallback.
  Acceptance: PLAN WP4; SPEC FR-005.
- [x] T025 [US1] Port nopt 4.0.3 `func ResolvePath(value, cwd, home string) string` in `target/internal/argv/path.go`.
  Depends: T024
  Test: `target/internal/argv/path_test.go`: ("~/licenses","/scan","/home/analyst") → "/home/analyst/licenses"; ("","/scan","") → "/scan"; ("~","/scan","/home/analyst") → "/scan/~".
  Acceptance: PLAN WP4; SPEC path traces.
- [x] T026 [US1] Port nopt 4.0.3 `func ValidateString(v jsvalue.Value) jsvalue.Value` in `target/internal/argv/validate.go`.
  Depends: T003
  Test: `target/internal/argv/validate_test.go`: Boolean true → string "true"; string "null" → string "null"; empty string → empty string.
  Acceptance: PLAN WP4; SPEC cleanup table.
- [x] T027 [US1] Port nopt 4.0.3 `func ValidateBoolean(v jsvalue.Value) jsvalue.Value` in `target/internal/argv/validate.go`.
  Depends: T001, T002
  Test: `target/internal/argv/validate_test.go`: strings "0", "false", "null" → false; "2" and "hello" → true; Boolean false → false.
  Acceptance: PLAN WP4; SPEC cleanup table.
- [x] T028 [US1] Port nopt 4.0.3 `func ValidatePath(v jsvalue.Value, cwd, home string) (jsvalue.Value, bool)` in `target/internal/argv/validate.go`.
  Depends: T003, T025
  Test: `target/internal/argv/validate_test.go`: true → rejected; false with cwd /scan → ("/scan/false",true); null → (null,true); "~/licenses" with home /home/analyst → "/home/analyst/licenses".
  Acceptance: PLAN WP4; SPEC cleanup table.
- [x] T029 [US1] Port nopt 4.0.3 `func ValidateCustomFormat(v jsvalue.Value) bool` in `target/internal/argv/validate.go`.
  Depends: T001
  Test: `target/internal/argv/validate_test.go`: CLI strings "{}", "bad" and Boolean true → false; strict descriptor object identity → true.
  Acceptance: PLAN WP4; SPEC customFormat cleanup.

## Phase 4 — Story: Apply defaults (Priority: P2)

The raw and cleanup dependencies below are needed by `Defaults(undefined)`; they are placed here before that function rather than recreated by the caller.

- [x] T030 [US2] Port nopt 4.0.3 `func CleanValues(data *jsvalue.Object, ctx Context)` in `target/internal/argv/validate.go`.
  Depends: T002, T003, T007, T008, T009, T021, T026, T027, T028, T029
  Test: `target/internal/argv/validate_test.go`: unknown x=[" false ","null","007"] → [false,null,"007"]; customFormat="bad" → absent; out=true → absent; preserve array shape and SPEC diagnostic call sequence.
  Acceptance: PLAN WP4; SPEC cleanup and FR-007.
- [x] T031 [US2] Implement `func NewParser(cwd string, homeLookup func() string, capability jsvalue.Value, parserDebug Debug) *Parser` in `target/internal/argv/parser.go`.
  Depends: T017, T021, T022, T024
  Test: `target/internal/argv/parser_test.go`: construct parsers for /a and /b with different capabilities/debug snapshots → each retains its own inputs and performs no I/O or parsing.
  Acceptance: PLAN WP5; SPEC FR-001/004/007.
- [x] T032 [US2] Port nopt 4.0.3 `func (p *Parser) ParseTokens(tail []string) TokenResult` in `target/internal/argv/parser.go`.
  Depends: T006, T007, T009, T010, T011, T012, T013, T014, T021, T031
  Test: `target/internal/argv/parser_test.go`: ["-hv=false","pos","---","--json"] → data {help:true,version:false}, cooked ["--help","--version","false","pos","--","--json"], remain ["pos","--json"]; ["--out","--json"] → out="--json", no json. Cover every SPEC raw trace, repeat/unknown and debug token calls.
  Acceptance: PLAN WP5; SPEC token steps 1–7.
- [x] T033 [US2] Complete and verify nopt 4.0.3 `func (p *Parser) Raw(args []string) RawResult` in `target/internal/argv/parser.go`.
  Depends: T030, T032
  Test: `target/internal/argv/parser_test.go`: TC-001/TC-010 controlled argv ["/node","/runner","./tests/test.js","--customPath","./customFormatExample.json"] with cwd /fixture → data {customPath:"/fixture/customFormatExample.json"}, remain ["./tests/test.js"], cooked/original ["./tests/test.js","--customPath","./customFormatExample.json"]; explicit empty vector differs from omitted process argv. Table-test every row of SPEC worked raw traces through Raw, not ParseTokens alone, comparing complete data and all three metadata arrays; `original` is the exact input tail and `cooked` includes each specified split, shorthand expansion and terminator replacement. For ["--x=--","after"] → data {x:true}, remain ["after"], cooked ["--x","--","after"], original ["--x=--","after"].
  Acceptance: PLAN WP5; SPEC FR-001/003/005.
- [x] T034 [US2] Implement `func (p *Parser) Clean(args []string) *jsvalue.Object` in `target/internal/argv/defaults.go`.
  Depends: T008, T033
  Test: `target/internal/argv/defaults_test.go`: raw ["node","cmd","--json"] → {json:true}, no argv property.
  Acceptance: PLAN WP6; SPEC FR-003.
- [x] T035 [US2] Implement `func (p *Parser) Defaults(options *jsvalue.Object) *jsvalue.Object` in `target/internal/argv/defaults.go`.
  Depends: T002, T006, T007, T034
  Test: `target/internal/argv/defaults_test.go`: TC-002–009 exactly as SPEC; cwd /scan, capability false, {} → {color:false,start:"/scan",relativeLicensePath:false,direct:Infinity}; {color:true,start:"/scan",direct:true,json:true} → {color:false,start:"/scan",direct:0,json:true,relativeLicensePath:false}; supplied object retains identity.
  Acceptance: PLAN WP6; SPEC FR-004/006.

## Phase 5 — Story: Inspect flag presence (Priority: P3)

- [x] T036 [US3] Implement `func ArgvString(original []string) string` in `target/internal/argv/wrappers.go`.
  Depends: none
  Test: `target/internal/argv/wrappers_test.go`: original ["-hv=false","pos","---","--json"] → `"-hv=false" "pos" "---" "--json"`; [] → "".
  Acceptance: PLAN WP5; SPEC US3 scenario 4.
- [x] T037 [US3] Implement `func (p *Parser) Has(name string) bool` in `target/internal/argv/wrappers.go`.
  Depends: T033
  Test: `target/internal/argv/wrappers_test.go`: process argv ["node","cmd","--out","--json"] → Has("json") true; ["node","cmd","--j"] → Has("json") false; ["node","cmd","--no-json"] → Has("json") true.
  Acceptance: PLAN WP6; SPEC US3 scenarios 1–3.
- [x] T038 [US3] Implement `func (p *Parser) Parse(args []string) *jsvalue.Object` in `target/internal/argv/wrappers.go`.
  Depends: T034, T035
  Test: `target/internal/argv/wrappers_test.go`: ["node","cmd"] with cwd /scan and false capability → {color:false,start:"/scan",relativeLicensePath:false,direct:Infinity}, stdout/stderr empty; debug on shallow profile stderr exactly "[Object] [Object] [Array] 2\nparse [] {} []\n". TC-001/010 deterministic parse result: {customPath:"/fixture/customFormatExample.json",color:false,start:"/fixture",relativeLicensePath:false,direct:Infinity}.
  Acceptance: PLAN WP6; SPEC US1–3 and FR-003/007.

## Phase 6 — Validation and reachable stage repairs

These are additional test-first repairs to existing completed tasks, not replacements of their historical checkboxes. The user explicitly requires the realistic parsed invocation to reach the executable; existing downstream code currently only receives `start`, so the minimum real dependencies for this example are included. Preserve already implemented behavior and do not manufacture a report.

- [x] T039 Verify `func Home(native func() (string, error), env map[string]string) func() string` in `target/internal/argv/path.go`, preserving the distinction between absent native lookup and an error returned by an existing native lookup.
  Depends: T024
  Test: `target/internal/argv/path_test.go`: absent native and {LOGNAME:"alice",USER:"bob"}, HOME unset → "/Users/alice"; absent native and {USER:"bob"} → "/Users/bob"; absent native and {} → "" (null-equivalent); present native returns error "native failure" with HOME="/Users/a" → propagate that error, not "/Users/a"; successful native invoked twice → one native call.
  Acceptance: PLAN WP4; SPEC FR-005 and cleanup path rule.
- [x] T040 Repair `func (p *Parser) Raw(args []string) RawResult` in `target/internal/argv/parser.go` to expose complete enumerable metadata and callable nonenumerable `toString` with JS receiver semantics.
  Depends: T033, T036
  Test: `target/internal/argv/parser_test.go`: argv ["node","cmd","-hv=false","pos","---","--json"] → data own enumerable keys ["help","version","argv"], data {help:true,version:false}; metadata own enumerable keys ["remain","cooked","original"], remain ["pos","--json"], cooked ["--help","--version","false","pos","--","--json"], original ["-hv=false","pos","---","--json"], callable toString → `"-hv=false" "pos" "---" "--json"`; no enumerable toString. Mutating metadata `original` to ["changed"] before method invocation → `"changed"`; calling the same method with a different receiver whose original is ["other","x"] → `"other" "x"`, not `"changed"`. JSON-stringify each token, including quotes and escapes, per SPEC.
  Acceptance: PLAN WP5; SPEC US3 scenario 4 and FR-003.
- [x] T041 Verify nopt 4.0.3 `func CleanValues(data *jsvalue.Object, ctx Context)` in `target/internal/argv/validate.go` against the user's indexed-code debug decision and repair any discrepancies.
  Depends: T021, T030
  Test: `target/internal/argv/validate_test.go`: customFormat="bad", debug on → data without customFormat; capture calls in order `val=%j`, `types=`, `string %j`, `prevalidated val`, seven `test type %j %j %j` attempts in String/Boolean/url/Number/path/Stream/Date order, `OK? %j (%j %j %j)`, `invalid: customFormat=bad`, `VAL HAS NO LENGTH, DELETE IT`, `k=%s val=%j`; final call arguments are exactly ["k=%s val=%j","customFormat",[],undefined], so console formatting produces `k=customFormat val=[] undefined\n`, not the contradictory frozen SPEC example. Also assert complete ordered arguments for a successful String and an unknown literal conversion; debug off → no stderr.
  Acceptance: PLAN WP4; SPEC FR-007 diagnostics as amended by the user's indexed-code decision; Builder records this decision and frozen-spec discrepancy in BUILD.md.
- [x] T042 Implement `func LoadFormat(path string) (*jsvalue.Object, error)` in `target/internal/customfmt/load.go` for the canonical custom format file, preserving JSON property order and false values.
  Depends: T001, T005, T006, T009
  Test: `target/internal/customfmt/load_test.go`: file `{"description":"n/a","audit":"unset","licenseModified":"no","publisher":false}\n` → ordered keys [description,audit,licenseModified,publisher] and corresponding values ["n/a","unset","no",false]. Missing path returns error; no output.
  Acceptance: user-requested executable dependency; architecture F-003; ANALYSIS realistic fixture.
- [x] T043 Implement `func RelativeEvidence(path, base string) string` in `target/internal/records/evidence.go`.
  Depends: none
  Test: `target/internal/records/evidence_test.go`: ("/scan/node_modules/alpha/LICENSE","/scan") → "node_modules/alpha/LICENSE"; ("/scan/node_modules/alpha/LICENSE","") → "/scan/node_modules/alpha/LICENSE".
  Acceptance: user-requested executable dependency; ANALYSIS record construction step 4.
- [x] T044 Implement `func FormatLicenseText(content string, csv bool) string` in `target/internal/records/evidence.go`.
  Depends: none
  Test: `target/internal/records/evidence_test.go`: (`Copyright (c) Alpha\n\nLicense "body"\n`,false) → `Copyright (c) Alpha\n\nLicense "body"`; same content with true → `Copyright (c) Alpha  License 'body'`.
  Acceptance: user-requested executable dependency; ANALYSIS record construction step 4.
- [x] T045 Implement `func FormatCopyright(content string) string` in `target/internal/records/evidence.go`.
  Depends: none
  Test: `target/internal/records/evidence_test.go`: "Copyright (c) Alpha\n\nCopyright (c) Other\n" → "Copyright (c) Alpha*"; "no copyright\n" → "".
  Acceptance: user-requested executable dependency; ANALYSIS record construction step 5.
- [x] T046 Extend `func ProjectNode(n *npmgraph.Node, options ProjectOptions) Record` in `target/internal/records/project.go` to project ordered custom defaults/overrides, omitted false fields, relative evidence paths, text and copyright while preserving existing no-format behavior.
  Depends: T042, T043, T044, T045
  Test: `target/internal/records/project_test.go`: canonical alpha node plus canonical format, base /scan and csv=false → ANALYSIS realistic fixture alpha record exactly in listed order, with licenseFile "node_modules/alpha/LICENSE", noticeFile "node_modules/alpha/NOTICE.txt", no publisher and copyright "Copyright (c) Alpha*"; app → {licenses:"MIT",description:"Root application",audit:"unset",licenseModified:"no",path:"/scan"}.
  Acceptance: user-requested executable dependency; ANALYSIS complete record set rows alpha/app.
- [x] T047 Extend `func ExtractGraph(root *npmgraph.Node, options ProjectOptions) []Record` in `target/internal/records/extract.go` to pass the same actual options into every projected node, without changing traversal behavior.
  Depends: T046
  Test: `target/internal/records/extract_test.go`: root app with child alpha, canonical format and base /scan → app and alpha records each contain their canonical custom fields; alpha licenseFile is "node_modules/alpha/LICENSE".
  Acceptance: user-requested executable dependency; architecture flag-to-stage propagation.
- [x] T048 Implement `func RenderJSON(rs []records.Record) (string, error)` in `target/internal/report/json.go` for ordered, indented JS-compatible record JSON with absent/undefined omission and one report-ending LF.
  Depends: T047
  Test: `target/internal/report/json_test.go`: [{ID:"app@1.0.0",Fields:[{licenses,"MIT"},{description,"Root application"},{audit,"unset"},{licenseModified,"no"},{path,"/scan"}]}] → "{\n  \"app@1.0.0\": {\n    \"licenses\": \"MIT\",\n    \"description\": \"Root application\",\n    \"audit\": \"unset\",\n    \"licenseModified\": \"no\",\n    \"path\": \"/scan\"\n  }\n}\n"; preserve array values, field order and JSON escapes.
  Acceptance: user-requested executable dependency; report-rendering SPEC canonical JSON.
- [x] T049 Extend `func runNormal(options *jsvalue.Object, stdout, stderr io.Writer) int` in `target/cmd/license-checker/normal.go` to carry the complete actual parsed options object, load the canonical custom format, pass relative-path and CSV settings through extraction, and choose JSON when requested, preserving the existing tree path otherwise.
  Depends: T042, T047, T048
  Test: `target/cmd/license-checker/normal_test.go`: canonical fixture and parsed {start:scan,json:true,relativeLicensePath:true,customPath:scan+"/format.json",color:false,direct:Infinity} → stdout exactly report-rendering SPEC canonical JSON with `/scan` replaced by scan and one additional terminal LF, stderr "", status 0; existing tree-only fixture retains its prior exact output. Keep all parsed keys available for their owning downstream stages; do not silently discard them.
  Acceptance: user-requested executable dependency; architecture flag-to-stage propagation and composition root.
- [x] T050 Repair `func nativeHome(env map[string]string, euid int, lookup func(string) (*user.User, error)) (string, error)` in `target/cmd/license-checker/home_darwin.go` to use nonempty `HOME` first and consult the effective-UID account only when `HOME` is unset or empty.
  Depends: none
  Test: `target/cmd/license-checker/home_darwin_test.go`: HOME="/Users/environment", euid 501 and lookup configured to fail → ("/Users/environment",nil), with zero lookup calls; HOME absent or "" and lookup receiving exactly "501" returning user.HomeDir="/Users/native" → ("/Users/native",nil); HOME absent and lookup returning error "no account" → ("", error "no account"), without falling back to LOGNAME or USER.
  Acceptance: SPEC path cleanup native `os.homedir` behavior; user decision on HOME precedence and native errors.
- [x] T051 Repair only `func parseInvocation(args []string, cwd string, env map[string]string, tty bool, stdout, stderr io.Writer, profile diag.Profile) *jsvalue.Object` in `target/cmd/license-checker/main.go` to inject `nativeHome(env, os.Geteuid(), user.LookupId)` into `argv.Home`; preserve parser behavior and the distinction between an absent native function and an error from a present native function.
  Depends: T039, T050
  Test: `target/cmd/license-checker/parse_test.go`: cwd "/scan", injected effective account home "/Users/native", HOME="/Users/environment", argv ["--customPath","~/format.json"] → customPath "/Users/environment/format.json"; same input with HOME absent → "/Users/native/format.json"; HOME absent and native lookup error "no account" → propagate that error, not an env fallback; ["--json"] → json true and color false; no output with debug off. Exercise the actual wiring with injectable lookup, not host-specific account names.
  Acceptance: PLAN WP7; SPEC FR-005; user-requested native effective-UID adapter.

## Phase 7 — Command wiring and executable verification

- [x] T052 Repair only `func run(args []string, stdout, stderr io.Writer) int` in `target/cmd/license-checker/main.go` to pass the actual parsed options from the existing `parseInvocation` to `runNormal`, keeping the early-exit order and real pipeline; do not replace it with a probe or fabricated report.
  Depends: T023, T033, T038, T039, T040, T041, T049, T051
  Test: `target/cmd/license-checker/main_test.go`: realistic argv ["--start",scan,"--json","--relativeLicensePath","--customPath",scan+"/format.json"] → exact canonical JSON as in T049, stderr "", status 0; ["--no-h","--version"] → stdout "", stderr "25.0.1\n", status 1.
  Acceptance: PLAN WP7; architecture composition root; SPEC US1.
- [x] T053 Verify `func TestParsedExecutable(t *testing.T)` in `target/cmd/license-checker/parse_test.go`, building from the `target` module root (`build.Dir = "../.."` when the test runs in `target/cmd/license-checker`) with `go build -o <temp>/license-checker ./cmd/license-checker`; use `createRealisticFixture` to create the full real fixture.
  Depends: T052
  Test: `target/cmd/license-checker/parse_test.go`: in the fixture, run ["--start",scan,"--json","--relativeLicensePath","--customPath",scan+"/format.json"] → complete stdout is report-rendering SPEC canonical JSON with `/scan` replaced by scan, followed by the extra stdout LF, stderr "", exit 0; ["-hv=false","pos","---","--json"] → stdout "", stderr exactly `helpText`, exit 0; ["--no-h","--version"] → stdout "", stderr "25.0.1\n", exit 1. Also execute the real binary twice with `DEBUG_NOPT=1`, argv ["--customPath","~/format.json","--help"], stdout "" and exit 0: (1) HOME=<temporary-home> → cleanup diagnostic includes validated path `<temporary-home>/format.json`; (2) HOME unset → cleanup diagnostic includes `<effective-UID account home>/format.json`, where the test obtains the expected account home via `user.LookupId(strconv.Itoa(os.Geteuid()))`; assert helpText is the stderr suffix in both cases and do not create or alter files under the account home. Run `go test ./...` from target; do not run the source.
  Acceptance: PLAN WP7; SPEC US1/US3; user-required canonical executable behavior.

## Implementation Strategy

- **Recommended start**: T033 and T039–T041 repair parser coverage and receiver behavior; T050–T051 supply and wire the effective-UID home adapter before T052–T053.
- **Risk areas / NEEDS CLARIFICATION**: TC-001/TC-010 whole-test verification remains unresolved: historical runner arguments and graph are not fixed (PLAN Open Questions); T033 and T038 cover only the controlled parse reconstruction. Existing downstream stages are partial; T049 must retain all parsed options, but consumer behavior beyond the user-requested canonical invocation remains owned by the later use cases and is not claimed complete.
- **Handoff checklist**: all unchecked tasks pass; Builder records evidence and the T041 user decision and frozen-spec discrepancy in BUILD.md; no source execution.
