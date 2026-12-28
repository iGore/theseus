package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"theseus/license-checker/internal/cli"
	"theseus/license-checker/internal/console"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/evidence"
	"theseus/license-checker/internal/installed"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/layout"
	"theseus/license-checker/internal/localfs"
	"theseus/license-checker/internal/policy"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/report"
	"theseus/license-checker/internal/selection"
	"theseus/license-checker/internal/termstyle"
)

func run(inv cli.Invocation, stdout, stderr io.Writer) cli.Result {
	return runWithCollector(inv, stdout, stderr, newEvidenceCollector)
}

func newEvidenceCollector() evidence.Collector { return evidence.Collector{FS: localfs.OS{}} }

type commandStages struct {
	layout      func(jsvalue.Value, jsvalue.Value) jsvalue.Value
	prepare     func(string, string) policy.Lists
	resolve     func(*installed.Resolver, string, installed.Options) (*installed.Node, error)
	afterSelect func(selection.Result) selection.Result
	logError    func(error)
	callback    func(error, *records.Set)
}

func runWithCollector(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector) cli.Result {
	return runWithStages(inv, stdout, stderr, newCollector, commandStages{})
}

func runWithStages(inv cli.Invocation, stdout, stderr io.Writer, newCollector func() evidence.Collector, stages commandStages) cli.Result {
	state := termstyle.NewState(inv.Argv, inv.Env, inv.StdoutTTY, inv.StderrTTY)
	inv.State = &state
	c := console.Console{Stdout: stdout, Stderr: stderr}
	inv.Debug = c.Error
	result := cli.Dispatch(cli.Parse(inv), stderr)
	if result.Terminal {
		return result
	}
	pid := inv.PID
	if pid == 0 {
		pid = os.Getpid()
	}
	loggers := diag.NewLoggers(diag.Config{Env: inv.Env, EnvOrder: inv.EnvOrder, Stdout: stdout, Stderr: stderr, PID: pid, StderrTTY: inv.StderrTTY})
	start := cli.Start(result.Options)
	loggers.Scanning(start)
	loader := layout.Loader{ReadFile: (localfs.OS{}).ReadFile}
	applyLayout := loader.Apply
	if stages.layout != nil {
		applyLayout = stages.layout
	}
	result.Layout = applyLayout(cli.CustomPath(result.Options), cli.CustomFormat(result.Options))
	asString := func(v jsvalue.Value) string {
		if !jsvalue.Truthy(v) {
			return ""
		}
		return jsvalue.ToString(v)
	}
	prepare := policy.Prepare
	if stages.prepare != nil {
		prepare = stages.prepare
	}
	lists := prepare(asString(cli.FailOn(result.Options)), asString(cli.OnlyAllow(result.Options)))
	collector := newCollector()
	result.Collect = collector.Collect
	depth := cli.Direct(result.Options)
	production, development := cli.Production(result.Options), cli.Development(result.Options)
	resolver := &installed.Resolver{Logger: loggers, FS: collector.FS}
	resolve := func(r *installed.Resolver, start string, options installed.Options) (*installed.Node, error) {
		return r.Resolve(start, options)
	}
	if stages.resolve != nil {
		resolve = stages.resolve
	}
	root, err := resolve(resolver, start, installed.Options{Depth: &depth, Dev: !production && !development, Log: func(_ string, message string) { loggers.RawMismatch(message) }})
	if err == nil {
		assembler := records.Assembler{Collector: collector}
		result.Records, err = assembler.Assemble(root, records.Options{Schema: result.Layout, Unknown: cli.UnknownOption(result.Options), Production: production, Development: development, Relative: cli.RelativeLicensePath(result.Options), CSV: cli.CSV(result.Options), Root: start})
	}
	if err != nil {
		var fatal *evidence.FatalError
		if errors.As(err, &fatal) {
			fmt.Fprintln(stderr, fatal.Error())
		} else {
			switch err.Error() {
			case "TypeError: moduleInfo.licenses.indexOf is not a function":
				fmt.Fprintln(stderr, err.Error())
			case "TypeError: Cannot read properties of null (reading 'repository')", "TypeError: Cannot read properties of undefined (reading 'name')", "TypeError: Cannot read properties of undefined (reading 'path')":
				fmt.Fprintln(stderr, err.Error())
			}
		}
		result.Status = 1
		return result
	}
	opts := selection.Options{Unknown: cli.UnknownOption(result.Options), OnlyUnknown: cli.OnlyUnknown(result.Options), Color: jsvalue.Truthy(cli.Color(result.Options)), ExcludePrivatePackages: cli.ExcludePrivatePackages(result.Options), Exclude: asString(cli.Exclude(result.Options)), Packages: asString(cli.Packages(result.Options)), ExcludePackages: asString(cli.ExcludePackages(result.Options))}
	selected, selectErr := (selection.Selector{Style: state}).Select(result.Records, nil, opts)
	if selectErr != nil {
		fmt.Fprintln(stderr, selectErr.Error())
		result.Status = 1
		result.Records = nil
		return result
	}
	if stages.afterSelect != nil {
		selected = stages.afterSelect(selected)
	}
	refusal, policyErr := lists.Check(selected.Records)
	if refusal != "" || policyErr != nil {
		if policyErr != nil {
			fmt.Fprintln(stderr, policyErr.Error())
		} else {
			fmt.Fprintln(stderr, refusal)
		}
		result.Status = 1
		result.Records = nil
		return result
	}
	logError := loggers.Error
	if stages.logError != nil {
		logError = stages.logError
	}
	reportOpts := report.Options{Color: jsvalue.Truthy(cli.Color(result.Options)), JSON: cli.JSON(result.Options), CSV: cli.CSV(result.Options), Markdown: cli.Markdown(result.Options), Summary: cli.Summary(result.Options), Out: asString(cli.Out(result.Options)), Files: asString(cli.Files(result.Options)), CSVComponentPrefix: asString(cli.CSVComponentPrefix(result.Options))}
	callback := report.Callback{Renderer: report.Renderer{Style: state}, Sink: report.Sink{Cwd: inv.Cwd, Stdout: stdout, Stderr: stderr}, Options: reportOpts, Schema: result.Layout}
	selection.Deliver(selected, logError, func(pending error, rows *records.Set) {
		result.Pending = pending
		result.Records = rows
		if stages.callback != nil {
			stages.callback(pending, rows)
			return
		}
		if err := callback.Deliver(pending, rows); err != nil {
			fmt.Fprintln(stderr, err.Error())
			result.Status = 1
		}
	})
	return result
}
func captureEnvironment(entries []string) (map[string]string, []string) {
	env := map[string]string{}
	order := append([]string(nil), entries...)
	for _, e := range order {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			env[parts[0]] = parts[1]
		}
	}
	return env, order
}
func main() {
	cwd, _ := (localfs.OS{}).Getwd()
	home, _ := os.UserHomeDir()
	env, order := captureEnvironment(os.Environ())
	argv := append([]string{"node"}, os.Args...)
	inv := cli.Invocation{Argv: argv, Cwd: cwd, Home: home, Env: env, EnvOrder: order, PID: os.Getpid(), StdoutTTY: isTTY(os.Stdout.Fd()), StderrTTY: isTTY(os.Stderr.Fd())}
	r := run(inv, os.Stdout, os.Stderr)
	os.Exit(r.Status)
}
