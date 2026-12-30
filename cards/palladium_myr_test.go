package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestPalladiumMyrAddsTwoColorlessMana checks "{T}: Add {C}{C}.": beside one Forest, it pays {3} and not {4}, and alone it pays no {G}.
func TestPalladiumMyrAddsTwoColorlessMana(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		card    string
		forests int
		cast    bool
	}{
		{card: "Rhonas's Monument", forests: 1, cast: true},
		{card: "Hedron Archive", forests: 1, cast: false},
		{card: "Llanowar Elves", forests: 0, cast: false},
	} {
		g := mustGameAt(t, mainPhase([]string{test.card}, with(forests(test.forests), "Palladium Myr")...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != test.cast {
			t.Errorf("CastSpell(0, %s) returned error %v, want a cast spell: %t", test.card, err, test.cast)
		}
	}
}
