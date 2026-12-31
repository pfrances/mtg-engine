package engine

import (
	"mtg-engine/model"
)

func (g *asks) CanApply(source model.ObjectID, r model.ScopedRulesMod) bool {
	return g.casting.CheckRule((*castingPort)(g), source, r)
}
