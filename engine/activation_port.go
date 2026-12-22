package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// activationPort is the game as the activation of abilities and the playing of lands ask it.
type activationPort Game

func (g *activationPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *activationPort) LoyaltyActivatedTurn(id ObjectID) int {
	return g.objects.Object(id).LoyaltyActivatedTurn()
}

func (g *activationPort) SetLoyaltyActivatedTurn(id ObjectID, turn int) {
	g.objects.SetLoyaltyActivatedTurn(id, turn)
}
func (g *activationPort) SetX(id ObjectID, x int)              { g.objects.SetX(id, x) }
func (g *activationPort) SetPaid(id ObjectID, paid []ObjectID) { g.objects.SetPaid(id, paid) }

func (g *activationPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *activationPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}
func (g *activationPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *activationPort) Controls(p PlayerID, id ObjectID) bool {
	return g.permanents.Controls((*permanentsPort)(g), p, id)
}

func (g *activationPort) LandsPlayed(p PlayerID) int { return g.players.LandsPlayed(p) }
func (g *activationPort) PlayedLand(p PlayerID)      { g.players.PlayedLand(p) }

func (g *activationPort) Active() PlayerID            { return g.turn.Active() }
func (g *activationPort) Number() int                 { return g.turn.Number() }
func (g *activationPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *activationPort) CanActAtSorcerySpeed(p PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *activationPort) RetainPriority() { g.turn.RetainPriority((*turnPort)(g)) }

func (g *activationPort) PutAbility(source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID {
	return zonechange.PutAbility((*zoneChangesPort)(g), source, ability, controller)
}

func (g *activationPort) Move(m objects.ZoneMove) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

func (g *activationPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *activationPort) Options(a model.Announcement, source ObjectID, you PlayerID, x int) Options {
	return targeting.Options((*targetingPort)(g), a, source, you, x)
}

func (g *activationPort) Label(id ObjectID) string { return label((*Game)(g), id) }
func (g *activationPort) Announce(source ObjectID, a *cardtext.ActivatedDef, x int, modes []int, targets [][]Target, p PlayerID) ([]int, error) {
	return targeting.Announce((*targetingPort)(g), source, a, x, modes, targets, p)
}

func (g *activationPort) CheckAffordable(p PlayerID, id ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) NameableToPay(p PlayerID, id ObjectID, cost payment.Payment, x int) []ObjectID {
	return paying.NameableToPay((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) AnnounceCounters(p PlayerID, id ObjectID, cost payment.Payment) payment.Payment {
	return paying.AnnounceCounters((*payingPort)(g), p, id, cost)
}

func (g *activationPort) ReadyProposal(p PlayerID, id ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) PayCost(p PlayerID, id ObjectID, cost payment.Payment, x int) {
	paying.PayCost((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) LandFaces(cc *castCtx) []model.Form {
	return g.castRules.landFaces((*castRulesPort)(g), cc)
}
func (g *activationPort) FormsFrom(id ObjectID) []model.Form {
	return g.castRules.formsFrom((*castRulesPort)(g), id)
}

func (g *activationPort) SetChoices(id ObjectID, modes []int, targets [][]Target) {
	targeting.SetChoices((*targetingPort)(g), id, modes, targets)
}

func (g *activationPort) RulesEffects() []rules.Effect { return rules.EffectsInForce((*rulesPort)(g)) }

func (g *activationPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *activationPort) Lazy(id ObjectID) rules.LazyObject { return rules.Lazy((*rulesPort)(g), id) }
func (g *activationPort) CheckInGame(p PlayerID) error      { return (*Game)(g).checkInGame(p) }
func (g *activationPort) Name(id ObjectID) string           { return (*Game)(g).Name(id) }
