package combat

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// PutAttacking has the creatures among the permanents, just put onto the battlefield attacking, be attacking: their controller chooses what each attacks (508.4).
// None of them is declared as an attacker, so none is checked against restrictions or requirements (508.4c) and none has attacked (508.4).
// A permanent that isn't a creature, or one of a player other than the attacking one, never attacks (506.3a-b), and nor does one put outside the combat phase.
func (c *Combat) PutAttacking(g choosingAttacked, ids []model.ObjectID) {
	for _, id := range ids {
		if canBePutAttacking(g, id) {
			c.putAttacking(g, id, c.attackTargets(g, g.Active()))
		}
	}
}

// PutAttackingAt is [Combat.PutAttacking] for one creature whose effect specifies that it attacks the player or a planeswalker they control (508.4).
// It never attacks if the player has left the game (508.4a).
func (c *Combat) PutAttackingAt(g choosingAttacked, id model.ObjectID, defending model.PlayerID) {
	if !canBePutAttacking(g, id) {
		return
	}
	others := func(a model.Attack) bool { return a.Defender != defending }
	if targets := slices.DeleteFunc(c.attackTargets(g, g.Active()), others); len(targets) > 0 {
		c.putAttacking(g, id, targets)
	}
}

// canBePutAttacking reports whether the permanent can be attacking without having been declared: a creature of the attacking player, in the combat phase (506.3a-b).
func canBePutAttacking(g choosingAttacked, id model.ObjectID) bool {
	return g.Step().Phase() == model.PhaseCombat && g.Types(id).Has(model.CardTypeCreature) && g.Controls(g.Active(), id)
}

// putAttacking has the creature be attacking the one of the targets the attacking player chooses.
func (c *Combat) putAttacking(g choosingAttacked, id model.ObjectID, targets []model.Attack) {
	a, ok := c.chooseAttacked(g, choices.Choice{Player: g.Active(), Object: id, Least: 1}, targets)
	if !ok {
		return
	}
	c.attacks = append(c.attacks, a)
	c.attackersDeclared = true
	g.LayersChanged()
}
