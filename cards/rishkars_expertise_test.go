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
