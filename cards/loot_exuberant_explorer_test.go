package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestLootPutsACreatureWithManaValueUpToItsLandsAmongTheTopSix checks "You may reveal a creature card with mana value less than or equal to the number of lands you control":
// with four lands, Sol Ring paying the rest of the cost, Hill Giant's four fits and Gigantosaurus's five doesn't, though an opponent has lands too.
func TestLootPutsACreatureWithManaValueUpToItsLandsAmongTheTopSix(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]int{"Hill Giant": 1, "Gigantosaurus": 0} {
		s := mainPhase(nil, with(append(forests(4), opponents("Forest", "Forest", "Forest")...), "Loot, Exuberant Explorer", "Sol Ring")...)
		s.Players[0].Library = engine.NewLibrary("Island", "Island", card, "Island", "Island", "Island")
		g := mustGameAt(t, s)

		if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Loot, Exuberant Explorer").ID, 1, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, Loot) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := permanentsCount(g, card); got != want {
			t.Errorf("%s put onto the battlefield = %d, want %d", card, got, want)
		}
	}
}
