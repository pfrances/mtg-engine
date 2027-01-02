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
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 0}, {Life: 0}},
		Battlefield: []engine.Permanent{
			{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, 1)},
			{Card: "Platinum Angel", Owner: 1, EnteredUnder: 1},
		},
	})

	passRound(t, g)

	if mustPlayer(t, g, 1).Lost || !mustPlayer(t, g, 2).Lost || g.IsOver() {
		t.Errorf("Player(1).Lost, Player(2).Lost, IsOver() = %t, %t, %t, want false, true, false", mustPlayer(t, g, 1).Lost, mustPlayer(t, g, 2).Lost, g.IsOver())
	}
}
