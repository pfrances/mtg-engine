package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestHortaIsBasicLandcycled checks "Basic landcycling {2}": its owner pays {2} and discards it to put a basic land card of their library into their hand.
func TestHortaIsBasicLandcycled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Horta", "Dryad Arbor", "Plains"))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(basic landcycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Plains"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Horta"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
