package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/discarding"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/engine/internal/statebased"
	"mtg-engine/model"
)

// turnPort is the game as its turn asks it.
type turnPort Game

func (g *turnPort) Count() PlayerID                { return g.players.Count() }
func (g *turnPort) InGame(p PlayerID) bool         { return g.players.InGame(p) }
func (g *turnPort) InGameCount() int               { return g.players.InGameCount() }
func (g *turnPort) SeatAfter(p PlayerID) PlayerID  { return g.players.SeatAfter(p) }
func (g *turnPort) NextInGame(p PlayerID) PlayerID { return g.players.NextInGame(p) }

func (g *turnPort) Over() bool      { return g.outcome.Over() }
func (g *turnPort) Waiting() bool   { return g.waiting != nil }
func (g *turnPort) Declaring() bool { return g.combat.AwaitsDeclaration() }

func (g *turnPort) Resolving() bool  { return g.stackResolving.resolving }
func (g *turnPort) ResolveTop()      { g.stackResolving.resolveTop((*stackResolvingPort)(g)) }
func (g *turnPort) StackEmpty() bool { return g.objects.StackEmpty() }

func (g *turnPort) BeforePriority() (acted, restart bool) {
	return statebased.BeforePriority((*stateBasedActionsPort)(g))
}

func (g *turnPort) ResetLandsPlayed(p PlayerID)    { g.players.ResetLandsPlayed(p) }
func (g *turnPort) TurnBegan(p PlayerID, turn int) { g.players.TurnBegan(p, turn) }
func (g *turnPort) EmptyPools()                    { g.players.EmptyPools() }
func (g *turnPort) ResetSpellsCast()               { g.spellCasting.castThisTurn.reset() }
func (g *turnPort) LayersChanged()                 { g.layers.Changed() }
func (g *turnPort) StepBegan(s Step, active PlayerID) {
	g.batch.Record((*batchPort)(g), model.StepBegan{Step: s, Active: active})
}

func (g *turnPort) TurnWouldHaveBegun(p PlayerID) {
	g.effects.EndAt((*effectsPort)(g), continuous.TurnWouldHaveBegun(p))
}
func (g *turnPort) TurnBegins(p PlayerID) {
	g.effects.EndAt((*effectsPort)(g), continuous.TurnBegins(p))
}
func (g *turnPort) Cleanup(active PlayerID, turn int) {
	g.effects.EndAt((*effectsPort)(g), continuous.CleanupOf(active, turn))
}

func (g *turnPort) PhaseInAfterLeft(left, next PlayerID) { g.objects.PhaseInAfterLeft(left, next) }
func (g *turnPort) PhaseInUnder(p PlayerID)              { phasing.PhaseInUnder((*phasingPort)(g), p) }

func (g *turnPort) BeginSimultaneous() { g.batch.Begin() }
func (g *turnPort) EndSimultaneous()   { g.batch.End((*batchPort)(g)) }

func (g *turnPort) BeginAttackDeclaration() { g.combat.BeginAttackDeclaration((*combatPort)(g)) }
func (g *turnPort) BeginBlockDeclaration()  { g.combat.BeginBlockDeclaration((*combatPort)(g)) }
func (g *turnPort) BeginDamageStep()        { g.combat.BeginDamageStep((*combatPort)(g)) }
func (g *turnPort) DealCombatDamage()       { g.combat.DealCombatDamage((*combatPort)(g)) }
func (g *turnPort) EndCombat()              { g.combat.End() }
func (g *turnPort) AttackersDeclared() bool { return g.combat.AttackersDeclared() }
func (g *turnPort) InFirstDamageStep() bool { return g.combat.InFirstDamageStep() }

func (g *turnPort) Untap(p PlayerID) { g.permanents.Untap((*permanentsPort)(g), p) }
func (g *turnPort) Draw(p PlayerID)  { libraries.Draw((*librariesPort)(g), p) }
func (g *turnPort) DiscardToHandSize(p PlayerID) {
	discarding.ToMaximumHandSize((*discardingPort)(g), p)
}
func (g *turnPort) RemoveDamage() { g.objects.RemoveDamage() }
