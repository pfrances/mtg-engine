package cards_test

import "testing"

// TestCharcoalDiamondEntersTapped checks "This artifact enters tapped.".
func TestCharcoalDiamondEntersTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Charcoal Diamond"}, swamps(2)...))

	mustCastAndResolve(t, g, "Charcoal Diamond")

	if !mustPermanent(t, g, mustPermanentNamed(t, g, 0, "Charcoal Diamond").ID).Tapped {
		t.Error("Charcoal Diamond is untapped, want it tapped")
	}
}

// TestCharcoalDiamondAddsBlack checks "{T}: Add {B}.".
func TestCharcoalDiamondAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Charcoal Diamond")
}
