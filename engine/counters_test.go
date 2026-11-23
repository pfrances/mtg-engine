package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule122_1a_PlusOneCountersAddToPowerAndToughness checks 122.1a, 613.4c: each +1/+1 counter on a creature adds 1 to its power and 1 to its toughness.
func TestRule122_1a_PlusOneCountersAddToPowerAndToughness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 2)

	if got := g.Power(bears); got != 4 {
		t.Errorf("Power(Grizzly Bears) with two +1/+1 counters = %d, want 4", got)
	}
	if got := g.Toughness(bears); got != 4 {
		t.Errorf("Toughness(Grizzly Bears) with two +1/+1 counters = %d, want 4", got)
	}
}
