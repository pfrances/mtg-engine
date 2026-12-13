package engine

import (
	"mtg-engine/engine/internal/layers"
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

// combatPort is the game as its combat asks it.
type combatPort Game

func (g *combatPort) Object(id ObjectID) model.Object        { return (*Game)(g).objectOf(id) }
func (g *combatPort) Types(id ObjectID) TypeSet              { return (*Game)(g).characteristics(id).Types }
func (g *combatPort) IsCreature(id ObjectID) bool            { return (*Game)(g).isCreature(id) }
func (g *combatPort) HasKeyword(id ObjectID, k Keyword) bool { return (*Game)(g).hasKeyword(id, k) }
func (g *combatPort) Power(id ObjectID) int                  { return (*Game)(g).characteristics(id).Power }
func (g *combatPort) Toughness(id ObjectID) int              { return (*Game)(g).characteristics(id).Toughness }
func (g *combatPort) Controller(id ObjectID) PlayerID        { return (*Game)(g).controller(id) }
func (g *combatPort) Name(id ObjectID) string                { return (*Game)(g).Name(id) }

func (g *combatPort) ControlledBy(p PlayerID) []ObjectID { return (*Game)(g).permanentsControlledBy(p) }
func (g *combatPort) Controls(p PlayerID, id ObjectID) bool {
	return (*Game)(g).permanentControlledBy(p, id) != nil
}
func (g *combatPort) OnBattlefield(id ObjectID) bool { return g.objects.permanent(id) != nil }
func (g *combatPort) Tapped(id ObjectID) bool        { return g.objects.byID[id].tapped }
func (g *combatPort) Damage(id ObjectID) int         { return g.objects.byID[id].damage }
func (g *combatPort) SummoningSick(id ObjectID) bool { return (*Game)(g).isSummoningSick(id) }

func (g *combatPort) Active() PlayerID        { return g.turn.Active() }
func (g *combatPort) Step() Step              { return g.turn.Step() }
func (g *combatPort) GivePriority(p PlayerID) { g.turn.GivePriority((*turnPort)(g), p) }

func (g *combatPort) Count() PlayerID        { return g.players.Count() }
func (g *combatPort) InGame(p PlayerID) bool { return g.players.InGame(p) }

func (g *combatPort) Over() bool                   { return g.over }
func (g *combatPort) Waiting() bool                { return g.waiting != nil }
func (g *combatPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }

func (g *combatPort) Tap(id ObjectID) { (*Game)(g).setTapped(id, true) }

func (g *combatPort) BeginSimultaneous()   { (*Game)(g).beginSimultaneous() }
func (g *combatPort) EndSimultaneous()     { (*Game)(g).endSimultaneous() }
func (g *combatPort) Record(e model.Event) { (*Game)(g).record(e) }

func (g *combatPort) DealDamage(dealt []model.ProposedDamage) { (*Game)(g).dealDamage(dealt) }
func (g *combatPort) Chosen(c Choice) []int                   { return (*Game)(g).chosen(c) }

func (g *combatPort) RulesEffectsInto(dst []rulesEffect) []rulesEffect {
	return (*Game)(g).rulesEffectsInto(dst)
}

func (g *combatPort) CantBeBlockedRules(effects []rulesEffect) []rule[model.CantBeBlocked] {
	return rulesOf[model.CantBeBlocked]((*Game)(g), effects)
}

func (g *combatPort) CantBlockRules(effects []rulesEffect) []rule[model.CantBlock] {
	return rulesOf[model.CantBlock]((*Game)(g), effects)
}

func (g *combatPort) MinimumBlockerRules(effects []rulesEffect) []rule[model.MinimumBlockers] {
	return rulesOf[model.MinimumBlockers]((*Game)(g), effects)
}

// layerInput is the game as its layers ask it.
type layerInput Game

func (g *layerInput) Battlefield() []ObjectID           { return g.objects.battlefield }
func (g *layerInput) PhasedOut() []ObjectID             { return g.objects.phasedOut }
func (g *layerInput) Object(id ObjectID) *layers.Object { return &g.objects.byID[id].Object }
func (g *layerInput) Owner(id ObjectID) PlayerID        { return g.objects.owner(id) }
func (g *layerInput) EffectCount() int                  { return len(g.effects) }
func (g *layerInput) Effect(i int) *layers.Effect       { return &g.effects[i].Effect }
func (g *layerInput) InGame(p PlayerID) bool            { return g.players.InGame(p) }
func (g *layerInput) Checks() (int, func(err error))    { return g.checks.RecomputeEvery, g.checks.Report }

func (g *layerInput) ObjectIn(id ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.objects.objectIn(id, c, st)
}

func (g *layerInput) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return g.objects.indicates(filter, v, id, c, st)
}

func (g *layerInput) View(v model.View, source ObjectID, you PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(v, source, you, table)
}
