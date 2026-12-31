package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/damage"
	"mtg-engine/engine/internal/discarding"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/players"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// payingPort is the game as its costs and mana abilities ask it.
type payingPort Game

func (g *payingPort) InGame(p model.PlayerID) bool     { return g.world.InGame(p) }
func (g *payingPort) Pool(p model.PlayerID) model.Mana { return g.world.Players.Pool(p) }
func (g *payingPort) Allows(p model.PlayerID, terms model.ManaTerms, use model.ManaUse) bool {
	return terms.Allows((*Game)(g).view(0, p), use)
}
func (g *payingPort) SpendablePool(p model.PlayerID, use model.ManaUse) model.Mana {
	return g.world.Players.SpendablePool(p, func(t model.ManaTerms) bool { return g.Allows(p, t, use) })
}
func (g *payingPort) PayableLife(p model.PlayerID) int {
	return g.world.Players.PayableLife((*playersPort)(g), p)
}
func (g *payingPort) AddMana(p model.PlayerID, m model.Mana, terms model.ManaTerms, source model.ObjectID) {
	g.world.Players.AddMana(p, m, terms, source)
}

// SpendMana takes the mana out of the player's pool, spent on the use, and has the riders it triggers wait to be put on the stack (603.3).
func (g *payingPort) SpendMana(p model.PlayerID, m model.Mana, use model.ManaUse) {
	g.world.Players.SpendMana(p, m, players.Spending{
		Allows:   func(t model.ManaTerms) bool { return g.Allows(p, t, use) },
		Triggers: func(r *model.ManaRider, source model.ObjectID) bool { return r.On((*Game)(g).view(source, p), use) },
		Fire: func(r *model.ManaRider, source model.ObjectID) {
			g.triggers.TriggerReflexive(&g.world, (*asks)(g), source, p, r.Triggering())
		},
	})
}
func (g *payingPort) SavePool(p model.PlayerID) (restore func()) { return g.world.Players.SavePool(p) }
func (g *payingPort) LoseLife(p model.PlayerID, n int) {
	g.world.Players.LoseLife((*playersPort)(g), p, n)
}
func (g *payingPort) SetColorsSpent(id model.ObjectID, c model.Colors) {
	g.world.Objects.SetColorsSpent(id, c)
}
func (g *payingPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *payingPort) Exiled() []model.ObjectID      { return g.world.Objects.Exiled() }
func (g *payingPort) Tapped(id model.ObjectID) bool { return g.world.Objects.Object(id).Tapped() }
func (g *payingPort) CountersOn(id model.ObjectID) model.Counters {
	return g.world.Objects.Object(id).Counters
}
func (g *payingPort) CardColorIdentity(c model.CardID) model.Colors {
	return g.world.Objects.Card(c).Entry().ColorIdentity
}

func (g *payingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *payingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *payingPort) Object(id model.ObjectID) model.Object       { return g.world.Object(id) }
func (g *payingPort) StaticsApply() bool {
	return g.world.Layers.Summary(&g.world).Layered != 0
}
func (g *payingPort) Report(err error)        { g.checks.Report(err) }
func (g *payingPort) RecomputesTapping() bool { return g.world.Checks.Sampled(&g.world.Checks.Tapping) }
func (g *payingPort) Controls(p model.PlayerID, id model.ObjectID) bool {
	return permanents.Controls(&g.world, p, id)
}
func (g *payingPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *payingPort) Commanders(p model.PlayerID) []model.CardID { return (*Game)(g).Commanders(p) }
func (g *payingPort) Matcher(source model.ObjectID, you model.PlayerID) func(*model.ObjectFilter, model.ObjectID) bool {
	return (*Game)(g).view(source, you).matches
}
func (g *payingPort) SpendAsThough(p model.PlayerID) model.SpendAsThough {
	return g.world.Effects.SpendingNow(&g.world, p)
}

func (g *payingPort) HasPriority(p model.PlayerID) bool {
	return g.world.Turn.HasPriority((*turnPort)(g), p)
}
func (g *payingPort) RetainPriority() { (*Game)(g).retainPriority() }

func (g *payingPort) Record(e model.Event) { g.world.Record(e, (*asks)(g)) }

func (g *payingPort) SetTapped(id model.ObjectID, tapped bool) {
	permanents.SetTapped(&g.world, (*asks)(g), id, tapped)
}

func (g *payingPort) SupposeTapped(ids []model.ObjectID, read func()) {
	permanents.SupposeTapped(&g.world, ids, read)
}

func (g *payingPort) IsSummoningSick(id model.ObjectID) bool {
	return permanents.IsSummoningSick(&g.world, id)
}
func (g *payingPort) HandOf(p model.PlayerID) []model.ObjectID { return g.world.Objects.Hand(p) }
func (g *payingPort) Discard(ids ...model.ObjectID) {
	discarding.Cards(&g.world, (*asks)(g), model.DiscardCauseCost, ids...)
}

func (g *payingPort) Exile(id model.ObjectID) {
	zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}})
}

func (g *payingPort) Sacrifice(ids ...model.ObjectID) {
	g.permanents.Sacrifice((*asks)(g), ids...)
}

func (g *payingPort) ReturnToHand(ids ...model.ObjectID) {
	zonechange.MoveOrCease(&g.world, (*asks)(g), ids, model.ZoneHand, func(model.ObjectID) bool { return true })
}

func (g *payingPort) Puttable(p model.ProposedCounters) model.Counters {
	return counters.Puttable(&g.world, p)
}

func (g *payingPort) PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters) {
	counters.PutOn(&g.world, (*asks)(g), putter, id, c)
}

func (g *payingPort) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove(&g.world, (*asks)(g), id, kind, n)
}

func (g *payingPort) CounterOptions(ids ...model.ObjectID) []choices.Option {
	return counters.Options(&g.world, ids...)
}

func (g *payingPort) RemoveChosenCounters(chosen []choices.Option) {
	counters.RemoveChosen(&g.world, (*asks)(g), chosen)
}

func (g *payingPort) DealDamage(dealt []model.ProposedDamage) {
	damage.Deal(&g.world, (*asks)(g), dealt)
}

func (g *payingPort) WouldPrevent(d model.ProposedDamage) (all bool, shields int) {
	return damage.WouldPrevent(&g.world, (*asks)(g), d)
}

func (g *payingPort) WaitingTriggers() int                     { return g.triggers.WaitingCount() }
func (g *payingPort) ForgetTriggersSince(n int)                { g.triggers.ForgetSince(&g.world, n) }
func (g *payingPort) Label(id model.ObjectID) string           { return label((*Game)(g), id) }
func (g *payingPort) CheckInGame(p model.PlayerID) error       { return (*Game)(g).checkInGame(p) }
func (g *payingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }

func (g *payingPort) ActivationAllowance(p model.PlayerID) func(model.ObjectID) bool {
	return activating.Allowance((*activatingPort)(g), p)
}
