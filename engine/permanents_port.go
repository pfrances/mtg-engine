package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// permanentsPort is the game as who controls the permanents, the noting of its changes, and their destroying, sacrificing, tapping and untapping, ask it.
type permanentsPort Game

func (g *permanentsPort) MoveAll(ms []objects.ZoneChange) []model.LeftZone {
	return zonechange.MoveAll((*zoneChangesPort)(g), ms)
}
func (g *permanentsPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }
func (g *permanentsPort) Active() model.PlayerID                   { return g.turn.Active() }
func (g *permanentsPort) Object(id model.ObjectID) model.Object    { return (*Game)(g).objectOf(id) }
func (g *permanentsPort) EntriesChanged()                          { g.layers.ChangedIfRead(layers.PermanentsEntered) }
func (g *permanentsPort) DeparturesChanged()                       { g.layers.ChangedIfRead(layers.PermanentsLeft) }
func (g *permanentsPort) APNAP(active model.PlayerID, among []model.PlayerID) []model.PlayerID {
	return g.players.APNAP(active, among)
}

func (g *permanentsPort) DoesntUntapRules() []rules.Rule[model.DoesntUntap] {
	return rules.InForce[model.DoesntUntap]((*rulesPort)(g))
}
func (g *permanentsPort) UntapsInOtherUntapStepsRules() []rules.Rule[model.UntapsInOtherUntapSteps] {
	return rules.InForce[model.UntapsInOtherUntapSteps]((*rulesPort)(g))
}
func (g *permanentsPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}
func (g *permanentsPort) SetTapped(id model.ObjectID, tapped bool) { g.objects.SetTapped(id, tapped) }
func (g *permanentsPort) CountersOn(id model.ObjectID) model.Counters {
	return g.objects.Object(id).Counters
}
func (g *permanentsPort) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove((*countersPort)(g), id, kind, n)
}
func (g *permanentsPort) RecordTapped(id model.ObjectID) {
	g.batch.Record((*batchPort)(g), model.Tapped{Object: id})
}
func (g *permanentsPort) RecordUntapped(id model.ObjectID) {
	g.batch.Record((*batchPort)(g), model.Untapped{Object: id, Step: g.turn.Step(), Active: g.turn.Active()})
}
func (g *permanentsPort) LayersChanged()      { g.layers.Changed() }
func (g *permanentsPort) Suppose(read func()) { g.layers.Suppose(read) }

func (g *permanentsPort) UseUpFor(effect cardtext.EffectID, kept []model.ObjectID) {
	g.effects.EndAt((*effectsPort)(g), continuous.UsedUpFor(effect, kept))
}

func (g *permanentsPort) SetExerted(id model.ObjectID) {
	g.objects.SetExertedTurn(id, g.turn.Number())
}
func (g *permanentsPort) CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	g.effects.Create((*effectsPort)(g), source, you, until, c)
}
func (g *permanentsPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }

func (g *permanentsPort) BeginSimultaneous() { g.batch.Begin() }
func (g *permanentsPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *permanentsPort) Types(id model.ObjectID) model.TypeSet {
	return (*Game)(g).characteristics(id).Types
}
func (g *permanentsPort) HasKeyword(id model.ObjectID, k model.Keyword) bool {
	return g.layers.HasKeyword((*layersPort)(g), id, k)
}
func (g *permanentsPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}
func (g *permanentsPort) ControlledSinceTurn(id model.ObjectID) int {
	return g.objects.Object(id).ControlledSinceTurn()
}
func (g *permanentsPort) ControlledSinceTurnBegan(p model.PlayerID, since int) bool {
	return g.players.ControlledSinceTurnBegan(p, since)
}
func (g *permanentsPort) IsPermanent(id model.ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *permanentsPort) Battlefield() []model.ObjectID      { return g.objects.Battlefield() }
func (g *permanentsPort) Tapped(id model.ObjectID) bool      { return g.objects.Object(id).Tapped() }

func (g *permanentsPort) ControlChanged() bool { return g.layers.Summary((*layersPort)(g)).Control }
func (g *permanentsPort) RecomputeControl(what string) {
	g.layers.RecomputeControl((*layersPort)(g), what)
}

func (g *permanentsPort) BattlefieldLayers() []layers.Row {
	return g.layers.BattlefieldLayers((*layersPort)(g))
}

func (g *permanentsPort) GivenWhilePhasedOut(id model.ObjectID) (model.PlayerID, bool) {
	return g.layers.GivenWhilePhasedOut((*layersPort)(g), id)
}

func (g *permanentsPort) IsPhasedOut(id model.ObjectID) bool { return g.objects.IsPhasedOut(id) }
func (g *permanentsPort) RawController(id model.ObjectID) model.PlayerID {
	return g.objects.Object(id).Controller
}
func (g *permanentsPort) SetControlledSinceTurn(id model.ObjectID, turn int) {
	g.objects.SetControlledSinceTurn(id, turn)
}
func (g *permanentsPort) Number() int { return g.turn.Number() }
func (g *permanentsPort) RecomputesControlChanges() bool {
	return (*Game)(g).recomputes(&g.sampled.controlChanges)
}
