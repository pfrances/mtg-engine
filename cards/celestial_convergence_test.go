package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCelestialConvergenceEndsTheGameAsItsLastOmenCounterIsRemoved checks "remove an omen counter [...] If there are no omen counters on this enchantment, the player with
// the highest life total wins the game. If two or more players are tied for highest life total, the game is a draw," as printed.
func TestCelestialConvergenceEndsTheGameAsItsLastOmenCounterIsRemoved(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		omens  int
		life   []int
		over   bool
		winner model.PlayerID
		won    bool
	}{
		{name: "an omen counter left", omens: 2, life: []int{20, 25, 15}},
		{name: "one player ahead", omens: 1, life: []int{20, 25, 15}, over: true, winner: 1, won: true},
		{name: "two players tied for the most", omens: 1, life: []int{25, 25, 15}, over: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			players := make([]engine.PlayerStart, len(tc.life))
			for p, life := range tc.life {
				players[p] = engine.PlayerStart{Life: life, Library: engine.NewLibrary("Island")}
			}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepUpkeep, Players: players,
				Battlefield: []engine.Permanent{{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, tc.omens)}},
			})

			passRound(t, g)

			if winner, won := g.Winner(); g.IsOver() != tc.over || won != tc.won || winner != tc.winner {
				t.Errorf("IsOver(), Winner() = %t, %d, %t, want %t, %d, %t", g.IsOver(), winner, won, tc.over, tc.winner, tc.won)
			}
		})
	}
}
