package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// targetingPort is the game as its targeting asks it.
type targetingPort Game

func (g *targetingPort) Sight(source ObjectID, you PlayerID, x int) targetSight {
	return &targetingView{g: (*Game)(g), source: source, you: you, x: x}
}

func (g *targetingPort) Exists(id ObjectID) bool      { return g.objects.Exists(id) }
func (g *targetingPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *targetingPort) IsOnStack(id ObjectID) bool   { return g.objects.InZone(id, zoneStack, 0) }
func (g *targetingPort) IsAbility(id ObjectID) bool   { return g.objects.IsAbility(id) }
func (g *targetingPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *targetingPort) InGame(p PlayerID) bool       { return g.players.InGame(p) }

func (g *targetingPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *targetingPort) Controller(id ObjectID) PlayerID   { return (*Game)(g).controller(id) }
func (g *targetingPort) ColorsOf(id ObjectID) model.Colors { return (*Game)(g).colorsOf(id) }
func (g *targetingPort) PlayerKeywords(p PlayerID) model.KeywordSet {
	return g.effects.playerKeywords((*effectsPort)(g), p)
}

func (g *targetingPort) Count() PlayerID                 { return g.players.Count() }
func (g *targetingPort) Battlefield() []ObjectID         { return g.objects.Battlefield() }
func (g *targetingPort) Stack() []ObjectID               { return g.objects.Stack() }
func (g *targetingPort) Graveyard(p PlayerID) []ObjectID { return g.objects.Graveyard(p) }
func (g *targetingPort) Exiled() []ObjectID              { return g.objects.Exiled() }

func (g *targetingPort) BeginSimultaneous()   { g.batch.begin() }
func (g *targetingPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }
func (g *targetingPort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }

func (g *targetingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *targetingPort) Name(id ObjectID) string  { return (*Game)(g).Name(id) }

func (g *targetingPort) ChosenTargets(id ObjectID) [][]Target {
	return g.objects.Object(id).Cast().Targets
}
func (g *targetingPort) SetChosen(id ObjectID, modes []int, targets [][]Target) {
	g.objects.SetChoices(id, modes, targets)
}
func (g *targetingPort) ChosenModes(id ObjectID) []int       { return g.objects.Object(id).Cast().Modes }
func (g *targetingPort) Ability(id ObjectID) objects.OnStack { return g.objects.Object(id).Ability() }
func (g *targetingPort) Triggering(id ObjectID) *model.Triggering {
	return g.objects.Object(id).Triggering()
}

func (g *targetingPort) CastAs(p PlayerID, id ObjectID, way CastWay) layers.Characteristics {
	return g.castRules.castAs((*castRulesPort)(g), &castCtx{p: p, id: id}, way)
}

func (g *targetingPort) PaidCandidates(p PlayerID, id ObjectID, form model.Form) []ObjectID {
	return g.castRules.paidCandidates((*castRulesPort)(g), p, id, form)
}

func (g *targetingPort) TapCandidates(p PlayerID, source ObjectID, a *cardtext.ActivatedDef) []ObjectID {
	return g.costs.tapCandidates((*costsPort)(g), p, source, a.Cost)
}

func (g *targetingPort) SacrificeCandidates(p PlayerID, source ObjectID, a *cardtext.ActivatedDef) []ObjectID {
	return g.costs.sacrificeCandidates((*costsPort)(g), p, source, a.Cost)
}

// targetingView is a view as targeting asks it: a type of its own, so that the views cards are given have no such method.
type targetingView view

func (v *targetingView) Cards() model.View { return (*view)(v) }
func (v *targetingView) Matches(f *ObjectFilter, id ObjectID) bool {
	return (*view)(v).matches(f, id)
}
