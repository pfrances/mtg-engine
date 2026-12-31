package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/model"
)

func (g *asks) ActivationAllowance(p model.PlayerID) func(model.ObjectID) bool {
	return activating.Allowance(&g.world, p)
}
