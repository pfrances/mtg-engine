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

// TestRule704_5q_PlusOneAndMinusOneCountersAnnihilate checks 704.5q: a permanent with both +1/+1 and -1/-1 counters on it loses N of each as a state-based action,
// N being the smaller of the two numbers.
func TestRule704_5q_PlusOneAndMinusOneCountersAnnihilate(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 3)
	engine.PutCounters(g, bears, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // state-based actions are checked as player 1 would receive priority

	if got := g.Counters(bears, engine.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2", got)
	}
	if got := g.Counters(bears, engine.CounterKindMinusOneMinusOne); got != 0 {
		t.Errorf("Counters(Grizzly Bears, -1/-1) = %d, want 0", got)
	}
}
