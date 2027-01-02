# Changelog

All notable changes to this project are documented here. The format follows
Keep a Changelog and semantic versioning.

## Unreleased

## 2.3.0 - 2027-01-01

### Added

- `DistinctScalars` checks membership duplicates with `Value.Equal` semantics
  without changing decimal spellings or input order.

- `Context.Replace` and `Context.ReplaceWithLimits` create immutable snapshots
  from existing paths. Replacements carry their own provenance. Unknown and
  repeated paths fail without changing the original context.

### Documentation

- Clarify source contracts for borrowed extensions, cooperative cancellation,
  partial results, construction-only fact/path budgets, terminal diagnostics,
  cache identity and JSON AST validation. Document existing UnixNano time
  ordering limits without changing evaluation or persisted representations.

- Document published root v2.0.0 and math v2.0.0, measurement v3.0.0 and
  temporal v2.0.0 adapters, with coordinated migration and installation guidance.
  Earlier preparation entries below record their state before publication.

### Security

- Update the development-only documentation parser `smol-toml` to 1.9.0
  for GHSA-r4xh-jqrq-34v2. The root Go runtime has no external dependencies.

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff. The repository no longer depends on
  go-library-tools; `.golib.yaml`, `modules.json`, `packages.json`, the
  Makefile, the cspell setup and the `.verification` evidence are removed.
- Resume the adapter successor-major and competitor migrations against the
  published root v2.0.0 dependency. Adapter tags remain pending; historical
  root-v1-compatible adapter releases and persisted encodings are unchanged.

- Prepare root v2: cache reuse requires complete compiler-limit equality,
  canonicalization uses the compiler registry, and one bounded operation
  context covers cache compilation and resolver evaluation. Caller deadlines
  and cancellation remain authoritative. Public canonical helpers retain
  their background-context API.
- Prepare math adapter v2, measurement adapter v3, and temporal adapter v2
  for root v2 nominal types; algorithms and published domain dependencies
  remain unchanged. None of these four module versions had been published
  when this preparation was recorded; actual availability follows public tags.
- Order delivery root first: retain published adapter and competitor sources
  on root v1 until root v2 is public, then resume the retained successor-major
  migrations. No pending adapter release is declared completed by this batch.

### Changed

- Adopt the checksum-verified Golib v1.8.5 CLI and immutable v1.7.2 workflow
  so independently versioned adapters can select a module for release
  rehearsal. A blank selector retains the all-module default and required CI
  checks remain strict.

- Raise the minimum supported Go version from 1.26.6 to 1.27.0.
- Adopt the checksum-verified `go-library-tools` v1.4.0 CLI and immutable
  W14 workflow so repository verification prefers canonical public module
  identities before source-built fallback, and record canonical public
  module checksums in every reverse consumer.

- Adopt the checksum-verified `go-library-tools` v1.3.0 CLI, schema-v2
  cohesion metadata for all four releasable modules, a local cohesion gate,
  and immutable reusable-workflow enforcement.

- Adopt the released shared `go-library-tools` workflow and configuration for
  repository checks while retaining the rule-engine-specific integration,
  competitor, and documentation checks.

### Documentation

- Complete the stable-v1 installation, package-selection, lifecycle,
  troubleshooting, performance, and project-navigation contract for the root
  module and all three optional adapters.
- Publish a dedicated measurement performance and troubleshooting guide and
  bind module metadata and documentation checks to the complete guide set.
- Correct support and private security-reporting routes.

- Add a direct engineering entry point for the non-releasable competitor
  benchmark harness and replace its placeholder inventory purpose.

- Link the core and adapter documentation to the immutable v1.4.0 ecosystem
  index and publish package selection, ownership, lifecycle, compatibility,
  and delivery metadata.

- Replace archived monorepo links and completed execution artifacts with a
  standalone, human-oriented documentation structure.

## 2.2.0 - 2026-10-29

### Added

- Add `Value.Equal`, which compares two values without evaluating a
  predicate or allocating. It matches the `equal` operator for two values of
  the same non-missing kind; values of different kinds are unequal rather than
  a type mismatch, and missing equals missing.
- Add `Value.ListLen` and `Value.ListAt`, which read list elements without
  copying or allocating. `ListValue` still returns a fresh copy on every call,
  so custom operators on hot paths should use the new accessors.

### Changed

- Copy list storage once, when `List` receives the caller's slice, and share
  it everywhere else. Contexts, `Context.Lookup`, `Literal`, literal
  resolution, JSON decoding and the `in`, `not_in`, `contains` and list
  `equal` operators no longer copy lists, so directly evaluated membership
  predicates do not allocate and plan evaluation cost no longer grows with
  list size. `ListValue` and
  `Interface` still return a fresh slice, so callers cannot change engine
  state; nested lists are immutable values and are not recopied.

## 2.1.0 - 2026-10-29

### Added

- Add `RuleSet.Order` with `OrderPriority` (default, unchanged) and
  `OrderDeclared`, which evaluates rules in input slice order and keeps
  `Priority` as metadata.
- Add `RuleSet.Missing` with `MissingFalse` (default, unchanged),
  `MissingNull`, which resolves absent operands to `Null()` before built-in or
  custom operator dispatch, and `MissingUnknown`, which applies Kleene
  three-valued logic and matches a rule only on true. `Explanation.Unknown`
  records unknown propositions.
- Add the exact `KindDecimal` value kind: `Decimal(text)` accepts the RFC 8259
  number grammar, `Value.DecimalText` returns the original text, and built-in
  equality, membership and ordering compare exact values without floats.
  New `Limits.MaxDecimalBytes` (default 258) and `Limits.MaxDecimalExponent`
  (default 6144) bound decimal text and magnitude. Zero values stay valid so
  existing hand-built `Limits` keep validating: a zero `MaxDecimalBytes`
  rejects every decimal.
- Add `Error.Cause`, which reports the underlying engine code of a redacted
  rule evaluation error without changing its `evaluation_error` code.
- Add JSON grammar version 2 with root `order` and `missing` members and
  `{"type":"decimal","decimal":"1.50"}` values. Canonical output writes
  version 2 only when one of these is used; version 1 documents reject them.

### Compatibility

- Canonical JSON bytes and hashes of every definition that uses default order,
  default missing mode and no decimals are unchanged. Readers older than this
  release reject version 2 definitions as an unsupported version.
- `KindDecimal` is appended after `KindList`; existing kind numbers are
  unchanged. Code that switches exhaustively over `Kind` should add a case.

## 2.0.2 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.
- Publish independently versioned modules from the same source snapshot:
  - `adapters/math/v2.1.0`.
  - `adapters/measurement/v3.1.0`.
  - `adapters/temporal/v2.1.0`.

## 2.0.1 - 2026-10-07

### Documentation

- Refresh published root-v2 and adapter-major adoption guidance, retaining
  the existing public API and runtime behavior. The earlier preparation
  records remain historical; those major versions are already published.

## 1.0.0 - 2026-08-25

### Fixed

- Bind the reviewed zero-mutant `jsonast` delegation facade to its exact
  standalone source identity.

### Changed

- Upgrade the competitor benchmark's Git, cryptography, and network
  dependencies to current security-fixed releases.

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

- Publish the module from its standalone `github.com/faustbrian/go-rule-engine` identity while preserving its documented API and behavior.
- Delegate core and adapter mutation checks to the canonical exact-100
  repository runner instead of package-specific thresholds and exclusions.
- Keep standalone module tidiness in the release gate instead of requiring an
  unpublished canonical tag before running local competitor benchmarks.
- Verify optional domain adapters through their independently attributable
  module gates instead of duplicating them in the core integration gate.
- Let isolated compilers canonically serialize and parse definitions that use
  their registered custom operators while preserving built-in-only package
  helpers.

### Added

- Typed immutable facts, propositions, compiler, and execution plans.
- Deterministic conflict strategies and bounded forward chaining.
- Canonical JSON AST serialization and SHA-256 hashing.
- Explicit typed operators, fact resolvers, and bounded plan caching.
- Truth-table, hostile-input, race, fuzz, and benchmark suites.
