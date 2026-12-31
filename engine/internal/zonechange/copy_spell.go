package zonechange

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// CopySpell puts a copy of the spell on top of the stack under the player's control, who owns it (707.10, 112.2), and returns the object it is. The copy has the copiable
// values of the spell and the state it was put on the stack in, such as the face it was cast as (707.2), with the choices made casting it, as cast records them. Those of a face-down spell
// are its face-down characteristics and no more, so that the copy has nothing of the card face up either.
// A spell that has left the stack is copied as it last existed there (608.2h). The copy isn't cast.
func CopySpell(w *world.State, g Asks, id model.ObjectID, controller model.PlayerID, cast objects.CastRecord) model.ObjectID {
	enters := w.Objects.Object(id).ObjectState
	enters.Controller = controller
	if face, down := enters.Facing.DownFace(); down {
		enters.CopiedFace = face // 707.2
	}
	c := w.Objects.NewCard(w.Objects.Entry(id), controller, false)
	w.Objects.MarkCopy(c)
	made := w.Objects.Add(objects.Spec{Zone: objects.ZoneNone, Controller: controller, Card: c, EnteredTurn: w.Turn.Number(), Timestamp: w.Layers.Tick()})
	return Move(w, g, objects.ZoneChange{ID: made, Enters: enters, Cast: cast}).Became
}
