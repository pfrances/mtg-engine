package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGravebornMuseDrawsAndLosesAsMuchAsTheZombiesYouControlAtYourUpkeep checks "At the beginning of your upkeep, you draw X cards and lose X life, where X is
// the number of Zombies you control.": not at an opponent's upkeep, nor counting their Zombies.
func TestGravebornMuseDrawsAndLosesAsMuchAsTheZombiesYouControlAtYourUpkeep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Graveborn Muse", "Khenra Eternal")...))

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Fatalf("Player(0).Life = %d after the opponent's upkeep, want 20", got)
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
	if got := handSize(g); got != 2 {
		t.Errorf("player 0 has %d cards in hand, want 2", got)
	}
}
