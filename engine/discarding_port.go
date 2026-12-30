package engine

import (
	"math/rand/v2"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// discardingPort is the game as the discarding of cards from hands asks it.
type discardingPort Game

func (g *discardingPort) HandOf(p model.PlayerID) []model.ObjectID { return g.objects.Hand(p) }
func (g *discardingPort) Reveal(ids []model.ObjectID)              { g.knowledge.Reveal((*knowingPort)(g), ids) }
func (g *discardingPort) MaximumHandSize(p model.PlayerID) model.HandSize {
	return g.effects.MaximumHandSize((*effectsPort)(g), p)
}
func (g *discardingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
func (g *discardingPort) Random() *rand.Rand                       { return g.rng }
func (g *discardingPort) Owner(id model.ObjectID) model.PlayerID   { return g.objects.Owner(id) }
func (g *discardingPort) ArrangeTop(p model.PlayerID, ids []model.ObjectID) {
	g.objects.ArrangeTop(p, ids)
}
func (g *discardingPort) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll((*zoneChangesPort)(g), ms)
}
func (g *discardingPort) Number() int { return g.turn.Number() }
func (g *discardingPort) MarkDiscarded(id model.ObjectID, turn int) {
	g.objects.MarkDiscarded(id, turn)
}
