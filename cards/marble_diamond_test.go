package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestMarbleDiamondEntersTapped checks "This artifact enters tapped.".
func TestMarbleDiamondEntersTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Marble Diamond"}, permanentsNamed("Plains", "Plains")...))

	mustCastAndResolve(t, g, "Marble Diamond")

	if !mustPermanentNamed(t, g, 0, "Marble Diamond").Tapped {
		t.Error("Marble Diamond is untapped, want it tapped")
	}
}

// TestMarbleDiamondAddsWhite checks "{T}: Add {W}.".
func TestMarbleDiamondAddsWhite(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Segovian Angel"}, engine.Permanent{Card: "Marble Diamond"}))

	mustCastAndResolve(t, g, "Segovian Angel")

	if got := countNamed(g, 0, "Segovian Angel"); got != 1 {
		t.Errorf("player 0 controls %d Segovian Angels, want the one Marble Diamond paid for", got)
	}
}
