package players_test

import (
	"testing"

	"mtg-engine/engine/internal/players"
)

// TestRule104_1_AGameEndsOnce checks 104.1: a game that has been won or drawn keeps that outcome, whatever would end it after.
func TestRule104_1_AGameEndsOnce(t *testing.T) {
	t.Parallel()

	ps := players.New(3)
	var won, drawn players.Outcome
	won.Win(1)
	drawn.Draw()

	won.Draw()
	drawn.Win(1)
	ps.Leave(0)
	ps.Leave(1)
	drawn.Decide(ps)

	if winner, ok := won.Winner(); !ok || winner != 1 {
		t.Errorf("Winner() of a game won, then drawn = %d, %t, want 1, true", winner, ok)
	}
	if winner, ok := drawn.Winner(); ok {
		t.Errorf("Winner() of a game drawn, then won = %d, true, want none", winner)
	}
}
