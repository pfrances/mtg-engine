package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// permanentsPort is the game as who controls the permanents, the noting of its changes, and their destroying, sacrificing, tapping and untapping, ask it.
type permanentsPort Game

func (g *permanentsPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return zonechange.MoveAll((*zoneChangesPort)(g), ms)
}
func (g *permanentsPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *permanentsPort) Active() PlayerID         { return g.turn.Active() }
func (g *permanentsPort) APNAP(active PlayerID, among []PlayerID) []PlayerID {
	return g.players.APNAP(active, among)
}

func (g *permanentsPort) DoesntUntapRules() []rules.Rule[model.DoesntUntap] {
	return rules.InForce[model.DoesntUntap]((*rulesPort)(g))
}
func (g *permanentsPort) Lazy(id ObjectID) rules.LazyObject  { return rules.Lazy((*rulesPort)(g), id) }
func (g *permanentsPort) SetTapped(id ObjectID, tapped bool) { g.objects.SetTapped(id, tapped) }
func (g *permanentsPort) LayersChanged()                     { g.layers.Changed() }
func (g *permanentsPort) Suppose(read func())                { g.layers.Suppose(read) }

func (g *permanentsPort) UseUpFor(effect cardtext.EffectID, kept []ObjectID) {
	g.effects.EndAt((*effectsPort)(g), continuous.UsedUpFor(effect, kept))
}

func (g *permanentsPort) BeginSimultaneous() { g.batch.Begin() }
func (g *permanentsPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *permanentsPort) Types(id ObjectID) TypeSet { return (*Game)(g).characteristics(id).Types }
func (g *permanentsPort) HasKeyword(id ObjectID, k Keyword) bool {
	return g.layers.HasKeyword((*layersPort)(g), id, k)
}
func (g *permanentsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *permanentsPort) EnteredTurn(id ObjectID) int     { return g.objects.Object(id).EnteredTurn() }
func (g *permanentsPort) ControlledSinceTurnBegan(p PlayerID, enteredTurn int) bool {
	return g.players.ControlledSinceTurnBegan(p, enteredTurn)
}
func (g *permanentsPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *permanentsPort) Battlefield() []ObjectID      { return g.objects.Battlefield() }
func (g *permanentsPort) Tapped(id ObjectID) bool      { return g.objects.Object(id).Tapped() }

func (g *permanentsPort) ControlChanged() bool { return g.layers.Summary((*layersPort)(g)).Control }
func (g *permanentsPort) RecomputeControl(what string) {
	g.layers.RecomputeControl((*layersPort)(g), what)
}

func (g *permanentsPort) BattlefieldLayers() []layers.Row {
	return g.layers.BattlefieldLayers((*layersPort)(g))
}

func (g *permanentsPort) GivenWhilePhasedOut(id ObjectID) (PlayerID, bool) {
	return g.layers.GivenWhilePhasedOut((*layersPort)(g), id)
}

func (g *permanentsPort) IsPhasedOut(id ObjectID) bool       { return g.objects.IsPhasedOut(id) }
func (g *permanentsPort) RawController(id ObjectID) PlayerID { return g.objects.Object(id).Controller }
func (g *permanentsPort) SetEnteredTurn(id ObjectID, turn int) {
	g.objects.SetEnteredTurn(id, turn)
}
func (g *permanentsPort) Number() int { return g.turn.Number() }
func (g *permanentsPort) RecomputesControlChanges() bool {
	return (*Game)(g).recomputes(&g.sampled.controlChanges)
}
