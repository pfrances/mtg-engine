package engine

import (
	"mtg-engine/model"
)

func (g *asks) GainLife(p model.PlayerID, n int) {
	g.world.Players.GainLife((*playersPort)(g), p, n)
}

func (g *asks) LoseLife(p model.PlayerID, n int) {
	g.world.Players.LoseLife((*playersPort)(g), p, n)
}
