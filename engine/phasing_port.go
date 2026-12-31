package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// phasingPort is the game as the phasing of permanents asks it.
type phasingPort Game

func (g *phasingPort) Exists(id model.ObjectID) bool { return g.world.Objects.Exists(id) }
func (g *phasingPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *phasingPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *phasingPort) PhasedOut() []model.ObjectID   { return g.world.PhasedOut() }
func (g *phasingPort) PhasedStatus(id model.ObjectID) objects.PhasedOutStatus {
	return g.world.Objects.Object(id).Phased()
}
func (g *phasingPort) AttachedTo(id model.ObjectID) model.ObjectID {
	return g.world.Objects.Object(id).AttachedTo
}
func (g *phasingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *phasingPort) PhaseOut(id model.ObjectID)                  { g.world.Objects.PhaseOut([]model.ObjectID{id}) }
func (g *phasingPort) PhaseIn(id model.ObjectID)                   { g.world.Objects.PhaseIn([]model.ObjectID{id}) }
func (g *phasingPort) SetPhased(id model.ObjectID, s objects.PhasedOutStatus) {
	g.world.Objects.SetPhased(id, s)
}
func (g *phasingPort) RemoveFromCombat(id model.ObjectID) {
	g.combat.RemoveFromCombat((*combatPort)(g), id)
}
func (g *phasingPort) Unattach(id model.ObjectID) { attaching.Unattach((*attachingPort)(g), id) }
func (g *phasingPort) BeginSimultaneous()         { g.world.Batch.Begin() }
func (g *phasingPort) LayersChanged()             { g.world.Layers.Changed() }
func (g *phasingPort) EndSimultaneous()           { g.world.End((*asks)(g)) }
