package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// leavingPort is the game as players leaving it, and the exile of what one who left would be left controlling, ask it.
type leavingPort Game

func (g *leavingPort) Library(p model.PlayerID) []model.ObjectID { return g.world.Objects.Library(p) }
func (g *leavingPort) Hand(p model.PlayerID) []model.ObjectID    { return g.world.Objects.Hand(p) }
func (g *leavingPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.world.Graveyard(p)
}

func (g *leavingPort) CommandZone(p model.PlayerID) []model.ObjectID {
	return g.world.Objects.CommandZone(p)
}
func (g *leavingPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *leavingPort) PhasedOut() []model.ObjectID   { return g.world.PhasedOut() }
func (g *leavingPort) Stack() []model.ObjectID       { return g.world.Objects.Stack() }
func (g *leavingPort) Exiled() []model.ObjectID      { return g.world.Objects.Exiled() }

func (g *leavingPort) Owner(id model.ObjectID) model.PlayerID { return g.world.Owner(id) }
func (g *leavingPort) IsAbility(id model.ObjectID) bool       { return g.world.Objects.IsAbility(id) }
func (g *leavingPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *leavingPort) IsPhasedOut(id model.ObjectID) bool { return g.world.Objects.IsPhasedOut(id) }

func (g *leavingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *leavingPort) ControlledBy(p model.PlayerID) []model.ObjectID {
	return permanents.ControlledBy(&g.world, p)
}

func (g *leavingPort) PhasedOutController(id model.ObjectID) model.PlayerID {
	return g.world.Layers.PhasedOutController((*layersPort)(g), id)
}

func (g *leavingPort) SetController(id model.ObjectID, p model.PlayerID) {
	g.world.Objects.SetController(id, p)
}

func (g *leavingPort) HasLeft(p model.PlayerID) bool { return g.world.Players.HasLeft(p) }
func (g *leavingPort) Leave(p model.PlayerID)        { g.world.Players.Leave(p) }

func (g *leavingPort) EndEffectsOfLeaving(p model.PlayerID) {
	g.world.Effects.EndAt((*effectsPort)(g), continuous.LeftGame(p))
}
func (g *leavingPort) PassMonarch()       { g.monarch.Pass((*monarchPort)(g)) }
func (g *leavingPort) LayersChanged()     { g.world.Layers.Changed() }
func (g *leavingPort) BeginSimultaneous() { g.world.Batch.Begin() }
func (g *leavingPort) EndSimultaneous()   { g.world.End((*asks)(g)) }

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
	zonechange.KnowTogether(&g.world, ids)
}

func (g *leavingPort) RemoveObject(id model.ObjectID) {
	zonechange.RemoveObject(&g.world, (*asks)(g), id)
}

func (g *leavingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move(&g.world, (*asks)(g), m)
}
