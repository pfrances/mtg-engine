package engine

import (
	"mtg-engine/engine/internal/discarding"
	"mtg-engine/model"
)

func (g *asks) Discard(ids ...model.ObjectID) {
	discarding.Cards(&g.world, g, model.DiscardCauseCost, ids...)
}

func (g *asks) DiscardToHandSize(p model.PlayerID) { discarding.ToMaximumHandSize(&g.world, g, p) }
