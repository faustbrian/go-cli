# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's docs.
2. Run the affected package's deterministic tests as described below.
3. Identify dependants among this repository's modules (`.`, `benchmarks`).
4. Preserve unrelated work and generated/corpus provenance.

## Changes

Keep commits focused and conventional. Update every affected changelog with
the behavior and migration impact. Public API changes require compatibility
evidence and documentation. Specification behavior requires a decision record,
fixture coverage, and interoperability evidence.

New direct dependencies and dependency updates must follow the
[dependency governance policy](AGENTS.md#dependencies-and-supply-chain). Package-local
update bots are forbidden; the root policy owns every module and action update.

Specification-backed changes must follow the
[specification governance contract](AGENTS.md#design), update
the affected stable decision entries, and complete the Specification Decisions
section of the pull request template. An unresolved interpretation or stale
source pin is release-blocking; peer behavior cannot silently select policy.

Mutation testing is optional and local, not a required PR status.

Do not add machine-specific paths, bypass flags, or aggregate quality metrics
that hide a failing package.

## Verification

Use Go 1.27.3 for verification; the module/API minimum remains Go 1.27.0.
An isolated checkout needs no sibling repositories or coordination goal files.
Begin with deterministic tests and one active target when its argv boundary
changes, using a disposable cache for each bounded session:

```bash
(
  set -eu
  GOCACHE="$(mktemp -d)"
  export GOCACHE
  trap 'rm -rf "${GOCACHE}"' EXIT
  GOWORK=off go test ./...
  GOWORK=off go test . -run '^$' -fuzz '^FuzzRunArgv$' -fuzztime=2s -timeout=2m
)
```

The deterministic command executes fuzz seeds/corpus, not active fuzzing.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race` (the
root module; the `benchmarks` module runs without `-race`), the glippy lint
configured in `.glippy.toml`, govulncheck and gosec, for both modules. Tool
versions are pinned in `tools/go.mod`, so the Go toolchain is the only
prerequisite. Run one step with `scripts/check.sh test` (or `vet`, `lint`,
`vuln`, `gosec`). `API_BASE=<commit> scripts/check.sh api` fails on
incompatible API changes in the root module since that commit; CI runs it
against the pull request's base. `TestPublicAPICompatibility` also compares
the public API with `api/public.txt`; refresh it after a reviewed change with
`UPDATE_API=1 go test . -run TestPublicAPICompatibility`.

CI also repeats the concurrency, parallel, completion and shutdown tests 20
times, runs `scripts/check-generated.sh` and a 2s fuzz smoke for each of the
nine fuzz targets (including `internal/engine`). Generated-documentation
checking runs the reference generator, detects drift, checks Bash and Zsh
completion syntax and rejects shell evaluation. Run the nested benchmarks
explicitly:

```bash
GOWORK=off go test . -run '^$' -bench Benchmark -benchmem -benchtime=100ms
GOWORK="$(pwd)/go.work" go test ./benchmarks/... -run '^$' -bench 'BenchmarkEquivalent(Cold|Repeated)Invocation$|BenchmarkParsingFloorFlag$' -benchmem -benchtime=100ms
```

Report unavailable or failing commands; these checks alone do not establish
release qualification.

glippy accepts the existing findings recorded in each module's
`.glippy-baseline.json`; new findings fail. Fix a finding, or suppress it
inline with `//glippy:ignore <rule> <reason>`. Regenerate a module's baseline
after fixing findings from its directory with:

```bash
GOWORK=off go tool -modfile="$(git rev-parse --show-toplevel)/tools/go.mod" glippy lint --config="$(git rev-parse --show-toplevel)/.glippy.toml" --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
