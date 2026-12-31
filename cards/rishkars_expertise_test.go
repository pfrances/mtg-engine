package cards_test

import "testing"

// TestRishkarsExpertiseDrawsAndCastsASpellWithManaValue5OrLess checks "Draw cards equal to the greatest power among creatures you control. You may cast a spell with mana value 5
// or less from your hand without paying its mana cost.".
func TestRishkarsExpertiseDrawsAndCastsASpellWithManaValue5OrLess(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Rishkar's Expertise", "Gigantosaurus", "Hill Giant"}, with(append(forests(6), opponents("Gigantosaurus")...), "Grizzly Bears")...))

	mustCastFromHandAndResolve(t, g)

	// Gigantosaurus costs 5, the two drawn lands are no spell, and Hill Giant is cast if the chooser takes it first: one of the two creatures.
	if got := handSize(g); got != 3 {
		t.Errorf("hand = %v, want 3 cards", names(g, g.Hand(0)))
	}
	if got := len(g.Permanents(0)) - 7; got != 1 {
		t.Errorf("creatures cast without paying = %d, want 1", got)
	}
}

// TestRishkarsExpertiseCastsASpellWithXByItsManaValueWithXZero checks "You may cast a spell with mana value 5 or less from your hand without paying its mana cost.":
// Walking Ballista, whose mana value is 0 as X can only be 0 without paying its mana cost (107.3b, 202.3e), and Serra Angel, of mana value 5, but not
// Colossal Dreadmaw, of mana value 6.
func TestRishkarsExpertiseCastsASpellWithXByItsManaValueWithXZero(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		card string
		cast bool
	}{
		{name: "walking_ballista", card: "Walking Ballista", cast: true},
		{name: "serra_angel", card: "Serra Angel", cast: true},
		{name: "colossal_dreadmaw", card: "Colossal Dreadmaw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// With no creature, Rishkar's Expertise draws no card: the one in hand is the only one it may cast.
			g := mustGameAt(t, mainPhase([]string{"Rishkar's Expertise", tc.card}, forests(6)...))

			mustCastFromHandAndResolve(t, g)

			if got := handSize(g) == 0; got != tc.cast {
				t.Errorf("Hand(0) = %q, want %s cast = %t", names(g, g.Hand(0)), tc.card, tc.cast)
			}
		})
	}
}
