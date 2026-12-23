package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestLoyalSentryDestroysTheCreatureItBlocksAndItself(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Hill Giant"}, []string{"Loyal Sentry"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if got := append(g.Permanents(0), g.Permanents(1)...); len(got) != 0 {
		t.Errorf("permanents = %q, want none", names(g, got))
	}
}
