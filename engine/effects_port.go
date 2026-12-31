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

func (g *effectsPort) Exists(id model.ObjectID) bool { return g.world.Objects.Exists(id) }
func (g *effectsPort) IsPermanent(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *effectsPort) IDs() model.ObjectID               { return g.world.Objects.IDs() }
func (g *effectsPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *effectsPort) Matcher(source model.ObjectID, you model.PlayerID) continuous.ScopeMatcher {
	return (*effectsView)((*Game)(g).view(source, you))
}

func (g *effectsPort) Resolving() bool { return g.stackResolving.InProgress() }

func (g *effectsPort) Number() int { return g.world.Turn.Number() }
func (g *effectsPort) CanApply(source model.ObjectID, r model.ScopedRulesMod) bool {
	return g.casting.CheckRule((*castingPort)(g), source, r)
}
func (g *effectsPort) Tick() cardtext.Timestamp { return g.world.Layers.Tick() }

func (g *effectsPort) LayersChanged()     { g.world.Layers.Changed() }
func (g *effectsPort) BeginSimultaneous() { g.world.Batch.Begin() }
func (g *effectsPort) EndSimultaneous()   { g.world.End((*asks)(g)) }

func (g *effectsPort) BattlefieldLayers() []layers.Row {
	return g.world.Layers.BattlefieldLayers((*layersPort)(g))
}

func (g *effectsPort) ViewOfTable(source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	v := (*Game)(g).viewValue(source, you)
	v.table, v.tracking = table, true
	return &v
}

func (g *effectsPort) HandSizeRules() []rules.Rule[model.HandSizeRule] {
	return rules.InForce[model.HandSizeRule]((*rulesPort)(g))
}

func (g *effectsPort) PlayerKeywordRules() []rules.Rule[model.PlayerKeywords] {
	return rules.InForce[model.PlayerKeywords]((*rulesPort)(g))
}

func (g *effectsPort) PlayerProtectionRules() []rules.Rule[model.PlayerProtection] {
	return rules.InForce[model.PlayerProtection]((*rulesPort)(g))
}

func (g *effectsPort) SpendManaRules() []rules.Rule[model.SpendMana] {
	return rules.InForce[model.SpendMana]((*rulesPort)(g))
}

// effectsView is a view as the effects ask it: a type of its own, so that the views cards are given have no such method.
type effectsView view

func (v *effectsView) Matches(f *model.ObjectFilter, id model.ObjectID) bool {
	return (*view)(v).matches(f, id)
}
