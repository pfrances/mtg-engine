package engine

import (
	"errors"
	"slices"

	"mtg-engine/model"
)

// TriggeredAbility is a triggered ability (113.3c): a trigger condition and an effect (603.1). [Whenever] and [WheneverThat] build it;
// its zero value, which has neither, isn't one.
type TriggeredAbility struct {
	text     string
	kinds    model.EventKinds
	zones    model.ZoneSet
	triggers func(v View, b seenBatch) []triggering
	targets  []TargetSpec
	stated   model.ZoneSet // the zones stated for the ability, which prevail over those of its trigger condition
	err      error         // why it isn't a triggered ability, if it isn't
}

// Whenever returns the triggered ability with the trigger condition and the effect (603.1), be it written "when", "whenever" or "at".
// It targets nothing, and functions where its trigger condition does (113.6k), or else where abilities usually do (113.6).
func Whenever[T any](condition TriggerCondition[T], effect func(Ctx)) TriggeredAbility {
	if effect == nil {
		return TriggeredAbility{err: errNoEffect}
	}
	return WheneverThat(condition, func(ctx Ctx, _ T) { effect(ctx) })
}

// WheneverThat is [Whenever] for an effect that uses what the trigger event determined: "that player".
func WheneverThat[T any](condition TriggerCondition[T], effect func(ctx Ctx, determined T)) TriggeredAbility {
	switch {
	case condition.err != nil:
		return TriggeredAbility{err: condition.err}
	case condition.occurrences == nil:
		return TriggeredAbility{err: errors.New("a triggered ability without a trigger condition")}
	case effect == nil:
		return TriggeredAbility{err: errNoEffect}
	}
	return TriggeredAbility{
		text: condition.text, kinds: condition.kinds, zones: condition.zones,
		triggers: func(v View, b seenBatch) []triggering {
			occurrences := condition.occurrences(v, b)
			if len(occurrences) == 0 {
				return nil
			}
			triggerings := make([]triggering, len(occurrences))
			for i, o := range occurrences {
				triggerings[i] = triggering{
					first: o.first, causes: o.causes,
					effect: func(ctx Ctx) { effect(ctx, o.determined) },
				}
				if condition.onlyIf != nil {
					triggerings[i].onlyIf = func(v View) bool { return condition.onlyIf(v, o.determined) }
				}
			}
			return triggerings
		},
	}
}

var errNoEffect = errors.New("a triggered ability without an effect")

// FunctioningIn returns the ability functioning in the zones instead: those its text states (113.6b), or the one its effect moves its source out of (113.6m).
func (a TriggeredAbility) FunctioningIn(zones ...model.Zone) TriggeredAbility {
	if err := checkZones(zones); err != nil {
		a = a.failing(err)
	} else if a.stated != 0 {
		a = a.failing(errors.New("a triggered ability with its zones stated twice"))
	}
	a.stated = model.NewZoneSet(zones...)
	return a
}

// Targeting returns the ability with the targets, one for each instance of the word "target" in its text, in order (115.1).
func (a TriggeredAbility) Targeting(targets ...TargetSpec) TriggeredAbility {
	if a.targets != nil {
		a = a.failing(errors.New("a triggered ability with its targets given twice"))
	}
	a.targets = slices.Clone(targets)
	return a
}

// String returns a short description of its trigger condition.
func (a TriggeredAbility) String() string { return a.text }

// functionsIn returns the zones it functions in; the empty set is where abilities usually do (113.6).
func (a TriggeredAbility) functionsIn() model.ZoneSet {
	if a.stated != 0 {
		return a.stated
	}
	return a.zones
}

// failing returns it with why it isn't one, unless a reason is already known.
func (a TriggeredAbility) failing(err error) TriggeredAbility {
	if a.err == nil {
		a.err = err
	}
	return a
}

// triggering is one time a triggered ability triggers, with what its trigger event determined: what the engine keeps on the stack until it resolves (603.3).
// Nothing changes it. The rules have no noun for it, saying "each time" (603.2c).
type triggering struct {
	first  int           // the index in the batch of the first of its causes
	causes []model.Event // the events that caused the ability to trigger (603.2d), at least one
	onlyIf func(View) bool
	effect func(Ctx)
}

var _ resolver = (*triggering)(nil)

// holds reports whether the condition of the intervening "if" clause holds (603.4); true without one.
func (t *triggering) holds(v View) bool { return t.onlyIf == nil || t.onlyIf(v) }

func (t *triggering) resolve(ctx Ctx) { t.effect(ctx) }
