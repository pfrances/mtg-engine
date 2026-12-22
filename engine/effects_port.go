package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// effectsPort is the game as its effects ask it.
type effectsPort Game

func (g *effectsPort) Exists(id ObjectID) bool      { return g.objects.Exists(id) }
func (g *effectsPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *effectsPort) IDs() ObjectID                { return g.objects.IDs() }
func (g *effectsPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *effectsPort) Matcher(source ObjectID, you PlayerID) continuous.ScopeMatcher {
	return (*effectsView)((*Game)(g).view(source, you))
}

func (g *effectsPort) Number() int { return g.turn.Number() }
func (g *effectsPort) CanApply(source ObjectID, r model.ScopedRulesMod) bool {
	return g.castRules.checkCasting((*castRulesPort)(g), source, r)
}
func (g *effectsPort) Tick() cardtext.Timestamp { return g.layers.Tick() }

func (g *effectsPort) LayersChanged()     { g.layers.Changed() }
func (g *effectsPort) BeginSimultaneous() { g.batch.begin() }
func (g *effectsPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *effectsPort) BattlefieldLayers() []layers.Row {
	return g.layers.BattlefieldLayers((*layersPort)(g))
}

func (g *effectsPort) ViewOfTable(source ObjectID, you PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(nil, source, you, table)
}

func (g *effectsPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *effectsPort) Controller(id ObjectID) PlayerID  { return (*Game)(g).controller(id) }
func (g *effectsPort) Active() PlayerID                 { return g.turn.Active() }
func (g *effectsPort) APNAPRank(active, p PlayerID) int { return g.players.APNAPRank(active, p) }
func (g *effectsPort) Chosen(c Choice) []int            { return (*Game)(g).chosen(c) }

func (g *effectsPort) HandSizeRules() []rules.Rule[model.HandSizeRule] {
	return rules.InForce[model.HandSizeRule]((*rulesPort)(g))
}

func (g *effectsPort) PlayerKeywordRules() []rules.Rule[model.PlayerKeywords] {
	return rules.InForce[model.PlayerKeywords]((*rulesPort)(g))
}

func (g *effectsPort) SpendManaRules() []rules.Rule[model.SpendMana] {
	return rules.InForce[model.SpendMana]((*rulesPort)(g))
}

// effectsView is a view as the effects ask it: a type of its own, so that the views cards are given have no such method.
type effectsView view

func (v *effectsView) Matches(f *ObjectFilter, id ObjectID) bool { return (*view)(v).matches(f, id) }
