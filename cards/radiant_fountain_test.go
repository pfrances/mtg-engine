package cards_test

import "testing"

// TestRadiantFountainGainsTwoLifeAsItEnters checks "When this land enters, you gain 2 life.".
func TestRadiantFountainGainsTwoLifeAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Radiant Fountain"}))

	mustPlayLandAndResolve(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 22 {
		t.Errorf("Player(0).Life = %d, want 22", got)
	}
}
