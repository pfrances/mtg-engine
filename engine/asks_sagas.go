package engine

import (
	"mtg-engine/engine/internal/sagas"
	"mtg-engine/model"
)

func (g *asks) AddLoreCounters(p model.PlayerID) { sagas.AddLoreCounters(&g.world, g, p) }
