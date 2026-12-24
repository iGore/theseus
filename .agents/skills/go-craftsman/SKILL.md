---
name: go-craftsman
description: >
  Go implementation patterns, naming conventions and efficiency guidelines.
  Load only when a task needs a Go idiom the Builder prompt does not cover;
  not needed for routine tasks.
---

# Go Craftsman

## Purpose

Ensure that every Go file produced by the Builder is idiomatic, efficient,
and maintainable — not a syntactic translation from the source ecosystem
but a proper Go reimplementation grounded in Go conventions.

## When to use

- Implementing any task from TASKS.md that produces Go source files
- Reviewing generated code before marking a task complete in TASKS.md
- Deciding between equivalent implementation approaches

## Naming Conventions

- Package names: short, lowercase, no underscores (`scanner`, not `license_scanner`)
- Exported names: clear and self-documenting without the package prefix
  (`scanner.Detect`, not `scanner.ScannerDetect`)
- Unexported names: short but clear within the package context
- Receiver names: one or two letters matching the type (`s` for `Scanner`)
- Error variables: `ErrXxx` for sentinel errors
- Interface names: `-er` suffix for single-method interfaces (`Resolver`, `Detector`)

## Idiomatic Patterns

### Error handling
```go
// Do this
result, err := scan(path)
if err != nil {
    return fmt.Errorf("scan %s: %w", path, err)
}

// Not this
result, _ := scan(path)
```

### Early return over nesting
```go
// Do this
if err != nil {
    return err
}
// continue happy path

// Not this
if err == nil {
    // deeply nested happy path
}
```

### Defer for cleanup
```go
f, err := os.Open(path)
if err != nil {
    return err
}
defer f.Close()
```

### Table-driven tests
```go
tests := []struct {
    name  string
    input string
    want  string
}{
    {"mit", "MIT", "MIT"},
    {"unknown", "", "UNKNOWN"},
}
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        got := normalize(tt.input)
        assert.Equal(t, tt.want, got)
    })
}
```

## Test-first, bottom-up

- Build one function per task. Write its test first from the task's `Test:` cases and the function right after it, in the same edit; then run `go test ./...` once and fix until it passes.
- Start with functions that call nothing else in the target; a function is written only after everything it calls exists and is tested.
- Rebuild the source test cases (`TC-...` in SPEC.md) as Go tests with the same inputs and expected values.
- Never edit the expected value of an existing test to make it pass.
- Stand-ins (fake, stub, empty implementations) live in `_test.go` files only; `main` selects production implementations.

## Output fidelity

- Output order is data. Hold records and their fields in slices or structs in the order the specification gives; never range over a `map` or JSON-encode a `map` for user-visible output.
- Compare complete output in tests: the whole stdout, stderr and exit code of a fixture run, not single substrings.
- A line carries no characters the specification does not show; trim nothing and pad nothing on your own, and check line ends in the comparison.
- Format every value at the boundary to output in the form the specification gives; a raw input structure never reaches output through default formatting.
- Only messages the specification states reach stdout or stderr. Translate internal errors to the specified message and exit code at the entry point.

## Efficiency Guidelines

- Preallocate slices when length is known: `make([]T, 0, n)`
- Use `strings.Builder` for string concatenation in loops
- Prefer `[]byte` over `string` for I/O-heavy code paths
- Use `bufio.Scanner` or `bufio.Reader` for line-by-line file reading
- Avoid unnecessary allocations in hot paths; profile before optimizing

## CLI-Specific Patterns

- Use `os.Exit` only in `main()`; return errors from all other functions
- Exit codes, stdout/stderr routing, and validation order follow SPEC.md; the source tool's behavior wins over Go convention
- Where SPEC.md is silent: errors to `os.Stderr`, results to `os.Stdout`,
  `0` success, `1` usage error, `2` runtime error

## Completeness Check Before Marking Done

Before checking off a task in TASKS.md, verify:

- [ ] Error from every function call is checked and wrapped with context
- [ ] No global mutable state introduced without explicit justification
- [ ] Test file exists alongside every new package file
- [ ] Exported types and functions have doc comments
- [ ] The test was written before the function and covers every case in the task's `Test:` note
- [ ] Code compiles and all tests pass, including earlier tasks (`go test ./...`; `go build ./...` once at the end of the use case)
- [ ] For a wiring task: the built executable reproduces the worked example from SPEC.md
- [ ] No linter warnings (`go vet ./...`)

## Guardrails

- Do not transliterate source language patterns into Go — reimpliment idiomatically
- Do not skip error handling to keep code shorter
- Do not add dependencies not listed in ARCHITECTURE.md without flagging it as a blocker
- Do not mark a task complete if the corresponding acceptance scenario from SPEC.md
  is not demonstrably satisfied
