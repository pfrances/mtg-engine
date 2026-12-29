package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestHulkingRaptorAddsTwoGreenManaInYourFirstMainPhase checks "At the beginning of your first main phase, add {G}{G}.".
func TestHulkingRaptorAddsTwoGreenManaInYourFirstMainPhase(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Hulking Raptor")...)
	s.Step = model.StepUpkeep
	g := mustGameAt(t, s)

	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorGreen]; got != 2 {
		t.Errorf("green mana in player 0's pool = %d, want 2", got)
	}
}
