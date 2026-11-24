// Package cards holds the cards, written against the domain model alone: it doesn't know the engine, and the engine knows none of them.
package cards

import (
	"slices"

	"mtg-engine/model"
)

// The trigger conditions (603.1) several cards share, and what they are made of.

// each is the trigger condition each event of the type that matches is an occurrence of: "whenever [it happens]".
func each[E model.Event](matches func(model.View, E) bool) model.TriggerCondition[E] {
	return func(v model.View, batch model.List[model.Event]) []model.Occurrence[E] {
		var occurrences []model.Occurrence[E]
		for e := range batch.All {
			if e, ok := e.(E); ok && matches(v, e) {
				occurrences = append(occurrences, model.Occurrence[E]{Events: []model.Event{e}, Determined: e})
			}
		}
		return occurrences
	}
}

// oncePer is the trigger condition the events of the type with the same key are one occurrence of, which determines that key:
// "whenever one or more [of them happen]" (603.2c), once for each "that player", say. Key reports false for an event that doesn't match.
func oncePer[E model.Event, K comparable](key func(model.View, E) (K, bool)) model.TriggerCondition[K] {
	return func(v model.View, batch model.List[model.Event]) []model.Occurrence[K] {
		var occurrences []model.Occurrence[K]
		index := map[K]int{}
		for e := range batch.All {
			e, ok := e.(E)
			if !ok {
				continue
			}
			k, ok := key(v, e)
			if !ok {
				continue
			}
			i, seen := index[k]
			if !seen {
				i = len(occurrences)
				index[k] = i
				occurrences = append(occurrences, model.Occurrence[K]{Determined: k})
			}
			occurrences[i].Events = append(occurrences[i].Events, e)
		}
		return occurrences
	}
}

// yourStep is "at the beginning of your [step]" (603.2b).
func yourStep(step model.Step) model.TriggerCondition[model.StepBegan] {
	return each(func(v model.View, e model.StepBegan) bool { return e.Step == step && e.Active == v.You() })
}

// thisDealsCombatDamageToAPlayer is "whenever [this] deals combat damage to a player" (510.2).
func thisDealsCombatDamageToAPlayer() model.TriggerCondition[model.DamageDealt] {
	return each(func(v model.View, e model.DamageDealt) bool {
		return e.Combat && isPlayer(e.To) && e.Source == v.Source()
	})
}

// aCreatureYouControlDies is "whenever a creature you control dies" (700.4), this one included.
func aCreatureYouControlDies() model.TriggerCondition[model.LeftZone] {
	return each(func(v model.View, e model.LeftZone) bool {
		if !e.Dies() {
			return false
		}
		creature := v.Object(e.Object) // as it last was on the battlefield
		return creature.Is(model.CardTypeCreature) && creature.Controller == v.You()
	})
}

// youProliferate is "whenever you proliferate" (701.34a).
func youProliferate() model.TriggerCondition[model.Proliferated] {
	return each(func(v model.View, e model.Proliferated) bool { return e.Player == v.You() })
}

// attack is a player attacking (508.3d): what "a player attacks" determines.
type attack struct {
	player   model.PlayerID             // the attacking player
	attacked model.List[model.PlayerID] // the players attacked, each once
}

// aPlayerAttacks is "whenever a player attacks": once for all the creatures they attack with (508.3d).
func aPlayerAttacks() model.TriggerCondition[attack] {
	return func(_ model.View, batch model.List[model.Event]) []model.Occurrence[attack] {
		var events []model.Event
		var player model.PlayerID // there is only one attacking player
		var attacked []model.PlayerID
		for e := range batch.All {
			if e, ok := e.(model.AttackerDeclared); ok {
				events = append(events, e)
				player = e.Player
				if p, ok := e.Attacked.Player(); ok && !slices.Contains(attacked, p) {
					attacked = append(attacked, p)
				}
			}
		}
		if len(events) == 0 {
			return nil
		}
		return []model.Occurrence[attack]{{Events: events, Determined: attack{player, model.ListOf(attacked...)}}}
	}
}

// attackOn is a player attacking another (508.3e): what "a player attacks [a player]" determines.
type attackOn struct{ attacking, attacked model.PlayerID }

// aPlayerAttacksOneOfYourOpponents is "whenever a player attacks one of your opponents": once for each opponent they attack (508.3e).
func aPlayerAttacksOneOfYourOpponents() model.TriggerCondition[attackOn] {
	return oncePer(func(v model.View, e model.AttackerDeclared) (attackOn, bool) {
		attacked, ok := e.Attacked.Player()
		return attackOn{e.Player, attacked}, ok && slices.Contains(v.Opponents(), attacked)
	})
}

// controlled returns the permanents of the card type the player controls.
func controlled(v model.View, p model.PlayerID, t model.CardType) []model.ObjectID {
	return slices.DeleteFunc(v.PermanentsControlledBy(p), func(id model.ObjectID) bool {
		return !v.Object(id).Is(t)
	})
}

func isPlayer(r model.Recipient) bool {
	_, ok := r.Player()
	return ok
}
