package model

import "errors"

// Replicate returns "Replicate [cost]" (702.56a): an additional cost paid any number of times as the spell is cast, and "when you cast this spell, if a replicate
// cost was paid for it, copy it for each time; you may choose new targets for the copies". Its two abilities are one, so that each instance a spell has
// is paid and triggers for itself (702.56b): the engine triggers only an instance whose cost was paid, which is the "if" of the second, with the number
// of its own payments ([TriggeredAbility.Replicating]).
func Replicate(cost ManaCost) TriggeredAbility {
	a := keywordTrigger(KeywordReplicate, Whenever(Cast(You(), This()), copyingTheSpell(0)))
	a.replicate = cost
	if !repeatableCost(cost) {
		return a.failing(errors.New("a replicate cost that has X or a hybrid symbol, or asks no mana (#719)"))
	}
	return a
}

// Replicating returns the replicate ability as it triggers for a spell whose controller paid its cost that many times: it copies the spell for each (702.56a),
// for the payments of its own instance alone (702.56b).
func (a TriggeredAbility) Replicating(times int) TriggeredAbility {
	effect, triggers := copyingTheSpell(times), a.triggers
	a.triggers = func(v View, b Batch) []Triggering {
		triggerings := triggers(v, b)
		for i := range triggerings {
			triggerings[i].effect = &effect
		}
		return triggerings
	}
	return a
}

// copyingTheSpell is "copy it that many times. If the spell has any targets, you may choose new targets for any of the copies" (702.56a).
func copyingTheSpell(times int) Effect {
	return Do(func(ctx Ctx) {
		for range times {
			ctx.CopySpellWithNewTargets(ctx.Source())
		}
	})
}

// ReplicateCost returns the optional cost of the replicate the ability is (702.56a), and false for another ability.
func (a TriggeredAbility) ReplicateCost() (OptionalCost, bool) {
	return OptionalCost{Extra: a.replicate, Kind: OptionalCostKindReplicate, AnyNumber: true}, a.keyword == KeywordReplicate
}
