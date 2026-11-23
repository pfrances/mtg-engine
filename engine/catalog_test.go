package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestPhyrexianArenaDrawsAndLosesLifeInItsControllersUpkeep checks Phyrexian Arena: at the beginning of its controller's upkeep (603.2b), they draw a card and lose 1 life;
// it doesn't trigger in another player's upkeep.
func TestPhyrexianArenaDrawsAndLosesLifeInItsControllersUpkeep(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	engine.PutOntoBattlefield(g, 0, "Phyrexian Arena")
	mustPassUntil(t, g, 5, engine.StepUpkeep)
	hand := len(g.Hand(0))

	passAll(g) // the ability resolves

	if got := g.Life(0); got != 39 {
		t.Errorf("Life(0) = %d, want 39: the ability triggered in player 0's upkeep only", got)
	}
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}
