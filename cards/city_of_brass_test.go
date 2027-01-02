package cards_test

import (
	"testing"
)

// TestCityOfBrassDealsOneDamageWhenItBecomesTapped checks "Whenever this land becomes tapped, it deals 1 damage to you." and "{T}: Add one mana of any color.".
func TestCityOfBrassDealsOneDamageWhenItBecomesTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Llanowar Elves"}, permanentsNamed("City of Brass")...))

	mustCast(t, g, "Llanowar Elves")
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 19 {
		t.Errorf("Player(0).Life = %d, want 19", got)
	}
}
