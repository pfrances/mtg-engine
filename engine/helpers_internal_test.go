package engine

import (
	"testing"

	"mtg-engine/model"
)

// The helpers of the tests of package engine, which don't see those of package engine_test.

// mustPass has player p, who has priority, pass it (117.3d).
func mustPass(tb testing.TB, g *Game, p model.PlayerID) {
	tb.Helper()

	if err := g.PassPriority(p); err != nil {
		tb.Fatalf("PassPriority(%d) on turn %d, %v returned unexpected error: %v", p, g.Turn(), g.Step(), err)
	}
}

// waitedOn returns the player the game waits on; 0 once it is over.
func waitedOn(g *Game) model.PlayerID {
	q, _ := g.Question()
	return q.Player
}
