package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFireDiamondEntersTappedAndAddsRed checks "This artifact enters tapped." and "{T}: Add {R}.".
func TestFireDiamondEntersTappedAndAddsRed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Fire Diamond"}, lands("Mountain", 2)...))
	mustCastAndResolve(t, g, "Fire Diamond")
	if !mustPermanentNamed(t, g, 0, "Fire Diamond").Tapped {
		t.Error("Fire Diamond is untapped, want it tapped")
	}

	g = mustGameAt(t, mainPhase(nil, permanentsNamed("Fire Diamond")...))
	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Fire Diamond").ID, engine.ManaChoice{Ability: 1}); err != nil {
		t.Fatalf("TapForMana(0, Fire Diamond) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 1 {
		t.Errorf("Player(0).ManaPool[Red] = %d, want 1", got)
	}
}
