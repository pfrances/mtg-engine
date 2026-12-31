package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestNivMizzetGhostCounselDrainsThenPaysTheLifeGainedForCards checks "{T}: Each opponent loses 1 life and you gain 1 life." and "Whenever you gain life, you may
// pay that much life. If you do, draw that many cards.", with two opponents and an Angel of Vitality,
// which has the 1 life gained be 2.
func TestNivMizzetGhostCounselDrainsThenPaysTheLifeGainedForCards(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Niv-Mizzet, Ghost Counsel", "Angel of Vitality")...)
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest")})
	g := mustGameAt(t, s)

	mustActivateAndResolve(t, g, "Niv-Mizzet, Ghost Counsel", 1)

	if got, want := lifeOfEach(g), []int{20, 19, 19}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("len(Hand(0)) = %d, want 2", got)
	}
}
