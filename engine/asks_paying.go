package engine

import (
	"mtg-engine/engine/internal/paying"
	"mtg-engine/model"
)

func (g *asks) PayAttackCost(p model.PlayerID, cost model.ManaCost) error {
	return paying.PayDeclaration((*payingPort)(g), p, cost)
}
