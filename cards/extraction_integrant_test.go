package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestExtractionIntegrantGivesMenaceAndShrinksTheBlockers(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Extraction Integrant"}, []string{"Grizzly Bears", "Hill Giant"})
	if err := g.DeclareBlockers(1, []engine.Block{{Blocker: blockers[0], Attacker: attackers[0]}}); err == nil {
		t.Fatal("DeclareBlockers(1) of one blocker succeeded, want an error: menace (702.111b)")
	}
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})
	mustResolveStack(t, g)

	for i, want := range [][2]int{{1, 1}, {2, 2}} {
		if o, _ := g.Object(blockers[i]); o.Power != want[0] || o.Toughness != want[1] {
			t.Errorf("%s is %d/%d, want %d/%d", o.Name, o.Power, o.Toughness, want[0], want[1])
		}
	}
}
