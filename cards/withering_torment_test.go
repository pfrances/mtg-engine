package cards_test

import (
	"slices"
	"testing"
)

// TestWitheringTormentDestroysACreatureOrEnchantmentAndCostsYouTwoLife checks "Destroy target creature or enchantment. You lose 2 life.".
func TestWitheringTormentDestroysACreatureOrEnchantmentAndCostsYouTwoLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Withering Torment"}, with(theirs("Bad Moon", "Hill Giant", "Sol Ring", "Swamp"), "Swamp", "Swamp", "Swamp")...))

	got := targetNames(g, g.Hand(0)[0])
	slices.Sort(got)
	if want := []string{"Bad Moon", "Hill Giant"}; !slices.Equal(got, want) {
		t.Fatalf("targets = %q, want %q", got, want)
	}
	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Bad Moon").ID)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Bad Moon"}) {
		t.Errorf("Graveyard(1) = %q, want Bad Moon", got)
	}
	if got, want := lifeOfEach(g), []int{18, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
