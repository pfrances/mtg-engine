package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// discardingPort is the game as the discarding of cards from hands asks it.
type discardingPort Game

func (g *discardingPort) HandOf(p model.PlayerID) []model.ObjectID { return g.objects.Hand(p) }
func (g *discardingPort) MaximumHandSize(p model.PlayerID) model.HandSize {
	return g.effects.MaximumHandSize((*effectsPort)(g), p)
}
func (g *discardingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *discardingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}
func (g *discardingPort) BeginSimultaneous() { g.batch.Begin() }
func (g *discardingPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }
