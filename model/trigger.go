package model

import "slices"

// TriggerCondition is the trigger condition of a triggered ability (603.1): it returns each occurrence of its trigger event (603.2c), in order,
// among the events its source sees of a batch that happened at once. T is what an occurrence determines.
// Like an effect, it keeps no state of its own and is deterministic.
type TriggerCondition[T any] func(v View, batch List[Event]) []Occurrence[T]

// Occurrence is one occurrence of a trigger event (603.2c), for which the ability triggers once. Nothing changes it once its trigger condition has returned it.
type Occurrence[T any] struct {
	// Events are the events of the batch it is about: one, or several for "one or more". The abilities that trigger at once are listed in the order of the first of them.
	Events []Event
	// Determined is what the trigger event determines for the rest of the ability: the event itself, or what its text goes on calling "that player".
	// The "if" clause and the effect receive it.
	Determined T
}

// Triggered is a triggered ability whose trigger condition determines a T (603.1). [Whenever] builds it; its zero value, which has no trigger condition, isn't one.
type Triggered[T any] struct {
	condition TriggerCondition[T]
	effect    func(Ctx, T)
	onlyIf    func(View, T) bool
	zones     ZoneSet
	targets   []TargetSpec
}

// Whenever returns the triggered ability with the trigger condition and the effect (603.1), whether it is written "when", "whenever" or "at":
// it has no "if" clause, targets nothing, and functions where abilities usually do (113.6).
func Whenever[T any](condition TriggerCondition[T], effect func(Ctx, T)) Triggered[T] {
	return Triggered[T]{condition: condition, effect: effect}
}

// If returns the ability with the intervening "if" clause (603.4), which the engine checks as the trigger event occurs and again as the ability resolves.
func (a Triggered[T]) If(holds func(v View, determined T) bool) Triggered[T] {
	a.onlyIf = holds
	return a
}

// FunctioningIn returns the ability functioning in the zones instead of where abilities usually do: those its text states (113.6b),
// those it can trigger from (113.6k), or the one it moves its source out of (113.6m).
func (a Triggered[T]) FunctioningIn(zones ...Zone) Triggered[T] {
	a.zones = NewZoneSet(zones...)
	return a
}

// Targeting returns the ability with the targets, one for each instance of the word "target" in its text, in order (115.1).
func (a Triggered[T]) Targeting(targets ...TargetSpec) Triggered[T] {
	a.targets = slices.Clone(targets)
	return a
}

// TriggeredAbility is a triggered ability (113.3c), whatever its trigger condition determines, as the engine sees it. It is a [Triggered], which [Whenever] builds.
type TriggeredAbility interface {
	// Zones returns the zones it functions in; the empty set is where abilities usually do (113.6).
	Zones() ZoneSet
	// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
	Targets() []TargetSpec
	// Triggers returns each time it triggers on the batch of events its source sees (603.2c), before its "if" clause is checked.
	Triggers(v View, batch List[Event]) []Triggering

	// check returns why it isn't a triggered ability, if it isn't.
	check() error
}

// Triggering is one time a triggered ability triggers, holding what that determined: what the engine keeps on the stack until it resolves (603.3).
// The rules have no noun for it, saying "each time" (603.2c).
type Triggering interface {
	Resolver

	// Events returns the events it is about, among the batch.
	Events() []Event
	// If reports whether the condition of the intervening "if" clause holds (603.4); true without one.
	If(v View) bool
}

var _ TriggeredAbility = Triggered[Event]{}

func (a Triggered[T]) Zones() ZoneSet        { return a.zones }
func (a Triggered[T]) Targets() []TargetSpec { return slices.Clone(a.targets) }

func (a Triggered[T]) Triggers(v View, batch List[Event]) []Triggering {
	occurrences := a.condition(v, batch)
	if len(occurrences) == 0 {
		return nil
	}
	triggerings := make([]Triggering, len(occurrences))
	for i, o := range occurrences {
		triggerings[i] = triggering[T]{ability: a, occurrence: o}
	}
	return triggerings
}

// triggering is a [Triggering] of the ability, with what the occurrence determined.
type triggering[T any] struct {
	ability    Triggered[T]
	occurrence Occurrence[T]
}

func (t triggering[T]) Events() []Event { return t.occurrence.Events }

func (t triggering[T]) If(v View) bool {
	return t.ability.onlyIf == nil || t.ability.onlyIf(v, t.occurrence.Determined)
}

func (t triggering[T]) Resolve(ctx Ctx) { t.ability.effect(ctx, t.occurrence.Determined) }
