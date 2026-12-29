package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGrayMerchantDrainsEachOpponentByYourDevotionToBlack checks "When this creature enters, each opponent loses X life, where X is your devotion to black. You
// gain life equal to the life lost this way.": the black symbols of the mana costs of your permanents, hybrid and Phyrexian ones
// included, not an opponent's (700.5).
func TestGrayMerchantDrainsEachOpponentByYourDevotionToBlack(t *testing.T) {
	t.Parallel()

	s := threePlayers(append(with(swamps(5), "Lurrus of the Dream-Den", "Khenra Eternal"), theirs("Severed Legion")...)...)
	s.Players[0].Hand = []string{"Gray Merchant of Asphodel"}
	vraska := engine.Permanent{Card: "Vraska, Betrayal's Sting", Counters: model.CountersOf(model.CounterKindLoyalty, 6)} // {4}{B}{B/P}
	s.Battlefield = append(s.Battlefield, vraska)
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Gray Merchant of Asphodel")

	if got, want := lifeOfEach(g), []int{34, 13, 13}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v: a devotion of 2 for the Merchant, 2 for Lurrus, 1 for the Eternal and 2 for Vraska", got, want)
	}
}
