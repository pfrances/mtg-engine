package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
)

// settlingPort is the game as settling asks it.
type settlingPort Game

func (g *settlingPort) Changes() int { return g.layers.Changes() }
func (g *settlingPort) BatchCloses() { g.effects.endAt((*effectsPort)(g), batchCloses()) }

func (g *settlingPort) ControlChanged() bool { return g.layers.Summary((*layersPort)(g)).Control }
func (g *settlingPort) RecomputeControl(what string) {
	g.layers.RecomputeControl((*layersPort)(g), what)
}

func (g *settlingPort) BattlefieldLayers() []layers.Row {
	return g.layers.BattlefieldLayers((*layersPort)(g))
}

func (g *settlingPort) GivenWhilePhasedOut(id ObjectID) (PlayerID, bool) {
	return g.layers.GivenWhilePhasedOut((*layersPort)(g), id)
}

func (g *settlingPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *settlingPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layersPort)(g), id)
}

func (g *settlingPort) IsPermanent(id ObjectID) bool       { return g.objects.Permanent(id) != nil }
func (g *settlingPort) IsPhasedOut(id ObjectID) bool       { return g.objects.IsPhasedOut(id) }
func (g *settlingPort) RawController(id ObjectID) PlayerID { return g.objects.Object(id).Controller }
func (g *settlingPort) SetEnteredTurn(id ObjectID, turn int) {
	g.objects.SetEnteredTurn(id, turn)
}

func (g *settlingPort) HasLeft(p PlayerID) bool      { return g.players.HasLeft(p) }
func (g *settlingPort) Number() int                  { return g.turn.Number() }
func (g *settlingPort) RemoveFromCombat(id ObjectID) { g.combat.RemoveFromCombat(id) }
func (g *settlingPort) RemoveWhatStoppedBeing()      { g.combat.RemoveWhatStoppedBeing((*combatPort)(g)) }

func (g *settlingPort) RecomputesControlChanges() bool {
	return (*Game)(g).recomputes(&g.sampled.controlChanges)
}

func (g *settlingPort) ExileWhatLeftPlayersControl(was []controlled) {
	g.leaving.exileWhatLeftPlayersControl((*leavingPort)(g), was)
}

func (g *settlingPort) KnowTogether(ids []ObjectID) {
	g.zoneChanges.knowTogether((*zoneChangesPort)(g), ids)
}
func (g *settlingPort) Exile(id ObjectID) {
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
}

func (g *settlingPort) ExilePhasedOut(id ObjectID) {
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}, OfPhasedOut: true})
}
