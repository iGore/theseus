package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"theseus/license-checker/internal/delivery"
	"theseus/license-checker/internal/diag"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
	"theseus/license-checker/internal/policy"
	"theseus/license-checker/internal/records"
	"theseus/license-checker/internal/selection"
)

func resolveGraph(ctx context.Context, options *jsvalue.Object, stages licenseStages, loggers ...npmgraph.Logger) (npmgraph.Result, error) {
	start, _ := options.Get("start")
	if err := npmgraph.ValidateStart(start); err != nil {
		return npmgraph.Result{}, err
	}
	direct, _ := options.Get("direct")
	production, _ := options.Get("production")
	development, _ := options.Get("development")
	prod, dev := jsvalue.Truthy(production), jsvalue.Truthy(development)
	var logger npmgraph.Logger
	if len(loggers) > 0 {
		logger = loggers[0]
	}
	return npmgraph.NewResolver(stages.GraphFS, stages.Scheduler, stages.Engine, logger).Resolve(ctx, npmgraph.ResolveOptions{
		Start: start.Data.(string), Depth: direct, Dev: !prod && !dev, Production: prod, Development: dev,
	})
}

type extractionFailure struct{ cause error }

func (e *extractionFailure) Error() string { return e.cause.Error() }
func (e *extractionFailure) Unwrap() error { return e.cause }

func formatExtractionError(err error) string {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		if errors.Is(err, syscall.EACCES) {
			return fmt.Sprintf("Error: EACCES: permission denied, %s '%s'\n", pathErr.Op, pathErr.Path)
		}
		if errors.Is(err, syscall.ENOTDIR) {
			return fmt.Sprintf("Error: ENOTDIR: not a directory, scandir '%s'\n", pathErr.Path)
		}
		return pathErr.Error() + "\n"
	}
	var extraction *extractionFailure
	if errors.As(err, &extraction) {
		return extraction.cause.Error() + "\n"
	}
	return err.Error() + "\n"
}

func scanInstalled(ctx context.Context, options *jsvalue.Object, project records.ProjectOptions, stages licenseStages, logger npmgraph.Logger) ([]records.Record, error, error) {
	result, err := resolveGraph(ctx, options, stages, logger)
	if err != nil {
		return nil, nil, err
	}
	if relative, _ := options.Get("relativeLicensePath"); jsvalue.Truthy(relative) && result.Root != nil {
		project.BasePath = result.Root.Path
	}
	format := jsvalue.Undefined
	if project.HasCustomFormat {
		format = project.CustomFormatValue
	} else if project.CustomFormat != nil {
		format = jsvalue.NewValue(project.CustomFormat)
	}
	unknown, _ := options.Get("unknown")
	table, err := extractRecords(result.Root, records.Options{Format: format, BasePath: project.BasePath, CSV: project.CSV, Unknown: jsvalue.Truthy(unknown), Production: project.Production, Development: project.Development}, stages)
	if err != nil {
		return nil, nil, &extractionFailure{cause: err}
	}
	selected, err := selectRecords(table, result.CallbackErr, options, stages)
	if err != nil {
		return nil, nil, err
	}
	return selected.Table.Records, selected.CallbackErr, nil
}

func runNormal(options *jsvalue.Object, stdout, stderr io.Writer) int {
	return runNormalWithStages(options, stdout, stderr, newLicenseStages)
}
func runNormalWithStages(options *jsvalue.Object, stdout, stderr io.Writer, factory func() licenseStages) int {
	start, _ := options.Get("start")
	scanPath := jsvalue.ToString(start)
	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		return 1
	}
	stderrTTY := false
	if f, ok := stderr.(*os.File); ok {
		stderrTTY = isTTY(f.Fd())
	}
	logger := diag.NewNamespacesOrdered(os.Environ(), diag.NewConsole(stdout, stderr, diag.Profile{}), stderrTTY)
	logger.Scan(scanPath)
	project := records.ProjectOptions{}
	project.CustomFormatValue, project.HasCustomFormat = loadFormat(options, os.ReadFile)
	prepared, err := preparePolicy(options)
	if err != nil {
		var typeErr *policy.TypeError
		if errors.As(err, &typeErr) {
			_, _ = io.WriteString(stderr, "TypeError: "+typeErr.Message+"\n")
		}
		return 1
	}
	stages := factory()
	project.Classifier = stages.Classifier
	project.Candidates = stages.Candidates
	if relative, _ := options.Get("relativeLicensePath"); jsvalue.Truthy(relative) {
		project.BasePath = scanPath
	}
	if csv, _ := options.Get("csv"); jsvalue.Truthy(csv) {
		project.CSV = true
	}
	production, _ := options.Get("production")
	development, _ := options.Get("development")
	project.Production, project.Development = jsvalue.Truthy(production), jsvalue.Truthy(development)
	selected, callbackErr, err := scanInstalled(context.Background(), options, project, stages, logger)
	if err != nil {
		var extractErr *extractionFailure
		if err.Error() == "Invalid argument. Expected non-empty string." {
			_, _ = io.WriteString(stderr, "Error: Invalid argument. Expected non-empty string.\n")
		} else if errors.As(err, &extractErr) || strings.HasPrefix(err.Error(), "TypeError") {
			_, _ = io.WriteString(stderr, formatExtractionError(err))
		}
		return 1
	}
	outcome, rejection, err := enforcePolicy(selection.Outcome{Table: &records.Table{Records: selected}, CallbackErr: callbackErr}, prepared)
	if err != nil {
		var typeErr *policy.TypeError
		if errors.As(err, &typeErr) {
			_, _ = io.WriteString(stderr, "TypeError: "+typeErr.Message+"\n")
		}
		return 1
	}
	if rejection != nil {
		_, _ = io.WriteString(stderr, rejection.Diagnostic)
		return rejection.Status
	}
	var table *records.Table
	policy.CompletePolicy(outcome, logger.Error, func(err error, selectedTable *records.Table) {
		callbackErr, table = err, selectedTable
	})
	sink := delivery.New(delivery.OSSinkFS{}, stdout, stderr, stages.Styler, cwd)
	table = prepareDelivery(sink, callbackErr, table, options)
	format := jsvalue.Undefined
	if project.HasCustomFormat {
		format = project.CustomFormatValue
	} else if project.CustomFormat != nil {
		format = jsvalue.NewValue(project.CustomFormat)
	}
	text, err := renderReport(table, options, format)
	if err != nil {
		if strings.HasPrefix(err.Error(), "TypeError: ") {
			_, _ = io.WriteString(stderr, err.Error()+"\n")
		}
		return 1
	}
	if err := deliverReport(sink, table, text, options); err != nil {
		_, _ = io.WriteString(stderr, delivery.FormatSinkError(err)+"\n")
		return 1
	}
	return 0
}

func prepareDelivery(sink *delivery.Delivery, callbackErr error, table *records.Table, options *jsvalue.Object) *records.Table {
	get := func(key string) jsvalue.Value { v, _ := options.Get(key); return v }
	return sink.Prepare(callbackErr, table, get("color"), get("out"), get("csv"), get("json"), get("markdown"))
}

func deliverReport(sink *delivery.Delivery, table *records.Table, text string, options *jsvalue.Object) error {
	files, _ := options.Get("files")
	out, _ := options.Get("out")
	return sink.Deliver(table, text, files, out)
}

func parseStart(args []string, cwd string) string {
	for i, arg := range args {
		if arg == "--start" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return cwd
}
