package engine

import (
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/model"
)

func (g *asks) PayDeclarationCost(p model.PlayerID, cost model.ManaCost) error {
	return paying.PayDeclaration(&g.world, g, p, cost)
}

func (g *asks) Affording(p model.PlayerID) func(id model.ObjectID, pay payment.Payment, x int) bool {
	return paying.Affording(&g.world, g, p)
}

func (g *asks) AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int) {
	return paying.AffordingUpTo(&g.world, g, p)
}

func (g *asks) NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID {
	return paying.NameableToPay(&g.world, g, p, id, cost, x)
}

func (g *asks) AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID {
	return paying.AnnounceNamedToPay(&g.world, g, p, id, pay, x, about)
}

func (g *asks) AnnounceCounters(p model.PlayerID, id model.ObjectID, cost payment.Payment) payment.Payment {
	return paying.AnnounceCounters(&g.world, g, p, id, cost)
}

func (g *asks) CheckTap(id model.ObjectID) error {
	return paying.CheckTap(&g.world, g, id)
}

func (g *asks) CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable(&g.world, g, p, id, cost, x)
}

func (g *asks) ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal(&g.world, g, p, id, cost, x)
}

func (g *asks) PaySpellCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) {
	paying.PaySpellCost(&g.world, g, p, id, cost, x)
}

func (g *asks) PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) {
	paying.PayCost(&g.world, g, p, id, cost, x)
}

func (g *asks) CommanderIdentity(p model.PlayerID) (colors model.Colors, defined bool) {
	return paying.CommanderIdentity(&g.world, p)
}

func (g *asks) ImprovisableArtifacts(p model.PlayerID) []model.ObjectID {
	return paying.ImprovisableArtifacts(&g.world, p)
}
