package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHeartlessActDestroysOnlyACreatureWithNoCounters checks "Destroy target creature with no counters on it." (122.1): not one with a counter of any kind.
func TestHeartlessActDestroysOnlyACreatureWithNoCounters(t *testing.T) {
	t.Parallel()

	permanents := permanentsNamed("Swamp", "Swamp", "Grizzly Bears")
	permanents = append(permanents, engine.Permanent{Card: "Hill Giant", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)})
	g := mustGameAt(t, mainPhase([]string{"Heartless Act"}, permanents...))
	destroying := func(name string) engine.CastChoices {
		return engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 0, name).ID)}}}
	}

	if err := g.CastSpell(0, g.Hand(0)[0], destroying("Hill Giant")); err == nil {
		t.Error("CastSpell(0, Heartless Act) targeting the Hill Giant with a counter returned no error")
	}
	if err := g.CastSpell(0, g.Hand(0)[0], destroying("Grizzly Bears")); err != nil {
		t.Fatalf("CastSpell(0, Heartless Act) targeting Grizzly Bears returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears on the battlefield = %d, want 0", got)
	}
}
