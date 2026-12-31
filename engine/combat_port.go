package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/damage"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// combatPort is the game as its combat asks it.
type combatPort Game

func (g *combatPort) Object(id model.ObjectID) model.Object { return g.world.Object(id) }
func (g *combatPort) Types(id model.ObjectID) model.TypeSet {
	return (*Game)(g).characteristics(id).Types
}
func (g *combatPort) HasKeyword(id model.ObjectID, k model.Keyword) bool {
	return g.world.HasKeyword(id, k)
}
func (g *combatPort) ExertedThisTurn(id model.ObjectID) bool {
	return g.world.Objects.ExertedIn(id, g.world.Turn.Number())
}
func (g *combatPort) Exert(p model.PlayerID, id model.ObjectID) {
	g.permanents.Exert(&g.world, (*asks)(g), p, id)
}
func (g *combatPort) Power(id model.ObjectID) int { return (*Game)(g).characteristics(id).Power }
func (g *combatPort) Toughness(id model.ObjectID) int {
	return (*Game)(g).characteristics(id).Toughness
}
func (g *combatPort) Controller(id model.ObjectID) model.PlayerID { return g.world.Controller(id) }
func (g *combatPort) Name(id model.ObjectID) string               { return (*Game)(g).name(id) }

func (g *combatPort) ControlledBy(p model.PlayerID) []model.ObjectID {
	return permanents.ControlledBy(&g.world, p)
}
func (g *combatPort) Controls(p model.PlayerID, id model.ObjectID) bool {
	return permanents.Controls(&g.world, p, id)
}
func (g *combatPort) OnBattlefield(id model.ObjectID) bool {
	return g.world.Objects.Permanent(id) != nil
}
func (g *combatPort) Tapped(id model.ObjectID) bool { return g.world.Objects.Object(id).Tapped() }
func (g *combatPort) Damage(id model.ObjectID) int  { return g.world.Objects.Object(id).Damage() }
func (g *combatPort) SummoningSick(id model.ObjectID) bool {
	return permanents.IsSummoningSick(&g.world, id)
}

func (g *combatPort) Active() model.PlayerID        { return g.world.Turn.Active() }
func (g *combatPort) Step() model.Step              { return g.world.Turn.Step() }
func (g *combatPort) GivePriority(p model.PlayerID) { g.world.Turn.GivePriority((*turnPort)(g), p) }

func (g *combatPort) Count() model.PlayerID        { return g.world.Count() }
func (g *combatPort) InGame(p model.PlayerID) bool { return g.world.InGame(p) }

func (g *combatPort) Over() bool                         { return g.outcome.Over() }
func (g *combatPort) Waiting() bool                      { return g.waiting != nil }
func (g *combatPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }

func (g *combatPort) SetTapped(id model.ObjectID, tapped bool) {
	permanents.SetTapped(&g.world, (*asks)(g), id, tapped)
}
func (g *combatPort) PayAttackCost(p model.PlayerID, cost model.ManaCost) error {
	return paying.PayDeclaration((*payingPort)(g), p, cost)
}

func (g *combatPort) WaitingTriggers() int { return g.triggers.WaitingCount() }
func (g *combatPort) ForgetTriggersBetween(from, to int) {
	g.triggers.ForgetBetween((*triggersPort)(g), from, to)
}

func (g *combatPort) BeginSimultaneous()   { g.world.Batch.Begin() }
func (g *combatPort) EndSimultaneous()     { g.world.End((*asks)(g)) }
func (g *combatPort) Record(e model.Event) { g.world.Record(e, (*asks)(g)) }
func (g *combatPort) LayersChanged()       { g.world.Layers.Changed() }

func (g *combatPort) DealDamage(dealt []model.ProposedDamage) {
	damage.Deal((*damagePort)(g), dealt)
}
func (g *combatPort) Chosen(c choices.Choice) []int { return (*Game)(g).chosen(c) }

func (g *combatPort) RulesEffects() []rules.Effect { return rules.EffectsInForce((*rulesPort)(g)) }

func (g *combatPort) CantBeBlockedRules(effects []rules.Effect) []rules.Rule[model.CantBeBlocked] {
	return rules.Of[model.CantBeBlocked]((*rulesPort)(g), effects)
}

func (g *combatPort) CantAttackRules(effects []rules.Effect) []rules.Rule[model.CantAttack] {
	return rules.Of[model.CantAttack]((*rulesPort)(g), effects)
}

func (g *combatPort) CantAttackYouRules(effects []rules.Effect) []rules.Rule[model.CantAttackYou] {
	return rules.Of[model.CantAttackYou]((*rulesPort)(g), effects)
}

func (g *combatPort) AttackRequirementRules(effects []rules.Effect) []rules.Rule[model.AttackRequirement] {
	return rules.Of[model.AttackRequirement]((*rulesPort)(g), effects)
}

func (g *combatPort) GoadRules(effects []rules.Effect) []rules.Rule[model.Goaded] {
	return rules.Of[model.Goaded]((*rulesPort)(g), effects)
}

func (g *combatPort) MayExertRules(effects []rules.Effect) []rules.Rule[model.MayExert] {
	return rules.Of[model.MayExert]((*rulesPort)(g), effects)
}

func (g *combatPort) CantBlockRules(effects []rules.Effect) []rules.Rule[model.CantBlock] {
	return rules.Of[model.CantBlock]((*rulesPort)(g), effects)
}

func (g *combatPort) MinimumBlockerRules(effects []rules.Effect) []rules.Rule[model.MinimumBlockers] {
	return rules.Of[model.MinimumBlockers]((*rulesPort)(g), effects)
}

func (g *combatPort) MaximumBlockerRules(effects []rules.Effect) []rules.Rule[model.MaximumBlockers] {
	return rules.Of[model.MaximumBlockers]((*rulesPort)(g), effects)
}

func (g *combatPort) CantAttackYouUnlessPaidRules(effects []rules.Effect) []rules.Rule[model.CantAttackYouUnlessPaid] {
	return rules.Of[model.CantAttackYouUnlessPaid]((*rulesPort)(g), effects)
}
