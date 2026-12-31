package engine

import (
	"mtg-engine/engine/internal/damage"
	"mtg-engine/model"
)

func (g *asks) DealDamage(dealt []model.ProposedDamage) { damage.Deal(&g.world, g, dealt) }
