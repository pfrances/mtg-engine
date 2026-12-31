package cards_test

import (
	"slices"
	"testing"
)

// TestMakeYourMoveTargetsAnArtifactEnchantmentOrLargeCreature checks "Destroy target artifact, enchantment, or creature with power 4 or greater.".
func TestMakeYourMoveTargetsAnArtifactEnchantmentOrLargeCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Make Your Move"}, append(lands("Plains", 3), opponents("Sol Ring", "Grizzly Bears", "Glorious Anthem", "Thunderbreak Regent", "Island")...)...))

	got := targetNames(g, g.Hand(0)[0])
	slices.Sort(got)
	if want := []string{"Glorious Anthem", "Sol Ring", "Thunderbreak Regent"}; !slices.Equal(got, want) {
		t.Errorf("Make Your Move can target %q, want %q", got, want)
	}
}
