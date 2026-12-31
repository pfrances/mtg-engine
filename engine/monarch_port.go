package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// monarchPort is what the monarch (engine/internal/monarch) asks of the game.
type monarchPort Game

func (g *monarchPort) InGame(p model.PlayerID) bool { return g.world.InGame(p) }
func (g *monarchPort) Active() model.PlayerID       { return g.world.Turn.Active() }
func (g *monarchPort) NextInGame(p model.PlayerID) model.PlayerID {
	return g.world.Players.NextInGame(p)
}
func (g *monarchPort) Tick() cardtext.Timestamp { return g.world.Layers.Tick() }
func (g *monarchPort) LayersChanged()           { g.world.Layers.Changed() }
func (g *monarchPort) BeginSimultaneous()       { g.world.Batch.Begin() }
func (g *monarchPort) EndSimultaneous()         { g.world.End((*asks)(g)) }
