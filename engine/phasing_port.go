package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// phasingPort is the game as the phasing of permanents asks it.
type phasingPort Game

func (g *phasingPort) Exists(id ObjectID) bool      { return g.objects.Exists(id) }
func (g *phasingPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *phasingPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *phasingPort) Battlefield() []ObjectID      { return g.objects.Battlefield() }
func (g *phasingPort) PhasedOut() []ObjectID        { return g.objects.PhasedOut() }
func (g *phasingPort) PhasedStatus(id ObjectID) objects.PhasedOutStatus {
	return g.objects.Object(id).Phased()
}
func (g *phasingPort) AttachedTo(id ObjectID) ObjectID                  { return g.objects.Object(id).AttachedTo }
func (g *phasingPort) Controller(id ObjectID) PlayerID                  { return (*Game)(g).controller(id) }
func (g *phasingPort) PhaseOut(id ObjectID)                             { g.objects.PhaseOut([]ObjectID{id}) }
func (g *phasingPort) PhaseIn(id ObjectID)                              { g.objects.PhaseIn([]ObjectID{id}) }
func (g *phasingPort) SetPhased(id ObjectID, s objects.PhasedOutStatus) { g.objects.SetPhased(id, s) }
func (g *phasingPort) RemoveFromCombat(id ObjectID)                     { g.combat.RemoveFromCombat(id) }
func (g *phasingPort) Unattach(id ObjectID)                             { attaching.Unattach((*attachingPort)(g), id) }
func (g *phasingPort) BeginSimultaneous()                               { g.batch.begin() }
func (g *phasingPort) LayersChanged()                                   { g.settling.layersChanged((*settlingPort)(g)) }
func (g *phasingPort) EndSimultaneous()                                 { g.batch.end((*batchPort)(g)) }
