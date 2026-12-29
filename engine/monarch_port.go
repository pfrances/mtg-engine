package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// monarchPort is what the monarch (engine/internal/monarch) asks of the game.
type monarchPort Game

func (g *monarchPort) InGame(p model.PlayerID) bool { return g.players.InGame(p) }
func (g *monarchPort) Active() model.PlayerID       { return g.turn.Active() }
func (g *monarchPort) NextInGame(p model.PlayerID) model.PlayerID {
	return g.players.NextInGame(p)
}
func (g *monarchPort) Tick() cardtext.Timestamp { return g.layers.Tick() }
func (g *monarchPort) LayersChanged()           { g.layers.Changed() }
func (g *monarchPort) BeginSimultaneous()       { g.batch.Begin() }
func (g *monarchPort) EndSimultaneous()         { g.batch.End((*batchPort)(g)) }
