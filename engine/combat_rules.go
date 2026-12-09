package engine

import "mtg-engine/model"

// combatRules are the rules of combat in force as a declaration is checked, collected once from one walk ([Game.rulesEffectsInto]).
// A declaration of blockers reads those about blocking (509.1b); those about attacking (508.1c) are fields of their own to come (#170).
type combatRules struct {
	cantBeBlocked []rule[model.CantBeBlocked]
	cantBlock     []rule[model.CantBlock]
	minimums      []rule[model.MinimumBlockers]
}

// combatRulesInForce returns the rules of combat in force, which nothing changes while the declaration they are collected for is checked: no player receives priority in between.
func (g *Game) combatRulesInForce() combatRules {
	var buf [32]rulesEffect
	effects := g.rulesEffectsInto(buf[:0])
	return combatRules{
		cantBeBlocked: rulesOf[model.CantBeBlocked](g, effects),
		cantBlock:     rulesOf[model.CantBlock](g, effects),
		minimums:      rulesOf[model.MinimumBlockers](g, effects),
	}
}

// mayBlock reports whether the restrictions in force let the blocker block the attacker (509.1b): none says the attacker can't be blocked by it, and none says it can't block the attacker.
// Every restriction on a pair of creatures, a keyword's (702.9b), a static ability's or a resolution's, goes through it, so that they are cumulative (509.1b).
func (in *combatRules) mayBlock(blocker, attacker model.Object) bool {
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

// minimumBlockers returns the fewest creatures that can block the attacker: the greatest number of the rules about it that say a minimum, menace's included (702.111b), and one if none does.
func (in *combatRules) minimumBlockers(attacker model.Object) int {
	n := 1
	for i := range in.minimums {
		if r := &in.minimums[i]; r.view.inScope(r.scope, attacker) {
			n = max(n, r.mod.N)
		}
	}
	return n
}
