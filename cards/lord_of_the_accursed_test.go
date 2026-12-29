package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLordOfTheAccursedGivesOtherZombiesYouControlPlusOne checks "Other Zombies you control get +1/+1.".
func TestLordOfTheAccursedGivesOtherZombiesYouControlPlusOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Lord of the Accursed", "Khenra Eternal", "Grizzly Bears")...))

	for _, tc := range []struct {
		player model.PlayerID
		name   string
		pt     [2]int
	}{
		{0, "Khenra Eternal", [2]int{3, 3}},
		{0, "Lord of the Accursed", [2]int{2, 3}},
		{0, "Grizzly Bears", [2]int{2, 2}},
		{1, "Severed Legion", [2]int{2, 2}},
	} {
		if got := ptOf(t, g, tc.player, tc.name); got != tc.pt {
			t.Errorf("player %d's %s is %v, want %v", tc.player, tc.name, got, tc.pt)
		}
	}
}

// TestLordOfTheAccursedGivesAllZombiesMenace checks "{1}{B}, {T}: All Zombies gain menace until end of turn.".
func TestLordOfTheAccursedGivesAllZombiesMenace(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Lord of the Accursed", "Grizzly Bears", "Swamp", "Swamp")...))

	mustActivate(t, g, "Lord of the Accursed", 1, engine.CastChoices{})
	mustResolveStack(t, g)

	for _, tc := range []struct {
		player model.PlayerID
		name   string
		menace bool
	}{
		{0, "Lord of the Accursed", true},
		{0, "Grizzly Bears", false},
		{1, "Severed Legion", true},
	} {
		if got := mustPermanentNamed(t, g, tc.player, tc.name).Keywords.Has(model.KeywordMenace); got != tc.menace {
			t.Errorf("player %d's %s has menace: %t, want %t", tc.player, tc.name, got, tc.menace)
		}
	}

	mustPassTo(t, g, 4, model.StepUpkeep)

	if mustPermanentNamed(t, g, 0, "Lord of the Accursed").Keywords.Has(model.KeywordMenace) {
		t.Error("Lord of the Accursed has menace in the next turn, want none")
	}
}
