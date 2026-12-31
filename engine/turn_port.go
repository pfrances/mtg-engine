package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/discarding"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/sagas"
	"mtg-engine/engine/internal/statebased"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// turnPort is the game as its turn asks it.
type turnPort Game

func (g *turnPort) Count() model.PlayerID                      { return g.world.Count() }
func (g *turnPort) InGame(p model.PlayerID) bool               { return g.world.InGame(p) }
func (g *turnPort) SeatAfter(p model.PlayerID) model.PlayerID  { return g.world.Players.SeatAfter(p) }
func (g *turnPort) NextInGame(p model.PlayerID) model.PlayerID { return g.world.Players.NextInGame(p) }

func (g *turnPort) Over() bool      { return g.outcome.Over() }
func (g *turnPort) Waiting() bool   { return g.waiting != nil }
func (g *turnPort) Declaring() bool { return g.combat.AwaitsDeclaration() }

func (g *turnPort) Resolving() bool  { return g.stackResolving.InProgress() }
func (g *turnPort) ResolveTop()      { g.stackResolving.ResolveTop(&g.world, (*asks)(g)) }
func (g *turnPort) StackEmpty() bool { return g.world.Objects.StackEmpty() }

func (g *turnPort) BeforePriority() (acted, triggered bool) {
	return statebased.BeforePriority((*stateBasedActionsPort)(g))
}

func (g *turnPort) Pass(p model.PlayerID) { g.world.Players.Pass(p) }
func (g *turnPort) AllPassed() bool       { return g.world.Players.AllPassed() }
func (g *turnPort) ForgetPasses()         { g.world.Players.ForgetPasses() }

func (g *turnPort) ResetLandsPlayed(p model.PlayerID)    { g.world.Players.ResetLandsPlayed(p) }
func (g *turnPort) TurnBegan(p model.PlayerID, turn int) { g.world.Players.TurnBegan(p, turn) }
func (g *turnPort) EmptyPools(turnEnds bool)             { g.world.Players.EmptyPools(turnEnds) }
func (g *turnPort) ResetSpellsCast()                     { g.casting.ResetSpellsCast() }
func (g *turnPort) ResetTurnTallies()                    { g.world.Players.ResetTurnTallies() }
func (g *turnPort) ForgetHistory()                       { g.combat.ForgetHistory() }
func (g *turnPort) ForgetTurnPermanents()                { g.permanents.ForgetTurnPermanents() }
func (g *turnPort) StepChanged()                         { g.world.Layers.ChangedIfRead(layers.Steps) }
func (g *turnPort) LayersChanged()                       { g.world.Layers.Changed() }
func (g *turnPort) StepBegins(s model.Step, active model.PlayerID) {
	g.world.Effects.EndAt(&g.world, (*asks)(g), continuous.StepBegins(s, active))
}
func (g *turnPort) StepBegan(s model.Step, active model.PlayerID, added model.AddedPhase) {
	g.world.Players.ForgetStepDraws()
	g.world.Record(model.StepBegan{Step: s, Active: active, Added: added}, (*asks)(g))
}

func (g *turnPort) SkipsStep(s model.Step, p model.PlayerID) bool {
	return replacement.SkipsStep(&g.world, (*asks)(g), s, p)
}

func (g *turnPort) TurnWouldHaveBegun(p model.PlayerID) {
	g.world.Effects.EndAt(&g.world, (*asks)(g), continuous.TurnWouldHaveBegun(p))
}
func (g *turnPort) TurnBegins(p model.PlayerID) {
	g.world.Effects.EndAt(&g.world, (*asks)(g), continuous.TurnBegins(p))
}
func (g *turnPort) Cleanup(active model.PlayerID, turn int) {
	g.world.Effects.EndAt(&g.world, (*asks)(g), continuous.CleanupOf(active, turn))
}
func (g *turnPort) EndThisTurnAbilities() { g.triggers.EndThisTurnAbilities() }

func (g *turnPort) PhaseInAfterLeft(left, next model.PlayerID) {
	g.world.Objects.PhaseInAfterLeft(left, next)
}
func (g *turnPort) PhaseInUnder(p model.PlayerID) { phasing.PhaseInUnder(&g.world, (*asks)(g), p) }

func (g *turnPort) BeginSimultaneous() { g.world.Batch.Begin() }
func (g *turnPort) EndSimultaneous()   { g.world.End((*asks)(g)) }

func (g *turnPort) BeginAttackDeclaration() { g.combat.BeginAttackDeclaration(&g.world, (*asks)(g)) }
func (g *turnPort) BeginBlockDeclaration()  { g.combat.BeginBlockDeclaration(&g.world, (*asks)(g)) }
func (g *turnPort) BeginDamageStep()        { g.combat.BeginDamageStep(&g.world) }
func (g *turnPort) DealCombatDamage()       { g.combat.DealCombatDamage(&g.world, (*asks)(g)) }
func (g *turnPort) EndCombat() {
	g.combat.End()
	g.world.Layers.Changed()
}
func (g *turnPort) CeaseWaitingTriggers() { g.triggers.CeaseWaiting() }
func (g *turnPort) ExileStack()           { zonechange.ExileStack(&g.world, (*asks)(g)) }
func (g *turnPort) PerformStateBasedActions() {
	statebased.PerformUntilNone((*stateBasedActionsPort)(g))
}
func (g *turnPort) AttackersDeclared() bool { return g.combat.AttackersDeclared() }
func (g *turnPort) InFirstDamageStep() bool { return g.combat.InFirstDamageStep() }

func (g *turnPort) Untap(p model.PlayerID) { g.permanents.Untap(&g.world, (*asks)(g), p) }
func (g *turnPort) Draw(p model.PlayerID)  { libraries.Draw(&g.world, (*asks)(g), p, nil) }
func (g *turnPort) AddLoreCounters(p model.PlayerID) {
	sagas.AddLoreCounters(&g.world, (*asks)(g), p)
}
func (g *turnPort) DiscardToHandSize(p model.PlayerID) {
	discarding.ToMaximumHandSize(&g.world, (*asks)(g), p)
}
func (g *turnPort) RemoveDamage() { g.world.Objects.RemoveDamage() }
