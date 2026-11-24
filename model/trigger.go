package model

import (
	"cmp"
	"errors"
	"reflect"
	"slices"
)

// Triggered is a triggered ability (113.3c) as a card writes it: a type with a method for each part of its text,
// "[trigger condition], if [condition], [effect]" (603.1, 603.4). T is what an occurrence of its trigger event determines.
// The type embeds [Whenever], which has the parts most abilities lack, or a type named after a wording, such as [Dies], which embeds it and has the trigger condition too.
// It has no field of its own and is deterministic, as every game shares it: the choices it has players make go through the Ctx.
type Triggered[T any] interface {
	// Condition returns its trigger condition (603.1).
	Condition() TriggerCondition[T]
	// If reports whether the condition of its intervening "if" clause holds (603.4), which the engine checks as the trigger event occurs and again as the ability resolves.
	If(v View, determined T) bool
	// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
	Targets() []TargetSpec
	// FunctionsIn returns the zones its text states (113.6b), or the one its effect moves its source out of (113.6m); none for those its trigger condition does (113.6k),
	// or else where abilities usually do (113.6).
	FunctionsIn() []Zone
	// Resolve is its effect (603.1), followed as it resolves (608.2c).
	Resolve(ctx Ctx, determined T)

	whenever(T)
}

// Whenever is embedded by a triggered ability, be it written "when", "whenever" or "at" (603.1). It has no "if" clause and no target, and functions where its trigger condition does.
type Whenever[T any] struct{}

// If holds, as there is no intervening "if" clause (603.4).
func (Whenever[T]) If(View, T) bool { return true }

// Targets returns none: the text doesn't have the word "target" (115.1).
func (Whenever[T]) Targets() []TargetSpec { return nil }

// FunctionsIn returns none: the text states no zone (113.6b).
func (Whenever[T]) FunctionsIn() []Zone { return nil }

func (Whenever[T]) whenever(T) {}

var _ interface{ whenever(int) } = Whenever[int]{} // which every [Triggered] has from it

// TriggeredAbility is a triggered ability (113.3c), whatever what its trigger event determines. [NewTriggeredAbility] builds it;
// its zero value isn't one.
type TriggeredAbility struct {
	of       reflect.Type
	text     string
	kinds    EventKinds
	zones    ZoneSet
	triggers func(v View, b Batch) []Triggering
	targets  []TargetSpec
	err      error // why it isn't a triggered ability, if it isn't
}

// NewTriggeredAbility returns the triggered ability the type describes.
func NewTriggeredAbility[A Triggered[T], T any](a A) TriggeredAbility {
	if err := checkParts(a, reflect.TypeFor[Triggered[T]]()); err != nil {
		return TriggeredAbility{err: err}
	}
	condition := a.Condition()
	zones := a.FunctionsIn()
	switch {
	case condition.err != nil:
		return TriggeredAbility{err: condition.err}
	case condition.occurrences == nil:
		return TriggeredAbility{err: errors.New("a triggered ability without a trigger condition")}
	case len(zones) > 0:
		if err := checkZones(zones); err != nil {
			return TriggeredAbility{err: err}
		}
	}
	return TriggeredAbility{
		of: reflect.TypeOf(a), text: condition.text, kinds: condition.kinds, zones: cmp.Or(NewZoneSet(zones...), condition.zones), targets: slices.Clone(a.Targets()),
		triggers: func(v View, b Batch) []Triggering {
			occurrences := condition.occurrences(v, b)
			if len(occurrences) == 0 {
				return nil
			}
			triggerings := make([]Triggering, len(occurrences))
			for i, o := range occurrences {
				triggerings[i] = Triggering{
					first: o.first, causes: o.causes,
					onlyIf: func(v View) bool { return a.If(v, o.determined) },
					effect: func(ctx Ctx) { a.Resolve(ctx, o.determined) },
				}
			}
			return triggerings
		},
	}
}

// Type returns the type that describes it.
func (a TriggeredAbility) Type() reflect.Type { return a.of }

// String returns a short description of its trigger condition.
func (a TriggeredAbility) String() string { return a.text }

// Kinds returns the kinds of events it can trigger on.
func (a TriggeredAbility) Kinds() EventKinds { return a.kinds }

// Zones returns the zones it functions in; the empty set is where abilities usually do (113.6).
func (a TriggeredAbility) Zones() ZoneSet { return a.zones }

// Targets returns what it targets, one spec for each instance of the word "target" in its text, in order (115.1).
func (a TriggeredAbility) Targets() []TargetSpec { return slices.Clone(a.targets) }

// Triggers returns each time it triggers on the events of the batch (603.2c), before its "if" clause is checked.
func (a TriggeredAbility) Triggers(v View, b Batch) []Triggering { return a.triggers(v, b) }

// Triggering is one time a triggered ability triggers, with what its trigger event determined: what the engine keeps on the stack until it resolves (603.3).
// Nothing changes it. The rules have no noun for it, saying "each time" (603.2c).
type Triggering struct {
	first  int
	causes []Event
	onlyIf func(View) bool
	effect func(Ctx)
}

var _ Resolver = (*Triggering)(nil)

// First returns the index in the batch of the first event that caused it.
func (t *Triggering) First() int { return t.first }

// Causes returns the events that caused the ability to trigger (603.2d), at least one.
func (t *Triggering) Causes() []Event { return slices.Clone(t.causes) }

// If reports whether the condition of the intervening "if" clause holds (603.4); true without one.
func (t *Triggering) If(v View) bool { return t.onlyIf(v) }

func (t *Triggering) Resolve(ctx Ctx) { t.effect(ctx) }
