package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/counters"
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

// activatingPort is the game as the activation of abilities, the playing of lands, the suspending of cards and the turning of permanents face up ask it.
type activatingPort Game

func (g *activatingPort) Chosen(c choices.Choice) []int     { return (*Game)(g).chosen(c) }
func (g *activatingPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *activatingPort) LoyaltyActivatedTurn(id model.ObjectID) int {
	return g.world.Objects.Object(id).LoyaltyActivatedTurn()
}

func (g *activatingPort) SetLoyaltyActivatedTurn(id model.ObjectID, turn int) {
	g.world.Objects.SetLoyaltyActivatedTurn(id, turn)
}
func (g *activatingPort) ActivatedIn(id model.ObjectID, k cardtext.AbilityKey, turn int) bool {
	return g.world.Objects.UsedIn(id, k, turn)
}

func (g *activatingPort) MarkActivated(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	g.world.Objects.MarkUsed(id, k, turn)
}
func (g *activatingPort) SetX(id model.ObjectID, x int) { g.world.Objects.SetX(id, x) }
func (g *activatingPort) SetPaid(id model.ObjectID, paid []model.ObjectID) {
	g.world.Objects.SetPaid(id, paid)
}

func (g *activatingPort) Facing(id model.ObjectID) layers.Facing {
	return g.world.Objects.Object(id).Facing
}
func (g *activatingPort) SetFacing(id model.ObjectID, f layers.Facing) {
	g.world.Objects.SetFacing(id, f)
}
func (g *activatingPort) CardFace(id model.ObjectID) *cardtext.Face {
	return &g.world.Objects.Entry(id).Face
}
func (g *activatingPort) Tick() cardtext.Timestamp { return g.world.Layers.Tick() }
func (g *activatingPort) SetTimestamp(id model.ObjectID, at cardtext.Timestamp) {
	g.world.Objects.SetTimestamp(id, at)
}
func (g *activatingPort) BeginSimultaneous() { g.world.Batch.Begin() }
func (g *activatingPort) EndSimultaneous()   { g.world.End((*asks)(g)) }
func (g *activatingPort) LayersChanged()     { g.world.Layers.Changed() }

func (g *activatingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}

func (g *activatingPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}
func (g *activatingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *activatingPort) Exists(id model.ObjectID) bool               { return g.world.Objects.Exists(id) }
func (g *activatingPort) IsPhasedOut(id model.ObjectID) bool          { return g.world.Objects.IsPhasedOut(id) }

func (g *activatingPort) LandsPlayed(p model.PlayerID) int { return g.world.Players.LandsPlayed(p) }
func (g *activatingPort) PlayedLand(p model.PlayerID)      { g.world.Players.PlayedLand(p) }

func (g *activatingPort) Active() model.PlayerID { return g.world.Turn.Active() }
func (g *activatingPort) Number() int            { return g.world.Turn.Number() }
func (g *activatingPort) HasPriority(p model.PlayerID) bool {
	return g.world.Turn.HasPriority((*turnPort)(g), p)
}
func (g *activatingPort) CanActAtSorcerySpeed(p model.PlayerID) bool {
	return g.world.Turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *activatingPort) RetainPriority() { (*Game)(g).retainPriority() }

func (g *activatingPort) PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return zonechange.PutAbility(&g.world, source, ability, controller)
}

func (g *activatingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move(&g.world, (*asks)(g), m)
}

func (g *activatingPort) Options(a model.Announcement, source model.ObjectID, you model.PlayerID, x int) choices.Options {
	return targeting.Options((*targetingPort)(g), a, source, layers.ObjectState{}, you, x)
}

func (g *activatingPort) Label(id model.ObjectID) string { return label((*Game)(g), id) }
func (g *activatingPort) Announce(source model.ObjectID, a *cardtext.ActivatedDef, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) {
	return targeting.Announce((*targetingPort)(g), source, layers.ObjectState{}, a, x, modes, targets, division, p)
}

func (g *activatingPort) CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable((*payingPort)(g), p, id, cost, x)
}

func (g *activatingPort) AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int) {
	return paying.AffordingUpTo((*payingPort)(g), p)
}

func (g *activatingPort) PayableLife(p model.PlayerID) int {
	return g.world.Players.PayableLife((*playersPort)(g), p)
}

func (g *activatingPort) NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID {
	return paying.NameableToPay((*payingPort)(g), p, id, cost, x)
}

func (g *activatingPort) AnnounceCounters(p model.PlayerID, id model.ObjectID, cost payment.Payment) payment.Payment {
	return paying.AnnounceCounters((*payingPort)(g), p, id, cost)
}

func (g *activatingPort) ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal((*payingPort)(g), p, id, cost, x)
}

func (g *activatingPort) PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) {
	paying.PayCost((*payingPort)(g), p, id, cost, x)
}

func (g *activatingPort) MayPlayLand(p model.PlayerID, id model.ObjectID, face model.Form, effects []rules.Effect) bool {
	return g.casting.MayPlayLand((*castingPort)(g), p, id, face, effects)
}

func (g *activatingPort) FormsFrom(id model.ObjectID) []model.Form {
	return g.casting.FormsFrom((*castingPort)(g), id)
}

func (g *activatingPort) SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	targeting.SetChoices((*targetingPort)(g), id, modes, targets, division)
}

func (g *activatingPort) RulesEffects() []rules.Effect { return rules.EffectsInForce((*rulesPort)(g)) }

func (g *activatingPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *activatingPort) CommanderIdentity(p model.PlayerID) (colors model.Colors, defined bool) {
	return paying.CommanderIdentity((*payingPort)(g), p)
}

func (g *activatingPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}
func (g *activatingPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *activatingPort) Name(id model.ObjectID) string      { return (*Game)(g).name(id) }

func (g *activatingPort) ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int {
	return chooseX((*Game)(g).choose, p, id, values, least)
}

func (g *activatingPort) ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	return targeting.ChooseAnnounced((*targetingPort)(g), id, o, p)
}

func (g *activatingPort) CheckTap(id model.ObjectID) error {
	return paying.CheckTap((*payingPort)(g), id)
}

func (g *activatingPort) AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID {
	return paying.AnnounceNamedToPay((*payingPort)(g), p, id, cost, x, id)
}

func (g *activatingPort) InHand(p model.PlayerID, id model.ObjectID) bool {
	return g.world.Objects.InZone(id, model.ZoneHand, p)
}

func (g *activatingPort) CanBeginFromHand(p model.PlayerID, id model.ObjectID) error {
	_, err := g.casting.CanBegin((*castingPort)(g), p, id, nil)
	return err
}

func (g *activatingPort) PutCountersInExile(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Add((*countersPort)(g), id, kind, n)
}
