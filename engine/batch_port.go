package engine

import (
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// batchPort is the game as its batch of events asks it.
type batchPort Game

func (g *batchPort) Unwinding() bool { return g.driver.stopping }
func (g *batchPort) CollectTriggered(events []model.Event) {
	g.triggers.CollectTriggered((*triggersPort)(g), events)
}
func (g *batchPort) NoteEntered(events []model.Event) {
	g.permanents.NoteEntered((*permanentsPort)(g), events)
}
func (g *batchPort) NoteLeft(events []model.Event) []model.ObjectID {
	return g.permanents.NoteLeft((*permanentsPort)(g), events)
}
func (g *batchPort) CollectStateTriggers() {
	g.triggers.CollectStateTriggers((*triggersPort)(g))
}
func (g *batchPort) UnattachFrom(hosts []model.ObjectID) {
	attaching.UnattachFrom((*attachingPort)(g), hosts)
}
func (g *batchPort) Changes() int { return g.layers.Changes() }
func (g *batchPort) BatchCloses() { g.effects.BatchCloses((*effectsPort)(g)) }

func (g *batchPort) NoteControlChanges() []objects.Controlled {
	return g.permanents.NoteControlChanges((*permanentsPort)(g))
}

func (g *batchPort) RemoveFromCombat(id model.ObjectID) {
	g.combat.RemoveFromCombat((*combatPort)(g), id)
}
func (g *batchPort) RemoveWhatStoppedBeing() { g.combat.RemoveWhatStoppedBeing((*combatPort)(g)) }

func (g *batchPort) ReturnWhatLeftUntil() { zonechange.ReturnWhatLeftUntil((*zoneChangesPort)(g)) }

func (g *batchPort) ExileWhatLeftPlayersControl(changed []objects.Controlled) {
	leaving.ExileWhatLeftPlayersControl((*leavingPort)(g), changed)
}
