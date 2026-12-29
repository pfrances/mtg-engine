package permanents

import "mtg-engine/model"

// exerting is what exerting a permanent asks (701.43).
type exerting interface {
	SetExerted(id model.ObjectID) // during the turn under way
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous)
	Record(e model.Event)
}

// Exert has player p exert the permanent, which is on the battlefield, as no other object can be (701.43c): it won't untap during p's next untap step (701.43a), whether or not it is tapped
// or was exerted already, each time's effect ending in that same step (701.43b).
func (*Permanents) Exert(g exerting, p model.PlayerID, id model.ObjectID) {
	g.SetExerted(id)
	g.CreateEffect(id, p, model.Next(model.UntilEndOfGame), model.Continuous{
		Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{id}, Mod: model.DoesntUntap{InYourUntapStep: true}}},
	})
	g.Record(model.Exerted{Object: id, Player: p})
}
