package combat

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// PutAttacking has the creatures among the permanents, just put onto the battlefield attacking, be attacking: their controller chooses what each attacks (508.4).
// None of them is declared as an attacker, so none is checked against restrictions or requirements (508.4c) and none has attacked (508.4).
// A permanent that isn't a creature, or one of a player other than the attacking one, never attacks (506.3a-b), and nor does one put outside the combat phase.
func (c *Combat) PutAttacking(w *world.State, g Asks, ids []model.ObjectID) {
	for _, id := range ids {
		if c.canBePutAttacking(w, g, id) {
			c.putAttacking(w, g, id, c.attackTargets(w, g, w.Turn.Active()))
		}
	}
}

// PutAttackingAt is [Combat.PutAttacking] for one creature whose effect specifies that it attacks the player or a planeswalker they control (508.4).
// It never attacks if the player has left the game (508.4a).
func (c *Combat) PutAttackingAt(w *world.State, g Asks, id model.ObjectID, defending model.PlayerID) {
	if !c.canBePutAttacking(w, g, id) {
		return
	}
	others := func(a model.Attack) bool { return a.Defender != defending }
	if targets := slices.DeleteFunc(c.attackTargets(w, g, w.Turn.Active()), others); len(targets) > 0 {
		c.putAttacking(w, g, id, targets)
	}
}

// canBePutAttacking reports whether the permanent can be attacking without having been declared: a creature of the attacking player, in the combat phase (506.3a-b).
func (c *Combat) canBePutAttacking(w *world.State, g Asks, id model.ObjectID) bool {
	return w.Turn.Step().Phase() == model.PhaseCombat && w.Characteristics(id).Types.Has(model.CardTypeCreature) && g.Controls(w.Turn.Active(), id)
}

// putAttacking has the creature be attacking the one of the targets the attacking player chooses.
func (c *Combat) putAttacking(w *world.State, g Asks, id model.ObjectID, targets []model.Attack) {
	a, ok := c.chooseAttacked(g, choices.Choice{Player: w.Turn.Active(), Object: id, Least: 1}, targets)
	if !ok {
		return
	}
	c.attacks = append(c.attacks, a)
	c.attackersDeclared = true
	w.Layers.Changed()
}
