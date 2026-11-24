package model

import (
	"errors"
	"slices"
)

// TriggeredAbility is a triggered ability (113.3c): a trigger condition and an effect (603.1). [Whenever] and [WheneverThat] build it;
// its zero value, which has neither, isn't one.
type TriggeredAbility struct {
	text     string
	kinds    EventKinds
	zones    ZoneSet
	triggers func(v View, b Batch) []Triggering
	sample   Effect  // its effect, or the one it has for the zero value of what its trigger event determines: what is checked of it
	stated   ZoneSet // the zones stated for the ability, which prevail over those of its trigger condition
	err      error   // why it isn't a triggered ability, if it isn't
}

// Whenever returns the triggered ability with the trigger condition and the effect (603.1), be it written "when", "whenever" or "at".
// It functions where its trigger condition does (113.6k), or else where abilities usually do (113.6).
func Whenever[T any](condition TriggerCondition[T], effect Effect) TriggeredAbility {
	return whenever(condition, effect, func(T) *Effect { return &effect })
}

// WheneverThat is [Whenever] for an effect that uses what the trigger event determined, for its targets too: "target creature that player controls" (603.3d).
// What the effect's modes and targets are doesn't depend on the value determined, only what can be chosen for them does:
// the effect for the zero value is what the card is checked by.
func WheneverThat[T any](condition TriggerCondition[T], effect func(determined T) Effect) TriggeredAbility {
	if effect == nil {
		return TriggeredAbility{err: errNoInstructions}
	}
	var zero T
	return whenever(condition, effect(zero), func(determined T) *Effect {
		e := effect(determined)
		return &e
	})
}

func whenever[T any](condition TriggerCondition[T], sample Effect, effect func(determined T) *Effect) TriggeredAbility {
	switch {
	case condition.err != nil:
		return TriggeredAbility{err: condition.err}
	case condition.occurrences == nil:
		return TriggeredAbility{err: errors.New("a triggered ability without a trigger condition")}
	}
	return TriggeredAbility{
		text: condition.text, kinds: condition.kinds, zones: condition.zones, sample: sample,
		triggers: func(v View, b Batch) []Triggering {
			occurrences := condition.occurrences(v, b)
			if len(occurrences) == 0 {
				return nil
			}
			triggerings := make([]Triggering, len(occurrences))
			for i, o := range occurrences {
				triggerings[i] = Triggering{first: o.first, causes: o.causes, effect: effect(o.determined)}
				if condition.onlyIf != nil {
					triggerings[i].onlyIf = func(v View) bool { return condition.onlyIf(v, o.determined) }
				}
			}
			return triggerings
		},
	}
}

// FunctioningIn returns the ability functioning in the zones instead: those its text states (113.6b), or the one its effect moves its source out of (113.6m).
func (a TriggeredAbility) FunctioningIn(zones ...Zone) TriggeredAbility {
	if err := checkZones(zones); err != nil {
		a = a.failing(err)
	} else if a.stated != 0 {
		a = a.failing(errors.New("a triggered ability with its zones stated twice"))
	}
	a.stated = NewZoneSet(zones...)
	return a
}

// String returns a short description of its trigger condition.
func (a TriggeredAbility) String() string { return a.text }

// Kinds returns the kinds of events it can trigger on.
func (a TriggeredAbility) Kinds() EventKinds { return a.kinds }

// Zones returns the zones it functions in; the empty set is where abilities usually do (113.6).
func (a TriggeredAbility) Zones() ZoneSet {
	if a.stated != 0 {
		return a.stated
	}
	return a.zones
}

// Triggers returns each time it triggers on the events of the batch (603.2c), before its "if" clause is checked.
func (a TriggeredAbility) Triggers(v View, b Batch) []Triggering { return a.triggers(v, b) }

// failing returns it with why it isn't one, unless a reason is already known.
func (a TriggeredAbility) failing(err error) TriggeredAbility {
	if a.err == nil {
		a.err = err
	}
	return a
}

// Triggering is one time a triggered ability triggers, with what its trigger event determined: what the engine keeps on the stack until it resolves (603.3).
// Nothing changes it. The rules have no noun for it, saying "each time" (603.2c).
type Triggering struct {
	first  int
	causes []Event
	onlyIf func(View) bool
	effect *Effect
}

// NewReflexive returns the one time a reflexive triggered ability with the effect triggers (603.12), or why the effect isn't one.
func NewReflexive(effect Effect) (*Triggering, error) {
	if err := effect.check(); err != nil {
		return nil, err
	}
	return &Triggering{effect: &effect}, nil
}

// First returns the index in the batch of the first event that caused it.
func (t *Triggering) First() int { return t.first }

// Causes returns the events that caused the ability to trigger (603.2d), at least one.
func (t *Triggering) Causes() []Event { return slices.Clone(t.causes) }

// If reports whether the condition of the intervening "if" clause holds (603.4); true without one.
func (t *Triggering) If(v View) bool { return t.onlyIf == nil || t.onlyIf(v) }

// Effect returns what it does as it resolves, with what its controller chooses as they put it on the stack (603.3c-d).
func (t *Triggering) Effect() *Effect { return t.effect }
