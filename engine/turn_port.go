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

func (g *turnPort) Count() model.PlayerID                      { return g.players.Count() }
func (g *turnPort) InGame(p model.PlayerID) bool               { return g.players.InGame(p) }
func (g *turnPort) SeatAfter(p model.PlayerID) model.PlayerID  { return g.players.SeatAfter(p) }
func (g *turnPort) NextInGame(p model.PlayerID) model.PlayerID { return g.players.NextInGame(p) }

func (g *turnPort) Over() bool      { return g.outcome.Over() }
func (g *turnPort) Waiting() bool   { return g.waiting != nil }
func (g *turnPort) Declaring() bool { return g.combat.AwaitsDeclaration() }

func (g *turnPort) Resolving() bool  { return g.stackResolving.InProgress() }
func (g *turnPort) ResolveTop()      { g.stackResolving.ResolveTop((*resolvingPort)(g)) }
func (g *turnPort) StackEmpty() bool { return g.objects.StackEmpty() }

func (g *turnPort) BeforePriority() (acted, triggered bool) {
	return statebased.BeforePriority((*stateBasedActionsPort)(g))
}

func (g *turnPort) Pass(p model.PlayerID) { g.players.Pass(p) }
func (g *turnPort) AllPassed() bool       { return g.players.AllPassed() }
func (g *turnPort) ForgetPasses()         { g.players.ForgetPasses() }

func (g *turnPort) ResetLandsPlayed(p model.PlayerID)    { g.players.ResetLandsPlayed(p) }
func (g *turnPort) TurnBegan(p model.PlayerID, turn int) { g.players.TurnBegan(p, turn) }
func (g *turnPort) EmptyPools(turnEnds bool)             { g.players.EmptyPools(turnEnds) }
func (g *turnPort) ResetSpellsCast()                     { g.casting.ResetSpellsCast() }
func (g *turnPort) ResetTurnTallies()                    { g.players.ResetTurnTallies() }
func (g *turnPort) ForgetAttacks()                       { g.combat.ForgetAttacks() }
func (g *turnPort) ForgetTurnPermanents()                { g.permanents.ForgetTurnPermanents() }
func (g *turnPort) StepChanged()                         { g.layers.ChangedIfRead(layers.Steps) }
func (g *turnPort) LayersChanged()                       { g.layers.Changed() }
func (g *turnPort) StepBegan(s model.Step, active model.PlayerID, added model.AddedPhase) {
	g.players.ForgetStepDraws()
	g.batch.Record((*batchPort)(g), model.StepBegan{Step: s, Active: active, Added: added})
}

func (g *turnPort) SkipsStep(s model.Step, p model.PlayerID) bool {
	return replacement.SkipsStep((*replacementPort)(g), s, p)
}

func (g *turnPort) TurnWouldHaveBegun(p model.PlayerID) {
	g.effects.EndAt((*effectsPort)(g), continuous.TurnWouldHaveBegun(p))
}
func (g *turnPort) TurnBegins(p model.PlayerID) {
	g.effects.EndAt((*effectsPort)(g), continuous.TurnBegins(p))
}
func (g *turnPort) Cleanup(active model.PlayerID, turn int) {
	g.effects.EndAt((*effectsPort)(g), continuous.CleanupOf(active, turn))
}
func (g *turnPort) EndThisTurnAbilities() { g.triggers.EndThisTurnAbilities() }

func (g *turnPort) PhaseInAfterLeft(left, next model.PlayerID) {
	g.objects.PhaseInAfterLeft(left, next)
}
func (g *turnPort) PhaseInUnder(p model.PlayerID) { phasing.PhaseInUnder((*phasingPort)(g), p) }

func (g *turnPort) BeginSimultaneous() { g.batch.Begin() }
func (g *turnPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *turnPort) BeginAttackDeclaration() { g.combat.BeginAttackDeclaration((*combatPort)(g)) }
func (g *turnPort) BeginBlockDeclaration()  { g.combat.BeginBlockDeclaration((*combatPort)(g)) }
func (g *turnPort) BeginDamageStep()        { g.combat.BeginDamageStep((*combatPort)(g)) }
func (g *turnPort) DealCombatDamage()       { g.combat.DealCombatDamage((*combatPort)(g)) }
func (g *turnPort) EndCombat() {
	g.combat.End()
	g.layers.Changed()
}
func (g *turnPort) CeaseWaitingTriggers() { g.triggers.CeaseWaiting() }
func (g *turnPort) ExileStack()           { zonechange.ExileStack((*zoneChangesPort)(g)) }
func (g *turnPort) PerformStateBasedActions() {
	statebased.PerformUntilNone((*stateBasedActionsPort)(g))
}
func (g *turnPort) AttackersDeclared() bool { return g.combat.AttackersDeclared() }
func (g *turnPort) InFirstDamageStep() bool { return g.combat.InFirstDamageStep() }

func (g *turnPort) Untap(p model.PlayerID) { g.permanents.Untap((*permanentsPort)(g), p) }
func (g *turnPort) Draw(p model.PlayerID)  { libraries.Draw((*librariesPort)(g), p, nil) }
func (g *turnPort) AddLoreCounters(p model.PlayerID) {
	sagas.AddLoreCounters((*sagasPort)(g), p)
}
func (g *turnPort) DiscardToHandSize(p model.PlayerID) {
	discarding.ToMaximumHandSize((*discardingPort)(g), p)
}
func (g *turnPort) RemoveDamage() { g.objects.RemoveDamage() }
