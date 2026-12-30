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

func (g *targetingPort) Exists(id model.ObjectID) bool { return g.world.Objects.Exists(id) }
func (g *targetingPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *targetingPort) IsOnStack(id model.ObjectID) bool {
	return g.world.Objects.InZone(id, model.ZoneStack, 0)
}
func (g *targetingPort) IsAbility(id model.ObjectID) bool  { return g.world.Objects.IsAbility(id) }
func (g *targetingPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *targetingPort) InGame(p model.PlayerID) bool      { return g.world.InGame(p) }

func (g *targetingPort) Characteristics(id model.ObjectID) layers.Characteristics {
	return g.world.Characteristics(id)
}
func (g *targetingPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *targetingPort) PlayerKeywords(p model.PlayerID) model.KeywordSet {
	return g.world.Effects.PlayerKeywords((*effectsPort)(g), p)
}

func (g *targetingPort) ProtectedFrom(p model.PlayerID, source model.ObjectID) bool {
	return g.world.Effects.ProtectedFrom((*effectsPort)(g), p, source)
}

func (g *targetingPort) Count() model.PlayerID         { return g.world.Count() }
func (g *targetingPort) Battlefield() []model.ObjectID { return g.world.Battlefield() }
func (g *targetingPort) Stack() []model.ObjectID       { return g.world.Objects.Stack() }
func (g *targetingPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.world.Graveyard(p)
}
func (g *targetingPort) Exiled() []model.ObjectID { return g.world.Objects.Exiled() }

func (g *targetingPort) BeginSimultaneous()   { g.world.Batch.Begin() }
func (g *targetingPort) Record(e model.Event) { g.world.Record(e, (*asks)(g)) }
func (g *targetingPort) EndSimultaneous()     { g.world.End((*asks)(g)) }

func (g *targetingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }

func (g *targetingPort) ChosenTargets(id model.ObjectID) [][]model.Target {
	return g.world.Objects.Object(id).Cast().Targets
}
func (g *targetingPort) SetChosen(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	g.world.Objects.SetChoices(id, modes, targets, division)
}
func (g *targetingPort) SetTargets(id model.ObjectID, targets [][]model.Target) {
	g.world.Objects.SetTargets(id, targets)
}
func (g *targetingPort) ChosenModes(id model.ObjectID) []int {
	return g.world.Objects.Object(id).Cast().Modes
}
func (g *targetingPort) Ability(id model.ObjectID) objects.OnStack {
	return g.world.Objects.Object(id).Ability()
}
func (g *targetingPort) Triggering(id model.ObjectID) *model.Triggering {
	return g.world.Objects.Object(id).Triggering()
}

func (g *targetingPort) TargetingIn(c layers.Characteristics) objects.OnStack { return targetingIn(c) }

// targetingView is a view as targeting asks it: a type of its own, so that the views cards are given have no such method.
type targetingView view

func (v *targetingView) Cards() model.View { return (*view)(v) }
func (v *targetingView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}
