# Model

[Documentation index](README.md) · [Repository entry](../README.md)

A `Path` is an ordered sequence of validated segments. Dots, slashes,
backslashes, NUL, control characters, empty segments, and traversal segments
are rejected so the dotted display form cannot collide.

A `Value` has exactly one `Kind`: missing, null, bool, int64, finite float64,
string, time, duration, list, or decimal. `Decimal(text)` accepts the RFC 8259
JSON number grammar and keeps the original text, available through
`DecimalText`. Values are immutable: `List` copies the caller's slice once,
`ListValue` and `Interface` return copies, and contexts, literals and
operators share list storage instead of recopying it. `ListLen` and `ListAt`
read elements without copying or allocating. `Equal` matches the
`equal` operator for two values of the same non-missing kind; values of
different kinds are unequal rather than a type mismatch, and missing equals
missing. `DistinctScalars` rejects lists and repeated scalars using this
same equality. It does not impose a grammar or a minimum collection size.

A `Fact` binds a path to a value and records whether the subject, resource, or
environment supplied it. Ownership is provenance only.

`Context` copies every fact and rejects duplicate paths. A lookup absent from
the snapshot returns `Missing`; a supplied `Null` remains null.
`Context.Replace` rebuilds a snapshot from existing paths only. Each supplied
fact replaces both the value and its owner. Repeated paths fail, and the
original stays unchanged. Use `ReplaceWithLimits` for custom budgets: retained
and replacement values must fit, while replaced values no longer count.

Rules carry a stable ID, namespace, priority, tags, proposition, and optional
literal derived facts. A rule set adds its own ID, namespace, conflict
strategy, evaluation order and missing-operand mode. None of these fields imply authorization, rollout, validation, or
action semantics.

Choose the next guide in the [documentation index](README.md)
or return to the [repository entry](../README.md) for installation and ownership.
