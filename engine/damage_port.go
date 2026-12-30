package engine

import (
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// damagePort is the game as its damage asks it.
type damagePort Game

func (g *damagePort) HasLeft(p model.PlayerID) bool { return g.players.HasLeft(p) }
func (g *damagePort) InGame(p model.PlayerID) bool  { return g.players.InGame(p) }
func (g *damagePort) GainLife(p model.PlayerID, n int) {
	g.players.GainLife((*playersPort)(g), p, n)
}

func (g *damagePort) LoseLife(p model.PlayerID, n int) {
	g.players.LoseLife((*playersPort)(g), p, n)
}

func (g *damagePort) APNAP(among []model.PlayerID) []model.PlayerID {
	return g.players.APNAP(g.turn.Active(), among)
}

func (g *damagePort) AddCommanderDamage(p model.PlayerID, commander model.CardID, n int) {
	g.players.AddCommanderDamage(p, commander, n)
}

func (g *damagePort) IsCommander(id model.ObjectID) bool  { return g.objects.IsCommander(id) }
func (g *damagePort) Card(id model.ObjectID) model.CardID { return g.objects.Object(id).Card() }
func (g *damagePort) CountersOn(id model.ObjectID) model.Counters {
	return g.objects.Object(id).Counters
}
func (g *damagePort) MarkDamage(id model.ObjectID, n int) { g.objects.MarkDamage(id, n) }
func (g *damagePort) MarkDeathtouched(id model.ObjectID)  { g.objects.MarkDeathtouched(id) }

func (g *damagePort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *damagePort) Controller(id model.ObjectID) model.PlayerID { return (*Game)(g).controller(id) }
func (g *damagePort) Types(id model.ObjectID) model.TypeSet {
	return (*Game)(g).characteristics(id).Types
}

func (g *damagePort) GiveCounters(putter, p model.PlayerID, c model.Counters) {
	counters.Give((*countersPort)(g), putter, p, c)
}

func (g *damagePort) PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters) {
	counters.PutOn((*countersPort)(g), putter, id, c)
}

func (g *damagePort) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove((*countersPort)(g), id, kind, n)
}

func (g *damagePort) BeginSimultaneous()   { g.batch.Begin() }
func (g *damagePort) EndSimultaneous()     { g.batch.End((*batchPort)(g)) }
func (g *damagePort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }

func (g *damagePort) Replacements(d model.ProposedDamage) []replacement.Of[model.ProposedDamage] {
	return replacement.For((*replacementPort)(g), d)
}

func (g *damagePort) ReplaceAll(rs []replacement.Process[model.ProposedDamage]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *damagePort) CantBePreventedRules() []rules.Rule[model.DamageCantBePrevented] {
	return rules.InForce[model.DamageCantBePrevented]((*rulesPort)(g))
}
