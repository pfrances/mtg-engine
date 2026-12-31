package engine

import (
	"mtg-engine/engine/internal/turnbased"
	"mtg-engine/model"
)

func (g *asks) PerformTurnBasedActions(s model.Step) { turnbased.Perform(&g.world, g, s) }

func (g *asks) EmptyManaPools() { turnbased.EmptyPools(&g.world) }
