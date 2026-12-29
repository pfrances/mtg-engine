package engine

import "mtg-engine/model"

// monarchPort is what the monarch (engine/internal/monarch) asks of the game.
type monarchPort Game

func (g *monarchPort) InGame(p model.PlayerID) bool { return g.players.InGame(p) }
func (g *monarchPort) LayersChanged()               { g.layers.Changed() }
func (g *monarchPort) BeginSimultaneous()           { g.batch.Begin() }
func (g *monarchPort) EndSimultaneous()             { g.batch.End((*batchPort)(g)) }
