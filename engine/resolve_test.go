package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule608_2c_InstantFollowsItsInstructionsThenGoesToTheGraveyard checks 608.2c, 608.2n: an instant spell resolving follows its instructions in order
// (Steady Progress: proliferate, then draw a card), then is put into its owner's graveyard.
func TestRule608_2c_InstantFollowsItsInstructionsThenGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.GivePoisonCounters(g, 1, 1)
	hand := len(g.Hand(0))
	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)

	passAll(g)

	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) after Steady Progress proliferated = %d, want 2", got)
	}
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) after Steady Progress resolved = %d, want %d: it drew a card", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Steady Progress"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
