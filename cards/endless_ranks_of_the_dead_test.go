package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestEndlessRanksOfTheDeadCreatesHalfAsManyZombiesAsYouControlAtYourUpkeep checks "At the beginning of your upkeep, create X 2/2 black Zombie creature
// tokens, where X is half the number of Zombies you control, rounded down.": not at an opponent's upkeep, nor counting their Zombies.
func TestEndlessRanksOfTheDeadCreatesHalfAsManyZombiesAsYouControlAtYourUpkeep(t *testing.T) {
	t.Parallel()

	zombies := with(theirs("Severed Legion"), "Endless Ranks of the Dead", "Severed Legion", "Severed Legion", "Khenra Eternal")
	g := mustGameAt(t, mainPhase(nil, zombies...))

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := countNamed(g, 0, "Zombie Token"); got != 0 {
		t.Fatalf("player 0 has %d Zombie tokens after the opponent's upkeep, want none", got)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if got := countNamed(g, 0, "Zombie Token"); got != 1 {
		t.Errorf("player 0 has %d Zombie tokens, want 1", got)
	}
}
