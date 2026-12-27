package main

import (
	"io"
	"os"
	"os/user"
	"strings"

	"theseus/license-checker/internal/ansi"
	"theseus/license-checker/internal/argv"
	"theseus/license-checker/internal/customfmt"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/license"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/policy"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/report"
	"theseus/license-checker/internal/selection"
	"theseus/license-checker/internal/spdx"
)

func extractRecords(root *npmgraph.Node, options records.Options, stages licenseStages) (*records.Table, error) {
	fs := stages.EvidenceFS
	if fs == nil {
		fs = records.OSEvidenceFS{}
	}
	return records.NewExtractor(fs, stages.Classifier, stages.Candidates).Extract(root, records.NewTable(), options)
}

func selectRecords(table *records.Table, callbackErr error, opts *jsvalue.Object, stages licenseStages) (selection.Outcome, error) {
	value := func(k string) jsvalue.Value { v, _ := opts.Get(k); return v }
	stringValue := func(k string) string {
		v := value(k)
		if v.Kind == jsvalue.String {
			return v.Data.(string)
		}
		return ""
	}
	o := selection.Options{Color: jsvalue.Truthy(value("color")), Unknown: jsvalue.Truthy(value("unknown")), OnlyUnknown: jsvalue.Truthy(value("onlyunknown")), Exclude: value("exclude"), Packages: stringValue("packages"), ExcludePackages: stringValue("excludePackages"), ExcludePrivatePackages: jsvalue.Truthy(value("excludePrivatePackages"))}
	return selection.NewSelector(stages.SelectionEngine, stages.Styler).Select(table, callbackErr, o)
}

func loadFormat(options *jsvalue.Object, readFile customfmt.ReadFile) (jsvalue.Value, bool) {
	return customfmt.New(readFile).SelectFormat(options)
}

func preflightPolicy(options *jsvalue.Object, console *diag.Console) *policy.Rejection {
	failOn, _ := options.Get("failOn")
	onlyAllow, _ := options.Get("onlyAllow")
	return policy.New(console).Preflight(failOn, onlyAllow)
}

func preparePolicy(options *jsvalue.Object) (policy.Prepared, error) {
	onlyAllow, _ := options.Get("onlyAllow")
	failOn, _ := options.Get("failOn")
	return policy.Prepare(onlyAllow, failOn)
}

func enforcePolicy(selected selection.Outcome, prepared policy.Prepared) (selection.Outcome, *policy.Rejection, error) {
	return policy.Enforce(selected, prepared)
}

func renderReport(table *records.Table, options *jsvalue.Object, format jsvalue.Value) (string, error) {
	value := func(k string) jsvalue.Value { v, _ := options.Get(k); return v }
	return report.NewRenderer().Render(table, report.RenderOptions{
		JSON: jsvalue.Truthy(value("json")), CSV: jsvalue.Truthy(value("csv")),
		Markdown: jsvalue.Truthy(value("markdown")), Summary: jsvalue.Truthy(value("summary")),
		CSVComponentPrefix: value("csvComponentPrefix"), CustomFormat: format,
	})
}

const helpText = "license-checker@25.0.1\n\n   --production only show production dependencies.\n   --development only show development dependencies.\n   --unknown report guessed licenses as unknown licenses.\n   --start [path of the initial json to look for]\n   --onlyunknown only list packages with unknown or guessed licenses.\n   --json output in json format.\n   --csv output in csv format.\n   --csvComponentPrefix column prefix for components in csv file\n   --out [filepath] write the data to a specific file.\n   --customPath to add a custom Format file in JSON\n   --exclude [list] exclude modules which licenses are in the comma-separated list from the output\n   --relativeLicensePath output the location of the license files as relative paths\n   --summary output a summary of the license usage\n   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list\n   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list\n   --direct look for direct dependencies only\n   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list\n   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list\n   --excludePrivatePackages restrict output to not include any package marked as private\n\n   --version The current version\n   --help  The text you are reading right now :)\n \n\n"

const versionText = "25.0.1\n"

func earlyExit(help, version bool, stderr io.Writer) (bool, int) {
	if help {
		io.WriteString(stderr, helpText)
		return true, 0
	}
	if version {
		io.WriteString(stderr, versionText)
		return true, 1
	}
	return false, 0
}

type licenseStages struct {
	GraphFS         npmgraph.GraphFS
	Engine          npmgraph.SPDX
	SelectionEngine *spdx.Engine
	Styler          ansi.Capability
	Classifier      *license.Classifier
	Candidates      *license.Candidates
	Scheduler       npmgraph.Scheduler
	EvidenceFS      records.EvidenceFS
}

type asyncScheduler struct{}

func (asyncScheduler) Schedule(f func()) { go f() }

func newLicenseStages() licenseStages {
	engine := spdx.New(spdx.PinnedTables())
	return licenseStages{Engine: engine, SelectionEngine: engine, Classifier: license.NewClassifier(engine), Candidates: license.NewCandidates(), Scheduler: asyncScheduler{}}
}
func run(args []string, stdout, stderr io.Writer) int {
	return runWithStages(args, stdout, stderr, newLicenseStages)
}
func runWithStages(args []string, stdout, stderr io.Writer, factory func() licenseStages) int {
	cwd, err := os.Getwd()
	if err != nil {
		return 1
	}
	env := make(map[string]string)
	for _, entry := range os.Environ() {
		k, v, _ := strings.Cut(entry, "=")
		env[k] = v
	}
	tty := false
	if f, ok := stdout.(*os.File); ok {
		tty = isTTY(f.Fd())
	}
	options := parseInvocation(args, cwd, env, tty, stdout, stderr, diag.Profile{Depth: 2})
	help, _ := options.Get("help")
	version, _ := options.Get("version")
	if handled, status := earlyExit(jsvalue.Truthy(help), jsvalue.Truthy(version), stderr); handled {
		return status
	}
	if rejection := preflightPolicy(options, diag.NewConsole(stdout, stderr, diag.Profile{})); rejection != nil {
		return rejection.Status
	}
	return runNormalWithStages(options, stdout, stderr, func() licenseStages {
		s := factory()
		s.Styler = ansi.New(ansi.Inputs{Args: args, Env: env, TTY: tty})
		return s
	})
}

func parseInvocation(args []string, cwd string, env map[string]string, tty bool, stdout, stderr io.Writer, profile diag.Profile) *jsvalue.Object {
	return parseInvocationWithLookup(args, cwd, env, tty, stdout, stderr, profile, os.Geteuid(), user.LookupId)
}

func parseInvocationWithLookup(args []string, cwd string, env map[string]string, tty bool, stdout, stderr io.Writer, profile diag.Profile, euid int, lookup func(string) (*user.User, error)) *jsvalue.Object {
	return parseInvocationWithHome(args, cwd, env, tty, stdout, stderr, profile, func() (string, error) { return nativeHome(env, euid, lookup) })
}

func parseInvocationWithHome(args []string, cwd string, env map[string]string, tty bool, stdout, stderr io.Writer, profile diag.Profile, home func() (string, error)) *jsvalue.Object {
	color := ansi.New(ansi.Inputs{Args: args, Env: env, TTY: tty})
	capability := jsvalue.NewValue(false)
	if color.SupportsColor != nil {
		s := color.SupportsColor
		o := jsvalue.NewObject()
		o.Set("level", jsvalue.NewValue(s.Level))
		o.Set("hasBasic", jsvalue.NewValue(s.HasBasic))
		o.Set("has256", jsvalue.NewValue(s.Has256))
		o.Set("has16m", jsvalue.NewValue(s.Has16m))
		capability = jsvalue.NewValue(o)
	}
	console := diag.NewConsole(stdout, stderr, profile)
	var debug argv.Debug
	if argv.ParserDebugEnabled(env) {
		debug = console.Error
	}
	p := argv.NewParser(cwd, argv.Home(home, env), capability, debug)
	vector := append([]string{"go-runtime", "license-checker"}, args...)
	p.ProcessArgs = vector
	return p.Parse(vector)
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
