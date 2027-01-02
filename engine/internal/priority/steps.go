package priority

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// BeginTurn begins the next turn, with its untap step.
func BeginTurn(w *world.State, g Asks) {
	beginTurn(w, g)
	BeginStep(w, g, model.StepUntap)
}

// BeginStep begins step s, what is left of the turn being what comes after it when nothing adds to it.
func BeginStep(w *world.State, g Asks, s model.Step) {
	w.Turn.ScheduleFrom(s)
	// 103.8a: in a two-player game the starting player skips the draw step of their first turn; 103.8c: in a larger game nobody does. It is the turn's own that is skipped,
	// so it is left out of what the turn has, and a draw step an effect adds happens.
	if w.Players.Count() == 2 && w.Turn.Number() == 1 {
		w.Turn.RemoveStep(model.StepDraw)
		if s == model.StepDraw {
			advance(w, g)
			return
		}
	}
	begin(w, g, s)
}

// advance begins the next step of the turn, or the next turn once this one has none left.
func advance(w *world.State, g Asks) {
	if s, ok := w.Turn.NextStep(); ok {
		begin(w, g, s)
		return
	}
	BeginTurn(w, g)
}

// begin begins the step, has its turn-based actions performed (703.3), then gives the active player priority if the step has any (117.3a).
// A step that doesn't happen is passed over for the next one.
func begin(w *world.State, g Asks, s model.Step) {
	active := w.Turn.Active()
	if s == model.StepUntap {
		w.Players.TurnBegan(active, w.Turn.Number()) // the active player's most recent turn is now this one, whether or not they skip its untap step (302.6)
	}
	if skips(w, g, s) {
		advance(w, g)
		return
	}
	w.Turn.EnterStep(s)
	w.Layers.ChangedIfRead(layers.Steps)
	w.Players.ForgetPasses()
	g.EndEffectsAt(continuous.StepBegins(s, active)) // 500.4
	w.Players.ForgetStepDraws()
	w.Record(model.StepBegan{Step: s, Active: active, Added: w.Turn.Added()}, g) // 500.6
	g.PerformTurnBasedActions(s)
	if g.Declaring() {
		return // 508.1, 509.1: declaring attackers or blockers comes before anyone receives priority
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps; what happens during the untap step waits for the upkeep,
	// but players receive priority during the cleanup step if state-based actions are performed or abilities trigger in it (514.3a).
	if s == model.StepCleanup {
		acted, _ := g.BeforePriority()
		switch {
		case g.Over():
		case acted:
			Give(w, g, active)
		default:
			endStep(w, g, false)
			advance(w, g)
		}
		return
	}
	if s == model.StepUntap {
		endStep(w, g, false)
		advance(w, g)
		return
	}
	Give(w, g, active) // 117.3a
}

// skips reports whether the step doesn't happen.
func skips(w *world.State, g Asks, s model.Step) bool {
	return (s == model.StepDeclareBlockers || s == model.StepCombatDamage) && !g.AttackersDeclared() || replacement.SkipsStep(w, g, s, w.Turn.Active()) // 508.8, 500.11
}

// beginTurn begins the next turn (500.7). Its player becomes the active player, and the effects that last until it begins end (611.2a, 701.15a).
// The turns of players who have left the game don't begin (800.4k), and what lasts until them ends where they would have (800.4m).
func beginTurn(w *world.State, g Asks) {
	ended := w.Turn.Active()
	lapsed := w.Turn.BeginNext(w.Players)
	next := w.Turn.Active()
	w.Layers.Changed()               // a view lists the players from the active one
	w.Players.ResetLandsPlayed(next) // 305.2
	g.ResetSpellsCast()
	w.Players.ResetTurnTallies() // the cards drawn and the life gains counted (603.2)
	w.Objects.ForgetTurnMemory()
	g.ForgetHistory(ended, lapsed)
	g.ForgetTurnPermanents()
	// What ends as a turn begins does so after the turn number changes, and not before: the batch each ending closes settles the game, which notes what changed controllers as of the turn it is then.
	// A turn skipped by an effect (614.10a) isn't this moment: "the next occurrence" waits for the first that isn't skipped.
	for _, q := range lapsed {
		g.EndEffectsAt(continuous.TurnWouldHaveBegun(q)) // 800.4m
		w.Objects.PhaseInAfterLeft(q, next)              // 702.26n
	}
	g.EndEffectsAt(continuous.TurnBegins(next)) // 611.2a
	g.EndUntilNextTurnAbilities(next)           // 611.2a
}

// endStep runs what happens as a step ends: unspent mana empties from every pool (500.5), and, as the end of combat step ends (511.3) or as the step ends because
// an effect has ended the combat phase (725.2d), creatures leave combat and what lasts "this combat" ends.
func endStep(w *world.State, g Asks, combatPhaseEnded bool) {
	g.EmptyManaPools()
	if combatPhaseEnded || w.Turn.Step() == model.StepEndOfCombat {
		g.EndCombat()
		g.EndThisCombatAbilities()
	}
}
