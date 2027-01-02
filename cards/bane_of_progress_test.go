package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestBaneOfProgressDestroysAllArtifactsAndEnchantments checks "When this creature enters, destroy all artifacts and enchantments. Put a +1/+1 counter on this creature
// for each permanent destroyed this way.": one indestructible isn't destroyed, so counts for nothing.
func TestBaneOfProgressDestroysAllArtifactsAndEnchantments(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Bane of Progress"},
		with(opponents("Sol Ring", "Darksteel Citadel"), "Howling Mine", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest")...))

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Permanents(1)), []string{"Darksteel Citadel"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
	if got := mustPermanentNamed(t, g, 0, "Bane of Progress").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Bane of Progress has %d +1/+1 counters, want 2", got)
	}
}
