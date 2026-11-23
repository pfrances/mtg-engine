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

// TestRule704_3_StateBasedActionsBeforeEachPriority checks 704.3, 117.5: state-based actions are checked every time a player would receive priority, not only as a step begins.
// Ancient Tomb's mana ability deals damage without using the stack, so its controller drops to 0 life and loses as they pass priority.
func TestRule704_3_StateBasedActionsBeforeEachPriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tomb := engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
	engine.SetLife(g, 0, 2)
	mustTapForMana(t, g, 0, tomb)

	g.PassPriority() // player 1 would receive priority

	if !g.HasLost(0) {
		t.Errorf("HasLost(0) after tapping Ancient Tomb at 2 life and passing = false, want true")
	}
	g.PassPriority() // player 1
	g.PassPriority() // player 2
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() before player 3 passed = %v, want %v", got, engine.StepPrecombatMain)
	}
}
