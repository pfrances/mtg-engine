package resolving

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// takesAction reports whether the controller of the ability on the stack takes the action of its effect, one they may do once each turn, and notes that they have (603.2h):
// they aren't asked once they have this turn, as a second ability of the two waiting finds, nor while the action can't be taken.
func takesAction(w *world.State, res Resolution, id model.ObjectID, purpose model.Purpose, can func(model.View) bool) bool {
	p := w.Controller(id)
	a := w.Objects.SourceAbility(id)
	if w.Objects.DoneIn(a, p, w.Turn.Number()) || !can(res) || !res.May(p, purpose) {
		return false
	}
	w.Objects.MarkDone(a, p, w.Turn.Number())
	return true
}
