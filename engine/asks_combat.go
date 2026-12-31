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

func (g *asks) WithdrawDeclaration(p model.PlayerID) bool {
	return g.combat.Withdraw(&g.world, g, p)
}

func (g *asks) Declaring() bool { return g.combat.AwaitsDeclaration() }

func (g *asks) AttackersDeclared() bool { return g.combat.AttackersDeclared() }

func (g *asks) InFirstDamageStep() bool { return g.combat.InFirstDamageStep() }

func (g *asks) EndCombat() { g.combat.End(&g.world) }

func (g *asks) ForgetHistory(ended model.PlayerID, lapsed []model.PlayerID) {
	g.combat.ForgetHistory(ended, lapsed)
}

func (g *asks) BeginAttackDeclaration() { g.combat.BeginAttackDeclaration(&g.world, g) }

func (g *asks) BeginBlockDeclaration() { g.combat.BeginBlockDeclaration(&g.world, g) }

func (g *asks) BeginDamageStep() { g.combat.BeginDamageStep(&g.world) }

func (g *asks) DealCombatDamage() { g.combat.DealCombatDamage(&g.world, g) }
