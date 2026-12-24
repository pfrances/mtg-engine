package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSatyrWayfinderTakesALandFromTheTopFour checks "When this creature enters, reveal the top four cards of your library. You may put a land card from among them into your hand.
// Put the rest into your graveyard.": the fifth card stays, and a player who declines puts all four into their graveyard.
func TestSatyrWayfinderTakesALandFromTheTopFour(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		chooser   engine.Chooser
		hand      []string
		graveyard []string
	}{
		{name: "taken", hand: []string{"Island"}, graveyard: []string{"Hill Giant", "Grizzly Bears", "Sol Ring"}},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionReturnToHand}}, graveyard: []string{"Hill Giant", "Island", "Grizzly Bears", "Sol Ring"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := searchStart("Satyr Wayfinder", "Forest", "Sol Ring", "Grizzly Bears", "Island", "Hill Giant")
			g := mustGameChoosingAt(t, test.chooser, s)

			mustCastFromHandAndResolve(t, g)

			if got := names(g, g.Hand(0)); !slices.Equal(got, test.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, test.hand)
			}
			graveyard := names(g, g.Graveyard(0))
			slices.Sort(graveyard)
			slices.Sort(test.graveyard)
			if !slices.Equal(graveyard, test.graveyard) {
				t.Errorf("Graveyard(0) = %q, want %q", graveyard, test.graveyard)
			}
			if got, want := names(g, g.Library(0)), []string{"Forest"}; !slices.Equal(got, want) {
				t.Errorf("Library(0) = %q, want %q", got, want)
			}
		})
	}
}
