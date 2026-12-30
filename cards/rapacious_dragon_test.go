package cards_test

import "testing"

// TestRapaciousDragonCreatesTwoTreasuresAsItEnters checks "When this creature enters, create two Treasure tokens.".
func TestRapaciousDragonCreatesTwoTreasuresAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Rapacious Dragon"}, lands("Mountain", 5)...))

	mustCastAndResolve(t, g, "Rapacious Dragon")

	if got := permanentsCount(g, "Treasure Token"); got != 2 {
		t.Errorf("there are %d Treasure tokens, want 2", got)
	}
}
