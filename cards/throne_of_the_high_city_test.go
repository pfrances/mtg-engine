package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestThroneOfTheHighCityMakesItsControllerTheMonarch checks "{4}, {T}, Sacrifice this land: You become the monarch." (726.1).
func TestThroneOfTheHighCityMakesItsControllerTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Throne of the High City", "Forest", "Forest", "Forest", "Forest")...))

	throne := mustPermanentNamed(t, g, 0, "Throne of the High City").ID
	if err := g.ActivateAbility(0, throne, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantMonarch(t, g, 0)
}
