package cards_test

import "testing"

// TestShamanicRevelationDrawsForEachCreatureAndGains4LifeForEachWithPower4OrGreater checks "Draw a card for each creature you control. Ferocious — You gain 4 life for each
// creature you control with power 4 or greater.": an opponent's creature counts for neither.
func TestShamanicRevelationDrawsForEachCreatureAndGains4LifeForEachWithPower4OrGreater(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Shamanic Revelation"}, with(append(forests(5), opponents("Gigantosaurus")...), "Gigantosaurus", "Grizzly Bears")...))

	if got := mustCastAndCount(t, g); got != 2 {
		t.Errorf("hand = %d cards, want 2", got)
	}
	if got := g.Life(0); got != 24 {
		t.Errorf("Life(0) = %d, want 24", got)
	}
}
