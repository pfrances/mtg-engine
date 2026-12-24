package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestCrawGiantGetsPlusTwoPlusTwoForEachBlockerBeyondTheFirst(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Craw Giant"}, []string{"Grizzly Bears", "Grizzly Bears"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(attackers[0]); o.Power != 8 || o.Toughness != 6 {
		t.Errorf("Craw Giant is %d/%d, want 8/6", o.Power, o.Toughness)
	}
}
