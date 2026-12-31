package combat

import (
	"math"
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// combatRules are the rules of combat in force as a declaration is checked, collected once from one walk ([rulesInForce]).
// A declaration of attackers reads those about attacking (508.1c), a declaration of blockers those about blocking (509.1b).
type combatRules struct {
	cantBeBlocked []rules.Rule[model.CantBeBlocked]
	cantBlock     []rules.Rule[model.CantBlock]
	minimums      []rules.Rule[model.MinimumBlockers]
	maximums      []rules.Rule[model.MaximumBlockers]
	cantAttack    []rules.Rule[model.CantAttack]
	cantAttackYou []rules.Rule[model.CantAttackYou]
	requirements  []rules.Rule[model.AttackRequirement]
	goads         []rules.Rule[model.Goaded]
	attackCosts   []rules.Rule[model.CantAttackYouUnlessPaid]
	mayExerts     []rules.Rule[model.MayExert]
}

// rulesInForce returns the rules of combat in force, which nothing changes while the declaration they are collected for is checked: no player receives priority in between.
func rulesInForce(w *world.State) combatRules {
	effects := rules.EffectsInForce(w)
	return combatRules{
		cantBeBlocked: rules.Of[model.CantBeBlocked](w, effects),
		cantBlock:     rules.Of[model.CantBlock](w, effects),
		minimums:      rules.Of[model.MinimumBlockers](w, effects),
		maximums:      rules.Of[model.MaximumBlockers](w, effects),
		cantAttack:    rules.Of[model.CantAttack](w, effects),
		cantAttackYou: rules.Of[model.CantAttackYou](w, effects),
		requirements:  rules.Of[model.AttackRequirement](w, effects),
		goads:         rules.Of[model.Goaded](w, effects),
		attackCosts:   rules.Of[model.CantAttackYouUnlessPaid](w, effects),
		mayExerts:     rules.Of[model.MayExert](w, effects),
	}
}

// obeyed returns how many of the requirements in force about the attacking creature its attack on the recipient obeys (508.1d), each counted alone, goad's included.
func (in *combatRules) obeyed(attacker model.Object, attacked model.Recipient) int {
	n := in.goadsObeyed(attacker, attacked)
	for i := range in.requirements {
		if r := &in.requirements[i]; r.Covers(attacker) && r.Mod.ObeyedBy(attacked) {
			n++
		}
	}
	return n
}

// mayAttack reports whether no restriction in force says the creature can't attack (508.1c).
func (in *combatRules) mayAttack(attacker model.Object) bool {
	for i := range in.cantAttack {
		if in.cantAttack[i].Covers(attacker) {
			return false
		}
	}
	return true
}

// mayAttackPlayer reports whether no restriction in force says the creature can't make the attack on a player, or on one of their planeswalkers (508.1c):
// a restriction about the player alone ([model.CantAttackYou.OnlyPlayer]) leaves their planeswalkers.
func (in *combatRules) mayAttackPlayer(attacker model.Object, attack model.Attack) bool {
	for i := range in.cantAttackYou {
		if r := &in.cantAttackYou[i]; r.View.You() == attack.Defender && (attack.Planeswalker == 0 || !r.Mod.OnlyPlayer) && r.Covers(attacker) {
			return false
		}
	}
	return true
}

// mayBlock reports whether the restrictions in force let the blocker block the attacker (509.1b): none says the attacker can't be blocked by it, and none says it can't block the attacker.
// Every restriction on a pair of creatures, a keyword's (702.9b), a static ability's or a resolution's, goes through it, so that they are cumulative (509.1b).
func (in *combatRules) mayBlock(blocker, attacker model.Object) bool {
	for i := range in.cantBeBlocked {
		if r := &in.cantBeBlocked[i]; r.Covers(attacker) && r.Mod.By.Matches(r.View, blocker) && controlsOne(r.View, blocker.Controller, r.Mod.WhileDefendingPlayerControls) {
			return false
		}
	}
	for i := range in.cantBlock {
		if r := &in.cantBlock[i]; r.Covers(blocker) && r.Mod.Attackers.Matches(r.View, attacker) {
			return false
		}
	}
	return true
}

// controlsOne reports whether the defending player, whose creature would block, controls a permanent that matches the filter (702.14c); they do for a nil filter.
func controlsOne(v model.View, defender model.PlayerID, f *model.ObjectFilter) bool {
	return f == nil || slices.ContainsFunc(v.Permanents(*f), func(id model.ObjectID) bool { return v.Object(id).Controller == defender })
}

// minimumBlockers returns the fewest creatures that can block the attacker: the greatest number of the rules about it that say a minimum, menace's included (702.111b), and one if none does.
func (in *combatRules) minimumBlockers(attacker model.Object) int {
	n := 1
	for i := range in.minimums {
		if r := &in.minimums[i]; r.Covers(attacker) {
			n = max(n, r.Mod.N)
		}
	}
	return n
}

// maximumBlockers returns the most creatures that can block the attacker: the least number of the rules about it that say a maximum, and [math.MaxInt] if none does.
func (in *combatRules) maximumBlockers(attacker model.Object) int {
	n := math.MaxInt
	for i := range in.maximums {
		if r := &in.maximums[i]; r.Covers(attacker) {
			n = min(n, r.Mod.N)
		}
	}
	return n
}

// canBeBlockedByUpTo reports whether a legal declaration blocks the attacker with some of able creatures that can block it: at least as many as it needs, which
// is no more than it allows (509.1b).
func (in *combatRules) canBeBlockedByUpTo(attacker model.Object, able int) bool {
	least := in.minimumBlockers(attacker)
	return able >= least && least <= in.maximumBlockers(attacker)
}
