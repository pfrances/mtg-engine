package combat

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Reselect has player p change which player or planeswalker the attacking creature attacks, if they will (508.7): an opponent of its controller, or a planeswalker
// of theirs (508.7c), whatever the requirements and restrictions that apply to a declaration (508.7b). It stays in combat and nothing is recorded, as it
// doesn't attack a second time (508.7a).
func (c *Combat) Reselect(w *world.State, g Asks, p model.PlayerID, creature model.ObjectID) {
	i := slices.IndexFunc(c.attacks, func(a model.Attack) bool { return a.Attacker == creature })
	if i < 0 {
		return
	}
	if a, ok := c.chooseAttacked(g, choices.Choice{Player: p, Object: creature}, c.attackTargets(w, g, w.Controller(creature))); ok {
		c.attacks[i] = a
		c.attackingNothing = slices.DeleteFunc(c.attackingNothing, func(id model.ObjectID) bool { return id == creature })
		w.Layers.Changed() // a view tells the defending player (611.3a)
	}
}
