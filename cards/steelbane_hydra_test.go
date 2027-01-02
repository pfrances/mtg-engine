package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSteelbaneHydraEntersWithXCountersAndSpendsOneToDestroy checks "This creature enters with X +1/+1 counters on it." and
// "{2}{G}, Remove a +1/+1 counter from this creature: Destroy target artifact or enchantment.".
func TestSteelbaneHydraEntersWithXCountersAndSpendsOneToDestroy(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Steelbane Hydra"}, append(lands("Forest", 8), opponents("Sol Ring")...)...))
	if err := g.CastSpell(0, mustInHand(t, g, "Steelbane Hydra"), engine.CastChoices{X: 3}); err != nil {
		t.Fatalf("CastSpell(0, Steelbane Hydra, X 3) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustActivateAndResolve(t, g, "Steelbane Hydra", 1, model.TargetObject(g.Permanents(1)[0]))

	if got := mustPermanentNamed(t, g, 0, "Steelbane Hydra").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Steelbane Hydra has %d +1/+1 counters, want 2", got)
	}
	if countNamed(g, 1, "Sol Ring") != 0 {
		t.Errorf("Sol Ring wasn't destroyed")
	}
}
