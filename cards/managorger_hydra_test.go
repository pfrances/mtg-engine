package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestManagorgerHydraGrowsWithEveryPlayersSpells checks "Whenever a player casts a spell, put a +1/+1 counter on this creature.".
func TestManagorgerHydraGrowsWithEveryPlayersSpells(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Sol Ring"}, with(opponents("Managorger Hydra"), "Forest")...))

	mustCastFromHandAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 1, "Managorger Hydra").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("counters on an opponent's Managorger Hydra = %d, want 1", got)
	}
}
