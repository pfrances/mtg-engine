package engine

import (
	"mtg-engine/model"
)

func (g *asks) CollectTriggered(events []model.Event) {
	g.triggers.CollectTriggered(&g.world, g, events)
}

func (g *asks) LookBackAtPermanents() { g.triggers.LookBackAtPermanents(&g.world) }

func (g *asks) ExiledAfterwards(permanents []model.ObjectID) {
	g.triggers.ExiledAfterwards(permanents)
}

func (g *asks) CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility) {
	g.triggers.CreateDelayed(&g.world, g, source, controller, a)
}

func (g *asks) CollectStateTriggers() {
	g.triggers.CollectStateTriggers(&g.world, g)
}

func (g *asks) KeptRevealed(card model.ObjectID) bool {
	return g.triggers.KeepsRevealed(&g.world, card)
}

func (g *asks) WaitingTriggers() int { return g.triggers.WaitingCount() }

func (g *asks) ForgetTriggersBetween(from, to int) { g.triggers.ForgetBetween(&g.world, from, to) }

func (g *asks) ChapterAbilityPending(id model.ObjectID) bool {
	return g.triggers.ChapterPending(&g.world, id)
}

func (g *asks) PutTriggersOnStack(order []model.PlayerID) bool {
	return g.triggers.PutTriggersOnStack(&g.world, g, order)
}

func (g *asks) TriggerReflexive(source model.ObjectID, you model.PlayerID, reflexive model.ReflexiveTriggering) {
	g.triggers.TriggerReflexive(&g.world, g, source, you, reflexive)
}

func (g *asks) CeaseWaitingTriggers() { g.triggers.CeaseWaiting() }

func (g *asks) EndThisTurnAbilities() { g.triggers.EndThisTurnAbilities() }

func (g *asks) EndThisCombatAbilities() { g.triggers.EndThisCombatAbilities() }

func (g *asks) EndUntilNextTurnAbilities(p model.PlayerID) { g.triggers.EndUntilNextTurnAbilities(p) }
