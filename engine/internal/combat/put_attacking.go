package combat

import (
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// PutAttacking has the creatures among the permanents, just put onto the battlefield attacking, be attacking: their controller chooses what each attacks (508.4).
// None of them is declared as an attacker, so none is checked against restrictions or requirements (508.4c) and none has attacked (508.4).
// A permanent that isn't a creature, or one of a player other than the attacking one, never attacks (506.3a-b), and nor does one put outside the combat phase.
func (c *Combat) PutAttacking(g choosingAttacked, ids []model.ObjectID) {
	p := g.Active()
	if g.Step().Phase() != model.PhaseCombat {
		return
	}
	for _, id := range ids {
		if !g.Types(id).Has(model.CardTypeCreature) || !g.Controls(p, id) {
			continue
		}
		a, ok := c.chooseAttacked(g, choosing.Choice{Player: p, Object: id, Least: 1}, c.attackTargets(g, p))
		if !ok {
			continue
		}
		c.attacks = append(c.attacks, a)
		c.attackersDeclared = true
		g.LayersChanged()
	}
}
