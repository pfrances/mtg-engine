package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestWhiptongueHydraDestroysEveryFlyerAndGrows checks "destroy all creatures with flying. Put a +1/+1 counter on this creature for each creature destroyed this way.".
func TestWhiptongueHydraDestroysEveryFlyerAndGrows(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Whiptongue Hydra"}, with(append(forests(6), opponents("Serra Angel")...), "Serra Angel", "Grizzly Bears")...))

	mustCastFromHandAndResolve(t, g)

	if got := permanentsCount(g, "Serra Angel"); got != 0 {
		t.Errorf("Serra Angels left = %d, want 0", got)
	}
	if got := mustPermanentNamed(t, g, 0, "Whiptongue Hydra").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("counters on the Hydra = %d, want 2", got)
	}
}
