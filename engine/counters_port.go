package engine

import (
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// countersPort is the game as its counters ask it.
type countersPort Game

func (g *countersPort) Known(id ObjectID) bool                { return g.objects.Known(id) }
func (g *countersPort) IsPlayer(p PlayerID) bool              { return g.players.IsPlayer(p) }
func (g *countersPort) Battlefield() []ObjectID               { return g.objects.Battlefield() }
func (g *countersPort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *countersPort) SetCounters(id ObjectID, kind CounterKind, n int) {
	g.objects.SetCounters(id, kind, n)
}
func (g *countersPort) StampKeywordCounters(id ObjectID, kind CounterKind, at cardtext.Timestamp) {
	g.objects.StampCounters(id, kind, at)
}
func (g *countersPort) UnstampKeywordCounters(id ObjectID, kind CounterKind) {
	g.objects.UnstampCounters(id, kind)
}

func (g *countersPort) Count() PlayerID                    { return g.players.Count() }
func (g *countersPort) InGame(p PlayerID) bool             { return g.players.InGame(p) }
func (g *countersPort) Counters(p PlayerID) model.Counters { return g.players.Counters(p) }
func (g *countersPort) AddCounters(p PlayerID, kind CounterKind, n int) {
	g.players.AddCounters(p, kind, n)
}

func (g *countersPort) Tick() cardtext.Timestamp { return g.layers.Tick() }
func (g *countersPort) LayersChanged()           { g.layers.Changed() }

func (g *countersPort) BeginSimultaneous()   { g.batch.Begin() }
func (g *countersPort) EndSimultaneous()     { g.batch.End((*batchPort)(g)) }
func (g *countersPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }

func (g *countersPort) Replacements(p model.ProposedCounters) []replacement.Of[model.ProposedCounters] {
	return replacement.For((*replacementPort)(g), p)
}

func (g *countersPort) Replace(r replacement.Process[model.ProposedCounters]) model.ProposedCounters {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *countersPort) ReplaceAll(rs []replacement.Process[model.ProposedCounters]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *countersPort) ProliferateReplacements(p model.ProposedProliferate) []replacement.Of[model.ProposedProliferate] {
	return replacement.For((*replacementPort)(g), p)
}

func (g *countersPort) ReplaceProliferate(r replacement.Process[model.ProposedProliferate]) model.ProposedProliferate {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *countersPort) CantGetCountersRules() []rules.Rule[model.CantGetCounters] {
	return rules.InForce[model.CantGetCounters]((*rulesPort)(g))
}

func (g *countersPort) CantHaveCountersPutRules() []rules.Rule[model.CantHaveCountersPut] {
	return rules.InForce[model.CantHaveCountersPut]((*rulesPort)(g))
}

func (g *countersPort) Object(id ObjectID) model.Object { return (*Game)(g).objectOf(id) }
func (g *countersPort) Choose(c Choice) []Option        { return (*Game)(g).choose(c) }
func (g *countersPort) FaceUp(id ObjectID) *cardtext.Face {
	return g.layers.FaceUp((*layersPort)(g), id)
}
func (g *countersPort) HasKeyword(id ObjectID, k Keyword) bool {
	return g.layers.HasKeyword((*layersPort)(g), id, k)
}
func (g *countersPort) LifeSymbols(id ObjectID) int {
	return g.objects.Object(id).Cast().LifeSymbols
}
func (g *countersPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
