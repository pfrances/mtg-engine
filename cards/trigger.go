// Package cards holds the cards, written against the domain model alone: it doesn't know the engine, and the engine knows none of them.
package cards

import "mtg-engine/model"

// each returns the indexes of the events of the type that match, for an ability that triggers once for each.
func each[E model.Event](batch []model.Event, match func(E) bool) []int {
	var matching []int
	for i, e := range batch {
		if e, ok := e.(E); ok && match(e) {
			matching = append(matching, i)
		}
	}
	return matching
}

// oncePer returns the index of the first event of the type that matches for each key, for an ability with "one or more" in its trigger condition.
func oncePer[E model.Event, K comparable](batch []model.Event, key func(E) (k K, ok bool)) []int {
	var first []int
	seen := map[K]bool{}
	for i, e := range batch {
		e, ok := e.(E)
		if !ok {
			continue
		}
		if k, ok := key(e); ok && !seen[k] {
			seen[k] = true
			first = append(first, i)
		}
	}
	return first
}

// atYour is embedded by an ability that triggers "at the beginning of your [step]" (603.2b).
type atYour struct {
	model.TriggeredDefaults

	step model.Step
}

func (a atYour) Triggers(v model.View, batch []model.Event) []int {
	return each(batch, func(e model.StepBegan) bool { return e.Step == a.step && e.Active == v.You() })
}

// dealsCombatDamageToAPlayer is embedded by an ability that triggers "whenever [this] deals combat damage to a player" (510.2).
type dealsCombatDamageToAPlayer struct{ model.TriggeredDefaults }

func (dealsCombatDamageToAPlayer) Triggers(v model.View, batch []model.Event) []int {
	return each(batch, func(e model.DamageDealt) bool { return e.Combat && e.ToPlayer() && e.Source == v.Source() })
}
