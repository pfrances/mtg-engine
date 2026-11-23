package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule903_7_CommanderPlayersStartAt40Life checks 903.7: each player in a Commander game sets their life total to 40.
func TestRule903_7_CommanderPlayersStartAt40Life(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)

	for p := range g.PlayerCount() {
		if got := g.Life(p); got != 40 {
			t.Errorf("Life(%d) = %d, want 40", p, got)
		}
	}
}

// TestRule704_5a_ZeroOrLessLifeLoses checks 704.5a: a player with 0 or less life loses the game the next time state-based actions are checked.
func TestRule704_5a_ZeroOrLessLifeLoses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		life int
	}{
		{name: "zero", life: 0},
		{name: "negative", life: -3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			engine.SetLife(g, 1, tc.life)

			passAll(g) // the draw step begins, and state-based actions are checked before player 0 receives priority

			if !g.HasLost(1) {
				t.Errorf("HasLost(1) at %d life = false, want true", tc.life)
			}
			if g.HasLost(0) {
				t.Errorf("HasLost(0) at %d life = true, want false", g.Life(0))
			}
		})
	}
}
