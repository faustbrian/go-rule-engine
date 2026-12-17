# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected module's docs.
2. Run the standalone Go baseline below.
3. Preserve unrelated work and generated/corpus provenance.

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

Do not add machine-specific paths, bypass flags, broad mutation exclusions, or
aggregate quality metrics that hide a failing package.

## Verification

Use the declared Go 1.27.2 producer; module minima remain Go 1.27.0. From the
affected module directory, test without sibling checkouts or the repository
workspace:

```bash
GOWORK=off go test ./...
```

All modules declare no services or test/build tags. This command runs
deterministic fuzz seeds and saved corpus regressions, not active exploration.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race`, the
glippy lint configured in `.glippy.toml`, govulncheck and gosec. Tool versions
are pinned in `tools/go.mod`, so the Go toolchain is the only prerequisite.
Run one step with `scripts/check.sh test` (or `vet`, `lint`, `vuln`, `gosec`).
`API_BASE=<commit> scripts/check.sh api` fails on incompatible API changes
since that commit; CI runs it against the pull request's base.

The root and adapter modules' tests run with `-race`; the
`benchmarks/competitors` harness runs without it and is excluded from the API
check, as before. CI also runs `verification/check-integrations.sh`,
`verification/check-docs.sh` and a 2s fuzz smoke for all nine fuzz targets in
the root and three adapters. For short active exploration choose one target:

```bash
GOMAXPROCS=2 GOWORK=off go test -run '^$' -fuzz '^FuzzParseJSON$' -fuzztime=2s -parallel=1 -timeout=2m .
```

glippy accepts the existing findings recorded in each module's `.glippy-baseline.json`; new
findings fail. Fix a finding, or suppress it inline with
`//glippy:ignore <rule> <reason>`. Regenerate the baseline after fixing
findings with:

```bash
GOWORK=off go tool -modfile=tools/go.mod glippy lint --config=.glippy.toml --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

Report unavailable or failing prerequisites; partial results are not release
evidence.

The defensive JSON marshal-error guard is retained: the private validated,
acyclic DTO has no known admitted-input failure witness. The historical
[exact-coverage run](https://github.com/faustbrian/go-rule-engine/actions/runs/37348864803)
failed at `serialization.go:104.3,105.1` on source
`c23532180913e0a7c646cfd080ba6599a4f035df`; that failure is not a passing
result.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
