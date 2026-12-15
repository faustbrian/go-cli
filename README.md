# cli

[![CI](https://github.com/faustbrian/go-cli/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/faustbrian/go-cli/actions/workflows/ci.yml)
[![Documentation](https://img.shields.io/badge/docs-adoption_and_API-blue)](docs/index.md)
[![Go Reference](https://pkg.go.dev/badge/github.com/faustbrian/go-cli/v2.svg)](https://pkg.go.dev/github.com/faustbrian/go-cli/v2)
[![Release](https://img.shields.io/github/v/release/faustbrian/go-cli?sort=semver)](https://github.com/faustbrian/go-cli/releases)
[![Go](https://img.shields.io/badge/go-1.27.0-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`cli` is an explicit, typed Go command framework for developer tools,
distributable binaries, CI, containers, ECS tasks, migrations, imports,
backfills, diagnostics, and repair commands.

It provides immutable command trees, typed input, deterministic parsing,
lifecycle middleware, cancellation, stable errors and exits, human/JSON/quiet
output, generated help and references, shell completion, and an in-process test
harness. It deliberately does not provide a service container, reflection-based
discovery, global registration, configuration loading, prompts, logging, or
telemetry exporters.

For ecosystem-wide package selection, construction, ownership, and lifecycle
guidance, see the versioned [Golib ecosystem index](https://github.com/faustbrian/go-library-tools/blob/v1.8.4/docs/ecosystem/README.md)
and its [Tooling family guidance](https://github.com/faustbrian/go-library-tools/blob/v1.8.4/docs/ecosystem/design-language.md#package-families-and-selection).

The root module is stable at v2, follows Semantic Versioning, and requires Go
1.27.0 or newer. Releases use root `vX.Y.Z` tags. Security corrections are made
on the supported v2 line and are documented with migration guidance when they
tighten hostile-input behavior; v1 is no longer maintained.

## Adoption entry points

The root module is `github.com/faustbrian/go-cli/v2` (stable).
It requires Go 1.27.0; build with Go 1.27.3 or newer, which fixes GO-2026-6809
in `crypto/x509`. Pin the `v2.1.0` root tag with
`go get github.com/faustbrian/go-cli/v2@v2.1.0`; see
[migrating from v1](docs/migrations.md#go-cli-v1-to-v2).
Install only the modules your application imports; nested module status and
migration boundaries remain documented separately.

Start with the [documentation map](docs/index.md) for package selection,
examples, operational constraints, and contributor references.

## Install

```sh
go get github.com/faustbrian/go-cli/v2@v2
```

## Package map

| Package | Use it for |
| --- | --- |
| [`github.com/faustbrian/go-cli/v2`](https://pkg.go.dev/github.com/faustbrian/go-cli/v2) | Defining typed command graphs, compiling immutable applications, and running caller-bounded invocations. |
| [`github.com/faustbrian/go-cli/v2/clitest`](https://pkg.go.dev/github.com/faustbrian/go-cli/v2/clitest) | Exercising compiled commands in tests with invocation-local arguments, context, and streams. |

The commands under `cmd/` and packages under `internal/` are repository tools,
not consumer APIs. The `benchmarks` module is an engineering-only harness.
Go 1.27.0 or newer is required.

## Minimal command

```go
package main

import (
	"context"
	"os"

	cli "github.com/faustbrian/go-cli/v2"
)

func run(ctx context.Context, argv []string) int {
	name := cli.StringArgument("name").Description("person to greet")
	root := cli.NewCommand(
		"hello",
		cli.WithArguments(name),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().SetData("Hello, " + name.Get(invocation.Input()) + "!")
		}),
	)
	application, err := cli.Compile(root)
	if err != nil {
		return 70
	}
	result := application.Run(ctx, cli.Request{
		Args: argv, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
	})

	return result.ExitCode
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}
```

Service processes that deliberately do not publish shell completion may call
`RunCommand` instead. It preserves normal command, help, version, typed input,
lifecycle, output, and exit behavior while treating the hidden completion
protocol as an ordinary command token.

One-binary services that need only direct commands, command-local typed
options, help, version, stable errors, and bounded output can use
`CompileCommandSet`. This avoids linking argument, nested-command,
lifecycle-hook, completion, and reference-generation machinery that the
process does not expose:

```go
application, err := cli.CompileCommandSet(cli.CommandSet{
	Name:    "postal",
	Version: "1.2.3",
	Commands: []cli.CommandSpec{{
		Name:    "serve",
		Summary: "serve Postal requests",
		Handler: serve,
	}},
})
```

`CommandSpec.Options` uses the same typed option bindings and parser contract
as `Command`, while deliberately excluding persistent options and option
groups from the bounded service-process surface.

`os.Exit` stays in `main`, directly or through the opt-in `cli.Exit`, with
`cli.NotifyContext` for SIGINT/SIGTERM cancellation; handlers and library code
return errors. Dependencies
are ordinary constructor parameters or captured closures:

```go
func NewRepairCommand(repository *Repository) *cli.Command {
	return cli.NewCommand("repair", cli.WithHandler(
		func(ctx context.Context, invocation cli.Invocation) error {
			return repository.Repair(ctx)
		},
	))
}
```

## Typed input

Arguments and options use typed bindings rather than string keys. The parser
preserves omitted, defaulted, and explicit values; custom domain types use
`TypedOption` or `TypedArgument`. See [parsing](docs/parsing.md).

## Execution modes

Set `Request.Output.Mode` to `OutputHuman`, `OutputJSON`, or `OutputQuiet`.
JSON writes one deterministic `go-cli/v1` success or error envelope to stdout.
Human and quiet errors go to stderr. `Request.NonInteractive` prevents commands
declared with `InteractionRequired` from reaching side effects.

## Help, completion, and references

Help, Markdown references, manifests, and Bash, Zsh, Fish, and PowerShell
completion are generated as data without editing shell configuration. See
[generation](docs/generation.md).

## Testing

The `clitest` harness runs commands without mutating process-global state. See
the [executable harness example](clitest/example_test.go) and
[commands](docs/commands.md).

## Development

`make check` and `make ci` use the published tool pinned in `.golib.yaml` for
bounded verification, including a targeted concurrent-shutdown/graceful-close
race. No services or test tags are declared. Base-free checks run fuzz seeds;
changed-source CI selects active smoke. `make check-full` retains all explicit
campaigns, reference generation and shell-completion checks. See
[contributor verification](CONTRIBUTING.md#verification) for isolated tests,
tool installation and release rehearsal. The producer is Go 1.27.3; module
and API minima remain Go 1.27.0.

## Documentation

Use the [documentation index](docs/README.md) for architecture, parsing,
output, integrations, operations, security, migration, compatibility, support,
and release guidance.

## Security note

Command-line secrets can be visible in process listings, shell history, CI
metadata, and orchestration APIs. Mark secret bindings with `Secret()` for
framework redaction, but prefer stdin, files with application-owned policy, or
an explicit secret provider. See [the security guide](docs/security.md).

## Why explicit commands?

Commands stay visible in the application composition root without global
registration, reflection-driven discovery, hidden injection, or background
goroutines.
Licensed under the [MIT License](LICENSE).
