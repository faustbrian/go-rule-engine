package ruleengine

import (
	"math"
	"unicode/utf8"
)

// Owner describes which integration supplied a fact. It has no authorization
// semantics.
type Owner uint8

const (
	// OwnerUnspecified records facts without supplied provenance.
	OwnerUnspecified Owner = iota
	// OwnerSubject records facts supplied by the evaluated subject.
	OwnerSubject
	// OwnerResource records facts supplied by the evaluated resource.
	OwnerResource
	// OwnerEnvironment records facts supplied by the environment.
	OwnerEnvironment
)

// Fact associates a typed value with an explicit path and owner.
type Fact struct {
	// Path is an explicitly constructed fact key, not object traversal.
	Path Path
	// Value cannot be Missing; supplied null remains distinct from absence.
	Value Value
	// Owner is provenance metadata only; its zero value is unspecified.
	Owner Owner
}

// Context is an immutable, concurrent-readable snapshot. Its zero value is an
// empty snapshot. Values are immutable, so construction and Lookup share their
// storage; only the fact map and path segments are copied.
type Context struct {
	facts map[string]Fact
}

// NewContext builds a context with DefaultLimits.
func NewContext(facts ...Fact) (Context, error) {
	return NewContextWithLimits(DefaultLimits(), facts...)
}

// NewContextWithLimits validates limits, unique paths, owners and recursively
// bounded values, then copies facts. It returns an empty Context on error.
// Paths must be valid but are not rechecked against these path-size limits;
// construct them with NewPath using the desired limits.
func NewContextWithLimits(limits Limits, facts ...Fact) (Context, error) {
	if err := limits.validate(); err != nil {
		return Context{}, err
	}
	if len(facts) > limits.MaxFacts {
		return Context{}, newError(CodeLimitExceeded, "too many facts")
	}
	result := Context{facts: make(map[string]Fact, len(facts))}
	for _, fact := range facts {
		if !fact.Path.valid() || fact.Value.kind == KindMissing || fact.Owner > OwnerEnvironment {
			return Context{}, newError(CodeInvalidFact, "invalid fact")
		}
		if _, exists := result.facts[fact.Path.key]; exists {
			return Context{}, newError(CodeDuplicateFact, "duplicate fact path")
		}
		if err := validateValue(fact.Value, limits, 0); err != nil {
			return Context{}, err
		}
		fact.Path.segments = append([]string(nil), fact.Path.segments...)
		result.facts[fact.Path.key] = fact
	}
	return result, nil
}

// Replace constructs a snapshot with DefaultLimits, replacing existing facts
// by path. Each replacement supplies both the value and the owner.
func (c Context) Replace(facts ...Fact) (Context, error) {
	return c.ReplaceWithLimits(DefaultLimits(), facts...)
}

// ReplaceWithLimits applies NewContextWithLimits admission to the resulting
// snapshot, including retained values. Paths keep their construction budgets.
// An absent path returns CodeInvalidFact; repeated paths return CodeDuplicateFact.
// On failure the result is empty and the original snapshot is unchanged.
func (c Context) ReplaceWithLimits(limits Limits, facts ...Fact) (Context, error) {
	result, err := NewContextWithLimits(limits, facts...)
	if err != nil {
		return Context{}, err
	}
	if len(c.facts) > limits.MaxFacts {
		return Context{}, newError(CodeLimitExceeded, "too many facts")
	}
	for key := range result.facts {
		if _, exists := c.facts[key]; !exists {
			return Context{}, newError(CodeInvalidFact, "replacement path is absent")
		}
	}
	for key, existing := range c.facts {
		if _, replaced := result.facts[key]; replaced {
			continue
		}
		if err := validateValue(existing.Value, limits, 0); err != nil {
			return Context{}, err
		}
		result.facts[key] = existing
	}
	return result, nil
}

// Lookup returns Missing when the path was not supplied.
func (c Context) Lookup(path Path) Value {
	fact, ok := c.facts[path.key]
	if !ok {
		return Missing()
	}
	return fact.Value
}

// Owner returns the supplied owner and whether the fact exists.
func (c Context) Owner(path Path) (Owner, bool) {
	fact, ok := c.facts[path.key]
	return fact.Owner, ok
}

// withFact copies the map before insertion. Existing entries are shared only
// because stored Path and Value internals are immutable and never exposed.
func (c Context) withFact(fact Fact) Context {
	cloned := Context{facts: make(map[string]Fact, len(c.facts))}
	for key, existing := range c.facts {
		cloned.facts[key] = existing
	}
	fact.Path.segments = append([]string(nil), fact.Path.segments...)
	cloned.facts[fact.Path.key] = fact
	return cloned
}

func validateValue(value Value, limits Limits, depth int) error {
	if depth > limits.MaxASTDepth {
		return newError(CodeInvalidFact, "value nesting is too deep")
	}
	if value.kind > maxKind {
		return newError(CodeInvalidFact, "unknown value type")
	}
	if text, ok := value.StringValue(); ok {
		if !utf8.ValidString(text) {
			return newError(CodeInvalidFact, "string is not valid UTF-8")
		}
		if len(text) > limits.MaxStringBytes {
			return newError(CodeInvalidFact, "string is too large")
		}
	}
	if decimal, ok := value.data.(decimalValue); ok && value.kind == KindDecimal {
		if len(decimal.text) > limits.MaxDecimalBytes {
			return newError(CodeInvalidFact, "decimal is too large")
		}
		if exponent := decimal.adjustedExponent(); exponent > int64(limits.MaxDecimalExponent) ||
			-exponent > int64(limits.MaxDecimalExponent) {
			return newError(CodeInvalidFact, "decimal exponent is out of range")
		}
	}
	if number, ok := value.FloatValue(); ok && (math.IsNaN(number) || math.IsInf(number, 0)) {
		return newError(CodeInvalidFact, "float must be finite")
	}
	if values, ok := value.listItems(); ok {
		if len(values) > limits.MaxCollection {
			return newError(CodeInvalidFact, "collection is too large")
		}
		for _, item := range values {
			if err := validateValue(item, limits, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}
