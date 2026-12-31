package engine

import (
	"mtg-engine/model"
)

func (g *asks) RemoveFromCombat(id model.ObjectID) {
	g.combat.RemoveFromCombat(&g.world, id)
}

func (g *asks) RemoveLeaverFromCombat(id model.ObjectID) {
	g.combat.RemoveAsItLeaves(&g.world, id)
}

func (g *asks) NoteCombatDamaged(p model.PlayerID, source model.ObjectID) {
	g.combat.NoteDamaged(p, source)
}

func (g *asks) RemoveWhatStoppedBeing() { g.combat.RemoveWhatStoppedBeing(&g.world) }
