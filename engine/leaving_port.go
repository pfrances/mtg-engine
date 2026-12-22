package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// leavingPort is the game as players leaving it, and the exile of what one who left would be left controlling, ask it.
type leavingPort Game

func (g *leavingPort) Library(p PlayerID) []ObjectID { return g.objects.Library(p) }
func (g *leavingPort) Hand(p PlayerID) []ObjectID    { return g.objects.Hand(p) }
func (g *leavingPort) Graveyard(p PlayerID) []ObjectID {
	return g.objects.Graveyard(p)
}

func (g *leavingPort) CommandZone(p PlayerID) []ObjectID {
	return g.objects.CommandZone(p)
}
func (g *leavingPort) Battlefield() []ObjectID { return g.objects.Battlefield() }
func (g *leavingPort) PhasedOut() []ObjectID   { return g.objects.PhasedOut() }
func (g *leavingPort) Stack() []ObjectID       { return g.objects.Stack() }
func (g *leavingPort) Exiled() []ObjectID      { return g.objects.Exiled() }

func (g *leavingPort) Owner(id ObjectID) PlayerID { return g.objects.Owner(id) }
func (g *leavingPort) IsAbility(id ObjectID) bool { return g.objects.IsAbility(id) }
func (g *leavingPort) IsPermanent(id ObjectID) bool {
	return g.objects.Permanent(id) != nil
}
func (g *leavingPort) IsPhasedOut(id ObjectID) bool { return g.objects.IsPhasedOut(id) }

func (g *leavingPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *leavingPort) ControlledBy(p PlayerID) []ObjectID {
	return g.permanents.ControlledBy((*permanentsPort)(g), p)
}

func (g *leavingPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layersPort)(g), id)
}

func (g *leavingPort) SetController(id ObjectID, p PlayerID) { g.objects.SetController(id, p) }

func (g *leavingPort) HasLeft(p PlayerID) bool { return g.players.HasLeft(p) }
func (g *leavingPort) Leave(p PlayerID)        { g.players.Leave(p) }

func (g *leavingPort) EndEffectsOfLeaving(p PlayerID) {
	g.effects.EndAt((*effectsPort)(g), continuous.LeftGame(p))
}
func (g *leavingPort) LayersChanged()     { g.layers.Changed() }
func (g *leavingPort) BeginSimultaneous() { g.batch.Begin() }
func (g *leavingPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *leavingPort) KnowTogether(ids []ObjectID) {
	zonechange.KnowTogether((*zoneChangesPort)(g), ids)
}

func (g *leavingPort) RemoveObject(id ObjectID) {
	zonechange.RemoveObject((*zoneChangesPort)(g), id)
}

func (g *leavingPort) Move(m objects.ZoneMove) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}
