package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

func mustNewGame(t *testing.T, n int) *engine.Game {
	t.Helper()

	g, err := engine.NewGame(n)
	if err != nil {
		t.Fatalf("NewGame(%d) returned unexpected error: %v", n, err)
	}
	return g
}

// passAll has every player pass priority once, in turn order.
func passAll(g *engine.Game) {
	for range g.PlayerCount() {
		g.PassPriority()
	}
}

// newStockedGame starts a game in which every player has a library to draw from, so nobody loses by drawing.
func newStockedGame(t *testing.T, n int) *engine.Game {
	t.Helper()

	g := mustNewGame(t, n)
	for p := range n {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island", "Island", "Island")
	}
	return g
}

// passRound has every player still in the game pass priority once, which ends the current step.
func passRound(g *engine.Game) {
	for p := range g.PlayerCount() {
		if !g.HasLost(p) {
			g.PassPriority()
		}
	}
}
