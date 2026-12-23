package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// phasingPort is the game as the phasing of permanents asks it.
type phasingPort Game

func (g *phasingPort) Exists(id model.ObjectID) bool      { return g.objects.Exists(id) }
func (g *phasingPort) IsPermanent(id model.ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *phasingPort) Zone(id model.ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *phasingPort) Battlefield() []model.ObjectID      { return g.objects.Battlefield() }
func (g *phasingPort) PhasedOut() []model.ObjectID        { return g.objects.PhasedOut() }
func (g *phasingPort) PhasedStatus(id model.ObjectID) objects.PhasedOutStatus {
	return g.objects.Object(id).Phased()
}
func (g *phasingPort) AttachedTo(id model.ObjectID) model.ObjectID {
	return g.objects.Object(id).AttachedTo
}
func (g *phasingPort) Controller(id model.ObjectID) model.PlayerID { return (*Game)(g).controller(id) }
func (g *phasingPort) PhaseOut(id model.ObjectID)                  { g.objects.PhaseOut([]model.ObjectID{id}) }
func (g *phasingPort) PhaseIn(id model.ObjectID)                   { g.objects.PhaseIn([]model.ObjectID{id}) }
func (g *phasingPort) SetPhased(id model.ObjectID, s objects.PhasedOutStatus) {
	g.objects.SetPhased(id, s)
}
func (g *phasingPort) RemoveFromCombat(id model.ObjectID) { g.combat.RemoveFromCombat(id) }
func (g *phasingPort) Unattach(id model.ObjectID)         { attaching.Unattach((*attachingPort)(g), id) }
func (g *phasingPort) BeginSimultaneous()                 { g.batch.Begin() }
func (g *phasingPort) LayersChanged()                     { g.layers.Changed() }
func (g *phasingPort) EndSimultaneous()                   { g.batch.End((*batchPort)(g)) }
