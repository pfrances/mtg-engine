package cards_test

import (
	"slices"
	"testing"
)

// TestTendrilsOfCorruptionDealsAsMuchAsYourSwamps checks "Tendrils of Corruption deals X damage to target creature and you gain X life, where X is the number of
// Swamps you control.".
func TestTendrilsOfCorruptionDealsAsMuchAsYourSwamps(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Tendrils of Corruption"}, with(theirs("Hill Giant", "Swamp"), "Swamp", "Swamp", "Swamp", "Forest")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Hill Giant").ID)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Graveyard(1) = %q, want Hill Giant, dealt 3 damage", got)
	}
	if got, want := lifeOfEach(g), []int{23, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestTendrilsOfCorruptionTargetsACreature checks what it can target: no planeswalker.
func TestTendrilsOfCorruptionTargetsACreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Tendrils of Corruption"}, with(append(theirs("Hill Giant"), lilianaOfTheirs()), "Swamp", "Swamp", "Swamp", "Swamp")...))

	if got := targetNames(g, g.Hand(0)[0]); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("targets = %q, want Hill Giant", got)
	}
}
