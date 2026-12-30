package resolving

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// onceActions is what an ability that reads "Do this only once each turn" asks as it resolves (603.2h): which ability of its source it is, and who has taken the action this turn.
type onceActions interface {
	Controller(id model.ObjectID) model.PlayerID
	SourceAbility(id model.ObjectID) objects.SourceAbility
	DoneThisTurn(a objects.SourceAbility, p model.PlayerID) bool
	MarkDone(a objects.SourceAbility, p model.PlayerID)
}

// takesAction reports whether the controller of the ability on the stack takes the action of its effect, one they may do once each turn, and notes that they have (603.2h):
// they aren't asked once they have this turn, as a second ability of the two waiting finds, nor while the action can't be taken.
func takesAction(g onceActions, res Resolution, id model.ObjectID, purpose model.Purpose, can func(model.View) bool) bool {
	p := g.Controller(id)
	a := g.SourceAbility(id)
	if g.DoneThisTurn(a, p) || !can(res) || !res.May(p, purpose) {
		return false
	}
	g.MarkDone(a, p)
	return true
}
