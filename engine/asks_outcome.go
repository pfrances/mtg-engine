package engine

import (
	"mtg-engine/model"
)

func (g *asks) Over() bool { return g.outcome.Over() }

func (g *asks) EndIfDecided() bool { return g.outcome.Decide(g.world.Players) }

func (g *asks) WinGame(p model.PlayerID) { g.outcome.Win(p) }

func (g *asks) DrawGame() { g.outcome.Draw() }
