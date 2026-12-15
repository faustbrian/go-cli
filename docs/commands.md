# Commands and typed input

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Operations and deployment recipes](operations.md)

Commands have stable names, aliases, summaries, descriptions, examples,
documentation links, hidden and experimental status, deprecation messages, and
replacement paths. Child order is registration order. Compiled metadata returns
copies and remains safe for concurrent help, manifest, and completion reads.
The aggregate byte size of names, aliases, descriptions, examples, links,
argument metadata, and option metadata is bounded by
`Limits.MaximumMetadataBytes` before the graph is published.

Arguments may be required, optional, repeated, or remainder. A required
argument cannot follow an optional argument, and repeated or remainder
arguments must be final. A command with positional arguments cannot also own
subcommands; split that grammar into explicit child commands instead. Built-in
argument types cover string, signed and unsigned 64-bit integers, float64,
duration, time, and enums. Repeated and remainder strings use
`StringsArgument`. Enums require a unique, control-safe allowed set; enum
defaults must belong to that set. Allowed values are available through option
metadata and generated manifests.

Options cover bool, string, signed and unsigned 64-bit integers, float64,
duration, time, enums, repeated strings, and key/value maps. They support long
names, ASCII shorthands, persistent inheritance, typed defaults, required
values, mutual exclusion, and jointly required groups. Compile rejects group
combinations that required or defaulted values make unsatisfiable. Descendants
cannot shadow inherited long or short names.

`Get` returns the typed value. `State` reports `ValueOmitted`, `ValueDefaulted`,
or `ValueExplicit`. An explicit empty string, false, or zero remains explicit.
Scalar options use the last repeated occurrence; string-slice options append in
argv order; key/value options use the last value for a repeated key.

Use `TypedArgument` and `TypedOption` for a domain type. Parsers receive one
exact token and return a value or error. Nil parsers fail compilation. Generic
bindings preserve typed handler access without reflection or string maps.
Exact built-in `[]string` and `map[string]string` values are copied on default
storage/resolution and `Get`; arbitrary custom values are not deep-cloned and
can alias application state or later invocations. Remainder consumes final
positionals; use `--` to stop option parsing, and a slice binding to collect all
tokens rather than a scalar parser’s last token.

Custom value-type names must be non-empty, valid, control-free metadata. Time
layouts must also be non-empty and control-free and are published through
option metadata, manifests, and Markdown.

Every command declares `InteractionOptional`, `InteractionRequired`, or
`InteractionForbidden`; zero-value declarations are optional. A required
command fails before validation and side effects when `Request.NonInteractive`
is true. `prompts` can inspect `Invocation.Interactive` before prompting.

Secret bindings use `Secret()`. Their values and conversion causes do not enter
framework errors, metadata defaults, completion, telemetry-facing middleware,
or generated references. Dynamic completion on a secret binding is rejected.

## Examples

Each block below is an executable Example in `example_test.go`; `go test`
compiles every block and checks the printed output where one is declared.
The `run` helper they share prints stdout, stderr and the exit status:

```go
func run(application *cli.Application, args ...string) {
	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	result := application.Run(context.Background(), cli.Request{
		Args: args, Stdout: stdout, Stderr: stderr,
	})
	fmt.Print(stdout.String(), stderr.String())
	fmt.Println("exit", result.ExitCode)
}
```

### Typed options with defaults and required values

`IntOption(...).Default(3)` reports `ValueDefaulted` until argv sets it, and
`Required()` turns an omitted option into a usage error with status 2.

```go
func ExampleWithOptions() {
	retries := cli.IntOption("retries").Default(3).Description("attempts before giving up")
	region := cli.StringOption("region").Short('r').Required()
	application, err := cli.Compile(cli.NewCommand(
		"deploy",
		cli.WithOptions(retries, region),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			input := invocation.Input()
			return invocation.Output().SetData(fmt.Sprintf(
				"region=%s retries=%d (%v)",
				region.Get(input), retries.Get(input), retries.State(input) == cli.ValueDefaulted,
			))
		}),
	))
	if err != nil {
		panic(err)
	}
	run(application, "--region", "eu")
	run(application, "-r", "us", "--retries=5")
	run(application)
	// Output:
	// region=eu retries=3 (true)
	// exit 0
	// region=us retries=5 (false)
	// exit 0
	// Error: required option --region is missing
	// exit 2
}
```

### Multiple arguments

A required argument followed by a repeated `StringsArgument` collects every
remaining positional token. A missing required argument is a usage error.

```go
func Example_arguments() {
	source := cli.StringArgument("source")
	targets := cli.StringsArgument("targets")
	application, err := cli.Compile(cli.NewCommand(
		"copy",
		cli.WithArguments(source, targets),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			input := invocation.Input()
			return invocation.Output().SetData(fmt.Sprintf(
				"%s -> %s", source.Get(input), strings.Join(targets.Get(input), ", "),
			))
		}),
	))
	if err != nil {
		panic(err)
	}
	run(application, "a.txt", "b.txt", "c.txt")
	run(application)
	// Output:
	// a.txt -> b.txt, c.txt
	// exit 0
	// Error: missing required argument source
	// exit 2
}
```

### Subcommands

Groups are ordinary commands without handlers. Unknown children are usage
errors, so a typo never falls through to a parent handler.

```go
func Example_subcommands() {
	name := cli.StringArgument("name")
	add := cli.NewCommand(
		"add",
		cli.WithSummary("add a user"),
		cli.WithArguments(name),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().Info("added " + name.Get(invocation.Input()))
		}),
	)
	application, err := cli.Compile(cli.NewCommand(
		"admin",
		cli.WithSubcommands(cli.NewCommand("user", cli.WithSubcommands(add))),
	))
	if err != nil {
		panic(err)
	}
	run(application, "user", "add", "ada")
	run(application, "user", "remove", "ada")
	// Output:
	// added ada
	// exit 0
	// Error: unknown command "remove"
	// exit 2
}
```

### Validation

Validations run after typed conversion and before lifecycle hooks or the
handler. Their errors are classified as `ErrorKindValidation` with status 1.

```go
func Example_validation() {
	from := cli.IntOption("from").Default(1)
	to := cli.IntOption("to").Required()
	application, err := cli.Compile(cli.NewCommand(
		"range",
		cli.WithOptions(from, to),
		cli.WithValidation(func(_ context.Context, input cli.Input) error {
			if to.Get(input) < from.Get(input) {
				return errors.New("--to must not be before --from")
			}
			return nil
		}),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			input := invocation.Input()
			return invocation.Output().SetData(to.Get(input) - from.Get(input) + 1)
		}),
	))
	if err != nil {
		panic(err)
	}
	run(application, "--to", "3")
	run(application, "--from", "5", "--to", "3")
	// Output:
	// 3
	// exit 0
	// Error: command validation failed: --to must not be before --from
	// exit 1
}
```

### Exit codes

`Result.ExitCode` follows the default policy unless `WithExitCodePolicy`
overrides individual statuses; omitted fields keep their defaults.

```go
func ExampleWithExitCodePolicy() {
	fail := cli.BoolOption("fail")
	application, err := cli.Compile(
		cli.NewCommand(
			"sync",
			cli.WithOptions(fail),
			cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
				if fail.Get(invocation.Input()) {
					return errors.New("upstream unavailable")
				}
				return nil
			}),
		),
		cli.WithExitCodePolicy(cli.ExitCodePolicy{Command: 3}),
	)
	if err != nil {
		panic(err)
	}
	run(application)
	run(application, "--fail")
	run(application, "--unknown")
	// Output:
	// exit 0
	// Error: command execution failed: upstream unavailable
	// exit 3
	// Error: invalid command invocation: unknown option
	// exit 2
}
```

### Warnings and success lines

`Warn` and `Success` write status lines to stderr in human mode. JSON mode
carries warnings in the envelope's `warnings` array and drops success lines,
as it drops `Info`. Quiet mode keeps warnings on stderr.

```go
func ExampleOutput_Warn() {
	application, err := cli.Compile(cli.NewCommand(
		"migrate",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			output := invocation.Output()
			if err := output.Warn("3 rows skipped"); err != nil {
				return err
			}
			if err := output.Success("migration applied"); err != nil {
				return err
			}
			return output.SetData("12 rows applied")
		}),
	))
	if err != nil {
		panic(err)
	}
	for _, mode := range []cli.OutputMode{cli.OutputHuman, cli.OutputJSON} {
		stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
		application.Run(context.Background(), cli.Request{
			Stdout: stdout, Stderr: stderr, Output: cli.OutputPolicy{Mode: mode},
		})
		fmt.Printf("stdout: %sstderr: %q\n", stdout.String(), stderr.String())
	}
	// Output:
	// stdout: 12 rows applied
	// stderr: "Warning: 3 rows skipped\nSuccess: migration applied\n"
	// stdout: {"schema":"go-cli/v1","ok":true,"data":"12 rows applied","warnings":["3 rows skipped"]}
	// stderr: ""
}
```

### Process boundary

`NotifyContext` and `Exit` are opt-in helpers for `main`. The context is
canceled on the first SIGINT or SIGTERM, so `Run` returns status 130, and `Exit`
ends the process with `Result.ExitCode`. Call `stop` before `Exit`, because
`os.Exit` skips deferred calls. Use `ShutdownController` for
graceful-then-forced shutdown.

```go
func ExampleExit() {
	application, err := cli.Compile(cli.NewCommand(
		"worker",
		cli.WithHandler(func(ctx context.Context, _ cli.Invocation) error {
			<-ctx.Done() // SIGINT or SIGTERM cancels the context.
			return ctx.Err()
		}),
	))
	if err != nil {
		cli.Exit(cli.Result{ExitCode: 70})
	}
	ctx, stop := cli.NotifyContext(context.Background())
	result := application.Run(ctx, cli.Request{
		Args: os.Args[1:], Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
	})
	stop()
	cli.Exit(result) // 130 after a signal; Exit skips deferred calls.
}
```
