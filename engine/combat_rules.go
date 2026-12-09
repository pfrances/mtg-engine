package engine

import "mtg-engine/model"

// combatRule is a restriction of combat in force (509.1b): what it says of the objects of its scope, read from the view of its effect, which is built for the declaration
// it is collected for and dropped with it, as a view kept past the question would tie a clone to this game (#127). The view is the rule's own, not a pointer: a creature with flying
// or menace is a rule of its own in force, so a board is many, and collecting them allocates a view for none.
type combatRule[T any] struct {
	view  view
	scope model.Scope
	mod   T
}

// combatRules are the rules of combat in force as a declaration is checked, collected once from [Game.rulesEffects]: the one place they are told apart by kind.
// A declaration of blockers reads those about blocking (509.1b); those about attacking (508.1c) are fields of their own to come (#170).
type combatRules struct {
	cantBeBlocked []combatRule[model.CantBeBlocked]
	cantBlock     []combatRule[model.CantBlock]
	minimums      []combatRule[model.MinimumBlockers]
}

// combatRulesInForce returns the rules of combat in force, which nothing changes while the declaration they are collected for is checked: no player receives priority in between.
func (g *Game) combatRulesInForce() combatRules {
	var in combatRules
	for e := range g.rulesEffects() {
		v := g.viewValue(e.ref.source, e.you)
		for _, r := range e.mods {
			switch m := r.Mod.(type) {
			case model.CantBeBlocked:
				in.cantBeBlocked = append(in.cantBeBlocked, combatRule[model.CantBeBlocked]{v, r.Scope, m})
			case model.CantBlock:
				in.cantBlock = append(in.cantBlock, combatRule[model.CantBlock]{v, r.Scope, m})
			case model.MinimumBlockers:
				in.minimums = append(in.minimums, combatRule[model.MinimumBlockers]{v, r.Scope, m})
			case model.CastPermission, model.CastProhibition, model.AsThoughFlash, model.LandPermission, model.SpellCostEffect, model.TotalCostEffect, model.NoMaximumHandSize:
			}
		}
	}
	return in
}

// mayBlock reports whether the restrictions in force let the blocker block the attacker (509.1b): none says the attacker can't be blocked by it, and none says it can't block the attacker.
// Every restriction on a pair of creatures, a keyword's, a static ability's or a resolution's, goes through it, so that they are cumulative (509.1b).
func (in *combatRules) mayBlock(blocker, attacker model.Object) bool {
	// 702.9b, 702.17b: until the keywords' own rules are in force like the others'.
	if attacker.Keywords.Has(model.KeywordFlying) && !blocker.Keywords.Has(model.KeywordFlying) && !blocker.Keywords.Has(model.KeywordReach) {
		return false
	}
	for i := range in.cantBeBlocked {
		if r := &in.cantBeBlocked[i]; r.view.inScope(r.scope, attacker) && r.mod.By.Matches(&r.view, blocker) {
			return false
		}
	}
	for i := range in.cantBlock {
		if r := &in.cantBlock[i]; r.view.inScope(r.scope, blocker) && r.mod.Attackers.Matches(&r.view, attacker) {
			return false
		}
	}
	return true
}

// minimumBlockers returns the fewest creatures that can block the attacker: the greatest number of the rules about it that say a minimum, and one if none does.
func (in *combatRules) minimumBlockers(attacker model.Object) int {
	n := 1
	if attacker.Keywords.Has(model.KeywordMenace) { // 702.111b, until the keywords' own rules are in force like the others'
		n = 2
	}
	for i := range in.minimums {
		if r := &in.minimums[i]; r.view.inScope(r.scope, attacker) {
			n = max(n, r.mod.N)
		}
	}
	return n
}
