package cards_test

import (
	"testing"
)

// TestMonologueTaxCreatesATreasureForAnOpponentsSecondSpell checks "Whenever an opponent casts their second spell each turn, you create a Treasure token.": the
// first and the third make none.
func TestMonologueTaxCreatesATreasureForAnOpponentsSecondSpell(t *testing.T) {
	t.Parallel()

	lands := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	s := opponentsTurn("Mind Stone", lands, "Monologue Tax")
	s.Players[1].Hand = []string{"Mind Stone", "Grizzly Bears", "Mind Stone"}
	g := mustGameAt(t, s)

	for i, want := range []int{0, 1, 1} {
		mustOpponentCastAndResolve(t, g)
		if got := countNamed(g, 0, "Treasure Token"); got != want {
			t.Errorf("after the opponent's spell %d, your Treasures = %d, want %d", i+1, got, want)
		}
	}
}

// TestMonologueTaxTaxesNoSpellOfYours checks "an opponent".
func TestMonologueTaxTaxesNoSpellOfYours(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mind Stone", "Mind Stone"}, with(lands("Forest", 4), "Monologue Tax")...))

	for range 2 {
		mustCastAndResolve(t, g, "Mind Stone")
	}

	if got := countNamed(g, 0, "Treasure Token"); got != 0 {
		t.Errorf("your Treasures = %d, want 0", got)
	}
}
