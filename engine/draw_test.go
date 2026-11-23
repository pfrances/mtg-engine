package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// 504.1: the active player draws a card at the start of the draw step.
// 103.8c: outside Two-Headed Giant, no player in a multiplayer game skips the draw of their first turn.
func TestRule504_1_ActivePlayerDrawsInDrawStep_EvenOnFirstTurn(t *testing.T) {
	t.Parallel()

	g := engine.NewGame(4)
	engine.PutOnTopOfLibrary(g, 0, "Forest", "Island")

	passAll(g) // upkeep ends, the draw step begins

	if got := g.Step(); got != engine.Draw {
		t.Fatalf("Step() = %v, want %v", got, engine.Draw)
	}
	if got, want := g.Hand(0), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
	if got := g.LibrarySize(0); got != 1 {
		t.Errorf("LibrarySize(0) = %d, want 1", got)
	}
	if got := g.Hand(1); len(got) != 0 {
		t.Errorf("Hand(1) during player 0's draw step = %v, want empty", got)
	}
}

// 704.5b: a player who attempted to draw from an empty library since the last check of state-based actions loses the game.
func TestRule704_5b_DrawingFromAnEmptyLibraryLoses(t *testing.T) {
	t.Parallel()

	g := engine.NewGame(4)

	passAll(g) // player 0 draws from an empty library

	if !g.HasLost(0) {
		t.Errorf("HasLost(0) after drawing from an empty library = false, want true")
	}
	if g.HasLost(1) {
		t.Errorf("HasLost(1) = true, want false: player 1 has not drawn")
	}
}
