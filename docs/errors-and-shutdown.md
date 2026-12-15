# Errors, exit codes, cancellation, and shutdown

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Operations and deployment recipes](operations.md)

`*cli.Error` exposes a stable `Kind`, retains safe causes, and supports
`errors.Is` and `errors.As`. Sentinel errors cover help, version, unknown
command, unknown option, missing and malformed values, usage, validation,
command, completion, cancellation, deadline, cleanup, output, and internal
framework failures.

Parser failures retain only an owned adapter cause with a stable normalized
message. Internal parser errors and mutable parser objects never enter the public error
chain. Application validation, handler, cleanup, and completion causes normally
remain available to `errors.Is` and `errors.As`. For commands with any secret
binding, callback failures retain `errors.Is` identity but withhold concrete
causes from `errors.As` so secret-bearing application errors cannot escape.
Before command selection completes, cancellation and render causes are
conservatively protected when any command in the compiled application declares
a secret binding. Direct completion retains protected cancellation-cause
identity under the same rule.

Default exit policy:

| Outcome | Status |
| --- | ---: |
| success, help, version | 0 |
| usage, unknown input, missing or malformed value | 2 |
| command, validation, cleanup, completion, output | 1 |
| deadline | 124 |
| cancellation | 130 |
| internal framework failure | 70 |

Statuses are within portable 0-255 process semantics and remain a SemVer
contract. Applications can pass `cli.WithExitCodePolicy` to `Compile` to
override any non-zero failure status; omitted fields retain these defaults and
configured values must remain between 1 and 255. `Application.Run` returns a
`Result`; it never exits the process.

Caller context reaches middleware and handlers. If a handler returns
`ctx.Err`, cancellation retains `context.Cause`. A more specific command error
returned while cancellation is also present remains the primary command error.

`ShutdownController` implements a testable graceful-then-forced policy without
calling `signal.Notify`, spawning a goroutine, or exiting. The executable owns a
signal channel, calls `Signal` for delivery, calls `signal.Stop` during cleanup,
selects on `Forced`, and decides whether forced termination calls `os.Exit`.
It must also defer `Close` so a successful process releases the controller's
derived context. `Close` is idempotent, does not report a forced signal, and
rejects later signal delivery. Tests call `Signal` directly and never deliver
real process signals.

For a `main` that needs only graceful cancellation, the opt-in
`cli.NotifyContext(ctx)` wraps `signal.NotifyContext` for SIGINT and SIGTERM:
the first signal cancels the context and `Run` returns status 130. As soon as
the context is done, the helper releases its signal registration, so a second
SIGINT or SIGTERM takes the default action and terminates a process whose
cleanup is stuck. A signal arriving in the brief window before that release is
absorbed, so a user may need to send it once more. `cli.Exit(result)` calls
`os.Exit(result.ExitCode)`. Call `stop` before `Exit`, because `os.Exit` skips
deferred calls. Nothing in the library calls either helper; the executable
decides to.

Cleanup runs synchronously with a deadline-bearing context derived through
`context.WithoutCancel`, so graceful cancellation does not skip release work.
Cleanup hooks must select on `ctx.Done()` or otherwise return promptly. Go
cannot safely preempt an arbitrary in-process callback; a hook that ignores its
context can keep `Run` blocked beyond the deadline. The runtime does not hide
that limitation behind an orphaned goroutine.
