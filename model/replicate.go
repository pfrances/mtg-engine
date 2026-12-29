package model

import "errors"

// Replicate returns "Replicate [cost]" (702.56a): an additional cost paid any number of times as the spell is cast, and "when you cast this spell, if a replicate
// cost was paid for it, copy it for each time; you may choose new targets for the copies". Its two abilities are one, so that each instance a spell has
// is paid and triggers for itself (702.56b): the engine triggers only the instance whose cost was paid, which is the "if" of the second.
func Replicate(cost ManaCost) TriggeredAbility {
	paid := func(v View) int { return v.Object(v.Source()).OptionalPaid.Replicated }
	a := keywordTrigger(KeywordReplicate, Whenever(Cast(You(), This()), Do(func(ctx Ctx) {
		for range paid(ctx) {
			ctx.CopySpellWithNewTargets(ctx.Source())
		}
	})))
	a.replicate = cost
	if !repeatableCost(cost) {
		return a.failing(errors.New("a replicate cost that has X or a hybrid symbol, or asks no mana"))
	}
	return a
}

// ReplicateCost returns the optional cost of the replicate the ability is (702.56a), and false for another ability.
func (a TriggeredAbility) ReplicateCost() (OptionalCost, bool) {
	return OptionalCost{Extra: a.replicate, Kind: OptionalCostKindReplicate, AnyNumber: true}, a.keyword == KeywordReplicate
}
