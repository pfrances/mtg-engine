package engine

import (
	"mtg-engine/engine/internal/lifechange"
	"mtg-engine/model"
)

func (g *asks) GainLife(p model.PlayerID, n int) {
	lifechange.Gain(&g.world, g, p, n)
}

func (g *asks) LoseLife(p model.PlayerID, n int) {
	lifechange.Lose(&g.world, g, p, n)
}
