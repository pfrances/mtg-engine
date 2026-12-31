package engine

import "mtg-engine/engine/internal/statebased"

func (g *asks) BeforePriority() (acted, triggered bool) {
	return statebased.BeforePriority(&g.world, g)
}

func (g *asks) PerformStateBasedActions() { statebased.PerformUntilNone(&g.world, g) }
