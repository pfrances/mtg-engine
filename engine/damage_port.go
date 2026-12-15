package engine

import (
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// damagePort is the game as its damage asks it.
type damagePort Game

func (g *damagePort) HasLeft(p PlayerID) bool { return g.players.HasLeft(p) }
func (g *damagePort) InGame(p PlayerID) bool  { return g.players.InGame(p) }
func (g *damagePort) GainLife(p PlayerID, n int) {
	g.players.GainLife((*playersPort)(g), p, n)
}

func (g *damagePort) LoseLife(p PlayerID, n int) {
	g.players.LoseLife((*playersPort)(g), p, n)
}

func (g *damagePort) AddCommanderDamage(p PlayerID, commander CardID, n int) {
	g.players.AddCommanderDamage(p, commander, n)
}

func (g *damagePort) IsCommander(id ObjectID) bool          { return g.objects.IsCommander(id) }
func (g *damagePort) Card(id ObjectID) CardID               { return g.objects.Object(id).Card() }
func (g *damagePort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *damagePort) MarkDamage(id ObjectID, n int)         { g.objects.MarkDamage(id, n) }
func (g *damagePort) MarkDeathtouched(id ObjectID)          { g.objects.MarkDeathtouched(id) }

func (g *damagePort) Keywords(id ObjectID) model.KeywordSet {
	return (*Game)(g).characteristics(id).Keywords
}
func (g *damagePort) Toxic(id ObjectID) int           { return (*Game)(g).totalToxic(id) }
func (g *damagePort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *damagePort) Types(id ObjectID) TypeSet       { return (*Game)(g).characteristics(id).Types }
func (g *damagePort) IsCreature(id ObjectID) bool     { return (*Game)(g).isCreature(id) }

func (g *damagePort) GiveCounters(putter, p PlayerID, c model.Counters) {
	g.counters.giveCounters((*countersPort)(g), putter, p, c)
}

func (g *damagePort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.counters.putCountersOn((*countersPort)(g), putter, id, c)
}

func (g *damagePort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	g.counters.removeCounters((*countersPort)(g), id, kind, n)
}

func (g *damagePort) BeginSimultaneous()   { g.batch.begin() }
func (g *damagePort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *damagePort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }

func (g *damagePort) Replacements(d model.ProposedDamage) []replacement.Of[model.ProposedDamage] {
	return replacement.For((*replacementPort)(g), d)
}

func (g *damagePort) ReplaceAll(rs []replacement.Process[model.ProposedDamage]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *damagePort) CantBePreventedRules() []rules.Rule[model.DamageCantBePrevented] {
	return rulesInForceOf[model.DamageCantBePrevented]((*Game)(g))
}

func (g *damagePort) ChooseShielded(events []replacement.Process[model.ProposedDamage]) {
	g.effects.chooseShielded((*effectsPort)(g), events)
}
