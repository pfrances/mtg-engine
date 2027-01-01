package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestMatterReshaperPutsAnAuraWithNothingToEnchantIntoYourHand checks "You may put that card onto the battlefield if it's a permanent card with mana value 3 or
// less. Otherwise, put that card into your hand." for an Aura that can't enter the battlefield (303.4g): no creature is left to enchant.
func TestMatterReshaperPutsAnAuraWithNothingToEnchantIntoYourHand(t *testing.T) {
	t.Parallel()

	s := spellStart("Lightning Bolt", []string{"Mountain"}, engine.Permanent{Card: "Matter Reshaper"})
	s.Players[0].Library = engine.NewLibrary("Island", "Kenrith's Transformation")
	g := mustGameAt(t, s)

	mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Matter Reshaper").ID)

	if got, want := names(g, g.Hand(0)), []string{"Kenrith's Transformation"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
