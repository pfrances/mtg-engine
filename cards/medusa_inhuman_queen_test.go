package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMedusaGrowsForAnyNoncreatureSpell checks "Whenever a player casts a noncreature spell, put a +1/+1 counter on Medusa.": yours and an opponent's count, a
// creature spell doesn't.
func TestMedusaGrowsForAnyNoncreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears", "Mind Stone"}, with(nil, "Medusa, Inhuman Queen", "Forest", "Forest", "Forest", "Forest")...))
	counters := func(g *engine.Game) int {
		return mustPermanentNamed(t, g, 0, "Medusa, Inhuman Queen").Counters.Of(model.CounterKindPlusOnePlusOne)
	}

	mustCastAndResolve(t, g, "Grizzly Bears")
	if got := counters(g); got != 0 {
		t.Fatalf("Medusa's counters after a creature spell = %d, want 0", got)
	}
	mustCastAndResolve(t, g, "Mind Stone")
	if got := counters(g); got != 1 {
		t.Errorf("Medusa's counters after your noncreature spell = %d, want 1", got)
	}

	g = mustGameAt(t, opponentsTurn("Mind Stone", []string{"Forest", "Forest"}, "Medusa, Inhuman Queen"))
	mustOpponentCastAndResolve(t, g)
	if got := counters(g); got != 1 {
		t.Errorf("Medusa's counters after an opponent's noncreature spell = %d, want 1", got)
	}
}
