// Package priority keeps who receives priority and what follows once every player has passed: the top object of the stack resolves, or the step ends and the next one begins,
// the next turn's included (117, 500.2-500.6, 500.11, 502.4, 508.8, 510.4, 514.3, 725.2, 800.4a).
// It keeps nothing of its own: it writes the shared state. It reads the game from the state the mechanics share and asks for what is another's through [Asks].
package priority

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// standing is what tells whether a player can have priority, and what happens around it.
type standing interface {
	Over() bool      // 104.1
	Waiting() bool   // on a choice
	Declaring() bool // on a declaration of attackers or blockers (508.1, 509.1)
	Resolving() bool // a spell or ability, during which no player receives priority (608.2g)
	ResolveTop()     // 405.5
	// BeforePriority does what happens each time a player would receive priority (117.5), and reports whether it did anything, and whether it put a triggered ability on the stack.
	BeforePriority() (acted, triggered bool)
}

// turnBeginning is what the others forget as a turn begins.
type turnBeginning interface {
	ResetSpellsCast()                                            // 601.2i
	ForgetHistory(ended model.PlayerID, lapsed []model.PlayerID) // the attacks made (508.6) and the combat damage dealt (510.2)
	ForgetTurnPermanents()                                       // the permanents that entered and left this turn
	EndUntilNextTurnAbilities(p model.PlayerID)                  // the delayed triggered abilities that last until the next turn of player p (603.7b, 611.2a)
}

// combat is what the steps ask of the combat.
type combat interface {
	AttackersDeclared() bool // 508.8
	InFirstDamageStep() bool // 510.4
	EndCombat()              // 511.3
}

// combatPhaseEnding is what an effect ending the combat phase asks (725.2).
type combatPhaseEnding interface {
	CeaseWaitingTriggers()     // 725.2a
	ExileStack()               // 725.2b
	PerformStateBasedActions() // 725.2c
}

// turnBasedActions is what the game does by itself as a step begins or ends (703).
type turnBasedActions interface {
	PerformTurnBasedActions(s model.Step) // 703.4
	EmptyManaPools()                      // 703.4q
}

// Asks is what priority and the steps ask of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	replacement.Asks // a step an effect has a player skip (614.10)
	standing
	turnBeginning
	combat
	combatPhaseEnding
	turnBasedActions
	EndEffectsAt(m continuous.Moment) // what lasts until then (500.4, 611.2a)
	EndThisCombatAbilities()          // the delayed triggered abilities that last "this combat" (603.7b)
}

// Holder reports the player who has priority; ok is false when nobody does.
func Holder(w *world.State, g Asks) (p model.PlayerID, ok bool) {
	if g.Over() || g.Waiting() || g.Declaring() {
		return 0, false
	}
	return w.Turn.Priority(), true
}

// Has reports whether player p has priority.
func Has(w *world.State, g Asks, p model.PlayerID) bool {
	q, ok := Holder(w, g)
	return ok && q == p
}

// Give gives priority to player p once what comes before it is done (117.5), or to the next player in turn order still in the game
// if p has left it by then (800.4a, 800.4j). While a spell or ability resolves, no player receives priority, whatever its instructions have a player do (608.2g),
// so it does nothing: what comes before priority, the state-based actions (704.4) and the triggered abilities (603.3), waits for the end of the resolution.
func Give(w *world.State, g Asks, p model.PlayerID) {
	if g.Resolving() {
		return
	}
	if _, triggered := g.BeforePriority(); triggered {
		w.Players.ForgetPasses() // everyone passes again with the ability on the stack (117.4); a player leaving is no action, and forgets none
	}
	if g.Over() {
		return
	}
	if !w.Players.InGame(p) {
		p = w.Players.NextInGame(p)
	}
	w.Turn.SetPriority(p)
}

// Retain gives priority back to the player who has it after they act (117.3c), which breaks the succession of passes (117.4).
func Retain(w *world.State, g Asks) {
	w.Players.ForgetPasses()
	Give(w, g, w.Turn.Priority())
}

// Pass passes priority to the next player in turn order (117.3d); it does nothing when no player has priority.
// Once every player still in the game has passed in succession, the top object of the stack resolves, or the step ends if the stack is empty (117.4, 500.2).
func Pass(w *world.State, g Asks) {
	if _, ok := Holder(w, g); !ok {
		return
	}
	w.Players.Pass(w.Turn.Priority())
	if w.Players.AllPassed() {
		allPassed(w, g)
		return
	}
	passToNext(w, g) // 117.3d
}

// HolderLeft passes the priority of the player who had it, who has left the game, to the next one (800.4a).
func HolderLeft(w *world.State, g Asks) { passToNext(w, g) }

// passToNext gives priority to the next player in turn order, once what comes before it is done (117.5). Every player still in the game may then have passed
// in succession, as the only one who hadn't has left it (800.4a, 800.4j): they don't pass again (117.4).
func passToNext(w *world.State, g Asks) {
	Give(w, g, w.Players.NextInGame(w.Turn.Priority()))
	if !g.Over() && w.Players.AllPassed() {
		allPassed(w, g)
	}
}

// allPassed resolves the top object of the stack, or ends the step if the stack is empty: every player still in the game has passed in succession (117.4, 500.2).
func allPassed(w *world.State, g Asks) {
	if !w.Objects.StackEmpty() {
		g.ResolveTop()
		return
	}
	endStep(w, g, false)
	if s := w.Turn.Step(); s == model.StepCleanup || s == model.StepCombatDamage && g.InFirstDamageStep() {
		w.Turn.RepeatStep() // 514.3a: another cleanup step; 510.4: the second combat damage step
	}
	advance(w, g)
}

// AfterResolving gives the active player priority once a spell or ability has resolved (117.3b), the passes made before counting no longer (117.4).
// One that ended the combat phase has creatures leave combat and the next phase begin instead (725.2d), unless the game is over (104.1).
func AfterResolving(w *world.State, g Asks) {
	w.Players.ForgetPasses()
	if w.Turn.TakeCombatPhaseEnded() && !g.Over() {
		endStep(w, g, true)
		advance(w, g)
		return
	}
	Give(w, g, w.Turn.Active())
}
