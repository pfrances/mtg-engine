package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// countersPort is the game as its counters ask it.
type countersPort Game

func (g *countersPort) IsPlayer(p model.PlayerID) bool { return g.world.Players.IsPlayer(p) }
func (g *countersPort) Battlefield() []model.ObjectID  { return g.world.Battlefield() }
func (g *countersPort) CountersOn(id model.ObjectID) model.Counters {
	return g.world.Objects.Object(id).Counters
}
func (g *countersPort) SetCounters(id model.ObjectID, kind model.CounterKind, n int) {
	g.world.Objects.SetCounters(id, kind, n)
}
func (g *countersPort) StampKeywordCounters(id model.ObjectID, kind model.CounterKind, at cardtext.Timestamp) {
	g.world.Objects.StampCounters(id, kind, at)
}
func (g *countersPort) UnstampKeywordCounters(id model.ObjectID, kind model.CounterKind) {
	g.world.Objects.UnstampCounters(id, kind)
}

func (g *countersPort) Count() model.PlayerID                    { return g.world.Count() }
func (g *countersPort) InGame(p model.PlayerID) bool             { return g.world.InGame(p) }
func (g *countersPort) Counters(p model.PlayerID) model.Counters { return g.world.Players.Counters(p) }
func (g *countersPort) AddCounters(p model.PlayerID, kind model.CounterKind, n int) {
	g.world.Players.AddCounters(p, kind, n)
}

func (g *countersPort) EnteredThisTurn(id model.ObjectID) bool {
	return g.world.Objects.EnteredIn(id, g.world.Turn.Number())
}

func (g *countersPort) Tick() cardtext.Timestamp { return g.world.Layers.Tick() }
func (g *countersPort) LayersChanged()           { g.world.Layers.Changed() }

func (g *countersPort) BeginSimultaneous()   { g.world.Batch.Begin() }
func (g *countersPort) EndSimultaneous()     { g.world.End((*asks)(g)) }
func (g *countersPort) Record(e model.Event) { g.world.Record(e, (*asks)(g)) }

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

func (g *countersPort) Object(id model.ObjectID) model.Object    { return g.world.Object(id) }
func (g *countersPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
func (g *countersPort) Copiable(id model.ObjectID, form model.Form) *cardtext.Face {
	return g.world.Layers.Copiable((*layersPort)(g), id, form)
}
func (g *countersPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}
func (g *countersPort) EnteringObject(as *layers.Row) model.Object {
	return g.world.Objects.ObjectIn(as.ID, as.Characteristics, as.State)
}
func (g *countersPort) EnteringView(source model.ObjectID, you model.PlayerID, as *layers.Row) model.View {
	return (*replacementPort)(g).ViewEntering(source, you, as)
}
func (g *countersPort) EnteringReplacements(p model.ProposedCounters, as *layers.Row) []replacement.Of[model.ProposedCounters] {
	return replacement.ForEntering((*replacementPort)(g), p, as)
}
