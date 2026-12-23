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

func (g *activationPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *activationPort) LoyaltyActivatedTurn(id model.ObjectID) int {
	return g.objects.Object(id).LoyaltyActivatedTurn()
}

func (g *activationPort) SetLoyaltyActivatedTurn(id model.ObjectID, turn int) {
	g.objects.SetLoyaltyActivatedTurn(id, turn)
}
func (g *activationPort) SetX(id model.ObjectID, x int) { g.objects.SetX(id, x) }
func (g *activationPort) SetPaid(id model.ObjectID, paid []model.ObjectID) {
	g.objects.SetPaid(id, paid)
}

func (g *activationPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *activationPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}
func (g *activationPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}
func (g *activationPort) Exists(id model.ObjectID) bool      { return g.objects.Exists(id) }
func (g *activationPort) IsPhasedOut(id model.ObjectID) bool { return g.objects.IsPhasedOut(id) }

func (g *activationPort) LandsPlayed(p model.PlayerID) int { return g.players.LandsPlayed(p) }
func (g *activationPort) PlayedLand(p model.PlayerID)      { g.players.PlayedLand(p) }

func (g *activationPort) Active() model.PlayerID { return g.turn.Active() }
func (g *activationPort) Number() int            { return g.turn.Number() }
func (g *activationPort) HasPriority(p model.PlayerID) bool {
	return g.turn.HasPriority((*turnPort)(g), p)
}
func (g *activationPort) CanActAtSorcerySpeed(p model.PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *activationPort) RetainPriority() { g.turn.RetainPriority((*turnPort)(g)) }

func (g *activationPort) PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return zonechange.PutAbility((*zoneChangesPort)(g), source, ability, controller)
}

func (g *activationPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

func (g *activationPort) Options(a model.Announcement, source model.ObjectID, you model.PlayerID, x int) Options {
	return targeting.Options((*targetingPort)(g), a, source, layers.ObjectState{}, you, x)
}

func (g *activationPort) Label(id model.ObjectID) string { return label((*Game)(g), id) }
func (g *activationPort) Announce(source model.ObjectID, a *cardtext.ActivatedDef, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) {
	return targeting.Announce((*targetingPort)(g), source, layers.ObjectState{}, a, x, modes, targets, division, p)
}

func (g *activationPort) CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int) {
	return paying.AffordingUpTo((*payingPort)(g), p)
}

func (g *activationPort) PayableLife(p model.PlayerID) int {
	return g.players.PayableLife((*playersPort)(g), p)
}

func (g *activationPort) NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID {
	return paying.NameableToPay((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) AnnounceCounters(p model.PlayerID, id model.ObjectID, cost payment.Payment) payment.Payment {
	return paying.AnnounceCounters((*payingPort)(g), p, id, cost)
}

func (g *activationPort) ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) {
	paying.PayCost((*payingPort)(g), p, id, cost, x)
}

func (g *activationPort) CastingRulesIn(effects []rules.Effect) *castingRules {
	return g.castRules.castingRulesIn((*castRulesPort)(g), effects)
}

func (g *activationPort) LandFaces(cc *castCtx) []model.Form {
	return g.castRules.landFaces((*castRulesPort)(g), cc)
}
func (g *activationPort) FormsFrom(id model.ObjectID) []model.Form {
	return g.castRules.formsFrom((*castRulesPort)(g), id)
}

func (g *activationPort) SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	targeting.SetChoices((*targetingPort)(g), id, modes, targets, division)
}

func (g *activationPort) RulesEffects() []rules.Effect { return rules.EffectsInForce((*rulesPort)(g)) }

func (g *activationPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *activationPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}
func (g *activationPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *activationPort) Name(id model.ObjectID) string      { return (*Game)(g).Name(id) }
func (g *activationPort) Choose(c Choice) []Option           { return (*Game)(g).choose(c) }

func (g *activationPort) ChooseAnnounced(id model.ObjectID, o Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	return targeting.ChooseAnnounced((*targetingPort)(g), id, o, p)
}

func (g *activationPort) CheckTap(id model.ObjectID) error {
	return paying.CheckTap((*payingPort)(g), id)
}

func (g *activationPort) AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID {
	return paying.AnnounceNamedToPay((*payingPort)(g), p, id, cost, x)
}
