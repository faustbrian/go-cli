# Intentional limitations

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Operations and deployment recipes](operations.md)

`cli` is not a dependency-injection container, application framework,
configuration loader, secret client, logging backend, telemetry exporter,
scheduler, queue, migration engine, importer, SSH client, daemon supervisor,
remote execution system, terminal form library, or full-screen TUI.

It does not reflect over structs or methods to discover commands, inject
controllers, bind models, or register package globals. It does not infer flags
from environment variables, read a working directory, split command strings,
expand shell syntax, open files, or call `os.Exit` unless `main` opts in
through `Exit`.

Interactive rendering belongs to `prompts`. Core remains useful with no TTY
and contains no prompt dependency. Rich tables, animation, progress bars, and
terminal forms remain outside core; small deterministic output envelopes are
the owned boundary.

The initial Cobra adapter was replaced before `v1.0.0` by an owned,
dependency-free parser. Internal parser state is invocation-local and is not a
consumer extension point. Applications requiring unsupported syntax should
propose an owned public semantic rather than accepting an external parser
object.

`CommandSet` deliberately supports only one root and direct executable
children with command-local typed options. Applications needing positional
arguments, persistent options, option groups, aliases, nested commands,
lifecycle hooks, completion, or generated references must use `Command` and
`Compile`.

JSON isolates handler stdout and stderr; quiet isolates stdout and retains
explicit stderr. The framework cannot redact human-mode application direct IO,
logs or telemetry attributes,
panic values, application globals, or secrets exposed by the operating system.
Applications must honor binding metadata and the security guide at those
boundaries. `Output.SetData` rejects custom serialization methods; applications
that require them must serialize into a bounded built-in value before calling
the framework. Application success data and `Info` records are not automatically
redacted merely because a command declares a secret binding.
