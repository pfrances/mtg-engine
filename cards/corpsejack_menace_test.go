package cards_test

import (
	"fmt"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCorpsejackMenaceAndHardenedScalesAddPlusOneCounters checks "If one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters
// are put on it instead." of Corpsejack Menace and Hardened Scales' "that many plus one": Steelbane Hydra enters with X +1/+1 counters, X being 2.
func TestCorpsejackMenaceAndHardenedScalesAddPlusOneCounters(t *testing.T) {
	t.Parallel()

	for card, yours := range map[string]int{"Corpsejack Menace": 4, "Hardened Scales": 3} {
		for _, opponent := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/an_opponents_%t", card, opponent), func(t *testing.T) {
				t.Parallel()

				boosting, want := engine.Permanent{Card: card}, yours
				if opponent {
					boosting.Owner, boosting.EnteredUnder, want = 1, 1, 2
				}
				g := mustGameAt(t, mainPhase([]string{"Steelbane Hydra"}, append(permanentsNamed("Forest", "Forest", "Forest", "Forest"), boosting)...))

				if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2}); err != nil {
					t.Fatalf("CastSpell(0, Steelbane Hydra) returned unexpected error: %v", err)
				}
				mustResolveStack(t, g)

				if got := mustPermanentNamed(t, g, 0, "Steelbane Hydra").Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
					t.Errorf("Steelbane Hydra has %d +1/+1 counters, want %d", got, want)
				}
			})
		}
	}
}
