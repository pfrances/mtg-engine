package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestVanishingVerseExilesOnlyAMonocoloredPermanent checks "Exile target monocolored permanent.": one of two colors or of none can't be targeted (105.2).
func TestVanishingVerseExilesOnlyAMonocoloredPermanent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Vanishing Verse"}, append(permanentsNamed("Plains", "Swamp"), opponents("Hill Giant", "Conclave Mentor", "Sol Ring")...)...))

	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Fatalf("targets of Vanishing Verse = %q, want %q", got, want)
	}
	mustCast(t, g, "Vanishing Verse", model.TargetObject(g.Permanents(1)[0]))
	mustResolveStack(t, g)

	if got, want := names(g, g.Exile()), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
