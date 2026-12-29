package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// leavingPort is the game as players leaving it, and the exile of what one who left would be left controlling, ask it.
type leavingPort Game

func (g *leavingPort) Library(p model.PlayerID) []model.ObjectID { return g.objects.Library(p) }
func (g *leavingPort) Hand(p model.PlayerID) []model.ObjectID    { return g.objects.Hand(p) }
func (g *leavingPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.objects.Graveyard(p)
}

func (g *leavingPort) CommandZone(p model.PlayerID) []model.ObjectID {
	return g.objects.CommandZone(p)
}
func (g *leavingPort) Battlefield() []model.ObjectID { return g.objects.Battlefield() }
func (g *leavingPort) PhasedOut() []model.ObjectID   { return g.objects.PhasedOut() }
func (g *leavingPort) Stack() []model.ObjectID       { return g.objects.Stack() }
func (g *leavingPort) Exiled() []model.ObjectID      { return g.objects.Exiled() }

func (g *leavingPort) Owner(id model.ObjectID) model.PlayerID { return g.objects.Owner(id) }
func (g *leavingPort) IsAbility(id model.ObjectID) bool       { return g.objects.IsAbility(id) }
func (g *leavingPort) IsPermanent(id model.ObjectID) bool {
	return g.objects.Permanent(id) != nil
}
func (g *leavingPort) IsPhasedOut(id model.ObjectID) bool { return g.objects.IsPhasedOut(id) }

func (g *leavingPort) Controller(id model.ObjectID) model.PlayerID { return (*Game)(g).controller(id) }
func (g *leavingPort) ControlledBy(p model.PlayerID) []model.ObjectID {
	return g.permanents.ControlledBy((*permanentsPort)(g), p)
}

func (g *leavingPort) PhasedOutController(id model.ObjectID) model.PlayerID {
	return g.layers.PhasedOutController((*layersPort)(g), id)
}

func (g *leavingPort) SetController(id model.ObjectID, p model.PlayerID) {
	g.objects.SetController(id, p)
}

func (g *leavingPort) HasLeft(p model.PlayerID) bool { return g.players.HasLeft(p) }
func (g *leavingPort) Leave(p model.PlayerID)        { g.players.Leave(p) }

func (g *leavingPort) EndEffectsOfLeaving(p model.PlayerID) {
	g.effects.EndAt((*effectsPort)(g), continuous.LeftGame(p))
}
func (g *leavingPort) PassMonarch()       { g.monarch.Pass((*monarchPort)(g)) }
func (g *leavingPort) LayersChanged()     { g.layers.Changed() }
func (g *leavingPort) BeginSimultaneous() { g.batch.Begin() }
func (g *leavingPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *leavingPort) CollectTriggered(events []model.Event) {
	g.triggers.CollectTriggered((*triggersPort)(g), events)
}

func (g *leavingPort) LookBackAtPermanents() {
	g.triggers.LookBackAtPermanents((*triggersPort)(g))
}

func (g *leavingPort) ExiledAfterwards(permanents []model.ObjectID) {
	g.triggers.ExiledAfterwards(permanents)
}

func (g *leavingPort) KnowTogether(ids []model.ObjectID) {
	zonechange.KnowTogether((*zoneChangesPort)(g), ids)
}

func (g *leavingPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject((*zoneChangesPort)(g), id)
}

func (g *leavingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}
