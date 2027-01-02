package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWickerboughElderRemovesItsCounterToDestroyAnArtifact checks "This creature enters with a -1/-1 counter on it." and
// "{G}, Remove a -1/-1 counter from this creature: Destroy target artifact or enchantment.": it has one to remove.
func TestWickerboughElderRemovesItsCounterToDestroyAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Wickerbough Elder"}, with(opponents("Sol Ring", "Howling Mine"), "Forest", "Forest", "Forest", "Forest", "Forest", "Forest")...))
	mustCastFromHandAndResolve(t, g)

	elder := mustPermanentNamed(t, g, 0, "Wickerbough Elder")
	if elder.Power != 3 || elder.Toughness != 3 {
		t.Errorf("Wickerbough Elder is %d/%d, want 3/3", elder.Power, elder.Toughness)
	}
	destroy := func(name string) error {
		return g.ActivateAbility(0, elder.ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, name).ID)}}})
	}
	if err := destroy("Sol Ring"); err != nil {
		t.Fatalf("ActivateAbility(0, Wickerbough Elder) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if err := destroy("Howling Mine"); !errors.Is(err, engine.ErrNotEnoughCounters) {
		t.Errorf("ActivateAbility(0, Wickerbough Elder) with no counter error = %v, want %v", err, engine.ErrNotEnoughCounters)
	}
	if got := mustPermanentNamed(t, g, 0, "Wickerbough Elder"); got.Toughness != 4 {
		t.Errorf("Wickerbough Elder has toughness %d, want 4", got.Toughness)
	}
}
