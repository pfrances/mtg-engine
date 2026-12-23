package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestGloomSowerDrainsTheControllerOfEachCreatureThatBlocksIt(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Gloom Sower"}, []string{"Grizzly Bears", "Hill Giant"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if g.Life(0) != 24 || g.Life(1) != 16 {
		t.Errorf("life totals = %d and %d, want 24 and 16", g.Life(0), g.Life(1))
	}
}
