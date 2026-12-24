package cards_test

import (
	"slices"
	"testing"
)

// TestRampantGrowthPutsABasicLandOntoTheBattlefieldTapped checks "Search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.":
// Dryad Arbor, a land that isn't basic, isn't found.
func TestRampantGrowthPutsABasicLandOntoTheBattlefieldTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Rampant Growth", "Dryad Arbor", "Plains"))

	mustCastFromHandAndResolve(t, g)

	lands := g.Permanents(0)
	if got, want := names(g, lands), []string{"Forest", "Forest", "Forest", "Plains"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[3]); !tapped {
		t.Error("IsTapped(Plains) = false, want true")
	}
	if got, want := names(g, g.Library(0)), []string{"Dryad Arbor"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
}
