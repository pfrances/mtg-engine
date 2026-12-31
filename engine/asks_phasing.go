package engine

import (
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/model"
)

func (g *asks) PhaseInUnder(p model.PlayerID) { phasing.PhaseInUnder(&g.world, g, p) }
