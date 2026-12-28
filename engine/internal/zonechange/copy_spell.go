package zonechange

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// spellCopying is what putting a copy of a spell on the stack asks.
type spellCopying interface {
	cardMaking
	MarkCopy(c model.CardID)
	Entry(id model.ObjectID) *cardtext.Entry // its card's definition
	State(id model.ObjectID) layers.ObjectState
	zoneMoving
}

// CopySpell puts a copy of the spell on top of the stack under the player's control, who owns it (707.10, 112.2), and returns the object it is. The copy has the copiable
// values of the spell and the state it was put on the stack in, such as the face it was cast as (707.2), with the choices made casting it, as cast records them.
// A spell that has left the stack is copied as it last existed there (608.2h). The copy isn't cast.
func CopySpell(g spellCopying, id model.ObjectID, controller model.PlayerID, cast objects.CastRecord) model.ObjectID {
	enters := g.State(id)
	enters.Controller = controller
	c := g.NewCard(g.Entry(id), controller, false)
	g.MarkCopy(c)
	made := g.Add(objects.Spec{Zone: objects.ZoneNone, Controller: controller, Card: c, EnteredTurn: g.Number(), Timestamp: g.Tick()})
	return Move(g, objects.ZoneChange{ID: made, Enters: enters, Cast: cast}).Became
}
