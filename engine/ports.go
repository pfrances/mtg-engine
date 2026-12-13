package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// A port is the game, or the writer of its fingerprint, as a mechanic asks it: each method makes one call, or one read of the game's own state, with no branch, loop or write, as a rule belongs to a mechanic (docs/engine.md).

// playersPort is the game as its players ask it about the rules in force (119.7, 119.8).
type playersPort Game

func (g *playersPort) CantGainLife(p PlayerID) bool {
	return isRuledFor[model.CantGainLife]((*Game)(g), p)
}

func (g *playersPort) CantLoseLife(p PlayerID) bool {
	return isRuledFor[model.CantLoseLife]((*Game)(g), p)
}

// mechanicWriter is the fingerprint's writer as the mechanics write their state in it, a method for each kind of value.
type mechanicWriter writer

func (w *mechanicWriter) Num(n int)                 { (*writer)(w).num(n) }
func (w *mechanicWriter) Flag(v bool)               { (*writer)(w).flag(v) }
func (w *mechanicWriter) Mana(m Mana)               { ints((*writer)(w), m[:]) }
func (w *mechanicWriter) Counters(c model.Counters) { (*writer)(w).counters(c) }
func (w *mechanicWriter) Open()                     { (*writer)(w).open() }
func (w *mechanicWriter) Close()                    { (*writer)(w).close() }

// turnPort is the game as its turn asks it.
type turnPort Game

func (g *turnPort) Count() PlayerID                { return g.players.Count() }
func (g *turnPort) InGame(p PlayerID) bool         { return g.players.InGame(p) }
func (g *turnPort) InGameCount() int               { return g.players.InGameCount() }
func (g *turnPort) SeatAfter(p PlayerID) PlayerID  { return g.players.SeatAfter(p) }
func (g *turnPort) NextInGame(p PlayerID) PlayerID { return g.players.NextInGame(p) }

func (g *turnPort) Over() bool      { return g.over }
func (g *turnPort) Waiting() bool   { return g.waiting != nil }
func (g *turnPort) Declaring() bool { return g.combat.awaitsDeclaration() }

func (g *turnPort) Resolving() bool  { return g.resolving }
func (g *turnPort) ResolveTop()      { (*Game)(g).resolveTop() }
func (g *turnPort) StackEmpty() bool { return g.objects.stackEmpty() }

func (g *turnPort) BeforePriority() (acted, restart bool) { return (*Game)(g).beforePriority() }

func (g *turnPort) ResetLandsPlayed(p PlayerID)    { g.players.ResetLandsPlayed(p) }
func (g *turnPort) TurnBegan(p PlayerID, turn int) { g.players.TurnBegan(p, turn) }
func (g *turnPort) EmptyPools()                    { g.players.EmptyPools() }
func (g *turnPort) ResetSpellsCast()               { g.castThisTurn.reset() }
func (g *turnPort) LayersChanged()                 { (*Game)(g).layersChanged() }
func (g *turnPort) StepBegan(s Step, active PlayerID) {
	(*Game)(g).record(model.StepBegan{Step: s, Active: active})
}

func (g *turnPort) TurnWouldHaveBegun(p PlayerID) { (*Game)(g).endAt(turnWouldHaveBegun(p)) }
func (g *turnPort) TurnBegins(p PlayerID)         { (*Game)(g).endAt(turnBegins(p)) }
func (g *turnPort) Cleanup(active PlayerID, turn int) {
	(*Game)(g).endAt(cleanupOf(active, turn))
}

func (g *turnPort) PhaseInAfterLeft(left, next PlayerID) { g.objects.phaseInAfterLeft(left, next) }
func (g *turnPort) PhaseInUnder(p PlayerID)              { (*Game)(g).phaseInUnder(p) }

func (g *turnPort) BeginSimultaneous() { (*Game)(g).beginSimultaneous() }
func (g *turnPort) EndSimultaneous()   { (*Game)(g).endSimultaneous() }

func (g *turnPort) BeginAttackDeclaration() { (*Game)(g).beginAttackDeclaration() }
func (g *turnPort) BeginBlockDeclaration()  { (*Game)(g).beginBlockDeclaration() }
func (g *turnPort) BeginDamageStep()        { (*Game)(g).beginDamageStep() }
func (g *turnPort) DealCombatDamage()       { (*Game)(g).dealCombatDamage() }
func (g *turnPort) EndCombat()              { g.combat.end() }
func (g *turnPort) HasAttackers() bool      { return g.combat.hasAttackers() }
func (g *turnPort) InFirstDamageStep() bool { return g.combat.inFirstDamageStep() }

func (g *turnPort) Untap(p PlayerID)             { (*Game)(g).untap(p) }
func (g *turnPort) Draw(p PlayerID)              { (*Game)(g).draw(p) }
func (g *turnPort) DiscardToHandSize(p PlayerID) { (*Game)(g).discardToMaximumHandSize(p) }
func (g *turnPort) RemoveDamage()                { g.objects.removeDamage() }

// layerInput is the game as its layers ask it ([layerGame]).
type layerInput Game

func (g *layerInput) Battlefield() []ObjectID         { return g.objects.battlefield }
func (g *layerInput) PhasedOut() []ObjectID           { return g.objects.phasedOut }
func (g *layerInput) Object(id ObjectID) *layerObject { return &g.objects.byID[id].layerObject }
func (g *layerInput) IsAbility(id ObjectID) bool      { return g.objects.isAbility(id) }
func (g *layerInput) Owner(id ObjectID) PlayerID      { return g.objects.owner(id) }
func (g *layerInput) EffectCount() int                { return len(g.effects) }
func (g *layerInput) Effect(i int) *layeredPart       { return &g.effects[i].layeredPart }
func (g *layerInput) InGame(p PlayerID) bool          { return g.players.InGame(p) }
func (g *layerInput) Checks() (int, func(err error))  { return g.checks.RecomputeEvery, g.checks.Report }

func (g *layerInput) Entry(id ObjectID) *cardtext.Entry {
	return g.objects.cards[g.objects.byID[id].card].entry
}

func (g *layerInput) ObjectIn(id ObjectID, c *characteristics, st objectState) model.Object {
	return g.objects.objectIn(id, *c, st)
}

func (g *layerInput) View(v model.View, source ObjectID, you PlayerID, table []layeredRow) model.View {
	return (*Game)(g).viewOfTable(v, source, you, table)
}
