package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPlatinumAngelKeepsItsControllerInTheGameAndItsOpponentsFromWinning checks "You can't lose the game and your opponents can't win the game," both of them.
func TestPlatinumAngelKeepsItsControllerInTheGameAndItsOpponentsFromWinning(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{{Life: 20, Library: []string{"Island"}}, {Life: 0}, {Life: 0}},
		Battlefield: []engine.Permanent{
			{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, 1)},
			{Card: "Platinum Angel", Owner: 1, EnteredUnder: 1},
		},
	})

	passRound(g)

	if g.HasLost(1) || !g.HasLost(2) || g.IsOver() {
		t.Errorf("HasLost(1), HasLost(2), IsOver() = %t, %t, %t, want false, true, false", g.HasLost(1), g.HasLost(2), g.IsOver())
	}
}
