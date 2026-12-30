package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

// targetingPort is the game as its targeting asks it.
type targetingPort Game

func (g *targetingPort) Sight(source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) targeting.Sight {
	return (*targetingView)((*Game)(g).viewAs(source, as, you, x))
}

func (g *targetingPort) SightOf(id model.ObjectID) targeting.Sight {
	return (*targetingView)((*Game)(g).viewOf(id))
}

func (g *targetingPort) Exists(id model.ObjectID) bool      { return g.objects.Exists(id) }
func (g *targetingPort) IsPermanent(id model.ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *targetingPort) IsOnStack(id model.ObjectID) bool {
	return g.objects.InZone(id, model.ZoneStack, 0)
}
func (g *targetingPort) IsAbility(id model.ObjectID) bool  { return g.objects.IsAbility(id) }
func (g *targetingPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *targetingPort) InGame(p model.PlayerID) bool      { return g.players.InGame(p) }

func (g *targetingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *targetingPort) Controller(id model.ObjectID) model.PlayerID {
	return (*Game)(g).controller(id)
}
func (g *targetingPort) PlayerKeywords(p model.PlayerID) model.KeywordSet {
	return g.effects.PlayerKeywords((*effectsPort)(g), p)
}

func (g *targetingPort) ProtectedFrom(p model.PlayerID, source model.ObjectID) bool {
	return g.effects.ProtectedFrom((*effectsPort)(g), p, source)
}

func (g *targetingPort) Count() model.PlayerID                       { return g.players.Count() }
func (g *targetingPort) Battlefield() []model.ObjectID               { return g.objects.Battlefield() }
func (g *targetingPort) Stack() []model.ObjectID                     { return g.objects.Stack() }
func (g *targetingPort) Graveyard(p model.PlayerID) []model.ObjectID { return g.objects.Graveyard(p) }
func (g *targetingPort) Exiled() []model.ObjectID                    { return g.objects.Exiled() }

func (g *targetingPort) BeginSimultaneous()   { g.batch.Begin() }
func (g *targetingPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }
func (g *targetingPort) EndSimultaneous()     { g.batch.End((*batchPort)(g)) }

func (g *targetingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }

func (g *targetingPort) ChosenTargets(id model.ObjectID) [][]model.Target {
	return g.objects.Object(id).Cast().Targets
}
func (g *targetingPort) SetChosen(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	g.objects.SetChoices(id, modes, targets, division)
}
func (g *targetingPort) SetTargets(id model.ObjectID, targets [][]model.Target) {
	g.objects.SetTargets(id, targets)
}
func (g *targetingPort) ChosenModes(id model.ObjectID) []int {
	return g.objects.Object(id).Cast().Modes
}
func (g *targetingPort) Ability(id model.ObjectID) objects.OnStack {
	return g.objects.Object(id).Ability()
}
func (g *targetingPort) Triggering(id model.ObjectID) *model.Triggering {
	return g.objects.Object(id).Triggering()
}

func (g *targetingPort) TargetingIn(c layers.Characteristics) objects.OnStack { return targetingIn(c) }

// targetingView is a view as targeting asks it: a type of its own, so that the views cards are given have no such method.
type targetingView view

func (v *targetingView) Cards() model.View { return (*view)(v) }
func (v *targetingView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}
