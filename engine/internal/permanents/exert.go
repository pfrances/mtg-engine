package permanents

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Exert has player p exert the permanent, which is on the battlefield, as no other object can be (701.43c): it won't untap during p's next untap step (701.43a), whether or not it is tapped
// or was exerted already, each time's effect ending in that same step (701.43b).
func (*Permanents) Exert(w *world.State, g Asks, p model.PlayerID, id model.ObjectID) {
	w.Objects.SetExertedTurn(id, w.Turn.Number())
	g.CreateEffect(id, p, model.Next(model.UntilEndOfGame), model.Continuous{
		Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{id}, Mod: model.DoesntUntap{InYourUntapStep: true}}},
	})
	w.Record(model.Exerted{Object: id, Player: p}, g)
}
