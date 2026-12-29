package cards_test

import "testing"

// TestElementalBondDrawsForACreatureYouControlWithPower3OrGreaterEntering checks "Whenever a creature you control with power 3 or greater enters, draw a card.": not a 2/2.
func TestElementalBondDrawsForACreatureYouControlWithPower3OrGreaterEntering(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]int{"Hill Giant": 1, "Grizzly Bears": 0} {
		g := mustGameAt(t, mainPhase([]string{card}, with(forests(4), "Elemental Bond", "Mountain", "Mountain")...))

		if got := mustCastAndCount(t, g); got != want {
			t.Errorf("hand after %s entered = %d cards, want %d", card, got, want)
		}
	}
}

// TestElementalBondSeesNoCreatureOfAnOpponents checks "you control": the Beast token Beast Within creates for an opponent is theirs.
func TestElementalBondSeesNoCreatureOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Beast Within"}, with(append(forests(3), opponents("Sol Ring")...), "Elemental Bond")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Sol Ring").ID)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
