package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSeizeTheDayUntapsAndAddsACombatAndAMainPhase checks "Untap target creature. After this main phase, there is an additional combat phase followed by an
// additional main phase." and "Flashback {2}{R}".
func TestSeizeTheDayUntapsAndAddsACombatAndAMainPhase(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Seize the Day"}, with(lands("Mountain", 7), "Hill Giant")...)
	s.Battlefield[0].Tapped = true
	g := mustGameAt(t, s)
	giant := model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID)

	mustCast(t, g, "Seize the Day", giant)
	mustResolveStack(t, g)

	if mustPermanentNamed(t, g, 0, "Hill Giant").Tapped {
		t.Error("Hill Giant is tapped, want it untapped")
	}
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustCastWithFlashback(t, g, "Seize the Day", engine.CastChoices{Targets: [][]model.Target{{giant}}})
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat) // a third combat
	mustPassTo(t, g, 3, model.StepPostcombatMain)
}

// TestSeizeTheDayAddsNoCombatOutsideAMainPhase checks "After this main phase": cast in combat, as Vedalken Orrery lets you, there is none to add it after.
func TestSeizeTheDayAddsNoCombatOutsideAMainPhase(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Seize the Day"}, with(lands("Mountain", 4), "Hill Giant", "Vedalken Orrery")...)
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)

	mustCast(t, g, "Seize the Day", model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
	mustResolveStack(t, g)

	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustPass(t, g, 0)
	mustPass(t, g, 1)
	if got := g.Step(); got != model.StepPostcombatMain {
		t.Errorf("Step() after the combat = %v, want %v", got, model.StepPostcombatMain)
	}
}
