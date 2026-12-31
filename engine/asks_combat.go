package engine

import (
	"mtg-engine/model"
)

func (g *asks) RemoveFromCombat(id model.ObjectID) {
	g.combat.RemoveFromCombat((*combatPort)(g), id)
}

func (g *asks) RemoveLeaverFromCombat(id model.ObjectID) {
	g.combat.RemoveAsItLeaves((*combatPort)(g), id)
}

func (g *asks) NoteCombatDamaged(p model.PlayerID, source model.ObjectID) {
	g.combat.NoteDamaged(p, source)
}

func (g *asks) RemoveWhatStoppedBeing() { g.combat.RemoveWhatStoppedBeing((*combatPort)(g)) }
