# Output contract

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Operations and deployment recipes](operations.md)

`OutputHuman` emits buffered informational records and success data to stdout.
Errors go to stderr. `OutputQuiet` suppresses successful records without
changing execution and still writes errors to stderr. `OutputJSON` writes one
deterministic versioned envelope to stdout and leaves stderr empty.

`Output.Warn` and `Output.Success` record status lines in call order. Human
mode writes them to stderr as `Warning: <message>` and `Success: <message>`,
before any `Error:` line when the command fails. Quiet mode keeps warnings on
stderr and drops success lines. JSON mode puts warnings, in order, in a
`warnings` array on both success and error envelopes and drops success lines;
the field is omitted when there are none. Status lines share the
1000-record/1-MiB cap with `Info`.

Success envelope:

```json
{"schema":"go-cli/v1","ok":true,"data":{"status":"ok"},"warnings":["3 rows skipped"]}
```

Error envelope:

```json
{"schema":"go-cli/v1","ok":false,"error":{"kind":"usage","message":"..."}}
```

JSON contains no ANSI, animation, incidental logs, Go type names, stack traces,
or secret values. Go's JSON encoder provides deterministic map-key ordering.
Human diagnostics strip terminal controls and remain single-line. Structured
success data is snapshotted when `SetData` is called. The runtime walks and
bounds both the live data graph and encoder-reachable type graph before
serialization, including types behind nil containers and bounded struct names
and tags. Invalid JSON tag names use the standard encoder's field-name fallback.
Application-defined
`json.Marshaler`, `encoding.TextMarshaler`, `fmt.Stringer`, `fmt.Formatter`,
and `error` implementations are rejected because arbitrary in-process
serializer callbacks cannot be resource-bounded. Fields tagged with
`json:",omitzero"` also reject application-defined `IsZero` methods before the
standard encoder can invoke them. `json.RawMessage` and the built-in scalar
encodings remain supported; raw-message preflight accounts for the standard
encoder's HTML and line-separator escape expansion and rejects a decisive
raw-size overflow before scanning the message.

Output records, encoded data, completion-provider candidate inspection,
accepted completion results, and completion responses are bounded. A writer
error or short write becomes `ErrorKindOutput` and retains its cause unless
secret-aware protection withholds its concrete value. A render failure joins
but does not erase a preceding command or cleanup failure. The default
broken-pipe policy is therefore a non-zero output failure; applications may
translate it at their executable boundary if their Unix pipeline contract
requires silent success.

The core emits no color today. `NoColor` is an explicit stable policy field for
applications and future renderers; JSON never allows color. Width zero means
unknown width. Help avoids semantic truncation and uses line breaks when labels
do not fit its stable columns.

Direct handler streams are mode-aware. JSON mode replaces handler stdout and
stderr with `io.Discard`, guaranteeing one stdout envelope and empty stderr.
Quiet mode discards direct handler stdout while retaining explicit stderr.
Human mode exposes the caller-owned streams. Commands should use
`Invocation.Output` for portable buffered results and an explicit logging
backend for operational logs.
