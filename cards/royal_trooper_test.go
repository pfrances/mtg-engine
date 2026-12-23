package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestRoyalTrooperGetsPlusTwoPlusTwoAsItBlocks(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{"Royal Trooper"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 4 || o.Toughness != 4 {
		t.Errorf("Royal Trooper is %d/%d, want 4/4", o.Power, o.Toughness)
	}
}
