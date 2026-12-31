package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestWestCoastExpansionDrawsXAndCastsAHeroAtFive checks "Draw X cards. If X is 5 or more, you may cast a Hero spell from your hand without paying its mana
// cost.".
func TestWestCoastExpansionDrawsXAndCastsAHeroAtFive(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		x, hand, heroes int
	}{{4, 6, 0}, {5, 6, 1}} {
		// Two Heroes would be castable free: at X 5, only one is. Hill Giant is no Hero.
		s := mainPhase([]string{"West Coast Expansion", "Hill Giant", "Director Nick Fury"}, lands("Island", c.x+2)...)
		s.Players[0].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest", "Forest")
		g := mustGameAt(t, s)

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: c.x}); err != nil {
			t.Fatalf("CastSpell(0, West Coast Expansion, X=%d) returned unexpected error: %v", c.x, err)
		}
		mustResolveStack(t, g)

		if got := countNamed(g, 0, "Director Nick Fury"); got != c.heroes {
			t.Errorf("X=%d: Heroes on the battlefield = %d, want %d", c.x, got, c.heroes)
		}
		if got := len(g.Hand(0)); got != 2+c.x-c.heroes {
			t.Errorf("X=%d: cards in hand = %d, want %d", c.x, got, 2+c.x-c.heroes)
		}
		mustInHand(t, g, "Hill Giant")
	}
}
