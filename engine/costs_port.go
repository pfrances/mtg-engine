package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// costsPort is the game as its costs and mana abilities ask it.
type costsPort Game

func (g *costsPort) InGame(p PlayerID) bool                { return g.players.InGame(p) }
func (g *costsPort) Pool(p PlayerID) Mana                  { return g.players.Pool(p) }
func (g *costsPort) CanPay(p PlayerID, c ManaCost) bool    { return g.players.CanPay(p, c) }
func (g *costsPort) PayableLife(p PlayerID) int            { return g.players.PayableLife((*playersPort)(g), p) }
func (g *costsPort) AddMana(p PlayerID, m Mana)            { g.players.AddMana(p, m) }
func (g *costsPort) SpendMana(p PlayerID, m Mana)          { g.players.SpendMana(p, m) }
func (g *costsPort) RestorePool(p PlayerID, pool Mana)     { g.players.RestorePool(p, pool) }
func (g *costsPort) LoseLife(p PlayerID, n int)            { g.players.LoseLife((*playersPort)(g), p, n) }
func (g *costsPort) Battlefield() []ObjectID               { return g.objects.Battlefield() }
func (g *costsPort) Exiled() []ObjectID                    { return g.objects.Exiled() }
func (g *costsPort) Tapped(id ObjectID) bool               { return g.objects.Object(id).Tapped() }
func (g *costsPort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *costsPort) CardCopiable(c CardID) model.CopiableValues {
	return g.objects.Card(c).Entry().CopiableValues
}

func (g *costsPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *costsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *costsPort) Controls(p PlayerID, id ObjectID) bool {
	return g.permanents.controls((*permanentsPort)(g), p, id)
}
func (g *costsPort) Commanders(p PlayerID) []CardID { return (*Game)(g).Commanders(p) }
func (g *costsPort) Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool {
	return (*Game)(g).view(source, you).matches
}
func (g *costsPort) SpendAsThough(p PlayerID) model.SpendAsThough {
	return g.effects.spendingNow((*effectsPort)(g), p)
}

func (g *costsPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *costsPort) RetainPriority()             { g.turn.RetainPriority((*turnPort)(g)) }

func (g *costsPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }

func (g *costsPort) SetTapped(id ObjectID, tapped bool) {
	g.zoneChanges.setTapped((*zoneChangesPort)(g), id, tapped)
}

func (g *costsPort) IsSummoningSick(id ObjectID) bool {
	return g.permanents.isSummoningSick((*permanentsPort)(g), id)
}
func (g *costsPort) Sacrifice(ids ...ObjectID) {
	g.permanents.sacrifice((*permanentsPort)(g), ids...)
}

func (g *costsPort) Puttable(p model.ProposedCounters) model.Counters {
	return g.counters.puttable((*countersPort)(g), p)
}

func (g *costsPort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.counters.putCountersOn((*countersPort)(g), putter, id, c)
}

func (g *costsPort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	g.counters.removeCounters((*countersPort)(g), id, kind, n)
}

func (g *costsPort) CounterOptions(ids ...ObjectID) []Option {
	return g.counters.options((*countersPort)(g), ids...)
}

func (g *costsPort) RemoveChosenCounters(chosen []Option) {
	g.counters.removeChosen((*countersPort)(g), chosen)
}

func (g *costsPort) DealDamage(dealt []model.ProposedDamage) {
	g.damage.dealDamage((*damagePort)(g), dealt)
}

func (g *costsPort) WaitingTriggers() int         { return g.triggers.waitingCount() }
func (g *costsPort) ForgetTriggersSince(n int)    { g.triggers.forgetSince(n) }
func (g *costsPort) Label(id ObjectID) string     { return g.targeting.label((*targetingPort)(g), id) }
func (g *costsPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *costsPort) Choose(c Choice) []Option     { return (*Game)(g).choose(c) }

func (g *costsPort) ActivationAllowance(p PlayerID) func(ObjectID) bool {
	return g.activation.allowance((*activationPort)(g), p)
}
