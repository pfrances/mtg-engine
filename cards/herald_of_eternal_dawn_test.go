package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHeraldOfEternalDawnKeepsItsControllerInTheGameAndItsOpponentsFromWinning checks "You can't lose the game and your opponents can't win the game.".
func TestHeraldOfEternalDawnKeepsItsControllerInTheGameAndItsOpponentsFromWinning(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 0}, {Life: 0}},
		Battlefield: []engine.Permanent{
			{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, 1)},
			{Card: "Herald of Eternal Dawn", Owner: 1, EnteredUnder: 1},
		},
	})

	passRound(t, g)

	if mustPlayer(t, g, 1).Lost || !mustPlayer(t, g, 2).Lost || g.IsOver() {
		t.Errorf("Player(1).Lost, Player(2).Lost, IsOver() = %t, %t, %t, want false, true, false", mustPlayer(t, g, 1).Lost, mustPlayer(t, g, 2).Lost, g.IsOver())
	}
}

// TestHeraldOfEternalDawnIsCastOnAnOpponentsTurn checks "Flash".
func TestHeraldOfEternalDawnIsCastOnAnOpponentsTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Herald of Eternal Dawn"}, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPass(t, g, 1)

	mustCastAndResolve(t, g, "Herald of Eternal Dawn")

	if got := countNamed(g, 0, "Herald of Eternal Dawn"); got != 1 {
		t.Errorf("player 0 controls %d Heralds, want 1", got)
	}
}
