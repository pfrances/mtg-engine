package cards_test

import (
	"testing"

	"mtg-engine/model"
)

func TestGloomSowerDrainsTheControllerOfEachCreatureThatBlocksIt(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Gloom Sower"}, []string{"Grizzly Bears", "Hill Giant"})
	mustDeclareBlockers(t, g, model.Block{Blocker: blockers[0], Attacker: attackers[0]}, model.Block{Blocker: blockers[1], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if mustPlayer(t, g, 0).Life != 24 || mustPlayer(t, g, 1).Life != 16 {
		t.Errorf("life totals = %d and %d, want 24 and 16", mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life)
	}
}
