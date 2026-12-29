package combat

import "mtg-engine/model"

// Exerting a creature as it attacks, an optional cost to attack (508.1g, 701.43d): chosen with the declaration and paid once the rest of it is (508.1j), so that a reversed
// declaration exerts nothing (734.1).

// exertReading is what telling whether a creature may be exerted as it attacks asks, besides the rules in force.
type exertReading interface {
	Object(id model.ObjectID) model.Object
	ExertedThisTurn(id model.ObjectID) bool
}

// exerting is how a creature declared as an attacker is exerted (701.43a).
type exerting interface {
	Exert(p model.PlayerID, id model.ObjectID)
}

// mayExert reports whether a rule in force lets the creature be exerted as it attacks.
func (in *combatRules) mayExert(g exertReading, creature model.ObjectID) bool {
	if len(in.mayExerts) == 0 {
		return false // without reading the creature
	}
	object := g.Object(creature)
	for i := range in.mayExerts {
		if r := &in.mayExerts[i]; r.Covers(object) && (!r.Mod.UnlessExerted || !g.ExertedThisTurn(creature)) {
			return true
		}
	}
	return false
}

// exert exerts the creatures of the attacks declared to exert.
func exert(g exerting, p model.PlayerID, declared []model.Attack) {
	for _, a := range declared {
		if a.Exert {
			g.Exert(p, a.Attacker)
		}
	}
}

// CanExert reports whether the active player may exert the creature as they declare it attacking; see engine.Game.CanExert.
func (c *Combat) CanExert(g interface {
	attackingChecks
	turnUnderWay
	exertReading
}, creature model.ObjectID) bool {
	if !g.Controls(g.Active(), creature) {
		return false
	}
	in := c.rulesInForce(g)
	return c.canAttack(g, &in, creature) && in.mayExert(g, creature)
}
