# Changelog

All notable changes to this project are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, plus repeated concurrency tests, the
  generated-documentation check and a fuzz smoke. The repository no longer
  depends on go-library-tools; `.golib.yaml`, `modules.json`, `packages.json`,
  the Makefiles, the cspell setup, the apidiff text baseline, the mutation
  guide's golib commands and the `.verification` evidence are removed.

## [2.1.0] - 2026-12-15

### Added

- Add `Output.Warn` and `Output.Success`. Human mode writes `Warning:` and
  `Success:` lines to stderr, also when the command fails. JSON envelopes
  carry warnings in a new optional `warnings` array; quiet mode keeps
  warnings on stderr. Status lines share the existing output record cap.
- Add the opt-in `NotifyContext` (SIGINT and SIGTERM cancellation) and `Exit`
  helpers for `main`. The library still never calls them itself.
- Add `clitest` substring assertions: `AssertStdoutContains`,
  `AssertStderrContains` and their `NotContains` negations.
- Document typed options, multiple arguments, subcommands, validation, exit
  codes and status lines in `docs/commands.md` with executable Examples,
  including `ExampleWithOptions`.

## [2.0.0] - 2026-10-22

### Removed

- Remove `CompileFlagCommand` and its native `flag.FlagSet` grammar. Commands
  use the single canonical parser.
- Remove the separate token parser for command sets whose commands declare no
  options; every command set now parses through the canonical engine.

### Changed

- Move the module to `github.com/faustbrian/go-cli/v2`.
- Command sets whose commands declare no options, and sets with no commands,
  now follow the canonical grammar: `--` ends option parsing, stray tokens
  after a command are usage errors, and help is honoured after a stray
  argument. Error kinds and some exit codes change; see the v1 to v2 rules in
  `docs/migrations.md`.
- Former `CompileFlagCommand` commands parse through the canonical grammar.
  Single-dash long names, `--help=x` and `--h` (without an `h` option) are
  unknown options, options are parsed after positional arguments,
  `--version`, `__complete` and `__completeNoDesc` are answered, positional
  usage errors and malformed values report the command in `Result.Command`,
  the last value of a repeated scalar option wins, and negative numbers are
  positional arguments. `docs/migrations.md` lists the principal
  rules; `docs/parsing.md` defines the grammar.

### Security

- Pin the repository toolchain to Go 1.27.3, which fixes GO-2026-6809 in
  `crypto/x509`. Consumers choose their own toolchain.

## [1.2.0] - 2026-10-15

### Added

- Add `CompileFlagCommand` for flat service commands that need Go's native
  flag spelling, ordering and help behavior with shared typed configuration,
  bounded input, private diagnostics and lifecycle. Earlier malformed values
  cannot be hidden by later help or replacement flags. Normal command and
  command-set grammars are unchanged.

### Documentation

- Clarify borrowed callbacks/IO and custom value aliases, cooperative cleanup and
  middleware continuation limits, literal remainder parsing, output/completion
  bounds, shutdown ownership and actual generated schema identifiers.

## [1.1.2] - 2026-10-07

### Changed

- Refresh the distributed development TOML parser lock to smol-toml v1.9.0.
  The shared spelling tool retains its separately embedded dependency lock.
- Update the internal benchmark harness to urfave/cli v3.14.0 and the published
  go-cli v1.1.1, preserving the public CLI API and behavior.

## [1.1.1] - 2026-10-03

### Changed

- Refresh the internal benchmark harness dependencies and immutable competitor
  source pins, including urfave/cli v3.13.0 and Kong v1.16.1, while preserving
  the published CLI API and behavior.

### Documentation

- Identify the retained September benchmark comparison as historical evidence
  rather than a measurement of the updated dependency set.

## [1.1.0] - 2026-09-22

### Security

- Protect validation and lifecycle callback causes for commands with secret
  bindings, retaining `errors.Is` identity without exposing callback text or
  concrete causes through public error chains, including cancellation before
  command selection and completion-protocol writer failures for secret child
  commands. Preserve protected cancellation-cause identity for direct
  completion and protect preselection render failures.
- Bound informational and structured output before terminal or serialization
  expansion, and reject application-defined serialization callbacks whose
  allocation or execution cannot be constrained. Account for JSON HTML escape
  expansion and bound completion-provider candidate inspection independently
  of accepted results, with raw byte rejection before candidate sanitization
  and decisive output-size rejection before string traversal. Reject
  application-defined `IsZero` callbacks selected by `json:",omitzero"` before
  encoding. Bound the complete encoder-reachable type graph, struct metadata,
  and JSON-tag fallback names before the standard encoder builds its cache.

### Fixed

- Clarify that cleanup deadlines require cooperative hooks and do not preempt
  non-cooperative callbacks or leave timeout goroutines behind.

### Changed

- Compare CLI frameworks through one executable output contract with cold and
  repeated invocation measurements, and retain standard `flag` only as a
  non-equivalent parsing floor.
- Upgrade the checksum-verified CLI and immutable shared workflow to
  `go-library-tools` v1.4.0, enforce online specification validation in local
  CI, and retain the schema-v2 cohesion contract.
- Resolve the benchmark harness through the canonical public v1.0.0 archive,
  superseding its bootstrap-proxy checksum retention.
- Publish schema-v2 cohesion metadata for the CLI framework, command
  construction, lifecycle, output, and test-support entry points.
- Adopt the checksum-verified `go-library-tools` v1.3.0 CLI, expose the local
  `make cohesion` gate, and pin reusable-workflow cohesion enforcement to its
  final immutable revision.
- Retain the benchmark harness checksum for the content-identical root module
  archive supplied by the verified bootstrap proxy instead of the divergent
  public v1.0.0 archive.
- Bound architecture source checks to tracked and non-ignored repository Go
  files while excluding hosted tooling and verification artifacts, and retain
  the approved mutation reports through explicit replacement input identities.

### Documentation

- Publish the stable-v1, Go 1.27.0, root-tag, package-selection, support, and
  security contract with a linked executable `clitest` example.
- Correct standalone release guidance and source-archive construction for the
  root module.

- Document the internal, non-releasable benchmark harness, its shared
  observable contract, framework execution paths, historical evidence status,
  reproducible multi-sample method, and engineering-only navigation.
- Link consumers to the immutable v1.4.0 ecosystem index and Tooling family
  guidance.
- Link consumers to the immutable v1.3.0 Golib ecosystem index and Tooling
  package-family guidance, and align the README's minimum Go version with the
  module contract.
- Replace archived monorepo links and the dated implementation audit with
  package-owned documentation.

## [1.0.0] - 2026-08-25

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Link the package README to package-owned documentation.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-cli` identity while preserving its documented API and behavior.
- Delegate local mutation checks to the canonical exact-100 repository runner
  and remove the superseded package-local Gremlins configuration.
- Record PFlag as a direct dependency of the competitor benchmark harness and
  remove its redundant indirect declaration.
- Replace the internal Cobra/PFlag adapter with a dependency-free,
  invocation-local parser while preserving the documented argv contract and
  reducing service binary overhead.
- Add `RunCommand` for processes that need normal command, help, and version
  behavior without publishing the hidden shell-completion protocol.
- Add a bounded `CommandSet` compilation path for service processes that need
  direct commands, help, version, stable errors, and bounded output without
  linking unsupported generic CLI features.
- Allow bounded `CommandSet` children to parse command-local typed options
  without linking the complete generic command graph.
- Run the local competitor benchmark harness through the repository workspace
  so it can measure the unreleased canonical CLI module before initial tags.

### Fixed

- Bounded fuzz worker parallelism to prevent resource saturation from turning
  successful structured-output cases into harness deadline failures.
- Terminated generated Markdown with exactly one newline so checked-in command
  references remain byte-for-byte reproducible without trailing blank lines.
- Rejected Unicode bidi controls in command identities and stripped them from
  owned terminal output and public error messages.
- Returned a classified error instead of panicking when manifest generation is
  invoked on a nil application.
- Made repeated limit and exit-code compile options preserve independent
  earlier overrides.
- Enforced cancellation between lifecycle phases, retained cancellation
  causes, and prevented middleware from continuing an invocation twice.
- Applied dynamic completion providers to shorthand values and assigned long
  option values.
- Made registered digit shorthands reachable without changing negative-number
  parsing on sibling commands.
- Enforced the output byte limit across informational and data payloads and
  retained output-error classification through lifecycle callbacks.
- Rejected command nodes that combine positional arguments with subcommands,
  eliminating ambiguous dispatch grammars before execution.
- Prevented retained middleware continuations from running handlers after
  cleanup or after `Run` returns.
- Added command aliases to static completion and skipped oversized provider
  candidates without discarding later bounded results.
- Retained dynamic completion and protocol writer failures together instead of
  allowing output failure to erase the primary provider error.
- Bounded aggregate command, argument, and option metadata before immutable
  graph publication and generation.
- Rejected option-group combinations whose required or defaulted values make
  the declared constraints impossible to satisfy.
- Validated enum declarations and defaults, published allowed values, and
  included the root command's full contract in machine manifests.
- Completed Markdown references with arguments, status, aliases, examples,
  type constraints, and control-safe metadata.
- Replaced parser-engine diagnostics and causes at the internal boundary with
  stable framework-owned classifications and messages.
- Added idempotent shutdown-controller cleanup so successful process lifetimes
  release their derived cancellation context without waiting for a signal.
- Expanded fuzzing across lifecycle failure and cancellation, help and
  reference generation, JSON and terminal rendering, and adapter translation.
- Split comparative construction from dispatch, documented the asymmetric
  setup and output work in the matched fixture, and added broad, deep, maximum,
  failure, suggestion, conversion, output, and cancellation benchmarks.
- Completed enum values for separate, assigned, and attached option forms and
  arguments while redacting secret enum sets from every discovery surface.
- Added a built subprocess fixture proving JSON integrity, portable success and
  usage statuses, SIGTERM cancellation status, and signal cleanup at the only
  boundary where `os.Exit` is appropriate.
- Replaced eval-based upstream completion scripts with deterministic owned
  Bash, Zsh, Fish, and PowerShell templates that pass token arrays literally,
  preserve safe descriptions, and undergo native syntax and injection checks.
- Prevented direct handler writes from contaminating JSON stdout or stderr and
  quiet-mode stdout while retaining explicit human-mode streams.
- Validated custom value-type names and time layouts and published time formats
  through metadata, manifests, and Markdown references.

### Added

- Accept `version` as the command form of the framework-owned root version
  request for command-oriented service binaries.
- Established the module, supported Go range, and internal Cobra engine
  boundary.
- Recorded the initial parser-engine architecture decision and comparison
  evidence.
- Added explicit command construction, ordered immutable compiled metadata,
  aliases, lifecycle-facing metadata, typed argument and option bindings, and
  persistent option declarations.
- Added construction-time rejection for invalid names, command cycles, reused
  nodes, duplicate identities and options, inherited option shadowing, and
  ambiguous positional layouts.
- Added invocation-local parsing through an internal Cobra adapter with fresh
  parser state for every run, explicit caller context and IO, aliases,
  inherited options, combined boolean shorthands, interspersed options, and
  double-dash handling.
- Added typed boolean, string, integer, unsigned integer, floating-point,
  duration, time, enum, string-slice, and key/value options with explicit
  omitted, defaulted, and supplied value states.
- Added deterministic validation, middleware, pre-run, handler, post-run, and
  reverse-order bounded cleanup phases with stable failure classification and
  primary-plus-cleanup error composition.
- Added explicit optional, required, and forbidden interaction capabilities;
  required interaction now fails before lifecycle side effects when a request
  is non-interactive.
- Added typed signed integer, unsigned integer, floating-point, duration, time,
  and enum positional arguments, including negative numeric positional tokens
  without weakening unknown-option handling.
- Added malformed-value classification, secret-safe conversion causes, exact
  cancellation-cause retention, invalid UTF-8 rejection, and bounded argv
  count and cumulative size.
- Added bounded human, quiet, and versioned deterministic JSON output policies,
  terminal-control stripping for diagnostics, stable success and error
  envelopes, and strict stdout/stderr separation.
- Added output-failure classification for encoding errors, writer errors, and
  short writes without erasing an earlier command failure.
- Added deterministic nested plain-text help, Markdown command references, and
  versioned JSON command manifests with argument, local option, inherited
  option, alias, lifecycle metadata, and provenance.
- Added side-effect-free concurrent-safe Bash, Zsh, Fish, and PowerShell
  completion script generation through the internal engine boundary.
- Added successful typed help and version request results, with generated help
  and version content honoring human, quiet, and JSON output policies.
- Added stable unknown-command, unknown-option, and missing-option-value error
  classifications while reserving framework-owned help and version flags.
- Added required options, mutually exclusive option groups, jointly required
  option groups, explicit-empty satisfaction, and default-backed required
  values, all validated before lifecycle side effects.
- Added construction rejection for unregistered group members and reused typed
  argument or option bindings.
- Added the parallel-safe `clitest` harness for isolated argv, context, stdin,
  stdout, stderr, output policy, interaction policy, selected-command, error,
  and exit-status assertions without process-global mutation.
- Added configurable positive construction and argv limits with auditable
  defaults for command depth, command count, option and argument definitions,
  token count, and cumulative token bytes.
- Added a concurrency-safe graceful-then-forced shutdown controller that
  preserves caller context and cancellation causes while leaving operating
  system signal registration and restoration under application ownership.
- Exported explicit argument and option definition contracts and added generic
  custom scalar parsers so application-owned value types remain typed without
  exposing or extending Cobra types.
- Added bounded, cancellation-aware static and explicit dynamic completion
  candidates with safe metadata-only provider requests, deterministic
  deduplication, hostile-description sanitization, and secret-provider
  rejection.
- Added the hidden Cobra-compatible completion protocol boundary used by
  generated shell scripts; it never executes command handlers and always emits
  a bounded directive even when a provider fails.
- Added deterministic owned unknown-command suggestions with bounded candidate,
  token-length, and edit-distance work; hidden commands never appear.
- Added compiled public examples and consumer documentation for construction,
  typed input, parsing, lifecycle, output, errors, shutdown, completion,
  operations, integrations, migrations, security, performance, compatibility,
  troubleshooting, limitations, and release policy.
- Added retained fuzz seeds and smoke targets for arbitrary argv, hostile
  command graphs, typed conversion boundaries, and partial completion input.
- Added construction, dispatch, generation, allocation, and equivalent pinned
  Cobra, `urfave/cli`, Kong, and standard `flag` comparison benchmarks in a
  dependency-isolated nested module with reproducible raw evidence.
- Added configurable portable exit-code policies, width-bounded help, and
  explicit experimental, deprecation, and replacement help metadata.
- Added generated-artifact, dependency-boundary, API-compatibility,
  architecture, coverage, fuzz, mutation, benchmark, SBOM, and reproducible
  build gates behind documented local targets.
- Added minimum/current Go CI, CodeQL, dependency review, scheduled mutation,
  deterministic source archives, CycloneDX SBOMs, Sigstore signatures, and
  GitHub build provenance for tagged releases.
- Preserved custom caller cancellation causes before parsing and corrected
  single-digit negative positional handling after boolean flags.
- Established a 100% mutation-efficacy and 98.5% mutator-coverage release gate
  with explicit reviewed classifications for unexecuted constant mutations.

[Unreleased]: https://github.com/faustbrian/go-cli/compare/v2.1.0...HEAD
[2.1.0]: https://github.com/faustbrian/go-cli/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/faustbrian/go-cli/compare/v1.2.0...v2.0.0
[1.2.0]: https://github.com/faustbrian/go-cli/compare/v1.1.2...v1.2.0
[1.1.2]: https://github.com/faustbrian/go-cli/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/faustbrian/go-cli/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/faustbrian/go-cli/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/faustbrian/go-cli/releases/tag/v1.0.1
[1.0.0]: https://github.com/faustbrian/go-cli/releases/tag/v1.0.0
