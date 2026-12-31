package combat

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Exerting a creature as it attacks, an optional cost to attack (508.1g, 701.43d): chosen with the declaration and paid once the rest of it is (508.1j), so that a reversed
// declaration exerts nothing (734.1).

// mayExert reports whether a rule in force lets the creature be exerted as it attacks.
func (in *combatRules) mayExert(w *world.State, creature model.ObjectID) bool {
	if len(in.mayExerts) == 0 {
		return false // without reading the creature
	}
	object := w.Object(creature)
	for i := range in.mayExerts {
		if r := &in.mayExerts[i]; r.Covers(object) && (!r.Mod.UnlessExerted || !w.Objects.ExertedIn(creature, w.Turn.Number())) {
			return true
		}
	}
	return false
}

// exert exerts the creatures of the attacks declared to exert.
func (c *Combat) exert(g Asks, p model.PlayerID, declared []model.Attack) {
	for _, a := range declared {
		if a.Exert {
			g.Exert(p, a.Attacker)
		}
	}
}

// CanExert reports whether the active player may exert the creature as they declare it attacking; see engine.Game.CanExert.
func (c *Combat) CanExert(w *world.State, g Asks, creature model.ObjectID) bool {
	if !g.Controls(w.Turn.Active(), creature) {
		return false
	}
	in := rulesInForce(w)
	return c.canAttack(w, g, &in, creature) && in.mayExert(w, creature)
}
