package engine

import (
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/damage"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// payingPort is the game as its costs and mana abilities ask it.
type payingPort Game

func (g *payingPort) InGame(p PlayerID) bool                { return g.players.InGame(p) }
func (g *payingPort) Pool(p PlayerID) Mana                  { return g.players.Pool(p) }
func (g *payingPort) CanPay(p PlayerID, c ManaCost) bool    { return g.players.CanPay(p, c) }
func (g *payingPort) PayableLife(p PlayerID) int            { return g.players.PayableLife((*playersPort)(g), p) }
func (g *payingPort) AddMana(p PlayerID, m Mana)            { g.players.AddMana(p, m) }
func (g *payingPort) SpendMana(p PlayerID, m Mana)          { g.players.SpendMana(p, m) }
func (g *payingPort) RestorePool(p PlayerID, pool Mana)     { g.players.RestorePool(p, pool) }
func (g *payingPort) LoseLife(p PlayerID, n int)            { g.players.LoseLife((*playersPort)(g), p, n) }
func (g *payingPort) Battlefield() []ObjectID               { return g.objects.Battlefield() }
func (g *payingPort) Exiled() []ObjectID                    { return g.objects.Exiled() }
func (g *payingPort) Tapped(id ObjectID) bool               { return g.objects.Object(id).Tapped() }
func (g *payingPort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *payingPort) CardCopiable(c CardID) model.CopiableValues {
	return g.objects.Card(c).Entry().CopiableValues
}

func (g *payingPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *payingPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *payingPort) Object(id ObjectID) model.Object { return (*Game)(g).objectOf(id) }
func (g *payingPort) StaticsApply() bool              { return g.layers.Summary((*layersPort)(g)).Layered != 0 }
func (g *payingPort) Report(err error)                { g.checks.Report(err) }
func (g *payingPort) RecomputesTapping() bool         { return (*Game)(g).recomputes(&g.sampled.tapping) }
func (g *payingPort) Controls(p PlayerID, id ObjectID) bool {
	return g.permanents.Controls((*permanentsPort)(g), p, id)
}
func (g *payingPort) Commanders(p PlayerID) []CardID { return (*Game)(g).Commanders(p) }
func (g *payingPort) Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool {
	return (*Game)(g).view(source, you).matches
}
func (g *payingPort) SpendAsThough(p PlayerID) model.SpendAsThough {
	return g.effects.SpendingNow((*effectsPort)(g), p)
}

func (g *payingPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *payingPort) RetainPriority()             { g.turn.RetainPriority((*turnPort)(g)) }
func (g *payingPort) Resolving() bool             { return g.stackResolving.resolving }

func (g *payingPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }

func (g *payingPort) SetTapped(id ObjectID, tapped bool) {
	g.permanents.SetTapped((*permanentsPort)(g), id, tapped)
}

func (g *payingPort) SupposeTapped(ids []ObjectID, read func()) {
	g.permanents.SupposeTapped((*permanentsPort)(g), ids, read)
}

func (g *payingPort) IsSummoningSick(id ObjectID) bool {
	return g.permanents.IsSummoningSick((*permanentsPort)(g), id)
}
func (g *payingPort) Sacrifice(ids ...ObjectID) {
	g.permanents.Sacrifice((*permanentsPort)(g), ids...)
}

func (g *payingPort) Puttable(p model.ProposedCounters) model.Counters {
	return counters.Puttable((*countersPort)(g), p)
}

func (g *payingPort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	counters.PutOn((*countersPort)(g), putter, id, c)
}

func (g *payingPort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	counters.Remove((*countersPort)(g), id, kind, n)
}

func (g *payingPort) CounterOptions(ids ...ObjectID) []Option {
	return counters.Options((*countersPort)(g), ids...)
}

func (g *payingPort) RemoveChosenCounters(chosen []Option) {
	counters.RemoveChosen((*countersPort)(g), chosen)
}

func (g *payingPort) DealDamage(dealt []model.ProposedDamage) {
	damage.Deal((*damagePort)(g), dealt)
}

func (g *payingPort) WaitingTriggers() int         { return g.triggers.WaitingCount() }
func (g *payingPort) ForgetTriggersSince(n int)    { g.triggers.ForgetSince(n) }
func (g *payingPort) Label(id ObjectID) string     { return label((*Game)(g), id) }
func (g *payingPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *payingPort) Choose(c Choice) []Option     { return (*Game)(g).choose(c) }

func (g *payingPort) ActivationAllowance(p PlayerID) func(ObjectID) bool {
	return g.activation.allowance((*activationPort)(g), p)
}
