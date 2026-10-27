package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"golang.org/x/term"
	"theseus.local/licensechecker/internal/cli"
	"theseus.local/licensechecker/model"
)

func run() int {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	env := make(map[string]string)
	for _, item := range os.Environ() {
		k, v, ok := strings.Cut(item, "=")
		if ok {
			env[k] = v
		}
	}
	argv := append([]string{os.Args[0], "license-checker"}, os.Args[1:]...)
	ctx, cleanup := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cleanup()
	app := cli.NewProduction(model.Environment{CWD: cwd, Argv: argv, Env: env, Stdout: os.Stdout, Stderr: os.Stderr, StdoutTTY: term.IsTerminal(int(os.Stdout.Fd())), StderrTTY: term.IsTerminal(int(os.Stderr.Fd())), Clock: time.Now})
	return app.Run(ctx)
}

func main() { os.Exit(run()) }
